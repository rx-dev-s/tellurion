package plugins

// CORE-REFRUN-INPUT-DRIFT-01：打分排名型策略在分数并列（tie）时必须按
// (score desc, symbol asc) 全序裁决，不得依赖 Go map 遍历顺序与 sort.Slice 非稳定排序。
//
// 判据：4 个标的喂入数值完全相同的 K 线（⇒ 分数严格相等），top_n=2 时任何一次调用
// 选出的买入标的必须都是字典序最小的前两个 ["000001.SZ", "000002.SZ"]，与 map 插入顺序、
// 重复执行次数无关。

import (
	"context"
	"reflect"
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"

	"tellurion/pkg/domain"
	"tellurion/pkg/strategy"
)

func tieTestBars(n int, base, step float64, spikeLast float64) []domain.OHLCV {
	out := make([]domain.OHLCV, 0, n)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		c := base + float64(i)*step
		vol := 1000.0 + float64(i)*10
		if spikeLast > 0 && i == n-1 {
			c = spikeLast
			vol = 5000
		}
		day := start.AddDate(0, 0, i)
		out = append(out, domain.OHLCV{
			Symbol: "unused-per-key",
			Date:   day,
			Open:   c * 0.995,
			High:   c * 1.005,
			Low:    c * 0.99,
			Close:  c,
			Volume: vol,
		})
	}
	return out
}

func identicalSymbolBars(symbols []string, template []domain.OHLCV, orders [][]int) []map[string][]domain.OHLCV {
	res := make([]map[string][]domain.OHLCV, 0, len(orders))
	for _, ord := range orders {
		m := make(map[string][]domain.OHLCV, len(symbols))
		for _, idx := range ord {
			sym := symbols[idx]
			cp := make([]domain.OHLCV, len(template))
			copy(cp, template)
			for j := range cp {
				cp[j].Symbol = sym
			}
			m[sym] = cp
		}
		res = append(res, m)
	}
	return res
}

func buySymbolSeq(signals []strategy.Signal) []string {
	out := make([]string, 0, len(signals))
	for _, s := range signals {
		if s.Action == "buy" {
			out = append(out, s.Symbol)
		}
	}
	return out
}

func TestTopNRankingTieBreakBySymbolAsc(t *testing.T) {
	symbols := []string{"600000.SH", "000002.SZ", "000004.SZ", "000001.SZ"}
	perms := [][]int{
		{0, 1, 2, 3},
		{3, 2, 1, 0},
		{1, 3, 0, 2},
		{2, 0, 3, 1},
		{1, 0, 3, 2},
	}
	want := []string{"000001.SZ", "000002.SZ"}

	pe, pb, roe := 10.0, 1.0, 0.2
	valReader := strategy.ValuationReader(func(univ []string) map[string]domain.DailyBasicValuation {
		out := make(map[string]domain.DailyBasicValuation, len(univ))
		for _, s := range univ {
			out[s] = domain.DailyBasicValuation{PE: &pe, PB: &pb}
		}
		return out
	})
	fundamentals := make(map[string]strategy.FundamentalSeries, len(symbols))
	for _, s := range symbols {
		fundamentals[s] = strategy.FundamentalSeries{{Date: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), ROE: &roe}}
	}

	cases := []struct {
		name string
		fn   func() strategy.Strategy
		bars []domain.OHLCV
	}{
		{
			name: "momentum",
			fn: func() strategy.Strategy {
				return &momentumStrategy{params: MomentumConfig{LookbackDays: 10, TopN: 2, RebalanceFrequency: "daily"}}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "value",
			fn: func() strategy.Strategy {
				return &valueStrategy{params: ValueConfig{LookbackDays: 20, TopN: 2, RebalanceFrequency: "daily"}}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "quality",
			fn: func() strategy.Strategy {
				return &qualityStrategy{params: QualityConfig{LookbackDays: 20, TopN: 2, RebalanceFrequency: "daily", MinROE: -1e9}}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "value_screening",
			fn: func() strategy.Strategy {
				return &valueScreeningStrategy{
					params:          ValueScreeningConfig{PEMax: 100, PBMax: 100, ROEMin: 0.01, MomentumDays: 10, TopN: 2, RebalanceFrequency: "daily"},
					valuationReader: valReader,
					fundamentals:    fundamentals,
				}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "multi_factor_price",
			fn: func() strategy.Strategy {
				return &multiFactorStrategy{params: MultiFactorConfig{
					LookbackDays: 10, TopN: 2,
					ValueWeight: 0, QualityWeight: 0, MomentumWeight: 1,
					RebalanceFrequency: "daily",
				}}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "multi_factor_factor_cache",
			fn: func() strategy.Strategy {
				return &multiFactorStrategy{
					params: MultiFactorConfig{
						LookbackDays: 10, TopN: 2,
						ValueWeight: 0, QualityWeight: 0, MomentumWeight: 1,
						RebalanceFrequency: "daily",
					},
					factorReader: strategy.FactorZScoreReader(func(_ cdom.FactorType, _ time.Time, _ string) (float64, bool) {
						return 1.0, true
					}),
				}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
		{
			name: "volume_price_trend",
			fn: func() strategy.Strategy {
				return &vptStrategy{params: VPTConfig{SMALookback: 5, TopN: 2}}
			},
			bars: tieTestBars(40, 10, 0.05, 0),
		},
		{
			name: "volatility_breakout",
			fn: func() strategy.Strategy {
				return &volBreakoutStrategy{params: VolBreakoutConfig{ATRPeriod: 14, ATRMultiplier: 2, Lookback: 20, TopN: 2}}
			},
			bars: tieTestBars(45, 10, 0.01, 12),
		},
		{
			name: "example",
			fn: func() strategy.Strategy {
				return &exampleStrategy{params: ExampleConfig{Period: 5, TopN: 2, BuyThreshold: 0.0001}}
			},
			bars: tieTestBars(40, 10, 0.1, 0),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inputs := identicalSymbolBars(symbols, tc.bars, perms)
			var baseline []strategy.Signal
			for iter := 0; iter < 200; iter++ {
				in := inputs[iter%len(inputs)]
				sig, err := tc.fn().GenerateSignals(context.Background(), in, &domain.Portfolio{})
				if err != nil {
					t.Fatalf("iter=%d GenerateSignals err: %v", iter, err)
				}
				gotSyms := buySymbolSeq(sig)
				if !reflect.DeepEqual(gotSyms, want) {
					t.Fatalf("iter=%d 并列 top_n 结果不稳定或不按 symbol 升序：got %v, want %v（全信号 %+v）", iter, gotSyms, want, sig)
				}
				if iter == 0 {
					baseline = sig
				} else if !reflect.DeepEqual(sig, baseline) {
					t.Fatalf("iter=%d 完整信号切片与首次不一致（sig=%+v, first=%+v）", iter, sig, baseline)
				}
			}
		})
	}
}
