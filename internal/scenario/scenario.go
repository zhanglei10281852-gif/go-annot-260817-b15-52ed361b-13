// Package scenario computes the after-tax total cost and break-even point for
// three gold purchase modes: new jewelry, trade-in, and gold-bar investment.
package scenario

import (
	"errors"
	"fmt"
	"math"

	"goldcalc/internal/tax"
)

// ProductSpec describes the product the consumer is considering.
type ProductSpec struct {
	GramWeight   float64 // grams
	LaborFee     float64 // total labor fee in currency
	BrandPremium float64 // total brand premium in currency
	Category     tax.Category
}

// Validate ensures all physical and monetary inputs are non-negative and
// meaningful. A zero gram weight is allowed only for pure-fee comparison but
// negative values are always rejected.
func (s ProductSpec) Validate() error {
	if s.GramWeight < 0 {
		return fmt.Errorf("scenario: gram weight %.2f is negative", s.GramWeight)
	}
	if s.LaborFee < 0 {
		return fmt.Errorf("scenario: labor fee %.2f is negative", s.LaborFee)
	}
	if s.BrandPremium < 0 {
		return fmt.Errorf("scenario: brand premium %.2f is negative", s.BrandPremium)
	}
	return nil
}

// MaterialCost returns the gold material cost at the given price per gram.
func (s ProductSpec) MaterialCost(pricePerGram float64) float64 {
	return s.GramWeight * pricePerGram
}

// PreTaxTotal returns the sum of material cost, labor fee, and brand premium.
func (s ProductSpec) PreTaxTotal(pricePerGram float64) float64 {
	return s.MaterialCost(pricePerGram) + s.LaborFee + s.BrandPremium
}

// CostResult captures the full cost decomposition for one purchase mode.
type CostResult struct {
	Mode           string
	Category       tax.Category
	GramWeight     float64
	PricePerGram   float64
	MaterialCost   float64
	LaborCost      float64
	BrandPremium   float64
	PreTaxTotal    float64
	VAT            float64
	ConsumptionTax float64
	TotalCost      float64
	CostPerGram    float64
	BreakEvenPrice float64
}

// TradeInResult extends CostResult with trade-in specific fields.
type TradeInResult struct {
	CostResult
	OldGramWeight     float64
	OldGoldValue      float64
	TradeInDeduction  float64 // deduction rate applied to old gold (e.g. 0.02)
	NetMaterialCost   float64
	NetCost           float64
	NetBreakEvenPrice float64
}

// NewJewelry computes the full after-tax cost for purchasing new jewelry.
func NewJewelry(spec ProductSpec, pricePerGram float64, policy tax.Policy) (CostResult, error) {
	if err := spec.Validate(); err != nil {
		return CostResult{}, err
	}
	if pricePerGram < 0 {
		return CostResult{}, fmt.Errorf("scenario: price per gram %.2f is negative", pricePerGram)
	}

	mat := spec.MaterialCost(pricePerGram)
	pre := mat + spec.LaborFee + spec.BrandPremium
	bd := tax.Calculate(pre, policy, tax.CategoryJewelry)

	result := CostResult{
		Mode:           "购新首饰",
		Category:       tax.CategoryJewelry,
		GramWeight:     spec.GramWeight,
		PricePerGram:   pricePerGram,
		MaterialCost:   mat,
		LaborCost:      spec.LaborFee,
		BrandPremium:   spec.BrandPremium,
		PreTaxTotal:    pre,
		VAT:            bd.VAT,
		ConsumptionTax: bd.ConsumptionTax,
		TotalCost:      bd.Total,
	}
	result.CostPerGram = costPerGram(result.TotalCost, spec.GramWeight)
	result.BreakEvenPrice = breakEvenJewelry(spec, pricePerGram, result.TotalCost)
	return result, nil
}

// GoldBar computes the after-tax cost for investment gold bar purchase.
// Investment bars carry only the material cost plus a small spread; labor fee
// and brand premium are typically zero but the API accepts them for flexibility.
func GoldBar(spec ProductSpec, pricePerGram float64, policy tax.Policy) (CostResult, error) {
	if err := spec.Validate(); err != nil {
		return CostResult{}, err
	}
	if pricePerGram < 0 {
		return CostResult{}, fmt.Errorf("scenario: price per gram %.2f is negative", pricePerGram)
	}

	mat := spec.MaterialCost(pricePerGram)
	pre := mat + spec.LaborFee + spec.BrandPremium
	bd := tax.Calculate(pre, policy, tax.CategoryGoldBar)

	result := CostResult{
		Mode:           "金条投资",
		Category:       tax.CategoryGoldBar,
		GramWeight:     spec.GramWeight,
		PricePerGram:   pricePerGram,
		MaterialCost:   mat,
		LaborCost:      spec.LaborFee,
		BrandPremium:   spec.BrandPremium,
		PreTaxTotal:    pre,
		VAT:            bd.VAT,
		ConsumptionTax: bd.ConsumptionTax,
		TotalCost:      bd.Total,
	}
	result.CostPerGram = costPerGram(result.TotalCost, spec.GramWeight)
	result.BreakEvenPrice = breakEvenGoldBar(result.TotalCost, spec.GramWeight)
	return result, nil
}

// TradeIn computes the after-tax cost for exchanging old gold for new jewelry.
// oldGramWeight is the weight of the consumer's existing gold; tradeInDeduction
// is the percentage deduction the store applies to the old gold value (e.g.
// 0.02 for 2% wear-and-tear deduction).
func TradeIn(
	spec ProductSpec,
	oldGramWeight, tradeInDeduction, pricePerGram float64,
	policy tax.Policy,
) (TradeInResult, error) {
	if err := spec.Validate(); err != nil {
		return TradeInResult{}, err
	}
	if oldGramWeight < 0 {
		return TradeInResult{}, fmt.Errorf("scenario: old gram weight %.2f is negative", oldGramWeight)
	}
	if tradeInDeduction < 0 || tradeInDeduction > 1 {
		return TradeInResult{}, fmt.Errorf("scenario: trade-in deduction %.4f out of range [0, 1]", tradeInDeduction)
	}
	if pricePerGram < 0 {
		return TradeInResult{}, fmt.Errorf("scenario: price per gram %.2f is negative", pricePerGram)
	}

	// New jewelry cost
	newMat := spec.MaterialCost(pricePerGram)
	pre := newMat + spec.LaborFee + spec.BrandPremium
	bd := tax.Calculate(pre, policy, tax.CategoryTradeIn)

	// Old gold credit
	oldGoldValue := oldGramWeight * pricePerGram * (1 - tradeInDeduction)

	netMat := newMat - oldGoldValue
	if netMat < 0 {
		netMat = 0
	}

	totalCost := bd.Total
	netCost := totalCost - oldGoldValue
	if netCost < 0 {
		netCost = 0
	}

	result := TradeInResult{
		CostResult: CostResult{
			Mode:           "以旧换新",
			Category:       tax.CategoryTradeIn,
			GramWeight:     spec.GramWeight,
			PricePerGram:   pricePerGram,
			MaterialCost:   newMat,
			LaborCost:      spec.LaborFee,
			BrandPremium:   spec.BrandPremium,
			PreTaxTotal:    pre,
			VAT:            bd.VAT,
			ConsumptionTax: bd.ConsumptionTax,
			TotalCost:      totalCost,
		},
		OldGramWeight:    oldGramWeight,
		OldGoldValue:     oldGoldValue,
		TradeInDeduction: tradeInDeduction,
		NetMaterialCost:  netMat,
		NetCost:          netCost,
	}
	result.CostResult.CostPerGram = costPerGram(totalCost, spec.GramWeight)
	result.CostResult.BreakEvenPrice = breakEvenJewelry(spec, pricePerGram, totalCost)
	result.NetBreakEvenPrice = breakEvenGoldBar(netCost, spec.GramWeight)
	return result, nil
}

// breakEvenGoldBar returns the price per gram at which selling the bar recovers
// the total cost: breakEven = totalCost / gramWeight.
func breakEvenGoldBar(totalCost, gramWeight float64) float64 {
	if gramWeight <= 0 {
		return 0
	}
	return totalCost / gramWeight
}

// breakEvenJewelry returns the price per gram at which the material value of
// the jewelry equals the total purchase cost — i.e. the gold price at which the
// buyer breaks even if they were to scrap the jewelry.
func breakEvenJewelry(spec ProductSpec, pricePerGram, totalCost float64) float64 {
	if spec.GramWeight <= 0 {
		return 0
	}
	// At break-even: gramWeight * P = totalCost - laborFee - brandPremium
	// (labor and premium are sunk costs that don't contribute to scrap value)
	return (totalCost - spec.LaborFee - spec.BrandPremium) / spec.GramWeight
}

// costPerGram returns the total cost divided by gram weight, or 0 if weight is
// zero.
func costPerGram(totalCost, gramWeight float64) float64 {
	if gramWeight <= 0 {
		return 0
	}
	return totalCost / gramWeight
}

// CompareAll computes the three scenarios and returns them in a fixed order.
func CompareAll(
	spec ProductSpec,
	oldGramWeight, tradeInDeduction, pricePerGram float64,
	policy tax.Policy,
) (CostResult, TradeInResult, CostResult, error) {
	jewelry, err := NewJewelry(spec, pricePerGram, policy)
	if err != nil {
		return CostResult{}, TradeInResult{}, CostResult{}, err
	}
	tradeIn, err := TradeIn(spec, oldGramWeight, tradeInDeduction, pricePerGram, policy)
	if err != nil {
		return CostResult{}, TradeInResult{}, CostResult{}, err
	}
	bar, err := GoldBar(ProductSpec{
		GramWeight:   spec.GramWeight,
		LaborFee:     0,
		BrandPremium: 0,
		Category:     tax.CategoryGoldBar,
	}, pricePerGram, policy)
	if err != nil {
		return CostResult{}, TradeInResult{}, CostResult{}, err
	}
	return jewelry, tradeIn, bar, nil
}

// RoundTo rounds a value to the given number of decimal places.
func RoundTo(v float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(v*pow) / pow
}

// ErrZeroPrice is returned when a zero price is used where a positive price is
// required.
var ErrZeroPrice = errors.New("scenario: price per gram must be positive")
