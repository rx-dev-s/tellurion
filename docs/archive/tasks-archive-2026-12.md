# TASKS 归档 · 2026-12

> 归档层：已完成任务的施工记录与证据。只新增不修改；检索用 `grep -n "<任务ID或commit>"`。
> 活跃台账：`../TASKS.md`。跨仓引用一律写 `repo:path` 纯文本，不做相对链接。

---

## 三十、后端测试有效性审计 17 单（2026-12-12 收口）

**来源**：`tellurion-docs:docs/reviews/2026-12-10/backend-test-validity-audit-remediation-plan.md`
（审计原文同目录 `backend-test-validity-audit.md`）。计划把审计的 P0 与 §5~§8 拆成 5 条轨道 17 个工作单
（A1/A2 · B1–B4 · C1–C4 · D1–D5 · E1–E3），全部按「先红后绿 + 破坏验证」施工；破坏验证一律在独立
worktree / `%TEMP%` 副本里做，共享工作树 `git status` 干净。

### 30.1 各单落地与证据

| 单 | 仓 | commit | 落地摘要 |
|---|---|---|---|
| A1 | core | `152ce64` | `pkg/testenv` 拒绝非 `_test` 库（`ErrNonEphemeralDatabase`，逃生阀 `TEST_DATABASE_ALLOW_SHARED=1`）；多测试清场按本用例写入的标识收窄 |
| A2 | core + 7 仓 | core `152ce64`；data `9653716`；risk `6f42b07`；analytics `a0b4db6`；agent `b93660b`；strategy `c80d81b`；broker `65915b0`；orchestration `a899b7a` | 无范围清表静态守卫：`*_test.go` 字符串字面量里 `DELETE FROM` 缺 `WHERE`、`TRUNCATE`、`DROP TABLE`、`DISABLE TRIGGER` 即红；豁免按「文件 + 类别 + 理由」登记；contracts / kit / devkit 一次性扫描零命中（见 30.2） |
| B1 | core | `24cf923` | golden 用例读真权益曲线（252 日），冻结 1 年收益 `0.01277552046747` 与终值 `1012775.5205`；信号回放不再丢弃 `ExecuteTrade` 错误 |
| B2 | core | `c87433a` | dualrun 同键费用矛盾（容差 0.005）产出 `Kind:"mismatch"`；同键重复按 `min(go, nt)` 计 matched，多出侧计单侧差异（含 NT 侧） |
| B3 | data | `a92023e` | 15m 聚合对缺 `VisibleAt` 的输入 fail-closed（`ErrVisibleAtMissing`）；bucket 可见时间取 `max(派生, 桶内最新输入)`；「先聚合后过滤」纪律保留 |
| B4 | core | `2bc83ab` | 删除无生产调用方且语义与 tracker 相反的 `settlement.RollOver` 与三条用例，包注释登记退役原因；`t1_test.go` 按 tracker 口径演算并加 150+500=650 断言 |
| C1 | orchestration | `64f1ace` | `parseOutcome` 接受 202 + `job_id`（裁决：不轮询，`completed` = 已受理，`core_run_id` 指向 job）；`skillSubmitTimeout = 2m` 覆盖 `DefaultTimeout`；技能夹具补 `universe` |
| C2 | agent | `7bbf7fc`；快照伪名修正 `a534530` | 跨仓守卫改「活 core → 仓内快照 → `t.Fatalf`」，新增 `tools/core_snapshot`（`-check` 不一致 exit 1）与 `cross-repo-guards` CI job（出现 `--- SKIP` 即红）；快照 21 张表（动态建表语句的 `IF` 不再被当成表名）/ openapi 7603 行 |
| C3 | risk `004486c`；broker `e224cf6`；orchestration `ac56c5c`；data `6f00be1` | 同左 | `PutBreaker` 首写/重放/冲突/空 reason/8 并发恰 1 created；PgStore 接入网关 `PlaceOrder` 生命周期（重启重放、同 ID 改载荷 409、SaveAck 故障 unknown 且占位保持、拒单跨实例恢复）；技能任务非 owner 在有效租约与过期租约下均 `ErrLeaseLost`；证据 PG 腿自建 `ingest.raw` |
| C4 | kit `f0736ab`；strategy `a1a901c` | 同左 | kit 新增 `integration` CI job（postgres:16 + redis:7，`--- SKIP` 即红）；strategy 真 TinyGo 腿改 `tinygo-nightly.yml`（cron + 手动，SKIP 即红） |
| D1 | core | `e1d1bea` | 生产 router 真库闸门腿：viewer POST `/api/ingest/raw` 403、trader 410 含哨兵、无能力服务令牌 403 `analysis plane denied`、第二态 POST 503 且 `/metrics` 200 |
| D2 | core | `8db8afc` | 紧急清仓 7 条拒绝路径（401/403/400）trader 零调用、disabled 503 零调用；成功仅一次 + reason 透传 + `latency_ms` |
| D3 | core | `8148ba3` | 审计中间件真库：一次 POST 恰一行且身份/路由/trace/status 正确、`payload_hash=sha256(body)`、400 也落库、GET 零行 |
| D4 | core | `003397d` | 订单写后读回：空列表 → 创建 → 列表字段 → GET → 撤单 → 列表/GET 均 `cancelled`（fake `cancelCalls==1`） |
| D5 | core | `a2383c3` | `/healthz.commit`（ldflags 注入 `main.Commit`）+ e2e 三态（PASS/FAIL/INCONCLUSIVE）；`E2E_REQUIRE_STACK` 缺栈、`E2E_EXPECT_COMMIT` 缺失/不一致一律 exit 1 |
| E1 | core `3e581e4`；agent `60cbf5b` | 同左 | §7 弱测试逐条修：walkforward 零窗口五指标 0 且 `OverallPass=false`；alert 通道日志与 Webhook 丢弃计数；fundamental 历史倒序/区间/空；RBAC 工具执行 200 + 执行恰一次；基因池「必然产生变更」；副作用分类有序 |
| E2 | data `7f3cd16`；strategy `b46c8a1`；broker `b1f3f6b` | 同左 | 四条孤立门禁标注「未接线」（不是接线）：data `EvaluateQuality` / `AuditConsistency`、strategy `EvaluateV2Gate`、broker `GateForTCA`；broker 文档同步 |
| E3 | analytics | `828d91f` | 逐持仓行业校验（缺基准权重/收益 → `IncompleteError`）；蒙特卡洛抽排列层验证；`coverage=incomplete` ⇒ `ConclusionInconclusive` |

### 30.2 A2 对账表（审计 §2.1 每一行）

| 位置 | 处置 |
|---|---|
| core `pkg/storage/factor_registration_test.go` | **已改**：清场按本用例写入的因子 id/名收窄 |
| core `pkg/storage/factor_definition_test.go` | **已改**：同上 |
| core `pkg/auth/bootstrap_test.go:62-74`（`requireEmptyUsers` + cleanup） | **已改**：删除按本用例用户名收窄，不再整表删 `users` |
| core `pkg/auth/bootstrap_test.go:147` | **已改**：同上 |
| core `cmd/analysis/auth_public_paths_test.go:256-270` | **已改**：helper 同步收窄 |
| core `internal/champion/freeze_pg_test.go:38-44,100`（`DISABLE TRIGGER` + 清空） | **豁免**：冻结链日志是只追加哈希链，篡改/清理腿必须先禁用用户触发器；删除与更新按 `strategy_id` 收窄，且前置断言日志里没有别的策略事件 |
| core `internal/orchestrationworker/wire_e2e_test.go:39-52`（`TRUNCATE ... CASCADE`） | **已改**：改为只清本用例写入的行 |
| core `pkg/storage/integration_test.go:205-220`（`truncateAll`） | **豁免**：dockertest 每次起全新 PG 容器，TRUNCATE 只在一次性容器里生效 |
| core `pkg/storage/migrate_guard_integration_test.go:32,202`（`DROP TABLE`） | **豁免**：迁移守卫用例的破坏腿自建自删，运行在 `-tags=integration` 隔离库 |
| core `pkg/testenv/dbenv.go`（DSN 不校验一次性库） | **已改**：库名须含 `_test`，显式逃生阀 `TEST_DATABASE_ALLOW_SHARED=1` |
| core `pkg/backtest/pit_audit_wiring_test.go`、`pkg/sandbox/audit_pg_test.go`（`DISABLE TRIGGER`） | **豁免**：只追加审计表，禁用触发器是为了按 `context_id` 删除本用例写入的行（删除本身带 WHERE） |
| core `internal/recon/recon_test.go` | **豁免**：只读 SQL 判别器的测试夹具，从不执行 |

### 30.3 其余仓巡检（A2 跨仓）

- **已落静态守卫**（`internal/repoguard/cleanup_scope_test.go`）：data / risk / analytics / agent / strategy /
  broker / orchestration。各仓豁免逐条写在文件内，含理由与复核条件；自证腿要求扫描到的测试文件数
  （data 95 / risk 40 / analytics 89 / agent 203 / strategy 46 / broker 16 / orchestration 107）与带 WHERE 的
  `DELETE` 数不低于下限，防止扫描根走偏变成假绿。
- **一次性扫描零命中**：contracts / kit / devkit 的 `*_test.go` 没有任何 `DELETE FROM` / `TRUNCATE` /
  `DROP TABLE` / `DISABLE TRIGGER` 的 SQL 字面量（kit 命中的只有 `decimal.Truncate` 方法与
  `httpclient` 的截断注释，不是 SQL）。
- **破坏验证**：在 `%TEMP%/wt-a2-data` 隔离 worktree 里新增一行 `DELETE FROM market.stocks` 的测试字面量，
  守卫 `EXIT=1` 并点名 `internal/store/mutation_probe_test.go:3`；删除探针后复绿，worktree 已移除，
  共享树 `git status` 只保留本单文件。

### 30.4 未接线与未验证（转入活跃台账）

四条孤立门禁与 agent 表达式对拍按裁决**标注、不接线**，重开条件登记在活跃台账
`../TASKS.md` §一 的 `CORE-V2-GATES-UNWIRED`，不在本归档重复。

---

## 三十一、DD-10 下游两项收口（2026-12-15，`TASKS-SWEEP`）

> 来源：`../TASKS.md` §六。两项均归属外仓，core 未改其一行；收口判据回指各归属仓自己的台账 / 用例。
> 活跃层现只留一行指针（`../TASKS.md` §六）。

### 31.1 X-ANALYTICS-REGIME-ROUTE-MISSING-KEY · regime 标签缺键会 panic（归属 tellurion-analytics）✅ 2026-12-01

**原文（逐字）**

> 档 5（v2 门禁）· 来源：DD-10 下游核查 · 归属：**tellurion-analytics**（本仓未改该仓一行）

- **① 现象（读码取证）**：`internal/analysis/regime_study.go` 的 OOS 路由按 `Definition.Labels` 选参数包（`selected[...]` → `in.PackReturns[...]` → `pack[t]`）。DD-10 之前 regime 恒为单值 `sideways`，切片定义的标签集几乎必然覆盖；现在出现 bull/bear，若某个 OOS 标签不在切片定义的 `Labels` 里（或定义未登记该标签），选中值为空串、`PackReturns[""]` 为 nil，随后 `nil[t]` **越界 panic**，而不是回落到基线参数包或报错。
- **③ 要求**：缺键必须显式失败或回落基线（并记账），不得 panic；补「标签不在定义内」的用例。
- **④ 约束**：本仓不修改 analytics 代码；修复与用例归 analytics 仓。
- **重开条件**：analytics 仓立单修复。

**收口证据（2026-12-15 核对）**

- analytics 仓已于 2026-12-01 在 `ANALYTICS-V2-W4-REGIME-STUDY` 的缺陷修复里收口（该仓台账记为 commit `ff0846b`；本环境克隆为该仓 PR #2 `fix/analytics-regime-missing-key`，合并提交 `dd83686`）：入口校验与 OOS 路由取键都显式失败并点名缺失标签与可选集合，**不回退默认包**。
- 用例在 `internal/analysis/regime_labels_test.go`：`TestRegimeStudyUnknownLabelFails` / `TestRegimeOOSRoutingGuard` / 正控 `TestRegimeStudyThreeRegimes`。2026-12-15 在本环境实跑
  `go test ./internal/analysis -run 'TestRegimeStudyUnknownLabelFails|TestRegimeOOSRoutingGuard|TestRegimeStudyThreeRegimes' -count=1 -v` → 3 条全 PASS。
- 重开条件（「analytics 仓立单修复」）已满足，本 ID 关闭。

### 31.2 X-AGENT-REGIME-SAMPLE-STALE · regime 工具样例口径过期（归属 tellurion-agent）✅ 2026-12-15

**原文（逐字）**

> 档 5（v2 门禁）· 来源：DD-10 下游核查 · 归属：**tellurion-agent**（本仓未改该仓一行）

- **① 现象（读码取证）**：`market_regime_tool_test.go` 的样例登记了 `=> trend=sideways` 的旧口径，工具描述/示例仍隐含「regime 只会是 sideways」。mock 夹具不会因此变红，但文档与样例会把旧口径继续教给 agent。
- **② 要求**：样例与工具描述按三值更新，并补一条 bull/bear 的样例。
- **③ 约束**：归属 agent 仓。
- **重开条件**：agent 仓立单更新样例。

**收口证据（2026-12-15 核对）**

- `tellurion-agent:docs/TASKS.md` 的 `completed-2026-12-15` 记录本条 ✅：`pkg/ai/tools/builtin/market_regime_tool_test.go` 的样例登记表按 `valid` / `stale` / `undecidable` 三态从字段推导（trend 不在 bull/bear/sideways、缺 `as_of` 或缺区间 ⇒ `undecidable`，不替服务端补结论；`as_of` 早于 DD-10 斜率修正落地日 2026-12-01 ⇒ `stale`），`validRegimeGolden` 只放行 `valid`；旧口径 `sideways` 样例降为证据；补 bull/bear/sideways 三条现行口径逐字段透传样例。
- 工具 `Description` 与 `OutputSchema.trend` 明说三值均可达、不得假设固定 `sideways`，并删掉「本地做均线判定」的旧表述；`docs/hermes/tools-quant-backtest.yaml` 同步。
- 本环境读码核对：`market_regime_tool_test.go` 现有 `knownRegimeTrends = {"bull","bear","sideways"}`、`legacy-sideways-pre-dd10` 仅作 stale 证据、`current-sideways` 为 valid；`market_regime_tool.go` 的 `Description` / `OutputSchema.trend` 已是三值表述。
- 重开条件（「agent 仓立单更新样例」）已满足，本 ID 关闭。
