package config

import (
	"testing"

	"goldcalc/internal/tax"
)

func TestParseFlags_Valid(t *testing.T) {
	args := []string{
		"-prices", "data.csv",
		"-grams", "15",
		"-labor", "400",
		"-premium", "600",
		"-vat", "0.13",
		"-consumption-tax", "0.05",
		"-sim-paths", "1000",
		"-seed", "123",
	}
	cfg, err := ParseFlags(args)
	if err != nil {
		t.Fatalf("ParseFlags failed: %v", err)
	}
	if cfg.PricesFile != "data.csv" {
		t.Errorf("PricesFile = %q, want data.csv", cfg.PricesFile)
	}
	if cfg.GramWeight != 15 {
		t.Errorf("GramWeight = %.2f, want 15", cfg.GramWeight)
	}
	if cfg.LaborFee != 400 {
		t.Errorf("LaborFee = %.2f, want 400", cfg.LaborFee)
	}
	if cfg.SimSeed != 123 {
		t.Errorf("SimSeed = %d, want 123", cfg.SimSeed)
	}
	if cfg.SimPaths != 1000 {
		t.Errorf("SimPaths = %d, want 1000", cfg.SimPaths)
	}
}

func TestParseFlags_Defaults(t *testing.T) {
	cfg, err := ParseFlags([]string{"-prices", "x.csv"})
	if err != nil {
		t.Fatalf("ParseFlags failed: %v", err)
	}
	if cfg.VATRate != 0.13 {
		t.Errorf("default VATRate = %.2f, want 0.13", cfg.VATRate)
	}
	if cfg.GoldBarVATExempt != true {
		t.Error("default GoldBarVATExempt should be true")
	}
	if cfg.SimSeed != 42 {
		t.Errorf("default SimSeed = %d, want 42", cfg.SimSeed)
	}
}

func TestValidate_MissingPrices(t *testing.T) {
	cfg := Default()
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing prices file")
	}
}

func TestValidate_NegativeGrams(t *testing.T) {
	cfg := Default()
	cfg.PricesFile = "x.csv"
	cfg.GramWeight = -5
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for negative gram weight")
	}
}

func TestValidate_NegativeLabor(t *testing.T) {
	cfg := Default()
	cfg.PricesFile = "x.csv"
	cfg.LaborFee = -100
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for negative labor fee")
	}
}

func TestToPolicy(t *testing.T) {
	cfg := Default()
	cfg.VATRate = 0.09
	cfg.ConsumptionTaxRate = 0.10
	cfg.GoldBarVATExempt = false

	policy := cfg.ToPolicy()
	if policy.VATRate != 0.09 {
		t.Errorf("VATRate = %.2f, want 0.09", policy.VATRate)
	}
	if policy.ConsumptionTaxRate != 0.10 {
		t.Errorf("ConsumptionTaxRate = %.2f, want 0.10", policy.ConsumptionTaxRate)
	}
	if policy.GoldBarVATExempt != false {
		t.Error("GoldBarVATExempt should be false")
	}
	if err := policy.Validate(); err != nil {
		t.Errorf("policy should be valid: %v", err)
	}
}

func TestDefaultPolicyMatchesTaxDefault(t *testing.T) {
	cfg := Default()
	policy := cfg.ToPolicy()
	defaultPolicy := tax.DefaultPolicy()
	if policy.VATRate != defaultPolicy.VATRate {
		t.Errorf("VATRate mismatch: %.2f vs %.2f", policy.VATRate, defaultPolicy.VATRate)
	}
	if policy.ConsumptionTaxRate != defaultPolicy.ConsumptionTaxRate {
		t.Errorf("ConsumptionTaxRate mismatch: %.2f vs %.2f", policy.ConsumptionTaxRate, defaultPolicy.ConsumptionTaxRate)
	}
}
