package main

// F9（ODR-078 D8）：订单账本的写贯穿与对账。
//
// 覆盖三条真实路径 + 一条未接线路径：
//  1. 下单成功 → 追加 submitted 事件；
//  2. 提交 unknown 后查单恢复 → 追加 unknown_recovered 事件；
//  3. 对账发现账本与 broker 状态不一致 → 追加 reconciled 事件并如实报告；
//  4. 未装配账本 → 读面/对账 503（不拿空列表冒充「没有订单」）。

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	apperrors "github.com/ruoxizhnya/tellurion-kit/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/domain"
	"tellurion/pkg/persistence"
	"tellurion/pkg/trading"
)

// fakeOrderLedger 是 persistence.OrderLedger 的测试替身：记录追加的事件，
// 读面返回预置的最新事件。
type fakeOrderLedger struct {
	mu     sync.Mutex
	events []persistence.OrderLedgerEvent
	latest []persistence.OrderLedgerEvent
	err    error
}

func (f *fakeOrderLedger) AppendOrderEvent(_ context.Context, ev persistence.OrderLedgerEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, ev)
	return nil
}

func (f *fakeOrderLedger) ListLatestOrders(context.Context, int) ([]persistence.OrderLedgerEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return append([]persistence.OrderLedgerEvent(nil), f.latest...), nil
}

func (f *fakeOrderLedger) snapshot() []persistence.OrderLedgerEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]persistence.OrderLedgerEvent(nil), f.events...)
}

// recoveringTrader 让 SubmitOrder 返回 unavailable（结果 unknown），
// 其余行为复用 fakeExecutionTrader（GetOrder 能按 client_order_id 查回）。
type recoveringTrader struct {
	*fakeExecutionTrader
}

func (recoveringTrader) SubmitOrder(context.Context, string, cdom.Direction,
	domain.OrderType, float64, float64) (*trading.OrderResult, error) {
	return nil, apperrors.Unavailable("broker", errors.New("connection reset"))
}

func newLedgerRouter(t *testing.T, trader trading.LiveTrader, ledger persistence.OrderLedger) *gin.Engine {
	t.Helper()
	h := NewExecutionHandler(trader, zerolog.Nop(), "kill-token",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionLedger(ledger))
	r := gin.New()
	h.RegisterRoutes(r)
	return r
}

func postJSON(t *testing.T, r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateOrder_AppendsSubmittedLedgerEvent_F9(t *testing.T) {
	ledger := &fakeOrderLedger{}
	trader := newFakeExecutionTrader()
	r := newLedgerRouter(t, trader, ledger)

	w := postJSON(t, r, "/api/execution/orders",
		`{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"market","quantity":100}`)
	require.Equal(t, http.StatusCreated, w.Code)

	events := ledger.snapshot()
	require.Len(t, events, 1, "成功下单必须落一条账本事件")
	assert.Equal(t, persistence.OrderLedgerEventSubmitted, events[0].EventType)
	assert.Equal(t, "fake-exec-1", events[0].ClientOrderID)
	assert.Equal(t, "600000.SH", events[0].Symbol)
	assert.Equal(t, "0a1b2c3d4e5f60718293a4b5c6d7e8f9", events[0].DecisionID)
	assert.Equal(t, "filled", events[0].Status)
}

func TestCreateOrder_RecoveryAppendsLedgerEvent_F9(t *testing.T) {
	ledger := &fakeOrderLedger{}
	base := newFakeExecutionTrader()
	base.orders["core-ledger-recover-1"] = &trading.OrderResult{
		OrderID: "core-ledger-recover-1", Symbol: "600000.SH",
		Status: "filled", FilledQty: 100, Price: 10,
	}
	trader := recoveringTrader{fakeExecutionTrader: base}
	r := newLedgerRouter(t, trader, ledger)

	w := postJSON(t, r, "/api/execution/orders",
		`{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"market","quantity":100,"client_order_id":"core-ledger-recover-1"}`)
	require.Equal(t, http.StatusOK, w.Code, "查单命中必须恢复为 200")
	require.Contains(t, w.Body.String(), `"recovered":true`)

	events := ledger.snapshot()
	require.Len(t, events, 1)
	assert.Equal(t, persistence.OrderLedgerEventRecovered, events[0].EventType)
	assert.Equal(t, "core-ledger-recover-1", events[0].ClientOrderID)
	assert.Equal(t, "filled", events[0].Status)
}

func TestReconcileLedger_ReportsAndAppendsMismatch_F9(t *testing.T) {
	ledger := &fakeOrderLedger{
		latest: []persistence.OrderLedgerEvent{{
			ClientOrderID: "core-ledger-drift-1",
			EventType:     persistence.OrderLedgerEventSubmitted,
			Symbol:        "600000.SH",
			Direction:     "long",
			Quantity:      100,
			Status:        "pending",
			Source:        persistence.OrderLedgerSourceManual,
		}},
	}
	base := newFakeExecutionTrader()
	base.orders["core-ledger-drift-1"] = &trading.OrderResult{
		OrderID: "core-ledger-drift-1", Symbol: "600000.SH",
		Status: "filled", FilledQty: 100, Price: 10,
	}
	r := newLedgerRouter(t, base, ledger)

	w := postJSON(t, r, "/api/execution/ledger/reconcile", `{}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"mismatched":1`)
	require.Contains(t, w.Body.String(), "ledger=pending broker=filled")

	events := ledger.snapshot()
	require.Len(t, events, 1, "不一致才追加 reconciled 事件")
	assert.Equal(t, persistence.OrderLedgerEventReconciled, events[0].EventType)
	assert.Equal(t, "filled", events[0].Status)
	assert.Contains(t, events[0].Message, "ledger=pending broker=filled")
}

func TestReconcileLedger_MatchedWritesNothing_F9(t *testing.T) {
	ledger := &fakeOrderLedger{
		latest: []persistence.OrderLedgerEvent{{
			ClientOrderID: "core-ledger-same-1",
			EventType:     persistence.OrderLedgerEventSubmitted,
			Status:        "filled",
		}},
	}
	base := newFakeExecutionTrader()
	base.orders["core-ledger-same-1"] = &trading.OrderResult{
		OrderID: "core-ledger-same-1", Status: "filled",
	}
	r := newLedgerRouter(t, base, ledger)

	w := postJSON(t, r, "/api/execution/ledger/reconcile", `{}`)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"matched":1`)
	assert.Empty(t, ledger.snapshot(), "状态一致时不得刷账本")
}

func TestEmergencyFlatten_AppendsLedgerEvents_F9(t *testing.T) {
	ledger := &fakeOrderLedger{}
	trader := &flattenCountingTrader{result: &trading.EmergencyFlattenResult{
		Reason: "drill",
		Sold: []trading.EmergencyFlattenOrder{{
			Symbol: "600000.SH", OrderID: "core-flatten-1",
			Quantity: 100, FillPrice: 9.9, NetProceeds: 990,
		}},
		Skipped: []trading.EmergencyFlattenSkip{{Symbol: "000001.SZ", Quantity: 100, Reason: "halted"}},
	}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "kill-token", WithExecutionLedger(ledger))
	r := gin.New()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/api/execution/emergency-flatten",
		bytes.NewBufferString(`{"confirmation_token":"kill-token","reason":"drill"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer kill-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusConflict, w.Code, "有 skipped 时必须 409（部分失败不是成功）")

	events := ledger.snapshot()
	require.Len(t, events, 1, "只给卖出的单记账，skipped 无订单键不写")
	assert.Equal(t, persistence.OrderLedgerEventEmergencyFlatten, events[0].EventType)
	assert.Equal(t, "core-flatten-1", events[0].ClientOrderID)
	assert.Equal(t, "drill", events[0].Message)
}

func TestLedgerEndpoints_503WhenUnwired_F9(t *testing.T) {
	h := NewExecutionHandler(newFakeExecutionTrader(), zerolog.Nop(), "")
	r := gin.New()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/api/execution/ledger", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusServiceUnavailable, w.Code, "未装配账本不能拿空列表冒充没有订单")

	w = postJSON(t, r, "/api/execution/ledger/reconcile", `{}`)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
}
