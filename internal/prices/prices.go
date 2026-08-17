// Package prices handles loading, parsing, and cleaning of daily gold price data.
package prices

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// PricePoint represents a single daily gold price observation.
type PricePoint struct {
	Date  time.Time
	Price float64
}

// CleanOptions controls the behaviour of the data-cleaning pipeline.
type CleanOptions struct {
	// MaxJumpPct is the maximum allowed day-over-day percentage change.
	// Observations whose return exceeds this threshold are treated as
	// single-day jumps and removed. A value of 0 disables jump detection.
	MaxJumpPct float64

	// IQRFactor multiplies the interquartile range when detecting outliers.
	// The standard value is 1.5.
	IQRFactor float64
}

// DefaultCleanOptions returns sensible defaults for gold price data.
func DefaultCleanOptions() CleanOptions {
	return CleanOptions{
		MaxJumpPct: 0.15,
		IQRFactor:  1.5,
	}
}

// CleanAction records a single removal decision for auditability.
type CleanAction struct {
	Date   time.Time
	Price  float64
	Reason string
	Step   int
}

// ErrEmpty is returned when the price series contains no usable observations.
var ErrEmpty = errors.New("prices: no usable price observations after cleaning")

// ParseCSV reads a CSV stream and returns price points sorted by date.
// Expected columns: date(YYYY-MM-DD), price.
// Blank lines and rows with missing price fields are skipped during parsing;
// statistical cleaning (outliers, jumps) is performed separately by Clean.
func ParseCSV(r io.Reader) ([]PricePoint, error) {
	reader := csv.NewReader(bufio.NewReader(r))
	reader.FieldsPerRecord = -1 // tolerate trailing whitespace columns

	var points []PricePoint
	lineNo := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("csv read error at line %d: %w", lineNo, err)
		}
		lineNo++

		fields := make([]string, 0, len(record))
		for _, f := range record {
			fields = append(fields, strings.TrimSpace(f))
		}
		if len(fields) < 2 {
			continue // skip blank / malformed lines
		}
		if strings.EqualFold(fields[0], "date") {
			continue // header
		}

		date, err := time.Parse("2006-01-02", fields[0])
		if err != nil {
			return nil, fmt.Errorf("invalid date %q at line %d: %w", fields[0], lineNo, err)
		}

		priceStr := fields[1]
		if priceStr == "" || strings.EqualFold(priceStr, "nan") || strings.EqualFold(priceStr, "null") {
			continue // missing value — skip at parse time
		}
		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid price %q at line %d: %w", priceStr, lineNo, err)
		}
		if math.IsNaN(price) || math.IsInf(price, 0) {
			continue
		}

		points = append(points, PricePoint{Date: date, Price: price})
	}

	sort.Slice(points, func(i, j int) bool {
		return points[i].Date.Before(points[j].Date)
	})
	return points, nil
}

// Clean removes outliers and single-day jumps from the series.
// It returns the cleaned series (sorted by date) and a slice of actions
// describing what was removed and why.
func Clean(points []PricePoint, opts CleanOptions) ([]PricePoint, []CleanAction, error) {
	if len(points) == 0 {
		return nil, nil, ErrEmpty
	}

	actions := make([]CleanAction, 0)
	step := 0

	// Phase 1: IQR outlier removal.
	cleaned := iqrFilter(points, opts.IQRFactor, &actions, &step)

	if len(cleaned) == 0 {
		return nil, actions, ErrEmpty
	}

	// Phase 2: single-day jump removal.
	if opts.MaxJumpPct > 0 {
		cleaned = jumpFilter(cleaned, opts.MaxJumpPct, &actions, &step)
	}

	if len(cleaned) == 0 {
		return nil, actions, ErrEmpty
	}
	return cleaned, actions, nil
}

// iqrFilter removes observations outside [Q1 - k*IQR, Q3 + k*IQR].
func iqrFilter(points []PricePoint, k float64, actions *[]CleanAction, step *int) []PricePoint {
	if len(points) < 4 {
		return points
	}
	prices := make([]float64, len(points))
	for i, p := range points {
		prices[i] = p.Price
	}
	sorted := append([]float64(nil), prices...)
	sort.Float64s(sorted)

	q1 := percentile(sorted, 0.25)
	q3 := percentile(sorted, 0.75)
	iqr := q3 - q1
	lo := q1 - k*iqr
	hi := q3 + k*iqr

	result := make([]PricePoint, 0, len(points))
	for _, p := range points {
		if p.Price < lo || p.Price > hi {
			*step++
			*actions = append(*actions, CleanAction{
				Date:   p.Date,
				Price:  p.Price,
				Reason: fmt.Sprintf("outlier: %.2f outside [%.2f, %.2f]", p.Price, lo, hi),
				Step:   *step,
			})
			continue
		}
		result = append(result, p)
	}
	return result
}

// jumpFilter removes observations whose day-over-day return exceeds maxPct.
func jumpFilter(points []PricePoint, maxPct float64, actions *[]CleanAction, step *int) []PricePoint {
	if len(points) < 2 {
		return points
	}
	result := make([]PricePoint, 0, len(points))
	result = append(result, points[0])

	for i := 1; i < len(points); i++ {
		prev := result[len(result)-1].Price
		cur := points[i].Price
		ret := math.Abs(cur-prev) / prev
		if ret > maxPct {
			*step++
			*actions = append(*actions, CleanAction{
				Date:   points[i].Date,
				Price:  cur,
				Reason: fmt.Sprintf("jump: %.2f%% day-over-day exceeds %.2f%%", ret*100, maxPct*100),
				Step:   *step,
			})
			continue
		}
		result = append(result, points[i])
	}
	return result
}

// Validate checks that the series has enough observations for statistical analysis.
func Validate(points []PricePoint, minCount int) error {
	if len(points) == 0 {
		return fmt.Errorf("prices: empty series — please record price data first")
	}
	if len(points) < minCount {
		return fmt.Errorf("prices: need at least %d observations, got %d — please supplement the data", minCount, len(points))
	}
	return nil
}

// ExtractPrices returns a slice of prices in chronological order.
func ExtractPrices(points []PricePoint) []float64 {
	out := make([]float64, len(points))
	for i, p := range points {
		out[i] = p.Price
	}
	return out
}

// ExtractDates returns a slice of dates in chronological order.
func ExtractDates(points []PricePoint) []time.Time {
	out := make([]time.Time, len(points))
	for i, p := range points {
		out[i] = p.Date
	}
	return out
}

// percentile computes the p-th percentile (0 ≤ p ≤ 1) of a *sorted* slice
// using linear interpolation.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	idx := p * float64(len(sorted)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}

// Percentile is the exported wrapper for external callers.
func Percentile(sorted []float64, p float64) float64 {
	return percentile(sorted, p)
}
