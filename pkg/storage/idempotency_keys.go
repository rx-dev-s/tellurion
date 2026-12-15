package storage

// CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST：同步腿幂等键的落库面。
//
// 背景（docs/SPEC.md「幂等入口」的「存储与能力边界」）：同步腿的幂等结论此前只活在
// `cmd/analysis/backtest_idempotency.go` 的进程内存表里（24h TTL）。重启即丢记录、
// 多副本各自一份 —— 两种情况下同一个 `Idempotency-Key` 会再跑一次。本表把
// 「键 → 口径指纹 + run_id + 响应」落库，并把**写键与写结果行放在同一事务**里：
// 任一步失败整体回滚，不允许出现「有键无 run」或「有 run 无键」。
//
// 为什么不是「先占键再跑」：两段提交的窗口里崩一次就会留下「有键无 run」——
// 那比没有幂等更坏（后续同键会重放一个不存在的 run）。所以顺序是「先算完 run，
// 再在一个事务里同时写键与结果」；并发首写由主键唯一约束收敛，输的一方读回
// 赢家的结论，不双开 run 行。

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// IdempotencyKeysSchemaDDL 建表 DDL —— migrate() 末尾的 Migration 089 执行的就是这组语句。
//
// `caliber_fingerprint` 与写入口 `cmd/analysis` 的 `fingerprintOf(caliber)` 同值
// （64 位 sha256 hex）：口径比对必须有唯一一份，库层只存不算。
// `response` 是重放要原样返回的响应体（同步 body 是冻结契约，重放必须逐字节一致）。
var IdempotencyKeysSchemaDDL = []string{
	`CREATE SCHEMA IF NOT EXISTS quant`,
	`CREATE TABLE IF NOT EXISTS quant.idempotency_keys (
		key                 VARCHAR(100) PRIMARY KEY,
		mode                VARCHAR(16)  NOT NULL,
		caliber_fingerprint CHAR(64)     NOT NULL,
		run_id              VARCHAR(64)  NOT NULL,
		response            JSONB        NOT NULL,
		created_at          TIMESTAMPTZ  NOT NULL DEFAULT now()
	)`,
	// 保留期 / 排障都按写入时间定位；本迁移只建索引，不做 TTL 清理作业
	// （清理策略需要独立裁决，不在本单）。
	`CREATE INDEX IF NOT EXISTS idx_idempotency_keys_created_at
		ON quant.idempotency_keys(created_at)`,
}

// IdempotencyKeyRecord 是 quant.idempotency_keys 的一行。
type IdempotencyKeyRecord struct {
	// Key 是调用方声明的 `Idempotency-Key`（主键）。
	Key string
	// Mode 是车道标记（同步 / 异步）：同一个键跨腿复用必须判冲突。
	Mode string
	// CaliberFingerprint 是口径指纹（sha256 hex），与入口的 fingerprintOf 同源。
	CaliberFingerprint string
	// RunID 是这个键对应的 run（同步腿 = 结果行的 run_id）。
	RunID string
	// Response 是重放要原样返回的响应体。
	Response json.RawMessage
	// CreatedAt 是首次写入时间。
	CreatedAt time.Time
}

// GetIdempotencyKey 读回一个键；不存在时返回 (nil, nil)。
//
// 与 `GetBacktestResult` 的 fail-closed 不同：键不存在是**正常状态**
// （首次提交），调用方据此决定是否执行；只有读失败才是错误。
func (s *PostgresStore) GetIdempotencyKey(ctx context.Context, key string) (*IdempotencyKeyRecord, error) {
	return getIdempotencyKeyWith(ctx, s.pool, key)
}

// getIdempotencyKeyWith 是池 / 事务共用的读实现。
func getIdempotencyKeyWith(ctx context.Context, q rowQuerier, key string) (*IdempotencyKeyRecord, error) {
	const query = `
		SELECT key, mode, caliber_fingerprint, run_id, response, created_at
		FROM quant.idempotency_keys WHERE key = $1
	`
	var out IdempotencyKeyRecord
	err := q.QueryRow(ctx, query, key).Scan(
		&out.Key, &out.Mode, &out.CaliberFingerprint, &out.RunID, &out.Response, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get idempotency key %q: %w", key, err)
	}
	return &out, nil
}

// SaveBacktestResultOnce 在一个事务里写幂等键与结果行。
//
// 返回值：
//   - (keyRecord, true, nil)  —— 本次写成功（键由本次消费）；
//   - (existing, false, nil)  —— 键已存在（并发首写或重启后重放）：existing 是赢家的记录，
//     调用方必须按它的 run_id / response 回放，**不得**再写结果行；
//   - (nil, false, err)       —— 事务失败并已整体回滚（键与结果行都没留下）。
//
// 顺序（有意）：先 INSERT 键（主键唯一约束把并发收敛成一个赢家），再走结果面写入的
// 全部守卫与 INSERT。结果行写入失败 ⇒ 事务回滚 ⇒ 键也不存在 —— 正是「无「有键无 run」」。
func (s *PostgresStore) SaveBacktestResultOnce(
	ctx context.Context,
	rec *BacktestResultRecord,
	idem *IdempotencyKeyRecord,
) (*IdempotencyKeyRecord, bool, error) {
	if idem == nil {
		return nil, false, fmt.Errorf("SaveBacktestResultOnce: nil idempotency record")
	}
	if rec == nil {
		return nil, false, fmt.Errorf("SaveBacktestResultOnce: nil result record")
	}
	if err := validateIdempotencyKeyRecord(idem); err != nil {
		return nil, false, err
	}
	if rec.RunID != idem.RunID {
		return nil, false, fmt.Errorf(
			"SaveBacktestResultOnce: run_id 不一致（结果行 %q / 幂等键 %q）：同一个事务里两行必须指向同一条 run",
			rec.RunID, idem.RunID)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("SaveBacktestResultOnce: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertKey = `
		INSERT INTO quant.idempotency_keys (key, mode, caliber_fingerprint, run_id, response)
		VALUES ($1,$2,$3,$4,$5::jsonb)
		ON CONFLICT (key) DO NOTHING
		RETURNING run_id
	`
	var insertedRun string
	err = tx.QueryRow(ctx, insertKey, idem.Key, idem.Mode, idem.CaliberFingerprint, idem.RunID,
		string(idem.Response)).Scan(&insertedRun)
	if errors.Is(err, pgx.ErrNoRows) {
		// 键已存在：另一个事务先提交了。读回赢家的记录（READ COMMITTED 下
		// 下一次语句能看到已提交的行），本次不写结果行。
		existing, getErr := getIdempotencyKeyWith(ctx, tx, idem.Key)
		if getErr != nil {
			return nil, false, getErr
		}
		if existing == nil {
			return nil, false, fmt.Errorf(
				"SaveBacktestResultOnce: 键 %q 冲突但读不回既有行（并发窗口内的可见性异常）", idem.Key)
		}
		return existing, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("SaveBacktestResultOnce: insert key %q: %w", idem.Key, err)
	}

	if _, err := saveBacktestResultWith(ctx, tx, rec); err != nil {
		// 结果行写入失败（校验 / 门序不可比 / SQL 错）⇒ 回滚，键也不留下。
		return nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("SaveBacktestResultOnce: commit: %w", err)
	}
	saved := *idem
	if saved.CreatedAt.IsZero() {
		saved.CreatedAt = time.Now().UTC()
	}
	return &saved, true, nil
}

// validateIdempotencyKeyRecord 是写入口的形状校验（发生在任何 SQL 之前）。
func validateIdempotencyKeyRecord(rec *IdempotencyKeyRecord) error {
	if rec.Key == "" {
		return fmt.Errorf("SaveBacktestResultOnce: key is required")
	}
	if len(rec.Key) > 100 {
		return fmt.Errorf("SaveBacktestResultOnce: key 超过 100 字节（得到 %d）", len(rec.Key))
	}
	if rec.Mode == "" {
		return fmt.Errorf("SaveBacktestResultOnce: mode is required")
	}
	if len(rec.CaliberFingerprint) != 64 {
		return fmt.Errorf("SaveBacktestResultOnce: caliber_fingerprint 必须是 64 位 sha256 hex，得到 %q",
			rec.CaliberFingerprint)
	}
	if _, err := hex.DecodeString(rec.CaliberFingerprint); err != nil {
		return fmt.Errorf("SaveBacktestResultOnce: caliber_fingerprint 不是合法 hex：%w", err)
	}
	if rec.RunID == "" {
		return fmt.Errorf("SaveBacktestResultOnce: run_id is required")
	}
	if len(rec.Response) == 0 || !json.Valid(rec.Response) {
		return fmt.Errorf("SaveBacktestResultOnce: response 必须是合法 JSON（重放要原样返回）")
	}
	return nil
}
