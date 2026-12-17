package wiring

// event_kernel_test.go：事件内核生产装配的两条腿。
//
//  1. `eventBarSource` 只按 signals 的标的取数，缺行情即拒绝（不静默当成 0）；
//  2. `eventMetricsRunner` 用 `pkg/backtest/metrics`（唯一实现）补齐指标，
//     并声明 `same_close` 成交口径 + `same_close_fill` 偏差。

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
	cengine "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/backtest"
	"tellurion/pkg/backtest/metrics"
	"tellurion/pkg/event"
	"tellurion/pkg/marketdata"
	"tellurion/pkg/storage"
)

// fakeReader 是 `marketdata.BarReader` 的内存实现（按 symbol 返回预置行）。
// fakeReader 按 [start, end] 过滤（与生产 Router 的窗口语义一致；不过滤会让
// 暖机 / run 窗口的边界测试失去意义），并按频率过滤（同一 symbol 可以同时
// 预置日线与分钟行：日线取数不会把分钟行当 bar，日内预热也不会取到日线）。
type fakeReader struct {
	rows map[string][]market.OHLCV
}

func (f fakeReader) Bars(_ context.Context, freq market.Frequency, symbol string, start, end time.Time) ([]market.OHLCV, error) {
	out := make([]market.OHLCV, 0, len(f.rows[symbol]))
	for _, row := range f.rows[symbol] {
		if row.Frequency != freq {
			continue
		}
		day := time.Date(row.Date.Year(), row.Date.Month(), row.Date.Day(), 0, 0, 0, 0, time.UTC)
		if day.Before(time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)) {
			continue
		}
		if day.After(time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)) {
			continue
		}
		out = append(out, row)
	}
	return out, nil
}

func testAssembler(t *testing.T) *marketdata.BarAssembler {
	t.Helper()
	asm, err := newEventBarAssembler()
	require.NoError(t, err)
	return asm
}

// dailyRow 造一条合法日线行（收盘后 15:00 CST 可见）。
func dailyRow(symbol string, day time.Time, close float64) market.OHLCV {
	visible := time.Date(day.Year(), day.Month(), day.Day(), 15, 0, 0, 0, time.FixedZone("CST", 8*3600))
	return market.OHLCV{
		Symbol:    symbol,
		Date:      day,
		Open:      close,
		High:      close * 1.01,
		Low:       close * 0.99,
		Close:     close,
		Volume:    1_000_000,
		Frequency: market.Freq1d,
		VisibleAt: visible,
	}
}

// intradayRow 造一条分钟 bar（CST 时点，一分钟后可见 —— 1m 线口径：
// 09:59 的 bar 10:00 才可见）。
func intradayRow(symbol string, day time.Time, hour, minute int, open, close float64) market.OHLCV {
	ts := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, market.AsiaShanghai)
	return market.OHLCV{
		Symbol:    symbol,
		Date:      ts,
		Open:      open,
		High:      math.Max(open, close) * 1.001,
		Low:       math.Min(open, close) * 0.999,
		Close:     close,
		Volume:    10_000,
		Frequency: market.Freq1m,
		VisibleAt: ts.Add(time.Minute),
	}
}

func TestEventBarSourceUsesSignalSymbols(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10), dailyRow("600000.SH", day2, 10.2)},
		"000001.SZ": {dailyRow("000001.SZ", day1, 12), dailyRow("000001.SZ", day2, 11.8)},
		"999999.SH": {dailyRow("999999.SH", day1, 1)}, // 不在 signals 里：不该被取
	}}
	src := &eventBarSource{router: reader, asm: testAssembler(t)}

	req := cengine.BacktestRequest{
		StartDate: "2026-09-01",
		EndDate:   "2026-09-02",
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
			{Symbol: "000001.SZ", Weight: 0.5, AsOf: "2026-09-01"},
		},
	}
	bars, err := src.DailyBars(context.Background(), req)
	require.NoError(t, err)
	require.Len(t, bars, 4, "只取 signals 里的两个标的 × 两个交易日")
	for _, bar := range bars {
		assert.NotEqual(t, "999999.SH", bar.Symbol(), "不在 signals 里的标的不得进入事件内核")
	}
}

func TestEventBarSourceFailsOnMissingBars(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10)},
	}}
	src := &eventBarSource{router: reader, asm: testAssembler(t)}

	_, err := src.DailyBars(context.Background(), cengine.BacktestRequest{
		StartDate: "2026-09-01",
		EndDate:   "2026-09-02",
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
			{Symbol: "000001.SZ", Weight: 0.5, AsOf: "2026-09-01"},
		},
	})
	require.Error(t, err, "缺行情的信号标的必须让 run 失败")
	assert.Contains(t, err.Error(), "000001.SZ")

	_, err = src.DailyBars(context.Background(), cengine.BacktestRequest{
		StartDate: "2026-09-01",
		EndDate:   "2026-09-02",
	})
	assert.Error(t, err, "没有 signals 就没有标的可推进")
}

func TestEventMetricsRunnerUsesSharedMetrics(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10), dailyRow("600000.SH", day2, 10.5)},
	}}
	src := &eventBarSource{router: reader, asm: testAssembler(t)}
	rec := &captureReferenceRecorder{}
	runner := &eventMetricsRunner{
		kernel:   event.NewKernel(src, event.KernelConfig{}),
		recorder: rec,
		phase:    backtest.PhaseBeforeK3,
	}

	req := cengine.BacktestRequest{
		Strategy:       event.WeightReplayStrategy,
		StockPool:      []string{"600000.SH"},
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-02",
		InitialCapital: 100_000,
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
		},
	}
	resp, err := runner.RunBacktest(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.GreaterOrEqual(t, resp.TotalTrades, 1)

	// 指标必须等于「同一份权益曲线 + 成交」经唯一实现算出来的值（不另写公式）。
	want := metrics.GenerateBacktestResult(
		resp.PortfolioValues, resp.Trades, backtest.DefaultRiskFreeRate,
		day1, day2, req.InitialCapital,
	)
	assert.Equal(t, want.TotalReturn, resp.TotalReturn)
	assert.Equal(t, want.SharpeRatio, resp.SharpeRatio)
	assert.Equal(t, want.SortinoRatio, resp.SortinoRatio)
	assert.Equal(t, want.MaxDrawdown, resp.MaxDrawdown)
	assert.Equal(t, want.CalmarRatio, resp.CalmarRatio)
	assert.Equal(t, want.TotalTrades, resp.TotalTrades)

	// 成交口径：事件内核按当日 bar 收盘成交。
	assert.Equal(t, string(cengine.FillTimingSameClose), resp.FillTiming)
	assert.Contains(t, resp.KnownBias, "same_close_fill")

	// K3 切片 D：reference 产物必须落坐标账本（坐标 / 引擎 / 阶段 / 两份输入哈希）。
	require.NotNil(t, rec.rec, "reference run 必须写入账本")
	assert.Equal(t, event.KernelName, rec.rec.Engine)
	assert.Equal(t, string(backtest.PhaseBeforeK3), rec.rec.AuthorityPhase)
	assert.Len(t, rec.rec.DefinitionHash, 64)
	assert.Len(t, rec.rec.SignalsHash, 64)
	assert.NotEmpty(t, rec.rec.RunID, "调用方没给 run_id 时必须派生确定性坐标")
	require.Len(t, resp.ID, 64, "派生坐标是 64 位 hex（sha256）")
	assert.Equal(t, resp.ID, rec.rec.RunID)
	assert.Contains(t, string(rec.rec.MetricsJSON), `"total_return"`)

	// E-V31-3 P0（2026-12-18）：账本里的 metrics 必须就是响应里的 metrics。
	// 两者一旦分叉，读侧会拿到一组与响应不同的结论（真栈复验的原始缺陷形态）。
	var recorded referenceMetrics
	require.NoError(t, json.Unmarshal(rec.rec.MetricsJSON, &recorded), "metrics_json 必须是可解码的摘要求")
	assert.Equal(t, resp.TotalTrades, recorded.TotalTrades, "响应与账本的成交笔数必须同源")
	assert.Equal(t, resp.TotalReturn, recorded.TotalReturn, "响应与账本的总收益必须同源")
	assert.Equal(t, resp.SharpeRatio, recorded.SharpeRatio)
	assert.Equal(t, resp.FillTiming, recorded.FillTiming)
}

// conflictReferenceRecorder 模拟账号本的冲突分支：同一个 run_id 被要求承载
// 第二组 metrics（环境身份回灌后重发同一请求）。
type conflictReferenceRecorder struct{}

func (conflictReferenceRecorder) SaveReferenceRun(context.Context, *storage.ReferenceRunRecord) error {
	return errors.Join(storage.ErrReferenceRunConflict, errors.New("metrics_json differs"))
}

// TestReferenceRunConflictIsExplicitConflict 钉住冲突的**外层语义**：同一个
// 内容寻址坐标对应第二组 metrics 时，run 必须失败且按 409/CONFLICT 上报，
// 不能回一份 200 的响应（那正是「响应 0 成交、库里 1 笔」的来源）。
func TestReferenceRunConflictIsExplicitConflict(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10), dailyRow("600000.SH", day2, 10.5)},
	}}
	runner := &eventMetricsRunner{
		kernel:   event.NewKernel(&eventBarSource{router: reader, asm: testAssembler(t)}, event.KernelConfig{}),
		recorder: conflictReferenceRecorder{},
		phase:    backtest.PhaseBeforeK3,
	}

	resp, err := runner.RunBacktest(context.Background(), cengine.BacktestRequest{
		Strategy:       event.WeightReplayStrategy,
		StockPool:      []string{"600000.SH"},
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-02",
		InitialCapital: 100_000,
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
		},
	})
	require.Error(t, err, "同坐标 + 新 metrics 不得返回成功响应")
	assert.Nil(t, resp)
	assert.ErrorIs(t, err, storage.ErrReferenceRunConflict)
	assert.Equal(t, http.StatusConflict, httpserver.StatusForAppError(err),
		"冲突必须映射为 409/CONFLICT，不能拍平成 500")
}

// captureReferenceRecorder 是 reference 账本的测试替身（捕获最近一次写入）。
type captureReferenceRecorder struct {
	rec *storage.ReferenceRunRecord
}

func (c *captureReferenceRecorder) SaveReferenceRun(_ context.Context, rec *storage.ReferenceRunRecord) error {
	c.rec = rec
	return nil
}

// TestEventKernelReferenceRunIDIsDeterministic 钉住「同输入 → 同坐标」：
// 两次同输入 run 派生出同一个 run_id（账本写入天然幂等），且信号顺序不影响哈希。
func TestEventKernelReferenceRunIDIsDeterministic(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10), dailyRow("600000.SH", day2, 10.5)},
		"000001.SZ": {dailyRow("000001.SZ", day1, 12), dailyRow("000001.SZ", day2, 12.2)},
	}}

	base := cengine.BacktestRequest{
		Strategy:       event.WeightReplayStrategy,
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-02",
		InitialCapital: 100_000,
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.4, AsOf: "2026-09-01"},
			{Symbol: "000001.SZ", Weight: 0.4, AsOf: "2026-09-01"},
		},
	}
	runOnce := func(req cengine.BacktestRequest) (*cengine.BacktestResponse, *storage.ReferenceRunRecord) {
		rec := &captureReferenceRecorder{}
		runner := &eventMetricsRunner{
			kernel:   event.NewKernel(&eventBarSource{router: reader, asm: testAssembler(t)}, event.KernelConfig{}),
			recorder: rec,
			phase:    backtest.PhaseBeforeK3,
		}
		resp, err := runner.RunBacktest(context.Background(), req)
		require.NoError(t, err)
		require.NotNil(t, rec.rec)
		return resp, rec.rec
	}

	r1, rec1 := runOnce(base)
	shuffled := base
	shuffled.Signals = []cengine.SignalWeight{base.Signals[1], base.Signals[0]}
	r2, rec2 := runOnce(shuffled)

	assert.Equal(t, r1.ID, r2.ID, "同输入（信号顺序无关）必须派生出同一个坐标")
	assert.Equal(t, rec1.DefinitionHash, rec2.DefinitionHash)
	assert.Equal(t, rec1.SignalsHash, rec2.SignalsHash)
}

// K3 收尾：事件内核必须能绑 V3 身份，且身份真的落账（不能被吞）。
func TestEventMetricsRunnerBindsRunIdentity(t *testing.T) {
	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {dailyRow("600000.SH", day1, 10), dailyRow("600000.SH", day2, 10.5)},
	}}
	req := cengine.BacktestRequest{
		Strategy:       event.WeightReplayStrategy,
		StockPool:      []string{"600000.SH"},
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-02",
		InitialCapital: 100_000,
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
		},
	}
	newRunner := func() (*eventMetricsRunner, *captureReferenceRecorder) {
		rec := &captureReferenceRecorder{}
		return &eventMetricsRunner{
			kernel:   event.NewKernel(&eventBarSource{router: reader, asm: testAssembler(t)}, event.KernelConfig{}),
			recorder: rec,
			phase:    backtest.PhaseAfterK3,
		}, rec
	}

	plain, plainRec := newRunner()
	plainResp, err := plain.RunBacktest(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, plainRec.rec)

	id := backtest.RunIdentity{
		DefinitionHash: strings.Repeat("a", 64),
		ProtocolHash:   strings.Repeat("b", 64),
		UniverseRef:    "universe:cn",
		LabelRef:       "label:v1",
	}
	bound, boundRec := newRunner()
	boundResp, err := bound.RunBacktestWithIdentity(context.Background(), req, id)
	require.NoError(t, err)
	require.NotNil(t, boundRec.rec, "带身份的 run 必须落账")

	assert.Equal(t, event.KernelName, boundRec.rec.Engine)
	assert.Equal(t, string(backtest.PhaseAfterK3), boundRec.rec.AuthorityPhase)
	var got map[string]string
	require.NoError(t, json.Unmarshal(boundRec.rec.IdentityJSON, &got), "identity_json 必须是 JSON 对象")
	assert.Equal(t, id.DefinitionHash, got["definition_hash"], "definition_hash 必须落账（不允许绑了但被吞）")
	assert.Equal(t, id.ProtocolHash, got["protocol_hash"])
	assert.Equal(t, id.UniverseRef, got["universe_ref"])
	assert.Equal(t, id.LabelRef, got["label_ref"])
	assert.NotEqual(t, plainResp.ID, boundResp.ID, "不同策略版本身份必须是不同坐标")
}

// 身份形状非法时必须在执行前拒绝：kernel 留空，证明根本没走到执行。
func TestEventMetricsRunnerRejectsMalformedIdentityBeforeExecution(t *testing.T) {
	rec := &captureReferenceRecorder{}
	runner := &eventMetricsRunner{recorder: rec, phase: backtest.PhaseAfterK3}

	_, err := runner.RunBacktestWithIdentity(context.Background(), cengine.BacktestRequest{
		Strategy: "momentum", StartDate: "2026-09-01", EndDate: "2026-09-02",
	}, backtest.RunIdentity{DefinitionHash: "abc"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "definition_hash")
	assert.Nil(t, rec.rec, "被拒的身份不得落账")
}
