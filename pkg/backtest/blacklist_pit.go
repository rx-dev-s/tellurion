package backtest

// blacklist_pit.go —— v2 治理黑名单的**回测 PIT 视图**（V-31.P5 / ADR-046 D4）。
//
// 与实盘订单闸门（`tellurion/pkg/risk` 的 `CheckOrder`）用同一份
// `risk.BlacklistList` 与同一个 `BlockingAt` 谓词（状态 + 公告时间 + 生效窗口），
// 不另造一套名单判定。
//
// PIT 的两条硬边界（「按公告时间生效、不得用事后名单回测」）：
//   - 决策时点早于名单 `as_of` ⇒ 拒绝（那份名单是后来才成立的，回灌即前视）；
//   - 条目公告时间晚于决策时点 ⇒ 该条目不可见（与实盘同一谓词）。
//
// 读不到 / 名单畸形 / 时点不可判 ⇒ 返回错误，调用方必须让回测失败，
// 不得把「判不了」翻译成「没名单」。

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog"

	"tellurion/pkg/risk"
)

// BlacklistPIT 是一份名单在回测时间轴上的时点视图。
//
// `asOf` 是名单内容对应快照时点（快照 `governance_blacklist.as_of`）；
// `list` 是按 `list_version_hash` 解析出的名单内容。
type BlacklistPIT struct {
	asOf time.Time
	list risk.BlacklistList
}

// NewBlacklistPIT 构造回测名单视图。
//
// 构造期先跑一遍内容校验（`Hash()`）：畸形名单不能被当成「没有名单」进入回测。
func NewBlacklistPIT(asOf time.Time, list risk.BlacklistList) (*BlacklistPIT, error) {
	if asOf.IsZero() {
		return nil, errors.New("backtest blacklist PIT: as_of is required（没有快照时点无法判定名单可见性）")
	}
	if _, err := list.Hash(); err != nil {
		return nil, fmt.Errorf("backtest blacklist PIT: list %q content is invalid: %w", list.ListID, err)
	}
	return &BlacklistPIT{asOf: asOf, list: list}, nil
}

// AsOf 返回名单快照时点（审计/报告用）。
func (b *BlacklistPIT) AsOf() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.asOf
}

// ListID 返回名单标识（审计/启动日志用；空视图返回空串）。
func (b *BlacklistPIT) ListID() string {
	if b == nil {
		return ""
	}
	return b.list.ListID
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
	if policy.Blacklist == nil || !source.Available() {
		return false, nil
	}
	list, err := source.ResolveVerifiedList(ctx, policy)
	if err != nil {
		return false, fmt.Errorf("backtest blacklist PIT: %w", err)
	}
	view, err := NewBlacklistPIT(policy.Blacklist.AsOf, list)
	if err != nil {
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
	reason, blocked, err := view.Blocked(symbol, day)
	if err != nil {
		logger.Error().
			Str("symbol", symbol).
			Time("date", day).
			Err(err).
			Msg("Open skipped: governance blacklist PIT is undecidable — fail-closed (V-31.P5)")
		return false
	}
	if !blocked {
		return true
	}
	logger.Info().
		Str("symbol", symbol).
		Time("date", day).
		Str("reason", reason).
		Str("list_id", view.ListID()).
		Msg("Open skipped: symbol blocked by governance blacklist (V-31.P5) — reduce/close is not blocked")
	return false
}

// Blocked 报告 symbol 在决策时点 `at` 是否被名单拦截。
//
// 返回错误（而非「未拦截」）的三种情形：
//   - 视图为 nil / `at` 为零值：时点不可判；
//   - `at` 早于名单 `as_of`：拿后来的名单回测过去（事后名单回灌）；
//   - 名单内容在构造后被改坏（这里再做一次防御性校验）。
func (b *BlacklistPIT) Blocked(symbol string, at time.Time) (reason string, blocked bool, err error) {
	if b == nil {
		return "", false, errors.New("backtest blacklist PIT: nil view（名单不可用不得当作无名单）")
	}
	if at.IsZero() {
		return "", false, errors.New("backtest blacklist PIT: decision time is zero")
	}
	if at.Before(b.asOf) {
		return "", false, fmt.Errorf(
			"backtest blacklist PIT: decision time %s precedes list %q as_of %s — 事后名单不得回灌",
			at.Format(time.RFC3339), b.list.ListID, b.asOf.Format(time.RFC3339))
	}
	if _, err := b.list.Hash(); err != nil {
		return "", false, fmt.Errorf("backtest blacklist PIT: list %q content is invalid: %w", b.list.ListID, err)
	}
	entry, ok := b.list.BlockingEntry(symbol, at)
	if !ok {
		return "", false, nil
	}
	return entry.Reason, true, nil
}
