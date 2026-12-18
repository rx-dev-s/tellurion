package wiring

// E-V31-3 真栈复验（2026-12-18）的真库回归：内容寻址 run_id 与环境身份分叉。
//
// 缺陷形态：名单公告时间被回灌后重发同一请求，definition / signals 没变 ⇒
// 派生同一个 run_id；但执行结果从 1 笔成交变成 0 笔。旧账本只比较输入身份，
// 同 id 重跑是 no-op ⇒ 响应显示 0 成交，而 quant.reference_runs 仍是上一次的
// total_trades=1。
//
// 判据（真库）：
//   - 第一次 run 的响应 metrics == 账本行 metrics；
//   - 公告时间回灌后同一请求确实算出不同 metrics；
//   - 第二次写入必须 ErrReferenceRunConflict（HTTP 409），且旧 metrics 原样保留。
//
// 本用例不是 `//go:build integration`：它沿用本包既有 DB 用例的口径（DSN 缺席
// fail-loud、SKIP_DB_TESTS=1 显式跳过），因此在 CI Test job 的已迁移库上常态执行。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
	cengine "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/backtest"
	"tellurion/pkg/event"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
	"tellurion/pkg/testenv"
)

// newReferenceRunDBStore 连上测试库并保证 quant.reference_runs（085 + 087）就绪。
//
// CI Test job 已由 tools/ci/applymigrations 迁移；本地一次性库未迁移时按 DDL 变量
// 幂等补齐（与本包熔断适配器的 DB 用例同一写法），避免「DSN 在、表不在」的假红。
func newReferenceRunDBStore(t *testing.T) (*storage.PostgresStore, context.Context) {
	t.Helper()

	dsn := testenv.DatabaseDSN()
	if dsn == "" {
		if os.Getenv("SKIP_DB_TESTS") == "1" {
			fmt.Fprintln(os.Stderr, "[testdb] 本套件未验证任何数据库语义：reference run 真库回归因 SKIP_DB_TESTS=1 被跳过（TEST_DATABASE_DSN 未设置）—— 这是「没跑」，不是「通过」。")
			t.Skip("SKIP_DB_TESTS=1：显式放行；本套件未验证任何数据库语义")
		}
		t.Fatalf("[testdb] 本套件未验证任何数据库语义：TEST_DATABASE_DSN 未设置。无库环境请显式设 SKIP_DB_TESTS=1。")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := storage.NewPostgresStoreConnected(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(store.Close)

	tx, err := store.DB().Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(780_085)); err != nil {
		require.NoError(t, err)
	}
	for _, stmts := range [][]string{storage.ReferenceRunSchemaDDL, storage.ReferenceRunIdentityDDL} {
		for _, stmt := range stmts {
			if _, err := tx.Exec(ctx, stmt); err != nil {
				require.NoError(t, err, "建 reference_runs 表失败：%s", stmt)
			}
		}
	}
	require.NoError(t, tx.Commit(ctx))

	return store, context.Background()
}

func TestReferenceRunDB_BlacklistAnnounceTimeBackfill(t *testing.T) {
	store, ctx := newReferenceRunDBStore(t)

	day1 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	day3 := time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC)
	reader := fakeReader{rows: map[string][]market.OHLCV{
		"600000.SH": {
			dailyRow("600000.SH", day1, 10),
			dailyRow("600000.SH", day2, 10.5),
			dailyRow("600000.SH", day3, 10.2),
		},
	}}

	req := cengine.BacktestRequest{
		Strategy:       event.WeightReplayStrategy,
		StockPool:      []string{"600000.SH"},
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-03",
		InitialCapital: 100_000,
		Signals: []cengine.SignalWeight{
			{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
		},
	}

	// 预清历史残留：派生坐标含身份视图（dataset/params/fill 等），按定义哈希
	// 清理同一定义下的旧坐标，避免本地重复跑撞上一次的残留行。
	defHash, err := referenceDefinitionHash(req)
	require.NoError(t, err)
	_, err = store.DB().Exec(ctx, `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = store.DB().Exec(context.Background(), `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	})

	// 名单快照 as_of 固定在窗口首日；只改条目公告时间。
	asOf := day1
	newView := func(announce time.Time) *risk.BlacklistPIT {
		list := risk.BlacklistList{
			ListID: "gov-int-announce",
			Entries: []risk.BlacklistEntry{{
				Symbol:        "600000.SH",
				Reason:        "E-V31-3 regression",
				Source:        "qa",
				AnnounceTime:  announce,
				EffectiveFrom: announce,
				ExpiresAt:     time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
				Status:        risk.BlacklistStatusActive,
			}},
		}
		view, err := risk.NewBlacklistPIT(asOf, list)
		require.NoError(t, err)
		return view
	}
	newRunner := func(view *risk.BlacklistPIT) *eventMetricsRunner {
		return &eventMetricsRunner{
			kernel: event.NewKernel(
				&eventBarSource{router: reader, asm: testAssembler(t)},
				event.KernelConfig{Blacklist: view},
			),
			recorder: store,
			phase:    backtest.PhaseBeforeK3,
		}
	}

	// 第一次 run：公告时间在窗口之后 ⇒ 条目不可见 ⇒ 正常开仓。
	before, err := newRunner(newView(time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))).RunBacktest(ctx, req)
	require.NoError(t, err)
	require.GreaterOrEqual(t, before.TotalTrades, 1, "公告未生效时应当开仓")
	assert.Len(t, before.ID, 64, "派生坐标必须是 64 位 hex")

	stored, err := store.GetReferenceRun(ctx, before.ID)
	require.NoError(t, err)
	require.NotNil(t, stored, "第一次 run 必须落账")
	var recorded referenceMetrics
	require.NoError(t, json.Unmarshal(stored.MetricsJSON, &recorded))
	assert.Equal(t, before.TotalTrades, recorded.TotalTrades, "响应 metrics 必须与 DB 行一致")
	assert.Equal(t, before.TotalReturn, recorded.TotalReturn, "响应 metrics 必须与 DB 行一致")

	// 公告时间回灌到窗口内：同一请求（同 definition / signals ⇒ 同 run_id），
	// 但开仓被拦，metrics 变成 0 笔 —— 先证明「新环境确实算出不同结论」。
	afterRunner := newRunner(newView(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)))
	probe, err := afterRunner.kernel.RunBacktest(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 0, probe.TotalTrades, "公告时间回灌后应拦下开仓")
	assert.NotEqual(t, before.TotalTrades, probe.TotalTrades, "本用例的前提 = 环境变化改变了 metrics")

	// 走生产记账路径：必须 fail-loud，不得返回一份 0 成交的 200 响应。
	resp, err := afterRunner.RunBacktest(ctx, req)
	require.Error(t, err, "同 run_id + 新 metrics 不得成功")
	assert.Nil(t, resp)
	assert.ErrorIs(t, err, storage.ErrReferenceRunConflict)
	assert.Equal(t, http.StatusConflict, httpserver.StatusForAppError(err),
		"冲突必须映射为 409/CONFLICT")
	assert.Contains(t, err.Error(), before.ID, "冲突必须点名同一个内容寻址 run_id")

	// 旧行原样保留：坐标仍指向第一次 run 的结论。
	got, err := store.GetReferenceRun(ctx, before.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.JSONEq(t, string(stored.MetricsJSON), string(got.MetricsJSON),
		"冲突后旧 metrics 不得被覆盖")
}

// TE-J2-01 真库回归：身份视图（五身份 + binding）真的落进
// quant.reference_runs.identity_json；同参数一致、改数据版本后新坐标且身份变化。
func TestReferenceRunDB_EventKernelIdentityStrictPersisted(t *testing.T) {
	store, ctx := newReferenceRunDBStore(t)

	req := identityTestRequest()
	req.Strategy = event.WeightReplayStrategy
	req.Signals = []cengine.SignalWeight{
		{Symbol: "600000.SH", Weight: 0.5, AsOf: "2026-09-01"},
	}
	defHash, err := referenceDefinitionHash(req)
	require.NoError(t, err)

	// 按定义清理历史残留（派生坐标含身份视图，这里不必预先算出完整 run_id）。
	_, err = store.DB().Exec(ctx, `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = store.DB().Exec(context.Background(), `DELETE FROM quant.reference_runs WHERE definition_hash = $1`, defHash)
	})

	resolver := &stubDatasetResolver{identity: backtest.DatasetIdentity{
		DataVersion: "1d:2026-12-17+n=2#c=abc", AdjustmentBasis: "qfq",
	}}
	run := func(res *stubDatasetResolver) *cengine.BacktestResponse {
		runner := &eventMetricsRunner{
			kernel:          event.NewKernel(&eventBarSource{router: identityTestReader(), asm: testAssembler(t)}, event.KernelConfig{}),
			recorder:        store,
			phase:           backtest.PhaseBeforeK3,
			datasetResolver: res,
		}
		lockedCtx := backtest.WithLockedParams(ctx, identityTestLockedParams())
		resp, runErr := runner.RunBacktest(lockedCtx, req)
		require.NoError(t, runErr)
		return resp
	}

	first := run(resolver)
	require.Len(t, first.ID, 64)

	stored, err := store.GetReferenceRun(ctx, first.ID)
	require.NoError(t, err)
	require.NotNil(t, stored, "事件内核 run 必须落账")
	doc := assertStrictReferenceIdentity(t, stored.IdentityJSON)
	assert.Equal(t, identityStatusBound, doc.Identities.DatasetSnapshotHash.Status)
	assert.Equal(t, identityStatusBound, doc.Identities.ParamsHash.Status)
	assert.Equal(t, identityStatusBound, doc.Identities.FillTiming.Status)
	assert.Equal(t, identityStatusUnbound, doc.Identities.VersionHash.Status)
	assert.Equal(t, identityReasonStrategyRefNotProvided, doc.Identities.VersionHash.Reason)
	assert.Equal(t, identityStatusUnbound, doc.Identities.RiskRulesHash.Status)
	assert.Equal(t, identityReasonNotConsumedByEngine, doc.Identities.RiskRulesHash.Reason)
	assert.Equal(t, identityStatusUnbound, doc.Binding.Status)

	// 同参数再跑一次：同一坐标，库行幂等（不冲突）。
	again := run(resolver)
	assert.Equal(t, first.ID, again.ID, "同参数两次必须得到同一坐标")

	// 改数据版本：新坐标、新身份，且两行都真实存在。
	resolver.identity = backtest.DatasetIdentity{
		DataVersion: "1d:2026-12-18+n=3#c=def", AdjustmentBasis: "qfq",
	}
	changed := run(resolver)
	require.NotEqual(t, first.ID, changed.ID, "数据版本变化必须得到新坐标")
	changedRow, err := store.GetReferenceRun(ctx, changed.ID)
	require.NoError(t, err)
	require.NotNil(t, changedRow)
	changedDoc := assertStrictReferenceIdentity(t, changedRow.IdentityJSON)
	assert.NotEqual(t, doc.Identities.DatasetSnapshotHash.Value, changedDoc.Identities.DatasetSnapshotHash.Value)

	var count int
	require.NoError(t, store.DB().QueryRow(ctx,
		`SELECT count(*) FROM quant.reference_runs WHERE definition_hash = $1`, defHash).Scan(&count))
	assert.Equal(t, 2, count, "两个不同身份坐标都应保留")
}
