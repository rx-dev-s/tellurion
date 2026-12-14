package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"tellurion/pkg/backtest"
)

// GET /api/backtest/cost-caliber 是成本口径的单一真相源读面：
// 未接入引擎时回落契约默认值，且形状（slippage_rate/commission_rate/fill_timing/source）稳定。
func TestCostCaliberRoute_Defaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	registerCostCaliberRoute(r.Group("/api/backtest"), nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/backtest/cost-caliber", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got["slippage_rate"] != backtest.DefaultSlippageRate {
		t.Fatalf("slippage_rate = %v, want %v", got["slippage_rate"], backtest.DefaultSlippageRate)
	}
	if got["commission_rate"] != backtest.DefaultCommissionRate {
		t.Fatalf("commission_rate = %v, want %v", got["commission_rate"], backtest.DefaultCommissionRate)
	}
	if got["fill_timing"] != costCaliberFillTiming {
		t.Fatalf("fill_timing = %v, want %s", got["fill_timing"], costCaliberFillTiming)
	}
	if got["source"] != costCaliberSource {
		t.Fatalf("source = %v, want %s", got["source"], costCaliberSource)
	}
}
