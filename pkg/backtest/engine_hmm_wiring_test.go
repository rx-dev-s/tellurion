package backtest

// V-08.P3 的接线判据：日循环真的把 HMM 在线推断写进 run 观测与读面。
//
// 单测（pkg/risk）证的是「估计器能算」；本用例证的是「引擎真的在算」：
// 注入 in-process RiskManager 跑一次真 run，收尾报告必须能读到 HMM 的可用天数、
// 最后一次后验与估计身份。删掉日循环里的 `HMM: hmmEstimate` 或 `rc.hmmSession`
// 的传递，这条会红。

import (
	"context"
	"math"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	st "tellurion/pkg/backtest/state"
	"tellurion/pkg/risk"
)

func TestEngineRecordsHMMObservation(t *testing.T) {
	registerQT63Probe(t)

	const (
		days  = 90
		runID = "v08-hmm-consumption"
	)
	sc := provenanceBaseline()
	sc.days = days
	prov := provenanceProvider(t, sc.pool, days)
	eng, err := NewEngine(provenanceViper(sc.seed, sc.commission, sc.slippage, sc.stampTax), prov, zerolog.Nop())
	require.NoError(t, err)
	applyOptions(eng, provenanceBaseOptions(t))

	// 基线配置要求 200 个交易日才做 regime 判定；本用例要的是「日循环接线」，
	// 把均线/波动窗收到 20 天，90 天的夹具就足以让 HMM 走到可用状态。
	rm, err := risk.NewRiskManager(risk.RiskManagerConfig{
		TargetVolatility:    0.15,
		MaxPositionWeight:   0.10,
		MinPositionWeight:   0.01,
		ATRPeriod:           14,
		BaseMultiplier:      2.0,
		BullMultiplier:      1.5,
		BearMultiplier:      3.0,
		SidewaysMultiplier:  2.0,
		TakeProfitMult:      3.0,
		VolLookbackDays:     60,
		AnnualizationFactor: math.Sqrt(252),
		FastMAPeriod:        10,
		SlowMAPeriod:        20,
		RegimeVolLookback:   20,
	}, zerolog.Nop())
	require.NoError(t, err)
	eng.SetRiskManager(rm)

	resp, err := eng.RunBacktest(context.Background(), BacktestRequest{
		Strategy:       qt63ProbeName,
		StockPool:      sc.pool,
		StartDate:      provenanceTestStart.Format("2006-01-02"),
		EndDate:        provenanceTestStart.AddDate(0, 0, days-1).Format("2006-01-02"),
		InitialCapital: 1_000_000,
		RiskFreeRate:   ptrF64(0.03),
		RunID:          runID,
	})
	require.NoError(t, err)
	require.Equal(t, StatusCompleted, resp.Status)

	report, found := eng.GetBacktestMonitorReport(runID)
	require.True(t, found)
	require.NotNil(t, report)

	require.Equal(t, st.ProcessStatusOK, report.HMM.Status,
		"HMM 是本 run 的日循环算出来的（provenance=%q err=%q）",
		report.HMM.Provenance, report.HMM.ProvenanceError)
	require.Greater(t, report.HMM.DaysAvailable, 0, "run 里至少要有一天给出可用后验")
	require.NotEmpty(t, report.HMM.LastPosterior, "读面必须带最后一次可用后验")
	require.Equal(t, report.HMM.LastStates, len(report.HMM.LastPosterior))
	require.NotEmpty(t, report.HMM.Provenance, "HMM 汇总必须带估计身份")
	require.Empty(t, report.HMM.ProvenanceError)
	require.Contains(t, report.HMM.Provenance, "status=ok")
	require.Greater(t, report.HMM.Window, 0)
	require.Greater(t, report.HMM.MaxStates, 0)
	// 规则基线不被 HMM 改写：趋势仍在词表内（本用例只钉接线，不钉方向）。
	require.Contains(t, []string{"bull", "bear", "sideways"}, report.Regime.DominantTrend)
}
