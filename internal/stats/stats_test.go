package stats

import (
	"math"
	"testing"
)

func TestDailyReturns(t *testing.T) {
	prices := []float64{100, 110, 105, 115.5}
	returns, err := DailyReturns(prices)
	if err != nil {
		t.Fatalf("DailyReturns failed: %v", err)
	}
	if len(returns) != 3 {
		t.Fatalf("expected 3 returns, got %d", len(returns))
	}
	// First return: (110-100)/100 = 0.10
	if math.Abs(returns[0]-0.10) > 1e-9 {
		t.Errorf("returns[0] = %.6f, want 0.10", returns[0])
	}
	// Second return: (105-110)/110 = -0.04545...
	expected := (105.0 - 110.0) / 110.0
	if math.Abs(returns[1]-expected) > 1e-9 {
		t.Errorf("returns[1] = %.6f, want %.6f", returns[1], expected)
	}
}

func TestDailyReturns_InsufficientData(t *testing.T) {
	_, err := DailyReturns([]float64{100})
	if err != ErrInsufficientData {
		t.Errorf("expected ErrInsufficientData, got %v", err)
	}
}

func TestMovingAverage(t *testing.T) {
	prices := []float64{1, 2, 3, 4, 5}
	ma, err := MovingAverage(prices, 3)
	if err != nil {
		t.Fatalf("MovingAverage failed: %v", err)
	}
	if len(ma) != 5 {
		t.Fatalf("expected 5 values, got %d", len(ma))
	}
	// MA[2] = (1+2+3)/3 = 2
	if math.Abs(ma[2]-2.0) > 1e-9 {
		t.Errorf("ma[2] = %.6f, want 2.0", ma[2])
	}
	// MA[4] = (3+4+5)/3 = 4
	if math.Abs(ma[4]-4.0) > 1e-9 {
		t.Errorf("ma[4] = %.6f, want 4.0", ma[4])
	}
	// Warm-up: MA[0] = 1/1 = 1
	if math.Abs(ma[0]-1.0) > 1e-9 {
		t.Errorf("ma[0] = %.6f, want 1.0 (warm-up)", ma[0])
	}
}

func TestMovingAverage_InvalidWindow(t *testing.T) {
	_, err := MovingAverage([]float64{1, 2, 3}, 0)
	if err != ErrInvalidWindow {
		t.Errorf("expected ErrInvalidWindow for window=0, got %v", err)
	}
	_, err = MovingAverage([]float64{1, 2, 3}, 10)
	if err != ErrInvalidWindow {
		t.Errorf("expected ErrInvalidWindow for window>len, got %v", err)
	}
}

func TestPercentile(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	p50, err := Percentile(values, 0.50)
	if err != nil {
		t.Fatalf("Percentile failed: %v", err)
	}
	if math.Abs(p50-5.5) > 1e-9 {
		t.Errorf("P50 = %.6f, want 5.5", p50)
	}
	p0, _ := Percentile(values, 0)
	if p0 != 1 {
		t.Errorf("P0 = %.6f, want 1", p0)
	}
	p100, _ := Percentile(values, 1)
	if p100 != 10 {
		t.Errorf("P100 = %.6f, want 10", p100)
	}
}

func TestVolatility(t *testing.T) {
	returns := []float64{0.01, -0.02, 0.03, 0.005, -0.01}
	vol := Volatility(returns)
	// Volatility = StdDev of returns
	expected := StdDev(returns)
	if math.Abs(vol-expected) > 1e-12 {
		t.Errorf("Volatility = %.6f, want %.6f", vol, expected)
	}
	if vol <= 0 {
		t.Error("volatility should be positive for non-constant returns")
	}
}

func TestSummarise(t *testing.T) {
	prices := []float64{490, 495, 500, 505, 510, 500, 495, 490, 500, 505}
	s, err := Summarise(prices, 252)
	if err != nil {
		t.Fatalf("Summarise failed: %v", err)
	}
	if s.Min != 490 {
		t.Errorf("Min = %.2f, want 490", s.Min)
	}
	if s.Max != 510 {
		t.Errorf("Max = %.2f, want 510", s.Max)
	}
	if s.TradingDays != 252 {
		t.Errorf("TradingDays = %d, want 252", s.TradingDays)
	}
	// Current price is 505, should be in a high percentile range.
	if s.CurrentPercentile < 0.5 || s.CurrentPercentile > 1.0 {
		t.Errorf("CurrentPercentile = %.2f, want in [0.5, 1.0]", s.CurrentPercentile)
	}
}

func TestAnnualizedVolatility(t *testing.T) {
	prices := []float64{100, 101, 102, 101, 103, 102, 104, 103, 105, 104}
	av, err := AnnualizedVolatility(prices, 252)
	if err != nil {
		t.Fatalf("AnnualizedVolatility failed: %v", err)
	}
	if av <= 0 {
		t.Error("annualized volatility should be positive")
	}
	// Annual vol should be larger than daily vol (sqrt(252) > 1)
	returns, _ := DailyReturns(prices)
	daily := Volatility(returns)
	if av < daily {
		t.Error("annualized volatility should be >= daily volatility")
	}
}
