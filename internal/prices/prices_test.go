package prices

import (
	"strings"
	"testing"
	"time"
)

func TestParseCSV_Valid(t *testing.T) {
	input := `date,price
2024-01-01,500.00
2024-01-02,502.50
2024-01-03,501.00
2024-01-04,505.00
2024-01-05,503.00
`
	points, err := ParseCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseCSV failed: %v", err)
	}
	if len(points) != 5 {
		t.Fatalf("expected 5 points, got %d", len(points))
	}
	if !points[0].Date.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("first date = %v, want 2024-01-01", points[0].Date)
	}
	if points[0].Price != 500.00 {
		t.Errorf("first price = %.2f, want 500.00", points[0].Price)
	}
	// Verify chronological sort.
	if !points[1].Date.After(points[0].Date) {
		t.Error("points not sorted chronologically")
	}
}

func TestParseCSV_InvalidFormat(t *testing.T) {
	input := `date,price
2024-01-01,500.00
bad-date,502.00
`
	_, err := ParseCSV(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for invalid date, got nil")
	}
}

func TestParseCSV_SkipsMissingValues(t *testing.T) {
	input := `date,price
2024-01-01,500.00
2024-01-02,
2024-01-03,nan
2024-01-04,null
2024-01-05,503.00
`
	points, err := ParseCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseCSV failed: %v", err)
	}
	if len(points) != 2 {
		t.Fatalf("expected 2 valid points (skipping missing), got %d", len(points))
	}
}

func TestClean_RemovesOutliers(t *testing.T) {
	// Create a series with a clear outlier (9999).
	points := []PricePoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Price: 500},
		{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Price: 501},
		{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Price: 499},
		{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), Price: 502},
		{Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC), Price: 9999}, // outlier
		{Date: time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC), Price: 500},
		{Date: time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC), Price: 501},
		{Date: time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC), Price: 503},
		{Date: time.Date(2024, 1, 9, 0, 0, 0, 0, time.UTC), Price: 502},
		{Date: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), Price: 500},
	}
	cleaned, actions, err := Clean(points, DefaultCleanOptions())
	if err != nil {
		t.Fatalf("Clean failed: %v", err)
	}
	if len(cleaned) != 9 {
		t.Errorf("expected 9 cleaned points, got %d", len(cleaned))
	}
	outlierFound := false
	for _, a := range actions {
		if a.Price == 9999 {
			outlierFound = true
		}
	}
	if !outlierFound {
		t.Error("expected outlier 9999 to be removed")
	}
}

func TestClean_RemovesJumps(t *testing.T) {
	// Series with a 30% single-day jump (exceeds 15% threshold).
	points := []PricePoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Price: 500},
		{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Price: 501},
		{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Price: 650}, // 30% jump
		{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), Price: 502},
		{Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC), Price: 503},
	}
	opts := CleanOptions{MaxJumpPct: 0.15, IQRFactor: 3.0} // high IQR to not remove jump as outlier
	cleaned, _, err := Clean(points, opts)
	if err != nil {
		t.Fatalf("Clean failed: %v", err)
	}
	// The jump point (650) should be removed.
	for _, p := range cleaned {
		if p.Price == 650 {
			t.Error("expected jump point 650 to be removed")
		}
	}
}

func TestValidate_InsufficientData(t *testing.T) {
	points := []PricePoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Price: 500},
		{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Price: 501},
	}
	err := Validate(points, 5)
	if err == nil {
		t.Fatal("expected error for insufficient data, got nil")
	}
}

func TestValidate_EmptyData(t *testing.T) {
	err := Validate(nil, 5)
	if err == nil {
		t.Fatal("expected error for empty data, got nil")
	}
}
