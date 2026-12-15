package storage

// CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST 的判据。
//
// 三组库侧语义 + 一条不需要真库的 DDL 同步腿：
//   - 同键重放：首次写入返回 won=true；同键再写（哪怕换了 run_id）返回既有记录、won=false；
//   - 并发首写：两个事务同时写同一键，只有一个赢家，库里只有一条 run 结果行（不双开）；
//   - 事务回滚无「有键无 run」：结果行写入失败时键也不得留下。
//
// 无库（TEST_DATABASE_DSN 未设置）按仓内约定 Skip 并点名，不冒充通过。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"tellurion/pkg/persistence"
)

// TestIdempotencyKeysDDLSyncedWithMigrate 钉住「migrate() 实际执行的语句 ≡ 包级
// IdempotencyKeysSchemaDDL」。破坏腿：改包级 DDL 而不改 allMigrationStatements()
// 的追加（或反之）⇒ 本用例红。不需要真库。
func TestIdempotencyKeysDDLSyncedWithMigrate(t *testing.T) {
	t.Parallel()

	stmts := allMigrationStatements()
	seg, start := findMigrationSegment(t, stmts, IdempotencyKeysSchemaDDL)
	if len(seg) != len(IdempotencyKeysSchemaDDL) {
		t.Fatalf("Migration 089 段长度 = %d, want %d", len(seg), len(IdempotencyKeysSchemaDDL))
	}
	for i := range IdempotencyKeysSchemaDDL {
		if normalizeWS(seg[i]) != normalizeWS(IdempotencyKeysSchemaDDL[i]) {
			t.Fatalf("migrate() 第 %d 条（Migration 089 段）与 IdempotencyKeysSchemaDDL 不一致", start+i+1)
		}
	}
}

// TestIdempotencyKeysDDLShape 钉住键表的两个关键形状：key 主键 + 口径指纹/响应
// 必填。破坏腿：删主键 / 把 response 改成可空 ⇒ 本用例红。
func TestIdempotencyKeysDDLShape(t *testing.T) {
	t.Parallel()

	var ddl string
	for _, stmt := range IdempotencyKeysSchemaDDL {
		if strings.Contains(stmt, "CREATE TABLE IF NOT EXISTS quant.idempotency_keys") {
			ddl = stmt
		}
	}
	if ddl == "" {
		t.Fatal("IdempotencyKeysSchemaDDL 应建 quant.idempotency_keys 表")
	}
	for _, want := range []string{
		"key                 VARCHAR(100) PRIMARY KEY",
		"caliber_fingerprint CHAR(64)     NOT NULL",
		"run_id              VARCHAR(64)  NOT NULL",
		"response            JSONB        NOT NULL",
	} {
		if !strings.Contains(ddl, want) {
			t.Errorf("幂等键表缺形状约束 %q：\n%s", want, ddl)
		}
	}
}

func newIdempotencyTestStore(t *testing.T) *PostgresStore {
	t.Helper()
	store := newBacktestResultsTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := store.pool.Exec(ctx, `SELECT 1 FROM quant.idempotency_keys LIMIT 1`); err != nil {
		t.Skipf("quant.idempotency_keys unavailable (run migrations first): %v", err)
	}
	clean := func(c context.Context) {
		_, _ = store.pool.Exec(c, `DELETE FROM quant.idempotency_keys WHERE key LIKE 'test-idem-%'`)
		_, _ = store.pool.Exec(c, `DELETE FROM run.backtest_results WHERE run_id LIKE 'test-idem-%'`)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		clean(cleanupCtx)
	})
	return store
}

func testIdempotencyResult(runID string) *BacktestResultRecord {
	return &BacktestResultRecord{
		RunID:                    runID,
		ResultStatus:             "completed",
		Result:                   json.RawMessage(`{"metrics":{"total_return":0.01},"trades":[]}`),
		LockedParamsVerification: persistence.LockedParamsVerified,
		GateOrderVersion:         testGateOrderVersion,
		GateOrderHash:            testGateOrderHash,
	}
}

func testIdempotencyKey(key, runID string) *IdempotencyKeyRecord {
	return &IdempotencyKeyRecord{
		Key:                key,
		Mode:               "sync",
		CaliberFingerprint: strings.Repeat("a", 64),
		RunID:              runID,
		Response:           json.RawMessage(`{"id":"` + runID + `","status":"completed"}`),
	}
}

// 同键重放：第二次写（换 run_id）不得覆盖第一次的键，也不得写第二条结果行。
func TestIdempotencyKeyReplayReturnsOriginalRun(t *testing.T) {
	store := newIdempotencyTestStore(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	key := fmt.Sprintf("test-idem-replay-%d", suffix)
	firstRun := fmt.Sprintf("test-idem-run-a-%d", suffix)
	secondRun := fmt.Sprintf("test-idem-run-b-%d", suffix)

	saved, won, err := store.SaveBacktestResultOnce(ctx, testIdempotencyResult(firstRun), testIdempotencyKey(key, firstRun))
	if err != nil {
		t.Fatalf("first SaveBacktestResultOnce: %v", err)
	}
	if !won || saved == nil || saved.RunID != firstRun {
		t.Fatalf("first save won=%v saved=%+v, want won=true run=%s", won, saved, firstRun)
	}

	existing, won2, err := store.SaveBacktestResultOnce(ctx, testIdempotencyResult(secondRun), testIdempotencyKey(key, secondRun))
	if err != nil {
		t.Fatalf("second SaveBacktestResultOnce: %v", err)
	}
	if won2 {
		t.Fatal("同键第二次写不得再消费键（应返回既有记录）")
	}
	if existing == nil || existing.RunID != firstRun {
		t.Fatalf("同键重放必须返回原 run %s，得到 %+v", firstRun, existing)
	}
	if _, err := store.GetBacktestResult(ctx, secondRun); err == nil {
		t.Fatal("落败的第二次写不得留下结果行")
	}
}

// 并发首写：同键两个事务同时写，只有一个赢家，库里只有一条结果行。
func TestIdempotencyKeyConcurrentFirstWriteDoesNotDoubleOpen(t *testing.T) {
	store := newIdempotencyTestStore(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	key := fmt.Sprintf("test-idem-concurrent-%d", suffix)
	runA := fmt.Sprintf("test-idem-ca-%d", suffix)
	runB := fmt.Sprintf("test-idem-cb-%d", suffix)

	type outcome struct {
		record *IdempotencyKeyRecord
		won    bool
		err    error
	}
	start := make(chan struct{})
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for _, runID := range []string{runA, runB} {
		wg.Add(1)
		go func(runID string) {
			defer wg.Done()
			<-start
			rec, won, err := store.SaveBacktestResultOnce(ctx, testIdempotencyResult(runID), testIdempotencyKey(key, runID))
			results <- outcome{record: rec, won: won, err: err}
		}(runID)
	}
	close(start)
	wg.Wait()
	close(results)

	winners := 0
	var winnerRun string
	for out := range results {
		if out.err != nil {
			t.Fatalf("并发写失败（不应有任何一方报错）: %v", out.err)
		}
		if out.won {
			winners++
			winnerRun = out.record.RunID
		} else if out.record == nil {
			t.Fatal("落败方必须读回赢家的记录，不能返回 nil")
		}
	}
	if winners != 1 {
		t.Fatalf("并发首写必须恰好一个赢家，得到 %d", winners)
	}

	stored, err := store.GetIdempotencyKey(ctx, key)
	if err != nil || stored == nil {
		t.Fatalf("GetIdempotencyKey: %v / %+v", err, stored)
	}
	if stored.RunID != winnerRun {
		t.Fatalf("键指向 %s，赢家是 %s", stored.RunID, winnerRun)
	}
	// 两个候选 run 里只有一个在结果面落行（不双开）。
	var rows int
	if err := store.pool.QueryRow(ctx,
		`SELECT count(*) FROM run.backtest_results WHERE run_id = ANY($1)`,
		[]string{runA, runB}).Scan(&rows); err != nil {
		t.Fatalf("count result rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("并发首写必须只落一条结果行，得到 %d", rows)
	}
}

// 事务回滚无「有键无 run」：结果行写入失败 ⇒ 键也不得留下。
func TestIdempotencyKeyTransactionRollsBackWithoutRun(t *testing.T) {
	store := newIdempotencyTestStore(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	key := fmt.Sprintf("test-idem-rollback-%d", suffix)
	runID := fmt.Sprintf("test-idem-rb-%d", suffix)

	// 非法 result_status：结果行写入会在事务内失败。
	bad := testIdempotencyResult(runID)
	bad.ResultStatus = "bogus"
	if _, _, err := store.SaveBacktestResultOnce(ctx, bad, testIdempotencyKey(key, runID)); err == nil {
		t.Fatal("非法 result_status 必须让事务失败")
	}

	stored, err := store.GetIdempotencyKey(ctx, key)
	if err != nil {
		t.Fatalf("GetIdempotencyKey after rollback: %v", err)
	}
	if stored != nil {
		t.Fatalf("事务回滚后不得留下键（有键无 run），得到 %+v", stored)
	}
	if _, err := store.GetBacktestResult(ctx, runID); err == nil {
		t.Fatal("事务回滚后不得留下结果行")
	}
}
