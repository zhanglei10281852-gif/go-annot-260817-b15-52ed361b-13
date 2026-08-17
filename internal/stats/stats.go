// Package stats provides statistical functions for price series analysis:
// daily returns, volatility, moving averages, and percentiles.
package stats

import (
	"errors"
	"math"
	"sort"
)

// ErrInsufficientData is returned when a computation requires more data
// points than are available.
var ErrInsufficientData = errors.New("stats: insufficient data for computation")

// ErrInvalidWindow is returned when a moving-average window is non-positive
// or larger than the input.
var ErrInvalidWindow = errors.New("stats: invalid moving-average window")

// DailyReturns computes the simple daily return series r[i] = (p[i]-p[i-1])/p[i-1].
func DailyReturns(prices []float64) ([]float64, error) {
	if len(prices) < 2 {
		return nil, ErrInsufficientData
	}
	returns := make([]float64, 0, len(prices)-1)
	for i := 1; i < len(prices); i++ {
		if prices[i-1] == 0 {
			return nil, errors.New("stats: zero price in series prevents return calculation")
		}
		r := (prices[i] - prices[i-1]) / prices[i-1]
		returns = append(returns, r)
	}
	return returns, nil
}

// Mean returns the arithmetic mean of values.
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// Variance returns the population variance of values.
func Variance(values []float64) float64 {
	n := len(values)
	if n == 0 {
		return 0
	}
	m := Mean(values)
	sum := 0.0
	for _, v := range values {
		d := v - m
		sum += d * d
	}
	return sum / float64(n)
}

// StdDev returns the population standard deviation.
func StdDev(values []float64) float64 {
	return math.Sqrt(Variance(values))
}

// Volatility returns the standard deviation of daily returns.
func Volatility(returns []float64) float64 {
	return StdDev(returns)
}

// AnnualizedVolatility scales daily volatility to an annual figure using
// sqrt(tradingDaysPerYear).
func AnnualizedVolatility(prices []float64, tradingDays int) (float64, error) {
	if tradingDays <= 0 {
		return 0, errors.New("stats: tradingDays must be positive")
	}
	returns, err := DailyReturns(prices)
	if err != nil {
		return 0, err
	}
	return Volatility(returns) * math.Sqrt(float64(tradingDays)), nil
}

// Drift returns the mean daily return, used as the drift term in GBM.
func Drift(returns []float64) float64 {
	return Mean(returns)
}

// MovingAverage computes the simple moving average with the given window.
// Entries before the first full window use the partial average (warm-up).
func MovingAverage(prices []float64, window int) ([]float64, error) {
	if window <= 0 {
		return nil, ErrInvalidWindow
	}
	if window > len(prices) {
		return nil, ErrInvalidWindow
	}
	result := make([]float64, len(prices))
	sum := 0.0
	for i := 0; i < len(prices); i++ {
		sum += prices[i]
		if i >= window {
			sum -= prices[i-window]
		}
		effective := window
		if i < window-1 {
			effective = i + 1
		}
		result[i] = sum / float64(effective)
	}
	return result, nil
}

// Percentile computes the p-th percentile (0 <= p <= 1) of values using linear
// interpolation on a sorted copy.
func Percentile(values []float64, p float64) (float64, error) {
	if len(values) == 0 {
		return 0, ErrInsufficientData
	}
	if p < 0 || p > 1 {
		return 0, errors.New("stats: percentile must be in [0, 1]")
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return percentile(sorted, p), nil
}

// HistoricalPercentile computes where the current price sits in the
// distribution of historical prices (0 = lowest, 1 = highest).
func HistoricalPercentile(history []float64, current float64) (float64, error) {
	if len(history) == 0 {
		return 0, ErrInsufficientData
	}
	sorted := append([]float64(nil), history...)
	sort.Float64s(sorted)
	count := 0
	for _, v := range sorted {
		if v <= current {
			count++
		}
	}
	return float64(count) / float64(len(sorted)), nil
}

// Summary bundles the key descriptive statistics computed from a price series.
type Summary struct {
	Mean              float64
	StdDev            float64
	Min               float64
	Max               float64
	DailyVolatility   float64
	AnnualVolatility  float64
	Drift             float64
	P5                float64
	P25               float64
	P50               float64
	P75               float64
	P95               float64
	CurrentPercentile float64
	TradingDays       int
}

// Summarise computes a full statistical summary of the price series.
func Summarise(prices []float64, tradingDays int) (Summary, error) {
	if len(prices) == 0 {
		return Summary{}, ErrInsufficientData
	}
	s := Summary{TradingDays: tradingDays}
	s.Mean = Mean(prices)
	s.StdDev = StdDev(prices)

	sorted := append([]float64(nil), prices...)
	sort.Float64s(sorted)
	s.Min = sorted[0]
	s.Max = sorted[len(sorted)-1]
	s.P5 = percentile(sorted, 0.05)
	s.P25 = percentile(sorted, 0.25)
	s.P50 = percentile(sorted, 0.50)
	s.P75 = percentile(sorted, 0.75)
	s.P95 = percentile(sorted, 0.95)

	if len(prices) >= 2 {
		returns, err := DailyReturns(prices)
		if err != nil {
			return s, err
		}
		s.DailyVolatility = Volatility(returns)
		s.Drift = Drift(returns)
		if tradingDays > 0 {
			s.AnnualVolatility = s.DailyVolatility * math.Sqrt(float64(tradingDays))
		}
	}

	s.CurrentPercentile, _ = HistoricalPercentile(prices, prices[len(prices)-1])
	return s, nil
}

// percentile is the internal linear-interpolation percentile on a sorted slice.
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
