package wiring

// CORE-REFRUN-INPUT-DRIFT-01 接线层与真库回归（TE-J2-01 正式 fixture + momentum top_n=2）：
//
// 根因（QA 池 A 控制变量实证）：momentum 并列动量日（fixture 窗口内 18 天 000001.SZ 与
// 000002.SZ 动量精确相等，争夺 top_n=2 的第 2 席）时，策略内 sort.Slice 无 symbol tie-break
// 且输入来自 Go map range ⇒ 同一真实输入每次选中标的子集不同 ⇒ 成交与 total_return 不同 ⇒
// 同一派生坐标 run_id 撞 E-V31-3 metrics_json 冲突闸（HTTP 409）。
//
// 本文件判据：
//  1. 同一真实输入连续重算：坐标 run_id 与 metrics 完全相同、幂等落账成功（不放宽 E-V31-3）；
//  2. 改变影响结果的真实输入（参数 / locked_params / 黑名单可见性 ⇒ params_hash 或名单变化，
//     或价格变化 ⇒ 同坐标不同 metrics）：分别表现为「换坐标」或「同坐标异 metrics 报 409 冲突
//     且旧行原样保留」，旧 metrics 绝不被误覆盖；
//  3. 真库腿（TEST_DATABASE_DSN 指向库名含 _test 的一次性库，未设时须显式 SKIP_DB_TESTS=1）
//     在真实 quant.reference_runs 上验证 10 次连续重算幂等成功。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
	cengine "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"

	"tellurion/pkg/backtest"
	"tellurion/pkg/event"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
)

// eV31Recorder 在内存中严格模拟 quant.reference_runs 的 E-V31-3 幂等/冲突语义：
// 同 run_id 且 (engine, authority_phase, definition_hash, signals_hash, identity_json,
// metrics_json) 全同 ⇒ no-op 成功；任一项不同 ⇒ ErrReferenceRunConflict，原行不动。
type eV31Recorder struct {
	rows map[string]*storage.ReferenceRunRecord
}

func newEV31Recorder() *eV31Recorder {
	return &eV31Recorder{rows: make(map[string]*storage.ReferenceRunRecord)}
}

func (r *eV31Recorder) SaveReferenceRun(_ context.Context, rec *storage.ReferenceRunRecord) error {
	if existing, ok := r.rows[rec.RunID]; ok {
		same := existing.Engine == rec.Engine &&
			existing.AuthorityPhase == rec.AuthorityPhase &&
			existing.DefinitionHash == rec.DefinitionHash &&
			existing.SignalsHash == rec.SignalsHash &&
			bytes.Equal(existing.IdentityJSON, rec.IdentityJSON) &&
			bytes.Equal(existing.MetricsJSON, rec.MetricsJSON)
		if same {
			return nil
		}
		return fmt.Errorf("%w: run_id %q already recorded with a different input identity or metrics", storage.ErrReferenceRunConflict, rec.RunID)
	}
	cp := *rec
	cp.IdentityJSON = append([]byte(nil), rec.IdentityJSON...)
	cp.MetricsJSON = append([]byte(nil), rec.MetricsJSON...)
	r.rows[rec.RunID] = &cp
	return nil
}

type driftFixtureDoc struct {
	Market struct {
		DailyBars []struct {
			Symbol    string  `json:"symbol"`
			TradeDate string  `json:"trade_date"`
			Open      float64 `json:"open"`
			High      float64 `json:"high"`
			Low       float64 `json:"low"`
			Close     float64 `json:"close"`
			Volume    float64 `json:"volume"`
		} `json:"daily_bars"`
	} `json:"market"`
}

// loadJ201Bars 读取仓内 TE-J2-01 正式 fixture；仓内语料缺失直接 Fatalf（绝不 Skip）。
func loadJ201Bars(t *testing.T) (fakeReader, int) {
	t.Helper()
	path := filepath.Join("..", "..", "..", "docs", "test-plans", "fixtures", "j2-01-backtest.json")
	raw, err := os.ReadFile(path)
	require.NoError(t, err, "仓内 TE-J2-01 fixture 必须存在")

	var doc driftFixtureDoc
	require.NoError(t, json.Unmarshal(raw, &doc))

	bySym := make(map[string][]market.OHLCV)
	dates := make([]string, 0)
	closeByDate := make(map[string]map[string]float64)
	for _, b := range doc.Market.DailyBars {
		day, err := time.Parse("2006-01-02", b.TradeDate)
		require.NoError(t, err)
		row := dailyRow(b.Symbol, day, b.Close)
		row.Open = b.Open
		row.High = b.High
		row.Low = b.Low
		row.Volume = b.Volume
		bySym[b.Symbol] = append(bySym[b.Symbol], row)

		if closeByDate[b.TradeDate] == nil {
			closeByDate[b.TradeDate] = make(map[string]float64)
			dates = append(dates, b.TradeDate)
		}
		closeByDate[b.TradeDate][b.Symbol] = b.Close
	}
	// 前提自证：窗口内必须真实存在 000001.SZ 与 000002.SZ 的 10 日动量精确相等日，
	// 否则本回归就失去了触发并列的靶子。
	tieDays := 0
	for i := 10; i < len(dates); i++ {
		d0, d1 := dates[i], dates[i-10]
		p1, ok1 := closeByDate[d1]["000001.SZ"]
		c1, ok2 := closeByDate[d0]["000001.SZ"]
		p2, ok3 := closeByDate[d1]["000002.SZ"]
		c2, ok4 := closeByDate[d0]["000002.SZ"]
		if ok1 && ok2 && ok3 && ok4 {
			m1 := (c1 - p1) / p1
			m2 := (c2 - p2) / p2
			if m1 == m2 {
				tieDays++
			}
		}
	}
	require.Positive(t, tieDays, "fixture 前提：窗口内应存在 000001.SZ/000002.SZ 动量精确并列的交易日")
	t.Logf("fixture 并列动量日数 = %d", tieDays)
	return fakeReader{rows: bySym}, tieDays
}

func j201Request() cengine.BacktestRequest {
	return cengine.BacktestRequest{
		Strategy:       "momentum",
		InitialCapital: 1_000_000,
		StockPool:      []string{"000001.SZ", "000002.SZ", "600000.SH"},
		StrategyParams: map[string]any{"lookback_days": 10, "top_n": 2},
		StartDate:      "2026-10-01",
		EndDate:        "2026-12-17",
	}
}

func j201Resolver() *stubDatasetResolver {
	return &stubDatasetResolver{identity: backtest.DatasetIdentity{
		DataVersion:     "1d:2026-12-17+n=237#c=drift01",
		AdjustmentBasis: "qfq",
	}}
}

// newDriftRunner 用生产同款 newStrategySourceFactory 装配事件内核与 reference 记账。
func newDriftRunner(t *testing.T, reader fakeReader, rec ReferenceRunRecorder, resolver backtest.DatasetVersionResolver, view *risk.BlacklistPIT) *eventMetricsRunner {
	t.Helper()
	barSource := &eventBarSource{router: reader, asm: testAssembler(t)}
	kernel := event.NewKernel(barSource, event.KernelConfig{Blacklist: view}).
		WithStrategySource(newStrategySourceFactory(barSource, reader, nil, zerolog.Nop()))
	return &eventMetricsRunner{
		kernel:          kernel,
		recorder:        rec,
		phase:           backtest.PhaseAfterK3,
		datasetResolver: resolver,
	}
}

func TestReferenceRunTieMomentumSameInputIdempotent(t *testing.T) {
	reader, _ := loadJ201Bars(t)
	req := j201Request()
	ctx := backtest.WithLockedParams(context.Background(), identityTestLockedParams())

	rec := newEV31Recorder()
	runner := newDriftRunner(t, reader, rec, j201Resolver(), nil)

	var first *cengine.BacktestResponse
	var firstMetrics []byte
	for i := 0; i < 30; i++ {
		resp, err := runner.RunBacktest(ctx, req)
		require.NoError(t, err, "第 %d 次同输入重算不得撞 E-V31-3 冲突（不删历史行、不改声明 hash）", i+1)
		require.NotNil(t, resp)
		if i == 0 {
			first = resp
			require.NotNil(t, rec.rows[resp.ID])
			firstMetrics = append([]byte(nil), rec.rows[resp.ID].MetricsJSON...)
		} else {
			assert.Equal(t, first.ID, resp.ID, "第 %d 次同输入重算坐标必须一致", i+1)
			assert.Equal(t, first.TotalReturn, resp.TotalReturn, "第 %d 次 total_return 必须逐位一致", i+1)
			assert.Equal(t, first.TotalTrades, resp.TotalTrades)
			assert.Equal(t, first.SharpeRatio, resp.SharpeRatio)
		}
	}
	require.Len(t, rec.rows, 1, "30 次同输入重算只应落 1 行坐标账本")
	assert.True(t, bytes.Equal(firstMetrics, rec.rows[first.ID].MetricsJSON), "30 次后账本 metrics_json 未漂移")
}

func TestReferenceRunTieMomentumChangedInputsBoundaries(t *testing.T) {
	reader, _ := loadJ201Bars(t)
	baseReq := j201Request()
	baseCtx := backtest.WithLockedParams(context.Background(), identityTestLockedParams())

	t.Run("改策略参数_params_hash变_换坐标且旧坐标保留", func(t *testing.T) {
		rec := newEV31Recorder()
		resolver := j201Resolver()
		base := newDriftRunner(t, reader, rec, resolver, nil)
		r1, err := base.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)

		modReq := baseReq
		modReq.StrategyParams = map[string]any{"lookback_days": 11, "top_n": 2}
		r2, err := base.RunBacktest(baseCtx, modReq)
		require.NoError(t, err)
		require.NotEqual(t, r1.ID, r2.ID, "策略参数变化 ⇒ params_hash 变 ⇒ 派生坐标必须变")

		r1Again, err := base.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)
		assert.Equal(t, r1.ID, r1Again.ID)
		assert.Len(t, rec.rows, 2, "两个不同输入坐标各自保留")

		doc1 := assertStrictReferenceIdentity(t, rec.rows[r1.ID].IdentityJSON)
		doc2 := assertStrictReferenceIdentity(t, rec.rows[r2.ID].IdentityJSON)
		assert.NotEqual(t, doc1.Identities.ParamsHash.Value, doc2.Identities.ParamsHash.Value)
		assert.Equal(t, doc1.Identities.DatasetSnapshotHash.Value, doc2.Identities.DatasetSnapshotHash.Value)
	})

	t.Run("改locked_params_换坐标且同输入幂等", func(t *testing.T) {
		rec := newEV31Recorder()
		base := newDriftRunner(t, reader, rec, j201Resolver(), nil)
		r1, err := base.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)

		ctx2 := backtest.WithLockedParams(context.Background(),
			json.RawMessage(`{"fill_timing":"next_open","slippage_rate":0.001,"commission_rate":0.001}`))
		r2, err := base.RunBacktest(ctx2, baseReq)
		require.NoError(t, err)
		require.NotEqual(t, r1.ID, r2.ID, "commission_rate 变化 ⇒ params_hash 变 ⇒ 换坐标")
		_, err = base.RunBacktest(ctx2, baseReq)
		require.NoError(t, err, "新 locked_params 重算自身同样幂等")
	})

	t.Run("改价格而同坐标_异metrics必须409且不覆盖旧行", func(t *testing.T) {
		rec := newEV31Recorder()
		base := newDriftRunner(t, reader, rec, j201Resolver(), nil)
		r1, err := base.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)
		origMetrics := append([]byte(nil), rec.rows[r1.ID].MetricsJSON...)

		// 只改一个交易日 600000.SH 收盘价 ×1.3：动量与成交价均变 ⇒ metrics 变；
		// stub data_version / params / pool / window 均未变 ⇒ 派生 run_id 不变。
		modRows := make(map[string][]market.OHLCV, len(reader.rows))
		for k, v := range reader.rows {
			modRows[k] = append([]market.OHLCV(nil), v...)
		}
		changedDay := false
		for i := range modRows["600000.SH"] {
			if modRows["600000.SH"][i].Date.Format("2006-01-02") == "2026-11-20" {
				modRows["600000.SH"][i].Open *= 1.3
				modRows["600000.SH"][i].High *= 1.3
				modRows["600000.SH"][i].Low *= 1.3
				modRows["600000.SH"][i].Close *= 1.3
				changedDay = true
			}
		}
		require.True(t, changedDay, "目标改价日必须在 fixture 行情内")
		modReader := fakeReader{rows: modRows}
		modRunner := newDriftRunner(t, modReader, rec, j201Resolver(), nil)

		// 先证明真实指标确实随价格变化而变（排除「测了个无影响输入」的空洞绿）。
		probe, err := modRunner.kernel.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)
		require.NotEqual(t, r1.TotalReturn, probe.TotalReturn, "前提：改价确实改变回测指标")

		resp, err := modRunner.RunBacktest(baseCtx, baseReq)
		require.Error(t, err, "同坐标异 metrics 不得静默放行")
		assert.Nil(t, resp)
		assert.ErrorIs(t, err, storage.ErrReferenceRunConflict)
		assert.Equal(t, http.StatusConflict, httpserver.StatusForAppError(err), "冲突必须映射 HTTP 409")
		assert.True(t, errors.Is(err, storage.ErrReferenceRunConflict))
		assert.True(t, bytes.Equal(origMetrics, rec.rows[r1.ID].MetricsJSON), "冲突后旧 metrics_json 必须逐字节保留")
		assert.Len(t, rec.rows, 1, "冲突不得新增坐标行")
	})

	t.Run("黑名单公告时间回灌同坐标_异metrics冲突不误放行", func(t *testing.T) {
		rec := newEV31Recorder()
		asOf := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
		mkView := func(announce time.Time) *risk.BlacklistPIT {
			v, err := risk.NewBlacklistPIT(asOf, risk.BlacklistList{
				ListID: "drift01-bl",
				Entries: []risk.BlacklistEntry{{
					Symbol:        "600000.SH",
					Reason:        "drift01 tie regression",
					Source:        "test",
					AnnounceTime:  announce,
					EffectiveFrom: announce,
					ExpiresAt:     time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC),
					Status:        risk.BlacklistStatusActive,
				}},
			})
			require.NoError(t, err)
			return v
		}
		// 名单 PIT 视图 as_of 固定在窗口首日，与既有 E-V31-3 回归同口径：只改条目公告时间。
		before := newDriftRunner(t, reader, rec, j201Resolver(), mkView(time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)))
		r1, err := before.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)
		origMetrics := append([]byte(nil), rec.rows[r1.ID].MetricsJSON...)

		after := newDriftRunner(t, reader, rec, j201Resolver(), mkView(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)))
		probe, err := after.kernel.RunBacktest(baseCtx, baseReq)
		require.NoError(t, err)
		require.NotEqual(t, r1.TotalReturn, probe.TotalReturn, "前提：黑名单公告时间回灌确实改变回测指标")

		resp, err := after.RunBacktest(baseCtx, baseReq)
		require.ErrorIs(t, err, storage.ErrReferenceRunConflict)
		assert.Equal(t, http.StatusConflict, httpserver.StatusForAppError(err))
		assert.Nil(t, resp)
		assert.True(t, bytes.Equal(origMetrics, rec.rows[r1.ID].MetricsJSON), "黑名单回灌冲突后旧 metrics_json 必须保留")
		assert.Len(t, rec.rows, 1)
	})
}

// TestReferenceRunDB_TieMomentumReplayIdempotent 真库腿：默认要求 TEST_DATABASE_DSN；
// 无库环境须显式 SKIP_DB_TESTS=1（与 reference_runs_db_test.go 同一 fail-loud 契约）。
func TestReferenceRunDB_TieMomentumReplayIdempotent(t *testing.T) {
	store, ctx := newReferenceRunDBStore(t)
	reader, _ := loadJ201Bars(t)
	req := j201Request()
	ctx = backtest.WithLockedParams(ctx, identityTestLockedParams())

	defHash, err := referenceDefinitionHash(req)
	require.NoError(t, err)
	_, err = store.DB().Exec(ctx, `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = store.DB().Exec(context.Background(), `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	})

	runner := newDriftRunner(t, reader, store, j201Resolver(), nil)
	var firstID string
	var firstReturn float64
	for i := 0; i < 10; i++ {
		resp, err := runner.RunBacktest(ctx, req)
		require.NoError(t, err, "真库第 %d 次重算必须幂等成功（不得 409）", i+1)
		if i == 0 {
			firstID, firstReturn = resp.ID, resp.TotalReturn
		} else {
			assert.Equal(t, firstID, resp.ID)
			assert.Equal(t, firstReturn, resp.TotalReturn)
		}
	}
	row, err := store.GetReferenceRun(ctx, firstID)
	require.NoError(t, err)
	require.NotNil(t, row)
	var recorded referenceMetrics
	require.NoError(t, json.Unmarshal(row.MetricsJSON, &recorded))
	assert.Equal(t, firstReturn, recorded.TotalReturn)

	var count int
	require.NoError(t, store.DB().QueryRow(ctx,
		`SELECT count(*) FROM quant.reference_runs WHERE run_id = $1`, firstID).Scan(&count))
	assert.Equal(t, 1, count, "10 次重算在同一坐标上只落一行")
}
