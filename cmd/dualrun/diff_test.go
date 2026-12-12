package main

// B2（backend-test-validity 修复计划）：成交对账的伪 oracle 反证。
//
// 生产侧 `reconcileTrades` 此前**没有任何分支产出 mismatch**（费用只进
// Detail 字符串），而门禁 `gate.go` 恰恰消费 `Kind=="mismatch"` —— 于是
// 「佣金/印花税漂移仍判 matched」。同键重复也只按 Go 侧条数计 matched，
// NT 侧多出的重复被整条丢弃（对称缺口）。
//
// 三条用例分别钉住：费用矛盾要产出 mismatch；Go 多出的重复进 go_only；
// NT 多出的重复不得静默丢弃。

import (
	"strings"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
)

func mustDay(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func b2Trade(day, symbol string, dir domain.Direction, qty, px, commission float64) domain.Trade {
	return domain.Trade{
		Timestamp:  mustDay(day),
		Symbol:     symbol,
		Direction:  dir,
		Quantity:   qty,
		Price:      px,
		Commission: commission,
	}
}

func b2Report(goTrades, ntTrades []domain.Trade) *Report {
	return buildReport("2024-01-02..2024-01-03", "signals", "kernel",
		domain.BacktestResult{Trades: goTrades}, domain.BacktestResult{Trades: ntTrades})
}

func b2RowsOfKind(r *Report, kind string) []tradeReconRow {
	var out []tradeReconRow
	for _, row := range r.TradeRows {
		if row.Kind == kind {
			out = append(out, row)
		}
	}
	return out
}

// ① 同键同量价、费用矛盾 → 必须产出 mismatch（当前只记 matched）。
func TestReconcileTrades_FeeContradictionYieldsMismatch(t *testing.T) {
	goT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 5)
	ntT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 9)

	r := b2Report([]domain.Trade{goT}, []domain.Trade{ntT})

	if r.MatchedTrades != 1 {
		t.Fatalf("matched = %d, want 1（两侧都在，成交笔数守恒）", r.MatchedTrades)
	}
	mismatches := b2RowsOfKind(r, "mismatch")
	if len(mismatches) != 1 {
		t.Fatalf("mismatch 行 = %d, want 1（费用 5 vs 9 是同键矛盾，门禁消费它），rows=%+v",
			len(mismatches), r.TradeRows)
	}
	detail := mismatches[0].Detail
	if !strings.Contains(detail, "go=5.00") || !strings.Contains(detail, "nt=9.00") {
		t.Fatalf("mismatch 明细必须同时点名两侧费用，got %q", detail)
	}
}

// ② Go 侧同键 2 条 / NT 侧 1 条 → matched=1、多出的一条进 go_only（当前 matched=2）。
func TestReconcileTrades_GoDuplicateExcessGoesOnly(t *testing.T) {
	goT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 5)
	ntT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 5)

	r := b2Report([]domain.Trade{goT, goT}, []domain.Trade{ntT})

	if r.MatchedTrades != 1 || r.GoOnlyTrades != 1 || r.NTOnlyTrades != 0 {
		t.Fatalf("matched/go_only/nt_only = %d/%d/%d, want 1/1/0",
			r.MatchedTrades, r.GoOnlyTrades, r.NTOnlyTrades)
	}
	if len(b2RowsOfKind(r, "go_only")) != 1 {
		t.Fatalf("多出的 Go 重复必须留下一条 go_only 行，rows=%+v", r.TradeRows)
	}
}

// ③ 对称场景：Go 1 条 / NT 2 条 → matched=1、多出的一条进 nt_only（当前被丢弃）。
func TestReconcileTrades_NTDuplicateExcessNotDropped(t *testing.T) {
	goT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 5)
	ntT := b2Trade("2024-01-02", "000001.SZ", domain.DirectionLong, 100, 10, 5)

	r := b2Report([]domain.Trade{goT}, []domain.Trade{ntT, ntT})

	if r.MatchedTrades != 1 || r.NTOnlyTrades != 1 || r.GoOnlyTrades != 0 {
		t.Fatalf("matched/go_only/nt_only = %d/%d/%d, want 1/0/1（NT 多出的重复不得静默丢弃）",
			r.MatchedTrades, r.GoOnlyTrades, r.NTOnlyTrades)
	}
	if len(b2RowsOfKind(r, "nt_only")) != 1 {
		t.Fatalf("多出的 NT 重复必须留下一条 nt_only 行，rows=%+v", r.TradeRows)
	}
}
