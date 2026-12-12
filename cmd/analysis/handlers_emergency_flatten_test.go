package main

// D2（backend-test-validity-audit-remediation-plan，2026-12-12）：
// POST /api/execution/emergency-flatten 的双重确认与成功副作用。
//
// 原有用例只覆盖「trader 失败时 5xx 不泄漏内部错误」；token / confirmation /
// reason 的拒绝路径与成功路径（trader 恰好被调用一次、结果透传）没有任何断言，
// 把校验删掉也仍然绿。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/domain"
	"tellurion/pkg/trading"
)

// flattenCountingTrader 记录 EmergencyFlatten 的调用次数与 reason。
type flattenCountingTrader struct {
	mu      sync.Mutex
	calls   int
	reasons []string
	result  *trading.EmergencyFlattenResult
}

func (t *flattenCountingTrader) SubmitOrder(context.Context, string, cdom.Direction,
	domain.OrderType, float64, float64) (*trading.OrderResult, error) {
	panic("flattenCountingTrader: SubmitOrder not expected")
}
func (t *flattenCountingTrader) CancelOrder(context.Context, string) error {
	panic("flattenCountingTrader: CancelOrder not expected")
}
func (t *flattenCountingTrader) GetOrder(context.Context, string) (*trading.OrderResult, error) {
	panic("flattenCountingTrader: GetOrder not expected")
}
func (t *flattenCountingTrader) GetPositions(context.Context) ([]trading.PositionInfo, error) {
	return nil, nil
}
func (t *flattenCountingTrader) GetAccount(context.Context) (*trading.AccountInfo, error) {
	return &trading.AccountInfo{}, nil
}
func (t *flattenCountingTrader) Name() string                      { return "flatten_counting" }
func (t *flattenCountingTrader) HealthCheck(context.Context) error { return nil }
func (t *flattenCountingTrader) EmergencyFlatten(_ context.Context, reason string) (*trading.EmergencyFlattenResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls++
	t.reasons = append(t.reasons, reason)
	if t.result != nil {
		return t.result, nil
	}
	return &trading.EmergencyFlattenResult{Reason: reason}, nil
}

func (t *flattenCountingTrader) snapshot() (int, []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.calls, append([]string(nil), t.reasons...)
}

func postFlatten(t *testing.T, h *ExecutionHandler, body string, auth string) *httptest.ResponseRecorder {
	t.Helper()
	r := gin.New()
	h.RegisterRoutes(r)
	req := httptest.NewRequest(http.MethodPost, "/api/execution/emergency-flatten", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestEmergencyFlatten_RejectsWithoutCallingTrader(t *testing.T) {
	t.Parallel()

	const token = "kill-token"
	cases := []struct {
		name   string
		body   string
		auth   string
		status int
	}{
		{"缺少 Authorization", `{"confirmation_token":"kill-token","reason":"test"}`, "", http.StatusUnauthorized},
		{"bearer 前缀错误", `{"confirmation_token":"kill-token","reason":"test"}`, "Token kill-token", http.StatusUnauthorized},
		{"bearer 不匹配", `{"confirmation_token":"kill-token","reason":"test"}`, "Bearer wrong-token", http.StatusForbidden},
		{"缺少 confirmation_token", `{"reason":"test"}`, "Bearer kill-token", http.StatusBadRequest},
		{"confirmation_token 不匹配", `{"confirmation_token":"wrong","reason":"test"}`, "Bearer kill-token", http.StatusForbidden},
		{"缺少 reason", `{"confirmation_token":"kill-token"}`, "Bearer kill-token", http.StatusBadRequest},
		{"reason 为空串", `{"confirmation_token":"kill-token","reason":""}`, "Bearer kill-token", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			trader := &flattenCountingTrader{}
			h := NewExecutionHandler(trader, zerolog.Nop(), token)

			w := postFlatten(t, h, tc.body, tc.auth)
			require.Equal(t, tc.status, w.Code, "body: %s", w.Body.String())
			calls, _ := trader.snapshot()
			assert.Equal(t, 0, calls, "被拒绝的请求不得调用 trader.EmergencyFlatten")
		})
	}
}

func TestEmergencyFlatten_DisabledEndpointDoesNotCallTrader(t *testing.T) {
	t.Parallel()

	trader := &flattenCountingTrader{}
	h := NewExecutionHandler(trader, zerolog.Nop(), "") // 空 token = 端点关闭
	w := postFlatten(t, h, `{"confirmation_token":"x","reason":"test"}`, "Bearer x")
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "disabled")

	calls, _ := trader.snapshot()
	assert.Equal(t, 0, calls, "端点关闭时不得调用 trader")
}

func TestEmergencyFlatten_SuccessCallsTraderOnceAndPassesThrough(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, 12, 12, 9, 30, 0, 0, time.UTC)
	trader := &flattenCountingTrader{result: &trading.EmergencyFlattenResult{
		Sold: []trading.EmergencyFlattenOrder{{
			Symbol: "600000.SH", Quantity: 100, FillPrice: 10, NetProceeds: 999.5,
			OrderID: "flatten-1", SubmittedAt: started,
		}},
		Skipped:     []trading.EmergencyFlattenSkip{{Symbol: "000001.SZ", Reason: "suspended"}},
		SoldTotal:   999.5,
		StartedAt:   started,
		CompletedAt: started.Add(500 * time.Millisecond),
		Reason:      "risk drill",
	}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "kill-token")

	w := postFlatten(t, h, `{"confirmation_token":"kill-token","reason":"risk drill"}`, "Bearer kill-token")
	// F9：有 skipped ⇒ 不是「全部清掉」，必须 409 而不是 200。
	require.Equal(t, http.StatusConflict, w.Code, "body: %s", w.Body.String())

	var resp emergencyFlattenResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.PartialFailure, "skipped 非空必须显式标 partial_failure")
	assert.Equal(t, "risk drill", resp.Reason)
	assert.Equal(t, 999.5, resp.SoldTotal)
	require.Len(t, resp.Sold, 1)
	assert.Equal(t, "600000.SH", resp.Sold[0].Symbol)
	require.Len(t, resp.Skipped, 1)
	assert.Equal(t, "000001.SZ", resp.Skipped[0].Symbol)
	assert.EqualValues(t, 500, resp.LatencyMS, "latency_ms 必须由时间戳算出")

	calls, reasons := trader.snapshot()
	require.Equal(t, 1, calls, "成功路径必须恰好调用一次 trader")
	require.Len(t, reasons, 1)
	assert.Equal(t, "risk drill", reasons[0], "reason 必须透传给 trader（审计字段）")
}
