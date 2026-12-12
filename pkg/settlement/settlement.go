// Package settlement — S7-P1-1 (ODR-043 D1)
//
// A 股 T+1 交收规则的共享原语：`IsFlat`（平仓阈值）与 `SellableQty`（T+1 可卖
// 上限）由 `pkg/backtest/tracker` 与 `pkg/trading` 的执行器共同使用。
//
// B4（2026-12-12，测试有效性审计）：原 `RollOver` 已删除。它**没有任何生产
// 调用方**，且语义与 tracker.AdvanceDay 不一致——tracker 是「旧昨日仓 + 当日仓」
// （`QuantityYesterday += QuantityToday`），RollOver 是「当日仓顶替旧仓」
// （返回 `qtyToday, 0`），旧昨日仓被静默丢弃。保留一个无人调用又语义错误的
// 「共享原语」只会让后来者照着它写错 T+1；需要滚动的调用方直接用 tracker 的
// AdvanceDay 口径。
package settlement

import "math"

// FlatThreshold is the absolute quantity below which a position is
// considered flat (zero). This matches the 1e-8 threshold used in
// S7-P0-17's ghost-position guard.
const FlatThreshold = 1e-8

// IsFlat returns true if the position quantity is effectively zero
// (|quantity| < FlatThreshold). Both tracker.go and mock_trader.go
// must use this to decide when to delete a position from their maps,
// preventing the ghost-position class of bugs (S7-P0-17).
func IsFlat(quantity float64) bool {
	return math.Abs(quantity) < FlatThreshold
}

// SellableQty returns the quantity of a position that can be sold
// under T+1 settlement rules. A-share T+1 means only shares held
// since yesterday (QuantityYesterday) can be sold today; shares
// bought today (QuantityToday) are locked until the next trading day.
//
// This is the T+1 sell guard. Both tracker.go (2 sites: ExecuteTrade
// and ApplyTrade) and mock_trader.go (1 site) must use this to enforce
// the rule consistently.
func SellableQty(qtyYesterday float64) float64 {
	if qtyYesterday < 0 {
		return 0
	}
	return qtyYesterday
}
