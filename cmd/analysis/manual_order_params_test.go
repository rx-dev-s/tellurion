package main

// CORE-V2-W5-V42-MANUAL-ORDER-SOURCES 后端腿的判据（2026-12-16）：
//
//   A. shipped 配置真的登记了两个键，且解析出的默认值就是注释里写的保守值；
//   B. env 覆盖压过 yaml（运维在不改文件的情况下调整）；
//   C. 显式非法值按既有约定**拒绝**（不静默回落默认值）；删键 = 不登记（0），不是「无约束」；
//   D. 换手账户解析：显式 account_id 优先，未配置时取 BROKER_ACCOUNT_ID，两者都空则不接线；
//   E. 用 shipped 默认值驱动闸门链，越限必须拒单（证明默认值不是装饰）。

import (
	"context"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/risk"
)

// clearManualOrderEnv 把两个参数的 env 覆盖清空（viper 把空 env 当作「没设」）。
func clearManualOrderEnv(t *testing.T) {
	t.Helper()
	t.Setenv("RISK_TURNOVER_DAILY_FRACTION", "")
	t.Setenv("RISK_LIQUIDITY_PARTICIPATION_CAP", "")
	t.Setenv(brokerAccountIDEnv, "")
}

// A. shipped 默认值生效：键存在，解析结果等于配置注释里的保守值。
func TestManualOrderRiskParams_ShippedDefaults(t *testing.T) {
	clearManualOrderEnv(t)

	params, err := resolveManualOrderRiskParams(wiredLikeLoadConfig(t))
	require.NoError(t, err)

	assert.InDelta(t, 0.2, params.DailyFraction, 1e-12,
		"config/analysis-service.yaml 的 risk.turnover.daily_fraction 默认值变了：改它必须同批改本判据与台账")
	assert.InDelta(t, 0.1, params.ParticipationCap, 1e-12,
		"config/analysis-service.yaml 的 risk.liquidity.participation_cap 默认值变了：改它必须同批改本判据与台账")

	// 键真的在 yaml 里（不是只靠 env/代码兜底）——否则「登记两个键」这件事不成立。
	raw := viper.New()
	raw.SetConfigFile(shippedAnalysisConfig(t))
	raw.SetConfigType("yaml")
	require.NoError(t, raw.ReadInConfig())
	assert.True(t, raw.IsSet(riskTurnoverDailyFractionKey), "yaml 没有登记 %s", riskTurnoverDailyFractionKey)
	assert.True(t, raw.IsSet(riskLiquidityParticipationCapKey), "yaml 没有登记 %s", riskLiquidityParticipationCapKey)
}

// B. env 覆盖压过 yaml。
func TestManualOrderRiskParams_EnvOverrides(t *testing.T) {
	clearManualOrderEnv(t)
	t.Setenv("RISK_TURNOVER_DAILY_FRACTION", "0.05")
	t.Setenv("RISK_LIQUIDITY_PARTICIPATION_CAP", "0.02")

	params, err := resolveManualOrderRiskParams(wiredLikeLoadConfig(t))
	require.NoError(t, err)
	assert.InDelta(t, 0.05, params.DailyFraction, 1e-12, "env 没有覆盖 yaml 的日换手比例")
	assert.InDelta(t, 0.02, params.ParticipationCap, 1e-12, "env 没有覆盖 yaml 的参与率上限")
}

// C. 非法值拒绝；缺键 = 未登记（0），不是「无约束」；viper 缺省不是 NaN/Inf 的天堂。
func TestManualOrderRiskParams_RejectsIllegal(t *testing.T) {
	for _, tc := range []struct {
		key   string
		value float64
	}{
		{riskTurnoverDailyFractionKey, 0},
		{riskTurnoverDailyFractionKey, -0.1},
		{riskTurnoverDailyFractionKey, 1.5},
		{riskLiquidityParticipationCapKey, 0},
		{riskLiquidityParticipationCapKey, -1},
		{riskLiquidityParticipationCapKey, 2},
	} {
		v := viper.New()
		v.Set(tc.key, tc.value)
		_, err := resolveManualOrderRiskParams(v)
		require.Error(t, err, "%s=%v 必须拒绝（不静默回落默认值）", tc.key, tc.value)
		assert.Contains(t, err.Error(), tc.key)
	}

	params, err := resolveManualOrderRiskParams(viper.New())
	require.NoError(t, err)
	assert.Zero(t, params.DailyFraction, "缺键 = 本部署未登记日换手口径，不是「无约束」")
	assert.Zero(t, params.ParticipationCap, "缺键 = 本部署未登记参与率上限，不是「参与率无限」")
}

// D. 换手账户解析：显式配置优先；未配置时取 broker 账户；两者都空则不接线。
func TestManualOrderRiskParams_TurnoverAccount(t *testing.T) {
	v := viper.New()
	v.Set(riskTurnoverAccountIDKey, " acc-config ")
	account, explicit := resolveTurnoverAccount(v, "acc-broker")
	assert.Equal(t, "acc-config", account, "显式 account_id 必须优先（且去空白）")
	assert.True(t, explicit)

	account, explicit = resolveTurnoverAccount(viper.New(), "acc-broker")
	assert.Equal(t, "acc-broker", account, "未配置 account_id 时取订单实际报送账户")
	assert.False(t, explicit)

	account, _ = resolveTurnoverAccount(viper.New(), "")
	assert.Empty(t, account, "两个来源都空必须返回空串（调用方据此不接线，不编账户）")
}

// fixedTurnoverLedger 是换手账读面的桩：返回一份确定的当日读数。
type fixedTurnoverLedger struct {
	reading risk.TurnoverDayReading
}

func (f fixedTurnoverLedger) EnsureDay(context.Context, risk.TurnoverDayRequest) (risk.TurnoverDayReading, error) {
	return f.reading, nil
}

// manualOrderChainWithDefaults 用 shipped 默认值装配手工单链（只接换手 + 流动性）。
func manualOrderChainWithDefaults(t *testing.T, params manualOrderRiskParams, used float64) *risk.OrderChain {
	t.Helper()

	bounds, err := risk.ManualOrderBounds(risk.BuiltinPolicy())
	require.NoError(t, err)
	require.Zero(t, bounds.ParticipationCap, "前提：出厂 policy 未登记参与率，默认值才该生效")
	bounds.ParticipationCap = params.ParticipationCap

	preset, err := risk.ManualOrderPresetWith(risk.GateTurnover, risk.GateLiquidity)
	require.NoError(t, err)

	const equity = 1e6
	day := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	chain, err := risk.NewOrderChain(risk.OrderChainConfig{
		Bounds: bounds,
		TurnoverLedger: fixedTurnoverLedger{reading: risk.TurnoverDayReading{
			Day: day, Equity: equity, DailyFraction: params.DailyFraction, Used: used,
		}},
		TurnoverAccountID:     "acc-test",
		TurnoverDailyFraction: params.DailyFraction,
		Presets:               []risk.GatePreset{preset},
	})
	require.NoError(t, err)
	return chain
}

// E. 默认值下越限必须拒单：换手与流动性各一条。
func TestManualOrderDefaults_OverLimitRejected(t *testing.T) {
	clearManualOrderEnv(t)
	params, err := resolveManualOrderRiskParams(wiredLikeLoadConfig(t))
	require.NoError(t, err)

	req := func() risk.OrderChainRequest {
		return risk.OrderChainRequest{
			Source:       risk.SourceManualOrder,
			Symbol:       "600000.SH",
			TargetWeight: 0.01, // 1e6 × 1% = 10,000 元
			Leverage:     risk.ManualOrderLeverage,
			Price:        10,
			Equity:       1e6,
			Freshness: risk.FreshnessObservation{
				DecisionTime: time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC),
			},
		}
	}

	t.Run("换手：已用 199,000 / 上限 200,000 ⇒ 本单 10,000 超剩余额度", func(t *testing.T) {
		chain := manualOrderChainWithDefaults(t, params, 199_000)
		decision, err := chain.Evaluate(req())
		require.NoError(t, err)
		assert.False(t, decision.Allowed, "默认日换手比例下超限必须拒单")
		assert.Equal(t, risk.GateTurnover, decision.Gate)
		assert.Contains(t, decision.Reason, "剩余")
	})

	t.Run("流动性：ADT=50 股 × 0.1 = 5 股 ⇒ 100 股被裁到 5 股（超限不静默放行）", func(t *testing.T) {
		chain := manualOrderChainWithDefaults(t, params, 0)
		r := req()
		r.ADT = 50
		r.ADTAsOf = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
		decision, err := chain.Evaluate(r)
		require.NoError(t, err)
		require.True(t, decision.Allowed, "裁剪类门不整体拒单，但必须留下裁剪结论")
		assert.True(t, decision.Clip.Clipped, "超过默认参与率上限必须被裁，不得原样放行")
		assert.InDelta(t, 5, decision.Clip.Quantity, 1e-9, "可执行量必须是 ADT × 默认参与率上限")
	})

	t.Run("流动性：ADT=5 股 × 0.1 = 0 股 ⇒ 裁后不足 1 股，拒单", func(t *testing.T) {
		chain := manualOrderChainWithDefaults(t, params, 0)
		r := req()
		r.ADT = 5
		r.ADTAsOf = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
		decision, err := chain.Evaluate(r)
		require.NoError(t, err)
		assert.False(t, decision.Allowed, "默认参与率上限下不可行的单必须拒")
		assert.Equal(t, risk.GateLiquidity, decision.Gate)
		assert.Contains(t, decision.Reason, "参与率")
	})
}
