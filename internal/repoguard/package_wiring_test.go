package repoguard

// AUD-45 / AUD-46 (ODR-065) structural guard: **every package under pkg/ and
// internal/ must have at least one importer inside this module**, unless it is
// named in unwiredPackages with a reason; and **a package named in
// retiredPackages must not exist at all**.
//
// Why this exists. AUD-43 was registered as "pkg/testutil has zero importers".
// That was true — and true of **13** packages, not one. The repo deliberately
// keeps capability packages that are written and tested *before* they are
// wired (P2-5 「删的是服务不是能力」, P2-9wire 「零件先写、后接线」). So
// "zero importers" is not by itself a defect. But it is a state that should be
// **visible and deliberate** rather than discovered by accident, which is
// exactly what happened here.
//
// AUD-46 then split the 13: pkg/metrics turned out not to be "awaiting wiring"
// but a **competing implementation** (ADR-017 §1's four core metrics live in
// pkg/observability; wiring both would double-register a metric and panic), so
// it was retired — and retirement needs the second half, the assertion that it
// does not come back.
//
// The importer set is derived from the source (go/ast over every .go file), not
// from a hand-written list — a hand-written list goes stale the moment someone
// adds a package, and then the guard is green while the repo is not
// (PITFALLS §41). The allowlist therefore only has to name the exceptions, and
// it is self-policing: an entry whose package has since gained an importer is
// reported as stale and must be deleted.
//
// Boundary of this check:
//   - Only pkg/** and internal/** are inspected. cmd/** are entry points and
//     have no importers by design.
//   - A directory with no non-test .go file is skipped: a test-only package is
//     not importable, so "zero importers" says nothing about it. (This package
//     is itself test-only, so it does not check itself.)
//   - Imports are collected from every parsed **non-test** .go file
//     **regardless of build constraints**, so a package imported only by a
//     platform-gated file still counts as imported. The check is therefore
//     conservative: it can miss a dead package, never invent one.
//   - `_test.go` imports do NOT count as consumers (2026-12-08, V3A-10). Before
//     this, an external test package (`package foo_test`) was enough to clear a
//     package, which is exactly how `pkg/portfolio/rebalance` looked "wired"
//     while no production code imported it. A test-only consumer proves the
//     package compiles, not that it runs.
//   - Transitive deadness is not detected. If a wired package imports an
//     unwired one, the latter is counted as imported.
//   - Files that fail to parse are reported as errors, not skipped silently.

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unwiredPackages maps an import path to a decision record. Every entry is a
// deliberate keep: reason, owner, wiring condition, and — for a package that is
// waiting on wiring — an expiry date. "到期未接则删" is enforced by
// TestUnwiredPackagesAreOwnedAndTimeBoxed. An entry that has gained an importer
// is stale and must be removed (the test reports it).
//
// 永久保留（示例资产 / 测试底座）不是「待接线」：这类条目的 WiringCondition
// 必须以「不接线」开头且不带到期日，否则到期检查会把它当成欠账。
type unwiredPackage struct {
	Reason          string
	Owner           string
	ExpiresOn       string // YYYY-MM-DD；空 = 永久保留（WiringCondition 以「不接线」开头）
	WiringCondition string
}

// 2026-09-22 (AUD-45) initial inventory — 13 packages.
// 2026-09-22 (AUD-46) pkg/metrics removed from this list and retired instead:
// it was a competing implementation of ADR-017 §1's four core metrics, which
// pkg/observability already implements. See retiredPackages below.
// 2026-10-09 (K4) pkg/backtest/marketimpact removed from this list: K4
// (commit 6e87f8c) 把平方根冲击模型接进了 pkg/backtest/execution/execution.go
// 的 "impact" 滑点分支，它不再是死代码。本条由本护栏自己报出 —— 白名单
// 一旦列了「已经有人用」的包，就在替死代码打掩护。
//
// 2026-11-13 (CORE-DEAD-PACKAGE-DISPOSITION，主任裁决)：12 包 → 9 包。
// 交易三包（集合竞价 / 融资融券 / 期权）退役，工具 9 包保留。逐包归属：
//
//	包                                性质                        owner  去留 / 重开
//	pkg/api                           工具 · API 版本化中间件      core   保留；服务统一改成 /api/v1 时接线
//	pkg/alert/systemalert             工具 · 运维告警             core   保留；运维告警链路落地时接线
//	pkg/testutil                      工具 · DB 集成测试底座       core   删除（2026-12-15，零真实 import）
//	pkg/id                            工具 · ULID 生成器           core   删除（2026-12-15，原消费者已退役）
//	pkg/strategy/monitor              工具 · 策略健康监测          core   保留；消费者在 agent 仓
//	pkg/mining                        工具 · 挖掘流水线            core   保留；等 AI 线执行入口
//	pkg/sync                          工具 · 同步作业队列          core   删除（2026-12-16，语义已由 data 承接）
//
// 交易三包不是工具：`auction`（集合竞价）、`margin`（两融）、`options`（期权）
// 都属交易能力，零 HTTP 入口、用户不可达，且当前阶段不做实盘 / 不扩交易品种。
// 裁决 = 退役，理由与重开条件见 retiredPackages。
var unwiredPackages = map[string]unwiredPackage{
	"tellurion/pkg/api": {
		Reason:          "P2-16 API 版本化基础设施（APIVersionMiddleware）；各服务目前各自手写 /api/v1",
		Owner:           "core",
		ExpiresOn:       "2027-06-30",
		WiringCondition: "各服务统一改 /api/v1 并接入 APIVersionMiddleware 时接线；到期未接则删",
	},
	"tellurion/pkg/alert/systemalert": {
		Reason:          "系统级运维告警（数据同步停滞 / 回测失败 / 策略退化）",
		Owner:           "core",
		ExpiresOn:       "2027-06-30",
		WiringCondition: "运维告警链路落地并注入 systemalert 时接线；到期未接则删",
	},
	// 2026-10-24 (QT-26)：pkg/sandbox/wasm 从本表移除 —— pkg/backtest 的
	// wasmSignalProvider 已把它接进真实回测（artifact → 逐 bar → 信号 → 成交）。
	//
	// 2026-12-15（CORE-DEAD-CODE-CLEANUP-2026-12 第 3 件）：pkg/testutil **根包**
	// （testdb.go）零真实 import，已删除。它不能进 retiredPackages：父目录仍住着
	// pkg/testutil/scan（护栏底座，见本表末条），目录存在性断言会把 scan 误判成
	// 「退役包复活」。pkg/id 则整目录删除并进 retiredPackages（见下）。
	// 2026-12-15（CORE-DEAD-CODE-CLEANUP-2026-12 第 2 件）：AI 拆仓后 sandbox
	// runner / staticcheck 在 core 内零导入者；原理由「消费者在 agent 仓、经
	// module 依赖」与 AGENTS §0 硬规则 1 矛盾（module path 单段，任何仓无法
	// require core），故退役并从本表删除。见 retiredPackages 同两条。
	// 2026-12-01（CORE-V2-W5-V30-P5P6）：pkg/sandbox **根包**已从本表移除 ——
	// WASM 宿主的 on-bar 取数已改走 sandbox.Frame（as-of 截断），越权路径写
	// sandbox.pit_audit_log（pkg/sandbox/wasm/pit_wiring.go），因此它有了生产
	// 导入者。本护栏的规则在这里再次生效：白名单只列「当前无人用」的包。
	// 2026-11-30（CORE-V2-P2A-A）：pkg/strategy/monitor 已从本表移除 —— 它重新
	// 有了生产导入者（pkg/backtest 的 run 收尾监控），不再是死代码。这正是本
	// 护栏「白名单条目一旦有人用就变陈旧、必须删掉」的那条规则在起作用。
	// 2026-12-01：internal/champion 已从本表移除 —— P1d-b 之后它有了生产导入者
	// （cmd/analysis 的 handlers_champion.go / champion_stage_source.go / main.go），
	// 按本护栏的规矩（白名单只列「当前无人用」的包）删掉条目。这正是
	// 「条目一旦有人用就变陈旧、必须删掉」那条规则在起作用，不要往回加。
	// pkg/mining 已于 V2.0 W3（I-V13.P3）接线：消费者 = cmd/analysis 的因子
	// 登记/签核只读入口（GET /api/factor/registrations）与因子分析计算闸门
	// （发现/解析走账本，草稿参与计算硬失败）。按本护栏的规矩（白名单只列
	// 「当前无人用」的包）删掉条目，2026-12-01。
	// 2026-11-08（SVC-CORE-DATA-RETIRE）：pkg/sync 的生产导入者是 cmd/data
	// 的同步 handler（NewSyncHandler 注册 workerPool.Cancel），该目录已整删。
	// 2026-12-16（CORE-SYNC-MIGRATE-TO-DATA）：包本体与用例已整目录删除，
	// 语义由 tellurion-data 的 internal/sync 承接 —— 评估结论 = 原本**不覆盖**
	// （① running 作业取消不了 ② 没有 SetRunningCanceller 等价物），两条缺口
	// 在 data `DATA-SYNC-CANCEL-EQUIV` 补齐（`RunningRegistry` + `CancelJob`
	// 放开 running）之后才退场。它不能只从本表删掉：不留反证，第二个同步队列
	// 会被悄悄写回来。故本条目移入 retiredPackages（见下）。
	// 2026-12-01（V2.0 W0）：V2.0 能力先写、W1/W2 接线（V-10 / V-19 / V-01）。
	// 两个包都是设计 §1 在 W0 明确要求「先落地最小切片」的能力：
	//   - pkg/state（V-10.P1~P3 / V-23.P2）：状态模型 + 纯转移 + InfoSet；
	//   - pkg/feature（V-19.P2）：FeatureMap 强类型读写与显式缺失。
	// 生产消费者（事件内核 / 引擎按键取值 / 归一化）分别在 W1/W2 接线；
	// 到那时这两条条目会因「已有人 import」被本护栏自己报成陈旧并删除。
	// pkg/decision 不在此列：它已有生产导入者（pkg/storage 的决策账本适配器）。
	"tellurion/pkg/state": {
		Reason:          "V2.0 W0 能力先写、W1/W2 接线（V-10 状态机 / V-23 InfoSet）",
		Owner:           "core",
		ExpiresOn:       "2027-06-30",
		WiringCondition: "V2.0 W1/W2 事件内核 / 引擎按键取值接线；到期未接则删",
	},
	// 2026-12-01（V2.0 W5，I-V42.P1/P6）：pkg/router 已从本表移除 —— 生产导入者
	// = cmd/analysis 的 wiring.BuildRouterRuntime（模型工件 → 后处理 → 门禁 →
	// Activate → Route）与 handlers_risk.go 的只读决策端点。按本护栏的规矩
	// （白名单只列「当前无人用」的包）删掉条目；不要往回加。
	// pkg/feature 已于 V2.0 W2（V-20.P1）接线，生产导入者：
	// pkg/backtest/factor_derive.go、pkg/backtest/provenance.go、pkg/expression/registry.go。
	// 按本护栏的规矩（白名单只列「当前无人用」的包）删掉白名单条目。
	// pkg/ledger 已于 V2.0 W3（I-V17.P6）接线：消费者 = pkg/trading 的 paper 成交
	// 写账本，故按同一条规矩删掉白名单条目（2026-12-01）。
	// 2026-12-07（V3 M1 T3）：pkg/portfolio/policy 先落地（PortfolioPolicy →
	// TargetPortfolio 的确定性构建 + policy_hash / 组合快照 hash；ADR-053 D4 把
	// 这三段算法的 owner 判给 core）。它当时的临时白名单写的是「T4 的
	// pkg/portfolio/rebalance 接线后删」。
	// 2026-12-07（V3 M1 T4）：已按那句话删掉本条 —— `pkg/portfolio/rebalance`
	// 的生产代码直接调 `policy.SnapshotHash`（组合身份的唯一实现，不重写），
	// 因此 policy 有了真实导入者；本护栏把旧条目报成陈旧，这正是它在起作用。
	// 不要往回加：白名单只列「当前零导入者」的包。
	//
	// 2026-12-08（V3A-10，审计偏差修复）：`pkg/portfolio/rebalance` 曾靠「外部测试包
	// import」被算成「有导入者」——那只能证明它能编译，不能证明它跑在生产上。
	// 本护栏从本批起只认非 `_test.go` 的 import。同日 R1-1 在
	// `pkg/backtest/portfolio_chain.go` 里落了生产导入（默认实现委派
	// `rebalance.Build`），因此本条**不应重新加回**；「装配层是否真的注入」
	// 由 R1-2 的装配测试单独判，不再由本护栏替它兜底。
	// 2026-12-08（V3A-10）：收紧口径后浮现的「只有测试导入」的包——不是新问题，
	// 是原来被「测试包 import 也算导入者」遮住的事实。
	// `tellurion/pkg/event` 原在此列（K1 骨架只有测试引用）；2026-12-09 K3 注册后
	// `cmd/analysis/wiring/event_kernel.go` 生产导入它，按白名单规则删除本条。
	"tellurion/pkg/strategy/examples": {
		Reason:          "示例策略（value_momentum），生产插件注册表不包含它，仅测试用作基准策略",
		Owner:           "core",
		WiringCondition: "不接线（永久保留为示例资产）",
	},
	"tellurion/pkg/testutil/scan": {
		Reason:          "结构性护栏共用的扫描底座，消费者按定义就是各包的 `_test.go`；它不是生产能力，不进生产导入者统计",
		Owner:           "core",
		WiringCondition: "不接线（测试基础设施，消费者按定义是 _test.go）",
	},
}

// retiredPackages maps an import path that was deliberately deleted to the
// reason it must not come back. Retiring something is not just deleting the
// code: without this assertion a later change can silently re-introduce it and
// nothing goes red (AUD-33 taught this — deleting the old `mustHave` lines left
// no resistance at all).
//
// 2026-09-22 (AUD-46): pkg/metrics.
// 2026-10-25 (QT-73): 横切五包（errors / decimal / clock / logging / httpclient）
// 已整目录切到 github.com/ruoxizhnya/tellurion-kit，core 侧不留转发壳。同一能力
// 只保留一份实现，旧副本若再出现就说明有人把两份实现又摆回来了。
var retiredPackages = map[string]string{
	"tellurion/pkg/metrics":    "ADR-017 §1 的四个核心指标（backtest_duration_seconds / http_client_requests_total / llm_tokens_total / cache_hit_ratio）由 pkg/observability 实现（deps.Metrics *observability.Metrics）。pkg/metrics 是竞争实现，只与它重叠一个指标名 —— 两者同时接线会重复注册 backtest_duration_seconds 并 panic。要加指标请加进 observability（一个注册表）",
	"tellurion/pkg/errors":     "已切至 github.com/ruoxizhnya/tellurion-kit/errors（QT-73 一期）",
	"tellurion/pkg/decimal":    "已切至 github.com/ruoxizhnya/tellurion-kit/decimal（QT-73 一期）",
	"tellurion/pkg/clock":      "已切至 github.com/ruoxizhnya/tellurion-kit/clock（QT-73 一期）",
	"tellurion/pkg/logging":    "已切至 github.com/ruoxizhnya/tellurion-kit/logging（QT-73 一期）",
	"tellurion/pkg/httpclient": "已切至 github.com/ruoxizhnya/tellurion-kit/httpclient（QT-73 一期）",
	// 2026-11-07 (QT-75)：二期两包（statistics / httpserver）整目录切 kit。
	// httpserver 的 gin 回环包装（LoopbackOnly）按 kit 的分工留在应用层
	// （pkg/bootstrap/loopback.go），core 侧不留横切包。
	"tellurion/pkg/statistics": "已切至 github.com/ruoxizhnya/tellurion-kit/statistics（QT-75 二期）",
	"tellurion/pkg/httpserver": "已切至 github.com/ruoxizhnya/tellurion-kit/httpserver（QT-75 二期）；gin 回环包装留在 pkg/bootstrap/loopback.go",
	// 2026-11-08（SVC-CORE-DATA-RETIRE）：数据面整套退役，数据同步/ETL/
	// 因子计算的唯一 owner 是数据服务仓；core 只经 HTTP 读。
	"tellurion/pkg/data":        "数据面（connector / ETL / 因子计算）已退役，owner 迁至数据服务仓；core 不得再持有实现或 DDL/写点（SVC-CORE-DATA-RETIRE）",
	"tellurion/pkg/data/source": "多源同步 / ETL 管线已退役，随 pkg/data 整目录删除（SVC-CORE-DATA-RETIRE）",
	// 2026-12-16（CORE-SYNC-MIGRATE-TO-DATA）：同步作业队列 / worker pool 整目录
	// 退役。唯一生产入口 cmd/data 已于 2026-11-08 删除，此后它零生产导入者；语义
	// owner 是 tellurion-data 的 internal/sync（同包承接作业队列 / 租约 / 排程，并在
	// `DATA-SYNC-CANCEL-EQUIV` 补齐了 `SetRunningCanceller` 的等价物 —— 退场前该语义
	// 一度是缺口）。重开条件 = data 的作业层被废弃且 core 重新需要进程内同步队列，
	// 届时按 data 的租约模型重写，而不是复活本包。
	"tellurion/pkg/sync": "同步作业队列 / worker pool；生产入口 cmd/data 已退役（2026-11-08），语义由 tellurion-data:internal/sync 承接（CORE-SYNC-MIGRATE-TO-DATA，2026-12-16）",
	// 2026-11-10（SVC-CORE-BROKER-RETIRE 步骤 B）：交易通道实现整套退役。
	"tellurion/pkg/trading/broker/xtp": "XTP 券商适配已删除；core 的唯一真实通道是 broker HTTP（pkg/brokerhttp），券商适配 owner 在 tellurion-broker 仓",
	// 2026-11-13（CORE-STOCKSTATE-DISPOSITION，主任裁决 B）：证券状态 / 退市整理期
	// 强平校验整包退役 —— 语义绑死 `trading.LiveTrader`，而 ROADMAP §明确不做
	// 实盘交易、broker ADR-0003 把真钱通道定为当前不实施；6 条路由零注册、
	// registry 零构造，属"永远不会被执行"的实盘风控代码。重开条件 = broker
	// ADR-0003 的 P1~P5 满足且启动实盘通道时，按该 ADR 重建而非复活本包。
	"tellurion/pkg/trading/stockstate": "实盘证券状态校验（listed/suspended/delisting/delisted + 退市强平）已随实盘通道一并退役；当前不做实盘，重开见 tellurion-broker:docs/adr/0003",
	// 2026-11-13（CORE-DEAD-PACKAGE-DISPOSITION，主任裁决）：交易三包退役。
	// 判据是「交易能力 vs 工具」：三者都无 HTTP 入口、无生产导入者，用户不可达；
	// 当前阶段不扩交易品种、不做实盘，留着只会让「能力存在」的假象延续。
	"tellurion/pkg/backtest/auction": "集合竞价撮合（9:15-9:25 / 14:57-15:00）从未接入回测引擎；重开 = 回测口径需要真实竞价成交（不是日频开盘价近似）时，按当时的引擎接口重写并补针",
	"tellurion/pkg/trading/margin":   "融资融券账户 / 可融券判定从未接入任何链路，且当前不做实盘；重开 = broker ADR-0003 的 P1~P5 满足并启动两融业务时，按该 ADR 重建",
	"tellurion/pkg/strategy/options": "期权定价（Black-Scholes / 二叉树）从未接入策略层，core 只做 A 股股票策略；重开 = ROADMAP 明确纳入期权策略时另立设计，不在 core 预先复活实现",
	// 2026-12-15（CORE-DEAD-CODE-CLEANUP-2026-12 第 3 件）：ULID 生成器零导入者，
	// 原消费者（进程内订单存储）已退役且无订单域重建计划 —— 整目录删除，防复活。
	"tellurion/pkg/id": "ULID 生成器；原消费者（进程内订单存储）已随 SVC-CORE-BROKER-RETIRE 删除，且无订单域重建计划——退役（2026-12-15）",
	// 2026-12-15（CORE-DEAD-CODE-CLEANUP-2026-12 第 2 件）：AI 拆仓后这两个包
	// 在 core 内零导入者，原白名单理由「消费者在 agent 仓、经 module 依赖」与
	// AGENTS §0 硬规则 1 矛盾——core 的 module path 是单段 `tellurion`，任何仓
	// 都无法 `require` 它，agent 物理上不可能 import 到这两个包。真实消费者
	// 只在 agent 仓自己的实现里（或已不存在），故退役、不留在 core。
	"tellurion/pkg/sandbox/runner":      "copilot build 沙箱 runner；AI 拆仓后 core 零导入者，且 module path 单段使 agent 仓无法依赖 core——退役（2026-12-15）",
	"tellurion/pkg/sandbox/staticcheck": "LLM 生成代码的 staticcheck 校验；同上，core 零导入者且跨仓 module 依赖物理不可能——退役（2026-12-15）",
}

func TestEveryPackageHasAConsumer(t *testing.T) {
	t.Parallel()

	root := repoRoot(t)
	mod := readModulePath(t, root)

	imported := map[string]bool{}
	candidates := map[string]bool{}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "web", "testdata", "vendor":
				return fs.SkipDir
			}
			rel, rerr := filepath.Rel(root, path)
			if rerr != nil {
				return rerr
			}
			rel = filepath.ToSlash(rel)
			if isCheckedTree(rel) && dirHasNonTestGo(path) {
				candidates[mod+"/"+rel] = true
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		// 测试文件的 import 不算消费者（V3A-10）：`_test.go` 只证明包能编译。
		if strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}

		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		file, perr := parser.ParseFile(token.NewFileSet(), path, raw, parser.ImportsOnly)
		if perr != nil {
			return fmt.Errorf("parse %s: %w", path, perr)
		}
		for _, imp := range file.Imports {
			p, uerr := strconv.Unquote(imp.Path.Value)
			if uerr != nil {
				continue
			}
			if strings.HasPrefix(p, mod+"/") {
				imported[p] = true
			}
		}
		return nil
	})
	require.NoError(t, err)

	var unwired, stale []string
	for p := range candidates {
		if imported[p] {
			continue
		}
		if _, ok := unwiredPackages[p]; !ok {
			unwired = append(unwired, p)
		}
	}
	for p := range unwiredPackages {
		if imported[p] {
			stale = append(stale, p)
		}
	}
	sort.Strings(unwired)
	sort.Strings(stale)

	assert.Empty(t, unwired,
		"这些包在 pkg/ 或 internal/ 下，但没有任何导入者 —— 要么接线，要么加进 "+
			"unwiredPackages 并写明「为什么留着、什么会接上它」：%v", unwired)
	assert.Empty(t, stale,
		"unwiredPackages 里这些包已经有导入者了 —— 删掉它们的白名单条目"+
			"（白名单只该列「当前无人用」的包，否则它就在替死代码打掩护）：%v", stale)

	// A retired package must not come back at all — not even as a test-only
	// directory. Deleting the code is only half of it; this is the other half.
	var resurrected []string
	for p := range retiredPackages {
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, mod+"/")))
		if _, statErr := os.Stat(dir); statErr == nil {
			resurrected = append(resurrected, p)
		}
	}
	sort.Strings(resurrected)
	assert.Empty(t, resurrected,
		"这些包已被刻意退役（理由见 retiredPackages），但目录又出现了 —— "+
			"要么删掉它，要么说明当初的退役判断错在哪：%v", resurrected)
}

// TestUnwiredPackagesAreOwnedAndTimeBoxed 钉住白名单的「到期未接则删」口径：
// 每个条目都要有 owner 与接线条件；在等接线的包必须带一个未到期的日期，
// 永久保留的包必须以「不接线」开头且不带日期。缺字段 / 日期到期即红。
func TestUnwiredPackagesAreOwnedAndTimeBoxed(t *testing.T) {
	t.Parallel()

	for path, entry := range unwiredPackages {
		assert.NotEmpty(t, entry.Reason, "%s 缺 Reason", path)
		assert.NotEmpty(t, entry.Owner, "%s 缺 Owner", path)
		assert.NotEmpty(t, entry.WiringCondition, "%s 缺 WiringCondition（不接线的也要写明「不接线」）", path)

		if strings.HasPrefix(entry.WiringCondition, "不接线") {
			assert.Empty(t, entry.ExpiresOn, "%s 已声明不接线，不应再带到期日", path)
			continue
		}

		require.NotEmpty(t, entry.ExpiresOn, "%s 在等接线，必须带到期日（到期未接则删）", path)
		expires, err := time.Parse("2006-01-02", entry.ExpiresOn)
		require.NoError(t, err, "%s 的 ExpiresOn 必须是 YYYY-MM-DD", path)
		today := time.Now().UTC().Truncate(24 * time.Hour)
		assert.False(t, expires.Before(today),
			"%s 已于 %s 到期：接线，或从白名单与代码里删除（到期未接则删）", path, entry.ExpiresOn)
	}
}

// isCheckedTree reports whether rel is the pkg/ or internal/ tree (the trees
// whose packages are expected to have consumers).
func isCheckedTree(rel string) bool {
	return rel == "pkg" || rel == "internal" ||
		strings.HasPrefix(rel, "pkg/") || strings.HasPrefix(rel, "internal/")
}

// dirHasNonTestGo reports whether dir contains at least one non-test .go file,
// i.e. whether it defines an importable package.
func dirHasNonTestGo(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			return true
		}
	}
	return false
}

// readModulePath reads the module path from go.mod rather than hard-coding it,
// so the guard keeps working if the module is ever renamed.
func readModulePath(t *testing.T, root string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(rest)
		}
	}
	require.FailNow(t, "go.mod has no module directive")
	return ""
}
