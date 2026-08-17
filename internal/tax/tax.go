// Package tax models the gold-industry tax policy: value-added tax (VAT)
// and consumption tax, with category-specific adjustments.
package tax

import (
	"errors"
	"fmt"
)

// Category classifies a gold product for tax purposes.
type Category int

const (
	// CategoryJewelry — gold jewelry subject to both VAT and consumption tax.
	CategoryJewelry Category = iota
	// CategoryGoldBar — investment gold bar, typically VAT-exempt.
	CategoryGoldBar
	// CategoryTradeIn — trade-in transaction with special rates.
	CategoryTradeIn
)

// String returns the Chinese label for the category.
func (c Category) String() string {
	switch c {
	case CategoryJewelry:
		return "购新首饰"
	case CategoryGoldBar:
		return "金条投资"
	case CategoryTradeIn:
		return "以旧换新"
	default:
		return "未知"
	}
}

// Policy holds the tax parameters for the "new policy" adjustment.
type Policy struct {
	// VATRate is the standard value-added tax rate (e.g. 0.13 for 13%).
	VATRate float64

	// ConsumptionTaxRate is the retail consumption tax rate for gold jewelry
	// (e.g. 0.05 for 5%).
	ConsumptionTaxRate float64

	// GoldBarVATExempt indicates whether investment gold bars are exempt from
	// VAT (standard policy in China for qualifying investment bars).
	GoldBarVATExempt bool

	// TradeInVATRate is the VAT rate applied to the *net* material difference
	// in a trade-in (often reduced or zero under the new policy).
	TradeInVATRate float64

	// TradeInConsumptionTaxRate is the consumption tax rate for trade-in
	// transactions (often zero since the original jewelry already bore the tax).
	TradeInConsumptionTaxRate float64

	// VATDeduction is a flat monetary deduction applied before computing VAT
	// (an adjustment item in the new policy).
	VATDeduction float64
}

// DefaultPolicy returns the baseline policy consistent with recent Chinese
// gold tax rules: 13% VAT, 5% consumption tax on jewelry, VAT-exempt
// investment gold bars, and reduced trade-in rates.
func DefaultPolicy() Policy {
	return Policy{
		VATRate:                   0.13,
		ConsumptionTaxRate:        0.05,
		GoldBarVATExempt:          true,
		TradeInVATRate:            0.00,
		TradeInConsumptionTaxRate: 0.00,
		VATDeduction:              0,
	}
}

// Validate checks that all rates are within [0, 1] and the deduction is non-negative.
func (p Policy) Validate() error {
	if p.VATRate < 0 || p.VATRate > 1 {
		return fmt.Errorf("tax: VATRate %.4f out of range [0, 1]", p.VATRate)
	}
	if p.ConsumptionTaxRate < 0 || p.ConsumptionTaxRate > 1 {
		return fmt.Errorf("tax: ConsumptionTaxRate %.4f out of range [0, 1]", p.ConsumptionTaxRate)
	}
	if p.TradeInVATRate < 0 || p.TradeInVATRate > 1 {
		return fmt.Errorf("tax: TradeInVATRate %.4f out of range [0, 1]", p.TradeInVATRate)
	}
	if p.TradeInConsumptionTaxRate < 0 || p.TradeInConsumptionTaxRate > 1 {
		return fmt.Errorf("tax: TradeInConsumptionTaxRate %.4f out of range [0, 1]", p.TradeInConsumptionTaxRate)
	}
	if p.VATDeduction < 0 {
		return errors.New("tax: VATDeduction must be non-negative")
	}
	return nil
}

// Breakdown shows the tax computation detail for a single line item.
type Breakdown struct {
	Base           float64 // pre-tax base
	VAT            float64
	ConsumptionTax float64
	Total          float64 // base + VAT + consumption tax
}

// Calculate computes the tax breakdown for a given pre-tax base and category.
// Consumption tax is computed on the base (ad valorem), and VAT is computed
// on (base + consumption tax) when consumption tax applies, per Chinese
// composite-tax rules.
func Calculate(base float64, policy Policy, category Category) Breakdown {
	bd := Breakdown{Base: base}

	switch category {
	case CategoryGoldBar:
		if policy.GoldBarVATExempt {
			bd.VAT = 0
		} else {
			taxable := base - policy.VATDeduction
			if taxable < 0 {
				taxable = 0
			}
			bd.VAT = taxable * policy.VATRate
		}
		bd.ConsumptionTax = 0
		bd.Total = base + bd.VAT

	case CategoryTradeIn:
		taxable := base - policy.VATDeduction
		if taxable < 0 {
			taxable = 0
		}
		bd.VAT = taxable * policy.TradeInVATRate
		bd.ConsumptionTax = base * policy.TradeInConsumptionTaxRate
		bd.Total = base + bd.VAT + bd.ConsumptionTax

	default: // CategoryJewelry
		bd.ConsumptionTax = base * policy.ConsumptionTaxRate
		vatBase := base + bd.ConsumptionTax - policy.VATDeduction
		if vatBase < 0 {
			vatBase = 0
		}
		bd.VAT = vatBase * policy.VATRate
		bd.Total = base + bd.VAT + bd.ConsumptionTax
	}

	return bd
}
