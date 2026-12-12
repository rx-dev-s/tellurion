package metrics

// F2 护栏：收益基准与指标边界。
//
// 审计 §3.2 的断点：总收益/年化用**首日权益**做分母，而首日权益已经含了
// 当天的盈亏与费用。账户首日下跌时全期收益被低估（实测 93.2 万 → 低估近
// 7 个点），首日上涨时则高估。新口径：基准 = 期初资金（initialCapital）。

import (
	"math"
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func f2PVs(values []float64, start time.Time, step time.Duration) []cdom.PortfolioValue {
	out := make([]cdom.PortfolioValue, 0, len(values))
	for i, v := range values {
		out = append(out, cdom.PortfolioValue{Date: start.Add(time.Duration(i) * step), TotalValue: v})
	}
	return out
}

func TestF2_TotalReturnUsesInitialCapital(t *testing.T) {
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	// 首日从 100 万亏到 90 万，期末回到 100 万：真实总收益 = 0。
	pvs := f2PVs([]float64{900_000, 950_000, 1_000_000}, start, 24*time.Hour)

	res := GenerateBacktestResult(pvs, nil, 0, start, pvs[len(pvs)-1].Date, 1_000_000)
	assert.InDelta(t, 0.0, res.TotalReturn, 1e-12,
		"总收益必须以期初资金为分母；用首日权益 90 万会算成 +11.1%%")

	// 首日涨到 110 万、期末仍是 110 万：真实总收益 = +10%。
	pvs2 := f2PVs([]float64{1_100_000, 1_100_000}, start, 24*time.Hour)
	res2 := GenerateBacktestResult(pvs2, nil, 0, start, pvs2[len(pvs2)-1].Date, 1_000_000)
	assert.InDelta(t, 0.10, res2.TotalReturn, 1e-12,
		"首日上涨不得把收益从总收益里剃掉")
}

func TestF2_AnnualizedConsistentWithDateSpan(t *testing.T) {
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	// 恰好一年（365.25 天），期初 100 万 → 期末 110 万。
	end := start.Add(time.Duration(365.25 * 24 * float64(time.Hour)))
	pvs := []cdom.PortfolioValue{
		{Date: start, TotalValue: 1_000_000},
		{Date: end, TotalValue: 1_100_000},
	}
	res := GenerateBacktestResult(pvs, nil, 0, start, end, 1_000_000)

	assert.InDelta(t, 0.10, res.TotalReturn, 1e-9)
	assert.InDelta(t, 0.10, res.AnnualReturn, 1e-4,
		"一年期年化必须与总收益同量级（同一日期跨度、同一基准）")
}

func TestF2_ZeroVolatilityRatiosAreZero(t *testing.T) {
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	values := make([]float64, 20)
	for i := range values {
		values[i] = 1_000_000
	}
	pvs := f2PVs(values, start, 24*time.Hour)

	rets := CalculateReturns(pvs)
	require.NotEmpty(t, rets)
	for _, r := range rets {
		assert.InDelta(t, 0.0, r, 1e-12)
	}
	assert.Zero(t, CalculateSharpeRatio(rets, 0.03), "零波动 ⇒ Sharpe 无定义 ⇒ 0，不得放大出荒谬值")
	assert.Zero(t, CalculateSortinoRatio(rets, 0.03), "零下行 ⇒ Sortino 无定义 ⇒ 0")
	assert.Zero(t, calculateVolatility(rets))

	res := GenerateBacktestResult(pvs, nil, 0.03, start, pvs[len(pvs)-1].Date, 1_000_000)
	assert.Zero(t, res.SharpeRatio)
	assert.Zero(t, res.SortinoRatio)
	assert.Zero(t, res.TotalReturn)
}

func TestF2_WinRateBoundaries(t *testing.T) {
	day1 := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 3)

	t.Run("无交易", func(t *testing.T) {
		m := CalculateTradeMetrics(nil, nil, 1_000_000)
		assert.Zero(t, m.TotalTrades)
		assert.Zero(t, m.WinRate)
		assert.Zero(t, m.LoseTrades)
	})

	t.Run("全赢", func(t *testing.T) {
		trades := []cdom.Trade{
			{Symbol: "A", Direction: cdom.DirectionLong, Quantity: 10, Price: 10, Timestamp: day1},
			{Symbol: "A", Direction: cdom.DirectionClose, Quantity: 10, Price: 12, Timestamp: day2},
		}
		m := CalculateTradeMetrics(trades, nil, 1_000_000)
		assert.Equal(t, 1, m.TotalTrades)
		assert.Equal(t, 1, m.WinTrades)
		assert.Zero(t, m.LoseTrades)
		assert.InDelta(t, 1.0, m.WinRate, 1e-12)
	})

	t.Run("全亏", func(t *testing.T) {
		trades := []cdom.Trade{
			{Symbol: "A", Direction: cdom.DirectionLong, Quantity: 10, Price: 10, Timestamp: day1},
			{Symbol: "A", Direction: cdom.DirectionClose, Quantity: 10, Price: 9, Timestamp: day2},
		}
		m := CalculateTradeMetrics(trades, nil, 1_000_000)
		assert.Equal(t, 1, m.TotalTrades)
		assert.Zero(t, m.WinTrades)
		assert.Equal(t, 1, m.LoseTrades)
		assert.Zero(t, m.WinRate)
	})

	t.Run("持平不算赢", func(t *testing.T) {
		trades := []cdom.Trade{
			{Symbol: "A", Direction: cdom.DirectionLong, Quantity: 10, Price: 10, Timestamp: day1},
			{Symbol: "A", Direction: cdom.DirectionClose, Quantity: 10, Price: 10, Timestamp: day2},
		}
		m := CalculateTradeMetrics(trades, nil, 1_000_000)
		assert.Zero(t, m.WinTrades, "净盈亏为 0 不得计入赢")
		assert.Equal(t, 1, m.LoseTrades, "持平归入非赢（分母保留，胜率不被抬高）")
	})
}

func TestF2_CalmarSignConvention(t *testing.T) {
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Duration(365.25 * 24 * float64(time.Hour)))
	pvs := []cdom.PortfolioValue{
		{Date: start, TotalValue: 1_000_000},
		{Date: end, TotalValue: 900_000},
	}
	res := GenerateBacktestResult(pvs, nil, 0, start, end, 1_000_000)

	assert.InDelta(t, -0.10, res.TotalReturn, 1e-9)
	assert.InDelta(t, -0.10, res.MaxDrawdown, 1e-9, "回撤口径：负值")
	require.False(t, math.IsNaN(res.CalmarRatio) || math.IsInf(res.CalmarRatio, 0))
	assert.Less(t, res.CalmarRatio, 0.0, "亏损年份的 Calmar 必须为负（年化收益 / |回撤|）")
}
