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

// ④ CI 实测（2026-12-15）：同键成交的费用差全部由「价源精度」贡献时不得判 mismatch。
//
// 两侧价格舍到分后同键，但 Go 的 4 位小数价与 NT 的 0.01 tick 仍相差 ≤ 半个
// tick；费用按成交额线性放大，NT 又以 Money（分）回报 —— 固定半分钱公差会把
// 这类已知口径差误判成机制性差异。样例取自 align-gate 实测失败行。
func TestReconcileTrades_PricePrecisionFeeDeltaStaysMatched(t *testing.T) {
	cases := []struct {
		name         string
		day, symbol  string
		dir          domain.Direction
		qty, goPx    float64
		ntPx         float64
		goFee, ntFee float64
	}{
		// 佣金触最低值，NT 到分量化恰好跨过半分的上界（实测 5.66 vs 5.67）。
		{"半分边界", "2024-05-28", "000001.SZ", domain.DirectionClose, 100, 13.0391, 13.04, 5.664994, 5.67},
		// 大额单：qty × 半个 tick × 费率 ≈ 0.03，远超固定半分钱（实测 201.33 vs 201.29）。
		{"大额单精度差", "2024-12-31", "600000.SH", domain.DirectionClose, 14200, 17.5042, 17.50, 201.333308, 201.29},
		{"建仓精度差", "2024-01-02", "000001.SZ", domain.DirectionLong, 24900, 10.0283, 10.03, 77.408448, 77.42},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			goT := b2Trade(tc.day, tc.symbol, tc.dir, tc.qty, tc.goPx, tc.goFee)
			ntT := b2Trade(tc.day, tc.symbol, tc.dir, tc.qty, tc.ntPx, tc.ntFee)

			r := b2Report([]domain.Trade{goT}, []domain.Trade{ntT})

			if r.MatchedTrades != 1 || r.GoOnlyTrades != 0 || r.NTOnlyTrades != 0 {
				t.Fatalf("matched/go_only/nt_only = %d/%d/%d, want 1/0/0（同键成交）",
					r.MatchedTrades, r.GoOnlyTrades, r.NTOnlyTrades)
			}
			if ms := b2RowsOfKind(r, "mismatch"); len(ms) != 0 {
				t.Fatalf("价源精度可解释的费用差不得判 mismatch，got rows=%+v", ms)
			}
		})
	}
}

// ⑤ 反证：费用口径本身漂移（如 NT 缺过户费）仍必须判 mismatch——公差放宽只
// 覆盖已知的价源精度与到分量化，不能把真实费率差异放过去。
func TestReconcileTrades_FeeModelDriftStillMismatch(t *testing.T) {
	goT := b2Trade("2024-12-31", "600000.SH", domain.DirectionClose, 14200, 17.5042, 201.333308)
	// 同价同量，但 NT 少收过户费（248,559.64 × 0.00001 ≈ 2.49）。
	ntT := b2Trade("2024-12-31", "600000.SH", domain.DirectionClose, 14200, 17.50, 198.84)

	r := b2Report([]domain.Trade{goT}, []domain.Trade{ntT})

	ms := b2RowsOfKind(r, "mismatch")
	if len(ms) != 1 {
		t.Fatalf("缺过户费的费用口径漂移必须判 mismatch，got rows=%+v", r.TradeRows)
	}
}
