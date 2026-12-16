package backtest

// blacklist_pit.go —— v2 治理黑名单在**日频 legacy engine** 上的接线面
// （V-31.P5 / ADR-046 D4）。
//
// 判定本体（视图 / `Blocked` / 按 `governance_blacklist` 解析）已上收到
// `pkg/risk/blacklist_pit.go`：回测有两条生产执行内核（本包的日频引擎与
// `pkg/event` 事件内核），判定口径只能有一份。本文件只保留：
//   - 类型别名与构造函数（既有调用方 / 判据不因搬家而改签名）；
//   - 引擎字段接线（`SetBlacklistPIT` / `BlacklistPIT`，见 engine.go）；
//   - 开仓闸门 `blacklistAdmitOpen`（日频引擎的两条信号路径共用）。
//
// 事件内核的同口径闸门在 `pkg/event/blacklist.go`：同一个 `risk.BlacklistPIT`、
// 同一个 `Blocked` 谓词、同一句拦截日志。

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"tellurion/pkg/risk"
)

// BlacklistPIT 是一份名单在回测时间轴上的时点视图（实现住在 `pkg/risk`）。
type BlacklistPIT = risk.BlacklistPIT

// NewBlacklistPIT 构造回测名单视图（转发 `risk.NewBlacklistPIT`，保留旧名）。
func NewBlacklistPIT(asOf time.Time, list risk.BlacklistList) (*BlacklistPIT, error) {
	return risk.NewBlacklistPIT(asOf, list)
}

// AttachBlacklistPIT 按快照的 `governance_blacklist` 从来源解析名单并接上 PIT 视图。
//
// 返回的 `wired` 区分两件事：`true` = 视图已接上；`false` = 本部署这条门**判不了**
// （来源不可用，或快照根本没有该族）。后者引擎保持 nil 视图、行为与接线前逐位一致，
// 该门在 run 里是 `not_evaluated` —— 不是「已放行」，也不是「无名单」。
//
// 来源可用但解析 / 内容校验失败 ⇒ 返回 error：装配期拿不到名单就不该起跑（与
// `NewStandardRiskEngine` 的 fail-closed 同一口径），不得降级成 nil 视图。
func (e *Engine) AttachBlacklistPIT(ctx context.Context, source risk.GovernanceSource, policy risk.Policy) (bool, error) {
	view, wired, err := risk.ResolveBlacklistPIT(ctx, source, policy)
	if err != nil || !wired {
		return false, err
	}
	e.SetBlacklistPIT(view)
	return true, nil
}

// blacklistAdmitOpen 判断开仓/加仓是否被名单挡下（I-V31.P5 / E-V31-3）。
//
// 返回 false 的两种来源都必须拒绝并留日志：
//   - 命中名单（blocked）：按公告时间 + 生效窗口；
//   - 判不了（err）：视图不可用 / 决策时点早于 as_of / 名单被改坏。
//
// 未接线（视图 nil）⇒ 放行，行为与接线前逐位一致。
func (e *Engine) blacklistAdmitOpen(symbol string, day time.Time, logger zerolog.Logger) bool {
	view := e.BlacklistPIT()
	if view == nil {
		return true
	}
	return risk.AdmitBlacklistOpen(view, symbol, day, logger)
}
