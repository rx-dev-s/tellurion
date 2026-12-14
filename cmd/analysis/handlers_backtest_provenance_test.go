package main

// QT-72 · X0 读面的 HTTP 腿（内存实现，无库）。
//
// 钉住六件事：
//   - 三 hash + result_status 可读，且 result_status 是 K9 结论轴（invalid
//     不是 failed）；
//   - 15 个 wire 键与 orchestration `provenanceView` 逐字一致，可空列显式 null；
//   - 键集冻结（ADR-043 D2）：任何 `data_version*` 或新增 status 类键出现即红，
//     数据版本状态归消费者派生，core 不复制；
//   - 三态 wire code：409 provenance_not_ready / 404 provenance_not_found /
//     500 provenance_missing；job 不存在是 404 job_not_found；
//   - 未接线读面 503（装配缺失，不冒充三态）；
//   - 端点只读（fake 只收到一次读调用）。

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/storage"
)

type fakeProvenanceReader struct {
	row    *storage.BacktestProvenance
	err    error
	gotIDs []string
}

func (f *fakeProvenanceReader) GetBacktestJobProvenance(_ context.Context, runID string) (*storage.BacktestProvenance, error) {
	f.gotIDs = append(f.gotIDs, runID)
	return f.row, f.err
}

func provenanceTestRouter(reader backtestProvenanceReader) *gin.Engine {
	r := gin.New()
	api := r.Group("/api/backtest")
	registerBacktestProvenanceRoute(api, reader, zerolog.Nop())
	return r
}

func provenanceGet(t *testing.T, r *gin.Engine, id string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/backtest/"+id+"/provenance", nil))
	return w
}

func provenanceSampleRow() *storage.BacktestProvenance {
	created := time.Date(2026, 10, 25, 8, 0, 0, 0, time.UTC)
	return &storage.BacktestProvenance{
		ResultStatus: "invalid",
		Provenance: &storage.RunProvenanceRecord{
			RunID:               "bt-1",
			RunSpecHash:         "runspec-hash",
			DatasetSnapshotHash: "dataset-hash",
			ArtifactHash:        "",
			VersionHash:         "version-hash",
			StrategyRefInput:    "momentum@v1",
			ParamsJSON:          []byte(`{"lookback":20}`),
			ParamsHash:          "params-hash",
			Seed:                7,
			Kernel:              "go",
			EngineVersion:       "engine-1.0",
			FillTiming:          "next_open",
			RiskRulesHash:       "",
			CreatedAt:           created,
		},
	}
}

// provenanceWireKeys 是 orchestration `internal/httpapi/provenance.go` 的
// `provenanceView` 的 15 个 json 键（逐字）。两侧读同一个概念，形状不得漂移。
var provenanceWireKeys = []string{
	"run_id",
	"run_spec_hash",
	"dataset_snapshot_hash",
	"risk_rules_hash",
	"strategy_ref",
	"artifact_uri",
	"artifact_hash",
	"version_hash",
	"params_hash",
	"seed",
	"kernel",
	"engine_version",
	"fill_timing",
	"result_status",
	"created_at",
}

func TestProvenance_ReturnsThreeHashesAndK9Conclusion(t *testing.T) {
	t.Parallel()

	reader := &fakeProvenanceReader{row: provenanceSampleRow()}
	w := provenanceGet(t, provenanceTestRouter(reader), "bt-1")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, []string{"bt-1"}, reader.gotIDs, "读面必须只读一次、按 id 读")

	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &raw))
	require.Len(t, raw, len(provenanceWireKeys), "DTO 只该有 15 个键：%s", w.Body.String())
	for _, key := range provenanceWireKeys {
		assert.Contains(t, raw, key, "缺 wire 键 %s（与 orchestration provenanceView 对拍）", key)
	}
	assert.NotContains(t, raw, "status", "provenance 是独立 DTO，不带生命周期 status")

	// 三 hash + 结论轴。
	assert.JSONEq(t, `"runspec-hash"`, string(raw["run_spec_hash"]))
	assert.JSONEq(t, `"dataset-hash"`, string(raw["dataset_snapshot_hash"]))
	assert.JSONEq(t, `"version-hash"`, string(raw["version_hash"]))
	assert.JSONEq(t, `"invalid"`, string(raw["result_status"]),
		"invalid 是 K9 结论，必须原样透出（不是 failed）")
	assert.JSONEq(t, `7`, string(raw["seed"]))
	assert.JSONEq(t, `"momentum@v1"`, string(raw["strategy_ref"]))

	// 可空列显式 null，不省略键。
	for _, key := range []string{"artifact_uri", "artifact_hash"} {
		assert.JSONEq(t, `null`, string(raw[key]), "%s 必须显式 null", key)
	}
	// 空串 = 未登记，不是 null（与 orchestration 同口径）。
	assert.JSONEq(t, `""`, string(raw["risk_rules_hash"]))
}

// TestProvenance_NotReadyIs409 钉住「无结果行 = 未收尾」。
// SVC-ORCH-G3 收尾腿后 core 没有生命周期轴，409 的唯一判据是结果面没有结论。
func TestProvenance_NotReadyIs409(t *testing.T) {
	t.Parallel()

	reader := &fakeProvenanceReader{row: &storage.BacktestProvenance{}}
	w := provenanceGet(t, provenanceTestRouter(reader), "bt-running")
	assertProvenanceCode(t, w, http.StatusConflict, "provenance_not_ready")
}

func TestProvenance_TerminalWithoutRowSplits404And500(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		resultStatus string
		status       int
		code         string
	}{
		{"failed never produced provenance", "failed", http.StatusNotFound, "provenance_not_found"},
		// 偏差（待主任追认）：cancelled 不写结果行，故从 404 变为 409 ——
		// 「取消」不是「跑完且失败」，读成未收尾更接近事实。
		{"cancelled has no result row", "", http.StatusConflict, "provenance_not_ready"},
		{"completed lost its provenance", "completed", http.StatusInternalServerError, "provenance_missing"},
		{"invalid lost its provenance", "invalid", http.StatusInternalServerError, "provenance_missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			reader := &fakeProvenanceReader{row: &storage.BacktestProvenance{
				ResultStatus: tc.resultStatus,
			}}
			w := provenanceGet(t, provenanceTestRouter(reader), "bt-x")
			assertProvenanceCode(t, w, tc.status, tc.code)
		})
	}
}

func TestProvenance_UnknownJobIs404(t *testing.T) {
	t.Parallel()

	w := provenanceGet(t, provenanceTestRouter(&fakeProvenanceReader{}), "nope")
	assertProvenanceCode(t, w, http.StatusNotFound, "job_not_found")
}

func TestProvenance_ReaderErrorIs500(t *testing.T) {
	t.Parallel()

	reader := &fakeProvenanceReader{err: errors.New("db down")}
	w := provenanceGet(t, provenanceTestRouter(reader), "bt-1")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), `"code":"internal"`)
	assert.NotContains(t, w.Body.String(), "db down", "5xx 不得把内部原因回给客户端")
}

func TestProvenance_UnwiredIs503(t *testing.T) {
	t.Parallel()

	w := provenanceGet(t, provenanceTestRouter(nil), "bt-1")
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), `"code":"unavailable"`)
}

// TestProvenanceView_KeySetFrozen 是 ADR-043 D1/D2 的冻结守卫。
//
// 冻结面 = 这 15 个键（`contracts/run.ProvenanceView` 与 orchestration
// `provenanceView` 同一份）。数据版本状态（`resolved` / `unregistered` /
// `not_configured`）由消费者按 `data_version` 派生，**不得**在这里长出一个
// status 键或 `data_version` 类键 —— 那会让读面从 15 键变 16 键并与编排仓分叉。
//
// 例外只有一个：`result_status` 是既有的 K9 结论轴（不是数据版本状态），
// 它本就在冻结 15 键里，删掉才是破坏。
func TestProvenanceView_KeySetFrozen(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(provenanceViewOf(provenanceSampleRow()))
	require.NoError(t, err)
	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &got))

	require.Len(t, got, 15, "冻结读面必须恰好 15 键（ADR-043 D1/D2）：%s", raw)
	for _, key := range provenanceWireKeys {
		assert.Contains(t, got, key, "缺冻结键 %s", key)
	}
	for key := range got {
		assert.Falsef(t, strings.HasPrefix(key, "data_version"),
			"冻结读面不得携带数据版本状态键 %q：状态由消费者按 data_version 派生（ADR-043 D2）", key)
		if key == "result_status" {
			continue
		}
		assert.Falsef(t, strings.HasSuffix(key, "status"),
			"冻结读面不得新增 status 类键 %q（ADR-043 D2）；既有结论轴只有 result_status", key)
	}
}

// TestProvenanceView_LegacyRun 钉住「旧 run 不回填、不重算、不派生标记」。
//
// 引入 V3 身份字段（definition / protocol / universe / label）之前的留痕行，
// 这些列在库里是空串：读面必须原样给出三 hash（逐字节等于落库值），且**不得**
// 因为「缺 data_version」而补一个派生状态键 —— ADR-043 已裁决状态归消费者。
func TestProvenanceView_LegacyRun(t *testing.T) {
	t.Parallel()

	legacy := &storage.BacktestProvenance{
		Provenance: &storage.RunProvenanceRecord{
			RunID:               "bt-legacy",
			RunSpecHash:         "legacy-runspec",
			DatasetSnapshotHash: "legacy-dataset",
			VersionHash:         "legacy-version",
			ParamsHash:          "legacy-params",
			Seed:                1,
			Kernel:              "go",
			EngineVersion:       "devel",
			FillTiming:          "next_open",
			CreatedAt:           time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	raw, err := json.Marshal(provenanceViewOf(legacy))
	require.NoError(t, err)
	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &got))

	require.Len(t, got, 15, "旧 run 的读面形状与冻结 15 键一致：%s", raw)
	// 三 hash 逐字节等于落库值：不回填、不重算。
	assert.JSONEq(t, `"legacy-runspec"`, string(got["run_spec_hash"]))
	assert.JSONEq(t, `"legacy-dataset"`, string(got["dataset_snapshot_hash"]))
	assert.JSONEq(t, `"legacy-version"`, string(got["version_hash"]))
	// 没有结果行 ⇒ 结论轴显式 null，不是编一个状态。
	assert.JSONEq(t, `null`, string(got["result_status"]))
	for key := range got {
		assert.Falsef(t, strings.HasPrefix(key, "data_version"),
			"旧 run 读面不得补派生状态键 %q（ADR-043 D2：不回填、不派生）", key)
	}
}

func assertProvenanceCode(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	require.Equal(t, status, w.Code, w.Body.String())
	var body struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, code, body.Code, "三态必须沿用 orchestration 的 wire code：%s", w.Body.String())
	assert.NotEmpty(t, body.Error)
}
