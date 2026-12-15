package repoguard

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 的结构护栏：**隔夜缺数据降级在 core 没有挂点**。
//
// `risk.Policy.ApplyOvernightDegrade`（V-32.P5 / E-V32-3 的执行面）今天只被自己的
// 单测调用：它的调用方是**盘前 / 日初作业**（`I-V32.P3`，属 `tellurion-orchestration`），
// 而 core 既没有盘前作业入口，`RiskManager` 也没有运行期改配置入口（那会把「降级」
// 变成一个新的热更新特性，须另立单裁决）。
//
// 为什么要一道守卫：这条门最容易被「顺手接线」——在某个启动钩子里按当前时刻调一次
// `ApplyOvernightDegrade`，看起来像接线，实际是「进程启动那一刻缺不缺数据」的一次性
// 快照，既不对应交易日，也没有审计口径。它不会让任何测试变红，只会让台账上的
// `no_core_hook` 变成一句假话。
//
// 本守卫钉两件事：
//  1. `ApplyOvernightDegrade` 在**生产代码**里的调用点为零（定义处与 `_test.go` 不算）；
//  2. 正向对照：定义本身仍在 `pkg/risk/overnight.go` —— 文件被删空 / 改名时这条守卫
//     否则会因为「找不到任何调用点」而空转成假绿。
//
// 重开条件：orchestration 落地盘前作业并需要 core 执行降仓（台账该条的重开条件 ②）。
// 那时改这里的白名单是**显式动作**：新增生产调用点必须同批登记它归属哪个作业、
// 按哪个交易日、审计记录写到哪里。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

// 只认**调用/定义形态**（`ApplyOvernightDegrade(`），不认散文里点名字：
// 台账、就绪态文本与注释里写「zero production caller」正是我们要留下的证据。
const (
	overnightDegradeSymbol = "ApplyOvernightDegrade("
	// 定义处：唯一允许出现该符号的非测试生产文件。
	overnightDegradeHomeFile = "pkg/risk/overnight.go"
)

// TestOvernightDegradeHasNoProductionCaller 守住「core 无隔夜降级挂点」这一事实。
func TestOvernightDegradeHasNoProductionCaller(t *testing.T) {
	t.Parallel()

	root := scan.RepoRoot(t)
	var violations []string
	var scanned int
	var defined bool

	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", "vendor", "node_modules", "testdata", "repoguard":
				// repoguard 自身在断言里带着该字面量，不能自证其罪。
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		scanned++
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if !strings.Contains(string(src), overnightDegradeSymbol) {
			return nil
		}
		if rel == overnightDegradeHomeFile {
			defined = true
			return nil
		}
		violations = append(violations, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("扫描 .go 文件失败：%v", err)
	}

	scan.RequireScanned(t, scanned, 200, "生产 Go 文件（隔夜降级挂点扫描）")

	if !defined {
		t.Fatalf("%s 里找不到 %s —— 执行面被删除或改名，本守卫已空转（先确认台账与判据跟着改）",
			overnightDegradeHomeFile, overnightDegradeSymbol)
	}
	if len(violations) > 0 {
		t.Errorf("隔夜缺数据降级出现了生产调用点：%v\n"+
			"core 没有盘前/日初作业入口（I-V32.P3 在 tellurion-orchestration），%s 在 core 侧必须零生产调用点。"+
			"若这确实是接线，先改本守卫并在 docs/TASKS.md 的 CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 里"+
			"写清「哪个作业、哪个交易日、审计写哪里」，不要用启动钩子的一次性快照冒充降级",
			violations, overnightDegradeSymbol)
	}
}
