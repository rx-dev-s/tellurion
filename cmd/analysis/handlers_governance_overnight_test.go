package main

// E-V32-3（core 腿）判据：盘前隔夜缺数据降级的 service-only 应用入口。
//
// 覆盖四类：
//   - 鉴权：默认关闭 503；service-only（非 service 403，service / open-access 放行）；
//   - 幂等：同一 (job_kind, trading_day) 首次成功即锁定，重复调用 replayed=true 不重算；
//   - 失败保留旧态：判不了（快照无 overnight 族 / 缺 triggered_by）时不覆盖既有决策；
//   - 审计：响应带回完整降级事实（触发者 / 缺失项 / posture / 乘数 / 降前降后权重 /
//     阈值集版本 / 时点），halt 时上限归零。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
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
func newOvernightHandler(policy risk.Policy, authSvc *auth.Service, enabled bool) *OvernightDegradeHandler {
	h := NewOvernightDegradeHandler(policy, authSvc, nil, enabled, zerolog.Nop())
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

func TestOvernightDegrade_DisabledReturns503(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, false)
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
}

func TestOvernightDegrade_ServiceOnly(t *testing.T) {
	// 鉴权开启（有 secret）：非 service 身份被拒，service 放行。
	svc := auth.NewService(nil, auth.Config{JWTSecret: []byte("ovd-test")})
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), svc, true)
	r := overnightTestRouter(t, h)
	body := map[string]any{"job_kind": "preopen", "trading_day": "2026-12-17", "triggered_by": "preopen-job"}

	if w := postOvernight(t, r, string(auth.RoleTrader), body); w.Code != http.StatusForbidden {
		t.Fatalf("trader status = %d, want 403 (service-only); body=%s", w.Code, w.Body.String())
	}
	if w := postOvernight(t, r, string(auth.RoleService), body); w.Code != http.StatusOK {
		t.Fatalf("service status = %d, want 200; body=%s", w.Code, w.Body.String())
	}

	// open-access（无 secret + 显式放开）：不强制身份，端点照常工作。
	open := auth.NewService(nil, auth.Config{OpenAccess: true})
	ho := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), open, true)
	if w := postOvernight(t, overnightTestRouter(t, ho), "", body); w.Code != http.StatusOK {
		t.Fatalf("open-access status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
}

func TestOvernightDegrade_Idempotent(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeDegrade, 0.4), nil, true)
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
		t.Fatalf("replay must keep the original recorded_at: %v vs %v", d1.RecordedAt, d2.RecordedAt)
	}
}

func TestOvernightDegrade_FailureRetainsOldState(t *testing.T) {
	// 先用「有 overnight 族」的 policy 落一条决策。
	policy := testOvernightPolicy(risk.OvernightConservativeHalt, 0.5)
	h := newOvernightHandler(policy, nil, true)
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
}

func TestOvernightDegrade_AuditFacts(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, true)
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
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeHalt, 0.5), nil, true)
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
}

func TestOvernightDegrade_NotJudgeableAndInvalidParams(t *testing.T) {
	h := newOvernightHandler(testOvernightPolicy(risk.OvernightConservativeDegrade, 0.4), nil, true)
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
