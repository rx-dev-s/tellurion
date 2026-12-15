package main

// 手工单两个可配风险参数的后端默认值解析（CORE-V2-W5-V42-MANUAL-ORDER-SOURCES
// 后端腿，2026-12-16）。
//
// 两个键与既有代码/设计口径一一对应，不新增概念：
//   - `risk.turnover.daily_fraction`：换手日账开账时冻结的日度比例（权益比例，
//     (0,1]）。见 ADR-046 补篇 §12.4。
//   - `risk.liquidity.participation_cap`：流动性门允许的单笔 ADT 参与率（(0,1]）。
//     治理面 `parameter_bounds.participation_cap` 登记时**治理面优先**，这里只是
//     未登记时的后端默认值。见 ADR-046 补篇 §12.5。
//
// 默认值为什么取这两个数（保守值，依据写进 config/analysis-service.yaml 注释）：
//   - daily_fraction 0.2：日成交名义额 ≤ 当日权益 20%，约等于 5 个交易日走完
//     一遍全仓；对单人自托管研究账户明显低于「随手交易」的水平，超限即拒。
//   - participation_cap 0.1：单笔 ≤ 20 日中位 ADT 的 10%，与 NT 侧车 K14 的
//     `DEFAULT_D_MAX`（nt-sidecar/sidecar/runspec.py）= 0.10 同一口径。
//
// 语义边界（不伪装）：
//   - 键存在才生效；显式非法值（≤0 / >1 / NaN / Inf）⇒ 装配期失败，不静默回落默认值；
//   - 键不在配置里 ⇒ 该参数为 0（= 本部署没有登记这个口径，门不声明适用），
//     与 2026-12-01「未登记 ≠ 无限」的裁决一致；
//   - 换手是账户级口径：账户身份优先取 `risk.turnover.account_id`，未配置时取
//     订单实际报送账户 `BROKER_ACCOUNT_ID`（不是编一个默认账户）；两者都空 ⇒
//     换手门不接线。

import (
	"fmt"
	"math"
	"strings"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"

	"tellurion/pkg/storage"
)

const (
	// 三个键名是外部契约（运维/UI 后续单要用），改动必须同步 config 与台账。
	riskTurnoverDailyFractionKey     = "risk.turnover.daily_fraction"
	riskTurnoverAccountIDKey         = "risk.turnover.account_id"
	riskLiquidityParticipationCapKey = "risk.liquidity.participation_cap"

	// brokerAccountIDEnv 是订单实际报送账户的 env（pkg/brokerhttp.NewTraderFromEnv
	// 拼 broker 通道时同样读它）。换手账户默认取它，而不是编一个账户名。
	brokerAccountIDEnv = "BROKER_ACCOUNT_ID"
)

// manualOrderRiskParams 是两个手工单风险参数的生效值；0 = 本部署未登记该口径。
type manualOrderRiskParams struct {
	DailyFraction    float64
	ParticipationCap float64
}

// resolveManualOrderRiskParams 读取并校验两个参数。
//
// 非法值按既有约定拒绝（装配期失败），不做「悄悄回退默认值」—— 那会让
// 「配了但配错」与「没配」在日志上长得一模一样。
func resolveManualOrderRiskParams(v *viper.Viper) (manualOrderRiskParams, error) {
	var params manualOrderRiskParams
	if v == nil {
		return params, nil
	}
	if v.IsSet(riskTurnoverDailyFractionKey) {
		fraction := v.GetFloat64(riskTurnoverDailyFractionKey)
		if !positiveFinite(fraction) || fraction > 1 {
			return manualOrderRiskParams{}, fmt.Errorf(
				"analysis: %s 必须落在 (0,1]，得到 %v —— 配置非法直接拒绝启动（不静默回落默认值）",
				riskTurnoverDailyFractionKey, fraction)
		}
		params.DailyFraction = fraction
	}
	if v.IsSet(riskLiquidityParticipationCapKey) {
		cap := v.GetFloat64(riskLiquidityParticipationCapKey)
		if !positiveFinite(cap) || cap > 1 {
			return manualOrderRiskParams{}, fmt.Errorf(
				"analysis: %s 必须落在 (0,1]，得到 %v —— 配置非法直接拒绝启动（不静默回落默认值）",
				riskLiquidityParticipationCapKey, cap)
		}
		params.ParticipationCap = cap
	}
	return params, nil
}

// resolveTurnoverAccount 返回换手账的账户作用域与「是否显式配置」。
//
// 优先级：`risk.turnover.account_id`（显式部署事实）> `BROKER_ACCOUNT_ID`
// （订单实际报送账户）。第二个来源不是「默认账户」：换手是账户级口径，而本进程
// 能下的手工单只可能落在这个 broker 账户上；两者都空 ⇒ 返回空串，调用方据此
// 不接线（空账户不得当默认账户）。
func resolveTurnoverAccount(v *viper.Viper, brokerAccountID string) (string, bool) {
	if v != nil && v.IsSet(riskTurnoverAccountIDKey) {
		return strings.TrimSpace(v.GetString(riskTurnoverAccountIDKey)), true
	}
	return strings.TrimSpace(brokerAccountID), false
}

// positiveFinite 是 (0,+∞) 的有限值判定（NaN / ±Inf 都不算）。
func positiveFinite(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// logManualOrderRiskParamSources 逐参数点名启动期的生效来源（ADR-055 D2）。
//
// 启动日志是运维面回答「这个值从哪来」的唯一读面：治理面 / 库覆盖 / 配置种子 /
// 未登记必须分得清，否则读者会把种子默认值当成治理裁决。
func logManualOrderRiskParamSources(
	logger zerolog.Logger,
	seeds manualOrderRiskParams,
	governanceCap float64,
	latest map[string]storage.RiskParamChange,
) {
	turnoverSource := "not_registered"
	if override := storedRiskParamValue(latest, storage.RiskParamKeyTurnoverDailyFraction); override != nil {
		turnoverSource = "runtime_override"
	} else if seeds.DailyFraction > 0 {
		turnoverSource = "config_seed"
	}
	participationSource := "not_registered"
	storedCap := storedRiskParamValue(latest, storage.RiskParamKeyLiquidityParticipationCap)
	switch {
	case governanceCap > 0:
		participationSource = "governance"
	case storedCap != nil:
		participationSource = "runtime_override"
	case seeds.ParticipationCap > 0:
		participationSource = "config_seed"
	}
	effective := effectiveManualOrderRiskParams(seeds, governanceCap, latest)
	logger.Info().
		Float64("daily_fraction", effective.DailyFraction).
		Str("daily_fraction_source", turnoverSource).
		Float64("participation_cap", effective.ParticipationCap).
		Str("participation_cap_source", participationSource).
		Str("turnover_config_key", riskTurnoverDailyFractionKey).
		Str("participation_config_key", riskLiquidityParticipationCapKey).
		Msg("manual-order risk params resolved (ADR-055: governance > runtime_override > config_seed > not_registered)")
	if governanceCap > 0 && storedCap != nil && *storedCap != governanceCap {
		logger.Warn().
			Float64("governance_participation_cap", governanceCap).
			Float64("runtime_participation_cap", *storedCap).
			Msg("参与率上限以治理面登记值为准；库内运行期覆盖已保存但不生效（治理面优先，ADR-055 D2）")
	}
	if participationSource == "config_seed" {
		logger.Warn().
			Float64("participation_cap", seeds.ParticipationCap).
			Str("config_key", riskLiquidityParticipationCapKey).
			Msg("参与率上限使用配置种子默认值（治理面未登记、库内无覆盖）—— 默认值是保守取值，不是治理裁决")
	}
}
