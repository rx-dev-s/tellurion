package main

// I-V43.P5 / E-V43-1 · B3 的判据：core 的 walk-forward 端点把样本外结论写进证据账本。
//
// 覆盖三段：
//  1. 载荷构造：报告 + 锚点 + 服务端锁口径 → `evidence.OOSPayload`，缺项不补默认值；
//  2. HTTP 写入：路径 / 鉴权 / 201·200 成功、400·503 失败；
//  3. 端点行为：有锚点成功即 `present`、无锚点不产证据、写入失败仍返回 200 报告、
//     未接线 `unavailable`、缺版本 `not_evaluated`。
//
// 其中「响应自证复算」一条钉住 report_hash 的口径：持有响应的一方删掉
// `oos_evidence` 键后重编码，必须复算出账本里的 report_hash。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-contracts/evidence"
	"tellurion/pkg/backtest/walkforward"
)

// fakeOOSEvidencePublisher 记录收到的载荷，并按需返回固定错误。
type fakeOOSEvidencePublisher struct {
	mu       sync.Mutex
	payloads []evidence.OOSPayload
	err      error
}

func (f *fakeOOSEvidencePublisher) Publish(_ context.Context, payload evidence.OOSPayload) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.payloads = append(f.payloads, payload)
	return f.err
}

func (f *fakeOOSEvidencePublisher) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.payloads)
}

// validOOSPayload 造一份能过契约自检的样本外载荷（供写入面用例使用）。
func validOOSPayload(runID string) evidence.OOSPayload {
	return evidence.OOSPayload{
		CandidateRunID:       runID,
		CandidateVersionHash: "sha256:" + strings.Repeat("a", 64),
		Basis:                evidence.BasisOutOfSample,
		ReportRef:            "core://walkforward/" + runID,
		ReportHash:           strings.Repeat("b", 64),
		Completed:            true,
		Passed:               true,
		Windows:              3,
		IsolationGapDays:     8,
		TrainDays:            60,
		TestDays:             20,
		StepDays:             20,
	}
}

// lockedIssued 造一份带解析参数与隔离带的服务端签发记录。
func lockedIssued() *issuedWalkForwardLock {
	return &issuedWalkForwardLock{lock: &walkforward.OOSLock{
		Params: walkforward.WindowParams{TrainDays: 60, TestDays: 20, StepDays: 20, MinTrainDays: 30},
		Gap:    walkforward.PurgeEmbargoSpec{PurgeDays: 5, EmbargoDays: 3},
	}}
}

func TestOOSEvidencePayload_BuildsFromReportAndLock(t *testing.T) {
	report := &cdom.WalkForwardReport{
		StrategyID:  "momentum",
		OverallPass: true,
		Windows: []*cdom.WalkForwardResult{
			{WindowIndex: 1}, {WindowIndex: 2},
		},
	}
	anchor := walkForwardEvidenceAnchor{
		CandidateRunID:       "run-wfa-1",
		CandidateVersionHash: "sha256:" + strings.Repeat("c", 64),
	}
	body := []byte(`{"strategy_id":"momentum","windows":[{}]}`)

	payload, err := newOOSEvidencePayload(anchor, report, lockedIssued(), body)
	require.NoError(t, err)

	assert.Equal(t, "run-wfa-1", payload.CandidateRunID)
	assert.Equal(t, anchor.CandidateVersionHash, payload.CandidateVersionHash)
	assert.Equal(t, evidence.BasisOutOfSample, payload.Basis)
	assert.Equal(t, "core://walkforward/run-wfa-1", payload.ReportRef)
	assert.True(t, strings.Contains(payload.ReportRef, "://"), "report_ref 必须是可寻址坐标形状")
	assert.Len(t, payload.ReportHash, 64, "report_hash 是 sha256 十六进制")
	assert.True(t, payload.Completed)
	assert.True(t, payload.Passed, "passed 必须原样取报告的 overall_pass")
	assert.Equal(t, len(report.Windows), payload.Windows)
	assert.Equal(t, 8, payload.IsolationGapDays, "gap = purge 5 + embargo 3")
	assert.Equal(t, 60, payload.TrainDays)
	assert.Equal(t, 20, payload.TestDays)
	assert.Equal(t, 20, payload.StepDays)
	require.NoError(t, payload.Validate("run-wfa-1"), "构造出的载荷必须能过契约自检")
}

func TestOOSEvidencePayload_ReportHashIsContentAddressed(t *testing.T) {
	body := []byte(`{"strategy_id":"momentum"}`)
	payload, err := newOOSEvidencePayload(
		walkForwardEvidenceAnchor{CandidateRunID: "run-1", CandidateVersionHash: "sha256:x"},
		&cdom.WalkForwardReport{Windows: []*cdom.WalkForwardResult{{}}}, lockedIssued(), body)
	require.NoError(t, err)

	sum := sha256.Sum256(body)
	assert.Equal(t, hex.EncodeToString(sum[:]), payload.ReportHash, "report_hash 必须是报告规范 JSON 的 sha256")
}

func TestOOSEvidencePayload_MissingVersionIsNotConstructible(t *testing.T) {
	_, err := newOOSEvidencePayload(
		walkForwardEvidenceAnchor{CandidateRunID: "run-1"},
		&cdom.WalkForwardReport{Windows: []*cdom.WalkForwardResult{{}}},
		lockedIssued(), []byte(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "candidate_version_hash", "缺版本必须点名，不得替调用方猜一个")
}

func TestOOSEvidencePayload_ZeroWindowsIsNotConstructible(t *testing.T) {
	_, err := newOOSEvidencePayload(
		walkForwardEvidenceAnchor{CandidateRunID: "run-1", CandidateVersionHash: "sha256:x"},
		&cdom.WalkForwardReport{OverallPass: true},
		lockedIssued(), []byte(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "windows", "零折没有样本外结论可入账")
}

func TestOOSEvidencePublisher_HTTP(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{name: "201 新建", status: http.StatusCreated},
		{name: "200 幂等", status: http.StatusOK},
		{name: "400 载荷不合格", status: http.StatusBadRequest, wantErr: true},
		{name: "503 账本不可用", status: http.StatusServiceUnavailable, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotAuth string
			var got evidence.OOSPayload
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotAuth = r.Header.Get("Authorization")
				require.NoError(t, json.NewDecoder(r.Body).Decode(&got))
				w.WriteHeader(tc.status)
				if tc.status >= http.StatusBadRequest {
					_, _ = w.Write([]byte(`{"error":"rejected"}`))
				}
			}))
			defer srv.Close()

			writer := &orchestrationOOSEvidenceWriter{baseURL: srv.URL, token: "svc-token", client: srv.Client()}
			err := writer.Publish(context.Background(), validOOSPayload("run-1"))
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, "/api/runs/jobs/run-1/oos-evidence", gotPath)
			assert.Equal(t, "Bearer svc-token", gotAuth)
			assert.Equal(t, "run-1", got.CandidateRunID)
			assert.Equal(t, 8, got.IsolationGapDays)
		})
	}
}

func TestOOSEvidencePublisher_RejectsHalfPayload(t *testing.T) {
	writer := &orchestrationOOSEvidenceWriter{baseURL: "http://127.0.0.1:1", client: http.DefaultClient}
	payload := validOOSPayload("run-1")
	payload.Completed = false
	err := writer.Publish(context.Background(), payload)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "completed", "半成品必须在出仓前被契约自检拒绝")
}

func TestPublishWalkForwardOOSEvidence_Statuses(t *testing.T) {
	report := &cdom.WalkForwardReport{OverallPass: true, Windows: []*cdom.WalkForwardResult{{}}}
	body := []byte(`{"strategy_id":"momentum"}`)
	goodAnchor := walkForwardEvidenceAnchor{CandidateRunID: "run-1", CandidateVersionHash: "sha256:x"}

	t.Run("写入成功 ⇒ present", func(t *testing.T) {
		fake := &fakeOOSEvidencePublisher{}
		status := publishWalkForwardOOSEvidence(context.Background(), fake, goodAnchor, report, lockedIssued(), body, zerolog.Nop())
		require.NotNil(t, status)
		assert.Equal(t, oosEvidencePresent, status.Status)
		assert.Equal(t, "run-1", status.RunID)
		assert.NotEmpty(t, status.ReportRef)
		assert.Len(t, status.ReportHash, 64)
		assert.Equal(t, 1, fake.calls())
	})

	t.Run("写入失败 ⇒ unavailable（不返回 error）", func(t *testing.T) {
		fake := &fakeOOSEvidencePublisher{err: assert.AnError}
		status := publishWalkForwardOOSEvidence(context.Background(), fake, goodAnchor, report, lockedIssued(), body, zerolog.Nop())
		require.NotNil(t, status)
		assert.Equal(t, oosEvidenceUnavailable, status.Status)
		assert.Contains(t, status.Reason, "写入证据账本失败")
		assert.Equal(t, 1, fake.calls())
	})

	t.Run("未接线 ⇒ unavailable 且点名未接线", func(t *testing.T) {
		status := publishWalkForwardOOSEvidence(context.Background(), nil, goodAnchor, report, lockedIssued(), body, zerolog.Nop())
		require.NotNil(t, status)
		assert.Equal(t, oosEvidenceUnavailable, status.Status)
		assert.Contains(t, status.Reason, "未接线")
	})

	t.Run("缺版本 ⇒ not_evaluated 且不写账本", func(t *testing.T) {
		fake := &fakeOOSEvidencePublisher{}
		status := publishWalkForwardOOSEvidence(context.Background(), fake,
			walkForwardEvidenceAnchor{CandidateRunID: "run-1"}, report, lockedIssued(), body, zerolog.Nop())
		require.NotNil(t, status)
		assert.Equal(t, oosEvidenceNotEvaluated, status.Status)
		assert.Contains(t, status.Reason, "candidate_version_hash")
		assert.Zero(t, fake.calls(), "判不了时不得把半成品写进账本")
	})
}

// newOOSEvidenceRouter 装配与生产同形的路由，并注入证据写入口。
func newOOSEvidenceRouter(t *testing.T, days []time.Time, publisher oosEvidencePublisher) *gin.Engine {
	t.Helper()
	runner := &wfStubRunner{}
	calendar := func(_ context.Context, _, _ time.Time) ([]time.Time, error) { return days, nil }
	wfEng := walkforward.NewWalkForwardEngine(
		func() (contracts.EngineRunner, error) { return runner, nil }, zerolog.Nop())
	wfEng.SetTradingDaysSource(calendar)
	r := gin.New()
	registerWalkForwardRoutes(r, wfEng, calendar, publisher, zerolog.Nop())
	return r
}

func postWalkForward(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/walkforward", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// walkForwardResponse 是端点响应里本单关心字段的形状。
type walkForwardResponse struct {
	Windows        []json.RawMessage       `json:"windows"`
	OverallPass    bool                    `json:"overall_pass"`
	LeakageControl json.RawMessage         `json:"leakage_control"`
	OOSEvidence    *oosEvidenceStatusBlock `json:"oos_evidence"`
}

func evidenceAnchorMutator(runID, version string) func(map[string]any) {
	return func(m map[string]any) {
		m["evidence"] = map[string]any{
			"candidate_run_id":       runID,
			"candidate_version_hash": version,
		}
	}
}

func TestWalkForwardHandlerOOSEvidence_NoAnchorDoesNotPublish(t *testing.T) {
	days := leakageTestDays(400)
	fake := &fakeOOSEvidencePublisher{}
	r := newOOSEvidenceRouter(t, days, fake)

	w := postWalkForward(t, r, leakageBody(t, nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp walkForwardResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Nil(t, resp.OOSEvidence, "没有锚点就只是跑了一次 WFA，不产证据也不应出现状态块")
	assert.Zero(t, fake.calls())
}

func TestWalkForwardHandlerOOSEvidence_PresentIsVerifiable(t *testing.T) {
	days := leakageTestDays(400)
	fake := &fakeOOSEvidencePublisher{}
	r := newOOSEvidenceRouter(t, days, fake)

	version := "sha256:" + strings.Repeat("a", 64)
	w := postWalkForward(t, r, leakageBody(t, evidenceAnchorMutator("run-wfa-1", version)))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp walkForwardResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.OOSEvidence, "有锚点且写入成功必须带 oos_evidence 状态块")
	assert.Equal(t, oosEvidencePresent, resp.OOSEvidence.Status)
	require.Len(t, fake.payloads, 1)
	payload := fake.payloads[0]

	assert.Equal(t, "run-wfa-1", payload.CandidateRunID)
	assert.Equal(t, version, payload.CandidateVersionHash)
	assert.Equal(t, evidence.BasisOutOfSample, payload.Basis)
	assert.True(t, payload.Completed)
	assert.Equal(t, resp.OverallPass, payload.Passed, "passed 取自报告的 overall_pass")
	assert.Equal(t, len(resp.Windows), payload.Windows, "windows 取自报告真实折数")
	assert.Equal(t, 8, payload.IsolationGapDays)
	assert.Equal(t, 60, payload.TrainDays)
	assert.Equal(t, 20, payload.TestDays)
	assert.Equal(t, 20, payload.StepDays)
	assert.True(t, strings.Contains(payload.ReportRef, "://"))
	assert.Len(t, payload.ReportHash, 64)

	// 响应自证：删掉 oos_evidence 键后重编码，必须复算出同一摘要。
	var full map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &full))
	delete(full, oosEvidenceField)
	reencoded, err := json.Marshal(full)
	require.NoError(t, err)
	sum := sha256.Sum256(reencoded)
	assert.Equal(t, hex.EncodeToString(sum[:]), payload.ReportHash,
		"持有响应的一方删掉 oos_evidence 后应能复算出账本里的 report_hash")
}

func TestWalkForwardHandlerOOSEvidence_PublishFailureKeepsReport(t *testing.T) {
	days := leakageTestDays(400)
	fake := &fakeOOSEvidencePublisher{err: assert.AnError}
	r := newOOSEvidenceRouter(t, days, fake)

	w := postWalkForward(t, r, leakageBody(t,
		evidenceAnchorMutator("run-wfa-1", "sha256:"+strings.Repeat("a", 64))))
	require.Equal(t, http.StatusOK, w.Code,
		"账本写入失败不得把有效报告变成 500："+w.Body.String())

	var resp walkForwardResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.OOSEvidence)
	assert.Equal(t, oosEvidenceUnavailable, resp.OOSEvidence.Status)
	assert.Contains(t, resp.OOSEvidence.Reason, "写入证据账本失败")
	assert.NotEmpty(t, resp.Windows, "报告本体必须完整返回")
	assert.NotEmpty(t, resp.LeakageControl, "自证块不受证据写入失败影响")
}

func TestWalkForwardHandlerOOSEvidence_NilPublisherIsUnavailable(t *testing.T) {
	days := leakageTestDays(400)
	r := newOOSEvidenceRouter(t, days, nil)

	w := postWalkForward(t, r, leakageBody(t,
		evidenceAnchorMutator("run-wfa-1", "sha256:"+strings.Repeat("a", 64))))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp walkForwardResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.OOSEvidence)
	assert.Equal(t, oosEvidenceUnavailable, resp.OOSEvidence.Status)
	assert.Contains(t, resp.OOSEvidence.Reason, "未接线")
	assert.NotEmpty(t, resp.Windows)
}

func TestWalkForwardHandlerOOSEvidence_MissingVersionIsNotEvaluated(t *testing.T) {
	days := leakageTestDays(400)
	fake := &fakeOOSEvidencePublisher{}
	r := newOOSEvidenceRouter(t, days, fake)

	w := postWalkForward(t, r, leakageBody(t, evidenceAnchorMutator("run-wfa-1", "")))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp walkForwardResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.OOSEvidence)
	assert.Equal(t, oosEvidenceNotEvaluated, resp.OOSEvidence.Status)
	assert.Contains(t, resp.OOSEvidence.Reason, "candidate_version_hash")
	assert.Zero(t, fake.calls())
	assert.NotEmpty(t, resp.Windows, "判不了证据不代表报告无效")
}
