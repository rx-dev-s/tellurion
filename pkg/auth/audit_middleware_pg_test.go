package auth

// D3（backend-test-validity-audit-remediation-plan，2026-12-12）：
// AuditMiddleware 的行为腿（真库）。
//
// 原有测试只断言 `isMutating` 的集合，本文件的注释直接承认「没有真库，
// 不好接 middleware」——于是「一次请求只落一行、身份/状态/body hash 正确、
// GET 不落」这些审计面真正承诺的东西，删掉实现也没有任何用例会红。
//
// 本文件用真库（TEST_DATABASE_DSN，未设置则显式 SKIP）钉这些行为。
// 清理按唯一 trace_id / 用户名收窄，不触碰别人的行（A2）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/testenv"
)

func auditTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testenv.OpenPoolForTest(t)
	ctx := context.Background()
	var reg *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass('audit_logs')::text`).Scan(&reg); err != nil || reg == nil {
		t.Skipf("skipping: audit_logs 表不存在（需要先跑迁移）")
	}
	return pool
}

func TestAuditMiddleware_WritesOneRowPerRequest(t *testing.T) {
	pool := auditTestPool(t)
	ctx := context.Background()
	traceID := fmt.Sprintf("d3-audit-%d", time.Now().UnixNano())
	username := fmt.Sprintf("d3-audit-user-%d", time.Now().UnixNano())

	var userID int64
	require.NoError(t, pool.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, role) VALUES ($1, 'x', 'trader') RETURNING id`,
		username).Scan(&userID))
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM audit_logs WHERE trace_id LIKE $1`, traceID+"%")
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})

	svc := NewService(pool, Config{JWTSecret: []byte("d3-test-secret")})

	r := gin.New()
	// 模拟 JWT 中间件已经写入的身份（AuditMiddleware 依赖它取 user_id / role）。
	r.Use(func(c *gin.Context) {
		c.Set(CtxUserID, userID)
		c.Set(CtxRole, RoleTrader)
		c.Next()
	})
	r.Use(svc.AuditMiddleware())

	var handlerBodyLen int
	r.POST("/d3-audit-probe", func(c *gin.Context) {
		b, _ := io.ReadAll(c.Request.Body) // body 必须被还原，handler 还能读
		handlerBodyLen = len(b)
		c.Status(http.StatusCreated)
	})
	r.PUT("/d3-audit-probe-fail", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad"})
	})
	r.GET("/d3-audit-probe", func(c *gin.Context) { c.Status(http.StatusOK) })

	payload := `{"reason":"d3","amount":123}`
	req := httptest.NewRequest(http.MethodPost, "/d3-audit-probe", strings.NewReader(payload))
	req.Header.Set("X-Request-ID", traceID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, len(payload), handlerBodyLen, "审计读取后必须还原 body，handler 才能读到完整内容")

	// ① 一次请求只落一行，且身份 / 方法 / 端点 / 状态 / body hash 全对。
	var (
		rows                                               int
		gotUserID                                          *int64
		gotRole, gotMethod, gotEndpoint, gotHash, gotTrace string
	)
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs WHERE trace_id = $1`, traceID).Scan(&rows))
	require.Equal(t, 1, rows, "一次 mutating 请求只允许落一行审计")

	require.NoError(t, pool.QueryRow(ctx, `
		SELECT user_id, role, method, endpoint, payload_hash, trace_id
		FROM audit_logs WHERE trace_id = $1`, traceID).Scan(
		&gotUserID, &gotRole, &gotMethod, &gotEndpoint, &gotHash, &gotTrace))
	require.NotNil(t, gotUserID)
	assert.Equal(t, userID, *gotUserID)
	assert.Equal(t, string(RoleTrader), gotRole)
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/d3-audit-probe", gotEndpoint)
	assert.Equal(t, traceID, gotTrace)

	sum := sha256.Sum256([]byte(payload))
	assert.Equal(t, hex.EncodeToString(sum[:]), gotHash, "payload_hash 必须是 body 的 sha256")

	var statusCode int
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT status_code FROM audit_logs WHERE trace_id = $1`, traceID).Scan(&statusCode))
	assert.Equal(t, http.StatusCreated, statusCode)

	// ② 失败状态同样落库（审计要记录「尝试了什么」，不只是成功）。
	failTrace := traceID + "-fail"
	req = httptest.NewRequest(http.MethodPut, "/d3-audit-probe-fail", strings.NewReader(`{}`))
	req.Header.Set("X-Request-ID", failTrace)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT status_code FROM audit_logs WHERE trace_id = $1`, failTrace).Scan(&statusCode))
	assert.Equal(t, http.StatusBadRequest, statusCode)
	assert.Equal(t, http.MethodPut, func() string {
		var m string
		require.NoError(t, pool.QueryRow(ctx, `
			SELECT method FROM audit_logs WHERE trace_id = $1`, failTrace).Scan(&m))
		return m
	}())

	// ③ 读请求不落行（审计只关心 mutating）。
	getTrace := traceID + "-get"
	req = httptest.NewRequest(http.MethodGet, "/d3-audit-probe", nil)
	req.Header.Set("X-Request-ID", getTrace)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs WHERE trace_id = $1`, getTrace).Scan(&rows))
	assert.Equal(t, 0, rows, "GET 不得写审计")
}
