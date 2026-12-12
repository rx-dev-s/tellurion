package bootstrap

// F1（ODR-079）：限流的机械判据。
//
//   - TestRateLimit_F1_DefaultBudgetCoversNormalNavigation —— 默认 600/分钟下，
//     触发 ODR 现场的「突发 100 次」不再 429；第 601 次才拒绝（600 仍是真实限额）；
//   - TestRateLimit_F1_WindowSlidesAcrossMinute —— 固定窗口跨分钟重置，持续轮询
//     不会被永久打死（旧实现「用量满后要空转一整分钟」正是 SPA 全站降级的机理）；
//   - TestRateLimit_F1_PerPrincipalBucketsAreIsolated —— 分桶键按已认证身份，
//     其次 ClientIP；两个用户额度互不挤占。

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"tellurion/pkg/auth"
)

func TestRateLimit_F1_DefaultBudgetCoversNormalNavigation(t *testing.T) {
	rl := NewRateLimiter(600, time.Minute)
	for i := 0; i < 100; i++ {
		if !rl.allow("ip:127.0.0.1") {
			t.Fatalf("F1：第 %d 次正常请求被限流 —— 默认 600 应覆盖一次正常导航", i+1)
		}
	}
	for i := 100; i < 600; i++ {
		if !rl.allow("ip:127.0.0.1") {
			t.Fatalf("F1：第 %d 次在 600 额度内却拒绝", i+1)
		}
	}
	assert.False(t, rl.allow("ip:127.0.0.1"),
		"F1：第 601 次必须 429 —— 600 是真实限额，不是关掉限流")
}

func TestRateLimit_F1_WindowSlidesAcrossMinute(t *testing.T) {
	base := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	clock := base
	rl := NewRateLimiter(2, time.Minute)
	rl.now = func() time.Time { return clock }

	assert.True(t, rl.allow("ip:a"))
	assert.True(t, rl.allow("ip:a"))
	assert.False(t, rl.allow("ip:a"), "额度内 2 次后第 3 次拒绝")

	// 只前进 30s（< 窗口）：计数不重置，仍拒绝。
	clock = base.Add(30 * time.Second)
	assert.False(t, rl.allow("ip:a"), "窗口未满时不得重置计数")

	// 跨过窗口：重新计数。旧实现此处仍会拒绝（要空转满一整分钟才恢复），
	// 那正是持续轮询的 SPA 被永久 429 的根因。
	clock = base.Add(time.Minute)
	assert.True(t, rl.allow("ip:a"), "F1：跨窗口必须重置 —— 否则 SPA 被永久 429")
}

func TestRateLimit_F1_PerPrincipalBucketsAreIsolated(t *testing.T) {
	ctxFor := func(user string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/api/strategies", nil)
		if user != "" {
			c.Set(auth.CtxUsername, user)
		}
		return c
	}

	assert.Equal(t, "user:alice", rateLimitKey(ctxFor("alice")))
	assert.Equal(t, "user:bob", rateLimitKey(ctxFor("bob")))
	assert.NotEqual(t, rateLimitKey(ctxFor("alice")), rateLimitKey(ctxFor("")),
		"未认证请求必须退回 ClientIP 分桶，而不是并入某个用户")

	rl := NewRateLimiter(1, time.Minute)
	assert.True(t, rl.allow(rateLimitKey(ctxFor("alice"))))
	assert.True(t, rl.allow(rateLimitKey(ctxFor("bob"))), "另一个用户的额度不得被 alice 挤占")
	assert.False(t, rl.allow(rateLimitKey(ctxFor("alice"))), "同一用户仍受自己额度约束")
}
