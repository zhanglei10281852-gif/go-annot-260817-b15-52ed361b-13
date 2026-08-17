package monte_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"goldcalc/internal/monte"
)

func TestAggregationPreservesPathOrder(t *testing.T) {
	params := monte.SimParams{CurrentPrice: 500, Days: 2, Paths: 3}
	finals := []float64{520, 480, 510}
	want := append([]float64(nil), finals...)

	result := monte.MergeBatchResults(params, finals)

	if !reflect.DeepEqual(finals, want) {
		t.Fatalf("input path results changed: got %v, want %v", finals, want)
	}
	if !reflect.DeepEqual(result.FinalPrices, want) {
		t.Fatalf("result path order changed: got %v, want %v", result.FinalPrices, want)
	}
}

func TestSimulateRejectsPreCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	params := monte.SimParams{
		CurrentPrice: 500,
		Drift:        0.01,
		Volatility:   0.1,
		Days:         5,
		Paths:        20,
		Seed:         17,
	}
	_, err := monte.NewSimulator(params.Seed).Simulate(ctx, params)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Simulate error = %v, want context.Canceled", err)
	}
}
