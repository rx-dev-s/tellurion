package main

// D1（backend-test-validity-audit-remediation-plan，2026-12-12）：
// 生产 router 的闸门行为腿（真库）。
//
// 原 TestRoutePolicy_ProductionRouterMountsPolicy 只比 handler 链长度：
// 把 buildRouter 里的中间件换成一个同数量的空壳，它仍然绿。这里直接对
// **完整生产装配**（buildRouter + registerRoutes）发请求：
//
//  1. viewer 写请求 → 403，且业务 handler 没被调用（哨兵路由 /api/ingest/raw
//     被调用时会回 410 `ingest_raw_retired`，body 里没有它即为零调用）；
//  2. trader 同一请求 → 410，证明哨兵与路由本身是通的（正证据，不靠失败）；
//  3. 服务令牌不带能力声明打 POST /api/backtest → 能力闸 403；
//  4. 第二态（无 secret、未显式放开）写请求 → 503 `auth_unavailable`，
//     读面（/metrics）仍 200。
//
// 需要真 auth pool：AuditMiddleware 在 pool 为 nil 时会 panic——这正是原用例
// 只数 handler 的原因（见 route_policy_rev17_test.go 的说明）。未设置
// TEST_DATABASE_DSN 时显式 SKIP。

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kitauth "github.com/ruoxizhnya/tellurion-kit/auth"

	"tellurion/pkg/auth"
	"tellurion/pkg/testenv"
)

func productionRouterFor(t *testing.T, svc *auth.Service) *gin.Engine {
	t.Helper()
	deps := newMinimalDeps()
	deps.AuthSvc = svc
	router := buildRouter(svc, deps.Viper, deps.Logger)
	registerRoutes(router, deps)
	return router
}

func doProductionRequest(r *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestProductionRouter_GatesRealRequests(t *testing.T) {
	pool := testenv.OpenPoolForTest(t)

	const secret = "d1-production-router-secret"
	svc := auth.NewService(pool, auth.Config{JWTSecret: []byte(secret)})
	router := productionRouterFor(t, svc)

	viewer, _, err := svc.IssueTokens(&auth.User{ID: 900001, Username: "d1-viewer", Role: auth.RoleViewer})
	require.NoError(t, err)
	trader, _, err := svc.IssueTokens(&auth.User{ID: 900002, Username: "d1-trader", Role: auth.RoleTrader})
	require.NoError(t, err)

	// ① viewer 写请求：403，且哨兵 handler 未被调用。
	w := doProductionRequest(router, http.MethodPost, "/api/ingest/raw", `{}`, viewer)
	require.Equal(t, http.StatusForbidden, w.Code, "viewer 写请求必须 403：%s", w.Body.String())
	assert.NotContains(t, w.Body.String(), "ingest_raw_retired",
		"403 说明业务 handler 必须零调用；出现退役哨兵产物 = 请求已经进了 handler")

	// ② trader 同一请求：410 + ingest_raw_retired——正证据，证明路由与哨兵是通的。
	w = doProductionRequest(router, http.MethodPost, "/api/ingest/raw", `{}`, trader)
	require.Equal(t, http.StatusGone, w.Code, "trader 应能到达退役哨兵：%s", w.Body.String())
	assert.Contains(t, w.Body.String(), "ingest_raw_retired")

	// ③ 服务身份但不带能力声明：POST /api/backtest 必须被能力闸 403。
	kitSvc := kitauth.NewTokenService(kitauth.Config{JWTSecret: []byte(secret)})
	serviceToken, err := kitSvc.IssueServiceToken("service:d1-probe", string(auth.RoleService), time.Hour)
	require.NoError(t, err)
	w = doProductionRequest(router, http.MethodPost, "/api/backtest", `{}`, serviceToken)
	require.Equal(t, http.StatusForbidden, w.Code,
		"无能力声明的服务令牌必须被分析面能力闸拒绝：%s", w.Body.String())
	assert.Contains(t, w.Body.String(), "analysis plane denied")

	// ④ 第二态：无 secret 且未显式放开 → 写面 503 auth_unavailable，读面公开。
	unavailable := auth.NewService(pool, auth.Config{})
	unavailableRouter := productionRouterFor(t, unavailable)

	w = doProductionRequest(unavailableRouter, http.MethodPost, "/api/ingest/raw", `{}`, "")
	require.Equal(t, http.StatusServiceUnavailable, w.Code, "第二态写请求必须 503：%s", w.Body.String())
	assert.Contains(t, w.Body.String(), auth.CodeAuthUnavailable)
	assert.NotContains(t, w.Body.String(), "ingest_raw_retired", "503 时业务 handler 必须零调用")

	w = doProductionRequest(unavailableRouter, http.MethodGet, "/metrics", "", "")
	require.Equal(t, http.StatusOK, w.Code, "第二态读面必须仍可达：%s", w.Body.String())
}
