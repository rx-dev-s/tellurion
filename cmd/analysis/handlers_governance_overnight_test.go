package main

// E-V32-3（core 腿）判据：盘前隔夜缺数据降级的 service-only 应用入口。
//
// 覆盖六类：
//   - 鉴权：默认关闭 503；service-only（非 service 403，service / open-access 放行）；
//   - 幂等：同一 (job_kind, trading_day) 首次成功即锁定，重复调用 replayed=true 不重算；
//   - 跨重启 / 并发 / 跨日（CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE ②）：同 store 新建
//     handler 模拟新进程后同键重放读回首次落表的决策（姿态 / 乘数 / 降后权重 /
//     recorded_at / 阈值集版本）、并发首写只落一行且落败方回放赢家、跨日各自一行不串；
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
	"math"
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

// memoryOvernightDecisionStore 是 `overnightDecisionStore` 的**测试替身**，语义对齐
// `quant.overnight_degrade_decisions`：`(job_kind, trading_day)` 唯一、首写赢、
// 已有行时 `PutIfAbsent` 返回既有行且 created=false。
//
// 它只存在于测试文件：生产没有内存落点（无 store ⇒ 503），由
// `internal/repoguard/overnight_decision_persistence_test.go` 钉住。
type memoryOvernightDecisionStore struct {
	mu   sync.Mutex
	rows map[string]overnightDegradeDecision
	// getErr / putErr 非 nil 时对应操作返回它（测试失败语义用）。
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

// rowCount 返回落库行数（断言「只落一行 / 不写半条」）。
func (s *memoryOvernightDecisionStore) rowCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.rows)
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

// ─── 跨重启 / 并发首写 / 跨日：幂等去重真相在表，不在进程内存 ─────────

// TestOvernightDegrade_RestartReplayReturnsPersistedDecision 用「同一 store + 新 handler
// 实例」模拟新进程：重启后同键重放必须读回首次落表的那条决策（姿态 / 乘数 / 降后权重 /
// recorded_at / 阈值集版本），不得按当前快照重算、不得二次收紧。
func TestOvernightDegrade_RestartReplayReturnsPersistedDecision(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	day := "2026-12-17"
	body := map[string]any{
		"job_kind": "preopen", "trading_day": day,
		"triggered_by": "preopen-job", "missing_inputs": []string{"overnight_budget_snapshot"},
	}

	firstApplier := &fakeOvernightApplier{}
	first := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeDegrade, 0.4),
		nil, store, firstApplier, true)
	w1 := postOvernight(t, overnightTestRouter(t, first), "", body)
	if w1.Code != http.StatusOK {
		t.Fatalf("first status = %d, body=%s", w1.Code, w1.Body.String())
	}
	seed := decodeDecision(t, w1)

	// 新进程：同一张表（store），但当前快照已换成 halt + 新阈值集版本 + 更晚的时钟。
	// 若实现退化成「重算」，返回值会跟随当前快照变成 halt / tsv-test-2。
	restartedPolicy := testOvernightPolicy(risk.OvernightConservativeHalt, 0.5)
	restartedPolicy.Overnight.ThresholdSetVersion = "tsv-test-2"
	restartedApplier := &fakeOvernightApplier{}
	restarted := newOvernightHandler(restartedPolicy, nil, store, restartedApplier, true)
	restarted.now = func() time.Time { return time.Date(2026, 12, 17, 9, 30, 0, 0, time.UTC) }

	w2 := postOvernight(t, overnightTestRouter(t, restarted), "", body)
	if w2.Code != http.StatusOK {
		t.Fatalf("restart replay status = %d, body=%s", w2.Code, w2.Body.String())
	}
	got := decodeDecision(t, w2)
	if !got.Replayed {
		t.Fatal("restart replay must be replayed=true（读表回放，不重算）")
	}
	if got.TradingDay != day || got.Posture != seed.Posture || got.CapMultiplier != seed.CapMultiplier ||
		got.PostMaxPositionWeight != seed.PostMaxPositionWeight ||
		got.ThresholdSetVersion != seed.ThresholdSetVersion ||
		got.TriggeredBy != seed.TriggeredBy {
		t.Fatalf("restart replay 改变了决策：seed=%+v got=%+v", seed, got)
	}
	if !got.RecordedAt.Equal(seed.RecordedAt) {
		t.Fatalf("restart replay 必须保留首次 recorded_at：%v vs %v", got.RecordedAt, seed.RecordedAt)
	}
	// 应用到执行期的是读回的同一条决策（base × 0.4），不是当前快照的 halt。
	if restartedApplier.count() != 1 {
		t.Fatalf("restart replay must apply the persisted decision once, got %d", restartedApplier.count())
	}
	applied := restartedApplier.applied[0]
	if applied.TradingDay != day || applied.Posture != seed.Posture || applied.CapMultiplier != seed.CapMultiplier {
		t.Fatalf("restart replay applied %+v, want persisted decision %+v", applied, seed)
	}
	if math.Abs(got.PostMaxPositionWeight-0.04) > 1e-12 {
		t.Fatalf("降后权重 = %v, want base × 乘数 = 0.04（不得二次收紧）", got.PostMaxPositionWeight)
	}
	if store.rowCount() != 1 {
		t.Fatalf("同键重放不得新增行，rows=%d", store.rowCount())
	}

	// 再模拟一个「快照已不再带 overnight_budget 族」的新进程：若实现先计算再查库，
	// 这里会 409（判不了）并把已定稿的决策丢掉；读表回放必须先于计算。
	noFamily := newOvernightHandler(risk.Policy{Config: risk.RiskManagerConfig{MaxPositionWeight: 0.1}},
		nil, store, &fakeOvernightApplier{}, true)
	w3 := postOvernight(t, overnightTestRouter(t, noFamily), "", body)
	if w3.Code != http.StatusOK {
		t.Fatalf("snapshot without overnight family status = %d, want 200 (persisted decision replayed); body=%s",
			w3.Code, w3.Body.String())
	}
	got3 := decodeDecision(t, w3)
	if !got3.Replayed || got3.Posture != seed.Posture || !got3.RecordedAt.Equal(seed.RecordedAt) {
		t.Fatalf("快照不再带 overnight 族时仍必须回放已定稿决策：got=%+v seed=%+v", got3, seed)
	}
}

// TestOvernightDegrade_ConcurrentFirstWriteSingleDecision 模拟多副本并发首写：
// 同一 (job_kind, trading_day) 只落一行，落败方回放赢家那一行（同 recorded_at）。
func TestOvernightDegrade_ConcurrentFirstWriteSingleDecision(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	day := "2026-12-17"
	body, err := json.Marshal(map[string]any{
		"job_kind": "preopen", "trading_day": day,
		"triggered_by": "preopen-job", "missing_inputs": []string{"overnight_budget_snapshot"},
	})
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}

	const workers = 8
	base := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	routers := make([]*gin.Engine, workers)
	for i := 0; i < workers; i++ {
		h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
			nil, store, &fakeOvernightApplier{}, true)
		offset := time.Duration(i) * time.Minute // 每个「副本」时钟略不同：赢家的时点必须被回放
		h.now = func() time.Time { return base.Add(offset) }
		routers[i] = overnightTestRouter(t, h)
	}

	codes := make([]int, workers)
	decisions := make([]overnightDegradeDecision, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/risk/overnight_degrade", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			routers[idx].ServeHTTP(w, req)
			codes[idx] = w.Code
			if w.Code == http.StatusOK {
				_ = json.Unmarshal(w.Body.Bytes(), &decisions[idx])
			}
		}(i)
	}
	close(start)
	wg.Wait()

	created := 0
	winner := -1
	for i := 0; i < workers; i++ {
		if codes[i] != http.StatusOK {
			t.Fatalf("worker %d status = %d", i, codes[i])
		}
		if !decisions[i].Replayed {
			created++
			winner = i
		}
	}
	if created != 1 {
		t.Fatalf("并发首写必须恰好一个非重放，got %d", created)
	}
	if store.rowCount() != 1 {
		t.Fatalf("并发首写必须只落一行，rows=%d", store.rowCount())
	}
	win := decisions[winner]
	for i := 0; i < workers; i++ {
		if !decisions[i].RecordedAt.Equal(win.RecordedAt) {
			t.Fatalf("落败方必须回放赢家的 recorded_at：worker %d = %v, winner = %v",
				i, decisions[i].RecordedAt, win.RecordedAt)
		}
		if decisions[i].Posture != win.Posture || decisions[i].PostMaxPositionWeight != win.PostMaxPositionWeight {
			t.Fatalf("落败方回放了不同决策：worker %d = %+v, winner = %+v", i, decisions[i], win)
		}
	}
}

// TestOvernightDegrade_ApplyFailureKeepsPersistedDecision 覆盖「失败保留旧态」：
// 读表回放时闸门拒绝换出 ⇒ 500 + applied=false，库里的决策逐字段不变、不写半条，
// 闸门恢复后再重放仍是同一条决策（旧态可用）。
func TestOvernightDegrade_ApplyFailureKeepsPersistedDecision(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	day := "2026-12-17"
	body := map[string]any{
		"job_kind": "preopen", "trading_day": day,
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	}
	policy := testOvernightPolicy(risk.OvernightConservativeHalt, 0.5)

	seedHandler := newOvernightHandler(policy, nil, store, &fakeOvernightApplier{}, true)
	w := postOvernight(t, overnightTestRouter(t, seedHandler), "", body)
	if w.Code != http.StatusOK {
		t.Fatalf("seed status = %d, body=%s", w.Code, w.Body.String())
	}
	seed := decodeDecision(t, w)

	// 重启后闸门暂时拒绝换出：决策读得到、应用不了。
	failing := &fakeOvernightApplier{err: errors.New("apply refused")}
	failingHandler := newOvernightHandler(policy, nil, store, failing, true)
	wFail := postOvernight(t, overnightTestRouter(t, failingHandler), "", body)
	if wFail.Code != http.StatusInternalServerError {
		t.Fatalf("apply failure status = %d, want 500; body=%s", wFail.Code, wFail.Body.String())
	}
	requireAppliedFalse(t, wFail)
	if failing.count() != 0 {
		t.Fatalf("应用失败不得换出新限额，got %d", failing.count())
	}

	// 库里的决策必须原样保留（不覆盖、不写半条）。
	stored, found, err := store.Get(context.Background(), "preopen", day)
	if err != nil || !found {
		t.Fatalf("persisted decision must be retained (found=%v err=%v)", found, err)
	}
	if stored.Posture != seed.Posture || stored.CapMultiplier != seed.CapMultiplier ||
		stored.TriggeredBy != seed.TriggeredBy || !stored.RecordedAt.Equal(seed.RecordedAt) {
		t.Fatalf("apply failure clobbered the persisted decision: seed=%+v stored=%+v", seed, stored)
	}
	if store.rowCount() != 1 {
		t.Fatalf("apply failure must not write a second row, rows=%d", store.rowCount())
	}

	// 闸门恢复：同键重放读回的还是那条旧态决策。
	recovered := &fakeOvernightApplier{}
	recoveredHandler := newOvernightHandler(policy, nil, store, recovered, true)
	wOK := postOvernight(t, overnightTestRouter(t, recoveredHandler), "", body)
	if wOK.Code != http.StatusOK {
		t.Fatalf("recovery replay status = %d, body=%s", wOK.Code, wOK.Body.String())
	}
	got := decodeDecision(t, wOK)
	if !got.Replayed || !got.RecordedAt.Equal(seed.RecordedAt) {
		t.Fatalf("recovery replay must return the persisted decision: got=%+v seed=%+v", got, seed)
	}
	if recovered.count() != 1 || recovered.applied[0].Posture != seed.Posture {
		t.Fatalf("recovery replay must apply the persisted decision, got %+v", recovered.applied)
	}
}

// TestOvernightDegrade_CrossDayIsolated 覆盖跨日不串：新交易日是独立决策（按当天
// 数据重新判定），既不是前一日重放，也不改前一日已锁定的行。
func TestOvernightDegrade_CrossDayIsolated(t *testing.T) {
	store := newMemoryOvernightDecisionStore()
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5),
		nil, store, &fakeOvernightApplier{}, true)
	r := overnightTestRouter(t, h)

	dayA, dayB := "2026-12-17", "2026-12-18"
	wA := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": dayA,
		"triggered_by": "preopen-job", "missing_inputs": []string{"snapshot"},
	})
	if wA.Code != http.StatusOK {
		t.Fatalf("day A status = %d, body=%s", wA.Code, wA.Body.String())
	}
	decA := decodeDecision(t, wA)
	if decA.Posture != storage.OvernightPostureHalt || decA.Replayed {
		t.Fatalf("day A decision = %+v, want first-write halt", decA)
	}

	// 次日数据齐备：独立决策 posture=none，不是 day A 的重放。
	wB := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": dayB, "triggered_by": "preopen-job",
	})
	if wB.Code != http.StatusOK {
		t.Fatalf("day B status = %d, body=%s", wB.Code, wB.Body.String())
	}
	decB := decodeDecision(t, wB)
	if decB.Replayed {
		t.Fatal("新交易日不得命中前一日的幂等键")
	}
	if decB.TradingDay != dayB || decB.Posture != storage.OvernightPostureNone ||
		decB.PostMaxPositionWeight != 0.1 {
		t.Fatalf("day B decision = %+v, want independent posture=none", decB)
	}

	// 回放 day A：仍是 A 当日锁定的 halt（不被 day B 的判定影响）。
	wReplayA := postOvernight(t, r, "", map[string]any{
		"job_kind": "preopen", "trading_day": dayA, "triggered_by": "another-trigger",
	})
	if wReplayA.Code != http.StatusOK {
		t.Fatalf("day A replay status = %d, body=%s", wReplayA.Code, wReplayA.Body.String())
	}
	replayA := decodeDecision(t, wReplayA)
	if !replayA.Replayed || replayA.Posture != decA.Posture ||
		!replayA.RecordedAt.Equal(decA.RecordedAt) {
		t.Fatalf("day A replay = %+v, want untouched %+v", replayA, decA)
	}
	if store.rowCount() != 2 {
		t.Fatalf("两个交易日必须各一行，rows=%d", store.rowCount())
	}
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
