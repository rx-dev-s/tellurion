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
//   - 隔夜降级没有 core 挂点：调用方是盘前作业 `I-V32.P3`（orchestration），
//     `RiskManager` 也没有运行期改配置入口。这里只把缺口写成就绪态，不发明日初作业。

import (
	"context"
	"errors"
	"strings"
)

const (
	// GovernanceGateWired 表示该门在本进程真的接到了事实来源。
	GovernanceGateWired = "wired"
	// GovernanceGateNotEnabled 表示快照没有下发该可选族（ADR-046 D1）。
	GovernanceGateNotEnabled = "not_enabled"
	// GovernanceGateNotConfigured 表示族已启用但事实来源不可用 ⇒ fail-closed
	// （不是「没发现问题所以放行」）。
	GovernanceGateNotConfigured = "not_configured"
	// GovernanceGateNoCoreHook 表示 core 没有该门的执行挂点（作业在别的仓）。
	GovernanceGateNoCoreHook = "no_core_hook"
)

// GovernanceBlacklistSourceGap 是「名单内容读取面不可用」的唯一文本。
//
// 它出现在启动日志与就绪态里，运维读到的必须是**缺什么、为什么 core 补不了**，
// 而不是一句 `not_configured`：后者会被读成「配一个开关就好」。
const GovernanceBlacklistSourceGap = "本部署未配置或不可用的名单内容读取面" +
	"（risk_service.resolve_enabled / resolve_url / resolve_token）；" +
	"core 按数据归属只经 tellurion-risk 的 POST /api/risk/blacklist/resolve 读名单，不读 risk.* 表" +
	" ⇒ 名单内容在 core 侧判不了"

// GovernanceOvernightHookGap 是「core 无隔夜降级挂点」的唯一文本。
const GovernanceOvernightHookGap = "core 没有盘前/日初作业入口（I-V32.P3 在 tellurion-orchestration），" +
	"RiskManager 也没有运行期改配置入口 ⇒ ApplyOvernightDegrade 在 core 侧零生产调用点"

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
// 它不参与裁决，只把「接了 / 未启用 / 判不了 / 没有挂点」四种状态写进启动日志，
// 让缺口在运维面上可见 —— 一条门禁「沉默地不生效」和「生效」在行为上可能都表现为
// 不拒单，只有这一行日志能把它们分开。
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

// Readiness 按快照与来源计算三条门禁的装配状态。
func (g GovernanceSource) Readiness(policy Policy) GovernanceReadiness {
	r := GovernanceReadiness{BlacklistGap: g.gap(), OvernightGap: GovernanceOvernightHookGap}
	if g.Available() {
		r.Source = g.Origin
	}
	switch {
	case policy.Blacklist == nil:
		r.OrderBlacklist = GovernanceGateNotEnabled
		r.BacktestBlacklist = GovernanceGateNotEnabled
	case g.Available():
		r.OrderBlacklist = GovernanceGateWired
		r.BacktestBlacklist = GovernanceGateWired
	default:
		r.OrderBlacklist = GovernanceGateNotConfigured
		r.BacktestBlacklist = GovernanceGateNotConfigured
	}
	if policy.Overnight == nil {
		r.OvernightDegrade = GovernanceGateNotEnabled
	} else {
		r.OvernightDegrade = GovernanceGateNoCoreHook
	}
	return r
}
