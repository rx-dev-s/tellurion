package storage

// F9（ODR-078 D8）的**无 DSN 腿**：账本表注册在迁移序列里，且适配器在碰
// 数据库之前就把非法事件挡下来。
//
// 真库腿（追加 / 取最新一条 / 对账读面）在 order_ledger_integration_test.go。

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/persistence"
)

func TestOrderLedgerSchemaRegistered(t *testing.T) {
	t.Parallel()

	joined := strings.Join(allMigrationStatements(), "\n")
	assert.Contains(t, joined, "quant.order_ledger",
		"quant.order_ledger 的 DDL 不在 allMigrationStatements() 里 —— 迁移不会建表")

	ddl := strings.Join(OrderLedgerSchemaDDL, "\n")
	assert.Contains(t, ddl, "CREATE SCHEMA IF NOT EXISTS quant")
	assert.Contains(t, ddl, "IF NOT EXISTS")
	assert.Contains(t, ddl, "client_order_id")
	assert.Contains(t, ddl, "event_type")
	assert.Contains(t, ddl, "as_of")
}

func TestOrderLedgerValidatesBeforeIO(t *testing.T) {
	t.Parallel()

	ledger := NewPostgresOrderLedger(nil)
	var _ persistence.OrderLedger = ledger

	ctx := context.Background()

	err := ledger.AppendOrderEvent(ctx, persistence.OrderLedgerEvent{EventType: persistence.OrderLedgerEventSubmitted})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "client_order_id",
		"缺 client_order_id 必须先被校验拒绝，拿到 %v", err)
	assert.NotContains(t, err.Error(), "未连接数据库",
		"先碰数据库再校验会让非法事件产生一次无效 I/O")

	err = ledger.AppendOrderEvent(ctx, persistence.OrderLedgerEvent{ClientOrderID: "core-x"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "event_type")

	valid := persistence.OrderLedgerEvent{
		ClientOrderID: "core-x",
		EventType:     persistence.OrderLedgerEventSubmitted,
	}
	err = ledger.AppendOrderEvent(ctx, valid)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "未连接数据库",
		"合法事件应走到连接检查（说明校验已通过），拿到 %v", err)

	_, err = ledger.ListLatestOrders(ctx, 10)
	assert.Error(t, err, "无连接时读取必须报错而不是 panic")
}
