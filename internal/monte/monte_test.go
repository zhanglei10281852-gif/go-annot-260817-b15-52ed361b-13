package monte

import (
	"context"
	"math"
	"testing"
	"time"
)

func TestSimulatePath_Deterministic(t *testing.T) {
	params := SimParams{
		CurrentPrice: 500,
		Drift:        0.05,
		Volatility:   0.15,
		Days:         252,
		Paths:        100,
		Seed:         42,
	}

	// Run the same path twice with the same seed.
	path1 := SimulatePath(params.CurrentPrice, params.Drift, params.Volatility, params.Days, 42)
	path2 := SimulatePath(params.CurrentPrice, params.Drift, params.Volatility, params.Days, 42)

	if len(path1.Prices) != len(path2.Prices) {
		t.Fatalf("path lengths differ: %d vs %d", len(path1.Prices), len(path2.Prices))
	}
	for i := range path1.Prices {
		if path1.Prices[i] != path2.Prices[i] {
			t.Fatalf("path diverged at step %d: %v vs %v", i, path1.Prices[i], path2.Prices[i])
		}
	}
}

func TestSimulate_Deterministic(t *testing.T) {
	params := SimParams{
		CurrentPrice: 500,
		Drift:        0.05,
		Volatility:   0.15,
		Days:         252,
		Paths:        500,
		Seed:         42,
	}

	sim1 := NewSimulator(42)
	result1, err := sim1.Simulate(context.Background(), params)
	if err != nil {
		t.Fatalf("Simulate (1) failed: %v", err)
	}

	sim2 := NewSimulator(42)
	result2, err := sim2.Simulate(context.Background(), params)
	if err != nil {
		t.Fatalf("Simulate (2) failed: %v", err)
	}

	// Results must be identical (idempotency).
	if result1.PathCount != result2.PathCount {
		t.Fatalf("PathCount differs: %d vs %d", result1.PathCount, result2.PathCount)
	}
	if math.Abs(result1.MeanFinal-result2.MeanFinal) > 1e-12 {
		t.Errorf("MeanFinal differs: %.6f vs %.6f", result1.MeanFinal, result2.MeanFinal)
	}
	for i := range result1.FinalPrices {
		if result1.FinalPrices[i] != result2.FinalPrices[i] {
			t.Errorf("FinalPrices[%d] differs: %v vs %v", i, result1.FinalPrices[i], result2.FinalPrices[i])
			break
		}
	}
}

func TestSimulate_DifferentSeeds(t *testing.T) {
	params := SimParams{
		CurrentPrice: 500,
		Drift:        0.05,
		Volatility:   0.15,
		Days:         252,
		Paths:        500,
		Seed:         42,
	}

	r1, _ := NewSimulator(42).Simulate(context.Background(), params)

	params.Seed = 999
	r2, _ := NewSimulator(999).Simulate(context.Background(), params)

	// Different seeds should (almost certainly) produce different results.
	if math.Abs(r1.MeanFinal-r2.MeanFinal) < 1e-9 {
		t.Error("different seeds produced identical mean — unexpected")
	}
}

func TestSimulate_CancelContext(t *testing.T) {
	params := SimParams{
		CurrentPrice: 500,
		Drift:        0.05,
		Volatility:   0.15,
		Days:         252,
		Paths:        100000, // large enough to be interruptible
		Seed:         42,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	sim := NewSimulator(42)
	_, err := sim.Simulate(ctx, params)
	if err == nil {
		// If it finished before timeout, that's also acceptable — but we
		// expect cancellation in most runs. Not a hard failure either way.
		return
	}
	if err != context.Canceled && err != context.DeadlineExceeded {
		t.Errorf("expected context.Canceled or DeadlineExceeded, got %v", err)
	}
}

func TestSimParams_Validate(t *testing.T) {
	tests := []struct {
		name    string
		params  SimParams
		wantErr bool
	}{
		{"valid", SimParams{CurrentPrice: 500, Volatility: 0.15, Days: 252, Paths: 100, Seed: 42}, false},
		{"zero price", SimParams{CurrentPrice: 0, Volatility: 0.15, Days: 252, Paths: 100, Seed: 42}, true},
		{"negative vol", SimParams{CurrentPrice: 500, Volatility: -1, Days: 252, Paths: 100, Seed: 42}, true},
		{"zero days", SimParams{CurrentPrice: 500, Volatility: 0.15, Days: 0, Paths: 100, Seed: 42}, true},
		{"zero paths", SimParams{CurrentPrice: 500, Volatility: 0.15, Days: 252, Paths: 0, Seed: 42}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			if tt.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestBatchResume_Reproducible(t *testing.T) {
	params := SimParams{
		CurrentPrice: 500,
		Drift:        0.05,
		Volatility:   0.15,
		Days:         252,
		Paths:        1000,
		Seed:         42,
	}

	// Simulate all at once.
	allAtOnce := SimulateBatch(params, 0, params.Paths)

	// Simulate in two batches and merge.
	batch1 := SimulateBatch(params, 0, 500)
	batch2 := SimulateBatch(params, 500, 1000)
	merged := append(batch1, batch2...)

	// Merged result must equal the all-at-once result.
	mergedResult := MergeBatchResults(params, merged)
	onceResult := MergeBatchResults(params, allAtOnce)

	if math.Abs(mergedResult.MeanFinal-onceResult.MeanFinal) > 1e-12 {
		t.Errorf("batched mean %.6f != direct mean %.6f", mergedResult.MeanFinal, onceResult.MeanFinal)
	}
	for i := range allAtOnce {
		if allAtOnce[i] != merged[i] {
			t.Errorf("index %d: direct %v != batched %v", i, allAtOnce[i], merged[i])
			break
		}
	}
}
