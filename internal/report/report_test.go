package report

import (
	"strings"
	"testing"

	"goldcalc/internal/monte"
	"goldcalc/internal/scenario"
	"goldcalc/internal/stats"
	"goldcalc/internal/tax"
)

func TestFormatComparisonTable(t *testing.T) {
	rows := []ComparisonRow{
		{
			Mode:           "购新首饰",
			GramWeight:     10,
			MaterialCost:   5000,
			LaborFee:       300,
			BrandPremium:   500,
			VAT:            754,
			ConsumptionTax: 290,
			TotalCost:      6844,
			CostPerGram:    684.4,
			BreakEvenPrice: 504.4,
		},
		{
			Mode:           "金条投资",
			GramWeight:     10,
			MaterialCost:   5000,
			LaborFee:       0,
			BrandPremium:   0,
			VAT:            0,
			ConsumptionTax: 0,
			TotalCost:      5000,
			CostPerGram:    500,
			BreakEvenPrice: 500,
		},
	}

	table := FormatComparisonTable(rows)
	if !strings.Contains(table, "购新首饰") {
		t.Error("table should contain jewelry mode")
	}
	if !strings.Contains(table, "金条投资") {
		t.Error("table should contain gold bar mode")
	}
	if !strings.Contains(table, "6844") {
		t.Error("table should contain total cost value")
	}
	// Table should have header, separator, and data rows.
	if strings.Count(table, "│") < 20 {
		t.Error("table should have sufficient column separators")
	}
}

func TestAnalyseSensitivity(t *testing.T) {
	jewelry := scenario.CostResult{
		Mode:           "购新首饰",
		GramWeight:     10,
		PricePerGram:   500,
		MaterialCost:   5000,
		LaborCost:      300,
		BrandPremium:   500,
		TotalCost:      6844,
		CostPerGram:    684.4,
		BreakEvenPrice: 504.4,
	}
	bar := scenario.CostResult{
		Mode:           "金条投资",
		GramWeight:     10,
		PricePerGram:   500,
		MaterialCost:   5000,
		TotalCost:      5000,
		CostPerGram:    500,
		BreakEvenPrice: 500,
	}
	sim := monte.SimResult{
		Params: monte.SimParams{
			CurrentPrice: 500,
			Paths:        100,
		},
		FinalPrices: []float64{510, 495, 520, 480, 505},
		MeanFinal:   502,
		P5:          480,
		P95:         520,
		ProbGain:    0.6,
	}
	s := stats.Summary{
		Mean: 500, StdDev: 10, AnnualVolatility: 0.15, CurrentPercentile: 0.5,
	}
	policy := tax.DefaultPolicy()

	result := AnalyseSensitivity(jewelry, bar, sim, s, policy)

	if result.ProbGain != 0.6 {
		t.Errorf("ProbGain = %.2f, want 0.6", result.ProbGain)
	}
	if result.JewelryFavorableMaxPrice != 504.4 {
		t.Errorf("JewelryFavorableMaxPrice = %.2f, want 504.4", result.JewelryFavorableMaxPrice)
	}
	if result.GoldBarFavorableMaxPrice != 500 {
		t.Errorf("GoldBarFavorableMaxPrice = %.2f, want 500", result.GoldBarFavorableMaxPrice)
	}
	if result.Conclusion == "" {
		t.Error("Conclusion should not be empty")
	}
	if !strings.Contains(result.Conclusion, "蒙特卡洛") {
		t.Error("conclusion should mention Monte Carlo")
	}
}

func TestFormatStatsSummary(t *testing.T) {
	s := stats.Summary{
		Mean:              500,
		StdDev:            10,
		Min:               480,
		Max:               520,
		DailyVolatility:   0.02,
		AnnualVolatility:  0.32,
		Drift:             0.001,
		P5:                485,
		P50:               500,
		P95:               515,
		CurrentPercentile: 0.75,
		TradingDays:       250,
	}

	text := FormatStatsSummary(s)
	if !strings.Contains(text, "500.00") {
		t.Error("summary should contain mean value")
	}
	if !strings.Contains(text, "32.00%") {
		t.Error("summary should contain annualized volatility percentage")
	}
	if !strings.Contains(text, "75.0%") {
		t.Error("summary should contain current percentile")
	}
}

func TestGenerate_FullReport(t *testing.T) {
	jewelry := scenario.CostResult{
		Mode: "购新首饰", GramWeight: 10, TotalCost: 6844, CostPerGram: 684.4, BreakEvenPrice: 504.4,
		PricePerGram: 500, MaterialCost: 5000, LaborCost: 300, BrandPremium: 500, VAT: 754, ConsumptionTax: 290,
	}
	bar := scenario.CostResult{
		Mode: "金条投资", GramWeight: 10, TotalCost: 5000, CostPerGram: 500, BreakEvenPrice: 500,
		PricePerGram: 500, MaterialCost: 5000,
	}
	sim := monte.SimResult{
		Params:      monte.SimParams{CurrentPrice: 500, Paths: 10},
		FinalPrices: []float64{510, 490, 500, 505, 495},
		MeanFinal:   500, P5: 490, P95: 510, ProbGain: 0.4,
	}
	s := stats.Summary{Mean: 500, TradingDays: 250}
	policy := tax.DefaultPolicy()

	rows := []ComparisonRow{
		FromJewelryResult(jewelry),
		FromJewelryResult(bar),
	}

	report := Generate(s, rows, jewelry, bar, sim, policy)

	if report.StatsSummary == "" {
		t.Error("StatsSummary should not be empty")
	}
	if report.ComparisonTable == "" {
		t.Error("ComparisonTable should not be empty")
	}
	if report.Sensitivity.Conclusion == "" {
		t.Error("Sensitivity conclusion should not be empty")
	}

	full := report.String()
	if !strings.Contains(full, "金价统计") {
		t.Error("full report should contain stats section")
	}
	if !strings.Contains(full, "敏感性结论") {
		t.Error("full report should contain sensitivity section")
	}
}
