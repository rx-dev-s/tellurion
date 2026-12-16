package main

// E-V32-3（core 腿）判据：盘前隔夜缺数据降级的 service-only 应用入口。
//
// 覆盖六类：
//   - 鉴权：默认关闭 503；service-only（非 service 403，service / open-access 放行）；
//   - 幂等：同一 (job_kind, trading_day) 首次成功即锁定，重复调用 replayed=true 不重算；
//   - 失败保留旧态：判不了（快照无 overnight 族 / 缺 triggered_by）时不覆盖既有决策；
//   - 决策落执行期（CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）：首次持久化成功后
//     apply 到闸门、重放再 apply（幂等）；持久化/应用失败 ⇒ 5xx + applied=false 且不动旧限额；
//   - 启动恢复：LoadToday 后 apply、昨天的决策不 apply、读失败拒绝启动；
//   - 审计：响应带回完整降级事实（触发者 / 缺失项 / posture / 乘数 / 降前降后权重 /
//     阈值集版本 / 时点），halt 时上限归零。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
)

func init() { gin.SetMode(gin.TestMode) }

// testOvernightPolicy 构造一份可用于降级的 policy。
func testOvernightPolicy(posture string, multiplier float64) risk.Policy {
	return risk.Policy{
		Config: risk.RiskManagerConfig{MaxPositionWeight: 0.1},
		Overnight: &risk.OvernightPolicy{
			ThresholdSetVersion:   "tsv-test-1",
			ExposureCapMultiplier: multiplier,
			LeverageCap:           1.0,
			ConservativeDefault:   posture,
		},
	}
}

// fakeOvernightApplier 记录被换出的覆盖层（并允许注入失败）。
type fakeOvernightApplier struct {
	mu      sync.Mutex
	applied []risk.OvernightLimit
	err     error
}

func (f *fakeOvernightApplier) ApplyOvernightLimit(l risk.OvernightLimit) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied = append(f.applied, l)
	return nil
}

func (f *fakeOvernightApplier) EffectiveLimits(time.Time) risk.EffectiveRiskLimits {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := risk.EffectiveRiskLimits{BaseMaxPositionWeight: 0.1, EffectiveMaxPositionWeight: 0.1}
	if len(f.applied) > 0 {
		last := f.applied[len(f.applied)-1]
		out.OvernightActive = true
		out.OvernightPosture = last.Posture
		out.OvernightCapMultiplier = last.CapMultiplier
		out.OvernightTradingDay = last.TradingDay
		out.EffectiveMaxPositionWeight = 0.1 * last.CapMultiplier
	}
	return out
}

func (f *fakeOvernightApplier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.applied)
}

// overnightTestRouter 装配 handler + 角色注入替身（X-Test-Role 头）。
func overnightTestRouter(t *testing.T, h *OvernightDegradeHandler) *gin.Engine {
	t.Helper()
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if role := c.GetHeader("X-Test-Role"); role != "" {
			c.Set(auth.CtxRole, auth.Role(role))
		}
		c.Next()
	})
	h.RegisterRoutes(r)
	return r
}

// newOvernightHandler 构造 handler（固定时钟，便于断言 recorded_at）。
func newOvernightHandler(policy risk.Policy, authSvc *auth.Service, store overnightDecisionStore, applier overnightLimitApplier, enabled bool) *OvernightDegradeHandler {
	h := NewOvernightDegradeHandler(policy, authSvc, store, applier, enabled, zerolog.Nop())
	h.now = func() time.Time { return time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC) }
	return h
}

func postOvernight(t *testing.T, r *gin.Engine, role string, body any) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/risk/overnight_degrade", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		req.Header.Set("X-Test-Role", role)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeDecision(t *testing.T, w *httptest.ResponseRecorder) overnightDegradeDecision {
	t.Helper()
	var d overnightDegradeDecision
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode decision: %v (body=%s)", err, w.Body.String())
	}
	return d
}

// requireAppliedFalse 断言失败响应体显式带 applied=false（绝不「没生效却报成功」）。
func requireAppliedFalse(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v (body=%s)", err, w.Body.String())
	}
	applied, ok := body["applied"]
	if !ok {
		t.Fatalf("failure body must carry applied=false explicitly: %s", w.Body.String())
	}
	if applied != false {
		t.Fatalf("failure body applied = %v, want false: %s", applied, w.Body.String())
	}
}

func TestOvernightDegrade_DisabledReturns503(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, nil, nil, false)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17", "triggered_by": "test",
	})
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (disabled); body=%s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("overnight_degrade_disabled")) {
		t.Fatalf("body = %s, want overnight_degrade_disabled", w.Body.String())
	}
	requireAppliedFalse(t, w)
}

func TestOvernightDegrade_ServiceOnly(t *testing.T) {
	// 鉴权开启（有 secret）：非 service 身份被拒，service 放行。
	svc := auth.NewService(nil, auth.Config{JWTSecret: []byte("ovd-test")})
	mk := func(enabled bool, authSvc *auth.Service) *gin.Engine {
		h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
			authSvc, newMemoryOvernightDecisionStore(), &fakeOvernightApplier{}, enabled)
		return overnightTestRouter(t, h)
	}
	body := map[string]any{"job_kind": "preopen", "trading_day": "2026-12-17", "triggered_by": "preopen-job"}

	if w := postOvernight(t, mk(true, svc), string(auth.RoleTrader), body); w.Code != http.StatusForbidden {
		t.Fatalf("trader status = %d, want 403 (service-only); body=%s", w.Code, w.Body.String())
	}
	if w := postOvernight(t, mk(true, svc), string(auth.RoleService), body); w.Code != http.StatusOK {
		t.Fatalf("service status = %d, want 200; body=%s", w.Code, w.Body.String())
	}

	// open-access（无 secret + 显式放开）：不强制身份，端点照常工作。
	open := auth.NewService(nil, auth.Config{OpenAccess: true})
	if w := postOvernight(t, mk(true, open), "", body); w.Code != http.StatusOK {
		t.Fatalf("open-access status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
}

func TestOvernightDegrade_Idempotent(t *testing.T) {
	applier := &fakeOvernightApplier{}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeDegrade, 0.4),
		nil, newMemoryOvernightDecisionStore(), applier, true)
	r := overnightTestRouter(t, h)
	body := map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"overnight_budget_snapshot"},
	}

	first := postOvernight(t, r, "", body)
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, body=%s", first.Code, first.Body.String())
	}
	d1 := decodeDecision(t, first)
	if d1.Replayed {
		t.Fatal("first call must not be a replay")
	}
	if !d1.Applied || d1.Posture != risk.OvernightConservativeDegrade {
		t.Fatalf("first decision = %+v, want applied degrade", d1)
	}
	if applier.count() != 1 {
		t.Fatalf("first call must apply the limit once, got %d", applier.count())
	}

	// 同一 (job_kind, trading_day)，但本次传不同的缺失项：命中幂等，返回既有决策、不重算。
	second := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "another-trigger", "missing_inputs": []string{"a", "b"},
	})
	if second.Code != http.StatusOK {
		t.Fatalf("second status = %d, body=%s", second.Code, second.Body.String())
	}
	d2 := decodeDecision(t, second)
	if !d2.Replayed {
		t.Fatal("second call must be replayed=true")
	}
	if d2.TriggeredBy != d1.TriggeredBy || d2.PostMaxPositionWeight != d1.PostMaxPositionWeight {
		t.Fatalf("replay changed the recorded decision: first=%+v second=%+v", d1, d2)
	}
	if !d2.RecordedAt.Equal(d1.RecordedAt) {
		t.Fatalf("replay must keep the original recorded_at: %v vs %v", d2.RecordedAt, d1.RecordedAt)
	}
	// 重放也 apply（幂等：base × multiplier，不由当前生效值累乘）；见 pkg/risk 的
	// TestOvernightLimit_ReplayDoesNotCompound 证明上限不二次收紧。
	if applier.count() != 2 {
		t.Fatalf("replay must re-apply the same decision (idempotent), got %d applies", applier.count())
	}
	last := applier.applied[len(applier.applied)-1]
	if last.CapMultiplier != d1.CapMultiplier || last.TradingDay != d1.TradingDay {
		t.Fatalf("replay applied a different limit: %+v vs decision %+v", last, d1)
	}
}

func TestOvernightDegrade_FailureRetainsOldState(t *testing.T) {
	// 先用「有 overnight 族」的 policy 落一条决策。
	policy := testOvernightPolicy(risk.OvernightConservativeHalt, 0.5)
	h := newOvernightHandler(policy, nil, newMemoryOvernightDecisionStore(), &fakeOvernightApplier{}, true)
	r := overnightTestRouter(t, h)
	body := map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	}
	first := postOvernight(t, r, "", body)
	if first.Code != http.StatusOK {
		t.Fatalf("seed status = %d, body=%s", first.Code, first.Body.String())
	}
	seed := decodeDecision(t, first)

	// 现在模拟「快照不再带 overnight 族」：判不了，但已记录的决策不得被覆盖 / 丢弃。
	h.policy = risk.Policy{Config: policy.Config} // Overnight == nil
	replay := postOvernight(t, r, "", body)
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status = %d, want 200 (old state retained); body=%s", replay.Code, replay.Body.String())
	}
	got := decodeDecision(t, replay)
	if !got.Replayed {
		t.Fatal("replay after unjudgeable env must be replayed=true")
	}
	if got.Posture != seed.Posture || got.PostMaxPositionWeight != seed.PostMaxPositionWeight || got.TriggeredBy != seed.TriggeredBy {
		t.Fatalf("old decision was clobbered: seed=%+v got=%+v", seed, got)
	}

	// 同一台判不了的 handler 处理一个**新交易日**：如实失败（409），且不落决策。
	newDay := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-18",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if newDay.Code != http.StatusConflict {
		t.Fatalf("new day status = %d, want 409 (overnight_not_configured); body=%s", newDay.Code, newDay.Body.String())
	}
	requireAppliedFalse(t, newDay)
}

func TestOvernightDegrade_AuditFacts(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
		nil, newMemoryOvernightDecisionStore(), &fakeOvernightApplier{}, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"overnight_budget_snapshot", "prev_close"},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	d := decodeDecision(t, w)

	// halt：乘数必须为 0（不给新增隔夜敞口），降后上限必须归零。
	if d.Posture != risk.OvernightConservativeHalt || d.CapMultiplier != 0 {
		t.Fatalf("halt posture must yield multiplier 0, got %+v", d)
	}
	if d.PostMaxPositionWeight != 0 {
		t.Fatalf("halt post weight = %v, want 0", d.PostMaxPositionWeight)
	}
	if d.TriggeredBy != "preopen-job" || len(d.MissingInputs) != 2 {
		t.Fatalf("audit facts incomplete: %+v", d)
	}
	if d.ThresholdSetVersion != "tsv-test-1" {
		t.Fatalf("threshold_set_version = %q", d.ThresholdSetVersion)
	}
	if d.IdempotencyKey != overnightDecisionKey("preopen", "2026-12-17") {
		t.Fatalf("idempotency_key = %q", d.IdempotencyKey)
	}
	if d.RecordedAt.IsZero() {
		t.Fatal("recorded_at must be set (audit needs a time)")
	}
}

func TestOvernightDegrade_NoDegradeWhenDataComplete(t *testing.T) {
	applier := &fakeOvernightApplier{}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
		nil, newMemoryOvernightDecisionStore(), applier, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17", "triggered_by": "preopen-job",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", w.Code, w.Body.String())
	}
	d := decodeDecision(t, w)
	if d.Applied || d.Posture != "none" || d.CapMultiplier != 1 {
		t.Fatalf("complete data must not degrade: %+v", d)
	}
	if d.PostMaxPositionWeight != 0.1 {
		t.Fatalf("post weight = %v, want unchanged 0.1", d.PostMaxPositionWeight)
	}
	// 数据齐备不产生覆盖层（那天快照值就是生效值）。
	if applier.count() != 0 {
		t.Fatalf("posture=none must not apply an overnight limit, got %d", applier.count())
	}
}

func TestOvernightDegrade_NotJudgeableAndInvalidParams(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeDegrade, 0.4),
		nil, newMemoryOvernightDecisionStore(), &fakeOvernightApplier{}, true)
	r := overnightTestRouter(t, h)

	// 缺数据但没给 triggered_by：审计不了 ⇒ 422（判不了如实失败）。
	if w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17", "missing_inputs": []string{"snapshot"},
	}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing triggered_by status = %d, want 422; body=%s", w.Code, w.Body.String())
	}

	// 不支持的 job_kind。
	if w := postOvernight(t, r, "", map[string]any{
		"job_kind": "eod_close", "trading_day": "2026-12-17", "triggered_by": "x",
	}); w.Code != http.StatusBadRequest {
		t.Fatalf("bad job_kind status = %d, want 400; body=%s", w.Code, w.Body.String())
	}

	// 非法交易日。
	if w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "17-12-2026", "triggered_by": "x",
	}); w.Code != http.StatusBadRequest {
		t.Fatalf("bad trading_day status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
}

// ─── A 路线：决策落到执行期限额（失败必须响亮且不动旧限额）────────────

func TestOvernightDegrade_StoreUnwiredReturns503(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
		nil, nil, &fakeOvernightApplier{}, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (store unwired); body=%s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("overnight_degrade_store_unwired")) {
		t.Fatalf("body = %s, want overnight_degrade_store_unwired", w.Body.String())
	}
	requireAppliedFalse(t, w)
}

func TestOvernightDegrade_StoreReadErrorFailsLoudly(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	store.getErr = errors.New("db down")
	applier := &fakeOvernightApplier{}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, store, applier, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (read failed); body=%s", w.Code, w.Body.String())
	}
	requireAppliedFalse(t, w)
	if applier.count() != 0 {
		t.Fatalf("read failure must not apply any limit, got %d", applier.count())
	}
}

func TestOvernightDegrade_StoreWriteErrorFailsLoudly(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	store.putErr = errors.New("insert refused")
	applier := &fakeOvernightApplier{}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, store, applier, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (write failed); body=%s", w.Code, w.Body.String())
	}
	requireAppliedFalse(t, w)
	// 没落库就不在内存里偷偷生效（否则重启后消失 = 两套口径）。
	if applier.count() != 0 {
		t.Fatalf("write failure must not apply any limit, got %d", applier.count())
	}
}

func TestOvernightDegrade_ApplyFailureReturns5xxAppliedFalse(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	applier := &fakeOvernightApplier{err: errors.New("apply refused")}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, store, applier, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (apply failed); body=%s", w.Code, w.Body.String())
	}
	requireAppliedFalse(t, w)
	// 决策已落库（首写赢），重启会重新 apply；响应必须说清这一点。
	if !bytes.Contains(w.Body.Bytes(), []byte(`"persisted":true`)) {
		t.Fatalf("body = %s, want persisted=true", w.Body.String())
	}
	if _, found, err := store.Get(context.Background(), "preopen", "2026-12-17"); err != nil || !found {
		t.Fatalf("decision must be persisted before apply (found=%v err=%v)", found, err)
	}
}

func TestOvernightDegrade_ReplayApplyFailureReturns5xx(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	if _, _, err := store.PutIfAbsent(context.Background(), overnightDegradeDecision{
		JobKind: "preopen", TradingDay: "2026-12-17", Posture: storage.OvernightPostureHalt,
		CapMultiplier: 0, ThresholdSetVersion: "tsv-test-1", PreMaxPositionWeight: 0.1,
		PostMaxPositionWeight: 0, TriggeredBy: "seed",
		RecordedAt: time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	applier := &fakeOvernightApplier{err: errors.New("apply refused on replay")}
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, store, applier, true)
	r := overnightTestRouter(t, h)

	w := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": "2026-12-17",
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (replay apply failed); body=%s", w.Code, w.Body.String())
	}
	requireAppliedFalse(t, w)
}

// ─── 启动恢复：LoadToday + apply ────────────────────────────────────

func TestRestoreOvernightLimit_LoadsTodayAndApplies(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 30, 0, 0, riskTestCST)
	today := risk.TradingDayOf(now)
	store := newMemoryOvernightDecisionStore()
	if _, _, err := store.PutIfAbsent(context.Background(), overnightDegradeDecision{
		JobKind: "preopen", TradingDay: today, Posture: storage.OvernightPostureDegrade,
		CapMultiplier: 0.5, ThresholdSetVersion: "tsv-test-1", PreMaxPositionWeight: 0.1,
		PostMaxPositionWeight: 0.05, TriggeredBy: "preopen-job",
		RecordedAt: now.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	applier := &fakeOvernightApplier{}

	if err := restoreOvernightLimit(context.Background(), store, applier, now, zerolog.Nop()); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if applier.count() != 1 {
		t.Fatalf("today's decision must be applied exactly once, got %d", applier.count())
	}
	if last := applier.applied[0]; last.TradingDay != today || last.Posture != storage.OvernightPostureDegrade {
		t.Fatalf("applied limit = %+v, want today's degrade decision", last)
	}
}

// riskTestCST 是测试用的交易日时区（与 pkg/risk 的固定 +08:00 同口径）。
var riskTestCST = time.FixedZone("CST", 8*60*60)

func TestRestoreOvernightLimit_IgnoresYesterday(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 30, 0, 0, riskTestCST)
	yesterday := risk.TradingDayOf(now.Add(-24 * time.Hour))
	store := newMemoryOvernightDecisionStore()
	if _, _, err := store.PutIfAbsent(context.Background(), overnightDegradeDecision{
		JobKind: "preopen", TradingDay: yesterday, Posture: storage.OvernightPostureHalt,
		CapMultiplier: 0, ThresholdSetVersion: "tsv-test-1", PreMaxPositionWeight: 0.1,
		PostMaxPositionWeight: 0, TriggeredBy: "preopen-job",
		RecordedAt: now.Add(-24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	applier := &fakeOvernightApplier{}

	if err := restoreOvernightLimit(context.Background(), store, applier, now, zerolog.Nop()); err != nil {
		t.Fatalf("restore: %v", err)
	}
	// 跨日恢复：昨天的决策不作用于今天（否则上限被永久收紧）。
	if applier.count() != 0 {
		t.Fatalf("yesterday's decision must not be applied today, got %d applies", applier.count())
	}
}

func TestRestoreOvernightLimit_NonePostureDoesNotApply(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 30, 0, 0, riskTestCST)
	today := risk.TradingDayOf(now)
	store := newMemoryOvernightDecisionStore()
	if _, _, err := store.PutIfAbsent(context.Background(), overnightDegradeDecision{
		JobKind: "preopen", TradingDay: today, Posture: storage.OvernightPostureNone,
		CapMultiplier: 1, ThresholdSetVersion: "tsv-test-1", PreMaxPositionWeight: 0.1,
		PostMaxPositionWeight: 0.1, RecordedAt: now.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	applier := &fakeOvernightApplier{}
	if err := restoreOvernightLimit(context.Background(), store, applier, now, zerolog.Nop()); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if applier.count() != 0 {
		t.Fatalf("posture=none must not apply, got %d", applier.count())
	}
}

func TestRestoreOvernightLimit_ReadFailureIsError(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	store.getErr = errors.New("db down")
	err := restoreOvernightLimit(context.Background(), store, &fakeOvernightApplier{},
		time.Date(2026, 12, 17, 8, 30, 0, 0, riskTestCST), zerolog.Nop())
	if err == nil {
		t.Fatal("read failure must be an error (caller refuses to start; 读不到不等于无决策)")
	}
}

func TestRestoreOvernightLimit_DecisionWithoutApplierIsError(t *testing.T) {
	now := time.Date(2026, 12, 17, 8, 30, 0, 0, riskTestCST)
	today := risk.TradingDayOf(now)
	store := newMemoryOvernightDecisionStore()
	if _, _, err := store.PutIfAbsent(context.Background(), overnightDegradeDecision{
		JobKind: "preopen", TradingDay: today, Posture: storage.OvernightPostureHalt,
		CapMultiplier: 0, ThresholdSetVersion: "tsv-test-1", PreMaxPositionWeight: 0.1,
		PostMaxPositionWeight: 0, TriggeredBy: "preopen-job",
		RecordedAt: now.Add(-time.Hour),
	}); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	if err := restoreOvernightLimit(context.Background(), store, nil, now, zerolog.Nop()); err == nil {
		t.Fatal("today's decision with no applier must be an error (决策无法生效 ≠ 无决策)")
	}
}
