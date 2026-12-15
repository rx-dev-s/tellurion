package main

// handlers_manual_order_risk_params.go —— 两个手工单风险参数的可编辑配置面（ADR-055）。
//
// 端点：
//   - GET /api/risk/manual-order-params：逐参数返回「生效值 + 来源 + 运行时覆盖 +
//     治理面登记值 + 种子默认值 + 是否适用」，并带最近审计；
//   - PUT /api/risk/manual-order-params：admin 写入（事务内串行 + 留审计），成功后
//     按 ADR-055 §5 的时机热换出到 `risk.OrderChain`。
//
// 失败语义（不许「看起来成功」）：
//   - 存储未装配 / 不可读 ⇒ 503（读不到不等于种子值生效）；
//   - 值非法 / 未知键 ⇒ 400，不落库；
//   - 门未接线（换手缺账本/日历/账户、流动性缺 ADT 取数口）⇒ 409，不存一个永不
//     生效的数（死旋钮，ODR-079 F5）；
//   - 期望值过期 ⇒ 409 stale_value，带上当前值，不覆盖别人的写入。

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
)

// manualOrderRiskParamsRoute 的路径（openapi / 路由策略 / ui 同值）。
const manualOrderRiskParamsPath = "/api/risk/manual-order-params"

// riskParamStore 是本端点的存储端口（*storage.PostgresStore 满足；测试用假实现）。
type riskParamStore interface {
	LatestRiskParamChanges(ctx context.Context) (map[string]storage.RiskParamChange, error)
	ListRiskParamChanges(ctx context.Context, limit int) ([]storage.RiskParamChange, error)
	ApplyRiskParamChanges(ctx context.Context, writes []storage.RiskParamWrite) ([]storage.RiskParamChange, error)
}

// riskParamRange 是值的允许区间（前端本地校验与后端同口径）。
type riskParamRange struct {
	MinExclusive float64 `json:"min_exclusive"`
	MaxInclusive float64 `json:"max_inclusive"`
}

// riskParamView 是单个参数的读面。
//
// 五个值字段必须各自独立：`effective_value` 是**当前真正生效**的那个，
// `stored_value` 是运行时覆盖（可能因治理面优先而不生效），`governance_value`
// 是治理面登记值，`seed_value` 是 yaml/env 种子。缺键一律 nil（= 未登记），
// 不渲染成 0 或默认值。
type riskParamView struct {
	Key              string         `json:"key"`
	EffectiveValue   *float64       `json:"effective_value"`
	EffectiveSource  string         `json:"effective_source"`
	StoredValue      *float64       `json:"stored_value"`
	GovernanceValue  *float64       `json:"governance_value"`
	SeedValue        *float64       `json:"seed_value"`
	Applicable       bool           `json:"applicable"`
	ApplicableReason string         `json:"applicable_reason,omitempty"`
	Range            riskParamRange `json:"range"`
	EffectiveHint    string         `json:"effective_hint"`
}

// riskParamAuditEntry 是审计展示行（与库表同源，不另算）。
type riskParamAuditEntry struct {
	ID        int64    `json:"id"`
	Key       string   `json:"key"`
	OldValue  *float64 `json:"old_value"`
	NewValue  float64  `json:"new_value"`
	Source    string   `json:"source"`
	Actor     string   `json:"actor"`
	Reason    string   `json:"reason"`
	RequestID string   `json:"request_id"`
	CreatedAt string   `json:"created_at"`
}

// manualOrderRiskParamsSnapshot 是 GET / PUT 的响应体。
type manualOrderRiskParamsSnapshot struct {
	Params  []riskParamView       `json:"params"`
	History []riskParamAuditEntry `json:"history"`
}

// manualOrderRiskParamsHandler 是端点实现。
type manualOrderRiskParamsHandler struct {
	store         riskParamStore
	chain         *risk.OrderChain
	seeds         manualOrderRiskParams
	governanceCap float64
	authSvc       *auth.Service
	logger        zerolog.Logger
}

// newManualOrderRiskParamsHandler 构造 handler。
//
// `chain` 为 nil（最小装配）时端点仍注册，但 PUT 一律 503 —— 改值却没有执行面
// 等于把「可改但引擎不读」再演一遍。
func newManualOrderRiskParamsHandler(
	store riskParamStore,
	chain *risk.OrderChain,
	seeds manualOrderRiskParams,
	governanceCap float64,
	authSvc *auth.Service,
	logger zerolog.Logger,
) *manualOrderRiskParamsHandler {
	return &manualOrderRiskParamsHandler{
		store:         store,
		chain:         chain,
		seeds:         seeds,
		governanceCap: governanceCap,
		authSvc:       authSvc,
		logger:        logger.With().Str("component", "manual_order_risk_params").Logger(),
	}
}

// RegisterRoutes 注册 GET（已认证即可）与 PUT（admin 双闸）。
func (h *manualOrderRiskParamsHandler) RegisterRoutes(router *gin.Engine) {
	router.GET(manualOrderRiskParamsPath, h.get)
	handlers := []gin.HandlerFunc{h.update}
	if h.authSvc != nil {
		// handler 闸与 authz 策略档（Admin）双闸，与执行面同款。
		handlers = append([]gin.HandlerFunc{h.authSvc.RequireRole(auth.RoleAdmin)}, handlers...)
	}
	router.PUT(manualOrderRiskParamsPath, handlers...)
}

// get 返回生效值、来源、覆盖与最近审计。
func (h *manualOrderRiskParamsHandler) get(c *gin.Context) {
	snapshot, err := h.snapshot(c.Request.Context())
	if err != nil {
		h.failStore(c, err)
		return
	}
	c.JSON(http.StatusOK, snapshot)
}

// manualOrderRiskParamsUpdate 是 PUT 的请求体。
//
// `changes` 里每项可带 `expected_value`：与库内最新值不一致即 409（乐观并发）。
// `source` 只接受 api / rollback（回滚 = 用旧值再写一行，不删历史）。
type manualOrderRiskParamsUpdate struct {
	Changes []manualOrderRiskParamChange `json:"changes"`
	Reason  string                       `json:"reason"`
	Source  string                       `json:"source"`
}

type manualOrderRiskParamChange struct {
	Key           string   `json:"key"`
	Value         *float64 `json:"value"`
	ExpectedValue *float64 `json:"expected_value,omitempty"`
}

// update 写入参数并热换出。
func (h *manualOrderRiskParamsHandler) update(c *gin.Context) {
	if h.store == nil || h.chain == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "unwired",
			"hint":  "本部署未装配风险参数存储或闸门链 —— 改值没有执行面，拒绝假装成功",
		})
		return
	}
	var req manualOrderRiskParamsUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid_params", "message": "请求体不是合法 JSON：" + err.Error(),
		})
		return
	}
	if len(req.Changes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid_params", "message": "changes 不能为空（没有要写的参数）",
		})
		return
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "api"
	}
	if source != "api" && source != "rollback" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid_params", "message": "source 只接受 api / rollback，得到 " + source,
		})
		return
	}

	seen := map[string]bool{}
	writes := make([]storage.RiskParamWrite, 0, len(req.Changes))
	for _, change := range req.Changes {
		key := strings.TrimSpace(change.Key)
		if seen[key] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid_params", "message": "同一个键在一次请求里出现了两次：" + key,
			})
			return
		}
		seen[key] = true
		if !isKnownRiskParamKey(key) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "unknown_param", "message": "未知参数键：" + key,
			})
			return
		}
		if change.Value == nil || !validRiskParamValue(*change.Value) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid_value",
				"message": "参数 " + key + " 必须是 (0,1] 内的有限值，得到 " +
					formatRiskParamValue(change.Value),
			})
			return
		}
		// 门未接线 ⇒ 409：存一个永不生效的数就是死旋钮。
		if gate, ok := riskParamGate(key); ok && !h.chain.GateWired(gate) {
			c.JSON(http.StatusConflict, gin.H{
				"error":   "gate_not_applicable",
				"key":     key,
				"message": riskParamInapplicableReason(key),
			})
			return
		}
		writes = append(writes, storage.RiskParamWrite{
			ParamKey:      key,
			NewValue:      *change.Value,
			Source:        source,
			Actor:         actorOf(c),
			Reason:        strings.TrimSpace(req.Reason),
			RequestID:     c.GetHeader("X-Request-ID"),
			ExpectedValue: change.ExpectedValue,
		})
	}

	written, err := h.store.ApplyRiskParamChanges(c.Request.Context(), writes)
	switch {
	case errors.Is(err, storage.ErrRiskParamStale):
		// 带上当前值，让调用方决定是否重试（不覆盖别人的写入）。
		snapshot, snapErr := h.snapshot(c.Request.Context())
		body := gin.H{"error": "stale_value", "message": err.Error()}
		if snapErr == nil {
			body["current"] = snapshot.Params
		}
		c.JSON(http.StatusConflict, body)
		return
	case errors.Is(err, storage.ErrRiskParamInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_value", "message": err.Error()})
		return
	case err != nil:
		h.failStore(c, err)
		return
	}

	// 热换出：以库内最新状态为准（不是以本次请求为准 —— 并发写时本次请求可能
	// 只赢了一部分，内存必须与库一致）。
	snapshot, err := h.reload(c.Request.Context())
	if err != nil {
		h.logger.Error().Err(err).Interface("written", written).
			Msg("risk params persisted but hot swap failed — 已落库未生效，需重启")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "hot_swap_failed",
			"message": "参数已落库但热换出失败：读回最新值出错，需重启本服务",
		})
		return
	}
	h.logger.Info().
		Str("source", source).
		Str("actor", actorOf(c)).
		Int("changes", len(written)).
		Msg("manual-order risk params updated (ADR-055)")
	c.JSON(http.StatusOK, snapshot)
}

// snapshot 读库并折成读面（含最近审计）。
func (h *manualOrderRiskParamsHandler) snapshot(ctx context.Context) (manualOrderRiskParamsSnapshot, error) {
	if h.store == nil {
		return manualOrderRiskParamsSnapshot{}, errRiskParamsUnwired
	}
	latest, err := h.store.LatestRiskParamChanges(ctx)
	if err != nil {
		return manualOrderRiskParamsSnapshot{}, err
	}
	history, err := h.store.ListRiskParamChanges(ctx, 10)
	if err != nil {
		return manualOrderRiskParamsSnapshot{}, err
	}
	views := []riskParamView{
		h.paramView(storage.RiskParamKeyTurnoverDailyFraction, latest),
		h.paramView(storage.RiskParamKeyLiquidityParticipationCap, latest),
	}
	entries := make([]riskParamAuditEntry, 0, len(history))
	for _, change := range history {
		entries = append(entries, riskParamAuditEntry{
			ID: change.ID, Key: change.ParamKey, OldValue: change.OldValue,
			NewValue: change.NewValue, Source: change.Source, Actor: change.Actor,
			Reason: change.Reason, RequestID: change.RequestID,
			CreatedAt: change.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	return manualOrderRiskParamsSnapshot{Params: views, History: entries}, nil
}

// reload 读库 → 热换出 → 返回快照（写路径的唯一后置动作）。
func (h *manualOrderRiskParamsHandler) reload(ctx context.Context) (manualOrderRiskParamsSnapshot, error) {
	if h.store == nil {
		return manualOrderRiskParamsSnapshot{}, errRiskParamsUnwired
	}
	latest, err := h.store.LatestRiskParamChanges(ctx)
	if err != nil {
		return manualOrderRiskParamsSnapshot{}, err
	}
	effective := h.effectiveParams(latest)
	if err := h.chain.ApplyManualOrderRiskParams(effective); err != nil {
		return manualOrderRiskParamsSnapshot{}, err
	}
	return h.snapshot(ctx)
}

// effectiveParams 按 ADR-055 D2 的优先级折出生效值：
// 治理面（仅参与率）> 库覆盖 > yaml/env 种子 > 未登记（0）。
func (h *manualOrderRiskParamsHandler) effectiveParams(latest map[string]storage.RiskParamChange) risk.ManualOrderRiskParams {
	return effectiveManualOrderRiskParams(h.seeds, h.governanceCap, latest)
}

// paramView 折出单个参数的读面。
func (h *manualOrderRiskParamsHandler) paramView(key string, latest map[string]storage.RiskParamChange) riskParamView {
	stored := storedRiskParamValue(latest, key)
	seed := h.seedValue(key)
	view := riskParamView{
		Key:           key,
		StoredValue:   stored,
		SeedValue:     seed,
		Range:         riskParamRange{MinExclusive: 0, MaxInclusive: 1},
		EffectiveHint: riskParamEffectiveHint(key),
		Applicable:    true,
	}
	if key == storage.RiskParamKeyLiquidityParticipationCap {
		if h.governanceCap > 0 {
			value := h.governanceCap
			view.GovernanceValue = &value
		}
	}
	// 与 effectiveParams 同源（读面与执行面不得各算一份）。
	effective := h.effectiveParams(latest)
	switch key {
	case storage.RiskParamKeyTurnoverDailyFraction:
		view.EffectiveValue = floatPtrUnlessZero(effective.DailyFraction)
		// 换手比例没有治理面来源（治理面只管参与率），只有三层。
		switch {
		case stored != nil:
			view.EffectiveSource = "runtime_override"
		case seed != nil:
			view.EffectiveSource = "config_seed"
		default:
			view.EffectiveSource = "not_registered"
		}
	case storage.RiskParamKeyLiquidityParticipationCap:
		view.EffectiveValue = floatPtrUnlessZero(effective.ParticipationCap)
		switch {
		case view.GovernanceValue != nil:
			view.EffectiveSource = "governance"
		case stored != nil:
			view.EffectiveSource = "runtime_override"
		case seed != nil:
			view.EffectiveSource = "config_seed"
		default:
			view.EffectiveSource = "not_registered"
		}
	}
	// 适用集是启动期部署事实：门没接线（或链没装配）⇒ 该行只读，写入会被 409。
	if gate, ok := riskParamGate(key); ok {
		switch {
		case h.chain == nil:
			view.Applicable = false
			view.ApplicableReason = "闸门链未装配（无执行面）—— 本部署写入不会生效"
		case !h.chain.GateWired(gate):
			view.Applicable = false
			view.ApplicableReason = riskParamInapplicableReason(key)
		}
	}
	return view
}

// seedValue 返回该键在 yaml/env 的种子值（0 = 未配置 ⇒ nil）。
func (h *manualOrderRiskParamsHandler) seedValue(key string) *float64 {
	switch key {
	case storage.RiskParamKeyTurnoverDailyFraction:
		return floatPtrUnlessZero(h.seeds.DailyFraction)
	case storage.RiskParamKeyLiquidityParticipationCap:
		return floatPtrUnlessZero(h.seeds.ParticipationCap)
	}
	return nil
}

// failStore 把存储故障折成 503（读不到不等于「种子值生效」）。
func (h *manualOrderRiskParamsHandler) failStore(c *gin.Context, err error) {
	status := http.StatusServiceUnavailable
	code := "storage_unavailable"
	if errors.Is(err, errRiskParamsUnwired) {
		code = "unwired"
	}
	h.logger.Error().Err(err).Str("code", code).Msg("manual-order risk params storage failure")
	c.JSON(status, gin.H{"error": code, "message": err.Error()})
}

var errRiskParamsUnwired = errors.New("manual-order risk params storage is not wired")

// effectiveManualOrderRiskParams 按 ADR-055 D2 折出两个参数的生效值。
//
// 优先级：治理面（仅参与率）> 库覆盖 > yaml/env 种子 > 未登记（0）。
// 启动装配与写后热换出共用本函数 —— 两者若有第二份规则，就会在重启前后给出
// 两个不同的生效值。
func effectiveManualOrderRiskParams(
	seeds manualOrderRiskParams,
	governanceCap float64,
	latest map[string]storage.RiskParamChange,
) risk.ManualOrderRiskParams {
	params := risk.ManualOrderRiskParams{DailyFraction: seeds.DailyFraction, ParticipationCap: seeds.ParticipationCap}
	if override := storedRiskParamValue(latest, storage.RiskParamKeyTurnoverDailyFraction); override != nil {
		params.DailyFraction = *override
	}
	// 治理面优先：已登记时运行期覆盖不生效（ADR-055 D2 / ADR-046 补篇 §12.5）。
	if governanceCap > 0 {
		params.ParticipationCap = governanceCap
	} else if override := storedRiskParamValue(latest, storage.RiskParamKeyLiquidityParticipationCap); override != nil {
		params.ParticipationCap = *override
	}
	return params
}

// storedRiskParamValue 返回某键的运行时覆盖（没有 = nil）。
func storedRiskParamValue(latest map[string]storage.RiskParamChange, key string) *float64 {
	change, ok := latest[key]
	if !ok {
		return nil
	}
	value := change.NewValue
	return &value
}

func isKnownRiskParamKey(key string) bool {
	_, ok := riskParamGate(key)
	return ok
}

// riskParamGate 把参数键映射到它控制的那道门。
func riskParamGate(key string) (risk.Gate, bool) {
	switch key {
	case storage.RiskParamKeyTurnoverDailyFraction:
		return risk.GateTurnover, true
	case storage.RiskParamKeyLiquidityParticipationCap:
		return risk.GateLiquidity, true
	}
	return "", false
}

func riskParamInapplicableReason(key string) string {
	switch key {
	case storage.RiskParamKeyTurnoverDailyFraction:
		return "换手门未接线（缺换手账本 / 交易日历 / 账户身份）—— 本部署写入不会生效，拒绝保存死旋钮"
	case storage.RiskParamKeyLiquidityParticipationCap:
		return "流动性门未接线（缺 ADT 取数口或参与率未登记）—— 本部署写入不会生效，拒绝保存死旋钮"
	}
	return "该参数对应的门未接线"
}

func riskParamEffectiveHint(key string) string {
	switch key {
	case storage.RiskParamKeyTurnoverDailyFraction:
		return "当日换手账未开账则立即生效；已开账则自下一交易日起生效（当日账已冻结权益与口径）"
	case storage.RiskParamKeyLiquidityParticipationCap:
		return "即时生效（下一次下单裁决即使用新值）；治理面 parameter_bounds.participation_cap 已登记时以治理面为准"
	}
	return ""
}

// floatPtrUnlessZero 把 0（= 未登记）折成 nil（JSON 里不出现该键）。
func floatPtrUnlessZero(v float64) *float64 {
	if v == 0 {
		return nil
	}
	value := v
	return &value
}

func validRiskParamValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 && v <= 1
}

func formatRiskParamValue(v *float64) string {
	if v == nil {
		return "缺失"
	}
	return strconv.FormatFloat(*v, 'g', -1, 64)
}

// actorOf 返回审计用的 who（subject:role）。鉴权关闭的 open-access 形态下
// 明确写 anonymous-open-access —— 不编一个用户名。
func actorOf(c *gin.Context) string {
	username, _ := c.Get(auth.CtxUsername)
	role, roleOK := auth.RoleFromContext(c)
	name, nameOK := username.(string)
	if nameOK && name != "" {
		if roleOK {
			return name + ":" + string(role)
		}
		return name
	}
	if roleOK {
		return "role:" + string(role)
	}
	return "anonymous-open-access"
}
