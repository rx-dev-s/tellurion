package risk

// overnight_limits.go —— 隔夜降级的**运行期生效限额覆盖层**（A 路线，
// CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）。
//
// 三条纪律（与 `manual_order_runtime_params.go` 同一套换出语义）：
//   - **快照仍是 base**：`ApplyPolicy` 是 `Policy` 的唯一写入口；本文件的覆盖层
//     单独存放，两者互不覆盖。生效上限 = `base.MaxPositionWeight × CapMultiplier`
//     （halt ⇒ 0），**不把 0 写进 `Policy`**（`Policy.Validate` /
//     `Bounds.ValidateWeightLeverage` 的 (0,1] 定义不动）。
//   - **只对决策自己的 trading_day 生效**：跨日自动回到快照值，不永久收紧；
//     比当前覆盖层更旧的交易日被拒（迟到的重放不得把今天已收紧的上限放开）。
//   - **幂等基于 base × multiplier**：重放只重算同一个乘积，不基于「当前生效值」
//     累乘，因此连续 apply 不会二次收紧。

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// tradingDayZone 是 A 股交易日历的民用日期口径（CST，无夏令时）。
//
// 用固定时区而不是 `LoadLocation("Asia/Shanghai")`：容器里没有 tzdata 时
// 后者会失败，而交易日只关心「当前是哪一天」，固定 +08:00 已足够且可复现。
var tradingDayZone = time.FixedZone("CST", 8*60*60)

// TradingDayOf 返回 t 所属的交易日标签（YYYY-MM-DD，CST）。
//
// 决策表与运行期覆盖层都按这个标签对齐，避免「UTC 日期 vs 本地日期」在
// 跨零点时给出两个答案。
func TradingDayOf(t time.Time) string {
	return t.In(tradingDayZone).Format("2006-01-02")
}

// OvernightLimit 是一次已被持久化的盘前降级决策在运行期的投影。
//
// 它是**决策身份 + 结果**，不是审计记录（审计仍在 orchestration
// `run.run_evidence`）；字段与 `storage.OvernightDecision` 一一对应。
type OvernightLimit struct {
	JobKind             string
	TradingDay          string // YYYY-MM-DD（CST）
	Posture             string // degrade / halt
	CapMultiplier       float64
	ThresholdSetVersion string
	TriggeredBy         string
	RecordedAt          time.Time
}

// Validate 检查覆盖层自洽；非法值不做静默回退（「配了但配错」必须响亮）。
func (l OvernightLimit) Validate() error {
	if strings.TrimSpace(l.JobKind) == "" {
		return fmt.Errorf("risk: overnight limit 缺少 job_kind")
	}
	if _, err := time.Parse("2006-01-02", l.TradingDay); err != nil {
		return fmt.Errorf("risk: overnight limit trading_day 必须是 YYYY-MM-DD，得到 %q", l.TradingDay)
	}
	if strings.TrimSpace(l.ThresholdSetVersion) == "" {
		return fmt.Errorf("risk: overnight limit 缺少 threshold_set_version（没有版本号的降级不可审计）")
	}
	if strings.TrimSpace(l.TriggeredBy) == "" {
		return fmt.Errorf("risk: overnight limit 缺少 triggered_by（降级必须可追溯）")
	}
	if l.RecordedAt.IsZero() {
		return fmt.Errorf("risk: overnight limit 缺少 recorded_at")
	}
	switch l.Posture {
	case OvernightConservativeHalt:
		if l.CapMultiplier != 0 {
			return fmt.Errorf("risk: overnight limit posture=halt 时乘数必须为 0，得到 %v", l.CapMultiplier)
		}
	case OvernightConservativeDegrade:
		if math.IsNaN(l.CapMultiplier) || math.IsInf(l.CapMultiplier, 0) ||
			l.CapMultiplier <= 0 || l.CapMultiplier > 1 {
			return fmt.Errorf("risk: overnight limit posture=degrade 时乘数必须落在 (0,1]，得到 %v", l.CapMultiplier)
		}
	default:
		return fmt.Errorf("risk: overnight limit 未知姿态 %q（只接受 halt / degrade）", l.Posture)
	}
	return nil
}

// AppliesOn 判断该决策是否覆盖 day（YYYY-MM-DD）。
func (l OvernightLimit) AppliesOn(day string) bool { return l.TradingDay == day }

// EffectiveRiskLimits 是「快照 base + 隔夜覆盖层」的合成结果（只读快照）。
//
// 它同时给出 base 的 hash 与覆盖层字段：只看 base hash 无法回答「今天的生效上限
// 为什么不是快照值」，只看覆盖层又不知道它盖在哪一版快照上 —— 两列必须一起读。
type EffectiveRiskLimits struct {
	BaseSource            string
	BaseRiskRulesHash     string
	BaseMaxPositionWeight float64

	OvernightActive              bool
	OvernightJobKind             string
	OvernightTradingDay          string
	OvernightPosture             string
	OvernightCapMultiplier       float64
	OvernightThresholdSetVersion string
	OvernightTriggeredBy         string

	// EffectiveMaxPositionWeight 是当前（对买单）生效的单票权重上限。
	// halt ⇒ 0；覆盖层不属于今天 ⇒ 等于 base。
	EffectiveMaxPositionWeight float64
}

// ApplyOvernightLimit 换出运行期覆盖层（只影响 CheckOrder 的买单权重闸门）。
//
// 语义：
//   - 先 `Validate`，失败一律不改当前覆盖层；
//   - **不**触碰 `Policy`（快照 base 仍由 `ApplyPolicy` 独占），因此快照热刷新
//     与降级可以各自换出、互不覆盖；
//   - 拒绝比当前覆盖层更旧的 `trading_day`：迟到的昨日重放不得放开今天已收紧的
//     上限（那是静默扩大敞口）。
func (r *StandardRiskEngine) ApplyOvernightLimit(limit OvernightLimit) error {
	if r == nil {
		return fmt.Errorf("risk: ApplyOvernightLimit 需要非 nil 的 StandardRiskEngine")
	}
	if err := limit.Validate(); err != nil {
		return err
	}
	if current := r.overnight.Load(); current != nil && current.TradingDay > limit.TradingDay {
		return fmt.Errorf("risk: overnight limit 拒绝更旧的交易日 %s（当前已生效 %s）—— 迟到的重放不得放开已收紧的上限",
			limit.TradingDay, current.TradingDay)
	}
	r.overnight.Store(&limit)
	return nil
}

// OvernightLimit 返回当前覆盖层（值拷贝 + 是否存在）。
func (r *StandardRiskEngine) OvernightLimit() (OvernightLimit, bool) {
	if r == nil {
		return OvernightLimit{}, false
	}
	if l := r.overnight.Load(); l != nil {
		return *l, true
	}
	return OvernightLimit{}, false
}

// EffectiveLimits 返回 now 时点「快照 base + 隔夜覆盖层」的合成结果。
func (r *StandardRiskEngine) EffectiveLimits(now time.Time) EffectiveRiskLimits {
	if r == nil {
		return EffectiveRiskLimits{}
	}
	return r.effectiveLimitsFor(r.Policy(), now)
}

// effectiveLimitsFor 用调用方传入的同一份 policy 计算合成结果（一次裁决只取一次
// 快照，见 CheckOrder 的注释）。
func (r *StandardRiskEngine) effectiveLimitsFor(policy Policy, now time.Time) EffectiveRiskLimits {
	out := EffectiveRiskLimits{
		BaseSource:                 policy.Source,
		BaseRiskRulesHash:          policy.RiskRulesHash,
		BaseMaxPositionWeight:      policy.Config.MaxPositionWeight,
		EffectiveMaxPositionWeight: policy.Config.MaxPositionWeight,
	}
	limit, ok := r.OvernightLimit()
	if !ok || !limit.AppliesOn(TradingDayOf(now)) {
		// 没有覆盖层，或覆盖层属于另一个交易日（跨日恢复）：回快照值。
		return out
	}
	out.OvernightActive = true
	out.OvernightJobKind = limit.JobKind
	out.OvernightTradingDay = limit.TradingDay
	out.OvernightPosture = limit.Posture
	out.OvernightCapMultiplier = limit.CapMultiplier
	out.OvernightThresholdSetVersion = limit.ThresholdSetVersion
	out.OvernightTriggeredBy = limit.TriggeredBy
	// 幂等的全部秘密：永远从 base 重新乘，不在当前生效值上累乘。
	out.EffectiveMaxPositionWeight = policy.Config.MaxPositionWeight * limit.CapMultiplier
	return out
}

// currentTime 是裁决用的时钟（测试可在包内替换）。
func (r *StandardRiskEngine) currentTime() time.Time {
	if r != nil && r.now != nil {
		return r.now()
	}
	return time.Now()
}
