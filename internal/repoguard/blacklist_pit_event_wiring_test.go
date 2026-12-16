package repoguard

// E-V31-3 的结构护栏：治理黑名单 PIT 必须同时覆盖**两条**回测执行内核。
//
// 历史（2026-12-17 QA 真栈）：名单 PIT 只挂在日频 legacy engine 上，而
// `engine.authority_phase: k3_after` 下同步 / 批量 / walk-forward 的唯一权威
// 执行内核是 `pkg/event` 的事件内核 —— 生产路径上等于没有这道门：公告后的
// 标的照样买入、`Open skipped ... blacklist` 日志为 0；as_of 晚于首回放日的
// run 仍 200 `completed` 并成交。
//
// 本护栏钉四件事，任何一条被摘掉都红：
//  1. 判定本体**恰好一份**（`risk.BlacklistPIT.Blocked` 与拦截日志文本只在
//     `pkg/risk/blacklist_pit.go`）——两条内核各写一套谓词就是下一个回归；
//  2. 事件内核真的有这道门（`DailyConfig.Blacklist` + `risk.AdmitBlacklistOpen`
//     + run 起点 `blacklistStartGuard`，含「事后名单不得回灌」失败语义）；
//  3. 两个生产装配入口（`cmd/analysis/setup.go` / `cmd/worker/main.go`）把
//     日频引擎上已接线的**同一个视图**（`engine.BlacklistPIT()`）喂给
//     `RegisterEventKernel` —— 不传 = 事件内核拿到 nil，门静默变 not_evaluated；
//  4. 视图来源仍在：三个 legacy 引擎构造点仍调 `AttachBlacklistPIT`（事件内核
//     共享的视图由它产出；摘掉它，两条内核一起失去名单）。

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

const (
	// 拦截日志的唯一文本（两条内核共用）。
	blacklistOpenLogText = "Open skipped: symbol blocked by governance blacklist"
	// 判定谓词的唯一定义。
	blacklistBlockedDef = "func (b *BlacklistPIT) Blocked("
	// 判定本体的唯一宿主。
	blacklistPITHost = "pkg/risk/blacklist_pit.go"
)

// TestBlacklistPITGateCoversEventKernel 守住「名单 PIT 不只在 legacy engine 上」。
func TestBlacklistPITGateCoversEventKernel(t *testing.T) {
	t.Parallel()

	root := scan.RepoRoot(t)

	// 1. 判定本体恰好一份：谓词定义与拦截日志文本只许出现在同一文件。
	var owners []string
	scanned := 0
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", "vendor", "node_modules", "testdata", "repoguard":
				// repoguard 自身在断言里带着这些字面量，不能自证其罪。
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		scanned++
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		body := string(src)
		if !strings.Contains(body, blacklistBlockedDef) && !strings.Contains(body, blacklistOpenLogText) {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		owners = append(owners, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("扫描 .go 文件失败：%v", err)
	}
	scan.RequireScanned(t, scanned, 200, "生产 Go 文件（名单 PIT 判定本体扫描）")

	sort.Strings(owners)
	if len(owners) != 1 || owners[0] != blacklistPITHost {
		t.Fatalf("名单 PIT 的判定谓词 / 拦截日志必须**恰好一份**且在 %s，实际出现在 %v。\n"+
			"两条回测内核（日频 legacy engine 与事件内核）必须共用同一个 `risk.BlacklistPIT.Blocked` "+
			"与同一句日志：各写一套谓词时，一条路径拦、另一条放行，而报表看不出差别（E-V31-3 真栈回归形态）",
			blacklistPITHost, owners)
	}

	// 2. 事件内核真的有这道门。
	requireProductionSymbol(t, root, "pkg/event/adapter_daily.go", "Blacklist *risk.BlacklistPIT",
		"DailyConfig 不带名单视图 = 事件内核没有可判的名单（E-V31-3 回归）")
	requireProductionSymbol(t, root, "pkg/event/adapter_daily.go", "risk.AdmitBlacklistOpen(",
		"事件内核的开仓路径不判名单 = 只挂 legacy engine 的老问题原地复活")
	requireProductionSymbol(t, root, "pkg/event/blacklist.go", "func blacklistStartGuard(",
		"事件内核缺 run 起点 as_of 守卫 = 事后名单回灌会静默 completed")
	requireProductionSymbol(t, root, "pkg/event/blacklist.go", "事后名单不得回灌",
		"起点守卫必须给出明确失败语义（不是按事后名单静默拦截）")

	// 3. 两个生产装配入口必须把同一个视图喂给事件内核。
	for _, site := range []string{"cmd/analysis/setup.go", "cmd/worker/main.go"} {
		requireEventKernelBlacklistArg(t, root, site)
	}

	// 4. 视图来源仍在：三个 legacy 引擎构造点接同一份名单。
	for _, site := range []string{
		"cmd/analysis/wiring/modules_analysis.go",
		"cmd/analysis/main.go",
		"cmd/worker/main.go",
	} {
		requireProductionSymbol(t, root, site, ".AttachBlacklistPIT(",
			"legacy 引擎不再装名单 PIT = 事件内核共享的视图变 nil，两条内核一起失去这道门")
	}
}

// requireEventKernelBlacklistArg 断言某个装配文件里的 `RegisterEventKernel(`
// 调用带上了名单视图实参（`engine.BlacklistPIT()`）。
//
// 只读调用后的一小段窗口：调用可能跨行，窗口取 400 字节足够覆盖参数表；
// 传 nil / 不传的装配会让事件内核静默拿到 not_evaluated，正是要防的形态。
func requireEventKernelBlacklistArg(t *testing.T, root, rel string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("读取 %s 失败：%v", rel, err)
	}
	body := string(src)
	idx := strings.Index(body, "RegisterEventKernel(")
	if idx < 0 {
		t.Fatalf("%s 里找不到 RegisterEventKernel( —— 事件内核的装配入口被搬走或改名，"+
			"本守卫已空转（先确认台账与判据跟着改）", rel)
	}
	window := body[idx:]
	if len(window) > 400 {
		window = window[:400]
	}
	if !strings.Contains(window, "BlacklistPIT()") {
		t.Errorf("%s 的 RegisterEventKernel 调用没有传日频引擎上已接线的名单视图"+
			"（期望实参含 engine.BlacklistPIT()）。\n事件内核是 k3_after 的唯一权威执行内核，"+
			"不传视图 = 名单门在生产路径上 not_evaluated（E-V31-3 真栈回归）", rel)
	}
}
