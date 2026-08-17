// Package report formats the calculation results into human-readable tables
// and generates sensitivity conclusions.
package report

import (
	"fmt"
	"math"
	"strings"

	"goldcalc/internal/monte"
	"goldcalc/internal/scenario"
	"goldcalc/internal/stats"
	"goldcalc/internal/tax"
)

// ComparisonRow represents one row in the cost comparison table.
type ComparisonRow struct {
	Mode           string
	GramWeight     float64
	MaterialCost   float64
	LaborFee       float64
	BrandPremium   float64
	VAT            float64
	ConsumptionTax float64
	TotalCost      float64
	CostPerGram    float64
	BreakEvenPrice float64
}

// FromJewelryResult converts a CostResult into a ComparisonRow.
func FromJewelryResult(r scenario.CostResult) ComparisonRow {
	return ComparisonRow{
		Mode:           r.Mode,
		GramWeight:     r.GramWeight,
		MaterialCost:   r.MaterialCost,
		LaborFee:       r.LaborCost,
		BrandPremium:   r.BrandPremium,
		VAT:            r.VAT,
		ConsumptionTax: r.ConsumptionTax,
		TotalCost:      r.TotalCost,
		CostPerGram:    r.CostPerGram,
		BreakEvenPrice: r.BreakEvenPrice,
	}
}

// FromTradeInResult converts a TradeInResult into a ComparisonRow.
func FromTradeInResult(r scenario.TradeInResult) ComparisonRow {
	return ComparisonRow{
		Mode:           r.Mode,
		GramWeight:     r.GramWeight,
		MaterialCost:   r.MaterialCost,
		LaborFee:       r.LaborCost,
		BrandPremium:   r.BrandPremium,
		VAT:            r.VAT,
		ConsumptionTax: r.ConsumptionTax,
		TotalCost:      r.NetCost,
		CostPerGram:    scenario.RoundTo(r.NetCost/math.Max(r.GramWeight, 1), 2),
		BreakEvenPrice: r.NetBreakEvenPrice,
	}
}

// FormatComparisonTable renders the rows as an aligned text table.
func FormatComparisonTable(rows []ComparisonRow) string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("┌────────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┐\n")
	b.WriteString("│ 模式       │ 克重(g)  │ 材料成本 │ 工费     │ 品牌溢价 │ 增值税   │ 消费税   │ 总成本   │ 克均成本 │ 盈亏平衡 │\n")
	b.WriteString("├────────────┼──────────┼──────────┼──────────┼──────────┼──────────┼──────────┼──────────┼──────────┼──────────┤\n")
	for _, r := range rows {
		b.WriteString(fmt.Sprintf("│ %-10s │ %8.2f │ %8.2f │ %8.2f │ %8.2f │ %8.2f │ %8.2f │ %8.2f │ %8.2f │ %8.2f │\n",
			r.Mode, r.GramWeight, r.MaterialCost, r.LaborFee, r.BrandPremium,
			r.VAT, r.ConsumptionTax, r.TotalCost, r.CostPerGram, r.BreakEvenPrice))
	}
	b.WriteString("└────────────┴──────────┴──────────┴──────────┴──────────┴──────────┴──────────┴──────────┴──────────┴──────────┘\n")
	return b.String()
}

// SensitivityResult captures the conclusions of the sensitivity analysis.
type SensitivityResult struct {
	// JewelryFavorableMaxPrice is the price per gram above which the material
	// value of new jewelry catches up with the gold-bar equivalent — i.e. the
	// point where paying high labor is offset by price appreciation.
	JewelryFavorableMaxPrice float64

	// GoldBarFavorableMaxPrice is the price below which gold bars are strictly
	// better than jewelry (because high labor fee makes jewelry too expensive).
	GoldBarFavorableMaxPrice float64

	// LaborFeeThreshold is the maximum labor fee per gram at which jewelry and
	// gold bar break even at the current price.
	LaborFeeThreshold float64

	// ProbGain is the probability that gold appreciates over the simulation
	// horizon (from Monte Carlo).
	ProbGain float64

	// SimMeanFinal is the mean simulated price after one year.
	SimMeanFinal float64

	// SimP5 / SimP95 bound the 90% confidence interval for the future price.
	SimP5  float64
	SimP95 float64

	// Conclusion is the human-readable recommendation.
	Conclusion string
}

// AnalyseSensitivity compares jewelry vs. gold bar across price scenarios and
// produces actionable thresholds.
func AnalyseSensitivity(
	jewelry, bar scenario.CostResult,
	sim monte.SimResult,
	sum stats.Summary,
	policy tax.Policy,
) SensitivityResult {
	result := SensitivityResult{
		ProbGain:     sim.ProbGain,
		SimMeanFinal: sim.MeanFinal,
		SimP5:        sim.P5,
		SimP95:       sim.P95,
	}

	// Jewelry is "worth it" when the expected future material value exceeds the
	// total jewelry cost. That happens when future_price > jewelry.BreakEvenPrice.
	// We define JewelryFavorableMaxPrice as the break-even price — prices above
	// this make jewelry attractive relative to gold bars *in appreciation terms*.
	result.JewelryFavorableMaxPrice = jewelry.BreakEvenPrice

	// Gold bar is favorable when its break-even is lower than jewelry's
	// (i.e. lower price needed to recover cost = less risk).
	result.GoldBarFavorableMaxPrice = bar.BreakEvenPrice

	// Labor fee threshold: max labor fee per gram such that jewelry cost per
	// gram equals gold bar cost per gram.
	if jewelry.GramWeight > 0 {
		excess := bar.CostPerGram - (jewelry.MaterialCost / jewelry.GramWeight)
		if excess < 0 {
			excess = 0
		}
		result.LaborFeeThreshold = excess
	}

	// Build conclusion text.
	var sb strings.Builder
	sb.WriteString("\n=== 敏感性结论 ===\n")

	if sim.ProbGain >= 0.5 {
		sb.WriteString(fmt.Sprintf("• 蒙特卡洛模拟显示金价上涨概率为 %.1f%%，一年后均值约 %.2f 元/克。\n",
			sim.ProbGain*100, sim.MeanFinal))
	} else {
		sb.WriteString(fmt.Sprintf("• 蒙特卡洛模拟显示金价下跌概率为 %.1f%%，一年后均值约 %.2f 元/克。\n",
			(1-sim.ProbGain)*100, sim.MeanFinal))
	}

	sb.WriteString(fmt.Sprintf("• 90%%置信区间: [%.2f, %.2f] 元/克\n", sim.P5, sim.P95))

	if sim.MeanFinal > jewelry.BreakEvenPrice {
		sb.WriteString(fmt.Sprintf(
			"• 高工费首饰：当预期金价高于 %.2f 元/克时，首饰材料价值可覆盖总成本，值得购买；当前模拟均值 %.2f 已超过该阈值。\n",
			jewelry.BreakEvenPrice, sim.MeanFinal))
	} else {
		sb.WriteString(fmt.Sprintf(
			"• 高工费首饰：盈亏平衡价 %.2f 元/克高于模拟均值 %.2f，此时购买高工费首饰风险较大。\n",
			jewelry.BreakEvenPrice, sim.MeanFinal))
	}

	if sim.P5 < bar.BreakEvenPrice {
		sb.WriteString(fmt.Sprintf(
			"• 金条避险价值：模拟5%%分位 %.2f 低于金条盈亏平衡价 %.2f，存在亏损风险但幅度有限；当金价波动率较高时金条更具避险属性。\n",
			sim.P5, bar.BreakEvenPrice))
	} else {
		sb.WriteString(fmt.Sprintf(
			"• 金条避险价值：模拟5%%分位 %.2f 高于金条盈亏平衡价 %.2f，金条在当前情景下保本概率较高。\n",
			sim.P5, bar.BreakEvenPrice))
	}

	sb.WriteString(fmt.Sprintf(
		"• 工费临界值：每克工费不超过 %.2f 元时，首饰克均成本与金条持平；超过此值则金条更优。\n",
		result.LaborFeeThreshold))

	result.Conclusion = sb.String()
	return result
}

// FullReport bundles all outputs for the CLI to print.
type FullReport struct {
	StatsSummary    string
	ComparisonTable string
	Sensitivity     SensitivityResult
}

// FormatStatsSummary renders the statistical summary as text.
func FormatStatsSummary(s stats.Summary) string {
	var b strings.Builder
	b.WriteString("\n=== 金价统计分析 ===\n")
	b.WriteString(fmt.Sprintf("• 数据点数:       %d\n", s.TradingDays))
	b.WriteString(fmt.Sprintf("• 均值:           %.2f 元/克\n", s.Mean))
	b.WriteString(fmt.Sprintf("• 标准差:         %.2f\n", s.StdDev))
	b.WriteString(fmt.Sprintf("• 最低/最高:      %.2f / %.2f\n", s.Min, s.Max))
	b.WriteString(fmt.Sprintf("• 日波动率:       %.4f%%\n", s.DailyVolatility*100))
	b.WriteString(fmt.Sprintf("• 年化波动率:     %.2f%%\n", s.AnnualVolatility*100))
	b.WriteString(fmt.Sprintf("• 日均漂移:       %.6f\n", s.Drift))
	b.WriteString(fmt.Sprintf("• P5/P25/P50/P75/P95: %.2f / %.2f / %.2f / %.2f / %.2f\n",
		s.P5, s.P25, s.P50, s.P75, s.P95))
	b.WriteString(fmt.Sprintf("• 当前价历史分位: %.1f%%\n", s.CurrentPercentile*100))
	return b.String()
}

// Generate assembles the complete report from all computation results.
func Generate(
	s stats.Summary,
	rows []ComparisonRow,
	jewelry, bar scenario.CostResult,
	sim monte.SimResult,
	policy tax.Policy,
) FullReport {
	return FullReport{
		StatsSummary:    FormatStatsSummary(s),
		ComparisonTable: FormatComparisonTable(rows),
		Sensitivity:     AnalyseSensitivity(jewelry, bar, sim, s, policy),
	}
}

// String renders the full report as a single string.
func (f FullReport) String() string {
	var b strings.Builder
	b.WriteString(f.StatsSummary)
	b.WriteString(f.ComparisonTable)
	b.WriteString(f.Sensitivity.Conclusion)
	return b.String()
}
