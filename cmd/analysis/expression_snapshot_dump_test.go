package main

// expression_snapshot_dump_test.go —— 把本仓算子目录与闸门判定落成 agent 侧对拍快照。
//
// ─── 为什么有这个工具 ────────────────────────────────────────────────
// 来源：`docs/TASKS.md` 的 `CORE-V2-GATES-UNWIRED`「agent 表达式对拍未验证」
// 重开条件 ②「agent CI 起 core 或落 core 快照对拍」。agent 仓不持有 DSL
// 解析器、其 CI 也没有活 core，所以对拍基准只能是**本仓真实 handler 产出的
// 快照**：算子目录（GET /api/expression/catalog）+ 逐例闸门判定
// （POST /api/expression/validate）。
//
// 快照落在 `tellurion-agent:pkg/ai/gene_pool/testdata/core_expression_snapshot.json`，
// 由 agent 的 `TestMutationCandidates*Snapshot` 在**无活 core 的 CI 里**断言：
// 变异候选算子名在目录里、包裹后的表达式过得了闸门。判定结论一律来自本仓
// handler，agent 侧不自造语义。
//
// ─── 防过期（两把锁）────────────────────────────────────────────────
//   1. 本仓 `pkg/expression/agent_snapshot_pin_test.go` 钉住快照的算子集摘要
//      与 `RegistryVersion` —— 算子集一变，本仓 CI 先红，提示重生成快照；
//   2. 快照的 `gate_probes` 只覆盖 agent 当前的候选组合 —— agent 新增候选而
//      没重生成快照时，那边的离线用例直接红（查不到判定）。
//
// ─── 用法（core 仓；改完注册表或 agent 新增候选后重跑）───────────────
//
//	SNAPSHOT_IN=<agent 仓 testdata/core_expression_snapshot.json> \
//	SNAPSHOT_OUT=<同上路径> \
//	go test ./cmd/analysis -run '^TestDumpAgentExpressionSnapshot$' -count=1 -v
//
// `SNAPSHOT_IN` 只用于取「要对拍哪些表达式」（`gate_probes[].expression`）；
// 新增候选时先在 `gate_probes` 里补一行表达式文本（结论留空），再由本工具
// 现算判定。判定不读输入文件里的任何结论，避免「拿旧结论冒充新判定」。
//
// 输出**逐字节可复现**：provenance 只装确定性字段（不含 commit / 时间戳），
// 同一份 core 源码 + 同一份 `SNAPSHOT_IN` 必得同一份字节。agent CI 的
// `cross-repo-guards` job 正是靠这一点做 `diff` 新鲜度校验（core 的算子目录
// 或闸门判定变了而没人刷新快照 ⇒ 那里红）。
//
// 未设 `SNAPSHOT_OUT` 时本用例 SKIP —— 它不是回归判据，是快照生成器。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"tellurion/pkg/expression"
)

// coreSnapshotProvenance 是快照的来源坐标（与 agent 侧同名结构逐字段对应）。
//
// 只装**确定性**字段：commit / 抓取时间这类每次都会变的值不进快照，否则
// 文件无法逐字节复现，agent CI 的 `diff` 新鲜度校验就会永远红。
type coreSnapshotProvenance struct {
	Source            string `json:"source"`
	Capture           string `json:"capture"`
	RegistryVersion   string `json:"registry_version"`
	RegistryHash      string `json:"registry_hash"`
	OperatorSetDigest string `json:"operator_set_digest"`
}

// coreSnapshotProbe 是一条闸门判定探针。Valid 由本仓 handler 现算。
type coreSnapshotProbe struct {
	Expression string `json:"expression"`
	Valid      bool   `json:"valid"`
	Stage      string `json:"stage,omitempty"`
}

// coreExpressionSnapshot 是落给 agent 的完整快照。
type coreExpressionSnapshot struct {
	Provenance coreSnapshotProvenance `json:"provenance"`
	Operators  json.RawMessage        `json:"operators"`
	GateProbes []coreSnapshotProbe    `json:"gate_probes"`
}

// operatorSetDigest 是算子名集合的规范化摘要：名字升序、以 "\n" 连接后做
// SHA-256。agent 侧用同一算法自证快照未被手改，本仓 pin 用例用同一算法
// 断言注册表未漂移 —— 两侧共用这一个值作为「对的是哪一代算子集」的坐标。
func operatorSetDigest(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	sum := sha256.Sum256([]byte(strings.Join(sorted, "\n")))
	return hex.EncodeToString(sum[:])
}

// TestDumpAgentExpressionSnapshot 生成 / 刷新 agent 侧对拍快照。
func TestDumpAgentExpressionSnapshot(t *testing.T) {
	out := os.Getenv("SNAPSHOT_OUT")
	if out == "" {
		t.Skip("set SNAPSHOT_OUT (and SNAPSHOT_IN) to regenerate the agent parity snapshot")
	}
	in := os.Getenv("SNAPSHOT_IN")
	if in == "" {
		t.Fatalf("SNAPSHOT_IN 未设置：需要现有快照来取 gate_probes[].expression 列表")
	}

	var previous coreExpressionSnapshot
	rawIn, err := os.ReadFile(in)
	if err != nil {
		t.Fatalf("读 SNAPSHOT_IN 失败：%v", err)
	}
	if err := json.Unmarshal(rawIn, &previous); err != nil {
		t.Fatalf("解析 SNAPSHOT_IN 失败：%v", err)
	}
	if len(previous.GateProbes) == 0 {
		t.Fatalf("SNAPSHOT_IN 的 gate_probes 为空：没有要对拍的表达式")
	}

	router := expressionTestRouter(nil)

	catalog := httptest.NewRecorder()
	router.ServeHTTP(catalog, httptest.NewRequest(http.MethodGet, "/api/expression/catalog", nil))
	if catalog.Code != http.StatusOK {
		t.Fatalf("catalog status=%d body=%s", catalog.Code, catalog.Body.String())
	}
	var body struct {
		Availability string          `json:"availability"`
		Operators    json.RawMessage `json:"operators"`
	}
	if err := json.Unmarshal(catalog.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode catalog: %v", err)
	}

	probes := make([]coreSnapshotProbe, 0, len(previous.GateProbes))
	seen := make(map[string]bool, len(previous.GateProbes))
	for _, old := range previous.GateProbes {
		expr := old.Expression
		if expr == "" {
			t.Fatalf("SNAPSHOT_IN 含空表达式探针")
		}
		if seen[expr] {
			continue
		}
		seen[expr] = true

		payload, err := json.Marshal(map[string]string{"expression": expr})
		if err != nil {
			t.Fatalf("encode validate request: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/expression/validate", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rw := httptest.NewRecorder()
		router.ServeHTTP(rw, req)
		if rw.Code != http.StatusOK {
			t.Fatalf("validate %q status=%d body=%s", expr, rw.Code, rw.Body.String())
		}
		var verdict struct {
			Valid bool   `json:"valid"`
			Stage string `json:"stage"`
		}
		if err := json.Unmarshal(rw.Body.Bytes(), &verdict); err != nil {
			t.Fatalf("decode validate %q: %v", expr, err)
		}
		probes = append(probes, coreSnapshotProbe{Expression: expr, Valid: verdict.Valid, Stage: verdict.Stage})
	}

	snapshot := coreExpressionSnapshot{
		Provenance: coreSnapshotProvenance{
			Source:            "tellurion (core) cmd/analysis: GET /api/expression/catalog + POST /api/expression/validate",
			Capture:           "core 真实 handler（httptest 进程内，availability probe 未装 ⇒ unknown）",
			RegistryVersion:   expression.RegistryVersion,
			RegistryHash:      expression.RegistryHash(),
			OperatorSetDigest: operatorSetDigest(expression.AvailableOperators()),
		},
		Operators:  body.Operators,
		GateProbes: probes,
	}

	rawOut, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	rawOut = append(rawOut, '\n')
	if err := os.WriteFile(out, rawOut, 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	t.Logf("wrote %s: operators=%d probes=%d digest=%s",
		out, len(expression.AvailableOperators()), len(probes), snapshot.Provenance.OperatorSetDigest)
}
