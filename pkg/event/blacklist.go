package event

// blacklist.go —— 治理黑名单 PIT 在**事件内核**上的闸门（I-V31.P5 / E-V31-3）。
//
// 事件内核是 `engine.authority_phase: k3_after` 下同步 / 批量 / walk-forward 的
// **唯一权威执行内核**。此前黑名单 PIT 只挂在日频 legacy engine 上，事件内核
// 对 `pkg/risk` 零引用 —— 真栈上「公告后的标的照样买入、`Open skipped` 日志为 0」
// （QA 2026-12-17 三条判据全失败）。本文件把同一个 `risk.BlacklistPIT` 接到
// 事件内核的开仓路径上，判定谓词与日志文本都复用 `pkg/risk` 的唯一实现。
//
// 两条口径（与日频引擎逐字一致）：
//   - run 起点：首个回放日早于名单 `as_of` ⇒ run 失败（事后名单不得回灌），
//     不得静默完成；
//   - 开仓：公告前放行、公告后同一标的拒绝开仓（不成交 + 日志）；卖出/减仓
//     不受限（否则被拦的标的无法退出）。

import (
	"fmt"
	"time"

	apperrors "github.com/ruoxizhnya/tellurion-kit/errors"

	"tellurion/pkg/risk"
)

// blacklistStartGuard 在 run 起点定论名单的知识边界。
//
// 名单的 `as_of` 是这份内容成立的时点；回放里出现早于它的决策日 = 拿后来才
// 成立的名单回测过去（事后回灌）。这时必须**失败**，不能「按这份名单拦截」
// —— 后者会产出一份看起来合理的净值曲线，却是用未来信息算的。
//
// `firstDay` 取事件内核真正推进的第一根 bar 的日期（而不是请求里的
// start_date）：请求起点落在周末 / 节假日时不会误伤，也与日频引擎用
// 首个交易日判定的口径一致。
func blacklistStartGuard(view *risk.BlacklistPIT, firstDay time.Time) error {
	if view == nil {
		return nil
	}
	if firstDay.IsZero() {
		return apperrors.New(apperrors.ErrCodeInternal,
			"governance blacklist PIT: first replay day is zero — 时点不可判，拒绝推进（V-31.P5）").
			WithOperation("RunBacktest")
	}
	if firstDay.Before(view.AsOf()) {
		return apperrors.New(apperrors.ErrCodeInvalidInput, fmt.Sprintf(
			"governance blacklist PIT: first replay day %s precedes list %q as_of %s — 事后名单不得回灌（V-31.P5）",
			firstDay.Format("2006-01-02"), view.ListID(), view.AsOf().Format(time.RFC3339))).
			WithOperation("RunBacktest")
	}
	return nil
}
