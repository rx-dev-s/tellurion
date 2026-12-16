package storage

// overnight_decisions.go —— 盘前隔夜降级决策的**单行状态**（A 路线，
// CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）。
//
// 边界（不要扩大）：
//   - 本表只回答「某个 (job_kind, trading_day) 今天有没有既定决策」，是**读模型**，
//     不是第二本审计账 —— 审计叙事仍归 orchestration 的 `run.run_evidence`
//     （`kind=premarket_job`）。因此表里没有 actor/reason/请求 id 这类审计列，
//     只有决策本身的身份与结果。
//   - 主键 `(job_kind, trading_day)` + `ON CONFLICT DO NOTHING` = 首写赢：
//     同一天两条并发盘前作业只会落一行，重放不变、不覆盖。
//   - 只增：触发器拒 UPDATE/DELETE。「改历史决策」等于改「昨天执行期到底该用什么
//     上限」，审计与回放都会失真。
//
// 跨重启 / 多副本：进程启动时 `LoadOvernightDecision(job_kind, 今天的交易日)`
// 读回同一行并 apply，因此所有副本对同一天得出同一个生效限额。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// OvernightJobKindPreopen 是盘前作业的 job_kind（与 handler 的 `preopen` 同值）。
const OvernightJobKindPreopen = "preopen"

// 决策姿态词表（与 pkg/risk 的 overnight 姿态同口径）。
const (
	OvernightPostureNone    = "none"
	OvernightPostureDegrade = "degrade"
	OvernightPostureHalt    = "halt"
)

// ErrOvernightDecisionInvalid 表示决策行自相矛盾（姿态 / 乘数 / 权重不匹配）。
var ErrOvernightDecisionInvalid = errors.New("storage: 隔夜降级决策非法")

// OvernightDecisionsSchemaDDL 是 Migration 091：单行决策状态 + 拒改触发器。
//
// CHECK 把「姿态 ⇔ 乘数 ⇔ 降后权重」钉成一组，避免写入一张语义自相矛盾的行
// （halt 却带非 0 乘数、none 却改了上限）。
var OvernightDecisionsSchemaDDL = []string{
	`CREATE SCHEMA IF NOT EXISTS quant`,
	`CREATE TABLE IF NOT EXISTS quant.overnight_degrade_decisions (
		job_kind                  TEXT NOT NULL CHECK (btrim(job_kind) <> ''),
		trading_day               DATE NOT NULL,
		posture                   TEXT NOT NULL CHECK (posture IN ('none','degrade','halt')),
		cap_multiplier            DOUBLE PRECISION NOT NULL CHECK (cap_multiplier >= 0 AND cap_multiplier <= 1),
		threshold_set_version     TEXT NOT NULL,
		pre_max_position_weight   DOUBLE PRECISION NOT NULL CHECK (pre_max_position_weight > 0),
		post_max_position_weight  DOUBLE PRECISION NOT NULL CHECK (post_max_position_weight >= 0),
		missing_inputs            JSONB NOT NULL DEFAULT '[]'::jsonb,
		triggered_by              TEXT NOT NULL DEFAULT '',
		recorded_at               TIMESTAMPTZ NOT NULL,
		created_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
		CONSTRAINT pk_overnight_degrade_decisions PRIMARY KEY (job_kind, trading_day),
		CONSTRAINT ck_overnight_posture_multiplier CHECK (
			(posture = 'none' AND cap_multiplier = 1 AND post_max_position_weight = pre_max_position_weight)
			OR (posture = 'degrade' AND cap_multiplier > 0 AND cap_multiplier <= 1)
			OR (posture = 'halt' AND cap_multiplier = 0 AND post_max_position_weight = 0)
		),
		CONSTRAINT ck_overnight_triggered_by CHECK (posture = 'none' OR btrim(triggered_by) <> '')
	)`,
	// 只增守卫：改历史决策等于改「某个交易日执行期到底该用什么上限」。
	`CREATE OR REPLACE FUNCTION quant.overnight_degrade_decisions_reject_mutation()
	RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		RAISE EXCEPTION 'quant.overnight_degrade_decisions 只增不改：% 被拒绝（当日决策首写赢）', TG_OP;
	END;
	$$`,
	`DROP TRIGGER IF EXISTS overnight_degrade_decisions_append_only ON quant.overnight_degrade_decisions`,
	`CREATE TRIGGER overnight_degrade_decisions_append_only
	BEFORE UPDATE OR DELETE ON quant.overnight_degrade_decisions
	FOR EACH ROW EXECUTE FUNCTION quant.overnight_degrade_decisions_reject_mutation()`,
}

// OvernightDecision 是 quant.overnight_degrade_decisions 的一行。
type OvernightDecision struct {
	JobKind               string
	TradingDay            string // YYYY-MM-DD
	Posture               string // none / degrade / halt
	CapMultiplier         float64
	ThresholdSetVersion   string
	PreMaxPositionWeight  float64
	PostMaxPositionWeight float64
	MissingInputs         []string
	TriggeredBy           string
	RecordedAt            time.Time
}

// Validate 在碰数据库之前检查行自洽（非法行不产生任何写入）。
func (d OvernightDecision) Validate() error {
	if d.JobKind == "" {
		return fmt.Errorf("%w：job_kind 为空", ErrOvernightDecisionInvalid)
	}
	if _, err := time.Parse("2006-01-02", d.TradingDay); err != nil {
		return fmt.Errorf("%w：trading_day 必须是 YYYY-MM-DD，得到 %q", ErrOvernightDecisionInvalid, d.TradingDay)
	}
	if d.ThresholdSetVersion == "" {
		return fmt.Errorf("%w：threshold_set_version 为空（没有版本号的降级不可审计）", ErrOvernightDecisionInvalid)
	}
	if math.IsNaN(d.PreMaxPositionWeight) || math.IsInf(d.PreMaxPositionWeight, 0) || d.PreMaxPositionWeight <= 0 {
		return fmt.Errorf("%w：pre_max_position_weight 必须为正，得到 %v", ErrOvernightDecisionInvalid, d.PreMaxPositionWeight)
	}
	if d.RecordedAt.IsZero() {
		return fmt.Errorf("%w：recorded_at 为零（审计要能定位时点）", ErrOvernightDecisionInvalid)
	}
	switch d.Posture {
	case OvernightPostureNone:
		if d.CapMultiplier != 1 || d.PostMaxPositionWeight != d.PreMaxPositionWeight {
			return fmt.Errorf("%w：posture=none 时乘数必须为 1 且不改变上限", ErrOvernightDecisionInvalid)
		}
	case OvernightPostureDegrade:
		if math.IsNaN(d.CapMultiplier) || math.IsInf(d.CapMultiplier, 0) || d.CapMultiplier <= 0 || d.CapMultiplier > 1 {
			return fmt.Errorf("%w：posture=degrade 时乘数必须落在 (0,1]，得到 %v", ErrOvernightDecisionInvalid, d.CapMultiplier)
		}
		if d.TriggeredBy == "" {
			return fmt.Errorf("%w：posture=degrade 缺少 triggered_by（降级必须可追溯）", ErrOvernightDecisionInvalid)
		}
	case OvernightPostureHalt:
		if d.CapMultiplier != 0 || d.PostMaxPositionWeight != 0 {
			return fmt.Errorf("%w：posture=halt 时乘数与降后上限必须为 0（不新增敞口）", ErrOvernightDecisionInvalid)
		}
		if d.TriggeredBy == "" {
			return fmt.Errorf("%w：posture=halt 缺少 triggered_by（降级必须可追溯）", ErrOvernightDecisionInvalid)
		}
	default:
		return fmt.Errorf("%w：未知姿态 %q", ErrOvernightDecisionInvalid, d.Posture)
	}
	return nil
}

// InsertOvernightDecision 首写赢地写入一条决策；已存在时返回既有行（created=false）。
//
// 语义：一条 `INSERT ... ON CONFLICT DO NOTHING` + 冲突后回读，全部在调用方
// 可见的同一连接上完成；并发首写由主键收敛，落败方拿到赢家那一行。
func (s *PostgresStore) InsertOvernightDecision(ctx context.Context, d OvernightDecision) (OvernightDecision, bool, error) {
	if err := d.Validate(); err != nil {
		return OvernightDecision{}, false, err
	}
	missing, err := json.Marshal(nonNilStrings(d.MissingInputs))
	if err != nil {
		return OvernightDecision{}, false, fmt.Errorf("storage: InsertOvernightDecision marshal missing_inputs: %w", err)
	}
	const insert = `
		INSERT INTO quant.overnight_degrade_decisions
			(job_kind, trading_day, posture, cap_multiplier, threshold_set_version,
			 pre_max_position_weight, post_max_position_weight, missing_inputs, triggered_by, recorded_at)
		VALUES ($1, $2::date, $3, $4, $5, $6, $7, $8::jsonb, $9, $10)
		ON CONFLICT (job_kind, trading_day) DO NOTHING
		RETURNING job_kind, to_char(trading_day, 'YYYY-MM-DD'), posture, cap_multiplier,
			threshold_set_version, pre_max_position_weight, post_max_position_weight,
			missing_inputs, triggered_by, recorded_at`
	row := s.pool.QueryRow(ctx, insert,
		d.JobKind, d.TradingDay, d.Posture, d.CapMultiplier, d.ThresholdSetVersion,
		d.PreMaxPositionWeight, d.PostMaxPositionWeight, missing, d.TriggeredBy, d.RecordedAt)
	stored, scanErr := scanOvernightDecision(row)
	if scanErr == nil {
		return stored, true, nil
	}
	if !errors.Is(scanErr, pgx.ErrNoRows) {
		return OvernightDecision{}, false, scanErr
	}

	// 冲突：首写已赢，返回库里的那一行（不覆盖、不比较）。
	existing, loadErr := s.LoadOvernightDecision(ctx, d.JobKind, d.TradingDay)
	if loadErr != nil {
		return OvernightDecision{}, false, loadErr
	}
	if existing == nil {
		// 理论不可达：冲突却没有行 = 并发删除（表有拒删触发器）。
		return OvernightDecision{}, false, fmt.Errorf(
			"storage: InsertOvernightDecision: conflict without existing row for %s/%s", d.JobKind, d.TradingDay)
	}
	return *existing, false, nil
}

// LoadOvernightDecision 读某个 (job_kind, trading_day) 的决策；没有时返回 (nil, nil)。
func (s *PostgresStore) LoadOvernightDecision(ctx context.Context, jobKind, tradingDay string) (*OvernightDecision, error) {
	const query = `
		SELECT job_kind, to_char(trading_day, 'YYYY-MM-DD'), posture, cap_multiplier,
			threshold_set_version, pre_max_position_weight, post_max_position_weight,
			missing_inputs, triggered_by, recorded_at
		FROM quant.overnight_degrade_decisions
		WHERE job_kind = $1 AND trading_day = $2::date`
	stored, err := scanOvernightDecision(s.pool.QueryRow(ctx, query, jobKind, tradingDay))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &stored, nil
}

// scanOvernightDecision 是池 / 事务共用的行扫描。
func scanOvernightDecision(row pgx.Row) (OvernightDecision, error) {
	var (
		d       OvernightDecision
		missing []byte
	)
	if err := row.Scan(
		&d.JobKind, &d.TradingDay, &d.Posture, &d.CapMultiplier,
		&d.ThresholdSetVersion, &d.PreMaxPositionWeight, &d.PostMaxPositionWeight,
		&missing, &d.TriggeredBy, &d.RecordedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return OvernightDecision{}, err
		}
		return OvernightDecision{}, fmt.Errorf("storage: 扫描隔夜降级决策行: %w", err)
	}
	if len(missing) > 0 {
		if err := json.Unmarshal(missing, &d.MissingInputs); err != nil {
			return OvernightDecision{}, fmt.Errorf("storage: 解析隔夜降级 missing_inputs: %w", err)
		}
	}
	return d, nil
}

// nonNilStrings 让空清单持久化为 `[]` 而不是 `null`（读面不需要区分二者）。
func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
