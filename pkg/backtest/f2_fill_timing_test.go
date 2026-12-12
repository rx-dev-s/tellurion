package backtest

// F2 护栏（引擎层）：总收益以**期初资金**为分母，且订正 C1 后两种成交口径
// 在「首日无成交」时逐位相等。
//
// 审计 §3.2：分母取第一个权益点会把首日盈亏/费用吃掉，首日下跌时严重低估
// 收益。指标层由 f2_basis_test.go 钉住；这里补引擎输出层：
//   - 首日无成交 ⇒ next_open 与 same_close 的 TotalReturn 必须完全相等；
//   - same_close 且首日有成交 ⇒ TotalReturn = (末点权益 − 期初资金) / 期初资金，
//     而不是 (末点 − 首点) / 首点（首点已含当日费用，二者可区分）。

import (
	"context"
	"math"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"tellurion/pkg/domain"
	"tellurion/pkg/strategy"
)

type f2NoopStrategy struct {
	*strategy.BaseStrategy
}

func (f2NoopStrategy) GenerateSignals(context.Context, map[string][]domain.OHLCV, *domain.Portfolio) ([]strategy.Signal, error) {
	return nil, nil
}

func (f2NoopStrategy) Weight(strategy.Signal, float64) float64 { return 0 }

// f2FirstDayBuyStrategy 在空仓时每天发一次买入信号：配合 3 天数据，
// 首日就会成交（same_close 按当日收盘、next_open 按次日开盘）。
type f2FirstDayBuyStrategy struct {
	*strategy.BaseStrategy
}

func (f2FirstDayBuyStrategy) GenerateSignals(_ context.Context, bars map[string][]domain.OHLCV, portfolio *domain.Portfolio) ([]strategy.Signal, error) {
	if portfolio != nil && len(portfolio.Positions) > 0 {
		return nil, nil
	}
	series := bars["600519.SH"]
	if len(series) == 0 {
		return nil, nil
	}
	last := series[len(series)-1]
	return []strategy.Signal{{
		Symbol:    "600519.SH",
		Action:    "buy",
		Direction: cdom.DirectionLong,
		Strength:  1.0,
		Date:      last.Date,
	}}, nil
}

func (f2FirstDayBuyStrategy) Weight(strategy.Signal, float64) float64 { return 0.5 }

var f2RegisterOnce sync.Once

func f2RegisterStrategies(t *testing.T) {
	t.Helper()
	var err error
	f2RegisterOnce.Do(func() {
		err = strategy.DefaultRegistry.RegisterFactory(func() strategy.Strategy {
			return &f2NoopStrategy{BaseStrategy: strategy.NewBaseStrategy("f2_noop", "F2 无信号（首日无成交判据）")}
		})
		if err == nil {
			err = strategy.DefaultRegistry.RegisterFactory(func() strategy.Strategy {
				return &f2FirstDayBuyStrategy{BaseStrategy: strategy.NewBaseStrategy("f2_buy_day1", "F2 首日买入（基准分母判据）")}
			})
		}
	})
	require.NoError(t, err)
}

func f2Bars() map[string][]domain.OHLCV {
	const sym = "600519.SH"
	return map[string][]domain.OHLCV{
		sym: {
			d6DailyBar(sym, d6Day, 10.00, 10.60, 9.98, 10.50),
			d6DailyBar(sym, d6Day.AddDate(0, 0, 1), 10.50, 10.55, 10.20, 10.22),
			d6DailyBar(sym, d6Day.AddDate(0, 0, 2), 10.22, 10.30, 10.10, 10.15),
		},
	}
}

func TestF2_FillTimingTotalReturnEqualWhenFirstDayHasNoFill(t *testing.T) {
	f2RegisterStrategies(t)

	req := BacktestRequest{
		Strategy:       "f2_noop",
		StockPool:      []string{"600519.SH"},
		StartDate:      "2024-01-02",
		EndDate:        "2024-01-04",
		InitialCapital: 1_000_000,
	}

	reqOpen := req
	reqOpen.FillTiming = "next_open"
	respOpen, err := d6Engine(t, f2Bars()).RunBacktest(context.Background(), reqOpen)
	require.NoError(t, err)

	reqClose := req
	reqClose.FillTiming = "same_close"
	respClose, err := d6Engine(t, f2Bars()).RunBacktest(context.Background(), reqClose)
	require.NoError(t, err)

	require.Zero(t, respOpen.TotalTrades, "前提：该策略首日无成交")
	require.Zero(t, respClose.TotalTrades, "前提：该策略首日无成交")
	require.Equal(t, respOpen.TotalReturn, respClose.TotalReturn,
		"首日无成交时两种成交口径的总收益必须逐位相等（C1 回归判据）")
	require.Equal(t, respOpen.AnnualReturn, respClose.AnnualReturn)
}

func TestF2_SameCloseFirstDayFillUsesInitialCapital(t *testing.T) {
	f2RegisterStrategies(t)

	req := BacktestRequest{
		Strategy:       "f2_buy_day1",
		StockPool:      []string{"600519.SH"},
		StartDate:      "2024-01-02",
		EndDate:        "2024-01-04",
		InitialCapital: 1_000_000,
		FillTiming:     "same_close",
	}
	resp, err := d6Engine(t, f2Bars()).RunBacktest(context.Background(), req)
	require.NoError(t, err)
	require.GreaterOrEqual(t, resp.TotalTrades, 1, "前提：首日发生了成交")
	require.NotEmpty(t, resp.PortfolioValues)

	first := resp.PortfolioValues[0].TotalValue
	last := resp.PortfolioValues[len(resp.PortfolioValues)-1].TotalValue
	require.Less(t, first, 1_000_000.0,
		"首日成交后权益必须低于期初资金（佣金/滑点），否则本用例无法区分两种分母")

	want := (last - 1_000_000) / 1_000_000
	assert.InDelta(t, want, resp.TotalReturn, 1e-12,
		"TotalReturn 必须以期初资金为分母")
	alt := (last - first) / first
	assert.Greater(t, math.Abs(alt-resp.TotalReturn), 1e-9,
		"用首日权益做分母会得到不同数字，必须被这条判据排除")
}
