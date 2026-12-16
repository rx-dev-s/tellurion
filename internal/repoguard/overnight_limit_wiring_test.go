package repoguard

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS 的接线护栏：决策必须真的
// **落到执行期限额**，而不是只落库。
//
// 历史：E-V32-3 的端点一度只产出并锁定决策（进程内存去重），
// `StandardRiskEngine` 的限额一行未动。A 路线把决策持久化到
// `quant.overnight_degrade_decisions` 并投影成 `risk.OvernightLimit`，本守卫钉住
// 三处缺一不可的接线：
//
//  1. 端点首次持久化 / 重放后必须调用 `ApplyOvernightLimit`（去掉它 = 库里写了一条
//     永远不会生效的决策）；
//  2. 启动装配必须调用 `restoreOvernightLimit`（去掉它 = 重启后当天的降级消失，
//     跨重启正确性归零）；
//  3. 裁决热路径必须读覆盖层合成结果 `effectiveLimitsFor`（去掉它 = 覆盖层只存不用，
//     与「限额一行未动」无差别）。
//
// 反向：`ApplyOvernightDegrade(`（纯计算）仍只允许出现在盘前入口文件，由
// `governance_overnight_unwired_test.go` 单独钉住——本守卫不重复那条判据。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

const (
	overnightLimitApplySymbol   = "ApplyOvernightLimit("
	overnightLimitRestoreSymbol = "restoreOvernightLimit("
	overnightLimitComposeSymbol = "effectiveLimitsFor("
)

// requireProductionSymbol 断言 rel 的非测试源码里出现 symbol。
func requireProductionSymbol(t *testing.T, root, rel, symbol, why string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("读取 %s 失败：%v", rel, err)
	}
	if !strings.Contains(string(src), symbol) {
		t.Errorf("%s 里找不到 %q —— %s", rel, symbol, why)
	}
}

// TestOvernightLimitReachesExecutionLimits 守住「决策 → 执行期限额」的整条接线。
func TestOvernightLimitReachesExecutionLimits(t *testing.T) {
	t.Parallel()

	root := scan.RepoRoot(t)

	// 1. 端点：持久化之后必须换出覆盖层。
	requireProductionSymbol(t, root, "cmd/analysis/handlers_governance_overnight.go",
		overnightLimitApplySymbol,
		"端点只落库不 apply = 写了永远不生效的决策（CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）")

	// 2. 启动装配：必须 LoadToday + apply（跨重启正确性）。
	requireProductionSymbol(t, root, "cmd/analysis/main.go",
		overnightLimitRestoreSymbol,
		"启动期不恢复当日决策 = 重启后降级消失，跨重启正确性归零")

	// 3. 裁决热路径：必须读「快照 base + 覆盖层」的合成结果。
	requireProductionSymbol(t, root, "pkg/risk/checkorder.go",
		overnightLimitComposeSymbol,
		"CheckOrder 不读覆盖层 = 降级只存不用，与「限额一行未动」无差别")
}
