package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	broker "github.com/ruoxizhnya/tellurion-contracts/broker"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/brokerhttp"
)

// F4：POST /api/execution/orders 在上游不可用时的 HTTP 语义。
// 端到端走真实 brokerhttp.Trader（不起容器），验证分类标签能被 HTTP 层
// 正确翻译：不可达 / 5xx → 503，业务拒绝 → 400 rejected。

func newOrderRouter(t *testing.T, brokerURL string) *gin.Engine {
	t.Helper()
	trader, err := brokerhttp.NewTrader(brokerhttp.BrokerHTTPOptions{
		BaseURL:      brokerURL,
		ServiceToken: "svc-test",
		AccountID:    "acc-test",
	})
	require.NoError(t, err)
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)))
	router := gin.New()
	router.POST("/api/execution/orders", h.createOrder)
	return router
}

func postTestOrder(t *testing.T, router *gin.Engine) *httptest.ResponseRecorder {
	t.Helper()
	return postTestOrderBody(t, router,
		`{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"market","quantity":100}`)
}

func postTestOrderBody(t *testing.T, router *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/execution/orders", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestCreateOrder_Broker5xxReturns503(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"internal","message":"matcher exploded"}`))
	}))
	defer srv.Close()

	w := postTestOrder(t, newOrderRouter(t, srv.URL))
	require.Equal(t, http.StatusServiceUnavailable, w.Code, "上游 5xx 必须是 503，不是 400")
	require.Contains(t, w.Body.String(), "broker unavailable")
	require.NotContains(t, w.Body.String(), "matcher exploded", "上游原文只进日志，不回给客户端")
}

func TestCreateOrder_BrokerUnreachableReturns503(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	base := srv.URL
	srv.Close() // 连接被拒，等价于 broker 掉线 / DNS 不可达

	w := postTestOrder(t, newOrderRouter(t, base))
	require.Equal(t, http.StatusServiceUnavailable, w.Code, "不可达必须是 503，不是 400 rejected")
}

func TestCreateOrder_BrokerBusinessRejectionStays400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":"insufficient_cash","message":"not enough buying power"}`))
	}))
	defer srv.Close()

	w := postTestOrder(t, newOrderRouter(t, srv.URL))
	require.Equal(t, http.StatusBadRequest, w.Code, "broker 的业务拒绝仍走 400")
	require.Contains(t, w.Body.String(), `"status":"rejected"`)
}

// F9：提交超时/5xx（结果 unknown）时，按同一 client_order_id 查单能把
// 真实状态找回来——返回 200 + recovered=true，而不是让用户再下一笔。
//
// 破坏验证：删掉 handler 里的查单分支 ⇒ 本用例退回 503，必红。
func TestCreateOrder_RecoversUnknownByClientOrderID_F9(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"internal","message":"matcher exploded"}`))
			return
		}
		fill := 10.5
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(broker.OrderState{
			ClientOrderID:     "core-test-f9-1",
			BrokerOrderID:     "MOCK-000001",
			Status:            broker.OrderFilled,
			FilledQuantity:    100,
			RemainingQuantity: 0,
			AvgFillPrice:      &fill,
		})
	}))
	defer srv.Close()

	w := postTestOrderBody(t, newOrderRouter(t, srv.URL),
		`{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"market","quantity":100,"client_order_id":"core-test-f9-1"}`)
	require.Equal(t, http.StatusOK, w.Code, "查单命中时必须返回真实状态，而不是 503")
	require.Contains(t, w.Body.String(), `"recovered":true`)
	require.Contains(t, w.Body.String(), `"order_id":"core-test-f9-1"`)
}

// 反证腿：查单也找不到时，仍然是 503 —— 不能把「不知道」包装成成功。
func TestCreateOrder_UnknownWithoutLookupHitStays503(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"internal","message":"matcher exploded"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"order_not_found","message":"unknown client_order_id"}`))
	}))
	defer srv.Close()

	w := postTestOrderBody(t, newOrderRouter(t, srv.URL),
		`{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"market","quantity":100,"client_order_id":"core-test-f9-2"}`)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.NotContains(t, w.Body.String(), `"recovered":true`)
}
