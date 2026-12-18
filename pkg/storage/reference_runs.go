package storage

// V3A-02 / R3-1（K3 切片 D）：quant.reference_runs —— reference 产物的坐标账本。
//
// `k3_before` 阶段事件内核的产物一律是 reference（ADR-044 D6）：它们不进
// `run_provenance`（那是权威 run 的输入身份），也不进 `run.backtest_results`
// （结论面归权威引擎）。但 reference 产物必须**可被引用**——`batch_event_diff`
// 的 `event_run_id` 需要一个真实落库的坐标，否则「对拍过」只是一张内存截图。
//
// 本表只存坐标与摘要，不存权益曲线 / 成交明细（那些按结果面口径另行归置）：
//   - run_id：本次 reference run 的坐标（调用方给的 run_id，缺省时由输入摘要派生，
//     派生逻辑在装配层，见 wiring.referenceRunID）；
//   - engine / authority_phase：产物是谁、在哪个阶段算的（不可由读方猜）；
//   - definition_hash / signals_hash：输入身份（定义 = 策略+窗口+本金+票池；
//     信号流按排序后的内容寻址，与调用顺序无关）；
//   - identity_json：显式身份视图（TE-J2-01）：identities 五身份（dataset_snapshot_hash /
//     params_hash / version_hash / risk_rules_hash / fill_timing）+ binding（V3 声明
//     definition_hash / protocol_hash / universe_ref / label_ref，见 pkg/backtest.RunIdentity）。
//     每项统一 {key,status:bound|unbound,value?,reason?}；未绑定写 unbound + reason，
//     新写入不再产生 `{}`（`{}` 只是列默认值 / 历史行）。它和 definition_hash 列不是
//     一回事：后者是内容寻址的**输入坐标**，前者是「这次 run 的身份 / 声明」；
//   - metrics_json：指标摘要（同一输入重复跑必须得到同一组数，供对拍读）。
//
// 幂等边界与 run_provenance 同口径：同 run_id 且输入身份全同的重复写入允许，
// 任何一项不同即 ErrReferenceRunConflict —— 静默覆盖会让一个坐标指向两份输入。
//
// E-V31-3 真栈复验（2026-12-18）：派生 run_id 含 definition / signals 与身份视图
// （五身份 + binding），但不含名单公告时间、引擎二进制版本等环境因素，所以环境
// 身份回灌后重发同一请求会派生同一个 run_id，却算出一组不同的 metrics。冲突条件
// 必须把 `metrics_json` 也算进去：同 run_id ⇒ 同一份输入**且**同一组 metrics，
// 否则 fail-loud（ErrReferenceRunConflict）—— 不允许「冲突条件命中但旧
// metrics 静默保留」，那正是「响应显示 0 成交、库里仍是 total_trades=1」的成因。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrReferenceRunConflict 表示同一个 run_id 被写入了不同的输入身份。
var ErrReferenceRunConflict = errors.New("storage: reference_run identity conflict")

// ReferenceRunSchemaDDL 建表 DDL —— migrate() 的 Migration 085 执行的就是这组语句。
var ReferenceRunSchemaDDL = []string{
	`CREATE SCHEMA IF NOT EXISTS quant`,
	`CREATE TABLE IF NOT EXISTS quant.reference_runs (
		run_id          VARCHAR(64) PRIMARY KEY,
		engine          VARCHAR(32) NOT NULL,
		authority_phase VARCHAR(32) NOT NULL,
		definition_hash VARCHAR(64) NOT NULL,
		signals_hash    VARCHAR(64) NOT NULL DEFAULT '',
		metrics_json    JSONB       NOT NULL DEFAULT '{}'::jsonb,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	// 同一份定义可能被多次双跑；按定义查「最近一次 reference」是 diff 的读法。
	`CREATE INDEX IF NOT EXISTS idx_reference_runs_definition_hash ON quant.reference_runs (definition_hash)`,
}

// ReferenceRunIdentityDDL 是 Migration 087：给 quant.reference_runs 补 V3 身份列。
//
// 只追加、不改 085 的建表文本 —— 迁移身份含语句指纹，改写已应用语句会让老库
// 拒绝启动（同 056/083/084 的口径）。
var ReferenceRunIdentityDDL = []string{
	`ALTER TABLE quant.reference_runs ADD COLUMN IF NOT EXISTS identity_json JSONB NOT NULL DEFAULT '{}'::jsonb`,
}

// ReferenceRunRecord 是 quant.reference_runs 的一行。
type ReferenceRunRecord struct {
	RunID          string
	Engine         string
	AuthorityPhase string
	DefinitionHash string
	SignalsHash    string
	// IdentityJSON 是本次 run 的 V3 身份（pkg/backtest.RunIdentity 的 JSON 形态）；
	// nil / 空 = 未绑定，落库为 '{}'。
	IdentityJSON []byte
	MetricsJSON  []byte
	CreatedAt    time.Time
}

// SaveReferenceRun 写入一行 reference run 账本。
//
// 幂等边界：同 run_id 且 (engine, authority_phase, definition_hash, signals_hash,
// identity_json, metrics_json) 全同的重复写入是允许的（重试 / 断点续写）；任何
// 一项不同 → ErrReferenceRunConflict。判断与写入在同一条语句内完成，不留
// 「先查后写」的竞态窗口。
//
// metrics_json 进入冲突条件不是装饰：run_id 由 definition / signals 派生，
// 环境身份（名单公告时间 / 数据版本 / 引擎版本）变化不会改 run_id，却会改
// metrics。少了这一项，同一个坐标会在「响应算出一组新 metrics」时静默保留
// 旧 metrics —— 读侧无法判断哪个才是这次 run 的结论。
func (s *PostgresStore) SaveReferenceRun(ctx context.Context, rec *ReferenceRunRecord) error {
	if rec == nil {
		return fmt.Errorf("SaveReferenceRun: nil record")
	}
	if rec.RunID == "" {
		return fmt.Errorf("SaveReferenceRun: run_id 为空（reference 产物必须有坐标）")
	}
	if len(rec.RunID) > 64 {
		return fmt.Errorf("SaveReferenceRun: run_id 超过 64 字符: %q", rec.RunID)
	}
	if rec.Engine == "" {
		return fmt.Errorf("SaveReferenceRun: engine 为空（产物是谁算的不能靠猜）")
	}
	if rec.AuthorityPhase == "" {
		return fmt.Errorf("SaveReferenceRun: authority_phase 为空（阶段不可空）")
	}
	if !isLowerHex64(rec.DefinitionHash) {
		return fmt.Errorf("SaveReferenceRun: definition_hash 必须是 64 位小写 hex，实际 %q", rec.DefinitionHash)
	}
	if rec.SignalsHash != "" && !isLowerHex64(rec.SignalsHash) {
		return fmt.Errorf("SaveReferenceRun: signals_hash 必须为空或 64 位小写 hex，实际 %q", rec.SignalsHash)
	}
	metricsJSON := rec.MetricsJSON
	if len(metricsJSON) == 0 {
		metricsJSON = []byte("{}")
	}
	if !json.Valid(metricsJSON) {
		return fmt.Errorf("SaveReferenceRun: metrics_json is not valid JSON")
	}
	identityJSON := rec.IdentityJSON
	if len(identityJSON) == 0 {
		identityJSON = []byte("{}")
	}
	if !json.Valid(identityJSON) {
		return fmt.Errorf("SaveReferenceRun: identity_json is not valid JSON")
	}

	const q = `
		INSERT INTO quant.reference_runs (run_id, engine, authority_phase, definition_hash, signals_hash, identity_json, metrics_json)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb)
		ON CONFLICT (run_id) DO UPDATE SET run_id = EXCLUDED.run_id
		WHERE quant.reference_runs.engine          = EXCLUDED.engine
		  AND quant.reference_runs.authority_phase = EXCLUDED.authority_phase
		  AND quant.reference_runs.definition_hash = EXCLUDED.definition_hash
		  AND quant.reference_runs.signals_hash    = EXCLUDED.signals_hash
		  AND quant.reference_runs.identity_json   = EXCLUDED.identity_json
		  AND quant.reference_runs.metrics_json    = EXCLUDED.metrics_json
	`
	tag, err := s.pool.Exec(ctx, q,
		rec.RunID, rec.Engine, rec.AuthorityPhase, rec.DefinitionHash, rec.SignalsHash,
		string(identityJSON), string(metricsJSON))
	if err != nil {
		return fmt.Errorf("save reference run %s: %w", rec.RunID, err)
	}
	if tag.RowsAffected() == 0 {
		return s.referenceRunConflictError(ctx, rec, string(identityJSON), string(metricsJSON))
	}
	return nil
}

// referenceRunConflictError 给出冲突的**诊断**（哪些列不一致）。
//
// 冲突判定仍由上面那条单语句完成（RowsAffected == 0）；这里只做一次读回，
// 把「哪一项不同」写进错误里。读回失败不改变结论：仍然返回
// ErrReferenceRunConflict，只是文案不含逐列差异。
func (s *PostgresStore) referenceRunConflictError(ctx context.Context, rec *ReferenceRunRecord, identityJSON, metricsJSON string) error {
	const q = `
		SELECT engine <> $2,
		       authority_phase <> $3,
		       definition_hash <> $4,
		       signals_hash <> $5,
		       identity_json <> $6::jsonb,
		       metrics_json <> $7::jsonb
		FROM quant.reference_runs
		WHERE run_id = $1
	`
	var engineDiff, phaseDiff, defDiff, sigDiff, identityDiff, metricsDiff bool
	err := s.pool.QueryRow(ctx, q,
		rec.RunID, rec.Engine, rec.AuthorityPhase, rec.DefinitionHash, rec.SignalsHash,
		identityJSON, metricsJSON).
		Scan(&engineDiff, &phaseDiff, &defDiff, &sigDiff, &identityDiff, &metricsDiff)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// 行在冲突判定与诊断之间被删：结论仍是冲突（调用方需要重放）。
			return fmt.Errorf("%w: run_id %q already recorded with a different input identity", ErrReferenceRunConflict, rec.RunID)
		}
		return fmt.Errorf("%w: run_id %q already recorded with a different input identity (diagnose: %v)",
			ErrReferenceRunConflict, rec.RunID, err)
	}
	var diffs []string
	if engineDiff {
		diffs = append(diffs, "engine")
	}
	if phaseDiff {
		diffs = append(diffs, "authority_phase")
	}
	if defDiff {
		diffs = append(diffs, "definition_hash")
	}
	if sigDiff {
		diffs = append(diffs, "signals_hash")
	}
	if identityDiff {
		diffs = append(diffs, "identity_json")
	}
	if metricsDiff {
		diffs = append(diffs, "metrics_json")
	}
	if len(diffs) == 0 {
		// 理论上不可达（RowsAffected==0 必有差异）；留一条可诊断的兜底。
		diffs = append(diffs, "unknown")
	}
	return fmt.Errorf("%w: run_id %q already recorded with different %s "+
		"(same content-addressed id must map to one execution identity and one metrics set; "+
		"refusing to keep the previous metrics while returning a new result)",
		ErrReferenceRunConflict, rec.RunID, strings.Join(diffs, ", "))
}

// GetReferenceRun 读回一行；不存在时返回 (nil, nil)。
func (s *PostgresStore) GetReferenceRun(ctx context.Context, runID string) (*ReferenceRunRecord, error) {
	const q = `
		SELECT run_id, engine, authority_phase, definition_hash, signals_hash, identity_json, metrics_json, created_at
		FROM quant.reference_runs WHERE run_id = $1
	`
	var rec ReferenceRunRecord
	err := s.pool.QueryRow(ctx, q, runID).Scan(
		&rec.RunID, &rec.Engine, &rec.AuthorityPhase, &rec.DefinitionHash,
		&rec.SignalsHash, &rec.IdentityJSON, &rec.MetricsJSON, &rec.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get reference run %s: %w", runID, err)
	}
	return &rec, nil
}
