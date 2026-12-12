package main

// F4（ODR-079）：审计端点的「缺 / 不缺」核实。
//
// 结论（机械判定）：core 只注册了 `GET /api/auth/admin/audit`（admin 组），
// **没有** `/api/auth/audit`；而 UI 调用的正是 `/api/auth/admin/audit`
// （tellurion-ui web/src/api/auth.ts）。所以 ODR 里打 `/api/auth/audit` 拿到 404
// 是**路径探错**，不是端点缺失 —— F4 不补 core 端点，只留这条路由证据，转 UI/文档结论。
//
// 说明：本机没有活栈（127.0.0.1:8085 连接被拒），无法贴 QA 栈的线上状态码；这里
// 用 gin 路由表证明「正确路径已注册 / 错误路径不存在」，比裸探更可复现，也避免
// 为了贴证据去动生产库。

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"tellurion/pkg/auth"
)

func TestAuthAuditRoute_F4_OnlyAdminPathRegistered(t *testing.T) {
	svc := auth.NewService(nil, auth.Config{OpenAccess: true})
	router := gin.New()
	registerAuthRoutes(router, svc, zerolog.Nop())

	registered := make(map[string]bool, len(router.Routes()))
	for _, r := range router.Routes() {
		registered[r.Method+" "+r.Path] = true
	}

	assert.True(t, registered["GET /api/auth/admin/audit"],
		"F4：审计端点真实路径是 /api/auth/admin/audit（与 UI 调用一致）")
	assert.False(t, registered["GET /api/auth/audit"],
		"F4：/api/auth/audit 未注册 —— ODR 的 404 是路径探错，不是缺端点")

	// 反证：错误路径在路由层直接 404（不进 handler，故无需 store）。
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/auth/audit", nil))
	assert.Equal(t, http.StatusNotFound, w.Code,
		"F4：/api/auth/audit 必须 404；正确路径请在有栈环境用 admin token 实测")
}
