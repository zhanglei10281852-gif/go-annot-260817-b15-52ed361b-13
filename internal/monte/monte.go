// Package monte performs deterministic Monte Carlo simulation of future gold
// prices using Geometric Brownian Motion (GBM) with a fixed random seed.
package monte

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sort"
	"sync"
)

// SimParams configures a Monte Carlo simulation run.
type SimParams struct {
	CurrentPrice float64 // latest price per gram
	Drift        float64 // annualised drift (mean return)
	Volatility   float64 // annualised volatility
	Days         int     // number of trading days to simulate (e.g. 252)
	Paths        int     // number of Monte Carlo paths
	Seed         int64   // fixed seed for reproducibility
}

// Validate checks that all parameters are meaningful.
func (p SimParams) Validate() error {
	if p.CurrentPrice <= 0 {
		return errors.New("monte: current price must be positive")
	}
	if p.Volatility < 0 {
		return errors.New("monte: volatility must be non-negative")
	}
	if p.Days <= 0 {
		return errors.New("monte: days must be positive")
	}
	if p.Paths <= 0 {
		return errors.New("monte: paths must be positive")
	}
	return nil
}

// PathResult holds a single simulated price path.
type PathResult struct {
	Prices     []float64
	FinalPrice float64
	MaxPrice   float64
	MinPrice   float64
}

// SimResult aggregates the outcomes of all simulated paths.
type SimResult struct {
	Params      SimParams
	FinalPrices []float64
	MeanFinal   float64
	StdFinal    float64
	MinFinal    float64
	MaxFinal    float64
	P5          float64
	P25         float64
	P50         float64
	P75         float64
	P95         float64
	ProbGain    float64 // fraction of paths ending above CurrentPrice
	ProbLoss    float64 // fraction of paths ending below CurrentPrice
	PathCount   int
}

// Simulator runs GBM simulations with a fixed seed.
//
// Reproducibility: each path i uses an independent RNG seeded with
// (baseSeed + int64(i)). This guarantees that:
//  1. Re-running with the same params produces identical results.
//  2. Simulating paths in any order or in batches yields identical results.
//  3. Interrupted runs can resume from any batch boundary.
type Simulator struct {
	baseSeed int64
}

// NewSimulator creates a Simulator with the given base seed.
func NewSimulator(seed int64) *Simulator {
	return &Simulator{baseSeed: seed}
}

// SimulatePath generates a single price path using GBM:
//
//	S(t+dt) = S(t) * exp((mu - 0.5*sigma^2)*dt + sigma*sqrt(dt)*Z)
//
// where Z ~ N(0, 1) via the Box-Muller transform.
//
// The pathSeed uniquely determines this path, making it independently
// reproducible.
func SimulatePath(currentPrice, drift, volatility float64, days int, pathSeed int64) PathResult {
	rng := rand.New(rand.NewSource(pathSeed))
	prices := make([]float64, days+1)
	prices[0] = currentPrice

	dt := 1.0 / 252.0 // daily step as fraction of a year
	mu := drift
	sigma := volatility
	driftTerm := (mu - 0.5*sigma*sigma) * dt
	diffTerm := sigma * math.Sqrt(dt)

	minP := currentPrice
	maxP := currentPrice
	for d := 1; d <= days; d++ {
		z := boxMuller(rng)
		prices[d] = prices[d-1] * math.Exp(driftTerm+diffTerm*z)
		if prices[d] < minP {
			minP = prices[d]
		}
		if prices[d] > maxP {
			maxP = prices[d]
		}
	}

	return PathResult{
		Prices:     prices,
		FinalPrice: prices[days],
		MaxPrice:   maxP,
		MinPrice:   minP,
	}
}

// Simulate runs the full Monte Carlo simulation. It supports context
// cancellation: if the context is cancelled the function returns the context
// error immediately. Results are deterministic regardless of concurrency.
func (s *Simulator) Simulate(ctx context.Context, params SimParams) (SimResult, error) {
	if err := params.Validate(); err != nil {
		return SimResult{}, err
	}

	finalPrices := make([]float64, params.Paths)

	// Use a worker pool to parallelise path generation while preserving
	// order (each goroutine writes to its own index).
	workers := params.Paths
	if workers > runtimeNumCPU()*2 {
		workers = runtimeNumCPU() * 2
	}
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int, params.Paths)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}
				seed := s.baseSeed + int64(i)
				path := SimulatePath(params.CurrentPrice, params.Drift, params.Volatility, params.Days, seed)
				finalPrices[i] = path.FinalPrice
			}
		}()
	}

	for i := 0; i < params.Paths; i++ {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return SimResult{}, ctx.Err()
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return SimResult{}, err
	}

	return buildResult(params, finalPrices), nil
}

// SimulateBatch simulates a contiguous range [from, to) of path indices.
// This enables incremental / resumable computation: the caller can split the
// total paths into batches, cache each batch, and resume from the last
// completed batch after an interruption.
func SimulateBatch(params SimParams, from, to int) []float64 {
	if from < 0 {
		from = 0
	}
	if to > params.Paths {
		to = params.Paths
	}
	if to <= from {
		return nil
	}
	results := make([]float64, to-from)
	for i := from; i < to; i++ {
		seed := params.Seed + int64(i)
		path := SimulatePath(params.CurrentPrice, params.Drift, params.Volatility, params.Days, seed)
		results[i-from] = path.FinalPrice
	}
	return results
}

// MergeBatchResults combines per-batch final prices into a SimResult.
// This is the core of the resume mechanism: batches computed at different
// times always produce the same merged result.
func MergeBatchResults(params SimParams, finalPrices []float64) SimResult {
	return buildResult(params, finalPrices)
}

// buildResult computes summary statistics from the collected final prices.
func buildResult(params SimParams, finalPrices []float64) SimResult {
	n := len(finalPrices)
	result := SimResult{
		Params:      params,
		FinalPrices: finalPrices,
		PathCount:   n,
	}

	if n == 0 {
		return result
	}

	sum := 0.0
	minF := finalPrices[0]
	maxF := finalPrices[0]
	gainCount := 0
	lossCount := 0
	for _, p := range finalPrices {
		sum += p
		if p < minF {
			minF = p
		}
		if p > maxF {
			maxF = p
		}
		if p > params.CurrentPrice {
			gainCount++
		} else if p < params.CurrentPrice {
			lossCount++
		}
	}
	result.MeanFinal = sum / float64(n)
	result.MinFinal = minF
	result.MaxFinal = maxF
	result.ProbGain = float64(gainCount) / float64(n)
	result.ProbLoss = float64(lossCount) / float64(n)

	varSum := 0.0
	for _, p := range finalPrices {
		d := p - result.MeanFinal
		varSum += d * d
	}
	result.StdFinal = math.Sqrt(varSum / float64(n))

	sorted := append([]float64(nil), finalPrices...)
	sort.Float64s(sorted)
	result.P5 = percentile(sorted, 0.05)
	result.P25 = percentile(sorted, 0.25)
	result.P50 = percentile(sorted, 0.50)
	result.P75 = percentile(sorted, 0.75)
	result.P95 = percentile(sorted, 0.95)

	return result
}

// boxMuller generates a standard normal variate using the Box-Muller transform.
func boxMuller(rng *rand.Rand) float64 {
	u1 := rng.Float64()
	u2 := rng.Float64()
	if u1 < 1e-12 {
		u1 = 1e-12
	}
	return math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)
}

// percentile computes the p-th percentile of a sorted slice.
func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[n-1]
	}
	idx := p * float64(n-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}
