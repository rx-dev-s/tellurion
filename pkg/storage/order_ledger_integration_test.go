//go:build integration

package storage

// F9（ODR-078 D8）的真库腿：追加事件、按 client_order_id 取最新一条、
// 读面排序与 limit。

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/persistence"
)

func TestIntegration_OrderLedger_AppendAndLatest(t *testing.T) {
	store, ctx := setUp(t)
	ledger := NewPostgresOrderLedger(store)

	base := time.Date(2026, 12, 13, 9, 30, 0, 0, time.UTC)
	require.NoError(t, ledger.AppendOrderEvent(ctx, persistence.OrderLedgerEvent{
		ClientOrderID: "itest-order-1",
		EventType:     persistence.OrderLedgerEventSubmitted,
		DecisionID:    "dec-1",
		Symbol:        "600000.SH",
		Direction:     "long",
		OrderType:     "market",
		Quantity:      100,
		Price:         10,
		Status:        "pending",
		Source:        persistence.OrderLedgerSourceManual,
		AsOf:          base,
	}))
	require.NoError(t, ledger.AppendOrderEvent(ctx, persistence.OrderLedgerEvent{
		ClientOrderID: "itest-order-1",
		EventType:     persistence.OrderLedgerEventReconciled,
		Symbol:        "600000.SH",
		Status:        "filled",
		Message:       "ledger=pending broker=filled",
		Source:        persistence.OrderLedgerSourceReconcile,
		AsOf:          base.Add(time.Minute),
	}))
	require.NoError(t, ledger.AppendOrderEvent(ctx, persistence.OrderLedgerEvent{
		ClientOrderID: "itest-order-2",
		EventType:     persistence.OrderLedgerEventSubmitted,
		Symbol:        "000001.SZ",
		Status:        "filled",
		Source:        persistence.OrderLedgerSourceManual,
		AsOf:          base.Add(2 * time.Minute),
	}))

	events, err := ledger.ListLatestOrders(ctx, 10)
	require.NoError(t, err)
	require.Len(t, events, 2, "同一 client_order_id 只返回最新一条")

	// 读面按 as_of 倒序：order-2 最新，order-1 的最晚事件是 reconciled。
	assert.Equal(t, "itest-order-2", events[0].ClientOrderID)
	assert.Equal(t, "itest-order-1", events[1].ClientOrderID)
	assert.Equal(t, persistence.OrderLedgerEventReconciled, events[1].EventType,
		"必须取最新事件而不是最早一条")
	assert.Equal(t, "filled", events[1].Status)
	assert.Contains(t, events[1].Message, "ledger=pending broker=filled")
}
