package risk

// manual_order_runtime_params_test.go —— 两个手工单风险参数的热换出判据（ADR-055）。
//
// 三条必须同时成立：
//   - 参与率换出后**下一次裁决**就用新值（pass reason 点名新参与率）；
//   - 日度比例换出后**当日账已开账**仍沿用冻结口径（新比例自下一交易日起生效）；
//   - 当日账已按旧口径冻结（本进程还没开过账）⇒ 用冻结值重试一次而不是拒单。

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// liquidityChain 装配一条只含流动性门的手工单链（参与率 0.1）。
func liquidityChain(t *testing.T) *OrderChain {
	t.Helper()
	preset, err := ManualOrderPresetWith(GateLiquidity)
	require.NoError(t, err)
	chain, err := NewOrderChain(OrderChainConfig{
		Bounds:  clipperBounds(),
		Presets: []GatePreset{preset},
	})
	require.NoError(t, err)
	return chain
}

func liquidityRequest() OrderChainRequest {
	req := manualRequest()
	req.ADT = 1e6
	req.ADTAsOf = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	return req
}

func TestManualOrderRuntimeParams_HotSwapParticipationCapImmediate(t *testing.T) {
	t.Parallel()

	chain := liquidityChain(t)

	before, err := chain.Evaluate(liquidityRequest())
	require.NoError(t, err)
	liquidity, ok := before.Assessment(GateLiquidity)
	require.True(t, ok)
	assert.Equal(t, GateStatusPass, liquidity.Status)
	assert.Contains(t, liquidity.Reason, "participation=0.1@",
		"初始参与率必须来自构造期 Bounds")

	require.NoError(t, chain.ApplyManualOrderRiskParams(ManualOrderRiskParams{
		ParticipationCap: 0.25,
	}))
	assert.InDelta(t, 0.25, chain.ManualOrderRiskParams().ParticipationCap, 1e-12)

	after, err := chain.Evaluate(liquidityRequest())
	require.NoError(t, err)
	liquidity, ok = after.Assessment(GateLiquidity)
	require.True(t, ok)
	assert.Equal(t, GateStatusPass, liquidity.Status)
	assert.Contains(t, liquidity.Reason, "participation=0.25@",
		"换出后下一次裁决必须用新参与率（不是构造期快照）")
}

func TestManualOrderRuntimeParams_DailyFractionAppliesNextTradingDay(t *testing.T) {
	t.Parallel()

	ledger := &fakeTurnoverLedger{reading: turnoverReading(0)}
	chain := manualChainWithTurnover(t, ledger)

	day1 := turnoverRequest()
	decision, err := chain.Evaluate(day1)
	require.NoError(t, err)
	assert.True(t, decision.Allowed, decision.Reason)
	require.Len(t, ledger.calls, 1)
	assert.InDelta(t, 0.2, ledger.calls[0].DailyFraction, 1e-12)

	require.NoError(t, chain.ApplyManualOrderRiskParams(ManualOrderRiskParams{
		DailyFraction: 0.5,
	}))

	// 当日账已开账 ⇒ 仍用冻结口径 0.2（改值不追溯当日，否则会撞 ErrDayAlreadyOpened）。
	decision, err = chain.Evaluate(day1)
	require.NoError(t, err)
	assert.True(t, decision.Allowed, decision.Reason)
	require.Len(t, ledger.calls, 2)
	assert.InDelta(t, 0.2, ledger.calls[1].DailyFraction, 1e-12,
		"当日已开账时必须沿用冻结比例")

	// 下一交易日 ⇒ 用新值 0.5。
	day2 := turnoverRequest()
	day2.Freshness.DecisionTime = turnoverTestDay.AddDate(0, 0, 1)
	_, err = chain.Evaluate(day2)
	require.NoError(t, err)
	require.Len(t, ledger.calls, 3)
	assert.InDelta(t, 0.5, ledger.calls[2].DailyFraction, 1e-12,
		"新交易日必须使用运行期换出的比例")
}

// frozenTurnoverLedger 第一次调用返回「当日已按 0.2 冻结」，之后按入参读回。
type frozenTurnoverLedger struct {
	calls []TurnoverDayRequest
	done  bool
}

func (f *frozenTurnoverLedger) EnsureDay(_ context.Context, req TurnoverDayRequest) (TurnoverDayReading, error) {
	f.calls = append(f.calls, req)
	if !f.done {
		f.done = true
		return TurnoverDayReading{}, &TurnoverDayFrozenError{Reading: TurnoverDayReading{
			Day: turnoverTestDay, Equity: 1e6, DailyFraction: 0.2, Used: 0,
		}}
	}
	return TurnoverDayReading{
		Day: req.TradeDate, Equity: req.Equity, DailyFraction: req.DailyFraction, Used: 0,
	}, nil
}

func TestManualOrderRuntimeParams_FrozenDayKeepsFrozenFraction(t *testing.T) {
	t.Parallel()

	ledger := &frozenTurnoverLedger{}
	chain := manualChainWithTurnover(t, ledger)
	require.NoError(t, chain.ApplyManualOrderRiskParams(ManualOrderRiskParams{DailyFraction: 0.5}))

	decision, err := chain.Evaluate(turnoverRequest())
	require.NoError(t, err)
	assert.True(t, decision.Allowed,
		"当日账已按旧口径冻结不是拒单理由：应回退到冻结口径（ADR-055 §5.2）：%s", decision.Reason)
	require.Len(t, ledger.calls, 2)
	assert.InDelta(t, 0.5, ledger.calls[0].DailyFraction, 1e-12, "第一次用运行期新值试开账")
	assert.InDelta(t, 0.2, ledger.calls[1].DailyFraction, 1e-12, "撞到冻结后必须用冻结口径重试")
}

func TestManualOrderRuntimeParams_RejectsIllegalParams(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		params ManualOrderRiskParams
	}{
		{"比例为 0 以外的负数", ManualOrderRiskParams{DailyFraction: -0.1}},
		{"比例大于 1", ManualOrderRiskParams{DailyFraction: 1.1}},
		{"参与率大于 1", ManualOrderRiskParams{ParticipationCap: 1.5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			chain := liquidityChain(t)
			err := chain.ApplyManualOrderRiskParams(tc.params)
			require.Error(t, err, "非法参数不得换出")
			assert.InDelta(t, 0.1, chain.ManualOrderRiskParams().ParticipationCap, 1e-12,
				"换出失败必须保留旧值")
		})
	}

	// 0 = 未登记，与配置缺键同口径。
	require.NoError(t, ManualOrderRiskParams{}.Validate())
}

func TestManualOrderRuntimeParams_GateWiredIsStartupFact(t *testing.T) {
	t.Parallel()

	chain := liquidityChain(t)
	assert.True(t, chain.GateWired(GateLiquidity))
	assert.False(t, chain.GateWired(GateTurnover),
		"未装配账本的链不得声称换手门已接线（适用集是启动期事实）")
	var nilChain *OrderChain
	assert.False(t, nilChain.GateWired(GateLiquidity))
}
