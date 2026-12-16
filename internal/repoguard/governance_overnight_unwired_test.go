package repoguard

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 的结构护栏：**隔夜缺数据降级必须经
// 盘前作业入口接线，而不是被启动钩子的一次性快照冒充**。
//
// 历史：E-V32-3 的执行面 `risk.Policy.ApplyOvernightDegrade` 此前只被自己的
// 单测调用（core 没有盘前作业入口，`RiskManager` 也没有运行期改配置入口）。
// 那时本守卫钉「零生产调用点」。重开条件（orchestration 落地盘前作业 + core
// 提供降级入口）现已满足：core 新增了 service-only 的
// `POST /api/risk/overnight_degrade`（`cmd/analysis/handlers_governance_overnight.go`），
// 因此本守卫翻转为**接线断言**——判据不放松，反而更具体：
//
//  1. 定义仍在 `pkg/risk/overnight.go`（文件被删空 / 改名时空转成假绿的反向对照）；
//  2. 生产调用点**恰好一个**，且必须是盘前降级入口文件
//     `cmd/analysis/handlers_governance_overnight.go`——出现第二个调用点（尤其是
//     启动钩子里的「进程启动那一刻快照」）就是回归，必须红；
//  3. 调用点必须登记清楚「哪个作业 / 哪个交易日 / 审计写哪里」三件事
//     （文件里必须出现 `preopen` / `trading_day` / `run_evidence` 三个词）——
//     这正是重开条件要求的显式动作，缺一即判据未落地；
//  4. 反向：不得出现在启动装配（`main.go` / `kernel_wiring.go`）里——那会把
//     「按交易日的盘前降级」退化成「进程启动时缺不缺数据」的一次性快照；
//  5. 启动装配必须把入口的装配事实交给就绪态（`BindOvernightHook(`）——
//     否则入口明明接了，启动日志仍会报 `hook_unwired`，正是 2026-12-16 订正前的假值。
//
// 文件名沿用历史（`unwired`）：内容已从「零生产调用点」翻转为接线断言。

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

// 只认**调用/定义形态**（`ApplyOvernightDegrade(`），不认散文里点名字：
// 台账、就绪态文本与注释里写「wired through premarket entry」是我们留下的证据。
const (
	overnightDegradeSymbol = "ApplyOvernightDegrade("
	// 定义处：唯一允许出现该符号的非测试生产文件。
	overnightDegradeHomeFile = "pkg/risk/overnight.go"
	// 唯一允许的生产调用点：E-V32-3 的 service-only 应用入口。
	overnightDegradeCallerFile = "cmd/analysis/handlers_governance_overnight.go"
	// 启动装配把入口的装配事实交给就绪态的唯一入口。
	overnightHookBindSymbol = "BindOvernightHook("
)

// TestOvernightDegradeIsWiredThroughPremarketEntry 守住「隔夜降级真的接了盘前作业入口」。
func TestOvernightDegradeIsWiredThroughPremarketEntry(t *testing.T) {
	t.Parallel()

	root := scan.RepoRoot(t)
	var callers []string
	var scanned int
	var defined bool
	var callerSrc string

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
		callers = append(callers, rel)
		if rel == overnightDegradeCallerFile {
			callerSrc = string(src)
		}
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
	if len(callers) == 0 {
		t.Fatalf("隔夜降级在 core 又退回到「零生产调用点」——E-V32-3 的接线被移除了。"+
			"调用方应是 %s 的 service-only 入口，不是删除它", overnightDegradeCallerFile)
	}

	sort.Strings(callers)
	if len(callers) != 1 || callers[0] != overnightDegradeCallerFile {
		t.Fatalf("隔夜降级的生产调用点必须**恰好一个**且在 %s，实际得到 %v。\n"+
			"出现第二个调用点（尤其启动钩子里的「进程启动那一刻快照」）就是回归："+
			"它既不对应交易日，也没有审计口径。新增调用点前先改本守卫并在 docs/TASKS.md 的 "+
			"CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 里写清「哪个作业、哪个交易日、审计写哪里」",
			overnightDegradeCallerFile, callers)
	}

	// 调用点必须把重开条件要求的三件事登记在代码里：哪个作业 / 哪个交易日 / 审计写哪里。
	for _, token := range []struct{ tok, why string }{
		{"preopen", "哪个作业（job_kind=preopen）"},
		{"trading_day", "按哪个交易日"},
		{"run_evidence", "审计写到哪里（run.run_evidence / kind=premarket_job）"},
	} {
		if !strings.Contains(callerSrc, token.tok) {
			t.Errorf("%s 缺少 %q —— 重开条件要求调用点写清「%s」，缺一即判据未落地",
				overnightDegradeCallerFile, token.tok, token.why)
		}
	}

	// 反向：绝不允许被启动装配里的一次性快照冒充。
	for _, forbidden := range []string{
		"cmd/analysis/main.go",
		"cmd/analysis/kernel_wiring.go",
		"cmd/analysis/setup.go",
	} {
		for _, caller := range callers {
			if caller == forbidden {
				t.Errorf("隔夜降级出现在启动装配 %s 里 —— 那是「进程启动那一刻缺不缺数据」的一次性快照，"+
					"不是按交易日的盘前降级。降级只能经 %s 的盘前入口触发", forbidden, overnightDegradeCallerFile)
			}
		}
	}

	// 就绪态的入口装配事实必须来自真实装配：启动装配不绑定，日志就会继续报
	// `hook_unwired`（已接线的门被报成未接线）。
	requireProductionSymbol(t, root, "cmd/analysis/kernel_wiring.go", overnightHookBindSymbol,
		"启动装配不绑定盘前入口的装配事实 = 就绪态把已接线的门报成 hook_unwired")
}
