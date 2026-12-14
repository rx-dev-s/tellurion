// K15 双跑对齐 · diff 报告。
//
// 指标层：两侧产物喂**同一个** metrics.GenerateBacktestResult——指标实现
// 只有一份，diff 反映的是数据差异（净值曲线 / 成交），不是公式漂移。
// 明细层：成交逐笔对账（键 = 日期 + symbol + 方向 + 量价费），差异逐条
// 点名。任何解释不了的差异如实列入开放问题，不用容差掩盖。
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
)

// metricRow 一行指标对比。RelDiff 以 Go 侧为分母（|Diff/Go|，Go=0 时以绝对差呈现）。
type metricRow struct {
	Name    string
	Go      float64
	NT      float64
	Diff    float64
	RelDiff float64
}

// tradeReconRow 一条成交对账结果。
type tradeReconRow struct {
	Kind   string // "matched" | "go_only" | "nt_only" | "mismatch"
	Day    string
	Symbol string
	Side   string
	Detail string // mismatch 时的量价费对比
}

// Report 是一次双跑对齐的完整结果。
type Report struct {
	Window        string
	Signals       string
	KernelConfig  string
	MetricRows    []metricRow
	TradeRows     []tradeReconRow
	MatchedTrades int
	GoOnlyTrades  int
	NTOnlyTrades  int
	// Deterministic 各侧两遍重跑逐项一致（确定性腿）。
	GoDeterministic bool
	NTDeterministic bool
	// Attribution 归因清单：实测差异逐项对到已知口径差异（实验结论的一部分）。
	Attribution   []string
	OpenQuestions []string
	GoResult      domain.BacktestResult
	NTResult      domain.BacktestResult
}

func fmtDay(t time.Time) string { return t.Format("2006-01-02") }

func tradeSide(d domain.Direction) string {
	switch d {
	case domain.DirectionLong:
		return "BUY"
	case domain.DirectionClose, domain.DirectionShort:
		return "SELL"
	default:
		return strings.ToUpper(string(d))
	}
}

// buildReport 生成指标 + 明细对账。goPV/ntPV 是两侧**原始**净值序列
// （同样的 metrics 实现已把指标算进 goRes/ntRes）。
func buildReport(
	window, signalsDesc, kernelDesc string,
	goRes, ntRes domain.BacktestResult,
) *Report {
	r := &Report{Window: window, Signals: signalsDesc, KernelConfig: kernelDesc, GoResult: goRes, NTResult: ntRes}
	r.MetricRows = []metricRow{
		num("total_return", goRes.TotalReturn, ntRes.TotalReturn),
		num("annual_return", goRes.AnnualReturn, ntRes.AnnualReturn),
		num("sharpe", goRes.SharpeRatio, ntRes.SharpeRatio),
		num("sortino", goRes.SortinoRatio, ntRes.SortinoRatio),
		num("max_drawdown", goRes.MaxDrawdown, ntRes.MaxDrawdown),
		num("win_rate", goRes.WinRate, ntRes.WinRate),
		num("calmar", goRes.CalmarRatio, ntRes.CalmarRatio),
		cnt("total_trades", float64(goRes.TotalTrades), float64(ntRes.TotalTrades)),
	}
	r.reconcileTrades(goRes.Trades, ntRes.Trades)
	return r
}

func num(name string, goV, ntV float64) metricRow {
	rel := 0.0
	if goV != 0 {
		rel = (ntV - goV) / goV
	}
	return metricRow{Name: name, Go: goV, NT: ntV, Diff: ntV - goV, RelDiff: rel}
}

func cnt(name string, goV, ntV float64) metricRow {
	return num(name, goV, ntV)
}

// reconcileTrades 逐笔对账：键 = (date, symbol, side, qty, price-到分)。
// price 舍入到分是**口径决定**：Go 侧消费 PG 的前复权浮点价（7.566182…），
// NT 侧 catalog 的 tick 精度是 0.01（7.57）——两侧数据链路的精度不同是
// 记档的口径差异，不该把每一笔都打成 mismatch；量到 0.01 股精度精确比。
//
// B2（2026-12-12）修正三处伪 oracle：
//   - 同键两侧都存在时 matched 按 **min(go, nt)** 计，多出的一侧进
//     go_only / nt_only —— 此前按 Go 侧条数计 matched，且 NT 侧多出的重复
//     被整条丢弃（对称缺口）；
//   - 同键配对里费用（佣金+过户费+印花税）超出「价源精度可解释范围」时产出
//     `mismatch` 行 —— 此前费用只进 Detail，门禁消费的 `Kind=="mismatch"`
//     在生产侧永远不产出，「佣金/印花税漂移仍判 matched」；
//   - 同键重复的条数写进 Detail（count=N），报告能看出是几笔。
//
// mismatch 行仍计入 MatchedTrades：配对的两笔在两侧都真实存在，成交笔数
// 守恒不受费用口径影响；矛盾由门禁的 trades/mismatch 规则单独报红。
func (r *Report) reconcileTrades(goTrades, ntTrades []domain.Trade) {
	type key struct {
		day    string
		symbol string
		side   string
		qty    float64
		price  float64
	}
	mk := func(t domain.Trade) key {
		return key{fmtDay(t.Timestamp), t.Symbol, tradeSide(t.Direction),
			math.Round(t.Quantity*100) / 100, math.Round(t.Price*100) / 100}
	}
	goBy := make(map[key][]domain.Trade, len(goTrades))
	for _, t := range goTrades {
		k := mk(t)
		goBy[k] = append(goBy[k], t)
	}
	ntBy := make(map[key][]domain.Trade, len(ntTrades))
	for _, t := range ntTrades {
		k := mk(t)
		ntBy[k] = append(ntBy[k], t)
	}

	// 键的并集，稳定排序后再逐键产出，报告逐次重跑一致。
	keys := make([]key, 0, len(goBy)+len(ntBy))
	for k := range goBy {
		keys = append(keys, k)
	}
	for k := range ntBy {
		if _, ok := goBy[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].day != keys[j].day {
			return keys[i].day < keys[j].day
		}
		if keys[i].symbol != keys[j].symbol {
			return keys[i].symbol < keys[j].symbol
		}
		return keys[i].side < keys[j].side
	})

	for _, k := range keys {
		g, n := goBy[k], ntBy[k]
		matched := len(g)
		if len(n) < matched {
			matched = len(n)
		}
		if matched > 0 {
			r.MatchedTrades += matched
			// 逐对比较费用：任一对到分后不等 = 同键费用矛盾。
			feeClash := false
			var goFee, ntFee float64
			for i := 0; i < matched; i++ {
				gf, nf := tradeFee(g[i]), tradeFee(n[i])
				if math.Abs(gf-nf) > feeTolerance(g[i]) {
					feeClash = true
					goFee, ntFee = gf, nf
					break
				}
			}
			if feeClash {
				r.TradeRows = append(r.TradeRows, tradeReconRow{Kind: "mismatch", Day: k.day, Symbol: k.symbol, Side: k.side,
					Detail: fmt.Sprintf("qty=%.0f px=%.2f count=%d (fees: go=%.2f nt=%.2f)", k.qty, k.price, matched, goFee, ntFee)})
			} else {
				r.TradeRows = append(r.TradeRows, tradeReconRow{Kind: "matched", Day: k.day, Symbol: k.symbol, Side: k.side,
					Detail: fmt.Sprintf("qty=%.0f px=%.2f count=%d (fees: go=%.2f nt=%.2f)", k.qty, k.price, matched,
						tradeFee(g[0]), tradeFee(n[0]))})
			}
		}
		if excess := len(g) - matched; excess > 0 {
			r.GoOnlyTrades += excess
			r.TradeRows = append(r.TradeRows, tradeReconRow{Kind: "go_only", Day: k.day, Symbol: k.symbol, Side: k.side,
				Detail: fmt.Sprintf("qty=%.0f px=%.2f count=%d", k.qty, k.price, excess)})
		}
		if excess := len(n) - matched; excess > 0 {
			r.NTOnlyTrades += excess
			r.TradeRows = append(r.TradeRows, tradeReconRow{Kind: "nt_only", Day: k.day, Symbol: k.symbol, Side: k.side,
				Detail: fmt.Sprintf("qty=%.0f px=%.2f count=%d", k.qty, k.price, excess)})
		}
	}
}

// feeTolerance 返回一对同键成交在**已知口径差异**下允许的费用绝对差。
//
// 同键只保证「价格舍到分后相同」（mk），两侧实际成交价仍可相差最多半个
// tick（0.005 元/股）：Go 消费 PG 的 4 位小数前复权价，NT catalog 是 0.01
// 的 Decimal（归因①）。费用对成交价线性，这笔价差会按有效费率放大到费用
// 端（大额单可达几分钱）；NT 侧费用还以 Money（分）回报，另有最多半分钱
// 的量化误差。两者都不是费用口径差异，若只给固定半分钱公差，价源精度会
// 伪装成机制性 mismatch（2026-12-15 CI 实测：go=201.33 vs nt=201.29、
// go=5.66 vs nt=5.67）。
//
// 有效费率取 Go 侧「费用合计 / 成交额」：含最低佣金时它是上界（公差更宽而
// 非更紧），且不必在本文件复制费率表——费率单一真相在 fees 包。
func feeTolerance(t domain.Trade) float64 {
	const (
		priceHalfTick = 0.005 // 价格舍到分：同键两侧实际价差上界
		moneyQuantum  = 0.005 // NT Money（分）量化误差上界
		floatSlack    = 1e-9  // 避免恰好落在上界时被浮点误差判成超差
	)
	value := t.Quantity * t.Price
	if value <= 0 {
		return moneyQuantum + floatSlack
	}
	effRate := tradeFee(t) / value
	return moneyQuantum + t.Quantity*priceHalfTick*effRate + floatSlack
}

// tradeFee 是成交的显性费用合计（NT fee model 返回全项 total，Go 侧按分量
// 相加；两侧口径一致才可比）。
func tradeFee(t domain.Trade) float64 {
	return t.Commission + t.TransferFee + t.StampTax
}

// Markdown 渲染成落盘报告（docs/design/kernel/）。
func (r *Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# K15 双跑对齐报告（Go 内核 vs NautilusTrader 侧车）\n\n")
	fmt.Fprintf(&b, "- 窗口：%s\n", r.Window)
	fmt.Fprintf(&b, "- 信号流：%s\n", r.Signals)
	fmt.Fprintf(&b, "- 口径：%s\n", r.KernelConfig)
	fmt.Fprintf(&b, "- 确定性腿：Go %s / NT %s\n\n",
		yesNo(r.GoDeterministic), yesNo(r.NTDeterministic))

	b.WriteString("## 指标对齐（同一 metrics 实现计算）\n\n")
	b.WriteString("| 指标 | Go | NT | 差 | 相对差 |\n|---|---:|---:|---:|---:|\n")
	for _, m := range r.MetricRows {
		fmt.Fprintf(&b, "| %s | %.6f | %.6f | %+.6g | %+.4g%% |\n", m.Name, m.Go, m.NT, m.Diff, m.RelDiff*100)
	}

	b.WriteString("\n## 成交明细对账\n\n")
	fmt.Fprintf(&b, "matched=%d go_only=%d nt_only=%d\n\n", r.MatchedTrades, r.GoOnlyTrades, r.NTOnlyTrades)
	for _, row := range r.TradeRows {
		fmt.Fprintf(&b, "- `%s` %s %s %s — %s\n", row.Kind, row.Day, row.Symbol, row.Side, row.Detail)
	}

	if len(r.Attribution) > 0 {
		b.WriteString("\n## 差异归因（实测 → 口径）\n\n")
		for _, a := range r.Attribution {
			fmt.Fprintf(&b, "- %s\n", a)
		}
	}

	if len(r.OpenQuestions) > 0 {
		b.WriteString("\n## 开放问题\n\n")
		for _, q := range r.OpenQuestions {
			fmt.Fprintf(&b, "- %s\n", q)
		}
	}
	return b.String()
}

func yesNo(v bool) string {
	if v {
		return "一致 ✅"
	}
	return "不一致 ❌"
}
