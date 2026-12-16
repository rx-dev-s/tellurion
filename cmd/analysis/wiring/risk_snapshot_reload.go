package wiring

// risk_snapshot_reload.go —— CORE-RISK-SNAPSHOT-RELOAD（方案 B）：
// 用 risk 仓**已有**的 `POST /api/risk/resolve` 做内容寻址轮询，运行期把新快照
// 原子换进同步裁决闸门（`risk.StandardRiskEngine`）。
//
// ─── 为什么是轮询，而不是 risk 推过来 ────────────────────────────────
// risk 侧今天没有「快照已更新」的推送端点（`tellurion-risk:docs/api-schema.md`
// 明写外部推送通道未落地），而 `resolve {ruleset:"latest"}` 的语义正好够用：
// 它从当前 active revisions 构建快照并**按内容寻址**返回（active 集没变 ⇒ 同一个
// `risk_rules_hash`，写入幂等）。于是「轮询 + 比 hash」= 无变化时零成本、
// 有变化时拿到一份完整且自洽的快照 —— 不需要新增 risk 端点，也不动 contracts。
//
// ─── 失败语义（硬约束）──────────────────────────────────────────────
// 非 200 / 超时 / 解析失败 / hash 不符 / 换出被拒 ⇒ **保留旧快照**并打 error 日志
// （带 `consecutive_failures` 与当前生效的 hash）。绝不清空 policy，绝不退回
// `risk.BuiltinPolicy()`：那等于「risk 挂了就静默换成出厂限额」，比不刷新更危险。
// 启动期仍按 `LoadRiskPolicy` 的 fail-closed 口径：取不到快照就拒绝启动。
//
// ─── 配置（`risk_service.*`）────────────────────────────────────────
//   - `snapshot_reload_interval`：**默认 0 = 关闭**（行为与接线前一致：启动期
//     加载一次）。> 0 才启动轮询，单位是 Go duration（`30s` / `5m`）；
//     < 1s 视为配置错误（启动失败）—— 1 毫秒级轮询会把 risk 打穿。
//   - 复用 `resolve_enabled` / `resolve_url` / `resolve_token` /
//     `resolve_timeout`：与启动期取快照是同一个端点、同一张凭证。
//
// ─── 明确不做 ───────────────────────────────────────────────────────
// 不重建 `risk.RiskManager`（仓位计算 / 止损 / regime 的 14 个限额仍是装配期
// 快照）：它的子组件在构造时就持有配置值，运行期换配置等于让一个正在跑的
// run 中途换数值口径。本单只换「订单报送前裁决」这一层（CheckOrder），
// 它本身就是逐笔现算、无跨笔状态。手工单硬边界（`ManualOrderBounds`）同理
// 仍是启动期快照，见 TASKS 的重开条件。

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"

	"tellurion/pkg/risk"
)

// minRiskSnapshotReloadInterval 是轮询间隔下限（防止把 risk 打成忙轮询）。
const minRiskSnapshotReloadInterval = time.Second

// RiskPolicyGate 是轮询器唯一需要的能力面（生产实现 = `*risk.StandardRiskEngine`）。
//
// 为什么是接口而不是具体类型：轮询器只做「读当前 hash」与「换出一份已验证的
// policy」两件事，把它钉在具体类型上会让测试必须构造整条装配链。
type RiskPolicyGate interface {
	// Policy 返回当前生效的限额（读侧要能回答「换没换」）。
	Policy() risk.Policy
	// ApplyPolicy 原子换出限额；失败必须保持原值（见 pkg/risk 的同名方法）。
	ApplyPolicy(risk.Policy) error
}

// RiskSnapshotReloader 按固定间隔轮询 risk 的 latest 快照并原子换出。
type RiskSnapshotReloader struct {
	provider *HTTPRiskRulesProvider
	gate     RiskPolicyGate
	interval time.Duration
	timeout  time.Duration
	logger   zerolog.Logger

	// 观测面：轮询次数 / 成功换出次数 / 连续失败次数（失败日志与诊断读它们）。
	attempts atomic.Uint64
	swaps    atomic.Uint64
	failures atomic.Uint64
}

// NewRiskSnapshotReloader 按 `risk_service.*` 装配轮询器。
//
// 返回 (nil, nil) 的情形都是「本部署没开这个能力」：未接 risk
// （`resolve_enabled=false`）、间隔 <= 0、装配层没给闸门。**只有配置错误**
// （间隔 > 0 但 < 1s、开了却没有 `resolve_url`、URL 不合法）才返回 error ——
// 让进程在启动期就拒绝，而不是带着一个永远不会生效的开关对外服务。
func NewRiskSnapshotReloader(v *viper.Viper, gate RiskPolicyGate, logger zerolog.Logger) (*RiskSnapshotReloader, error) {
	if v == nil || !v.GetBool("risk_service.resolve_enabled") {
		return nil, nil
	}
	interval := v.GetDuration("risk_service.snapshot_reload_interval")
	if interval <= 0 {
		// 默认路径：与接线前逐字节一致（启动期一次性加载）。
		return nil, nil
	}
	if interval < minRiskSnapshotReloadInterval {
		return nil, fmt.Errorf("risk_service.snapshot_reload_interval=%s 太小（下限 %s）："+
			"1 毫秒级轮询会把 tellurion-risk 打穿；置 0 表示关闭热刷新",
			interval, minRiskSnapshotReloadInterval)
	}
	if gate == nil {
		// 有间隔却没有可换出的目标：这是装配缺陷，但不是「配置错误」。
		// 不静默当作已开启 —— 打 WARN 并明确说「不会刷新」。
		logger.Warn().
			Dur("interval", interval).
			Msg("risk snapshot reload requested but no policy gate was assembled — hot reload stays OFF")
		return nil, nil
	}

	base := strings.TrimSpace(v.GetString("risk_service.resolve_url"))
	if base == "" {
		return nil, fmt.Errorf("risk_service.snapshot_reload_interval=%s 但 risk_service.resolve_url 为空"+
			"（tellurion-risk 的默认地址是 http://localhost:8089；risk_service.url 已删除，不存在回落）", interval)
	}
	timeout := v.GetDuration("risk_service.resolve_timeout")
	if timeout <= 0 {
		timeout = defaultRiskRulesResolveTimeout
	}
	provider, err := NewHTTPRiskRulesProviderWithToken(base, v.GetString("risk_service.resolve_token"), timeout)
	if err != nil {
		return nil, err
	}
	return &RiskSnapshotReloader{
		provider: provider,
		gate:     gate,
		interval: interval,
		timeout:  timeout,
		logger:   logger.With().Str("component", "risk_snapshot_reload").Logger(),
	}, nil
}

// Start 进入轮询循环，直到 ctx 被取消（关停路径由 main 负责）。
//
// nil 接收者安全：未启用时装配层拿到的是 nil，调用点不必再判一次。
func (r *RiskSnapshotReloader) Start(ctx context.Context) {
	if r == nil {
		return
	}
	r.logger.Info().
		Dur("interval", r.interval).
		Dur("timeout", r.timeout).
		Str("risk_rules_hash", r.gate.Policy().RiskRulesHash).
		Msg("risk snapshot hot reload started (CORE-RISK-SNAPSHOT-RELOAD) — polling POST /api/risk/resolve with {\"ruleset\":\"latest\"}")

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.logger.Info().
				Uint64("swaps", r.swaps.Load()).
				Uint64("failures", r.failures.Load()).
				Msg("risk snapshot hot reload stopped")
			return
		case <-ticker.C:
			if _, err := r.ReloadOnce(ctx); err != nil {
				r.logger.Error().
					Err(err).
					Uint64("consecutive_failures", r.failures.Load()).
					Str("risk_rules_hash", r.gate.Policy().RiskRulesHash).
					Msg("risk snapshot reload failed — keeping the previous policy (not cleared, no fallback to built-in defaults)")
			}
		}
	}
}

// ReloadOnce 拉一次 latest 快照；返回是否真的换出了新限额。
//
// 成功路径（全部成立才换出）：200 + 合法 hash + 快照自洽解码 + 响应 hash 与
// 快照自洽 hash 一致 + 闸门接受。任何一条不成立都**原样保留**当前 policy 并返回
// error，由调用方打日志。
func (r *RiskSnapshotReloader) ReloadOnce(ctx context.Context) (bool, error) {
	if r == nil {
		return false, nil
	}
	r.attempts.Add(1)

	fetchCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	hash, snapshot, err := r.provider.ResolvePolicySnapshot(fetchCtx)
	if err != nil {
		r.failures.Add(1)
		return false, fmt.Errorf("risk snapshot reload: resolve latest: %w", err)
	}

	current := r.gate.Policy()
	if current.RiskRulesHash == hash {
		// 内容寻址的意义就在这里：active 集没变 ⇒ 同一个 hash ⇒ 什么都不做。
		r.failures.Store(0)
		r.logger.Debug().
			Str("risk_rules_hash", hash).
			Msg("risk snapshot unchanged")
		return false, nil
	}

	policy, err := risk.PolicyFromSnapshot(snapshot)
	if err != nil {
		r.failures.Add(1)
		return false, fmt.Errorf("risk snapshot reload: %w", err)
	}
	if policy.RiskRulesHash != hash {
		r.failures.Add(1)
		return false, fmt.Errorf("risk snapshot reload: resolve hash %s != snapshot hash %s — 内容寻址不一致，拒绝换出",
			hash, policy.RiskRulesHash)
	}
	if err := r.gate.ApplyPolicy(policy); err != nil {
		r.failures.Add(1)
		return false, fmt.Errorf("risk snapshot reload: apply: %w", err)
	}

	r.failures.Store(0)
	r.swaps.Add(1)
	event := r.logger.Info().
		Str("old_risk_rules_hash", current.RiskRulesHash).
		Str("new_risk_rules_hash", policy.RiskRulesHash).
		Str("risk_policy_source", policy.Source).
		Str("scope", string(policy.Scope)).
		Float64("max_position_weight", policy.Config.MaxPositionWeight)
	// 快照换出与隔夜降级覆盖层是两件事：只报 base 的 max_position_weight 会让
	// 「今天生效的上限为什么不是快照值」无答案。若闸门暴露合成结果，一并写出生效值
	// 与覆盖层身份（hash 判定看 base，差异看 effective_* 两列）。
	if reporter, ok := r.gate.(EffectiveLimitsReporter); ok {
		effective := reporter.EffectiveLimits(time.Now())
		event = event.
			Bool("overnight_active", effective.OvernightActive).
			Str("overnight_trading_day", effective.OvernightTradingDay).
			Str("overnight_posture", effective.OvernightPosture).
			Float64("overnight_cap_multiplier", effective.OvernightCapMultiplier).
			Float64("effective_max_position_weight", effective.EffectiveMaxPositionWeight)
	}
	event.Msg("risk limits hot-reloaded from tellurion-risk snapshot (CORE-RISK-SNAPSHOT-RELOAD)")
	return true, nil
}

// EffectiveLimitsReporter 是「快照 base + 隔夜覆盖层」合成结果的读面（可选）。
//
// 单独定义在装配层而不是加进 `RiskPolicyGate`：轮询只需要读写 policy，记录生效值
// 是诊断增强；把它塞进主接口会让所有测试替身都被迫实现一个它们不关心的能力。
type EffectiveLimitsReporter interface {
	EffectiveLimits(time.Time) risk.EffectiveRiskLimits
}

// Stats 返回 (轮询次数, 成功换出次数, 连续失败次数)，供诊断与测试读取。
func (r *RiskSnapshotReloader) Stats() (attempts, swaps, failures uint64) {
	if r == nil {
		return 0, 0, 0
	}
	return r.attempts.Load(), r.swaps.Load(), r.failures.Load()
}

// 编译期断言：生产目标（同步裁决闸门）满足轮询器的写入面。
var _ RiskPolicyGate = (*risk.StandardRiskEngine)(nil)
