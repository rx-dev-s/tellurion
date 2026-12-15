package backtest

// E-V31-3（I-V31.P5）的**回测侧接线判据**。
//
// `blacklist_pit_test.go` 钉的是视图判据本身；本文件钉的是「视图接到引擎后
// 真的在订单路径上生效」——两者缺一：
//   - 只有视图判据：名单 PIT 是一段没有生产调用方的代码（「已承诺未生效」）；
//   - 只有接线：判据的正确性没有独立的可读证据。
//
// 钉两件事：
//  1. 同一条买入信号，名单里有它 ⇒ 不成交；名单未接线 ⇒ 成交（对照组）。
//     摘掉 `processSignalsAndExecuteTrades` / `processSignalsFallback` 里的
//     `blacklistAdmitOpen` 调用，处理组立刻变红（破坏验证见
//     `reports/v2/E-V31-3/mutation.log` 的接线腿）。
//  2. 名单 `as_of` 晚于首个回放日 ⇒ run 在起点失败（事后名单不得回灌），
//     而不是「按这份名单拦截」。

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"

	"tellurion/pkg/domain"
	"tellurion/pkg/marketdata"
	"tellurion/pkg/risk"
	"tellurion/pkg/strategy"
)

const (
	pitWiringStart = "2026-03-02"
	pitWiringEnd   = "2026-03-21"
)

// pitProbeStrategy 只在窗口首日发一条 Long 信号（与 exec_algo 探针同口径：
// 后续日 len(series) != 1，不再发）。
type pitProbeStrategy struct {
	*strategy.BaseStrategy
	name   string
	symbol string
}

func (s *pitProbeStrategy) Name() string { return s.name }

func (s *pitProbeStrategy) GenerateSignals(
	_ context.Context, bars map[string][]domain.OHLCV, _ *domain.Portfolio,
) ([]strategy.Signal, error) {
	series := bars[s.symbol]
	if len(series) != 1 {
		return nil, nil
	}
	return []strategy.Signal{{
		Symbol:    s.symbol,
		Action:    "buy",
		Direction: cdom.DirectionLong,
		Strength:  1,
		Date:      series[0].Date,
	}}, nil
}

func (s *pitProbeStrategy) Weight(_ strategy.Signal, _ float64) float64 { return 1 }

// registerPITProbe 把探针注册进全局注册表（名字唯一，避免用例互相污染）。
func registerPITProbe(t *testing.T, name, symbol string) {
	t.Helper()
	s := &pitProbeStrategy{BaseStrategy: &strategy.BaseStrategy{}, name: name, symbol: symbol}
	require.NoError(t, strategy.DefaultRegistry.RegisterFactory(func() strategy.Strategy { return s }))
}

// pitProbeEngine 造一台能真跑完 20 个交易日的引擎（平盘 bar + 在建仓的 RM）。
func pitProbeEngine(t *testing.T, symbol string) *Engine {
	t.Helper()
	start := mustDate(pitWiringStart)
	bars := make([]domain.OHLCV, 0, 20)
	days := make([]time.Time, 0, 20)
	for i := 0; i < 20; i++ {
		d := start.AddDate(0, 0, i)
		days = append(days, d)
		bars = append(bars, domain.OHLCV{
			Symbol: symbol, Date: d,
			Open: 10, High: 10.2, Low: 9.8, Close: 10,
			Volume: 1_000_000, Turnover: ptrF64(10e6),
		})
	}
	prov := marketdata.NewInMemoryProvider()
	prov.LoadOHLCV(symbol, bars)
	prov.SetTradingDays(days)
	prov.LoadStocks([]domain.Stock{{
		Symbol: symbol, Name: "PIT", ListDate: start.AddDate(-2, 0, 0),
	}})

	v := viper.New()
	v.Set("backtest.initial_capital", 1_000_000.0)
	v.Set("backtest.commission_rate", 0.0003)
	v.Set("backtest.slippage_rate", 0.0001)
	v.Set("backtest.risk_free_rate", 0.03)
	eng, err := NewEngine(v, prov, zerolog.Nop())
	require.NoError(t, err)

	rm, err := risk.NewRiskManager(risk.BuiltinPolicy().Config, zerolog.Nop())
	require.NoError(t, err)
	eng.SetRiskManager(rm)
	return eng
}

func runPITProbe(t *testing.T, eng *Engine, stratName, symbol string) (*BacktestResponse, error) {
	t.Helper()
	return eng.RunBacktest(context.Background(), BacktestRequest{
		Strategy:       stratName,
		StockPool:      []string{symbol},
		StartDate:      pitWiringStart,
		EndDate:        pitWiringEnd,
		InitialCapital: 1_000_000,
		// 显式钉 same_close：本判据与成交口径无关，处理组/对照组必须同口径。
		FillTiming: string(FillTimingSameClose),
	})
}

// pitView 造一份只拦 symbol 的名单视图，`asOf` 取公告时刻。
func pitView(t *testing.T, symbol string, announce, effective, expires time.Time) *BlacklistPIT {
	t.Helper()
	return pitViewAt(t, announce, symbol, announce, effective, expires)
}

// pitViewAt 单独给出名单快照时点 `asOf`：公告晚于 asOf 是合法数据
// （名单快照先行、条目后来公告），PIT 判的是「公告日之前不可见」。
func pitViewAt(t *testing.T, asOf time.Time, symbol string, announce, effective, expires time.Time) *BlacklistPIT {
	t.Helper()
	list := risk.BlacklistList{
		ListID: "gov-pit-e2e",
		Entries: []risk.BlacklistEntry{{
			Symbol:        symbol,
			Reason:        "e2e governance block",
			Source:        "csrc",
			AnnounceTime:  announce,
			EffectiveFrom: effective,
			ExpiresAt:     expires,
			Status:        risk.BlacklistStatusActive,
		}},
	}
	view, err := NewBlacklistPIT(asOf, list)
	require.NoError(t, err)
	return view
}

func TestBlacklistPITEngineGate(t *testing.T) {
	const symbol = "600000.SH"
	start := mustDate(pitWiringStart)

	t.Run("命中名单的买单不成交；同一信号在未接线时成交", func(t *testing.T) {
		const blockedName, controlName = "pit_wiring_blocked", "pit_wiring_control"
		registerPITProbe(t, blockedName, symbol)
		registerPITProbe(t, controlName, symbol)

		blocked := pitProbeEngine(t, symbol)
		blocked.SetBlacklistPIT(pitView(t, symbol,
			start.AddDate(0, 0, -2), start.AddDate(0, 0, -1), start.AddDate(0, 0, 30)))
		resp, err := runPITProbe(t, blocked, blockedName, symbol)
		require.NoError(t, err)
		require.NotEqual(t, "failed", resp.Status, "被拒的是开仓，不是 run；status=%s err=%s invalid=%v", resp.Status, resp.Error, resp.InvalidReasons)
		assert.Empty(t, resp.Trades, "名单里的标的在生效窗口内不得成交（开仓被拦）")

		control := pitProbeEngine(t, symbol)
		resp, err = runPITProbe(t, control, controlName, symbol)
		require.NoError(t, err)
		require.NotEqual(t, "failed", resp.Status, "status=%s err=%s invalid=%v", resp.Status, resp.Error, resp.InvalidReasons)
		assert.NotEmpty(t, resp.Trades,
			"对照组未接线：同一信号必须成交 —— 否则处理组的空成交不能归因到名单")
	})

	t.Run("名单 as_of 晚于首个回放日 ⇒ run 起点失败（事后名单不得回灌）", func(t *testing.T) {
		const name = "pit_wiring_future_list"
		registerPITProbe(t, name, symbol)

		eng := pitProbeEngine(t, symbol)
		// asOf 落在窗口中间：03-10 才成立的名单不能拿来判 03-02 的决策。
		eng.SetBlacklistPIT(pitView(t, symbol,
			start.AddDate(0, 0, 8), start.AddDate(0, 0, 8), start.AddDate(0, 0, 30)))

		_, err := runPITProbe(t, eng, name, symbol)
		require.Error(t, err, "事后名单回灌必须让 run 失败，而不是按它拦截")
		assert.Contains(t, err.Error(), "事后名单不得回灌")

		var resp *BacktestResponse
		if resp != nil {
			require.Empty(t, resp.PortfolioValues, "失败 run 不得产出权益点")
		}
	})
}

// TestBlacklistAdmitOpen_FailClosedAndSellNotGated 钉接线处三条口径：
// 未接线放行、公告未发生的条目不拦、判不了（决策时点早于 as_of）拒绝。
func TestBlacklistAdmitOpen_FailClosedAndSellNotGated(t *testing.T) {
	const symbol = "600000.SH"
	day := mustDate("2026-03-05")
	logger := zerolog.Nop()

	eng := &Engine{}
	assert.True(t, eng.blacklistAdmitOpen(symbol, day, logger), "未接线时必须放行（行为与接线前一致）")

	eng.SetBlacklistPIT(pitViewAt(t, day.AddDate(0, 0, -10), symbol,
		day.AddDate(0, 0, 1), // 名单快照在决策之前，但条目公告在决策之后
		day.AddDate(0, 0, -5), day.AddDate(0, 0, 30)))
	assert.True(t, eng.blacklistAdmitOpen(symbol, day, logger),
		"公告尚未发生 ⇒ 条目对决策不可见（禁止入库即生效）")

	eng.SetBlacklistPIT(pitView(t, symbol,
		day.AddDate(0, 0, -5), day.AddDate(0, 0, -5), day.AddDate(0, 0, 30)))
	assert.False(t, eng.blacklistAdmitOpen(symbol, day, logger), "生效窗口内必须拒绝开仓")

	// 决策时点早于名单 as_of ⇒ 判不了（视图报错）⇒ 拒绝，不得当作无名单。
	eng.SetBlacklistPIT(pitView(t, symbol,
		day.AddDate(0, 0, 5), day.AddDate(0, 0, 5), day.AddDate(0, 0, 30)))
	assert.False(t, eng.blacklistAdmitOpen(symbol, day, logger),
		"名单快照晚于决策时点 ⇒ 不可判 ⇒ fail-closed")
}
