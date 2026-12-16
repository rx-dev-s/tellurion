package risk

// governance.go —— v2 治理门禁的**生产装配接缝**（CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE）。
//
// 三条门禁（E-V31-2 订单黑名单 / E-V31-3 回测名单 PIT / E-V32-3 隔夜缺数据降级）
// 的裁决面与单测早已在 main；本文件只回答「谁在生产进程里把它们接上」，并且
// 拒绝把「判不了」写成「已通过」：
//
//   - 名单两项的**唯一**输入是按 `list_version_hash` 内容寻址的名单读取面
//     （`BlacklistReader`）。`tellurion-risk` 自 2026-12-16 起提供
//     `POST /api/risk/blacklist/resolve`（service-only），core 的
//     `HTTPBlacklistReader` 是它的唯一客户端；装配函数
//     `cmd/analysis/wiring.ResolveGovernanceSourceFromConfig` 把 `risk_service.resolve_*`
//     解析成 `(reader, origin)` 传进来。core 仍不读 `risk.*` 表。
//   - 不可用 **不等于** 未启用：未启用 = 快照没有该族（可选族，ADR-046 D1）；
//     不可用 = 该族已启用但事实取不到。后者继续 fail-closed —— 裁决闸门在
//     `NewStandardRiskEngine` 构造期就拒（服务不启动），回测 PIT 装配期即报错。
//   - 隔夜降级（E-V32-3）的**执行入口**在 core：盘前 service-only 端点
//     `POST /api/risk/overnight_degrade`（`cmd/analysis/handlers_governance_overnight.go`），
//     调用方是 orchestration 的盘前作业 `I-V32.P3`。core 只提供「按交易日、可审计、
//     幂等」的应用入口，不发明日初作业。就绪态因此必须按**事实**分四态：入口未绑定 /
//     已接线但开关关闭 / 已接线且启用但快照没有 `overnight_budget` 族 / 已接线且可用。
//     旧文本「core 无挂点、零生产调用点」已不成立（2026-12-16 订正）。

import (
	"context"
	"errors"
	"strings"
)

const (
	// GovernanceGateWired 表示该门在本进程真的接到了事实来源且可用。
	GovernanceGateWired = "wired"
	// GovernanceGateNotEnabled 表示该门在本进程未启用：黑名单是快照没有下发该可选族
	// （ADR-046 D1）；隔夜降级是入口已接线但 `governance.overnight_degrade.enabled=false`。
	GovernanceGateNotEnabled = "not_enabled"
	// GovernanceGateNotConfigured 表示门已启用但事实来源不可用 ⇒ fail-closed
	// （不是「没发现问题所以放行」）。
	GovernanceGateNotConfigured = "not_configured"
	// GovernanceGateHookUnwired 表示**本进程装配**没有绑定该门的执行入口
	// （例如隔夜降级入口未注册）。它只描述装配事实，不描述 core 仓有没有实现：
	// 2026-12-16 起隔夜降级已有 core 入口，「core 无挂点」不再是合法结论。
	GovernanceGateHookUnwired = "hook_unwired"
)

// GovernanceBlacklistSourceGap 是「名单内容读取面不可用」的唯一文本。
//
// 它出现在启动日志与就绪态里，运维读到的必须是**缺什么、为什么 core 补不了**，
// 而不是一句 `not_configured`：后者会被读成「配一个开关就好」。
const GovernanceBlacklistSourceGap = "本部署未配置或不可用的名单内容读取面" +
	"（risk_service.resolve_enabled / resolve_url / resolve_token）；" +
	"core 按数据归属只经 tellurion-risk 的 POST /api/risk/blacklist/resolve 读名单，不读 risk.* 表" +
	" ⇒ 名单内容在 core 侧判不了"

// GovernanceBlacklistNotEnabledGap 是「快照没有下发 governance_blacklist 族」的唯一文本。
//
// 未启用是可选族的合法状态（ADR-046 D1）：既不是「判不了」（那是 not_configured），
// 也不是「已生效」。缺口语义必须与状态一致 —— wired 时不得残留任何缺口文本。
const GovernanceBlacklistNotEnabledGap = "risk 快照没有下发 governance_blacklist 族（ADR-046 D1 可选族）" +
	" ⇒ 订单与回测都不按名单拦截（未启用 ≠ 判不了）"

// GovernanceOvernightHookGap 是「本进程装配未绑定盘前隔夜降级入口」的唯一文本。
const GovernanceOvernightHookGap = "本进程装配未绑定盘前隔夜降级入口" +
	"（POST /api/risk/overnight_degrade，入口实现在 cmd/analysis/handlers_governance_overnight.go）" +
	" ⇒ 就绪态如实标未接线；这是装配缺口，不是 core 缺实现"

// GovernanceOvernightDisabledGap 是「入口已接线但开关关闭」的唯一文本。
const GovernanceOvernightDisabledGap = "盘前隔夜降级入口已接线，但本部署未启用" +
	"（governance.overnight_degrade.enabled=false）⇒ 端点 503 overnight_degrade_disabled，" +
	"不降级也不报成功"

// GovernanceOvernightPolicyGap 是「已接线且启用、但快照没有 overnight_budget 族」的唯一文本。
const GovernanceOvernightPolicyGap = "盘前隔夜降级入口已接线且已启用，但 risk 快照没有 overnight_budget 族" +
	" ⇒ 判不了（端点 409 overnight_not_configured），缺数据不得当作无规则放行"

// GovernanceSource 是本进程可用的治理名单内容来源（`Reader == nil` = 不可用）。
//
// 它是**唯一**装配入口：裁决闸门 opts 与回测 PIT 都从这里取，不允许再出现
// 第二个「谁把名单塞进引擎」的地方 —— 两份来源会各接一半，而任一半都不完整。
type GovernanceSource struct {
	Reader BlacklistReader
	// Origin 是名单内容的来源说明（审计 / 启动日志用；`Reader == nil` 时为空）。
	Origin string
	// Gap 是来源不可用时的缺口说明（`Reader != nil` 时可为空）。
	Gap string
	// OvernightHook 是盘前隔夜降级入口在本进程的装配事实（nil = 未绑定）。
	// 由装配层经 `BindOvernightHook` 设置；Readiness 据此区分「未接线」与「未启用」。
	OvernightHook *OvernightHookBinding
}

// OvernightHookBinding 是盘前隔夜降级入口在本进程的装配事实。
//
// 它只描述「本进程有没有把这个入口接上、开关开没开」，不描述 core 仓有没有实现：
// 入口实现固定在 `cmd/analysis/handlers_governance_overnight.go`（由
// `internal/repoguard` 钉住「恰好一个生产调用点」）。
type OvernightHookBinding struct {
	// Route 是入口路由（启动日志 / 排障用）。
	Route string
	// Enabled 是该入口的受理开关（与 handler 同读 `governance.overnight_degrade.enabled`）。
	Enabled bool
}

// BindOvernightHook 由装配层调用：把盘前隔夜降级入口的装配事实交给就绪态判定。
//
// `enabled` 必须来自与 handler 同一个配置键（`governance.overnight_degrade.enabled`）：
// 就绪态自己再读一次配置会形成第二份判断，两个值迟早各说各话。
func (g GovernanceSource) BindOvernightHook(route string, enabled bool) GovernanceSource {
	g.OvernightHook = &OvernightHookBinding{Route: strings.TrimSpace(route), Enabled: enabled}
	return g
}

// Available 报告名单内容是否可取。
func (g GovernanceSource) Available() bool { return g.Reader != nil }

// ResolveGovernanceSource 由装配层传入的读取器与来源说明解析名单内容来源。
//
// 装配层（`cmd/analysis/wiring.ResolveGovernanceSourceFromConfig`）负责把
// `risk_service.resolve_*` 解析成 `(reader, origin)`；本函数不做配置读取，也不
// 提供「填个地址就能用」的伪开关：`reader == nil` 就是不可用，Gap 如实写缺口。
//
// 为什么不让本函数自己读配置：`pkg/risk` 是裁决包，不认识 viper / 环境变量；
// 把配置解析放进来会让「同一份限额与名单来自同一份配置」这条在包边界上失守
// （限额装配已在 `cmd/analysis/wiring.LoadRiskPolicy` 做过同一裁决）。
func ResolveGovernanceSource(reader BlacklistReader, origin string) GovernanceSource {
	if reader == nil {
		return GovernanceSource{Gap: GovernanceBlacklistSourceGap}
	}
	src := GovernanceSource{Reader: reader, Origin: strings.TrimSpace(origin)}
	if src.Origin == "" {
		src.Origin = "configured blacklist reader"
	}
	return src
}

// RiskGateOptions 返回裁决闸门的名单装配项：来源可用才注入，否则返回空。
//
// 返回空不是「跳过这道门」：`NewStandardRiskEngine` 见快照带 `governance_blacklist`
// 而读取器缺失即构造失败（fail-closed，服务不启动）。
func (g GovernanceSource) RiskGateOptions() []Option {
	if !g.Available() {
		return nil
	}
	return []Option{WithBlacklistReader(g.Reader)}
}

// ResolveVerifiedList 按快照的 `governance_blacklist` 取回名单并校验内容身份。
//
// 三种失败分开报：未启用该族 / 来源不可用 / 解析或校验失败。混成一句会让
// 「配置没下发」与「名单取不到」在排障时无法区分。
func (g GovernanceSource) ResolveVerifiedList(ctx context.Context, policy Policy) (BlacklistList, error) {
	if policy.Blacklist == nil {
		return BlacklistList{}, errors.New("risk governance: snapshot has no governance_blacklist family — 该部署未启用黑名单")
	}
	if !g.Available() {
		return BlacklistList{}, errors.New("risk governance: 名单来源不可用：" + g.gap())
	}
	return ResolveVerifiedBlacklist(ctx, g.Reader, *policy.Blacklist)
}

// gap 返回缺口文本，空串时退回总缺口（避免日志出现空白原因）。
func (g GovernanceSource) gap() string {
	if strings.TrimSpace(g.Gap) != "" {
		return g.Gap
	}
	return GovernanceBlacklistSourceGap
}

// GovernanceReadiness 是三条治理门禁在本进程的装配状态。
//
// 它不参与裁决，只把「接了 / 未启用 / 判不了 / 本进程没绑入口」四种状态写进启动
// 日志，让缺口在运维面上可见 —— 一条门禁「沉默地不生效」和「生效」在行为上可能都
// 表现为不拒单，只有这一行日志能把它们分开。
type GovernanceReadiness struct {
	// OrderBlacklist 是 `CheckOrder` 的订单黑名单门（E-V31-2）。
	OrderBlacklist string
	// BacktestBlacklist 是回测开仓闸门（E-V31-3）。
	BacktestBlacklist string
	// OvernightDegrade 是隔夜缺数据降级（E-V32-3）。
	OvernightDegrade string
	// Source / Gaps 是上述状态的解释文本。
	Source       string
	BlacklistGap string
	OvernightGap string
}

// Readiness 按快照、名单来源与盘前入口装配事实计算三条门禁的状态。
func (g GovernanceSource) Readiness(policy Policy) GovernanceReadiness {
	r := GovernanceReadiness{}
	if g.Available() {
		r.Source = g.Origin
	}
	// 缺口文本必须与状态同源：wired 时为空，其余三态各带对应文案。
	// 旧实现无条件写 `g.gap()`，wired 也会输出「本部署未配置或不可用…」——
	// 与真实状态矛盾（QA 真栈 2026-12-16 日志实测），运维会照着它去查一个不存在的配置。
	switch {
	case policy.Blacklist == nil:
		r.OrderBlacklist = GovernanceGateNotEnabled
		r.BacktestBlacklist = GovernanceGateNotEnabled
		r.BlacklistGap = GovernanceBlacklistNotEnabledGap
	case g.Available():
		r.OrderBlacklist = GovernanceGateWired
		r.BacktestBlacklist = GovernanceGateWired
	default:
		r.OrderBlacklist = GovernanceGateNotConfigured
		r.BacktestBlacklist = GovernanceGateNotConfigured
		r.BlacklistGap = g.gap()
	}
	// 隔夜降级：先看入口有没有绑上（装配事实），再看开关，最后看风险快照里的族。
	// 顺序不能倒：「开关关闭」不能盖掉「入口根本没绑」，否则装配回归会被看成一个
	// 普通的未启用开关。
	switch {
	case g.OvernightHook == nil:
		r.OvernightDegrade = GovernanceGateHookUnwired
		r.OvernightGap = GovernanceOvernightHookGap
	case !g.OvernightHook.Enabled:
		r.OvernightDegrade = GovernanceGateNotEnabled
		r.OvernightGap = GovernanceOvernightDisabledGap
	case policy.Overnight == nil:
		r.OvernightDegrade = GovernanceGateNotConfigured
		r.OvernightGap = GovernanceOvernightPolicyGap
	default:
		r.OvernightDegrade = GovernanceGateWired
	}
	return r
}
