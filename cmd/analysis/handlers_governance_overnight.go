package main

// handlers_governance_overnight.go —— 盘前「隔夜缺数据保守降仓」的 service-only
// 应用入口（E-V32-3 的执行面；调用方是 orchestration 的盘前作业 `I-V32.P3`）。
//
// ─── 为什么是这个形状 ────────────────────────────────────────────────
// `risk.Policy.ApplyOvernightDegrade` 的裁决面早就在 `pkg/risk/overnight.go`，
// 但生产零调用方（`internal/repoguard/governance_overnight_unwired_test.go`
// 有意钉住）。core 此前没有盘前作业入口，`RiskManager` 也没有运行期改配置入口。
//
// 本端点把「缺数据 ⇒ 保守降仓」做成一个**可判定、可审计、幂等**的 service-only
// 决策口：
//   - 入参：`job_kind`（今天只接受 `preopen`）、`trading_day`（YYYY-MM-DD）、
//     `triggered_by`（审计要能追到触发者）、`missing_inputs`（缺了什么）。
//   - 出参：当日保守上限决策（posture / 乘数 / 降前降后权重 / 阈值集版本）
//     + 完整审计事实（`risk.OvernightDegradeRecord`）。
//   - 幂等键：`(job_kind, trading_day)`。同一交易日的决策**首次成功即锁定**，
//     重复调用返回既有决策（`replayed=true`），不重算、不覆盖。
//   - 失败语义：判不了如实失败（缺阈值集 / 缺 triggered_by / 日历非法 ⇒ 4xx）；
//     端点默认关闭（`governance.overnight_degrade.enabled=false`），未启用 ⇒ 503，
//     **不静默成功**。
//
// ─── 审计落点（为什么不在 core 落第二本账）────────────────────────────
// 盘前作业是 orchestration 的 job：它拥有 `run.run_evidence` 与作业生命周期。
// 本端点把审计事实（`OvernightDegradeRecord`）原样放进响应，由 orchestration
// 落 `run.run_evidence`（`kind=premarket_job`）——**一行作业一条证据**。core
// 侧只做两件事：结构化日志留痕（运维面可见）+ 幂等去重缓存（不是审计账本）。
// 若在 core 再记一份，同一个事实会有两个写者、两份口径，且 core 不拥有 `run`
// schema。
//
// ─── 边界：不在这里改 RiskManager ─────────────────────────────────────
// 把降级乘数写进运行中的 `RiskManager` 配置属于「运行期改配置」——那是一套新的
// 热更新特性，按 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 的裁决须另立单。本端点
// 因此只产出并锁定**当日的权威决策**（`halt` 的乘数为 0 = 不给新增隔夜敞口），
// 把该决策落到执行期限额的那一段如实保留为未验证项（见台账 🔶）。

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
)

// overnightDegradeRoute 是本端点的路由键（与 route_policy.go / openapi 同形）。
const overnightDegradeRoute = "POST /api/risk/overnight_degrade"

// preopenJobKind 是当前唯一支持的作业种类（盘前作业）。
const preopenJobKind = "preopen"

// overnightDegradeRequest 是入参。
type overnightDegradeRequest struct {
	// JobKind 作业种类；今天只接受 "preopen"，其它值 fail-closed（不猜语义）。
	JobKind string `json:"job_kind"`
	// TradingDay 该决策覆盖的交易日（YYYY-MM-DD）。
	TradingDay string `json:"trading_day"`
	// TriggeredBy 触发者（作业名 / 服务身份），缺数据降级必须可追溯。
	TriggeredBy string `json:"triggered_by"`
	// MissingInputs 缺失项清单；空 = 数据齐备（不降级）。
	MissingInputs []string `json:"missing_inputs"`
}

// overnightDegradeDecision 是响应体，也是被幂等锁定的那一条决策。
type overnightDegradeDecision struct {
	JobKind        string `json:"job_kind"`
	TradingDay     string `json:"trading_day"`
	IdempotencyKey string `json:"idempotency_key"`

	// 结论：Applied=false/posture="none" 表示数据齐备、没有降级。
	Applied       bool    `json:"applied"`
	Posture       string  `json:"posture"`
	CapMultiplier float64 `json:"cap_multiplier"`

	ThresholdSetVersion   string    `json:"threshold_set_version"`
	PreMaxPositionWeight  float64   `json:"pre_max_position_weight"`
	PostMaxPositionWeight float64   `json:"post_max_position_weight"`
	MissingInputs         []string  `json:"missing_inputs"`
	TriggeredBy           string    `json:"triggered_by"`
	RecordedAt            time.Time `json:"recorded_at"`

	// Replayed=true 表示本次是幂等重放（返回既有决策，未重算）。
	Replayed bool `json:"replayed"`
}

// overnightDecisionStore 是决策的幂等去重门（进程内存）。
//
// 它**不是**审计账本：审计账本在 orchestration 的 `run.run_evidence`。这里只回答
// 「这个 (job_kind, trading_day) 当日是否已经出过决策」。进程重启后重放会重新
// 计算一次——跨重启的强幂等需要落库，按 core 同步幂等键的同一现状登记为 🔶。
type overnightDecisionStore interface {
	Get(key string) (overnightDegradeDecision, bool)
	PutIfAbsent(key string, d overnightDegradeDecision) (overnightDegradeDecision, bool)
}

type memoryOvernightDecisionStore struct {
	mu   sync.Mutex
	rows map[string]overnightDegradeDecision
}

func newMemoryOvernightDecisionStore() *memoryOvernightDecisionStore {
	return &memoryOvernightDecisionStore{rows: make(map[string]overnightDegradeDecision)}
}

func (s *memoryOvernightDecisionStore) Get(key string) (overnightDegradeDecision, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.rows[key]
	return d, ok
}

// PutIfAbsent 首写者生效：已有决策则原样返回且不覆盖（first-decision-wins）。
func (s *memoryOvernightDecisionStore) PutIfAbsent(key string, d overnightDegradeDecision) (overnightDegradeDecision, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.rows[key]; ok {
		return existing, false
	}
	s.rows[key] = d
	return d, true
}

// OvernightDegradeHandler 是盘前隔夜降级端点。
type OvernightDegradeHandler struct {
	policy  risk.Policy
	authSvc *auth.Service
	store   overnightDecisionStore
	enabled bool
	logger  zerolog.Logger
	now     func() time.Time
}

// NewOvernightDegradeHandler 构造 handler。
//
// `enabled=false`（默认）时端点仍注册，但请求一律 503 `overnight_degrade_disabled`
// ——把「没启用」与「服了但判不了」分开，绝不用 200 假装跑过。
func NewOvernightDegradeHandler(policy risk.Policy, authSvc *auth.Service, store overnightDecisionStore, enabled bool, logger zerolog.Logger) *OvernightDegradeHandler {
	if store == nil {
		store = newMemoryOvernightDecisionStore()
	}
	return &OvernightDegradeHandler{
		policy:  policy,
		authSvc: authSvc,
		store:   store,
		enabled: enabled,
		logger:  logger.With().Str("component", "overnight_degrade_handler").Logger(),
		now:     func() time.Time { return time.Now().UTC() },
	}
}

// RegisterRoutes 注册路由（service-only）。
func (h *OvernightDegradeHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/api/risk/overnight_degrade", h.handle)
}

// handle 是端点主体。
func (h *OvernightDegradeHandler) handle(c *gin.Context) {
	if !h.enabled {
		// 默认关闭：显式启用前，任何调用都如实告知「未启用」，不静默成功。
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "overnight_degrade_disabled",
			"hint":  "本部署未启用盘前隔夜降级入口（governance.overnight_degrade.enabled=false）",
		})
		return
	}

	// service-only：Service 档在 authz 策略里是 any-of（service/trader/admin），
	// 这里再收一次，只留服务身份（与 risk 的 blacklist resolve 不并列人角色同口径）。
	// 鉴权未启用（open-access / 本地）时不强制身份（svc 为 nil 或未 Enabled）。
	if h.authSvc != nil && h.authSvc.Enabled() {
		role, ok := auth.RoleFromContext(c)
		if !ok || role != auth.RoleService {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "service_only_endpoint",
				"role":  string(role),
				"hint":  "该端点只接受 service 角色令牌（盘前作业的服务身份）",
				"route": overnightDegradeRoute,
			})
			return
		}
	}

	var req overnightDegradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_params", "message": "请求体不是合法 JSON：" + err.Error()})
		return
	}

	jobKind := strings.TrimSpace(req.JobKind)
	if jobKind != preopenJobKind {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_params",
			"message": "job_kind 只接受 \"" + preopenJobKind + "\"，得到 " + quote(jobKind),
		})
		return
	}
	tradingDay := strings.TrimSpace(req.TradingDay)
	if _, err := time.Parse("2006-01-02", tradingDay); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_params",
			"message": "trading_day 必须是 YYYY-MM-DD 的合法日期，得到 " + quote(tradingDay),
		})
		return
	}

	key := overnightDecisionKey(jobKind, tradingDay)

	// 幂等重放：同一交易日首次成功即锁定，后续调用返回既有决策、不重算。
	// 这一步在计算之前，正是「失败保留旧态」的核心：即便此刻环境已判不了
	// （例如快照不再带 overnight 族），已记录的决策也不会被覆盖或丢弃。
	if existing, ok := h.store.Get(key); ok {
		existing.Replayed = true
		h.logger.Info().
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Str("posture", existing.Posture).Bool("applied", existing.Applied).
			Msg("overnight degrade decision replayed (idempotent; existing decision retained)")
		c.JSON(http.StatusOK, existing)
		return
	}

	// 缺失 overnight_budget 族 = 该部署没启用隔夜预算：判不了，如实失败（409）。
	// 不能当成「没有规则 ⇒ 放行」——那正是缺数据降级要消灭的歧义。
	if h.policy.Overnight == nil {
		h.logger.Warn().
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Msg("overnight degrade not judgeable: overnight_budget family not configured")
		c.JSON(http.StatusConflict, gin.H{
			"error":   "overnight_not_configured",
			"message": "本部署快照没有 overnight_budget 族；缺数据不得当作无规则放行",
		})
		return
	}

	at := h.now()
	config, record, err := h.policy.ApplyOvernightDegrade(at, req.TriggeredBy, req.MissingInputs)
	if err != nil {
		// 判不了如实失败：不返回 200、不落决策（旧态 = 无决策或被上面重放）。
		h.logger.Warn().Err(err).
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Str("triggered_by", req.TriggeredBy).
			Msg("overnight degrade cannot be judged — failing truthfully (no decision recorded)")
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "overnight_degrade_not_judgeable", "message": err.Error()})
		return
	}

	decision := overnightDegradeDecision{
		JobKind:               jobKind,
		TradingDay:            tradingDay,
		IdempotencyKey:        key,
		Applied:               record.Applied,
		Posture:               record.Posture,
		CapMultiplier:         record.CapMultiplier,
		ThresholdSetVersion:   record.ThresholdSetVersion,
		PreMaxPositionWeight:  record.PreMaxPositionWeight,
		PostMaxPositionWeight: config.MaxPositionWeight,
		MissingInputs:         append([]string(nil), record.MissingInputs...),
		TriggeredBy:           record.TriggeredBy,
		RecordedAt:            at,
	}

	stored, created := h.store.PutIfAbsent(key, decision)
	if !created {
		// 并发首写竞争：另一个请求已落同一交易日的决策，返回它（不覆盖）。
		stored.Replayed = true
		c.JSON(http.StatusOK, stored)
		return
	}

	// 审计事实写结构化日志（运维面可见）；持久审计在 orchestration 的
	// run.run_evidence（kind=premarket_job），本端点在响应里原样带回。
	h.logger.Info().
		Str("job_kind", jobKind).Str("trading_day", tradingDay).
		Str("posture", record.Posture).Bool("applied", record.Applied).
		Float64("cap_multiplier", record.CapMultiplier).
		Float64("pre_max_position_weight", record.PreMaxPositionWeight).
		Float64("post_max_position_weight", config.MaxPositionWeight).
		Str("threshold_set_version", record.ThresholdSetVersion).
		Str("triggered_by", record.TriggeredBy).
		Strs("missing_inputs", record.MissingInputs).
		Time("at", at).
		Msg("overnight degrade decision recorded (E-V32-3)")
	c.JSON(http.StatusOK, stored)
}

// overnightDecisionKey 是 (job_kind, trading_day) 的幂等键。
func overnightDecisionKey(jobKind, tradingDay string) string {
	return "overnight-degrade:" + jobKind + ":" + tradingDay
}

// quote 把字符串渲染成带引号的可读形式（错误信息用）。
func quote(s string) string {
	return "\"" + s + "\""
}
