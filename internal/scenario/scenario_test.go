package scenario

import (
	"math"
	"testing"

	"goldcalc/internal/tax"
)

func TestNewJewelry(t *testing.T) {
	spec := ProductSpec{
		GramWeight:   10,
		LaborFee:     300,
		BrandPremium: 500,
		Category:     tax.CategoryJewelry,
	}
	policy := tax.DefaultPolicy()
	pricePerGram := 500.0

	result, err := NewJewelry(spec, pricePerGram, policy)
	if err != nil {
		t.Fatalf("NewJewelry failed: %v", err)
	}

	// Material cost = 10 * 500 = 5000
	if math.Abs(result.MaterialCost-5000) > 1e-9 {
		t.Errorf("MaterialCost = %.2f, want 5000", result.MaterialCost)
	}
	// Pre-tax total = 5000 + 300 + 500 = 5800
	if math.Abs(result.PreTaxTotal-5800) > 1e-9 {
		t.Errorf("PreTaxTotal = %.2f, want 5800", result.PreTaxTotal)
	}
	// Total should be > pre-tax (taxes added)
	if result.TotalCost <= result.PreTaxTotal {
		t.Error("TotalCost should exceed PreTaxTotal due to taxes")
	}
	// Cost per gram = total / 10
	expectedCPG := result.TotalCost / 10
	if math.Abs(result.CostPerGram-expectedCPG) > 1e-9 {
		t.Errorf("CostPerGram = %.2f, want %.2f", result.CostPerGram, expectedCPG)
	}
	// Break-even price excludes labor + premium (sunk costs), so it must be
	// strictly less than the cost per gram.
	if result.BreakEvenPrice >= result.CostPerGram {
		t.Errorf("BreakEvenPrice = %.2f should be < CostPerGram %.2f (labor+premium excluded)",
			result.BreakEvenPrice, result.CostPerGram)
	}
	// Break-even price is (totalCost - labor - premium) / gramWeight.
	expectedBE := (result.TotalCost - spec.LaborFee - spec.BrandPremium) / spec.GramWeight
	if math.Abs(result.BreakEvenPrice-expectedBE) > 1e-9 {
		t.Errorf("BreakEvenPrice = %.2f, want %.2f", result.BreakEvenPrice, expectedBE)
	}
}

func TestGoldBar(t *testing.T) {
	spec := ProductSpec{
		GramWeight:   10,
		LaborFee:     0,
		BrandPremium: 0,
		Category:     tax.CategoryGoldBar,
	}
	policy := tax.DefaultPolicy()
	pricePerGram := 500.0

	result, err := GoldBar(spec, pricePerGram, policy)
	if err != nil {
		t.Fatalf("GoldBar failed: %v", err)
	}

	// Gold bar: no tax, total = material cost = 5000
	if math.Abs(result.TotalCost-5000) > 1e-9 {
		t.Errorf("TotalCost = %.2f, want 5000", result.TotalCost)
	}
	if result.VAT != 0 {
		t.Errorf("VAT = %.4f, want 0 (exempt)", result.VAT)
	}
	// Break-even = total / weight = 5000 / 10 = 500
	if math.Abs(result.BreakEvenPrice-500) > 1e-9 {
		t.Errorf("BreakEvenPrice = %.2f, want 500", result.BreakEvenPrice)
	}
}

func TestTradeIn(t *testing.T) {
	spec := ProductSpec{
		GramWeight:   10,
		LaborFee:     300,
		BrandPremium: 200,
		Category:     tax.CategoryTradeIn,
	}
	policy := tax.DefaultPolicy()
	pricePerGram := 500.0
	oldGramWeight := 5.0
	deduction := 0.02

	result, err := TradeIn(spec, oldGramWeight, deduction, pricePerGram, policy)
	if err != nil {
		t.Fatalf("TradeIn failed: %v", err)
	}

	// Old gold value = 5 * 500 * (1 - 0.02) = 2450
	if math.Abs(result.OldGoldValue-2450) > 1e-9 {
		t.Errorf("OldGoldValue = %.2f, want 2450", result.OldGoldValue)
	}
	// Net cost should be less than total cost (credit applied)
	if result.NetCost >= result.TotalCost {
		t.Error("NetCost should be less than TotalCost (trade-in credit)")
	}
	if result.NetCost < 0 {
		t.Error("NetCost should be non-negative")
	}
}

func TestNegativeInputs_Rejected(t *testing.T) {
	policy := tax.DefaultPolicy()

	// Negative gram weight
	_, err := NewJewelry(ProductSpec{GramWeight: -1, LaborFee: 100, BrandPremium: 50, Category: tax.CategoryJewelry}, 500, policy)
	if err == nil {
		t.Fatal("expected error for negative gram weight")
	}

	// Negative labor fee
	_, err = NewJewelry(ProductSpec{GramWeight: 10, LaborFee: -50, BrandPremium: 50, Category: tax.CategoryJewelry}, 500, policy)
	if err == nil {
		t.Fatal("expected error for negative labor fee")
	}

	// Negative brand premium
	_, err = NewJewelry(ProductSpec{GramWeight: 10, LaborFee: 50, BrandPremium: -100, Category: tax.CategoryJewelry}, 500, policy)
	if err == nil {
		t.Fatal("expected error for negative brand premium")
	}

	// Negative price per gram
	_, err = NewJewelry(ProductSpec{GramWeight: 10, LaborFee: 50, BrandPremium: 100, Category: tax.CategoryJewelry}, -10, policy)
	if err == nil {
		t.Fatal("expected error for negative price per gram")
	}

	// Trade-in with negative old gram weight
	_, err = TradeIn(ProductSpec{GramWeight: 10, LaborFee: 50, BrandPremium: 100, Category: tax.CategoryTradeIn}, -5, 0.02, 500, policy)
	if err == nil {
		t.Fatal("expected error for negative old gram weight")
	}
}

func TestBreakEvenCalculation(t *testing.T) {
	// For gold bar: breakEven = totalCost / gramWeight
	totalCost := 5500.0
	gramWeight := 10.0
	be := breakEvenGoldBar(totalCost, gramWeight)
	if math.Abs(be-550) > 1e-9 {
		t.Errorf("breakEvenGoldBar = %.2f, want 550", be)
	}

	// Zero gram weight should return 0
	be = breakEvenGoldBar(1000, 0)
	if be != 0 {
		t.Errorf("breakEvenGoldBar with zero weight = %.2f, want 0", be)
	}
}

func TestCompareAll(t *testing.T) {
	spec := ProductSpec{
		GramWeight:   20,
		LaborFee:     400,
		BrandPremium: 600,
		Category:     tax.CategoryJewelry,
	}
	policy := tax.DefaultPolicy()
	pricePerGram := 600.0

	jewelry, tradeIn, bar, err := CompareAll(spec, 8, 0.02, pricePerGram, policy)
	if err != nil {
		t.Fatalf("CompareAll failed: %v", err)
	}

	if jewelry.Mode != "购新首饰" {
		t.Errorf("jewelry mode = %q", jewelry.Mode)
	}
	if tradeIn.Mode != "以旧换新" {
		t.Errorf("tradeIn mode = %q", tradeIn.Mode)
	}
	if bar.Mode != "金条投资" {
		t.Errorf("bar mode = %q", bar.Mode)
	}
	// Gold bar should have lowest cost per gram (no labor, no tax)
	if bar.CostPerGram >= jewelry.CostPerGram {
		t.Error("gold bar cost per gram should be less than jewelry")
	}
}

func TestRoundTo(t *testing.T) {
	v := RoundTo(3.14159, 2)
	if math.Abs(v-3.14) > 1e-9 {
		t.Errorf("RoundTo(3.14159, 2) = %.4f, want 3.14", v)
	}
	v = RoundTo(3.146, 2)
	if math.Abs(v-3.15) > 1e-9 {
		t.Errorf("RoundTo(3.146, 2) = %.4f, want 3.15", v)
	}
}
