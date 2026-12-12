package backtest

// F1 护栏：退出路径与进场共用同一套「当日可交易」判定。
//
// 审计 §3.1 的断点：
//   - 止损/止盈直接 `ExecuteTrade(..., nil)`，绕过跌停 / 停牌 / 成交量约束，
//     跌停日照样按跌停价「成交」；
//   - 期末强平在无有效价时用 pos.CurrentPrice 静默平仓 —— 把「不知道价格」
//     伪装成一笔真实成交。
//
// 新口径（D1）：跌停 / 零量 / 无当日 bar 一律顺延（止损）或保留持仓并显式
// 记入 run 级诊断（期末），绝不伪造成交。

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tellurion/pkg/backtest/tracker"
	"tellurion/pkg/domain"
	"tellurion/pkg/marketdata"
	"tellurion/pkg/risk"
)

var f1Day = time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

func f1Bar(symbol string, limitDown bool, volume float64) domain.OHLCV {
	return domain.OHLCV{
		Symbol: symbol, Date: f1Day,
		Open: 9, High: 9.2, Low: 8.8, Close: 9,
		Volume: volume, LimitDown: limitDown,
	}
}

// TestTradableBarForDate_Reasons 覆盖可交易性判定的四个分支。
func TestTradableBarForDate_Reasons(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		bars []domain.OHLCV
		want string
	}{
		{"无 bar", nil, "no_bar"},
		{"末根是旧 bar", []domain.OHLCV{f1Bar("A", false, 1e6)}, "stale_bar"},
		{"跌停", []domain.OHLCV{f1Bar("A", true, 1e6)}, "limit_down"},
		{"零成交量", []domain.OHLCV{f1Bar("A", false, 0)}, "zero_volume"},
	}
	// 旧 bar：把日期挪到前一天。
	cases[1].bars[0].Date = f1Day.AddDate(0, 0, -1)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mdc := map[string][]domain.OHLCV{"A": tc.bars}
			bar, reason := tradableBarForDate(mdc, "A", f1Day)
			assert.Nil(t, bar)
			assert.Equal(t, tc.want, reason)
		})
	}

	t.Run("可交易", func(t *testing.T) {
		mdc := map[string][]domain.OHLCV{"A": {f1Bar("A", false, 1e6)}}
		bar, reason := tradableBarForDate(mdc, "A", f1Day)
		require.NotNil(t, bar)
		assert.Empty(t, reason)
		assert.InDelta(t, 9.0, bar.Close, 1e-9)
	})
}

// TestForceCloseAllPositions_OnlyClosesTradablePositions 钉住期末强平：
//   - 可交易 → 正常平仓并成交；
//   - 跌停 / 零量 / 无当日 bar → 保留持仓，**不得**用 pos.CurrentPrice 兜底成交；
//   - 三条未平仓都进 run 级诊断（可审计）。
func TestForceCloseAllPositions_OnlyClosesTradablePositions(t *testing.T) {
	t.Parallel()

	tr := tracker.NewTracker(1_000_000, 0, 0, contracts.DefaultTradingConfig(), zerolog.Nop())
	open := func(sym string) {
		_, err := tr.ExecuteTrade(sym, cdom.DirectionLong, 100, 9, f1Day.AddDate(0, 0, -1), nil)
		require.NoError(t, err)
	}
	for _, sym := range []string{"OK.SH", "LIMIT.SH", "ZERO.SH", "GONE.SH"} {
		open(sym)
	}
	// T+1：开仓当日不可卖，跨一日后才允许期末强平。
	tr.AdvanceDay(f1Day)

	mdc := map[string][]domain.OHLCV{
		"OK.SH":    {f1Bar("OK.SH", false, 1e6)},
		"LIMIT.SH": {f1Bar("LIMIT.SH", true, 1e6)},
		"ZERO.SH":  {f1Bar("ZERO.SH", false, 0)},
		// GONE.SH 不在当日 marketDataCache：退市 / 长期停牌，无有效价。
	}
	prices := map[string]float64{}
	diag := newFillRunDiag()

	eng := &Engine{}
	eng.forceCloseAllPositions(
		&BacktestState{Tracker: tr}, mdc, prices, f1Day, diag, zerolog.Nop())

	assert.False(t, tr.HasPosition("OK.SH"), "可交易标的必须在期末平掉（仓位被清空）")
	var okClosed bool
	for _, trade := range tr.GetTrades() {
		if trade.Symbol == "OK.SH" && trade.Direction == cdom.DirectionClose {
			okClosed = true
		}
	}
	assert.True(t, okClosed, "可交易标的必须产生平仓成交")
	for _, sym := range []string{"LIMIT.SH", "ZERO.SH", "GONE.SH"} {
		pos, ok := tr.GetPosition(sym)
		require.True(t, ok, "%s 不可交易，持仓必须保留（不得伪造成交）", sym)
		assert.InDelta(t, 100.0, pos.Quantity, 1e-9)
		assert.Equal(t, 1, diag.unclosedAtEnd[sym], "%s 的未平仓必须进诊断", sym)
	}

	// 未平仓标的不得产生任何平仓成交。
	for _, trade := range tr.GetTrades() {
		if trade.Direction == cdom.DirectionClose {
			assert.Equal(t, "OK.SH", trade.Symbol, "只有可交易标的允许有平仓成交")
		}
	}
	assert.NotEmpty(t, diag.unclosedSample, "首个未平仓现场必须留样")
}

// TestProcessStopLosses_DefersLimitDownThenFillsNextDay 是 F1 的行为主腿：
// 跌停日不成交（不按跌停价伪造流动性），次日恢复可交易后同一止损事件成交。
func TestProcessStopLosses_DefersLimitDownThenFillsNextDay(t *testing.T) {
	const sym = "F1.SH"
	day1 := f1Day
	day2 := f1Day.AddDate(0, 0, 1)

	v := viper.New()
	v.Set("backtest.initial_capital", 1_000_000.0)
	v.Set("backtest.commission_rate", 0.0003)
	v.Set("backtest.slippage_rate", 0.0)
	prov := marketdata.NewInMemoryProvider()
	eng, err := NewEngine(v, prov, zerolog.Nop())
	require.NoError(t, err)
	rm, err := risk.NewRiskManager(risk.RiskManagerConfig{
		TargetVolatility: 0.15, MaxPositionWeight: 0.10, MinPositionWeight: 0.01,
		ATRPeriod: 14, BaseMultiplier: 2.0, BullMultiplier: 1.5, BearMultiplier: 1.5,
		SidewaysMultiplier: 1.5, TakeProfitMult: 3.0, VolLookbackDays: 60,
		AnnualizationFactor: 1.4142135623730951, FastMAPeriod: 50, SlowMAPeriod: 200,
		RegimeVolLookback: 120,
	}, zerolog.Nop())
	require.NoError(t, err)
	eng.SetRiskManager(rm)

	tr := tracker.NewTracker(1_000_000, 0.0003, 0, contracts.DefaultTradingConfig(), zerolog.Nop())
	state := &BacktestState{ID: "f1-stoploss", Tracker: tr, TargetPositions: map[string]*domain.TargetPosition{}}
	_, err = tr.ExecuteTrade(sym, cdom.DirectionLong, 100, 10, f1Day.AddDate(0, 0, -1), nil)
	require.NoError(t, err)
	tr.AdvanceDay(day1)

	diag := newFillRunDiag()
	limitBar := domain.OHLCV{Symbol: sym, Date: day1, Open: 9, High: 9, Low: 8.9, Close: 8.9, Volume: 1e6, LimitDown: true}
	regime := &cdom.MarketRegime{Trend: "sideways"}
	fills := eng.processStopLosses(context.Background(), state, nil,
		map[string]float64{sym: 8.9},
		map[string][]domain.OHLCV{sym: {limitBar}},
		nil, regime, day1, diag, zerolog.Nop())
	assert.Empty(t, fills, "跌停日不得产生止损成交")
	assert.True(t, tr.HasPosition(sym), "跌停日持仓必须保留")
	assert.Equal(t, 1, diag.stopLossDeferTot, "顺延必须记入诊断（可审计）")

	// 次日：价格仍在止损线下方，但恢复可交易（非跌停、有量）。
	tr.AdvanceDay(day2)
	normalBar := domain.OHLCV{Symbol: sym, Date: day2, Open: 8.9, High: 9.0, Low: 8.8, Close: 8.9, Volume: 1e6}
	fills = eng.processStopLosses(context.Background(), state, nil,
		map[string]float64{sym: 8.9},
		map[string][]domain.OHLCV{sym: {limitBar, normalBar}},
		nil, regime, day2, diag, zerolog.Nop())
	require.Len(t, fills, 1, "恢复可交易后同一止损应成交")
	assert.Equal(t, sym, fills[0].Symbol)
	assert.False(t, tr.HasPosition(sym), "止损成交后仓位应清空")
}

// TestF1_StopLossHaltedBarWithSameDayBuy 覆盖「停牌 + T+1」组合：
// 当日买入（T+1 冻结）且当日零成交量（停牌）时，止损不得成交，
// 持仓必须原样保留并记顺延诊断。
func TestF1_StopLossHaltedBarWithSameDayBuy(t *testing.T) {
	const sym = "F1T1.SH"

	v := viper.New()
	v.Set("backtest.initial_capital", 1_000_000.0)
	v.Set("backtest.commission_rate", 0.0003)
	v.Set("backtest.slippage_rate", 0.0)
	eng, err := NewEngine(v, marketdata.NewInMemoryProvider(), zerolog.Nop())
	require.NoError(t, err)
	rm, err := risk.NewRiskManager(risk.RiskManagerConfig{
		TargetVolatility: 0.15, MaxPositionWeight: 0.10, MinPositionWeight: 0.01,
		ATRPeriod: 14, BaseMultiplier: 2.0, BullMultiplier: 1.5, BearMultiplier: 1.5,
		SidewaysMultiplier: 1.5, TakeProfitMult: 3.0, VolLookbackDays: 60,
		AnnualizationFactor: 1.4142135623730951, FastMAPeriod: 50, SlowMAPeriod: 200,
		RegimeVolLookback: 120,
	}, zerolog.Nop())
	require.NoError(t, err)
	eng.SetRiskManager(rm)

	tr := tracker.NewTracker(1_000_000, 0.0003, 0, contracts.DefaultTradingConfig(), zerolog.Nop())
	state := &BacktestState{ID: "f1-halt-t1", Tracker: tr, TargetPositions: map[string]*domain.TargetPosition{}}
	// 当日买入：不 AdvanceDay，T+1 冻结仍在。
	_, err = tr.ExecuteTrade(sym, cdom.DirectionLong, 100, 10, f1Day, nil)
	require.NoError(t, err)

	halted := domain.OHLCV{Symbol: sym, Date: f1Day, Open: 8.9, High: 8.9, Low: 8.9, Close: 8.9, Volume: 0}
	diag := newFillRunDiag()
	fills := eng.processStopLosses(context.Background(), state, nil,
		map[string]float64{sym: 8.9},
		map[string][]domain.OHLCV{sym: {halted}},
		map[string]bool{sym: true},
		&cdom.MarketRegime{Trend: "sideways"}, f1Day, diag, zerolog.Nop())

	assert.Empty(t, fills, "停牌 + T+1 冻结时不得产生止损成交")
	assert.True(t, tr.HasPosition(sym), "持仓必须保留，不得伪造成交")
	assert.Equal(t, 1, diag.stopLossDeferTot, "顺延必须留痕（可审计）")
}

// TestF1_ForceCloseHasNoCurrentPriceFallback 源码守卫：期末强平不得再出现
// 「用 pos.CurrentPrice 兜底」的分支（审计原文要求）。
func TestF1_ForceCloseHasNoCurrentPriceFallback(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("engine_daily.go")
	require.NoError(t, err)
	src := string(raw)

	start := strings.Index(src, "func (e *Engine) forceCloseAllPositions(")
	require.GreaterOrEqual(t, start, 0)
	// 只取本函数体：到第一个「行首 }」为止（后面的注释仍会提到 CurrentPrice，
	// 那是 forceCloseDelisted 的旧口径，不属于本函数）。
	end := strings.Index(src[start:], "\n}\n")
	require.Greater(t, end, 0)
	body := src[start : start+end]

	assert.NotContains(t, body, "pos.CurrentPrice",
		"期末强平不得用 CurrentPrice 兜底：无有效价时应保留持仓并显式标记（D1）")
	assert.Contains(t, body, "recordUnclosedAtEnd",
		"未平仓必须记入 run 级诊断，而不是只打一行日志")
}
