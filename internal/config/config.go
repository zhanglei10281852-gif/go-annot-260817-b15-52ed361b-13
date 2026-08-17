// Package config parses and validates command-line flags for the goldcalc CLI.
package config

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"goldcalc/internal/tax"
)

// Config holds all parameters for a single computation run.
type Config struct {
	PricesFile         string
	GramWeight         float64
	LaborFee           float64
	BrandPremium       float64
	OldGramWeight      float64
	TradeInDeduction   float64
	PricePerGram       float64 // override; if 0, uses latest from data
	VATRate            float64
	ConsumptionTaxRate float64
	GoldBarVATExempt   bool
	MAPeriod           int
	SimPaths           int
	SimDays            int
	SimSeed            int64
	TradingDays        int
	CacheDir           string
	UseCache           bool
	OutputFile         string
	MaxJumpPct         float64
	IQRFactor          float64
	fs                 *flag.FlagSet
}

// Default returns a Config with sensible defaults.
func Default() Config {
	return Config{
		GramWeight:         10,
		LaborFee:           300,
		BrandPremium:       500,
		OldGramWeight:      5,
		TradeInDeduction:   0.02,
		VATRate:            0.13,
		ConsumptionTaxRate: 0.05,
		GoldBarVATExempt:   true,
		MAPeriod:           20,
		SimPaths:           5000,
		SimDays:            252,
		SimSeed:            42,
		TradingDays:        252,
		CacheDir:           ".goldcalc-cache",
		UseCache:           true,
		MaxJumpPct:         0.15,
		IQRFactor:          1.5,
	}
}

// ParseFlags parses command-line flags into a Config.
func ParseFlags(args []string) (*Config, error) {
	fs := flag.NewFlagSet("goldcalc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	cfg := Default()

	fs.StringVar(&cfg.PricesFile, "prices", "", "path to daily gold price CSV file (required)")
	fs.Float64Var(&cfg.GramWeight, "grams", cfg.GramWeight, "gram weight of the product")
	fs.Float64Var(&cfg.LaborFee, "labor", cfg.LaborFee, "total labor fee in currency")
	fs.Float64Var(&cfg.BrandPremium, "premium", cfg.BrandPremium, "total brand premium in currency")
	fs.Float64Var(&cfg.OldGramWeight, "old-grams", cfg.OldGramWeight, "old gold gram weight for trade-in")
	fs.Float64Var(&cfg.TradeInDeduction, "trade-deduction", cfg.TradeInDeduction, "trade-in deduction rate [0,1]")
	fs.Float64Var(&cfg.PricePerGram, "price", 0, "override price per gram (0 = use latest from data)")
	fs.Float64Var(&cfg.VATRate, "vat", cfg.VATRate, "VAT rate [0,1]")
	fs.Float64Var(&cfg.ConsumptionTaxRate, "consumption-tax", cfg.ConsumptionTaxRate, "consumption tax rate [0,1]")
	fs.BoolVar(&cfg.GoldBarVATExempt, "goldbar-vat-exempt", cfg.GoldBarVATExempt, "whether investment gold bars are VAT-exempt")
	fs.IntVar(&cfg.MAPeriod, "ma-period", cfg.MAPeriod, "moving-average window in days")
	fs.IntVar(&cfg.SimPaths, "sim-paths", cfg.SimPaths, "number of Monte Carlo paths")
	fs.IntVar(&cfg.SimDays, "sim-days", cfg.SimDays, "number of trading days to simulate")
	fs.Int64Var(&cfg.SimSeed, "seed", cfg.SimSeed, "fixed random seed for reproducibility")
	fs.IntVar(&cfg.TradingDays, "trading-days", cfg.TradingDays, "trading days per year for annualisation")
	fs.StringVar(&cfg.CacheDir, "cache-dir", cfg.CacheDir, "cache directory for resumable computation")
	fs.BoolVar(&cfg.UseCache, "cache", cfg.UseCache, "enable/disable cache for resumable computation")
	fs.StringVar(&cfg.OutputFile, "output", "", "write report to file (empty = stdout)")
	fs.Float64Var(&cfg.MaxJumpPct, "max-jump", cfg.MaxJumpPct, "max day-over-day jump fraction for cleaning")
	fs.Float64Var(&cfg.IQRFactor, "iqr-factor", cfg.IQRFactor, "IQR multiplier for outlier detection")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	cfg.fs = fs
	return &cfg, nil
}

// Validate checks that the config is internally consistent.
func (c *Config) Validate() error {
	if c.PricesFile == "" {
		return errors.New("config: -prices flag is required")
	}
	if c.GramWeight < 0 {
		return fmt.Errorf("config: gram weight %.2f is negative", c.GramWeight)
	}
	if c.LaborFee < 0 {
		return fmt.Errorf("config: labor fee %.2f is negative", c.LaborFee)
	}
	if c.BrandPremium < 0 {
		return fmt.Errorf("config: brand premium %.2f is negative", c.BrandPremium)
	}
	if c.OldGramWeight < 0 {
		return fmt.Errorf("config: old gram weight %.2f is negative", c.OldGramWeight)
	}
	if c.TradeInDeduction < 0 || c.TradeInDeduction > 1 {
		return fmt.Errorf("config: trade-in deduction %.4f out of range [0,1]", c.TradeInDeduction)
	}
	if c.VATRate < 0 || c.VATRate > 1 {
		return fmt.Errorf("config: VAT rate %.4f out of range [0,1]", c.VATRate)
	}
	if c.ConsumptionTaxRate < 0 || c.ConsumptionTaxRate > 1 {
		return fmt.Errorf("config: consumption tax rate %.4f out of range [0,1]", c.ConsumptionTaxRate)
	}
	if c.MAPeriod <= 0 {
		return errors.New("config: moving-average period must be positive")
	}
	if c.SimPaths <= 0 {
		return errors.New("config: simulation paths must be positive")
	}
	if c.SimDays <= 0 {
		return errors.New("config: simulation days must be positive")
	}
	if c.TradingDays <= 0 {
		return errors.New("config: trading days must be positive")
	}
	return nil
}

// ToPolicy converts the tax-related config fields into a tax.Policy.
func (c *Config) ToPolicy() tax.Policy {
	return tax.Policy{
		VATRate:                   c.VATRate,
		ConsumptionTaxRate:        c.ConsumptionTaxRate,
		GoldBarVATExempt:          c.GoldBarVATExempt,
		TradeInVATRate:            0,
		TradeInConsumptionTaxRate: 0,
		VATDeduction:              0,
	}
}

// Usage prints the help text.
func (c *Config) Usage() {
	if c.fs != nil {
		c.fs.Usage()
	}
}
