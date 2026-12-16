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
//   - 幂等键：`(job_kind, trading_day)`。同一交易日的决策**首次成功即锁定**
//     （`quant.overnight_degrade_decisions` 首写赢），重复调用返回既有决策
//     （`replayed=true`），不重算、不覆盖。
//   - 失败语义：判不了如实失败（缺阈值集 / 缺 triggered_by / 日历非法 ⇒ 4xx）；
//     持久化或应用失败 ⇒ 5xx + `applied=false`（**保留旧限额**，绝不「没生效却报成功」）；
//     端点默认关闭（`governance.overnight_degrade.enabled=false`），未启用 ⇒ 503。
//
// ─── 审计落点（为什么不在 core 落第二本账）────────────────────────────
// 盘前作业是 orchestration 的 job：它拥有 `run.run_evidence` 与作业生命周期。
// 本端点把审计事实（`OvernightDegradeRecord`）原样放进响应，由 orchestration
// 落 `run.run_evidence`（`kind=premarket_job`）——**一行作业一条证据**。core
// 侧的 `quant.overnight_degrade_decisions` 只回答「今天有没有既定决策」，是
// 跨重启 / 多副本的读模型，不是审计账本。
//
// ─── 决策落到执行期限额（A 路线，2026-12-16）─────────────────────────
// 首次持久化成功后，把决策投影成 `risk.OvernightLimit` 并 apply 到同步裁决闸门
// （`StandardRiskEngine` 的买单权重闸门）；启动期由 `restoreOvernightLimit`
// 读回当日决策再 apply。覆盖层与快照热刷新互不覆盖（见 pkg/risk/overnight_limits.go）。

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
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

// overnightDecisionStore 是决策的持久化门（生产 = `quant.overnight_degrade_decisions`）。
//
// 它**不是**审计账本：审计账本在 orchestration 的 `run.run_evidence`。这里只回答
// 「这个 (job_kind, trading_day) 当日是否已经出过决策」，且跨重启 / 多副本唯一。
type overnightDecisionStore interface {
	Get(ctx context.Context, jobKind, tradingDay string) (overnightDegradeDecision, bool, error)
	// PutIfAbsent 首写赢：已有决策时返回既有行且 created=false（不覆盖）。
	PutIfAbsent(ctx context.Context, d overnightDegradeDecision) (overnightDegradeDecision, bool, error)
}

// overnightLimitApplier 是决策落到执行期限额的唯一出口（生产 = `*risk.StandardRiskEngine`）。
type overnightLimitApplier interface {
	ApplyOvernightLimit(risk.OvernightLimit) error
	EffectiveLimits(time.Time) risk.EffectiveRiskLimits
}

// memoryOvernightDecisionStore 是单测 / 最小装配的去重门（生产用 PG 实现）。
//
// 它保留在包里只为测试可注入失败；生产装配在无 store 时**不**回落到内存
// （见 handler 的 `overnight_degrade_store_unwired` 分支）。
type memoryOvernightDecisionStore struct {
	mu   sync.Mutex
	rows map[string]overnightDegradeDecision
	// getErr / putErr 非 nil 时对应操作返回它（测试失败语义用，生产不设置）。
	getErr error
	putErr error
}

func newMemoryOvernightDecisionStore() *memoryOvernightDecisionStore {
	return &memoryOvernightDecisionStore{rows: make(map[string]overnightDegradeDecision)}
}

func (s *memoryOvernightDecisionStore) Get(_ context.Context, jobKind, tradingDay string) (overnightDegradeDecision, bool, error) {
	if s.getErr != nil {
		return overnightDegradeDecision{}, false, s.getErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.rows[overnightDecisionKey(jobKind, tradingDay)]
	return d, ok, nil
}

func (s *memoryOvernightDecisionStore) PutIfAbsent(_ context.Context, d overnightDegradeDecision) (overnightDegradeDecision, bool, error) {
	if s.putErr != nil {
		return overnightDegradeDecision{}, false, s.putErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := overnightDecisionKey(d.JobKind, d.TradingDay)
	if existing, ok := s.rows[key]; ok {
		return existing, false, nil
	}
	s.rows[key] = d
	return d, true, nil
}

// postgresOvernightDecisionStore 是 `quant.overnight_degrade_decisions` 的适配层。
//
// nil 接收者安全：store 未装配时 Get/PutIfAbsent 返回明确错误（调用方据此 503），
// 不会静默退化成内存表。
type postgresOvernightDecisionStore struct {
	store *storage.PostgresStore
}

func (s *postgresOvernightDecisionStore) Get(ctx context.Context, jobKind, tradingDay string) (overnightDegradeDecision, bool, error) {
	if s == nil || s.store == nil {
		return overnightDegradeDecision{}, false, fmt.Errorf("overnight decision store is not wired")
	}
	row, err := s.store.LoadOvernightDecision(ctx, jobKind, tradingDay)
	if err != nil {
		return overnightDegradeDecision{}, false, err
	}
	if row == nil {
		return overnightDegradeDecision{}, false, nil
	}
	return decisionFromStorage(*row), true, nil
}

func (s *postgresOvernightDecisionStore) PutIfAbsent(ctx context.Context, d overnightDegradeDecision) (overnightDegradeDecision, bool, error) {
	if s == nil || s.store == nil {
		return overnightDegradeDecision{}, false, fmt.Errorf("overnight decision store is not wired")
	}
	row, created, err := s.store.InsertOvernightDecision(ctx, storageOvernightDecision(d))
	if err != nil {
		return overnightDegradeDecision{}, false, err
	}
	return decisionFromStorage(row), created, nil
}

// storageOvernightDecision 把端点决策映射成库行。
func storageOvernightDecision(d overnightDegradeDecision) storage.OvernightDecision {
	return storage.OvernightDecision{
		JobKind:               d.JobKind,
		TradingDay:            d.TradingDay,
		Posture:               d.Posture,
		CapMultiplier:         d.CapMultiplier,
		ThresholdSetVersion:   d.ThresholdSetVersion,
		PreMaxPositionWeight:  d.PreMaxPositionWeight,
		PostMaxPositionWeight: d.PostMaxPositionWeight,
		MissingInputs:         append([]string(nil), d.MissingInputs...),
		TriggeredBy:           d.TriggeredBy,
		RecordedAt:            d.RecordedAt,
	}
}

// decisionFromStorage 把库行映射回端点决策。
func decisionFromStorage(row storage.OvernightDecision) overnightDegradeDecision {
	return overnightDegradeDecision{
		JobKind:               row.JobKind,
		TradingDay:            row.TradingDay,
		IdempotencyKey:        overnightDecisionKey(row.JobKind, row.TradingDay),
		Applied:               row.Posture != storage.OvernightPostureNone,
		Posture:               row.Posture,
		CapMultiplier:         row.CapMultiplier,
		ThresholdSetVersion:   row.ThresholdSetVersion,
		PreMaxPositionWeight:  row.PreMaxPositionWeight,
		PostMaxPositionWeight: row.PostMaxPositionWeight,
		MissingInputs:         append([]string(nil), row.MissingInputs...),
		TriggeredBy:           row.TriggeredBy,
		RecordedAt:            row.RecordedAt,
	}
}

// OvernightDegradeHandler 是盘前隔夜降级端点。
type OvernightDegradeHandler struct {
	policy  risk.Policy
	authSvc *auth.Service
	store   overnightDecisionStore
	applier overnightLimitApplier
	enabled bool
	logger  zerolog.Logger
	now     func() time.Time
}

// NewOvernightDegradeHandler 构造 handler。
//
// `enabled=false`（默认）时端点仍注册，但请求一律 503 `overnight_degrade_disabled`
// ——把「没启用」与「服了但判不了」分开，绝不用 200 假装跑过。
func NewOvernightDegradeHandler(policy risk.Policy, authSvc *auth.Service, store overnightDecisionStore, applier overnightLimitApplier, enabled bool, logger zerolog.Logger) *OvernightDegradeHandler {
	return &OvernightDegradeHandler{
		policy:  policy,
		authSvc: authSvc,
		store:   store,
		applier: applier,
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
			"error":   "overnight_degrade_disabled",
			"applied": false,
			"hint":    "本部署未启用盘前隔夜降级入口（governance.overnight_degrade.enabled=false）",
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
				"error":   "service_only_endpoint",
				"applied": false,
				"role":    string(role),
				"hint":    "该端点只接受 service 角色令牌（盘前作业的服务身份）",
				"route":   overnightDegradeRoute,
			})
			return
		}
	}

	if h.store == nil {
		// 没有决策表就没有跨重启 / 多副本的单一口径。绝不退回进程内存冒充持久化。
		h.logger.Error().Msg("overnight degrade decision store is not wired — refusing to record a decision")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "overnight_degrade_store_unwired",
			"applied": false,
			"hint":    "本部署未装配 quant.overnight_degrade_decisions —— 决策无法跨重启 / 多副本定稿，不降级也不报成功",
		})
		return
	}

	var req overnightDegradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_params", "applied": false, "message": "请求体不是合法 JSON：" + err.Error()})
		return
	}

	jobKind := strings.TrimSpace(req.JobKind)
	if jobKind != preopenJobKind {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_params",
			"applied": false,
			"message": "job_kind 只接受 \"" + preopenJobKind + "\"，得到 " + quote(jobKind),
		})
		return
	}
	tradingDay := strings.TrimSpace(req.TradingDay)
	if _, err := time.Parse("2006-01-02", tradingDay); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_params",
			"applied": false,
			"message": "trading_day 必须是 YYYY-MM-DD 的合法日期，得到 " + quote(tradingDay),
		})
		return
	}

	// 幂等重放：同一交易日首次成功即锁定，后续调用返回既有决策、不重算。
	// 这一步在计算之前，正是「失败保留旧态」的核心：即便此刻环境已判不了
	// （例如快照不再带 overnight 族），已记录的决策也不会被覆盖或丢弃。
	existing, found, err := h.store.Get(c.Request.Context(), jobKind, tradingDay)
	if err != nil {
		// 读不到既有决策 ⇒ 既不能判「今天有没有」，也不能安全地新写一条（可能双写）。
		h.logger.Error().Err(err).
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Msg("overnight degrade decision unreadable — failing loudly (no new decision, no silent fallback)")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "overnight_degrade_store_unreadable",
			"applied": false,
			"message": err.Error(),
		})
		return
	}
	if found {
		existing.Replayed = true
		if applyErr := h.applyDecision(existing); applyErr != nil {
			h.logger.Error().Err(applyErr).
				Str("job_kind", jobKind).Str("trading_day", tradingDay).
				Msg("overnight degrade decision replay could not be applied — keeping previous limits")
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "overnight_limit_apply_failed",
				"applied": false,
				"message": applyErr.Error(),
			})
			return
		}
		h.logger.Info().
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Str("posture", existing.Posture).Bool("applied", existing.Applied).
			Msg("overnight degrade decision replayed (idempotent; existing decision retained and re-applied)")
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
			"applied": false,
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
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "overnight_degrade_not_judgeable", "applied": false, "message": err.Error()})
		return
	}

	decision := overnightDegradeDecision{
		JobKind:               jobKind,
		TradingDay:            tradingDay,
		IdempotencyKey:        overnightDecisionKey(jobKind, tradingDay),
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

	stored, created, err := h.store.PutIfAbsent(c.Request.Context(), decision)
	if err != nil {
		// 持久化失败 ⇒ 保留旧限额、不报成功。没有落库的决策不能在进程里偷偷生效
		// （重启后会消失，等于两套口径）。
		h.logger.Error().Err(err).
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Msg("overnight degrade decision could not be persisted — keeping previous limits (not applied)")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "overnight_degrade_store_unwritable",
			"applied": false,
			"message": err.Error(),
		})
		return
	}
	if !created {
		// 并发首写竞争：另一个请求已落同一交易日的决策，返回它（不覆盖）。
		stored.Replayed = true
	}
	if applyErr := h.applyDecision(stored); applyErr != nil {
		// 已落库但未生效：响亮失败并说明「重启会重新 apply」。
		h.logger.Error().Err(applyErr).
			Str("job_kind", jobKind).Str("trading_day", tradingDay).
			Bool("persisted", true).
			Msg("overnight degrade decision persisted but could not be applied — keeping previous limits")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "overnight_limit_apply_failed",
			"applied":   false,
			"persisted": true,
			"message":   applyErr.Error(),
			"hint":      "决策已落库（首写赢），但本次未能作用到执行期限额；重启会从库读回并重新 apply",
		})
		return
	}

	// 审计事实写结构化日志（运维面可见）；持久审计在 orchestration 的
	// run.run_evidence（kind=premarket_job），本端点在响应里原样带回。
	log := h.logger.Info().
		Str("job_kind", jobKind).Str("trading_day", tradingDay).
		Str("posture", record.Posture).Bool("applied", record.Applied).
		Float64("cap_multiplier", record.CapMultiplier).
		Float64("pre_max_position_weight", record.PreMaxPositionWeight).
		Float64("post_max_position_weight", config.MaxPositionWeight).
		Str("threshold_set_version", record.ThresholdSetVersion).
		Str("triggered_by", record.TriggeredBy).
		Strs("missing_inputs", record.MissingInputs).
		Time("at", at)
	if h.applier != nil {
		effective := h.applier.EffectiveLimits(at)
		log = log.
			Str("base_risk_rules_hash", effective.BaseRiskRulesHash).
			Float64("base_max_position_weight", effective.BaseMaxPositionWeight).
			Float64("effective_max_position_weight", effective.EffectiveMaxPositionWeight).
			Bool("overnight_active", effective.OvernightActive).
			Str("overnight_posture", effective.OvernightPosture)
	}
	log.Msg("overnight degrade decision recorded (E-V32-3)")
	c.JSON(http.StatusOK, stored)
}

// applyDecision 把已有决策投影成运行期覆盖层并换出（幂等：base × multiplier）。
//
// posture=none（数据齐备）不产生覆盖层：那天没有降级，快照值就是生效值。
func (h *OvernightDegradeHandler) applyDecision(d overnightDegradeDecision) error {
	if d.Posture == storage.OvernightPostureNone {
		return nil
	}
	if h.applier == nil {
		return fmt.Errorf("overnight limit applier is not wired（同步裁决闸门未装配，决策无法作用到执行期限额）")
	}
	limit, err := overnightLimitFromDecision(d)
	if err != nil {
		return err
	}
	return h.applier.ApplyOvernightLimit(limit)
}

// overnightLimitFromDecision 把决策投影成 risk.OvernightLimit（字段一一对应）。
func overnightLimitFromDecision(d overnightDegradeDecision) (risk.OvernightLimit, error) {
	limit := risk.OvernightLimit{
		JobKind:             d.JobKind,
		TradingDay:          d.TradingDay,
		Posture:             d.Posture,
		CapMultiplier:       d.CapMultiplier,
		ThresholdSetVersion: d.ThresholdSetVersion,
		TriggeredBy:         d.TriggeredBy,
		RecordedAt:          d.RecordedAt,
	}
	if err := limit.Validate(); err != nil {
		return risk.OvernightLimit{}, err
	}
	return limit, nil
}

// restoreOvernightLimit 是启动期的「LoadToday + apply」。
//
// 语义（CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS ③.1）：
//   - 读不到「今天有没有决策」⇒ 返回 error（调用方拒绝启动：读不到不等于无决策，
//     静默回落到不降级会扩大敞口）；
//   - 有决策 ⇒ 校验后 apply；应用失败同样返回 error（不留「库里有、执行期没有」）；
//   - 没有决策 ⇒ 不收紧，并点名「今天没有既定决策」（不把读不到当数据齐备）；
//   - 昨天的决策不 apply（跨日恢复：回到快照值）。
func restoreOvernightLimit(
	ctx context.Context,
	store overnightDecisionStore,
	applier overnightLimitApplier,
	now time.Time,
	logger zerolog.Logger,
) error {
	if store == nil {
		// 调用方只在存储可用时调用；走到这里说明装配顺序错了。
		return fmt.Errorf("overnight decision store is not wired")
	}
	tradingDay := risk.TradingDayOf(now)
	d, found, err := store.Get(ctx, preopenJobKind, tradingDay)
	if err != nil {
		return fmt.Errorf("读取当日隔夜降级决策失败（%s）：%w", tradingDay, err)
	}
	if !found {
		logger.Info().
			Str("trading_day", tradingDay).
			Str("overnight_limit", "no_decision").
			Msg("no preopen overnight degrade decision for today — limits stay at the snapshot base (not tightened)")
		return nil
	}
	if d.Posture == storage.OvernightPostureNone {
		logger.Info().
			Str("trading_day", tradingDay).
			Str("overnight_limit", "none").
			Msg("preopen decision says data is complete (posture=none) — limits stay at the snapshot base")
		return nil
	}
	if applier == nil {
		return fmt.Errorf("当日隔夜降级决策（%s, posture=%s）存在但同步裁决闸门未装配 —— 决策无法生效", tradingDay, d.Posture)
	}
	limit, err := overnightLimitFromDecision(d)
	if err != nil {
		return fmt.Errorf("当日隔夜降级决策不可解析（%s）：%w", tradingDay, err)
	}
	if err := applier.ApplyOvernightLimit(limit); err != nil {
		return fmt.Errorf("当日隔夜降级决策应用失败（%s）：%w", tradingDay, err)
	}
	effective := applier.EffectiveLimits(now)
	logger.Info().
		Str("trading_day", tradingDay).
		Str("overnight_limit", "applied").
		Str("posture", limit.Posture).
		Float64("cap_multiplier", limit.CapMultiplier).
		Str("threshold_set_version", limit.ThresholdSetVersion).
		Str("triggered_by", limit.TriggeredBy).
		Str("base_risk_rules_hash", effective.BaseRiskRulesHash).
		Float64("base_max_position_weight", effective.BaseMaxPositionWeight).
		Float64("effective_max_position_weight", effective.EffectiveMaxPositionWeight).
		Msg("preopen overnight degrade decision restored from quant.overnight_degrade_decisions and applied")
	return nil
}

// overnightDecisionKey 是 (job_kind, trading_day) 的幂等键。
func overnightDecisionKey(jobKind, tradingDay string) string {
	return "overnight-degrade:" + jobKind + ":" + tradingDay
}

// quote 把字符串渲染成带引号的可读形式（错误信息用）。
func quote(s string) string {
	return "\"" + s + "\""
}
