# V2.0 W2 · core 黑名单与隔夜缺数据降级腿

- 会话/任务：`V2-W2-GOVERNANCE-OVERNIGHT-CORE`
- 登记日：2026-12-01
- 范围：设计 §V-31 与 §V-32 的 core 执行面 —— `I-V31.P4`（订单闸门）、
  `I-V31.P5`（回测 PIT）、`I-V32.P5`（缺数据保守降级）。

## [R]/[Q] 登记项

[R] none —— 本批三条均为单测证据（`[T]`），无报告产物类验收，原因：E-V31-2 /
E-V31-3 / E-V32-3 在设计 §3 的验收物就是 `go test -run` 自身。

## [T] 存量证据目录

- `E-V31-2` — 订单侧治理黑名单闸门：命中买单拒绝、卖出放行；按公告时间生效
  （公告前不拦截）；读取失败 / 内容哈希不符 / `list_id` 不符 / 内容畸形一律
  fail-closed；无该族时闸门关闭、有该族缺读取器则构造期拒绝开跑
  （`pkg/risk` 入口 `TestBlacklistGate`，破坏验证留痕）
- `E-V31-3` — 回测名单 PIT：决策时点早于名单 `as_of` 即报错（事后名单不得回灌）；
  条目按公告时间生效；未生效/过期/已移除不拦截；畸形名单与不可判时点一律报错
  （`pkg/backtest` 入口 `TestBlacklistPIT`，破坏验证留痕）
- `E-V32-3` — 盘前缺数据保守降级：`halt` 降为 0、`degrade` 按乘数降仓，
  缺省姿态取最保守 halt；数据齐备不降级；触发者/缺失项/时点缺一即拒绝；
  未配置规则时拒绝调用（缺数据不当放行）；`ApplyOvernightDegrade` 返回审计记录
  （`pkg/risk` 入口 `TestOvernightDegrade`，破坏验证留痕）

## 2026-12-16 装配补完（E-V31-2 / E-V31-3 从 not_evaluated 转为可判）

- 触发：risk 仓新增 `POST /api/risk/blacklist/resolve`（service-only，risk PR #5 /
  merge `536cc1e`），core 的 `BlacklistReader` 终于有生产实现。
- core 新增：`pkg/risk/blacklist_http.go`（`HTTPBlacklistReader`，全部失败路径 fail-closed）、
  `cmd/analysis/wiring/blacklist_reader.go`（`ResolveGovernanceSourceFromConfig`，复用
  `risk_service.resolve_*`）；`BlacklistReader` 接口改为 `(ctx, listID, listVersionHash)`
  （`Hash()` 不含 list_id）；`ResolveGovernanceSource(reader, origin)` 只做形状包装。
- 判据：`TestHTTPBlacklistReader_*`（成功 / 空名单 / 404 / 403 / 503 / 超时 / 畸形 JSON /
  list_id 不符 / hash 不符 / 内容与 hash 不符 / HTTP reader → 订单闸门）、
  `TestAttachBlacklistPIT` 的 httptest 腿（装配成功 + 首日早于 as_of 判不了即拒）、
  `TestResolveGovernanceSourceFromConfig`（配置四态）。
- 破坏验证（独立 worktree）：关掉 list_id / hash 比对 ⇒ 两个失败腿红；
  `ResolveGovernanceSource` 对 nil reader 伪造来源 ⇒ 不可用腿红；逐字节还原复绿。
- 仍未变：`E-V32-3` 的盘前作业挂点归 orchestration，core 侧保持 `no_core_hook`。

## 2026-12-16 ② 幂等去重落表（复用 Migration 091，未新增 092）

- 判断：091 的 `quant.overnight_degrade_decisions` 已覆盖重启重放所需的全部字段（姿态 / 乘数 /
  阈值集版本 / 降前降后权重 / `missing_inputs` / `triggered_by` / `recorded_at`；`applied` 由姿态派生、
  `replayed` 只进响应、失败不写行），没有需要第二张表的语义 ⇒ **复用 091，不新增 Migration 092**。
- 实现：端点只经 `overnightDecisionStore`（生产 = `postgresOvernightDecisionStore`）——先读表回放、
  未命中才计算并首写赢；进程内无去重缓存，无 store 时 503；原内存实现降级为 `_test.go` 测试替身。
- 判据：`cmd/analysis.TestOvernightDegrade_{RestartReplayReturnsPersistedDecision,ConcurrentFirstWriteSingleDecision,ApplyFailureKeepsPersistedDecision,CrossDayIsolated}`、
  `internal/repoguard.TestOvernightDecisionDedupIsPersistedNotInMemory`、
  `pkg/storage.TestIntegration_OvernightDecisions_*`（`-tags=integration`，本机无 Docker ⇒ SKIP，CI 跑）。
- 破坏验证：两刀（关掉读表回放 / 改成基于当前值累乘）见 `reports/v2/E-V32-3/mutation.log`
  的「② 幂等落表腿」。
