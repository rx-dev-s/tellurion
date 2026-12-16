package repoguard

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE ② 的结构护栏：隔夜降级的幂等去重真相
// 必须是 `quant.overnight_degrade_decisions`（Migration 091），进程内不得再出现
// 「只存内存」的去重实现。
//
// 历史：E-V32-3 第一版把去重放在进程内存 map —— 重启后同键会重算一次，多副本
// 各写一份口径。A 路线（CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）落表后，
// 091 已足以支撑「重启后同键重放返回同一决策」：姿态 / 乘数 / 阈值集版本 /
// 降前降后权重 / `missing_inputs` / `triggered_by` / `recorded_at` 都在行里，
// `applied` 由姿态派生、`replayed` 只进响应，因此**不需要第二张表**。
//
// 本守卫钉住四件事（任何一条被改坏都会让「去重退回内存」不声不响地复活）：
//
//  1. 端点必须**先读表回放、后计算**（`h.store.Get(` 出现在 `ApplyOvernightDegrade(` 之前），
//     且首写赢写入口仍在（`h.store.PutIfAbsent(`）；
//  2. 无 store 时必须 503（`overnight_degrade_store_unwired`）——绝不退回内存冒充持久化；
//  3. 生产装配必须接 `postgresOvernightDecisionStore`，且全仓生产源码零命中内存实现
//     （内存 store 只允许作为测试替身存在于 `_test.go`）；
//  4. Migration 091 仍是唯一真相：DDL 由 `allMigrationStatements()` 注册，
//     `ON CONFLICT (job_kind, trading_day) DO NOTHING` 的首写赢语义未变。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

const (
	overnightDedupHandlerFile   = "cmd/analysis/handlers_governance_overnight.go"
	overnightDedupWiringFile    = "cmd/analysis/main.go"
	overnightDedupDDLFile       = "pkg/storage/overnight_decisions.go"
	overnightDedupMigrationFile = "pkg/storage/postgres.go"

	overnightDedupReadSymbol    = "h.store.Get("
	overnightDedupWriteSymbol   = "h.store.PutIfAbsent("
	overnightDedupComputeSymbol = "ApplyOvernightDegrade("
	overnightMemoryStoreSymbol  = "memoryOvernightDecisionStore"
)

// TestOvernightDecisionDedupIsPersistedNotInMemory 守住「去重真相在表，不在进程内存」。
func TestOvernightDecisionDedupIsPersistedNotInMemory(t *testing.T) {
	t.Parallel()

	root := scan.RepoRoot(t)

	// 1. 端点：先读表回放，后计算；写入口仍是首写赢。
	handlerSrc, err := os.ReadFile(filepath.Join(root, overnightDedupHandlerFile))
	if err != nil {
		t.Fatalf("读取 %s 失败：%v", overnightDedupHandlerFile, err)
	}
	handler := string(handlerSrc)
	readIdx := strings.Index(handler, overnightDedupReadSymbol)
	writeIdx := strings.Index(handler, overnightDedupWriteSymbol)
	computeIdx := strings.Index(handler, overnightDedupComputeSymbol)
	if readIdx < 0 {
		t.Errorf("%s 里找不到 %q —— 重启后同键重放必须读表回放，不得只靠进程内去重",
			overnightDedupHandlerFile, overnightDedupReadSymbol)
	}
	if writeIdx < 0 {
		t.Errorf("%s 里找不到 %q —— 首写赢的持久化写入口被移除，决策不再落表",
			overnightDedupHandlerFile, overnightDedupWriteSymbol)
	}
	if computeIdx < 0 {
		t.Errorf("%s 里找不到 %q —— 降级计算入口被移除，本守卫可能已空转",
			overnightDedupHandlerFile, overnightDedupComputeSymbol)
	}
	if readIdx >= 0 && computeIdx >= 0 && readIdx > computeIdx {
		t.Errorf("%s 的读表回放（%q）必须在降级计算（%q）之前 —— 先算再查库会让重启后同键重算一次",
			overnightDedupHandlerFile, overnightDedupReadSymbol, overnightDedupComputeSymbol)
	}
	if !strings.Contains(handler, "overnight_degrade_store_unwired") {
		t.Errorf("%s 缺少 overnight_degrade_store_unwired —— 无 store 时必须 503，绝不退回进程内存冒充持久化",
			overnightDedupHandlerFile)
	}

	// 2. 生产装配接的是 PG 实现，不是内存实现。
	requireProductionSymbol(t, root, overnightDedupWiringFile, "postgresOvernightDecisionStore{",
		"生产装配必须把去重落到 quant.overnight_degrade_decisions")
	wiringSrc, err := os.ReadFile(filepath.Join(root, overnightDedupWiringFile))
	if err != nil {
		t.Fatalf("读取 %s 失败：%v", overnightDedupWiringFile, err)
	}
	if strings.Contains(string(wiringSrc), overnightMemoryStoreSymbol) {
		t.Errorf("%s 里出现 %s —— 生产装配不得使用进程内存去重（重启后同键会重算）",
			overnightDedupWiringFile, overnightMemoryStoreSymbol)
	}

	// 3. 全仓生产源码零命中内存实现（只允许是 _test.go 里的测试替身）。
	var hits []string
	var scanned int
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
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
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		scanned++
		if strings.Contains(string(src), overnightMemoryStoreSymbol) {
			hits = append(hits, filepath.ToSlash(rel))
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("扫描 .go 文件失败：%v", walkErr)
	}
	scan.RequireScanned(t, scanned, 200, "生产 Go 文件（隔夜去重落表守卫）")
	if len(hits) > 0 {
		t.Fatalf("进程内存去重实现回到了生产源码：%v。\n"+
			"幂等去重的唯一真相必须是 quant.overnight_degrade_decisions（Migration 091）："+
			"内存实现只允许作为 _test.go 的测试替身；生产无 store 时端点 503，不回落内存",
			hits)
	}

	// 4. Migration 091 仍是唯一真相：DDL 被注册，首写赢语义未变。
	requireProductionSymbol(t, root, overnightDedupMigrationFile, "OvernightDecisionsSchemaDDL...",
		"Migration 091 不再由 allMigrationStatements() 注册 —— 表不存在时去重会退化成无落点")
	requireProductionSymbol(t, root, overnightDedupDDLFile,
		"ON CONFLICT (job_kind, trading_day) DO NOTHING",
		"首写赢语义被改坏：同一天并发盘前作业会覆盖已定稿的决策")
}
