// 与 tellurion-agent 的对拍快照对锁（`CORE-V2-GATES-UNWIRED` 重开条件 ②）。
//
// ─── 锁的是什么 ──────────────────────────────────────────────────────
// agent 仓 `pkg/ai/gene_pool/testdata/core_expression_snapshot.json` 是本仓
// `cmd/analysis` 表达式端点的快照：算子目录（GET /api/expression/catalog）+
// 逐例闸门判定（POST /api/expression/validate）。它让 agent 在**没有活 core
// 的 CI** 里也能断言「变异候选算子名在目录里、包裹后的表达式过得了闸门」
// ——修掉的是「表达式对拍在 CI 里只有 SKIP、记为未验证」那条缺口。
//
// 本用例是那份快照的**过期报警器**：本仓算子集或 `RegistryVersion` 一变，
// 这里先红 —— 含义是 agent 侧快照已经不对了，不是「测试写错了」。
//
// ─── 变更流程（本仓红了才看）────────────────────────────────────────
//  1. 确认这次注册表改动是**有意**的（新增/改名/删名算子，或语义断代）；
//  2. 用生成器重生成 agent 快照（在 core 仓执行）：
//     SNAPSHOT_IN=<agent 仓 testdata/core_expression_snapshot.json> \
//     SNAPSHOT_OUT=<同路径> CORE_COMMIT=$(git rev-parse HEAD) \
//     go test ./cmd/analysis -run '^TestDumpAgentExpressionSnapshot$'
//  3. 把新快照 `provenance.operator_set_digest` 抄回下面的常量，两仓同批提交。
//
// 摘要算法与生成器 / agent 侧自证一致：算子名升序、以 "\n" 连接后 SHA-256。
// 注意本用例**不**断言字段表：字段增删不改变 agent 侧要对的算子名单。
package expression

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

const (
	// agentSnapshotRegistryVersion 是快照取证时的注册表语义版本。
	agentSnapshotRegistryVersion = "expr-registry-v1"

	// agentSnapshotOperatorSetDigest 是快照取证时的算子名集合摘要（36 个算子）。
	agentSnapshotOperatorSetDigest = "b47e78cd38848a5835d39649227d5438b167fa718992d6e78979dcb48f508171"
)

// TestAgentExpressionSnapshotPin 钉住 agent 侧对拍快照取证的那一代算子集。
func TestAgentExpressionSnapshotPin(t *testing.T) {
	if RegistryVersion != agentSnapshotRegistryVersion {
		t.Errorf("RegistryVersion=%q，而 agent 对拍快照取证于 %q：快照需要重生成（见文件头流程）",
			RegistryVersion, agentSnapshotRegistryVersion)
	}

	names := AvailableOperators()
	sort.Strings(names) // 不依赖 AvailableOperators 当前是否已排序
	sum := sha256.Sum256([]byte(strings.Join(names, "\n")))
	got := hex.EncodeToString(sum[:])

	if got != agentSnapshotOperatorSetDigest {
		t.Errorf("算子集摘要 %s（%d 个算子）与 agent 对拍快照取证的 %s 不同："+
			"agent 仓 pkg/ai/gene_pool/testdata/core_expression_snapshot.json 已过期，"+
			"按本文件头的流程重生成并同步常量（不要只改常量了事）",
			got, len(names), agentSnapshotOperatorSetDigest)
	}
}
