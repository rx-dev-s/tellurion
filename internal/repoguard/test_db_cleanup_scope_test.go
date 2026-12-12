package repoguard

// A2（backend-test-validity-audit-remediation-plan，2026-12-12）：测试里不许
// 无范围清表。
//
// 背景：库侧测试的断言几乎都以「表里只有本用例的数据」为前提。一条
// `DELETE FROM x` / `TRUNCATE` / `DROP TABLE` 作用到真实库上时，会把别人的
// 数据当成自己的前置状态、再顺手删掉（审计 P0-1；DATA-09 的同类事故）。
// 修法有两条，缺一不可：
//
//  1. 清场只删本测试创建的数据（按 id / 名 / 幂等键收窄）；
//  2. 把它变成门禁 —— 靠人记得写 WHERE 已经被证明会失败。
//
// 判据（AST 只看**字符串字面量**，注释与标识符不算）：
//   - `DELETE FROM` 而同一字面量里没有 `WHERE` → 红；
//   - `TRUNCATE` / `DROP TABLE` / `DISABLE TRIGGER` → 红。
//
// 为什么用「同一字面量」而不是跨表达式分析：跨字面量拼接（`"DELETE FROM " +
// table + " WHERE …"`）会让判据依赖实现细节，容易变成假绿。约定是 SQL 写成
// 单字面量（需要动态表名就走 fmt.Sprintf，两种风格在仓内都有先例）。
//
// 豁免按「文件 + 类别 + 理由」登记，不许整文件豁免。每条豁免都必须回答：
// 为什么这条语句的破坏面被别的东西兜住了（隔离库 / 一次性表 / 非执行语义）。
//
// 破坏验证（施工时实做）：往任一 `_test.go` 加一行无 WHERE 的
// `` `DELETE FROM users` `` ⇒ 本护栏红；删掉后复绿。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"tellurion/pkg/testutil/scan"
)

// cleanupExemption 是单文件、单类别的豁免。reason 必填，读代码的人要能据此
// 判断「这条没有收窄是不是合理的」。
type cleanupExemption struct {
	delete         bool // 允许无 WHERE 的 DELETE FROM
	truncate       bool // 允许 TRUNCATE
	dropTable      bool // 允许 DROP TABLE
	disableTrigger bool // 允许 DISABLE TRIGGER
	reason         string
}

var unscopedCleanupExemptions = map[string]cleanupExemption{
	"pkg/storage/integration_test.go": {
		truncate: true,
		reason: "dockertest 每次起一个全新 PG 容器（TestMain 建库），TRUNCATE 四张表只在" +
			"这个一次性容器里生效；失败时容器销毁，不存在共享库可污染。",
	},
	"pkg/storage/migrate_guard_integration_test.go": {
		dropTable: true,
		reason: "迁移守卫用例的破坏腿：它先 DROP 自己刚 CREATE 的临时表/旧账本表，再断言" +
			"迁移能重建；DROP 的对象就是本用例创建的，且运行在 -tags=integration 的隔离库上。",
	},
	"internal/recon/recon_test.go": {
		delete:    true,
		truncate:  true,
		dropTable: true,
		reason: "这些语句是「只读 SQL 判别器」的测试夹具（assertReadOnlySQL 的输入），" +
			"从不被执行；它们的存在正是为了证明写语句会被拒绝。",
	},
	"pkg/backtest/pit_audit_wiring_test.go": {
		disableTrigger: true,
		reason: "sandbox.pit_audit_log 是只追加审计表，唯一可行的测试清理是先禁用用户触发器，" +
			"再按 context_id 收窄删除；删除本身带 WHERE。",
	},
	"pkg/sandbox/audit_pg_test.go": {
		disableTrigger: true,
		reason:         "同上：只追加审计表，禁用触发器是为了删除本用例按 context_id 写入的行。",
	},
	"internal/champion/freeze_pg_test.go": {
		disableTrigger: true,
		reason: "冻结链日志是只追加哈希链，篡改/清理腿必须先禁用用户触发器；删除与更新都按" +
			"strategy_id 收窄，且用例前置断言日志里没有别的策略的事件。",
	},
}

var (
	reDeleteFrom     = regexp.MustCompile(`(?is)\bdelete\s+from\b`)
	reWhere          = regexp.MustCompile(`(?is)\bwhere\b`)
	reTruncate       = regexp.MustCompile(`(?i)\btruncate\b`)
	reDropTable      = regexp.MustCompile(`(?is)\bdrop\s+table\b`)
	reDisableTrigger = regexp.MustCompile(`(?is)\bdisable\s+trigger\b`)
)

func TestTestFilesDoNotWipeTablesWithoutScope(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	fset := token.NewFileSet()

	var (
		scanned       int
		scopedDeletes int
		offenders     []string
	)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "repoguard":
				// repoguard 自身：护栏文件里必然写着这些字面量（包括本文件的
				// 注释与断言消息），不能自证其罪；它不连库。
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel := fileRel(root, path)
		if rel == "" {
			return nil
		}
		scanned++
		ex := unscopedCleanupExemptions[rel]

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr // 语法错由 go build / go vet 负责
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, unqErr := strconv.Unquote(lit.Value)
			if unqErr != nil {
				return true
			}
			line := fset.Position(lit.Pos()).Line
			add := func(kind string) {
				offenders = append(offenders, rel+":"+strconv.Itoa(line)+"  "+kind)
			}

			if reDeleteFrom.MatchString(s) {
				if reWhere.MatchString(s) {
					scopedDeletes++
				} else if !ex.delete {
					add("无 WHERE 的 DELETE FROM")
				}
			}
			if reTruncate.MatchString(s) && !ex.truncate {
				add("TRUNCATE")
			}
			if reDropTable.MatchString(s) && !ex.dropTable {
				add("DROP TABLE")
			}
			if reDisableTrigger.MatchString(s) && !ex.disableTrigger {
				add("DISABLE TRIGGER")
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("遍历测试文件失败: %v", err)
	}

	if len(offenders) > 0 {
		t.Fatalf("这些测试里出现了无范围清表（A2：清场只能删本测试创建的数据）：\n%s\n"+
			"改法：DELETE 补 WHERE（按 id / 名 / 幂等键等本用例写入的标识收窄），"+
			"前置状态改成「断言为空，非空则 skip」。确需豁免须在 "+
			"unscopedCleanupExemptions 里按类别登记理由，不许整文件豁免。",
			strings.Join(offenders, "\n"))
	}

	// 自证：真扫到了测试文件，且真识别出了成规模的**已收窄** DELETE ——
	// 否则「零 offender」可能只是扫描根走偏或判据失效。
	scan.RequireScanned(t, scanned, 300, "测试文件（无范围清表扫描）")
	if scopedDeletes < 20 {
		t.Fatalf("只识别出 %d 条带 WHERE 的 DELETE FROM 字面量（期望 > 20）—— "+
			"判据可能失效，本护栏的「零 offender」不可信", scopedDeletes)
	}
}
