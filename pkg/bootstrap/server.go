package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"
	"github.com/spf13/viper"

	"tellurion/pkg/alert"
	"tellurion/pkg/auth"
	"tellurion/pkg/storage"
)

// ─── 限流中间件（原 cmd/analysis/middleware.go，逐字搬运）──────────────

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitorInfo
	rate     int
	window   time.Duration
	// now 便于测试把时间钉死（固定窗口的重置行为必须可确定性验证）。
	now func() time.Time
}

// visitorInfo 是单个分桶的**固定窗口**计数。
//
// 旧实现用 lastSeen 当窗口起点，只有在「两次请求间隔 > window」时才清零；
// 持续轮询 / 导航的客户端间隔永远 < window，于是计数只增不减 —— 额度在第
// N 次用完后，要整整空转一分钟才恢复。这不是「每分钟 N 次」，而是「一直
// 用到 N 次、然后闲置一分钟」，正是 ODR-079 F1 里 SPA 全站降级成「连不上
// 后端服务」的机理。现在改为窗口按 `windowStart` 滚动：跨过窗口就重新计数。
type visitorInfo struct {
	count       int
	windowStart time.Time
}

// NewRateLimiter 构造限流器。分桶键由 Middleware 决定（已认证身份优先，
// 未认证退回 ClientIP），所以这里只关心「每个桶每分钟多少次」。
func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitorInfo),
		rate:     rate,
		window:   window,
		now:      time.Now,
	}
	go rl.cleanup()
	return rl
}

// rateLimitExemptPaths 是**永远不许限流**的请求路径。
//
// 入选判据不是「这个端点重不重要」，而是更窄的一条：
// **限流它，会不会让一个正常客户端分不清 429 与 401？**
//
//   - `/health`、`/api/health` —— 存活探针（一直是豁免的）。
//   - `/readyz`、`/api/readyz` —— 就绪探针。与 /health 同理，但更不能被限流：
//     429 会让编排器把「限流」读成「实例没准备好」，反复摘流量 / 重启；
//     就绪探针在库故障时**本来就**要连续失败（每周期一次），必须豁免。
//   - `/api/auth/status` —— SPA 的「鉴权姿势探针」。前端必须在**手上没有任何
//     凭据**时先问它「这个部署要不要凭据、首个管理员窗口还开着吗」，才决定
//     显示登录页还是「创建首个管理员」页。
//
// 为什么 `/api/auth/status` 必须豁免：前端对探针失败是 **fail closed**
// （拿不到答复就当成未登录，见 `web/src/stores/auth.ts` 的 `probe`）。于是
// 一个 429 会被读成「你没登录」⇒ `authGuard` 把**整个 SPA** 弹到登录页。
// 实测：连打 130 次 `:8085/api/auth/status` → **200×93 / 429×37**；全量
// playwright 因此红了 127 条，其中 66 条是「页面根本没渲染出来」的超时。
// 也就是说：**一个便宜的、无副作用的、本来就公开的探针，被限流的收益远小于
// 它造成的误判代价**（1 个 429 毁掉整站，而不是毁掉一个组件）。
//
// ⚠️ `/api/auth/login` 与 `/api/auth/refresh` **必须继续限流** —— 那是口令
// 爆破的第一道闸。**别把 `/api/auth` 前缀整个放开**；本表是逐字相等匹配，
// 新加一条必须是有意识的动作，护栏见 bootstrap 包的 rate_limit_exempt_test。
var RateLimitExemptPaths = []string{
	// X-PROBE-CANONICAL-HEALTHZ（2026-11-13）：/healthz 是 12 仓统一的探针名；
	// /health 与 /api/health 是兼容期内的 deprecated 别名，同样必须豁免，
	// 否则滚动升级期间还没换探针的编排会先被 429 打死。
	"/healthz",
	"/health",
	"/api/health",
	"/readyz",
	"/api/readyz",
	"/api/auth/status",
}

// isRateLimitExempt 逐字相等匹配（不做前缀匹配 —— 前缀匹配会让
// `/api/auth/status/../login` 这类写法有机会绕过限流）。
func IsRateLimitExempt(path string) bool {
	for _, p := range RateLimitExemptPaths {
		if p == path {
			return true
		}
	}
	return false
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if IsRateLimitExempt(c.Request.URL.Path) {
			c.Next()
			return
		}
		if !rl.allow(rateLimitKey(c)) {
			httpserver.Fail(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		c.Next()
	}
}

// rateLimitKey 决定限流分桶：已认证请求按身份（用户名 / 服务 subject）分桶，
// 未认证（登录、刷新、探针等公开路径）退回 ClientIP。
//
// 为什么按身份而不是永远按 ClientIP：网关在反向代理后面时所有用户共享一个
// 代理 IP，一个用户翻页就会挤掉其他人；按身份分桶让每个账户各自持有一份
// 额度（与 tellurion-analytics 的 principal 分桶同口径）。这**不改变**每个
// 桶的额度语义，只改变「谁和谁共用一个桶」。
func rateLimitKey(c *gin.Context) string {
	if u := strings.TrimSpace(c.GetString(auth.CtxUsername)); u != "" {
		return "user:" + u
	}
	return "ip:" + c.ClientIP()
}

func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	v, exists := rl.visitors[key]
	if !exists || !now.Before(v.windowStart.Add(rl.window)) {
		rl.visitors[key] = &visitorInfo{count: 1, windowStart: now}
		return true
	}
	v.count++
	return v.count <= rl.rate
}

func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(time.Minute)
		rl.mu.Lock()
		now := rl.now()
		for key, v := range rl.visitors {
			if !now.Before(v.windowStart.Add(rl.window)) {
				delete(rl.visitors, key)
			}
		}
		rl.mu.Unlock()
	}
}

// ─── 路由与 HTTP 生命周期（原 setup.go，逐字搬运 + 服务名参数化）──────

// RateLimitPerMinute 返回网关限流值（每分桶每分钟），来自
// rate_limit.per_minute，缺省 600。env 可经 RATE_LIMIT_PER_MINUTE 覆盖。
//
// 缺省从 100 提到 600 是 ODR-079 F1 的裁决：100/分钟会被一次正常 SPA 导航
// （多路由 + 轮询）耗尽，UI 随即整站降级成「连不上后端服务」。600 仍是**真实
// 限额**——不是「关掉限流」；e2e 若仍不够，按既有姿势用命令行
// `RATE_LIMIT_PER_MINUTE=100000` 覆盖，而不是再调高默认值。
func RateLimitPerMinute(v *viper.Viper) int {
	if n := v.GetInt("rate_limit.per_minute"); n > 0 {
		return n
	}
	return 600
}

// ApplyGinMode 按 server.gin_mode 设置 gin 进程级运行模式。
//
// AUD-29：必须在任何 router 构建前恰好执行一次。它曾经待在 buildRouter
// 里以 logging.format 为键 —— 为什么那是错的键、错的位置，见
// internal/httpserver/ginmode.go。
func ApplyGinMode(v *viper.Viper, logger zerolog.Logger) {
	raw := v.GetString(httpserver.ConfigKeyGinMode)
	applied, recognized := httpserver.ApplyGinMode(raw)
	if !recognized {
		logger.Warn().
			Str(httpserver.ConfigKeyGinMode, raw).
			Str("applied", applied).
			Msg("unrecognized gin mode; falling back to release")
	}
}

// BuildRouter 创建 gin router：recovery、CORS、请求日志、鉴权中间件（启用时）、
// 限流（挂鉴权之后，以便按已认证身份分桶 —— ODR-079 F1）。
//
// gin 的运行模式刻意不在这里设。它是进程级全局，由启动期的 ApplyGinMode
// 恰好设一次（AUD-29）；测试会直接调 BuildRouter，在这里改全局会与并行
// 测试竞争。
func BuildRouter(authSvc *auth.Service, v *viper.Viper, logger zerolog.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	// P0-4: CORS 按白名单回显，白名单来自 server.cors.allowed_origins。
	// 未配置 = 不回显任何 ACAO（fail closed），不再是硬编码的 `*`。
	router.Use(httpserver.CORS(httpserver.AllowedOrigins(v)))
	router.Use(RequestLogger(logger))
	// P1-2: JWT auth middleware + audit log middleware. Both run before route
	// registration so the handlers can rely on the context values being set.
	//
	// 三态装配（见 pkg/bootstrap.DecideAuthStartup）：
	//   - 全闸 / 降级（unavailable）都必须挂 Middleware：降级态由它把写面
	//     统一回 503 auth_unavailable，读面照常放行；
	//   - 显式 open access 才是 no-op，只加逐请求回环门；
	//   - audit 只在全闸时挂：降级态没有可信身份，且写面根本进不来。
	switch {
	case authSvc.Enabled():
		router.Use(authSvc.Middleware())
		router.Use(authSvc.AuditMiddleware())
	case authSvc.Unavailable():
		router.Use(authSvc.Middleware())
	default:
		// 显式 open access（AUTH_INSECURE=true）。
		if IsLoopbackHost(v.GetString("server.host")) {
			// QT-50 ③-④：insecure 模式逐请求回环门。启动期 DecideAuthStartup
			// 只判绑定网卡；监听 127.0.0.1 时，同机进程 / 端口转发 / 错配代理
			// 仍能打到管理面，所以运行期还要逐请求判来源（fail-closed）。
			// 容器 loopback-published 形态（bind 0.0.0.0）不走这道门——见
			// pkg/bootstrap/loopback.go 的文件头说明。
			router.Use(loopbackOnly())
		}
	}
	// 限流必须**在鉴权之后**挂：rateLimitKey 要读已认证身份做分桶（ODR-079 F1）。
	// 公开路径（登录 / 刷新 / 探针）此时没有身份，仍按 ClientIP 分桶，口令爆破
	// 的第一道闸不受影响；被鉴权拒绝（401/403）的请求不消耗任何身份桶的额度。
	limit := RateLimitPerMinute(v)
	router.Use(NewRateLimiter(limit, time.Minute).Middleware())
	// 可观测：把当前限额写进启动日志，避免「配置了却不知道生效成多少」。
	logger.Info().
		Int("rate_limit_per_minute", limit).
		Str("rate_limit_scope", "authenticated-user-else-client-ip").
		Msg("gateway rate limit configured")
	return router
}

// StartHTTPServer 在 goroutine 中启动 HTTP server。返回 *http.Server
// 供优雅关停。serviceName 只影响启动日志的可读性。
func StartHTTPServer(router *gin.Engine, v *viper.Viper, logger zerolog.Logger, serviceName string) *http.Server {
	host := v.GetString("server.host")
	port := v.GetInt("server.port")
	addr := fmt.Sprintf("%s:%d", host, port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	go func() {
		logger.Info().
			Str("address", addr).
			Msgf("%s starting", serviceName)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Server failed")
		}
	}()
	return srv
}

// WaitForShutdown 阻塞直到收到 SIGINT 或 SIGTERM。
func WaitForShutdown() os.Signal {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	return <-quit
}

// GracefulShutdown 执行有序关停序列（Sprint 6 P0-8, ODR-013）：
//  1. AlertManager.Close — 停 webhook 投递 goroutine
//  2. srv.Shutdown — 停止接受新请求，等在途 handler 返回
//  3. store.Close — 释放 DB 连接
//
// SVC-ORCH-G3 收尾腿（2026-11-09）：JobService 的本地队列退役后，core 不再
// 有「在途异步回测 goroutine」需要拒绝/取消，也不再需要清扫本地 `running`
// 行 —— 阶段 1（JobService.Shutdown）与阶段 4（CleanupStaleRunning）随之
// 删除。在途异步作业的生命周期归编排服务的租约：worker 掉线后租约过期，
// 编排侧重排，不依赖 core 的进程退出路径。
//
// 总预算 30s 父 ctx。alertManager 允许 nil（不承载对应职责的服务）。
func GracefulShutdown(srv *http.Server, alertManager *alert.AlertManager, store *storage.PostgresStore, logger zerolog.Logger) {
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if alertManager != nil {
		// P2 alert (ODR-025): close the AlertManager. This stops the
		// in-process Webhook delivery goroutine (if any) and the recorder
		// channel. The PeriodicAlertLoop's Start() goroutine is bound to
		// context.Background() so it does not observe this ctx cancel
		// directly; instead, we close the manager and rely on the next
		// tick's Evaluate failing fast due to closed channels.
		alertManager.Close()
		logger.Info().Msg("AlertManager closed (P2 alert)")
	}

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("HTTP server forced to shutdown")
	} else {
		logger.Info().Msg("HTTP server stopped accepting new requests")
	}

	// Phase 3: close remaining resources. The PluginLoader's Watch
	// loop is context-driven and exits on its own; we don't need to
	// explicitly stop it. The store gets an explicit Close so the
	// underlying *sql.DB is released and FDs don't leak after exit.
	if store != nil {
		store.Close()
		logger.Info().Msg("Postgres store closed")
	}
	logger.Info().Msg("Server exited")
}
