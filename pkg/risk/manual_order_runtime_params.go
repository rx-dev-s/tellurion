package risk

// manual_order_runtime_params.go —— 两个手工单风险参数的运行期可换出值（ADR-055）。
//
// 背景：`risk.turnover.daily_fraction` 与 `risk.liquidity.participation_cap`
// 过去只在装配期从 yaml/env 解析（`cmd/analysis/manual_order_params.go`），
// 改值必须重启。ADR-055 把唯一真相移到 `quant.risk_param_changes`（只增），
// 由受控 HTTP 写面写入后**热换出**到本结构。
//
// 三条纪律：
//   - **0 = 未登记**（该门不适用），与配置层「缺键」同口径；不接受负数；
//   - 换出是整份替换（`atomic.Pointer`），读侧永远看到一份通过 `Validate` 的参数，
//     不存在「参与率已换、比例还是旧值」的中间态；
//   - 本类型只描述**数值**，不描述适用集 —— 门是否接线是启动期部署事实，
//     运行期改值不能让一道未接线的门变成适用（ADR-055 §5.3）。

import (
	"fmt"
	"math"
)

// ManualOrderRiskParams 是两个可运行期调整的手工单风险参数的生效值。
//
// 0 表示「本部署未登记该口径」（对应门不声明适用），不是「额度为 0」。
type ManualOrderRiskParams struct {
	// DailyFraction 是换手日账开账时冻结的日度比例（权益比例，(0,1]）。
	DailyFraction float64
	// ParticipationCap 是流动性门允许的单笔 ADT 参与率（(0,1]）。
	// 治理面 `parameter_bounds.participation_cap` 已登记时以治理值为准，
	// 本字段只是「治理值撤下后」的生效值。
	ParticipationCap float64
}

// Validate 校验两个参数：0（未登记）或落在 (0,1] 的有限值。
//
// 非法值不做静默回退 —— 「配了但配错」与「没配」必须长得不一样。
func (p ManualOrderRiskParams) Validate() error {
	if err := validateRuntimeFraction("risk.turnover.daily_fraction", p.DailyFraction); err != nil {
		return err
	}
	return validateRuntimeFraction("risk.liquidity.participation_cap", p.ParticipationCap)
}

func validateRuntimeFraction(key string, v float64) error {
	if v == 0 {
		// 0 = 未登记（该门不适用），与配置缺键同一语义。
		return nil
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 1 {
		return fmt.Errorf("risk: %s 必须落在 (0,1]（或 0 = 未登记），得到 %v", key, v)
	}
	return nil
}
