package storage

// F9（ODR-078 D8）：订单账本落库。
//
// 表 `quant.order_ledger` 是 `persistence.OrderLedger` 端口的唯一生产实现：
// **只追加**（每次事件一条 INSERT），读面按 client_order_id 取最新一条。
// DDL 的唯一真相仍是 `pkg/storage/postgres.go` 的迁移序列（SPEC-R-01）：
// `OrderLedgerSchemaDDL` 由 `allMigrationStatements()` 追加在**最末尾**
// （Migration 086），不另开建表路径。

import (
	"context"
	"errors"
	"fmt"

	"tellurion/pkg/persistence"
)

// OrderLedgerSchemaDDL 建表 DDL —— 由 allMigrationStatements() 的
// Migration 086 执行。
//
// ⚠️ 必须追加在 `allMigrationStatements()` 的**最末尾**：迁移版本 = 完整语句
// 序列的下标 + 1，向中间插入会让存量库的账本指纹全部错位
// （CORE-MIGRATION-REPLAY-GUARD）。
var OrderLedgerSchemaDDL = []string{
	`CREATE SCHEMA IF NOT EXISTS quant`,
	`CREATE TABLE IF NOT EXISTS quant.order_ledger (
		id               BIGSERIAL    PRIMARY KEY,
		client_order_id  VARCHAR(64)  NOT NULL,
		event_type       VARCHAR(32)  NOT NULL,
		decision_id      VARCHAR(64)  NOT NULL DEFAULT '',
		symbol           VARCHAR(32)  NOT NULL DEFAULT '',
		direction        VARCHAR(16)  NOT NULL DEFAULT '',
		order_type       VARCHAR(16)  NOT NULL DEFAULT '',
		quantity         NUMERIC(20,4) NOT NULL DEFAULT 0,
		price            NUMERIC(20,4) NOT NULL DEFAULT 0,
		broker_order_id  VARCHAR(64)  NOT NULL DEFAULT '',
		status           VARCHAR(24)  NOT NULL DEFAULT '',
		message          TEXT         NOT NULL DEFAULT '',
		source           VARCHAR(32)  NOT NULL DEFAULT '',
		as_of            TIMESTAMPTZ  NOT NULL DEFAULT now()
	)`,
	// 对账按 client_order_id 取最新一条；没有索引就是全表扫 + 排序。
	`CREATE INDEX IF NOT EXISTS idx_order_ledger_client ON quant.order_ledger (client_order_id, as_of DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_order_ledger_as_of ON quant.order_ledger (as_of DESC)`,
}

// PostgresOrderLedger 是 persistence.OrderLedger 的 PG 实现。
type PostgresOrderLedger struct {
	store *PostgresStore
}

var _ persistence.OrderLedger = (*PostgresOrderLedger)(nil)

// NewPostgresOrderLedger 在既有连接池上构造订单账本适配器。
func NewPostgresOrderLedger(store *PostgresStore) *PostgresOrderLedger {
	return &PostgresOrderLedger{store: store}
}

// AppendOrderEvent 追加一条订单账本事件。
//
// 先校验必填字段、再碰数据库：非法事件永远不产生一次无效写入。
func (l *PostgresOrderLedger) AppendOrderEvent(ctx context.Context, ev persistence.OrderLedgerEvent) error {
	if ev.ClientOrderID == "" {
		return errors.New("storage: order ledger 事件缺少 client_order_id")
	}
	if ev.EventType == "" {
		return errors.New("storage: order ledger 事件缺少 event_type")
	}
	if l == nil || l.store == nil || l.store.pool == nil {
		return fmt.Errorf("storage: order ledger 未连接数据库")
	}

	_, err := l.store.pool.Exec(ctx, `
		INSERT INTO quant.order_ledger (
			client_order_id, event_type, decision_id, symbol, direction,
			order_type, quantity, price, broker_order_id, status, message,
			source, as_of
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,
			CASE WHEN $13::timestamptz IS NULL THEN now() ELSE $13::timestamptz END
		)`,
		ev.ClientOrderID, ev.EventType, ev.DecisionID, ev.Symbol, ev.Direction,
		ev.OrderType, ev.Quantity, ev.Price, ev.BrokerOrderID, ev.Status,
		ev.Message, ev.Source, nullableTime(ev.AsOf),
	)
	if err != nil {
		return fmt.Errorf("storage: 追加订单账本事件失败: %w", err)
	}
	return nil
}

// ListLatestOrders 返回每个 client_order_id 的最新事件，按 as_of 倒序。
func (l *PostgresOrderLedger) ListLatestOrders(ctx context.Context, limit int) ([]persistence.OrderLedgerEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	if l == nil || l.store == nil || l.store.pool == nil {
		return nil, fmt.Errorf("storage: order ledger 未连接数据库")
	}

	rows, err := l.store.pool.Query(ctx, `
		SELECT id, client_order_id, event_type, decision_id, symbol, direction,
		       order_type, quantity, price, broker_order_id, status, message,
		       source, as_of
		FROM (
			SELECT DISTINCT ON (client_order_id) *
			FROM quant.order_ledger
			ORDER BY client_order_id, as_of DESC, id DESC
		) latest
		ORDER BY as_of DESC, id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("storage: 读取订单账本失败: %w", err)
	}
	defer rows.Close()

	events := make([]persistence.OrderLedgerEvent, 0, limit)
	for rows.Next() {
		var ev persistence.OrderLedgerEvent
		if err := rows.Scan(
			&ev.Seq, &ev.ClientOrderID, &ev.EventType, &ev.DecisionID, &ev.Symbol,
			&ev.Direction, &ev.OrderType, &ev.Quantity, &ev.Price, &ev.BrokerOrderID,
			&ev.Status, &ev.Message, &ev.Source, &ev.AsOf,
		); err != nil {
			return nil, fmt.Errorf("storage: 扫描订单账本行失败: %w", err)
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("storage: 遍历订单账本失败: %w", err)
	}
	return events, nil
}
