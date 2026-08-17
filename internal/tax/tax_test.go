package tax

import (
	"math"
	"testing"
)

func TestCalculate_Jewelry(t *testing.T) {
	policy := DefaultPolicy()
	base := 1000.0
	bd := Calculate(base, policy, CategoryJewelry)

	// Consumption tax = 1000 * 0.05 = 50
	if math.Abs(bd.ConsumptionTax-50.0) > 1e-9 {
		t.Errorf("ConsumptionTax = %.4f, want 50.0", bd.ConsumptionTax)
	}
	// VAT = (1000 + 50) * 0.13 = 136.5
	if math.Abs(bd.VAT-136.5) > 1e-9 {
		t.Errorf("VAT = %.4f, want 136.5", bd.VAT)
	}
	// Total = 1000 + 50 + 136.5 = 1186.5
	if math.Abs(bd.Total-1186.5) > 1e-9 {
		t.Errorf("Total = %.4f, want 1186.5", bd.Total)
	}
}

func TestCalculate_GoldBar(t *testing.T) {
	policy := DefaultPolicy()
	base := 5000.0
	bd := Calculate(base, policy, CategoryGoldBar)

	// Gold bar is VAT-exempt, no consumption tax.
	if bd.VAT != 0 {
		t.Errorf("VAT = %.4f, want 0 (exempt)", bd.VAT)
	}
	if bd.ConsumptionTax != 0 {
		t.Errorf("ConsumptionTax = %.4f, want 0", bd.ConsumptionTax)
	}
	if math.Abs(bd.Total-base) > 1e-9 {
		t.Errorf("Total = %.4f, want %.4f", bd.Total, base)
	}
}

func TestCalculate_GoldBarNotExempt(t *testing.T) {
	policy := DefaultPolicy()
	policy.GoldBarVATExempt = false
	base := 5000.0
	bd := Calculate(base, policy, CategoryGoldBar)

	// VAT = 5000 * 0.13 = 650
	if math.Abs(bd.VAT-650.0) > 1e-9 {
		t.Errorf("VAT = %.4f, want 650.0", bd.VAT)
	}
}

func TestCalculate_TradeIn(t *testing.T) {
	policy := DefaultPolicy()
	policy.TradeInVATRate = 0.05
	base := 800.0
	bd := Calculate(base, policy, CategoryTradeIn)

	// VAT = 800 * 0.05 = 40, consumption tax = 0 (default trade-in rate)
	if math.Abs(bd.VAT-40.0) > 1e-9 {
		t.Errorf("VAT = %.4f, want 40.0", bd.VAT)
	}
	if bd.ConsumptionTax != 0 {
		t.Errorf("ConsumptionTax = %.4f, want 0", bd.ConsumptionTax)
	}
}

func TestPolicy_Validate(t *testing.T) {
	policy := DefaultPolicy()
	if err := policy.Validate(); err != nil {
		t.Fatalf("default policy should be valid: %v", err)
	}

	policy.VATRate = -0.1
	if err := policy.Validate(); err == nil {
		t.Error("expected error for negative VAT rate")
	}

	policy = DefaultPolicy()
	policy.ConsumptionTaxRate = 1.5
	if err := policy.Validate(); err == nil {
		t.Error("expected error for consumption tax > 1")
	}
}

func TestCategory_String(t *testing.T) {
	if CategoryJewelry.String() != "购新首饰" {
		t.Errorf("CategoryJewelry.String() = %q", CategoryJewelry.String())
	}
	if CategoryGoldBar.String() != "金条投资" {
		t.Errorf("CategoryGoldBar.String() = %q", CategoryGoldBar.String())
	}
	if CategoryTradeIn.String() != "以旧换新" {
		t.Errorf("CategoryTradeIn.String() = %q", CategoryTradeIn.String())
	}
}
