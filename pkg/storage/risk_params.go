package storage

// risk_params.go —— 两个手工单风险参数的**唯一库真相**与只增审计（ADR-055）。
//
// 表 `quant.risk_param_changes` 只增：每个键的**最新一行**是当前生效的运行时覆盖，
// 同一张表就是审计账。这样「改值」与「留痕」是同一个动作 —— 不存在只改值不留痕的
// 路径，也不存在「当前值表」与「审计表」两份口径（ADR-055 D1）。
//
// 启动装载 / HTTP 读面：`LatestRiskParamChanges`；写面：`ApplyRiskParamChanges`
// （事务内 advisory lock 串行 + 由库内最新行算 old_value + 插入返回）。

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// 两个参数键：与 `cmd/analysis` 的配置键、`quant.risk_param_changes` 的 CHECK 同值。
const (
	RiskParamKeyTurnoverDailyFraction     = "risk.turnover.daily_fraction"
	RiskParamKeyLiquidityParticipationCap = "risk.liquidity.participation_cap"
)

// riskParamAdvisoryLockKey 是写入面的串行锁（事务级 advisory lock）。
//
// 为什么不用唯一约束：本表是只增流水，"最新一行"的读取与插入必须处在同一个临界区，
// 否则两个并发写各自读到同一个 old_value，审计的「old」就不成立。锁粒度是整张表
// （参数行数极少、写频率是人工级），没有争用问题。
const riskParamAdvisoryLockKey int64 = 7215003

// ErrRiskParamStale 表示调用方给的 `expected_value` 与库内最新值不一致（并发写）。
var ErrRiskParamStale = errors.New("storage: 风险参数的期望值已过期（当前值与期望不一致）")

// ErrRiskParamInvalid 表示键不认识或值不在 (0,1]。
var ErrRiskParamInvalid = errors.New("storage: 风险参数非法")

// ManualOrderRiskParamsSchemaDDL 是 Migration 090：只增参数流水 + 查询索引 + 拒改触发器。
//
// 值域 CHECK 与 `pkg/risk.ManualOrderRiskParams.Validate` 同口径（(0,1]）；
// `old_value` 可空（首次写入没有旧值），`new_value` 不可空。
var ManualOrderRiskParamsSchemaDDL = []string{
	`CREATE SCHEMA IF NOT EXISTS quant`,
	`CREATE TABLE IF NOT EXISTS quant.risk_param_changes (
		id         BIGSERIAL PRIMARY KEY,
		param_key  VARCHAR(64) NOT NULL
			CHECK (param_key IN ('risk.turnover.daily_fraction','risk.liquidity.participation_cap')),
		old_value  DOUBLE PRECISION,
		new_value  DOUBLE PRECISION NOT NULL CHECK (new_value > 0 AND new_value <= 1),
		source     VARCHAR(32) NOT NULL CHECK (source IN ('api','rollback')),
		actor      TEXT NOT NULL CHECK (btrim(actor) <> ''),
		reason     TEXT NOT NULL DEFAULT '',
		request_id VARCHAR(64) NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	`CREATE INDEX IF NOT EXISTS idx_risk_param_changes_latest
		ON quant.risk_param_changes (param_key, id DESC)`,
	// 只增守卫：改历史等于改「某个时点的生效口径」，审计就失去意义。
	`CREATE OR REPLACE FUNCTION quant.risk_param_changes_reject_mutation()
	RETURNS trigger LANGUAGE plpgsql AS $$
	BEGIN
		RAISE EXCEPTION 'quant.risk_param_changes 只增不改：% 被拒绝（风险参数变更必须留痕）', TG_OP;
	END;
	$$`,
	`DROP TRIGGER IF EXISTS risk_param_changes_append_only ON quant.risk_param_changes`,
	`CREATE TRIGGER risk_param_changes_append_only
	BEFORE UPDATE OR DELETE ON quant.risk_param_changes
	FOR EACH ROW EXECUTE FUNCTION quant.risk_param_changes_reject_mutation()`,
}

// RiskParamChange 是 quant.risk_param_changes 的一行（一次变更 + 审计）。
type RiskParamChange struct {
	ID int64
	// ParamKey 是参数键（上面两个常量之一）。
	ParamKey string
	// OldValue 是变更前的最新值；nil = 首次写入（没有旧值）。
	OldValue *float64
	// NewValue 是变更后的值。
	NewValue float64
	// Source 是来源（api = 管理面写入；rollback = 回滚写入）。
	Source string
	// Actor 是操作者（JWT subject + role；open-access 形态下写 anonymous-open-access）。
	Actor string
	// Reason 是可选理由（写入者给出）。
	Reason string
	// RequestID 是请求标识（X-Request-ID 透传）。
	RequestID string
	// CreatedAt 是写入时刻（库内时钟）。
	CreatedAt time.Time
}

// RiskParamWrite 是一次写入请求（`ApplyRiskParamChanges` 的入参）。
type RiskParamWrite struct {
	ParamKey  string
	NewValue  float64
	Source    string
	Actor     string
	Reason    string
	RequestID string
	// ExpectedValue 非 nil 时做乐观并发校验：与库内最新值不一致 ⇒ ErrRiskParamStale。
	ExpectedValue *float64
}

// validateRiskParamWrite 在碰数据库之前校验键与值（非法写不产生任何行）。
func validateRiskParamWrite(w RiskParamWrite) error {
	switch w.ParamKey {
	case RiskParamKeyTurnoverDailyFraction, RiskParamKeyLiquidityParticipationCap:
	default:
		return fmt.Errorf("%w：未知参数键 %q", ErrRiskParamInvalid, w.ParamKey)
	}
	if math.IsNaN(w.NewValue) || math.IsInf(w.NewValue, 0) || w.NewValue <= 0 || w.NewValue > 1 {
		return fmt.Errorf("%w：%s 必须落在 (0,1]，得到 %v", ErrRiskParamInvalid, w.ParamKey, w.NewValue)
	}
	switch w.Source {
	case "api", "rollback":
	default:
		return fmt.Errorf("%w：来源只接受 api / rollback，得到 %q", ErrRiskParamInvalid, w.Source)
	}
	if w.Actor == "" {
		return fmt.Errorf("%w：缺少操作者（who）—— 无操作者的参数变更不可审计", ErrRiskParamInvalid)
	}
	return nil
}

// LatestRiskParamChanges 返回每个键的当前生效覆盖（没有覆盖的键不出现在 map 里）。
func (s *PostgresStore) LatestRiskParamChanges(ctx context.Context) (map[string]RiskParamChange, error) {
	const query = `
		SELECT DISTINCT ON (param_key)
			id, param_key, old_value, new_value, source, actor, reason, request_id, created_at
		FROM quant.risk_param_changes
		ORDER BY param_key, id DESC`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("storage: LatestRiskParamChanges: %w", err)
	}
	defer rows.Close()
	out := map[string]RiskParamChange{}
	for rows.Next() {
		change, scanErr := scanRiskParamChange(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out[change.ParamKey] = change
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("storage: LatestRiskParamChanges: %w", err)
	}
	return out, nil
}

// ListRiskParamChanges 返回最近 limit 条变更（读面/审计展示用，跨键按写入时间倒序）。
func (s *PostgresStore) ListRiskParamChanges(ctx context.Context, limit int) ([]RiskParamChange, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	const query = `
		SELECT id, param_key, old_value, new_value, source, actor, reason, request_id, created_at
		FROM quant.risk_param_changes
		ORDER BY id DESC
		LIMIT $1`
	rows, err := s.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("storage: ListRiskParamChanges: %w", err)
	}
	defer rows.Close()
	var out []RiskParamChange
	for rows.Next() {
		change, scanErr := scanRiskParamChange(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, change)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("storage: ListRiskParamChanges: %w", err)
	}
	return out, nil
}

// ApplyRiskParamChanges 在一个事务里追加一条或多条变更并返回写入后的行。
//
// 语义（ADR-055 D5）：
//   - 同一事务内先取 `pg_advisory_xact_lock`，同一临界区里读最新值 → 校验期望值
//     → 插入，保证 `old_value` 是真实的「变更前值」；
//   - 任一键非法 / 期望值过期 ⇒ 整个事务回滚（不会出现「一半写进去」）；
//   - 不更新、不删除任何历史行（表有触发器兜底）。
func (s *PostgresStore) ApplyRiskParamChanges(ctx context.Context, writes []RiskParamWrite) ([]RiskParamChange, error) {
	if len(writes) == 0 {
		return nil, fmt.Errorf("%w：没有要写入的参数", ErrRiskParamInvalid)
	}
	for _, w := range writes {
		if err := validateRiskParamWrite(w); err != nil {
			return nil, err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage: ApplyRiskParamChanges: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, riskParamAdvisoryLockKey); err != nil {
		return nil, fmt.Errorf("storage: ApplyRiskParamChanges lock: %w", err)
	}

	out := make([]RiskParamChange, 0, len(writes))
	for _, w := range writes {
		latest, err := latestRiskParamChangeTx(ctx, tx, w.ParamKey)
		if err != nil {
			return nil, err
		}
		var old *float64
		if latest != nil {
			value := latest.NewValue
			old = &value
		}
		if w.ExpectedValue != nil {
			if old == nil || *old != *w.ExpectedValue {
				return nil, fmt.Errorf("%w（%s：期望 %v，当前 %v）",
					ErrRiskParamStale, w.ParamKey, *w.ExpectedValue, derefFloat(old))
			}
		}
		const insert = `
			INSERT INTO quant.risk_param_changes
				(param_key, old_value, new_value, source, actor, reason, request_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, param_key, old_value, new_value, source, actor, reason, request_id, created_at`
		row := tx.QueryRow(ctx, insert,
			w.ParamKey, old, w.NewValue, w.Source, w.Actor, w.Reason, w.RequestID)
		change, scanErr := scanRiskParamChange(row)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, change)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("storage: ApplyRiskParamChanges commit: %w", err)
	}
	return out, nil
}

// latestRiskParamChangeTx 读某键在事务内可见的最新一行；没有时返回 (nil, nil)。
func latestRiskParamChangeTx(ctx context.Context, tx pgx.Tx, key string) (*RiskParamChange, error) {
	const query = `
		SELECT id, param_key, old_value, new_value, source, actor, reason, request_id, created_at
		FROM quant.risk_param_changes
		WHERE param_key = $1
		ORDER BY id DESC
		LIMIT 1`
	change, err := scanRiskParamChange(tx.QueryRow(ctx, query, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &change, nil
}

// scanRiskParamChange 是池 / 事务共用的行扫描（参数顺序与各查询的列清单一致）。
func scanRiskParamChange(row pgx.Row) (RiskParamChange, error) {
	var change RiskParamChange
	if err := row.Scan(
		&change.ID, &change.ParamKey, &change.OldValue, &change.NewValue,
		&change.Source, &change.Actor, &change.Reason, &change.RequestID, &change.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RiskParamChange{}, err
		}
		return RiskParamChange{}, fmt.Errorf("storage: 扫描风险参数变更行: %w", err)
	}
	return change, nil
}

func derefFloat(v *float64) any {
	if v == nil {
		return "无（首次写入）"
	}
	return *v
}
