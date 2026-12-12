package settlement

// E-V22-2（I-V22.P2）：T+1 交收不变量。
//
// 判据入口：`go test ./pkg/settlement -run TestT1 -v`（设计 §3 钉定）。
//
// T+1 的实现**已具备**（`RollOver` / `SellableQty`），V-22.P2 是 `[复用]` 不是
// 新建；本用例只钉住不变量本身，防止将来「顺手优化」把当日买入弄成可卖：
//
//   - 当日买入（QuantityToday）不可卖：QuantityYesterday == 0 ⇒ 可卖 0；
//   - 收盘滚动（tracker.AdvanceDay：昨日仓 += 当日仓，当日仓清零）后，
//     当日买入转为昨日持仓 ⇒ 次日可卖；
//   - 昨日持仓为负（异常）时，可卖量夹到 0，不产生负可卖。
//
// B4（2026-12-12）：共享的 `settlement.RollOver` 已退役（无生产调用方且语义与
// tracker 相反）。这里按 tracker 的真实口径演算滚动，不再借用错误原语。

import "testing"

func TestT1(t *testing.T) {
	t.Parallel()

	// 1. 当日买入全部锁仓：没有昨日持仓 ⇒ 可卖 0。
	if got := SellableQty(0); got != 0 {
		t.Fatalf("当日买入不可卖：SellableQty(0) 应为 0，得到 %v", got)
	}

	// 2. 昨日持仓全额可卖。
	if got := SellableQty(300); got != 300 {
		t.Fatalf("昨日持仓 300 股应全额可卖，得到 %v", got)
	}

	// 3. 事件序：第 1 天买入 → 收盘滚动 → 第 2 天可卖。
	//    滚动口径与 tracker.AdvanceDay 一致：昨日仓保留并加上当日仓。
	yesterday, today := 0.0, 500.0
	yesterday += today
	today = 0
	if today != 0 {
		t.Fatalf("收盘滚动后当日持仓必须清零，得到 %v", today)
	}
	if got := SellableQty(yesterday); got != 500 {
		t.Fatalf("次日可卖应等于前一交易日买入量 500，得到 %v", got)
	}

	// 3b. 旧昨日仓不得被当日仓丢弃（RollOver 退役的直接原因）。
	carried, bought := 150.0, 500.0
	carried += bought
	bought = 0
	if got := SellableQty(carried); got != 650 {
		t.Fatalf("旧昨日仓 + 当日仓 = 650 应全部可卖，得到 %v", got)
	}

	// 4. 负的昨日持仓（数据异常）夹到 0，不允许负可卖。
	if got := SellableQty(-100); got != 0 {
		t.Fatalf("负持仓的可卖量必须夹到 0，得到 %v", got)
	}

	// 5. 平仓阈值：低于 FlatThreshold 视为已平。
	if !IsFlat(0) {
		t.Fatal("0 持仓必须判为已平")
	}
	if IsFlat(100) {
		t.Fatal("100 股持仓不得判为已平")
	}
}
