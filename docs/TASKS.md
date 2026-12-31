---
status: active
last-verified: 2026-12-18
verified-by: 2026-12-18 `CORE-STACK-SECOND-STATE-RECIPE` 交付 TE-X1-02 第二态回环真栈配方（`docs/STACK-TEST-PREREQ.md` §4.8 + `deploy/scripts/second-state-smoke.sh`；不改 auth 实现，沙箱无 Docker/PG 未实跑，TE-X1-02 重开条件已具备但**不记为通过**，待用户实跑）；此前：2026-12-18 `CORE-STACK-SMOKE-PIT-FIX` 夹具补 PIT 列（`deploy/seed/isolated-smoke.sql` 日线 `visible_at = trade_date 当日 15:00 Asia/Shanghai` 并 `ON CONFLICT DO UPDATE` 刷新、A 集 `stock_sector_map` 同步补 `visible_at`；`docs/STACK-TEST-PREREQ.md` §5.3/§4.7 写明读面依赖与报错样例；真栈 `f4f83c0` 暴露 §5.3 步骤 3 缺列 500，B-2 步骤 3/5 已在该基线通过，§5.3 步骤 3 待修复合入后由用户复跑，不记为整体通过）；此前：2026-12-18 `CORE-STACK-SMOKE-BASELINE` 静态收口（Round A 起栈准备：v3 计划补丁 sha 与 devkit manifest 一致、隔离栈默认启用 risk 快照 + k3_after + BUILD_COMMIT、新增行情/日历夹具与两条冒烟判据；沙箱无 Docker/PG，冒烟**未实跑**）；此前：2026-12-18 `CORE-REFERENCE-RUN-METRICS-CONFLICT` 收口（P0：`SaveReferenceRun` 冲突条件补 `metrics_json`、装配层映射 409/CONFLICT，新增两条真库回归与默认构建 409/同源单测；本机无 PG/Docker，真库腿由 CI 执行）；此前：2026-12-18 台账收口（docs-only，只改 `docs/TASKS.md` 与归档，零代码 / 零测试）：`CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 依据用户 2026-12-17 B-1 真栈复验报告（四条判据全过）转 ✅ 并归档，`CORE-V2-W5-V42-CLIP-CONSUME` 保持 🔶 不动；`internal/repoguard` 与 `tools/check_doc_links.py --include-archive` 复跑绿。此前：2026-12-17 `CORE-V2-W5-V42-CLIP-CONSUME` 代码修复（V42 真栈阻断缺陷：订单链裁剪结论未被执行入口消费，流动性裁剪后仍按原量报单；`riskChainReport` 带出 `Clip`、`createOrder` 用 `clipSubmission` 落成报送量，减仓不套开仓侧裁剪；`pkg/risk` 链单测 + `cmd/analysis` 三轮回归 + repoguard 结构守卫；真栈复验待 merge 后由用户本地 agent 执行，**未标 ✅**）。此前：2026-12-16 台账卫生（docs-governance，只改文档，零代码）：`CORE-S1-EXIT-EVIDENCE` 正文按标题对齐 **⛔**（新增现行状态块 + 卡点两条「服务层终态口径未裁 / 透明重试代理是否合法未裁」，原 2026-11-13 裁决整段保留为「已被 2026-12-16 取代」历史块，不删）；顶部挂起计数两行并存按 census 统一为 §一 4 / §七 1 / **合计 5**（另一行的「合计 6」已注明是旧口径）；业务结论、状态标记与 58 条 `> ✅` 锚点均未改。此前：2026-12-16 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` ② 收口（幂等去重复用 Migration 091、不新增 092：四组单测 restart/concurrent/failure/cross-day + 结构守卫 + 真库腿由 CI 跑；破坏验证两刀真红真还原；`go build` / `go vet` / `gofmt` 干净，`internal/repoguard` / `pkg/risk` / `pkg/storage` / `cmd/analysis` 除沙箱既有 AI 代理 403 外全绿，`check_doc_links.py --include-archive` 0 断链；**PR #58 / merge `f055812`**）；此前：2026-12-16 readiness `blacklist_gap` 假值修复（wired 不再带缺口文案；四态判据 + 破坏验证在独立 worktree 真红真还原）与台账收口（`CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS` 依据 CI 三条 `TestIntegration_OvernightDecisions_*` PASS + QA 真栈验收报告 2026-12-16 leg1/leg2/leg4/leg5 转 ✅ 并归档；`CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 的 `E-V31-2` / `E-V32-3` 标已通过、`E-V31-3` 收窄为「订单闸门已验、回测 as-of 未跑」，父条因幂等缓存仍在进程内存保持 🔶）；此前：2026-12-16 治理就绪态与事实对齐（core）：`overnight_degrade` 不再固定报 `no_core_hook`（入口早已接线，旧文本「零生产调用点」是假值），改按「入口绑定 / 开关 / 快照族」分 `hook_unwired` / `not_enabled` / `not_configured` / `wired` 四态；判据 `pkg/risk.TestGovernanceSource_OvernightReadiness` + repoguard 接线守卫，破坏验证两刀真红真还原（独立 worktree），`go build` / `go vet` / `gofmt` 干净、三包测试除既有沙箱 AI 代理红外全绿，`check_doc_links.py --include-archive` 0 断链；**PR #56**。此前：2026-12-16 `CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 收口（docs-only）：后端腿与 QA 真栈两条验收腿复核齐全（shipped 默认值判据绿、yaml 两键实读、QA 真栈 `TestManualOrderChain_RealStack` PASS@`8c3bb48`、启动字段 `turnover_status` / `account_from_config` / `daily_fraction_source=config_seed` 可读、破坏验证真红），按主任 2026-12-16 追加口径把 ⑥「UI 收口才转 ✅」改写为「UI 归独立项 `UI-V2-W5-V42-RISK-PARAMS-ENTRY`（ui PR #4）、不作关闭前置」，其余验收条件未改；状态 🔶 → ✅，原文移入归档（锚 `#task-CORE-V2-W5-V42-MANUAL-ORDER-SOURCES`）；挂起计数不变（§一 4 / §七 1 / 合计 5）；`go test ./internal/repoguard` 与 `python3 tools/check_doc_links.py --include-archive` 复跑绿。此前：2026-12-16 台账收口核验（docs-governance，只改文档，零代码）：对 3 条 QA 阻塞单逐条独立核验后**状态全部不变**——`CORE-S1-EXIT-EVIDENCE` 维持 ⛔（agent 侧 `run8` 后来已达成 100/100，但「断 LLM key ⇒ 明确环境失败」破坏验证腿仍未过，且 100/100 依赖 QA 宿主透明重试代理，与本条 ④「不静默重试」口径存张力）、`CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 维持 🔶（后端腿与 QA 真栈两条验收腿已满足，剩 ⑥「UI 作闸门」与顶部追加口径「UI 不进本条」自相矛盾待主任裁）、`CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 维持 🔶（标题「E-V32-3 真栈已验收」按正文与 orchestration / risk 台账订正为「core 入口已验、端到端 `degraded` 未达」）；三条验收条件与状态语义均未改。本机复跑判据：`pkg/risk`（`TestGovernanceSource|TestHTTPBlacklistReader|TestBlacklistGate|TestOvernightDegrade`）/ `pkg/backtest`（`TestAttachBlacklistPIT|TestBlacklistPIT|TestBlacklistAdmitOpen`）/ `cmd/analysis`（`TestManualOrderRiskParams|TestManualOrderDefaults`）/ `internal/repoguard` 全绿，`tools/check_doc_links.py` 0 断链。此前：2026-12-16 `CORE-S1-EXIT-EVIDENCE` QA 实测（只改文档，零代码）：用户已在 QA 宿主提供 `~/qa-llm.env` 并授权消耗 ⇒ 前置满足；在 QA 隔离全栈上以独立 `env_s1_evidence` 库 + `tellurion-agent@703520e` 的 `ai-service`/`s1evidence` 实跑：10 轮预跑 10/10 completed（LLM intent+causal 均 ok，20 calls / USD 0.0107），100 轮证据轮多次尝试均未达成 100/100（最佳 99/100：1 轮因 LLM 抽出 `direction="positive"` 被 yaml 拒绝；98/100：2 轮因 QA core pod 重启 connection refused；再次尝试因 data-service 滚动 503 提前停）⇒ `not_s1_exit_evidence=true`，S1 出口证据**未成立**；破坏验证：无效 token 正确记 `auth_rejected`，但断 LLM key 仍 terminal completed（degraded.intent/causal=failed 落库可见）与验收示例口径不符。状态 ⏸ → ⛔（挂起计数 §一 5→4 / 合计 6→5）；证据 QA 宿主 `~/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/08-agent-s1-exit-evidence.log`。此前：2026-12-16 QA 前置复核（只改文档，零代码）：`CORE-S1-EXIT-EVIDENCE` 重开前置在 QA 环境实测仍不成立——QA `qa` namespace 隔离全栈在（13 pod Running），但 QA `ai-service` 无任何 LLM 凭证/配额配置（env 仅 core URL/token + DB + JWT，无 `AI_API_KEY`/`AI_MODEL`，无挂载 volume、唯一 secret `qa-app-secrets` 无 LLM 键）且无消耗授权 ⇒ 保持 ⏸、未执行任何轮次（不借用共享 `tellurion-next`、不伪造 dry-run 为证据）；证据 QA 宿主 `~/qa-evidence/2026-12-16/07-agent-s1-exit-evidence-precheck.log`。此前：2026-12-16 台账归档（docs-governance，只改文档）：两条已收口 ✅ 原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 并补 2 行检索索引 + `<a id>` 锚 —— `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST`（§一，真库 / 并发腿已由 CI run `49617216588` 验证 ✅）与 `X-QA-AGENTIC-OPS`（§四，P0–P4 主面收口）；活跃层 `###` 11 → 9，挂起计数不变（`internal/repoguard/tasks_census_test.go` 实测 §一 5 / §七 1 / 合计 6，活性合计仍 ≥40）。此前：2026-12-16 台账瘦身（docs-governance，只改文档）：五条已收口（`CORE-SYNC-MIGRATE-TO-DATA` / `CORE-RISK-SNAPSHOT-RELOAD` / `CORE-V2-V43-P5-REPORT-EVIDENCE` / `X-CI-BASELINE-PIN` ✅ 与 `CORE-BACKTEST-ENGINE-SPLIT` ❌）原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)，活跃层 17→12（6 ⏸ + 4 🔶 + 1 ⛔ + `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST` 真库腿 🔶）；挂起计数经 `internal/repoguard/tasks_census_test.go` 复算不变（§一 5 / §七 1 / 合计 6）；`QT-08` 登记点与「执行顺序」锚点保留。另订正两处过期陈述（`CORE-V2-P1D-FREEZE-V1` 复核块称 strategy 两单 ⏸、`X-QA-AGENTIC-OPS` 称「未接 tellurion-ui」「kit base-URL 待另立单」）。此前：2026-12-16 `CORE-V2-W5-V42-RISK-PARAMS-EDITABLE` 实现（PR #45，merge `29ae506`）：ADR-055 B 路线落地 —— `quant.risk_param_changes`（Migration 090，只增 + 触发器，最新一行 = 运行时覆盖且同表即审计）、`GET/PUT /api/risk/manual-order-params`（GET 已认证 / PUT admin 双闸）、参与率即时热换出 / 日度比例次日起（当日账冻结口径，撞 `ErrDayAlreadyOpened` 用冻结值重试不拒单）、治理面 `parameter_bounds.participation_cap` 仍最优先且语义未改；失败语义 400/409/503、启动读库失败拒绝启动。判据：`pkg/risk` 5 条 + `cmd/analysis` 8 条 + `pkg/storage` 2 条 `-tags=integration`；CI 六腿全绿（Build & Test 11m37s，含集成腿）。真栈端到端（真实 JWT + ADT 取数口 + HTTP 写—读—生效）未跑 🔶。此前：2026-12-16 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST` 实现（core 代码）：`quant.idempotency_keys` 作为 Migration 089 追加在 `allMigrationStatements()` 末尾；`SaveBacktestResultOnce` 在同一事务里写键与 `run.backtest_results`，失败整体回滚（无「有键无 run」），并发首写由主键收敛、落败方回放赢家；handler 装配可选持久化端口（未装配退回内存表，带键落库失败回 500），重启后同键同口径原字节回放。判据：`cmd/analysis` 的 16 条 TestIdempotency 全绿（含新增重启命中 / 口径冲突 / 并发落败 / 落库失败非 200），DDL 同源 2 条绿；真库三组（同键重放 / 并发首写不双开 / 事务回滚）因本机无 PG **SKIP 并点名**（🔶 未验证）。`go build`/`go vet`/`gofmt` 绿、repoguard 绿；`cmd/analysis` 全量一条既有沙箱代理红（`TestAIProxy_UnresolvableHostFailsOnFirstCallNamingEnv`，403≠503）与本次无关。SPEC「幂等入口」与 ARCHITECTURE §3 同批更新。此前：2026-12-16 `X-CI-BASELINE-PIN` 收伞 + `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 移交 + 新立 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST`（只改文档，零业务代码）：伞标 ✅（9 个有 staticcheck 步的仓全部 `v0.8.2`、零 `staticcheck@latest`；**8 仓仍先 `-coverprofile` 全量、再 `-race` 全量跑两遍**，本轮裁决保留分档、不写成已对齐，重开条件 = 拿到 workflow scope 且 CI 时长成为瓶颈时合并为一次并贴前后对照）；`E-V32-3` 由「core 未做项」改为**已移交** orchestration `I-V32.P3`（编排仓条目 `ORCH-V32-P3-PREMARKET-JOB`），父条保持 🔶 不标 ✅；新立同步腿幂等落库条（现状 = 进程内存 24h TTL，目标 = `quant.idempotency_keys` 与建 run 同事务，标 ⏳ 待实现）。此前：2026-12-16 `CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 后端腿（只改 core）：两个手工单风险参数改为**后端配置默认值**并接线 —— `risk.turnover.daily_fraction: 0.2` / `risk.liquidity.participation_cap: 0.1`（`config/analysis-service.yaml`，env 可覆盖；治理面 `parameter_bounds.participation_cap` 登记时治理面优先）；换手账户未显式配置时取订单实际报送账户 `BROKER_ACCOUNT_ID`。新判据 5 组（shipped 默认值 / env 覆盖 / 非法值拒绝 / 账户解析 / 默认值下越限拒单），`e2e/v2` 的逐门断言改为「换手/流动性可判，退回未配置/未登记即红」；台账状态由 ⏸ 改 🔶（余 UI 后续项、真栈未复跑、成交回报缺口 `CORE-V2-W5-LIVE-FILL-FEED`）；挂起计数沿用 main 现状（未改条目）。此前：2026-12-16 `CORE-SYNC-MIGRATE-TO-DATA` 收口（`pkg/sync` 整目录退役：data 书面评估 = **不覆盖**（① running 作业取消不了 ② 无 `SetRunningCanceller` 等价物），两条缺口在 data `DATA-SYNC-CANCEL-EQUIV` 补齐后 core 退场；`unwiredPackages` 条目 → `retiredPackages` 反证，`recovery_wiring_test.go` 接线条目随包删除（表有意为空），`go.mod`/`go.sum` 去掉 `robfig/cron/v3`；`go build`/`go vet` exit 0、`internal/repoguard` 绿、import 零命中。2026-12-16 主任终局收口 + 同日追加口径（10 项评审 1–8 条，docs-only，零业务代码）：`CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` **保持未完成（等实现单）**——口径改为 `daily_fraction` / `participation_cap` 均走后端 config/env + 后端默认值，改配置即可生效，前端 UI 后置为独立后续项，不标 ✅；`CORE-V2-GATES-UNWIRED` 降为「已知边界」长期登记（不占施工槽、不列入开放清单）；`CORE-AI-GEN-WASM-CARRIER` 收口（⑤ 票池受数据面限制写重开条件）；`CORE-V2-V40-LOCKED-PARAMS-RECORD` 收口（(b) 已交付、(a) 继续冻结）；`CORE-V2-V06-GBM-BASELINE` 关闭为「不做，退回设计澄清」；`CORE-V2-W5-V35-COOLDOWN-PRODUCER` 并入 `CORE-V2-W5-LIVE-FILL-FEED`；`RISK-V3-M1-RISK-EVENTS-DECISION-ID` 边界关闭（risk 仓裁决不加列）；原文与重开条件见归档 §三十三；挂起计数同步。此前：2026-12-16 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 台账回写（只改文档）：状态保持 🔶（**不标 ✅**），施工记录补 core **PR #30 / merge `128319d`**；`E-V31-2` / `E-V31-3` 从 `not_evaluated` 转为 **可判**（HTTP 读取器 + 三个引擎构造点 + 判据与破坏验证），`E-V32-3` 仍 `no_core_hook`，等 orchestration `I-V32.P3` 盘前作业挂点。此前：2026-12-16 `TASKS-SUSPEND-MERGE` 台账处置（只改文档）：`CORE-V3-GENERATIVE-FEATURE-KNOWLEDGE-CUTOFF` 挂起时间戳更新至 2026-12-16（主任决定继续挂起，不关闭）；`CORE-V2-GATES-UNWIRED` 并入 data / strategy 两条子单的合并记录（本单仍 ⏸）；`CORE-ANALYSISARTIFACT-RETENTION` 标「无独立施工，并入 ADR-039 T1 跟踪」。此前：2026-12-16 `X-CI-BASELINE-PIN` core 腿关闭（docs-only 核销）：CI Test 步仍是单次 `go test ./... -count=1 -race -timeout 20m`（PR #16 只抬超时、未加第二遍全量），integration 腿是另一个包集；core CI 无 staticcheck 步，按已拍板「core staticcheck 不做，只记不做」回写，不安装、不清 finding；`TestCIToolVersionsArePinned` 实跑绿；此前：2026-12-16 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 生产装配（core 侧）：名单来源收成单一接缝 `pkg/risk/governance.go`（`ResolveGovernanceSource` + `RiskGateOptions` / `ResolveVerifiedList` / `Readiness`），订单闸门按来源注入、回测 PIT 接在三个生产引擎构造点（analysis 主引擎 / walk-forward 窗口工厂 / worker），启动日志逐列写 `wired`/`not_enabled`/`not_configured`/`no_core_hook`；隔夜降级不造假挂点，新增 repoguard 钉「零生产调用点」。四条判据绿 + 四刀破坏验证真红真还原；`E-V31-2`/`E-V31-3`/`E-V32-3` 仍 `not_evaluated`（risk 无名单内容端点、盘前作业在 orchestration），台账已如实登记；此前：2026-12-15 D 类漂移核销（4 条：`CORE-AGENT-BACKTEST-INITIAL-CAPITAL-DRIFT` / `CORE-WALKFORWARD-LEAKAGE-ENTRY` / `CORE-V2-V40-LOCKED-PARAMS-ENTRY` / `X-CI-RED-UNMASKED-BY-GOVULN`，逐条核验跨仓证据后关闭、原文移入归档 §三十二；此前：2026-12-15 `CORE-V2-P2A-B-MONITOR-BASELINE` 收口（monitor 读面加 `baseline` 三态：无 champion 基线时显式 `unavailable` / `baseline_missing`，不用滚动历史窗伪造，也不改写 run 级 `status`；新增周报口径 `docs/monitor-weekly-report.md`；仅读面加法，contracts / `pkg/backtest` 热路径零改动）；此前：2026-12-15 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 立单并补接线/判据（E-V31-2 生产调用点集成判据、E-V31-3 引擎接入点 + run 起点守卫、E-V32-3 判定 not_evaluated；三条的裁决面与单测已在 main，缺的是生产装配；破坏验证三刀真做真还原，见 reports/v2）；此前 2026-12-15 `CORE-TASKS-FULL-ARCHIVE` 台账全量归档（只改文档 + 守卫）：活跃层当时全部 69 条 ✅ 条目原文逐字移入 `docs/archive/tasks-archive-2026-12.md` §三十二（补 69 行检索索引 + 每条 `<a id="task-<ID>"></a>` 锚点），活跃层原位只留一行 ✅ 指针（收口日期 + 锚点）；69 条里含相对链接的按 `docs/` → `docs/archive/` 重算层级、`docs/archive/README.md` 索引补登；活性守卫 `internal/repoguard/tasks_census_test.go` 由「活卷 `###` ≥40」改为「活卷 + `docs/archive/tasks-archive-*.md` 的 `###` 合计 ≥40」（census 仍只解析活卷；归档目录为空或任一归档零条目即红），补解析器单测 4 条 + 两条破坏验证（清空活卷 ⇒ 红、归档解析失效 ⇒ 红，独立 worktree 真做真还原）；`check_repo_autonomy.py` 的 `KNOWN_GAPS`（core R3 → `QT-08`）仍能命中活卷 `## 维护本文件` 的执行顺序行，脚本零改动；此前：2026-12-15 `CORE-V2-GATES-UNWIRED` 的「agent 表达式对拍未验证」收口（重开条件 ②「落 core 快照对拍」成立：core 新增 `cmd/analysis/expression_snapshot_dump_test.go` 快照生成器；快照落 agent `pkg/ai/gene_pool/testdata/`，agent 侧两条对拍腿由 SKIP 转常态执行，`tools/core_snapshot -check` 增加算子名单过期报警（CI 已在跑）；破坏验证三条真做真还原；两条 not_evaluated 门禁与其余三处接线状态不变，本单整体仍 ⏸）；此前：2026-12-15 `CORE-NT-K15-RERUN-RC10` 收口（5a：三处 pin 升 rc10 + README/engine.py 版本口径，105 条破坏性变更逐条判定 = 不适用 101 / 实测无差异 4 / 改代码 0，同一 catalog 与 RunSpec 下 rc9↔rc10 侧车载荷归一化随机 `run_config_id` 后逐字节相同；5b：用 rc10 侧车在自建 PG 17 + 仓内 CI 合成 fixture 上重跑 `dualrun -gate` 双腿 bh/quarterly 均 exit 0、六项阈内、mismatch=0、两侧确定性腿一致；`CORE-NT-K15-RERUN-RC9` 按其「pin 变动」触发条件由本单接续收口，挂起计数行 §一 10→9 / 合计 13→12）；此前：2026-12-15 `CORE-V2-P1A-DATA-VERSION-READSTATUS` 收口（ADR-043 D2 派生口径写进 DTO 注释 + 三条冻结守卫：读面 15 键、旧 run 不派生标记、`RunProvenanceRecord` 列集 20 列；wire 形状与三态日志零变化，两道破坏验证在独立 worktree 真做真还原）；此前：2026-12-15 `TASKS-SWEEP` 台账巡视（只改文档）：DD-10 下游两项 `X-ANALYTICS-REGIME-ROUTE-MISSING-KEY` / `X-AGENT-REGIME-SAMPLE-STALE` 按归属仓已收口事实移入 `docs/archive/tasks-archive-2026-12.md` §三十一，活跃层只留未完成；`CORE-AI-GEN-WASM-CARRIER` 标题按正文订正（C3 已于 2026-12-12 ✅）并把状态由 `⬜` 改 `⏸`（唯一剩余为 ⑤ 压测票池受数据面限制），挂起计数行同步为 §一 10 / §六 1 / 合计 13；未改任何业务代码；此前：2026-12-14 `X-QA-AGENTIC-OPS` 收口 P1/P3 主体（P1 两个 infra 仓 PR 已合并、TF `Apply Infrastructure` run `49263176934` success，仅剩宿主 `kubectl apply` 引导待人工；P3 kit `v0.9.0` 已发版 `cc5f9da`，core `813a9dd` + agent / data / risk / strategy / broker / orchestration / analytics 逐仓接线一仓一 commit，判据 = 响应头 `X-Trace-ID` 等于入站 traceparent 的 trace_id，破坏验证各自真红真还原；core 回测与下单链路补业务 span `bd4cf06`；P3 部署面 `k8s-gitops#3` 合并 `e80b317`（八服务 OTEL_* env + V3 语义探针 CronJob）；P4 仪表盘 `k8s-gitops#2` 合并 `2e799a2`；剩余飞书中继 / worker span / UI 浏览器侧三项各有阻塞）；此前：2026-12-14 `X-QA-AGENTIC-OPS` 登记 P0–P4 进展（P0 devkit 技能 `fc5afd6`；P1 观测栈两个 infra 仓 PR 已开未合：`homelab-terraform#1` / `k8s-gitops#1`（含 P4 三条黑盒探针 `09485c6`）；P2 网关 devkit `f07830d`；P3 kit `otel` 包 `68f387f`，跨仓接线 blocked 于 `v0.9.0` tag）；此前：2026-12-14 `X-QA-AGENTIC-OPS` 登记 P0/P1 进展（P0 devkit 技能 `fc5afd6`；P1 观测栈两个 infra 仓 PR 已开未合：`homelab-terraform#1` / `k8s-gitops#1`；P2 网关落 `tellurion-devkit/cmd/qa-ops` 代裁）；此前：2026-12-14 新增跨仓伞 `X-QA-AGENTIC-OPS`（QA 环境智能体运维：观测层 / 只读 MCP / 白名单写网关 / OTel 埋点，对应 ADR-054；只立单、未施工）；此前：2026-12-13 ODR-078 D5 收口（票池来源**结果级**标注：contracts `v0.34.0` 新增 `engine.UniverseProvenance` + `BacktestResponse.universe_provenance` 可选指针字段；core 在 run 起点落定、写路径 `buildBacktestResponse` 与内存读路径 `ResponseFromState` 同源取 `BacktestState`；无日历 ⇒ `pool_source=current` + `degraded` + `reason`，有日历 ⇒ `point_in_time` 并实数 `windows`/`delisted`/`uncovered`；证据 = `pkg/backtest` 5 条用例绿、`SKIP_DB_TESTS=1` 下 `pkg/backtest`/`e2e/guard`/`internal/repoguard` 全绿、3 条破坏验证（`%TEMP%` 隔离副本）各自变红后弃副本、`python tools/check_contract_pin.py` 16 腿全绿；同批订正 analytics 冻结快照第 5 处引用（`internal/orchestrationworker/executor.go` → `metrics`，来自 ODR-078 D2 的 `metrics_basis` 上报，此前该 guard 已红）；此前：2026-12-12 后端测试有效性审计 17 单落地（A1/A2 · B1–B4 · C1–C4 · D1–D5 · E1–E3；core `152ce64`…`3e581e4`，其余 data/risk/broker/orchestration/analytics/agent/kit/strategy 各仓 atomic commit；A2 静态守卫落到 core + 7 个代码仓，contracts/kit/devkit 一次性扫描零命中；四条孤立门禁与表达式对拍按裁决标「未接线/未验证」并登记为 ⏸ `CORE-V2-GATES-UNWIRED`；施工记录与逐单证据见 `docs/archive/tasks-archive-2026-12.md` §三十）；此前：2026-12-09 V3 测试计划覆盖补齐轮（G2/G6–G11 共 29 条用例落 `docs/test-plans/v3.yaml` v0.2.0；两条新 devkit 探针；TP-G4-05 破坏点订正；证据 `%TEMP%/v3runs/20261209T1115Z-v3-353f338/report.md`）；此前：2026-12-08 V3.0 M4 全面收口轮（三条既有红收口：E-V44-3 维持 absent 但理由重登记 + 新增 `reports/v2/E-V44-3/mutation.log` 与 `COVERAGE.d` 登记（`[R]` 四要素齐）；`docs/TASKS.md` §八 census 行补 `§八 0`；core 真库腿 `-tags=integration ./pkg/storage/... ./pkg/backtest/...` 在隔离库 `tellurion_core_m4_test` 全绿；`cmd/analysis` 测试侧 `gin.SetMode` 数据竞争按 AUD-12 既有规则清除（16 个测试文件删冗余调用，`TestMain` 保留唯一一次写）后带 DSN `-race` 复跑绿）；此前：2026-12-07 V3.0 M1 core 腿边界登记（§七 三条：`CORE-V3-M1-DECISION-ID-LEGACY-CANONICAL` / `RISK-V3-M1-RISK-EVENTS-DECISION-ID` / `CORE-V3-M1-EVENT-KERNEL-ABSENT`；证据 `reports/v2/E-V44-3/real-stack.md` 六条判据全 PASS + 真实 PG 落库 `version_hash` 与契约编码器逐字复算相等，`reports/v2/E-V44-3/baseline.md` 两张基线清单（不带 DSN 3 包 7 条全为缺 DSN 的 fail-loud；带 DSN 0 红、13 条 opt-in 跳过）；`go build`/`go vet` exit 0、`gofmt -l` 空）；此前：2026-12-01 kit `v0.6.0` + contracts `v0.13.0` 双 pin 升级与 V-06.P3/P4/P5 落地（判据 `TestProcessConsumption` / `TestEstimateUnavailable` / `TestProcessProvenance` 真跑绿，能力收紧回归 `TestLegacyServiceTokenIsRejectedByParseServiceToken` 绿，全仓 `go build`/`go vet`/`go test` 绿；`CORE-REGIME-TREND-SLOPE-SIGN`（DD-10）同日修复并补方向可达判据）；此前：2026-12-01 I-V17.P7 决策时点价捕获落地（E-V17-4 绿、4 条破坏验证红/还原绿、design 计数 260/155 自洽；实盘账本写点按裁决挂起为 `CORE-V2-V17-ARRIVAL-LEDGER-WRITE`，重开条件 = X6c）；此前：2026-12-01 V2.0 W0 core 侧 14 条落地（`3162b50`…`191015f`，判据 15 条全绿、破坏验证 12 条真做真还原、覆盖率 69.2% ≥ 67%；唯一红为 `e2e/tests` 两条外部栈数据前置缺失，已逐条写明不声称通过）；此前：2026-12-01 `CORE-V2-P1A-DATA-VERSION-READSTATUS` 按 ADR-043 改判（状态不落冻结读面，由内容指纹/版本派生；原「加列 + 第 16 键」作废，改立派生口径 + 两条冻结守卫）；此前：2026-11-30 订正 `CORE-V2-P1A-REPLAY-BITWISE`（真栈复跑 114 vs 108 笔的根因 = `pkg/strategy/expression/risk.go` top-N 的 map 序 + 无平手裁决，与 seed 无关；删掉引擎墙钟播种、补默认路径 3 连跑用例、原结论范围收窄，破坏验证红/逐字节还原绿）；此前：2026-11-30 W7 总验收收口 `CORE-AUDIT-FULLSTACK-2026-11`（对齐门 bh/quarterly 双腿 exit 0；破坏验证三腿改坏必红/还原必绿；五角审查 core 侧 21 条发现重核无悬空项，新发现 R1 登记不修复）+ 7 条 ⏸ 重开条件复核（全部仍不成立，逐条证据见 `reports/test-2026-11-30/summary.md` §7/§8）；此前：2026-11-30 收口 `CORE-BACKTEST-ASYNC-WRITETIMEOUT`（长任务载体选异步，同步腿单请求写截止时间延长 `cd02b6c`；真栈 300 只 × 20 日 HTTP 200/144.7s）、`X-PROBE-CANONICAL-HEALTHZ`（compose ai-service 探针改 `/healthz` + 护栏）、`X-COVERAGE-FLOOR`（11 个有测试的仓逐仓核销）；此前：2026-11-30 立单 `CORE-BACKTEST-ASYNC-WRITETIMEOUT`（同步回测 60s `WriteTimeout` 致大池长区间 EOF；实测 300 只 × 11 日 66.4s，判据 300 只 × 20 日不 EOF）；此前：2026-11-30 迁入并收口 `CORE-XREPO-MIGRATION-023-COLDSTART`（迁移器加 advisory lock `8e6bdec`，去锁稳定复现 pg_type 唯一键）；此前：2026-11-30 真栈跨仓验收收口（`CORE-V2-P1A-SNAPSHOT-ASOF-NOT-IDENTITY` ✅：data `c0aa3c8` 修复后同一请求连跑两次均 200/completed，`dataset_snapshot_hash=363e2c72…` 两行一致）；此前：2026-11-30 真栈跨仓联跑取证（core `6cf6d381…` == data `6cf6d381…`，六分量一致；同请求二次 500 立单）；此前：2026-11-30 v2 P1a② 收口三单（`CORE-V2-P1A-DATASET-HASH-PARITY` core 腿 `78816ff` / `CORE-V2-P1A-RESOLVE-AUTH` `ee4b2af` / `CORE-V2-P1A-ENGINE-VERSION-STAMP` `f41d7e3`）；此前：2026-11-30 v2.0 门禁立单并按 ODR-075 落四条裁决（C-2 入 hash ⇒ P1a② 拆为 `CORE-V2-P1A-DATA-VERSION-WIRING`（填空）+ `CORE-V2-P1A-REPLAY-BITWISE`（重放证据）；C-1 接线 ⇒ P1a④ 转 ⬜；P1c 归 analytics；ADR 只起草 ① 并推进 Accepted（授权代裁）；施工顺序 C-2 → C-1；P1c 退市证据 / P1d ⏸ / P2a ⏸ 见 §一 末「v2.0 门禁任务单」）；`CORE-BACKTEST-ENGINE-SPLIT` 的作废标记由 ✅ 改 ❌，原文与裁决原样保留）；此前：2026-11-13 九条挂起裁决 · core 侧落账——`CORE-STOCKSTATE-DISPOSITION` 退役 / `CORE-DEAD-PACKAGE-DISPOSITION` 交易三包退役 / `CORE-TEST-EVIDENCE-VERSIONED` CI artifact / `BROKER-LIVE-LOOPBACK-GUARD` 保持 Warn 并成文 / `X-CI-WINDOWS` 交叉编译门（五条原文与施工记录移入 `archive` §二十七）；`CORE-BACKTEST-ENGINE-SPLIT` 裁决不做（原文保留在本文件、标 ✅ 作废，引擎代码零改动）；2026-11-13 五角审查立单 → 同日施工收口 10 条并归档（档 3 四条 / 档 4 四条 / 档 5 两条，正文与施工记录逐字移入 `archive` §二十六；`CORE-S1-EXIT-EVIDENCE` 按主任裁决落 ⏸；`X-COVERAGE-FLOOR` / `X-CI-BASELINE-PIN` / `X-PROBE-CANONICAL-HEALTHZ` 标注 core 腿已落、留伞待对侧仓）；2026-11-13 五角审查立单（只立单不施工）——档 2（产品设计）新立 `CORE-S1-EXIT-EVIDENCE` ⬜ 与 `CORE-STOCKSTATE-DISPOSITION` ⏸；档 3（实现）新立 `CORE-REPOGUARD-HANDLER-WIRED` / `CORE-DATA-URL-SINGLE-DEFAULT` / `CORE-API-V1-INDEX` / `CORE-BACKTEST-REQUEST-UNION` ⬜、`CORE-BACKTEST-ENGINE-SPLIT` / `CORE-DEAD-PACKAGE-DISPOSITION` ⏸，并新增 §四 跨仓伞 `X-PROBE-CANONICAL-HEALTHZ`；档 4（测试）新立 `CORE-E2E-FAIL-LOUD` / `CORE-INTEGRATION-TAG-CI` / `CORE-COVERAGE-FLOOR` / `CORE-TEST-HERMETIC` ⬜、`CORE-TEST-EVIDENCE-VERSIONED` ⏸，§四 伞 `X-COVERAGE-FLOOR` / `X-CI-BASELINE-PIN` / `X-CI-WINDOWS`；档 5（文档与代码一致性）新立 `CORE-OPENAPI-MEASUREMENT-INDEX` / `CORE-CONTRACTS-DIR-NAMING`；此前：2026-11-11 全面审查 W7 台账立单（A5 授权）——§一 新立 12 条 core 六字段单（`CORE-PG-BACKUP-DR` / `CORE-CI-IMAGE-GATE` / `CORE-REDIS-EXIT` / `CORE-MIGRATION-REPLAY-GUARD` / `CORE-K8S-EXIT` / `CORE-DEAD-PROXY-SCREEN-VERIFY` / `CORE-CI-ARCHIVE-LINKS-FIX` / `CORE-DEPLOY-DRIFT-PARAM` / `CORE-RUNNER-FLAKE-RESIDUAL` / `CORE-FEE-ROUNDING-ASSERT` / `CORE-RESULT-RETENTION` / `CORE-REFS-TRAILER-RULE`），新增 §四 5 条跨仓批次伞（`X-DEP-BUMP-CONSUMERS` / `X-AGENTS-DEPENDENCY-TABLE` / `X-CI-RACE-STATICCHECK` / `X-PROBE-NAMING` / `X-LOW-CLEANUP`）；证据坐标引 ODR-068~073（`tellurion-docs:docs/archive/odr/`）；本轮只立单不修复，施工另逐单授权；2026-11-11 DDD 边界审查落单（新增 §三 13 条台账；新立 `CORE-FACTOR-DERIVED-GUARD` / `CORE-FACTOR-DEAD-PROXY` / `CORE-SPEC-FACTOR-ENDPOINTS-STALE` / `CORE-COMPOSE-FACTOR-COMMENT` / `CORE-ANALYSISARTIFACT-RETENTION` / `CORE-MARKET-INDEX-DAILY-EXCEPTION`；跨仓裁决 ADR-038~041）；2026-11-11 `CORE-FACTOR-CACHE-WRITER` 裁决（ADR-037：`factor_cache` 是分析上下文的读模型，owner=core、形态=消费点按需实时，不新增数据库写者；否决 core 预热作业与归 data，四条落地卡点与重开条件已写入任务单，本轮不实现）；2026-11-11 本地编排收敛为单一 `docker-compose.yml`（撤销 QT-79 代裁 `D-DEPLOY-1 = A`，见归档 §二十三 `CORE-COMPOSE-UNIFY`）：默认 4 服务 + `--profile full` 4 服务、broker 进默认栈、数据库走宿主机原生 16.15、e2e 高额度改命令行 env；2026-11-11 登记 `CORE-RISK-REMOTE-FALLBACK-DEAD`（`risk_service.url` 的三处远程回落恒不可达，本轮只文档化：`config/analysis-service.yaml` 注释 + `docs/SPEC.md` §主要配置段 写实，代码零改动，待裁决删 or 接线）；改写 `CORE-BROKER-STARTUP-PRECONDITION` 的前提（实测三种编排都没给 core 注入 `BROKER_URL`，先后顺序问题排在接线之后）并给 `CORE-BROKER-RUNTIME-RECHECK` 补行号；2026-11-10 data-service 部署面收口（compose 改跨仓镜像 + `DATABASE_URL`/`DATA_MARKET_SCHEMA`，e2e 删死覆盖，k8s configmap/deployment 补 schema 与 DSN，`check_deploy_consistency.py` 新增 5e + 跨仓读取点；checker `exit 0`，四条破坏验证真做真还原；Docker daemon 不可达，未跑容器腿）；2026-11-10 晚 `QT-32` 真资产服务端到端取证（新增 opt-in `cmd/analysis/wiring/strategy_asset_live_test.go`：对真 `assetservice` 进程走 create → source → 登记 artifact → validate → promote(`X-Actor`) → `promotions` 审计读 → `CheckStrategyRef` 放行 `{id}@{v1}` 与 latest；拒绝两条真实路径 = v2 版本 hash 404 `strategy_not_found` / v2 artifact hash 409 `strategy_not_promoted`；`ASSET_SERVICE_URL=http://127.0.0.1:18090 go test ./cmd/analysis/wiring -run TestStrategyAssetGate_LiveAssetService -count=1 -v` PASS，未设 env 时 SKIP；破坏验证把状态位判定临时 `&& false` ⇒ 红，按备份还原本文件 `sha256=E2CBBAC6…712DFF4A` 一致、复跑绿）；2026-11-10 有库腿实测 + `QT-82` 收口（独立 PG 16.15 `:5433` 库 `tellurion_core`：先补 `NewPostgresStore` 运行时迁移、再按序 psql 应用 `migrations/0000000{1,2,3}/up.sql`，`pkg/storage` 11 条有库用例全绿；`pkg/marketdata` 3 条 / `pkg/backtest` 1 条 / `pkg/expression` 1 条原因 `ohlcv_minute`、`market_activity`、`stock_sector_map` 已随数据面退役且全仓无 DDL 而红，裁决 ①a 后新增 `pkg/testenv/market_tables.go` 形状镜像夹具并接入三处测试，5 条全绿（`EXIT=0`），破坏验证删表 + 撤夹具 ⇒ 重回 42P01 红、还原后复绿；`docs/SPEC.md` §数据归属 与 `AGENTS.md` 第 3 条已写跨仓只读表清单）；`QT-32` K11 执行侧闸门（2026-11-10：`strategy_ref` 非空先在资产服务过「`status=promoted` + promote 审计留痕」闸门，同步 handler / worker 旁路 / provenance 身份覆盖三处落地，空 ref 内置路径逐字节不变；三条破坏验证真做真还原、`gofmt -l` 空、`go vet ./...` = 0、`go test ./... -count=1` = 0（ok=70）；strategy 侧读面 `SVC-STRAT-G3-B` 同步 commit `92573b5`）；`QT-32` 收口（2026-11-10 晚：dsl 载体 promote 代裁 B = 不开放无 artifact 载体的版本级 promote，strategy `Promote` 对 builtin/dsl/external 显式 400 `unsupported_carrier` + 两条测试腿 + 破坏验证真做真还原；core 侧闸门无需改动——这三类版本 resolve 恒 404、不会被假放行；`tellurion-strategy` 全套 `gofmt -l` 空 / `go vet` = 0 / `go test ./... -count=1` = 0）；`QT-78` 收口（2026-11-10：真栈真 run `203ae0a198dd02f0530aeb70dfc0c036` 产出 portfolio-snapshot / factor-exposures 两类载荷且 hash 非空、analytics 两条归因恒等式 |Δ|=0、删持仓反证腿真跑出 409 `missing=holdings`；同批修掉「收尾强平清空期末持仓」与「发布期误读引擎级因子缓存」两条生产路径缺陷，`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-AI-RETIRE` 收口（2026-11-10：七表 DDL/索引/读写实现/启动 seed 清零，当场实测 ①写点 6→0 ②seed 3→0 ③DDL 7→0；core 新增 `internal/repoguard/storage_ai_tables_retired_test.go` 三条反向护栏 + agent 侧缺表尝试，三处破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-RISK-G3` 跨仓收口证据（2026-11-10：core 侧新增 `pkg/risk` 新旧限额对拍测试；真 PG + 真 risk 进程的告警投递演练跑出真实行、停服后 outbox 转 `failed/attempts=3` 不静默丢；演练痕迹已清、生产代码零改动）；`SVC-CORE-AN-RETIRE` 收口（2026-11-09：归属裁决 = 保留并冻结；生产侧 import 冻结为 3 条、repoguard 新增/减少均红、破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-RISK-RETIRE` 收口（2026-11-09：14 个 `risk_manager.*` 读点归零、5 个 `alert.*` 阈值改代码常量、`resolve_enabled` 出厂 true、新增 `pkg/risk` 快照换算与 wiring 装配测试、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-STRAT-RETIRE` 收口（2026-11-09：三条 grep 生产侧归零 0/0/0、删 DDL / storage 5 方法 / `pkg/strategy/db.go` DB 腿、新建退役护栏 + 两条破坏腿真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-RUN-RETIRE` WF 半边收口（2026-11-09）；`SVC-CORE-DATA-RETIRE` 收口（2026-11-08：④ 四条 grep 生产侧归零 0/0/0/0、新建退役护栏 + 破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0；库侧用例因未设 `TEST_DATABASE_DSN` 按既有约定 skip）；`SVC-DEPLOY-01` 收口（2026-11-08：聚合 compose 栈 `up -d --build --wait` EXITCODE=0、7/7 容器 healthy；同轮修 `strategy` 缺 `JWT_SECRET` 的启动闸缺陷；宿主机 PG 占 5432 ⇒ postgres 宿主端口用临时 override 5433，已在正文如实登记）；跨仓补裁 #11~#13 落档（2026-11-08）；QT-77 结案（2026-11-07 晚：真 PG + 真服务补齐风险 resolve 200 / data ingest 200 / 无 token 401 与空 token 破坏腿；同批在 risk 修 PG approve 撞主键缺陷，见 QT-77 ⑥/⑥b/⑦）；QT-51 收口合入（2026-11-07：`task/qt51-execution-port` rebase 到本地 `main@b3f100e` → 唯一冲突 `docs/TASKS.md`（保留 main 侧）→ ff merge `a2e388a`；回滚点 tag `archive/qt51-execution-port`；四道门禁真退出码全 0、`ok`=70 / `FAIL`=0；等价性摘要 `60a2713b…` 与归档报告同值；破坏验证真做真还原）；第五轮·ADR-036 并行服务化 MVP（2026-10-26：六仓=服务、G0/G1/G2 并行、G3 切读串行、旧实现退役总单）；第四轮·目的对齐审计（2026-10-26，见 `docs/design/qt-decoupling/purpose-alignment-audit-2026-10-26.md`；不改既有单状态，只加审计指针）。第 4 代换代（2026-10-20）；**2026-10-20 补分仓批次（ADR-D29 / QT-05~09）与改名批次（ADR-D30 / QT-60）**。来由：ADB-029 abi v2 裁决（D24/D25/D26/D28）+ P0 第二轮深度审查（`docs/design/qt-decoupling/p0-round2-review.md`，N1~N9）。本代 30 张新工单**全部可追溯到设计文档的具体节**（无一条来自猜测）；第 3 代 6 项（DBT-13~18）经前提复核后原样延续。第 3 代正文已归档到 `archive/TASKS-2026-10-20-archived.md`。**2026-10-21 任务台账批量重分布**：QT-05 主单 → `tellurion-contracts`（kit 腿拆 QT-05-B → `tellurion-kit`）、QT-17 → `tellurion-agent`、QT-40~45 + QT-41b → X 线 6 个服务仓（各自 `docs/TASKS.md` 正式六字段单，「占位仓不写正式任务单」旧约定作废）、QT-61 按腿拆分登记（agent/ui 各留本腿记录，core 本文件为完整四腿权威版）；本仓台账收缩为**总序 + 指针**，迁出单正文不镜像。**2026-10-23 B6**：QT-10/11/22 落点已核（只加「落点已核」注记，不改六字段语义），W1 七单仓归属见 `docs/design/qt-decoupling/w1-repo-ownership.md`。**2026-10-23 C1**：QT-07 S2 ①~⑤ 与 QT-09 ①~⑤ 落地（双仓 tag、pin/仓边护栏 18 腿、契约语料 33 条三侧自检、`make contracts-conformance`）；⑥ S3 仍等 QT-50 + QT-17。**2026-10-25 B6-1**：QT-07 ⑥ **S3 结案**——agent 侧已删 `replace tellurion => ../tellurion`（三查：零 import / `go.mod` 无 require 无 `=>` / CI 不 checkout core），core 侧同批清空两条为它开的过期容忍（`check_contract_pin.py` 的 `LOCAL_REPLACE_WHITELIST` 清空 + `check_repo_autonomy.py` 的 `KNOWN_GAPS` R1 行），夹具腿翻成「不在白名单 → 红」；18 腿自证、9 pin 实扫、12 仓全量三查全绿，取证与破坏验证见 QT-07 ⑥ 结案两条。**同日 裁-17**：B6-2「服务间凭证传递」的派工前提经源码实测订正为三条面（只有 `core→risk` 与 `analytics→上游` 是真 401；本仓 `authz` 不管读面；compose 里 `data-service` 未接 `JWT_SECRET`；`tellurion-data` 那四条路径没进策略表 ⇒ 403，token 不解决）—— 0 代码，落 QT-50 未落第 5 条。2026-11-12 `CORE-FACTOR-CACHE-WRITER` 按 ADR-037 D2 实现收口（run 级按需求值 + 门禁只读 run 级物化；`public.factor_cache` 标为退役遗留表，删表与读面清理另立 `CORE-FACTOR-CACHE-RETIRE`）；`CORE-REDIS-EXIT` / `CORE-BACKTEST-RANGE-COVERAGE` / `CORE-BACKTEST-OPS-TEXT` / `CORE-FACTOR-CACHE-RETIRE` 同日收口并归档；2026-11-12 `CORE-MIGRATION-REPLAY-GUARD` 收口（迁移改为「每条一事务 + 账本 `core_schema_migrations`（版本 + 指纹 + 应用时间）」：已应用同指纹跳过，指纹不符或账本领先于代码拒绝启动，存量库首次接管重放幂等 DDL 并记账；集成用例覆盖半途失败、重启续跑、接管与拒绝启动）；2026-11-12 `CORE-CI-ARCHIVE-LINKS-FIX` 收口（归档层 60 条相对链接补层级、2 处失效配置引用加「已删除」注记；`check_doc_links.py --include-archive` 由 60+2 条红转绿，两条破坏验证真做真还原）；2026-11-12 `CORE-STRATEGY-SCREEN-FALLBACK-DEAD-UPSTREAM` 按裁决 B1 收口（`value_screen` 多票删死腿、改为可诊断 `contracts.ErrDataGap` ⇒ 逐日 `data_gap_skipped`、终态 `invalid`；`multi_factor` 只删死腿、控制流不变；`retiredUpstreamAllowlist` 归零 + 4 条正向对照；真验红：改前同一引擎用例 `completed`、改后 `invalid`）。2026-11-12 `CORE-STRATEGY-MULTIFACTOR-PSEUDO-VALUE` 收口（本地价量路径的 `valueScore` 实为价格区间，裁决选 ②：价值维度缺席、quality/momentum 重归一化，Factors/Metadata 标记可追溯）；同批 `CORE-STRATEGY-SCREEN-LOCAL-VALUE` 立单（C 方案，值维度读路径 `pkg/storage/daily_basic.go` 已就位：PIT `trade_date <=` 取最近一条、`pe_ttm`→`pe` 回退且来源可见、市值万元→元单点换算、NULL = 该票当日不参与筛选；映射单测 + 真库反例绿）；2026-11-12 `CORE-STRATEGY-SCREEN-LOCAL-VALUE` 收口并归档（C 方案落地：run 内 daily_basic 快照 + fundamentals ROE，`pe<=`/`pb<=`/`roe>=` 单多票统一生效，零覆盖与 <50% 低覆盖按 B1 报 `ErrDataGap`，provenance 暴露 `pe_source`/覆盖数；commit `1317934`、`de85f71`）；2026-11-12 `CORE-CI-IMAGE-GATE` 收口并归档（CI 新增 `image-build` job 真跑 `docker build -f Dockerfile.service .`，检查器补 compose build 面与 `go build ./cmd/xxx` 目标目录两项静态检查；破坏验证改坏构建目标 ⇒ 检查器 exit 1 + 真构建 exit 1，还原后 SHA256 一致；commit `dd5a98f`）；2026-11-12 `CORE-K8S-EXIT` 收口并归档（7 份清单移入 `deploy/k8s/archive/`，检查器加「活跃层必须零清单」守卫、退役态明说跳过范围；12 仓 grep `kubectl apply`/kustomize/helm 零命中；破坏验证放回一份清单 ⇒ exit 1、删除后 exit 0；commit `480aab9`）；2026-11-12 `CORE-REFS-TRAILER-RULE` 收口并归档（`Refs:`/`Reviewed:` 改可选、任务号可追溯仍为硬约束、不回填历史；取证按实测订正为「少数带 trailer」并写入 AGENTS；commit `cca11ec`）；2026-11-12 `CORE-RESULT-RETENTION` 收口并归档（明细 90 天 / run 级汇总与 provenance 365 天 / 被引用的结果永不删；时间基准 `finished_at`、清理留 `detail_purged_at`、引用判定按真实表且拿不准即保留、运行中跳过、逐 run 事务 + 幂等 + dry-run；commit `f50affe`、`1d07a39`、`5af46cb`）；2026-11-12 `CORE-RISK-REMOTE-FALLBACK-DEAD` 收口并归档（裁决 = 删：删三处恒不可达的 HTTP 回落与 `risk_service.url`，无 RiskManager 即 fail-closed；AST 护栏 + 三条 fail-closed 行为腿、破坏验证真做真还原；commit `5729395`）；同日 `CORE-RISK-CREDENTIAL-PATH` 三态鉴权真跑取证（无 token 401 / viewer 403 / service 200，隔离实例、凭证不入库；commit `a916a51`）；`X-PROBE-NAMING` 收口归档（data 摘 `/health` 别名后 e2e 复验全绿）；`CORE-ANALYSISARTIFACT-RETENTION` 复核 T1 未触发（commit `ee9a8cf`）；台账口径订正：挂起 23 条中 core/risk 两条 CREDENTIAL-PATH 为同一缺口两侧；2026-11-12 `CORE-AUDIT-FULLSTACK-2026-11` 全栈运行时验收（复用运行中的 `--profile full` 栈：8/8 健康、开放态鉴权、数据面读写、momentum / multi_factor / value_screening 三策略 completed、UI 四路由渲染通过；4 项未覆盖各有原因，W1~W7 未完成，保持 🔶）；2026-11-12 `CORE-BROKER-STARTUP-PRECONDITION` 收口归档（文档腿补齐：deploy README 启动前置 + 三类失败原文、runbook 补 `wait-for-deps` entrypoint 阶段；k8s 腿随 `CORE-K8S-EXIT` 退役消失；隔离容器真跑 broker 不可达 ⇒ exit 1 且点名依赖）；2026-11-12 四条 X 伞逐仓只读复核：`X-DEP-BUMP-CONSUMERS`（kit pin **6 仓**均为 `v0.5.0`；broker **未引入 kit**、不是 pin 落后；7 仓 pgx `v5.11.0` / go `1.26.11` + `govulncheck` 门，本轮独立复跑 EXIT=0）、`X-AGENTS-DEPENDENCY-TABLE`（6 仓 AGENTS §4 与 `go.mod` 一致；broker 未引入 kit）与 `X-LOW-CLEANUP`（5/5 腿）关账归档；`X-CI-RACE-STATICCHECK` 收口归档（7/7 腿：CI 步骤 8/8 + ui 构建门；AGENTS §2 覆盖面 data `8bc33e8` / strategy `4839b54` / risk `b79de84` / orchestration `37349eb` / analytics `6f05d20` / contracts `4fdcb53` / broker `984646e`，逐仓只读核对与各自 `ci.yml` 一致）。2026-11-12 新登记 `CORE-BENCH-CALENDAR-FIXTURE`（⏸：`BenchmarkBacktest` 缺交易日历、一跑即 fail；重开 = 提供 fixture 或改用合成日历）；同日 W3 回测审计实跑后新登记 `CORE-LISTING-SEED-UNWIRED`（⏸：上市日历种子无生产调用者 + 偏差标记未实现，幸存者偏差修正在真实路径未生效）与 `CORE-CI-DB-LEGS-SKIPPED`（⏸：CI Test job 无 PG/DSN，PIT 与迁移账本用例长期 skip）。2026-11-12 台账卫生批次：活跃层 8 条已完成项（`CORE-COMPOSE-UNIFY` / `CORE-STRATEGY-MULTIFACTOR-PSEUDO-VALUE` / `CORE-FACTOR-DERIVED-GUARD` / `CORE-FACTOR-DEAD-PROXY` / `CORE-SPEC-FACTOR-ENDPOINTS-STALE` / `CORE-COMPOSE-FACTOR-COMMENT` / `CORE-RISK-CREDENTIAL-PATH` / `OPS-X1D-PROD-MIGRATION`）原文逐字移入归档 §二十三并补索引行；同批把共享内存/竞态硬化的 4 个提交（`5e8b433` / `fac3a3f` / `b25fb6a` / `4054f52`）补登为伞条目 `CORE-MEMORY-HARDENING-2026-11`，验证证据坐标见该条（CI run `43225020965` / `43226869498`）。2026-11-12 `CORE-FACTOR-ANALYTICS-SURFACE` 收口并归档（B-05 后端腿：`factor_returns` / `ic_analysis` 的生产者 + 横截面聚合读面 `/api/factor-analytics/*` 4 条；不复活 ADR-041 D1 禁止的 per-symbol 求值面；真库 `ON CONFLICT` 幂等与 summary 用例 PASS）。2026-11-12 `CORE-SIGNAL-FEED-READ` 收口并归档（A-09 后端腿：`GET /api/signals` 倒序信号流，读能力缺失 503 不伪装空流；真库 `ListRecent` 用例 PASS）。2026-11-12 `CORE-REVIEW-PENDING-AGGREGATE` 收口并归档（A-04 断言 5 / G1：`GET /api/review/pending` 多源聚合，任一源未知即 `pending:null` — 不画恒 0 角标；agent 侧 `GET /api/explore/review/pending` 契约定稿写在 openapi 与归档条目）。2026-11-12 `CORE-BENCH-CALENDAR-FIXTURE` 收口并归档（按 fixture 日期合成交易日历，`BenchmarkBacktest` 恢复 `88979200 ns/op` + PASS；新增 `TestBenchmarkTradingDaysMatchFixture` 钉住口径）。2026-11-12 `CORE-LISTING-SEED-UNWIRED` 收口并归档（data `72b96aa` 的 `GET /api/v1/stocks/listing-windows` 接线：新增 `internal/listingseed`，启动期与 walk-forward 窗口引擎都注入 `SetListingWindows`；失败**不合成**窗口、快照 `degraded` + `pool_source=current`；新增 `GET /api/listing-windows/status` 偏差标记读面）。2026-11-12 `CORE-CI-DB-LEGS-SKIPPED` 收口并归档（CI Test job 设 `TEST_DATABASE_DSN` + `tools/ci/applymigrations` 显式迁移步，PIT / 迁移账本用例不再 skip；补齐 `ohlcv_daily_qfq` / `market.stocks` 外仓表镜像；隔离 PG 上全套件 `EXIT=0`、总量覆盖率 72.5%，破坏验证改公告日判定即红）。2026-11-12 W5 起栈追加验收（隔离卷/独立库：新镜像 `tellurion-core:w5-20261112` 首启 ledger 85 行 = 代码 85 条、二启 digest 不变零重放；结论已记入 ODR-072 追加节，详见 §五）。2026-11-12 台账口径按活跃层实际条目重算为 **18 条**（§一 5 + §三 13），`CORE-CI-DB-LEGS-SKIPPED` 正文「没有 services: postgres」的过时描述已订正。
---

# TASKS — tellurion 未完成项

> **归档说明（2026-11-11 起；2026-12-15 全量归档）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12-15 又把当时活跃层**全部 69 条 ✅ 条目**原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) §三十二，活跃层原位只留一行 ✅ 指针（收口日期 + 锚点）。两份归档顶部都有「检索索引」表（ID / 标题 / 收口日期 / commit / 证据链接）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-12.md`。原分区标题与未完成条目（⏸ / ⏳ / ⛔ / 🔶 / ❌，23 条）一字未动。
>
> **`QT-08` 的登记点**：`tools/check_repo_autonomy.py` 的 `KNOWN_GAPS`（core 的 R3 缺口）按**活卷**检索工单号 `QT-08`；该单原文早在 [`tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)，活卷的登记点是本文件 `## 维护本文件` 的「执行顺序」行（本次归档未改动它）。删掉那行会让自治自检变红 —— 要么保留它，要么同批改 `KNOWN_GAPS`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `❌ 作废（主任裁决不做或前提证伪；**不计完成、不计入开放项**，留裁决记录）` / `✅ 完成（附日期，随即移入归档）`

> **挂起计数（判据维护，勿手改）**：§一 4 · §二 0 · §三 0 · §四 0 · §五 0 · §六 0 · §七 1 · §八 0 · §九 0 · 合计 5
> 口径 = 各分区内 `### ` 条目标题含 `⏸` 的条数；判据 = `internal/repoguard/tasks_census_test.go`，手改数字一位即红并点名差在哪几条。下方 2026-11-12 的「18 条」是历史审计快照，不作现状读。
> 2026-12-16 台账瘦身（docs-governance）：五条已收口（`CORE-SYNC-MIGRATE-TO-DATA` / `CORE-RISK-SNAPSHOT-RELOAD` / `CORE-V2-V43-P5-REPORT-EVIDENCE` / `X-CI-BASELINE-PIN` 四条 ✅ 与 `CORE-BACKTEST-ENGINE-SPLIT` ❌ 作废）原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)；同日续批（2026-12-16 台账归档）再把 `CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST`（真库 / 并发腿已由 CI run `49617216588` 验证 ✅）与 `X-QA-AGENTIC-OPS`（P0–P4 主面收口）两条 ✅ 原文逐字移入同一归档（锚点 `#CORE-V2-V40-IDEMPOTENCY-KEYS-PERSIST` / `#X-QA-AGENTIC-OPS`）。挂起计数不变（两条都是 ✅，不进 ⏸ 计数；此句写的「合计 6」是当时（同日 `CORE-S1-EXIT-EVIDENCE` 转 ⛔ 之前）的旧口径，**现行以本文件顶部计数行 `合计 5` 为准** —— 见下方 2026-12-16 `§一 5→4 / 合计 6→5` 一行）。
>
> 2026-12-16 `CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 后端腿交付：标题状态由 ⏳ 改 🔶（不是 ⏸，不计入挂起），挂起计数不变（§九 计数漂移已由 main 侧校正，本批未改条目）。
> 2026-12-16 `CORE-S1-EXIT-EVIDENCE` QA 实测后由 ⏸ 转 ⛔（前置 LLM 配额已满足并已实跑，但证据未达成；不是挂起），§一 5→4 / 合计 6→5。
> 2026-12-16 `CORE-S1-EXIT-EVIDENCE` 精确状态订正（docs-only，状态仍 ⛔）：agent 证据层已修（PR #23 / merge `f9e7f01`，断凭证轮次落 `failure_class=environment_failed`），但服务层仍写 `completed/admitted` ⇒ 以服务层为判据的 S1 出口仍未过；不标 ✅。本次订正落地 **PR #54 / merge `2f8f26b`**。
> 2026-12-16 `CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 收口：🔶 → ✅（后端腿 + QA 真栈齐全；UI 后置独立项 `UI-V2-W5-V42-RISK-PARAMS-ENTRY` 不作关闭前置），原文移入归档（归档 **PR #51 / merge `d694d66`**）；挂起计数不变。
> 2026-12-16 新立 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS`（⛔，设计 + 阻塞登记，零代码）：把隔夜降级决策落到执行期单票权重上限，跨重启需 DDL、halt 需新运行期状态，按 Ask First 未施工。
> 2026-12-16 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS` 选型裁决（A）并解除 Ask First：按「限界上下文 / 单一真相 / 可重启正确性 / 最小公开语义扩展」逐项比较后选 **A（core 自有决策表 + 生效限额覆盖层 + halt 运行期状态）**，B/C 被否理由见该条「选型裁决」小节；状态 ⛔ → 🔶；实现 **PR #53 / merge `c18f235`**。
> 2026-12-16 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS` 收口：CI `Integration tag tests` 实跑三条 `TestIntegration_OvernightDecisions_*` 均 **PASS**（run `49690986124` @ `c18f235`、main 最近 run `49783700571` @ `800e48c`），真栈 leg1/leg2/leg4/leg5 通过（QA 真栈验收报告 2026-12-16）⇒ 🔶 → ✅，原文移入归档（锚 `#task-CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS`）；同批修 readiness `blacklist_gap` 在 `wired` 下输出假值的缺陷；合并 **PR #57 / merge `ba62ecd`**。

> 2026-12-17 新立 `CORE-V2-W5-V42-CLIP-CONSUME`（🔶，V42 真栈阻断缺陷）：`POST /api/execution/orders` 在流动性裁剪生效时仍按原始数量报单；修复把 `OrderChainDecision.Clip` 带到执行入口并在提交前消费（裁后量 > 0 按裁后量报，为 0 拒绝），减仓不套开仓侧裁剪。代码 + 单测已绿，真栈复验待 merge 后由用户本地 agent 执行。
> 2026-12-18 `CORE-V2-W5-V42-CLIP-CONSUME` B-2 后续（仍 🔶）：真栈复验暴露裁后量 328,718 非整手被 broker 400。按开发视角会前材料落点：整手归一改在 `pkg/risk/order_chain.go` 裁剪收尾 `finalizeClipLot`（买入/开仓侧复用 `pkg/risk/lot.go` 的 `NormalizeOrderQuantity` 板块规则向下整手、不抬升突破上限；卖出保留零股），`risk_chain.clip.quantity` 对 600000.SH 输出 328,700，原始 cap 328,718 留在 `RawQuantity` / reasons / audit；执行层 `clipSubmission` 不做最后一跳静默取整，只做 post-clip `ValidateOrderQuantity` fail-closed（不合法 → 422 `order_clip_unexecutable` + `gate`）；响应与审计保留 `requested_quantity` / `clipped_quantity`（328,718）/ `submitted_quantity`（328,700）；未裁剪保持原量、减仓/零股卖不截断。真栈 B-2 步骤 3/5 待 merge 后由用户本地 agent 重跑。
> 2026-12-17 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 收口：🔶 → ✅（依据用户 2026-12-17 B-1 真栈复验报告：core `a3e9bd2`（`k3_after` / `event_kernel`）、risk `8cc0214`、data `ae884a4`，隔离库 `env_v31e_1218`，5 条 run 全 `event_kernel`，四条判据全过；`E-V31-2` / `E-V32-3` / `E-V31-3` 三条腿均已 ✅），原文与施工记录移入归档（锚 `#task-CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE`）；`CORE-V2-W5-V42-CLIP-CONSUME` 保持 🔶 不动（B-2 未跑）；挂起计数不变。

> **台账口径订正（2026-11-12 复核查出）**：
> - **挂起计数 18 条**（2026-11-12 只读复核后，按**活跃层实际条目逐条计数**，不再用「加减推算」）：§一 5 条（`CORE-ANALYSISARTIFACT-RETENTION` / `CORE-BROKER-RUNTIME-RECHECK` / `CORE-RISK-SNAPSHOT-RELOAD` / `CORE-MARKET-INDEX-DAILY-EXCEPTION` 不改 / `CORE-AUDIT-FULLSTACK-2026-11` 🔶；`CORE-DATA-MIGRATIONS-EXIT` 已标 ✅ 作废，不计）+ §三 13 条 = 18。此前写 23 是错的：处置稿收口的 8 条从未从计数里减掉，`CORE-BENCH-CALENDAR-FIXTURE` 又漏加，两处误差叠在旧数上。
> - `CORE-RISK-REMOTE-FALLBACK-DEAD` 旧写「本轮只文档化、代码零改动、待裁决」容易被读成「什么都没做」；准确口径是**文档化已落、等的是删/接线裁决**。2026-11-12 裁决 = 删，已收口并归档（commit `5729395`）。
> - `CORE-RISK-CREDENTIAL-PATH` 的验收从「200/401/401」订正为「200/401/403」（无凭证 401、凭证有效但角色不足 403）；真跑取证见归档（commit `a916a51`）。
> - `X-PROBE-NAMING` 收口归档：data 已摘 `/health` 别名，core 侧 e2e 复验全绿。
> - `CORE-ANALYSISARTIFACT-RETENTION` 复核：ADR-039 T1 **未触发**，保持「等 T1」挂起（commit `ee9a8cf`）。

## 一、未做 / 挂起 / 外部依赖

> 本节 = 本轮（2026-11-11）台账重整时登记的遗留边界。已收口单的正文与施工记录一律在归档里：2026-10 及以前的 74 张 → [`tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12-15 全量归档的 69 条（横跨 §一 / §四 / §六 / §七 / §八 / §九）→ [`tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) §三十二。本文件不再镜像正文，只在原位留一行 ✅ 指针。

> ✅ 2026-12-17 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` · 收口（E-V31-2 / E-V32-3 / E-V31-3 三条腿均已 ✅；B-1 真栈复验四条判据全过）；原文与施工记录见 [归档 · GOVERNANCE-OVERNIGHT-CORE 收口](archive/tasks-archive-2026-12.md#task-CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE)。

> ✅ 2026-12-18 `CORE-REFERENCE-RUN-METRICS-CONFLICT` · 收口（P0：同内容寻址 run_id 换 metrics 即 `ErrReferenceRunConflict` + HTTP 409；旧 metrics 不再静默保留；真库回归见 `pkg/storage` 与 `cmd/analysis/wiring` 两条 DSN 腿）；原文、选型理由与施工记录见 [归档 · REFERENCE-RUN-METRICS-CONFLICT 收口](archive/tasks-archive-2026-12.md#task-CORE-REFERENCE-RUN-METRICS-CONFLICT)（PR [#65](https://github.com/rx-dev-s/tellurion/pull/65)；merge `25207e1`；CI run `50159155978` `success`，含 Test / Integration tag tests）。
> ✅ 2026-12-31 `CORE-AUTH-BOOTSTRAP-LOCK-GUARD` · 收口（修 `TestCreateFirstAdmin_SerialisedByAdvisoryLock` 在 `-race` 下的空判据与 10s 硬超时：改为 `pg_stat_activity` 实证锁等待并在放行前复核，放行后收尾预算 30s；旧测试在错锁 key 变异下 3/3 假绿，新测试在错锁 key 与整段删锁下均 6s 内精确变红，真锁 `-race -count=5`、`--cpus=2` 受限与 `pkg/auth` 整包 `-race` 全绿；零改 `auth.go` 生产代码）；原文与破坏验证记录见 [归档 · CORE-AUTH-BOOTSTRAP-LOCK-GUARD](archive/tasks-archive-2026-12.md#task-CORE-AUTH-BOOTSTRAP-LOCK-GUARD)
> ✅ 2026-12-31 `CORE-SECOND-STATE-SMOKE-PREFLIGHT` · 收口（`second-state-smoke.sh` 增加 §4.8 开放态上游 `data-service` 无 token `GET /stocks` 前置探测：非 200 时仅 `second_state_read_stocks_count` 记 `BLOCKED`（无 FAIL 时 `overall_exit=2`），不冒充 FAIL 也不计 PASS；QA 实测非开放态 5 PASS+1 BLOCKED/exit=2、临时开放态上游 6/6 PASS/exit=0；同步 `docs/STACK-TEST-PREREQ.md` §4.8/§4.8.4，并将 staticcheck 48 条存量发现按主任裁决立单列观察 backlog 单 `CORE-STATICCHECK-BASELINE`）；原文与实测记录见 [归档 · CORE-SECOND-STATE-SMOKE-PREFLIGHT](archive/tasks-archive-2026-12.md#task-CORE-SECOND-STATE-SMOKE-PREFLIGHT)

> ✅ 2026-12-18 `CORE-STACK-SMOKE-BASELINE` · 收口（Round A 起栈准备：v3 计划补丁落盘且 sha 与 devkit manifest 一致；隔离栈默认启用 risk 快照 + `k3_after` + `BUILD_COMMIT` 注入；新增行情/日历夹具与两条冒烟判据）。本仓无 Docker / PG，**起栈冒烟未实跑**，判据为静态可验证 + 待用户本地执行。原文与施工记录见本节 [`CORE-STACK-SMOKE-BASELINE`](#core-stack-smoke-baseline)（PR [#66](https://github.com/rx-dev-s/tellurion/pull/66)；merge `435422e`；CI run `50165050337` `success`，六腿全绿）。

> ✅ 2026-12-18 `CORE-STACK-SMOKE-CLOSEOUT` · 收口（2026-12-18 隔离栈 smoke 与 B-2 暴露的 5 项问题：覆盖层钉 `STRATEGY_ASSET_RESOLVE_URL=http://strategy:8090`、`event_kernel`/`k3_after` 身份改记 `quant.reference_runs` 并写清 `/provenance` 404 语义、§5.4 手工单改 `350,000@10 + decision_id` 触发 `328,718→328,700`、夹具 `volume=65,743,697`、`/readyz` 四项与黑名单 `not_enabled`/`tradability_check: not_configured` 口径）。沙箱无 Docker / PG，**真栈复验未执行**；原文与施工记录见本节 [`CORE-STACK-SMOKE-CLOSEOUT`](#core-stack-smoke-closeout)。

### CORE-STACK-SMOKE-BASELINE

**Round A 起栈准备：v3 计划补丁 + 隔离栈冒烟材料** [P1] ✅ 2026-12-18（未实跑：沙箱无 Docker / PG）

- **① 目标**：让「按当前 main 从零起隔离栈」能真跑通「`/readyz` 全 ok → 一笔 event_kernel 回测返回非空结果且响应 metrics 与 DB 一致 → 一笔手工单裁剪后 broker 接受」的冒烟；并把 devkit PR #6 的 v3 计划 triage 结果落进本仓可执行计划。
- **② 上下文**：`docs/test-plans/v3.yaml` 由 devkit 的 `plans/v3/manifest.yaml` 以 sha256 绑定；12 条设计用例缺可执行条目（`TP-G1-01/03/05`、`TP-G3-03/04/06`、`TP-G4-01/02/03/04`、`TP-G5-04/05`）。隔离栈覆盖层 `deploy/compose/isolated-test.override.yml` 此前写死 `RISK_SERVICE_RESOLVE_ENABLED=false`，按当前 main 会让每个 run `risk_rules_unavailable`；起栈文档 `docs/STACK-TEST-PREREQ.md` 的迁移计数停在 85；镜像只注入 `tellurion/pkg/backtest.versionOverride`，`/healthz.commit` 恒 `unknown`。
- **③ 要求**：① 应用 v3 计划补丁并校验文件 sha256 = `6a20dbd7…5471`；② 覆盖层启用 risk 快照（env 名以 `config/analysis-service.yaml` 的 `risk_service.resolve_token` 映射为准：`RISK_SERVICE_RESOLVE_TOKEN`）、钉 `ENGINE_AUTHORITY_PHASE=k3_after`、worker 与 core 同库同口径；③ 起栈文档按实际更新迁移计数与最小冒烟判据；④ `Dockerfile.service` 把 `BUILD_COMMIT` 同时注入 `main.Commit`（`/healthz.commit`）；⑤ 提供确定性行情 / 交易日历 / 标的夹具，足以支撑 event_kernel 回测与手工单裁剪 + 整手。
- **④ 约束与非目标**：不在 core 重建 `market.*` 建表或写入路径（夹具只 INSERT 数据行，日线可重放刷新）；不伪造风险规则或黑名单夹具——risk 出厂规则集由 risk 启动时 `SeedFactory` 提供，黑名单族未下发时启动日志如实报 `not_enabled`（另有 `tradability_check: not_configured`，见 `CORE-STACK-SMOKE-CLOSEOUT` 口径更正）；不放宽任何冒烟判据来掩盖「未实跑」。
- **⑤ 验收**：`sha256sum docs/test-plans/v3.yaml` = `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`；`go build ./...` / `go vet ./...` / `gofmt -l .` / `internal/repoguard` / `tools/check_doc_links.py` 全绿；起栈冒烟按 `docs/STACK-TEST-PREREQ.md` §5.3 / §5.4 执行（**本单未实跑**）。
- **⑥ 边界**：`docs/test-plans/v3.yaml`、`deploy/compose/isolated-test.override.yml`、`deploy/seed/isolated-smoke.sql`、`Dockerfile.service`、`docs/STACK-TEST-PREREQ.md`、`deploy/README.md`、`docs/TASKS.md`；risk 侧规则/黑名单真相与 risk API 行为不在本单。
- **重开条件**：真栈冒烟任一条不成立（尤其 risk resolve 取不到快照、event_kernel 结果为空、手工单未裁剪或报送量非整手）时重开并附真实响应。

> **施工记录（2026-12-18，静态验证）**：
> - **计划补丁**：`git apply` 后 `sha256sum docs/test-plans/v3.yaml` = `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`，与 devkit manifest 钉值逐字节一致；补丁内 `TP-G0-03` 未被加入 `cases`/`phases`（triage 的 `not_planned` 落在 devkit 侧，本仓计划文件没有该状态字段，故不做编造性登记）。
> - **覆盖层**：`analysis-service` / `worker` 增 `RISK_SERVICE_RESOLVE_ENABLED=true`、`RISK_SERVICE_RESOLVE_URL=http://risk:8089`、`RISK_SERVICE_RESOLVE_TOKEN=${RISK_SERVICE_RESOLVE_TOKEN:-}`、`ENGINE_AUTHORITY_PHASE=k3_after`；二者 `depends_on` 增 `risk: service_healthy`（risk 的启动顺序是建表 → `SeedFactory` → Listen，端口就绪即规则 active）。
> - **健康自报**：`Dockerfile.service` 在 `BUILD_COMMIT` 非空时追加 `-X main.Commit=${BUILD_COMMIT}`（只给 analysis-service，worker/dualrun/paperday 不受影响）。
> - **迁移计数**：按 `allMigrationStatements()` 实算为 **159** 条（迁移编号到 091，账本是**按语句**计数，不是按编号）；文档同时保留 2026-11-12 的 85 行历史读数。
> - **夹具**：`deploy/seed/isolated-smoke.sql` 灌 `market.trading_calendar`（anchor±窗口工作日）、`market.ohlcv_daily_qfq`（3 票 × 约 79 个工作日，确定性价格）、`market.stocks`、`market.stock_sector_map`；`anchor` 默认 2026-12-17，可 `-v anchor=` 覆盖（手工单参考价窗口 5/30 天，锚点必须贴近执行日）。
> - **未实跑**：构建沙箱无 `docker` / `psql` / `pg_isready`，两条冒烟（`docs/STACK-TEST-PREREQ.md` §5.3 / §5.4）**未执行**；已把判据写成可机械执行的命令，待有 Docker + PG 的环境按文档执行。
> - **自查**：`go build ./...`、`go vet ./...`、`gofmt -l .`、`internal/repoguard`、`tools/check_doc_links.py` 全绿；PR [#66](https://github.com/rx-dev-s/tellurion/pull/66)，merge `435422e`，CI run `50165050337` 六腿全绿（Build & Test / Docker image build / NT sidecar tests / Dual-run alignment gate / Doc link check / agent-compat）。

### CORE-STACK-SMOKE-CLOSEOUT

**2026-12-18 隔离栈 smoke 与 B-2 暴露问题收口** [P1] ✅ 2026-12-18（静态/文档/夹具收口；沙箱无 Docker / PG，真栈复验未执行）

> 来源：2026-12-18 隔离栈 smoke 与 B-2 实测（QA 宿主，tellurion `435422e`，compose 项目 `tellurion-qa-435422e`，独立卷）· 关联：`CORE-STACK-SMOKE-BASELINE`、`CORE-V2-W5-V42-CLIP-CONSUME`
>
> **2026-12-18 后续真栈结果（基线 `f4f83c0`）**：B-2 步骤 3/5 已通过（HTTP 201、`clipped_quantity=328718`、`risk_chain.clip.quantity=328700`、`submitted_quantity=328700`、broker `accepted`、reasons 含 `board_lot_rounding→328700（原始裁剪量 328718）`，详见 `CORE-V2-W5-V42-CLIP-CONSUME`）；§5.3 步骤 3 因夹具 `market.ohlcv_daily_qfq` 缺 `visible_at`（237 行全 NULL）被 data-service PIT 读面整批丢弃而 500（`/datasets/resolve` 500），修复见 `CORE-STACK-SMOKE-PIT-FIX`，待修复合入后由用户复跑。**整体冒烟不记为通过。**

- **① 目标**：收口实测暴露的五项问题，让「按文档原样命令起栈 + §5.3 取到完整 metrics/身份证据 + §5.4 主单真正走完裁剪与整手并被 broker 接受」成立，且期望值可从夹具推出。
- **② 实测事实与数值（QA 宿主，`435422e`）**：
  - 原生 Linux Docker 宿主按 `docs/STACK-TEST-PREREQ.md` §2 原样起栈失败：`STRATEGY_ASSET_RESOLVE_URL` 默认 `http://host.docker.internal:8090` 不可解析；显式 `http://strategy:8090` 后 10 容器全 healthy。
  - 同步 `event_kernel` 回测：`quant.run_provenance` **0 行**，`GET /api/backtest/{id}/provenance` 404 `job_not_found`；`quant.reference_runs` 有行，`metrics_json` 与响应 **14 个指标逐值一致**。判定为**设计**：事件内核只写 `reference_runs`，`run_provenance` 只由日频 go 引擎写而 `k3_after` 拒绝该引擎；`/provenance` 驱动表是 `run_provenance`，故 404 `job_not_found` 表示「无留痕行」而非回测不存在。
  - §5.4 旧示例缺必填 `decision_id`（400 `decision_id_required`）；补上后 2,000,000 股（@9.227237…）权重 18.45% > 12%，被 `position_weight` 前置 422 拒，未进入裁剪。
  - 夹具 `volume=1,000,000` ⇒ ADT=1,000,000 ⇒ `participation_cap=0.005` 裁出 5,000（已整百），`328,718→328,700` 未被触发。
  - `/readyz` checks 为四项（database / schema / sandbox_pit_audit / universe_listing），`universe_listing=unavailable` 不判失败但须写明；黑名单门实际日志 `not_enabled`（risk 快照未下发 `governance_blacklist` 族），另有 `tradability_check: not_configured`；§5.3 的 GET 读面是 envelope（指标在 `.result` 内），`/report` 平铺。
- **③ 改动**：
  - `deploy/compose/isolated-test.override.yml`：analysis-service 与 worker 钉 `STRATEGY_ASSET_RESOLVE_URL: http://strategy:8090`（非 compose 宿主机直跑仍用 yaml 的 `localhost:8090`）；根 compose 注释与 `deploy/README.md` 同步。
  - `deploy/seed/isolated-smoke.sql`：三票 `volume=65,743,697`、`turnover=close×65,743,697`，日线 `ON CONFLICT DO UPDATE` 可重放刷新；头注改为流动性裁剪 + 整手与 `not_enabled` / `tradability_check: not_configured`；期望值推导写入头注（ADT=65,743,697 ⇒ cap=floor(328,718.485)=328,718 ⇒ 主板整手 328,700）。
  - `docs/STACK-TEST-PREREQ.md`：§5.3 改四项 readyz 口径、envelope/`/report` 双口径对拍、`reference_runs` 身份与 14 指标对拍、`/provenance` 404 语义；§5.4 改为 `350,000 股 @10 + decision_id`（3.5% ≤ 12% 过权重门，350,000 > 328,718 触发流动性裁剪，328,718→328,700）；§4.5/§4.7/§4.2 同步 `k3_after` 身份与黑名单口径；front matter 记录实测。
  - `docs/SPEC.md`、`docs/ARCHITECTURE.md`、`docs/openapi.yaml`、`cmd/analysis/{handlers_backtest_provenance.go,handlers_execution.go}`、`cmd/analysis/wiring/reference_runs.go`：写清事件内核 run 不写 `run_provenance`、`/provenance` 404 `job_not_found` 语义与 `reference_runs` 身份来源；修正 `clipped_quantity` 注释（= 原始裁剪量 `RawQuantity`，与 `clip.quantity` 不同）。
  - `docs/test-plans/v3-e2e.yaml` / `v3-e2e.md`：TE-J2-01 身份证据改为 `quant.reference_runs` 并断言 `run_provenance=0` + `/provenance` 404 `job_not_found`；TE-J6-03 改 `350,000@10` 并断言 `clipped_quantity=328718`、`submitted_quantity=328700`；黑名单术语改 `not_enabled` + `tradability_check: not_configured`。
- **④ 验收（本机静态，沙箱无 Docker / psql，真栈未跑）**：
  - `go build ./...` exit 0；`go vet ./...` exit 0；`gofmt -l .` 空。
  - `go test ./internal/repoguard -count=1` → ok；`go test ./cmd/analysis -run 'TestExecution_|TestClipSubmission|TestManualOrderDefaults|TestBacktestProvenance|TestProvenance|TestCompose_' -count=1` → ok；`go test ./pkg/risk -run 'TestOrderChain|TestClipResult|TestManualOrder|TestLiquidity' -count=1` → ok；`go test ./pkg/backtest/... -run 'TestProvenance|TestRunAuthority|TestValidateRunAuthority|TestReference'` → ok；`go test ./pkg/storage -run 'ReferenceRun|Provenance'` → ok；`cd e2e && go test ./guard/...` → ok。
  - `python3 tools/check_doc_links.py --include-archive` → 0 坏链；`python3 tools/check_deploy_consistency.py` → 绿；YAML 解析 `v3-e2e.yaml` / `isolated-test.override.yml` / `docker-compose.yml` / `openapi.yaml` 全通过。
  - **仍未验证（必须真栈执行）**：按 §2 原样命令起栈（原生 Linux 10 容器 healthy）；§5.3 对 event_kernel 回测取 `reference_runs` 身份与 14 指标 diff、`/provenance` 404；§5.4 主单 `350,000@10` 得到 `clipped_quantity=328718` / `submitted_quantity=328700` 且 broker 接受（即 `CORE-V2-W5-V42-CLIP-CONSUME` 的 B-2 步骤 3/5 复验）；夹具旧库重放 `ON CONFLICT DO UPDATE` 升级 volume 后的 ADT 读数。以上均待用户本地 agent 在 merge 后真栈复验，不在此记为通过。
- **⑤ 边界**：`deploy/compose/isolated-test.override.yml`、`deploy/seed/isolated-smoke.sql`、`docs/STACK-TEST-PREREQ.md`、`docs/SPEC.md`、`docs/ARCHITECTURE.md`、`docs/openapi.yaml`、`docs/test-plans/v3-e2e.{yaml,md}`、`deploy/README.md`、`docker-compose.yml`（仅注释）、`cmd/analysis` 注释、`docs/TASKS.md`；不改 contracts / risk / broker / devkit 仓，不改 `docs/test-plans/v3.yaml`（sha 钉住）。

### CORE-STACK-SMOKE-PIT-FIX

**隔离栈冒烟夹具补齐 PIT 列（`visible_at`）与 §5.3 口径收口** [P1] ✅ 2026-12-18（夹具/文档收口；§5.3 步骤 3 待修复合入后由用户复跑，不记为整体通过）

> 来源：2026-12-18 用户本地真栈（基线 `f4f83c0`）按 `docs/STACK-TEST-PREREQ.md` §5.3 原样复跑，步骤 3 失败 · 关联：`CORE-STACK-SMOKE-CLOSEOUT`、`CORE-V2-W5-V42-CLIP-CONSUME`

- **① 目标**：让隔离栈夹具写入的 `market.*` 行满足 data-service PIT 读面要求（`visible_at` 非空且口径正确），使 §5.3 步骤 3 回测可完成，且可重放补齐旧夹具库。
- **② 真栈证据（`f4f83c0`）**：`POST /api/backtest` 500，日志 `计算身份视图失败: 数据版本解析失败: dataset_version_unavailable: GET /datasets/resolve ... 500`；data-service 返回 `{"error":{"code":"internal","message":"serving: bar source returned rows without knowledge_time: 168 row(s) dropped in 2026-10-01T00:00:00Z..2026-12-17T00:00:00Z"}}`；根因是 `deploy/seed/isolated-smoke.sql` 写 `market.ohlcv_daily_qfq` 未填 `visible_at`（237 行全 NULL）。诊断性 `UPDATE ... SET visible_at = (trade_date::timestamp + interval '15 hours') AT TIME ZONE 'Asia/Shanghai' WHERE visible_at IS NULL` 后同一请求 200 completed，14 项指标逐值一致，身份五键正确，`/provenance` 404 符合预期。
- **③ 改动**：① `deploy/seed/isolated-smoke.sql` 日线补 `visible_at = trade_date 当日 15:00 Asia/Shanghai`，`ON CONFLICT DO UPDATE` 同步刷新；头注写明推导与「测试夹具、不构成数据归属证据」。② 同文件排查：`market.stock_sector_map` 属 data A 集 12 表、有 `visible_at` 列，补 `anchor-150d 00:00 Asia/Shanghai` 并 `DO UPDATE` 刷新；`market.trading_calendar` / `market.stocks` 非 A 集，data schema 无 `visible_at` 列，不经过 PIT 闸门，不补并在头注/文档写明依据。③ `docs/STACK-TEST-PREREQ.md` §5.3 / §4.7 写明夹具已含 `visible_at`、data-service 读面依赖与缺失报错样例（硬前置，非可选）。④ 不改身份实现、不放宽 PIT 判据。
- **④ 约束与非目标**：不改 core 身份实现与 PIT 判据；不重建 `market.*` DDL；不改 `market.*` 生产写入路径；不碰 contracts / data / risk / broker / devkit 仓。
- **⑤ 验收（本机静态；真栈步骤 3 待用户复跑）**：`go build ./...` / `go vet ./...` / `gofmt -l .` 干净；`internal/repoguard` 与 `python3 tools/check_doc_links.py --include-archive` 绿；夹具自检新增 `ohlcv_daily_qfq_visible_at_null` / `stock_sector_map_visible_at_null` 应为 0。真栈：`§5.3 步骤 3` 待修复合入后由用户复跑，**本条不记为整体冒烟通过**。
- **⑥ 边界**：`deploy/seed/isolated-smoke.sql`、`docs/STACK-TEST-PREREQ.md`、`docs/TASKS.md`。

> **施工记录（2026-12-18）**：夹具日线 `visible_at` 采用与诊断一致的 `((trade_date::timestamp + INTERVAL '15 hours') AT TIME ZONE 'Asia/Shanghai')`；`ON CONFLICT (symbol, trade_date) DO UPDATE` 增加 `visible_at = EXCLUDED.visible_at`。`stock_sector_map` 改为 `ON CONFLICT DO UPDATE` 刷新 `sector_name` / `visible_at`。自检新增两条 `*_visible_at_null` 计数。文档明确 `market.trading_calendar` / `market.stocks` 无该列（A 集 12 表清单不含、recon 实测列集无 `visible_at`），不参与 PIT 闸门。本机沙箱无 Docker / PG，未跑真栈；§5.3 步骤 3 与旧夹具库重放由用户复跑。

### CORE-STACK-SECOND-STATE-RECIPE

**补 TE-X1-02 的「第二态回环真栈」可执行配方与冒烟脚本，解除 blocked** [P1] ✅ 2026-12-18（配方/脚本交付；TE-X1-02 重开条件已具备，仍待用户实跑，**不记为通过**）

> 关联：`TE-X1-02`（`docs/test-plans/v3-e2e.yaml`，本轮不改其状态/oracle）、`CORE-STACK-SMOKE-PIT-FIX`、`CORE-STACK-SMOKE-BASELINE`。A1 实测：容器形态必须绑 `0.0.0.0`，无 `JWT_SECRET` 且未声明 `AUTH_INSECURE` 时按第 4 态拒起，第二态（回环绑定 + 无 secret + 只读降级）只有宿主机二进制能跑。

- **① 目标**：给 TE-X1-02 提供可复制、可执行的宿主机回环第二态真栈配方（文档 §4.8 + `deploy/scripts/second-state-smoke.sh`），使该条从 blocked 解锁；不改 auth 实现。
- **② 上下文**：第二态判据在 `pkg/bootstrap.DecideAuthStartup`（无 `JWT_SECRET` / `AUTH_JWT_SECRET`、无 `AUTH_INSECURE` / `AUTH_INSECURE_EXPOSURE`、`SERVER_HOST=127.0.0.1` → 进程起、写面与受保护端点 `503 auth_unavailable`、读面公开）；隔离栈 PG `127.0.0.1:15432`、data `8081`、risk `8089`、broker `8091`；全闸对照栈 `E2E_FULL_AUTH_URL`（隔离栈重建 analysis-service 带 `JWT_SECRET` 为 `8085`，或 runbook §5.1 的 `9085`）；viewer token 由同一 `JWT_SECRET` 签发。
- **③ 改动**：① `docs/STACK-TEST-PREREQ.md` 新增 §4.8：构建 `./cmd/analysis`、Linux/macOS 与 Windows PowerShell 两版环境变量（显式 `unset` / `Remove-Item` 四个 auth 变量）、端口/容器冲突处理（第二态默认 `18085`，与容器 `:8085` 不冲突；需依赖服务在跑，先停全闸 core 或换端口）、启动日志降级标记、503/200/401/403 期望矩阵与 curl 命令、全闸栈与 viewer token 取法、脚本用法。② 新增 `deploy/scripts/second-state-smoke.sh`：构建并以剔除 auth 变量的环境起第二态二进制，校验降级日志，逐条跑 `POST /api/backtest` / `POST /api/execution/orders` → 503 `auth_unavailable`、`GET /healthz` / `GET /api/stocks/count` → 200、全闸无 token → 401、viewer 调 admin 面 → 403；逐条输出 `PASS` / `FAIL` / `BLOCKED` 与真实 `curl_exit`，缺 token / 缺服务 / 端口被占 / 缺依赖命令一律 `BLOCKED` 且非零退出，不得记 pass；不造 PowerShell 版（Windows 按 §4.8 手工执行）。
- **④ 约束与非目标**：不改 `pkg/auth`、`pkg/bootstrap.DecideAuthStartup`、路由或任何 auth 实现；不改 `docs/test-plans/v3-e2e.yaml` 的 oracle / 判据来迁就实现；不新增 DDL、不动 `market.*`、不碰其他仓；不把 TE-X1-02 写成已通过（仍待用户实跑）；若实测与文档不符，按缺陷登记而不是放宽文档。
- **⑤ 验收（本机静态；真栈待用户实跑）**：`go build ./...` / `go vet ./...` / `gofmt -l .` 干净；`internal/repoguard` 与 `python3 tools/check_doc_links.py --include-archive` 绿；`bash -n deploy/scripts/second-state-smoke.sh` 通过；缺服务/缺 token 路径实跑输出 `blocked=6 overall_exit=2`（无 `PASS`）；本机沙箱无 Docker / PG，**未跑真栈矩阵**；TE-X1-02 的重开条件（配方 + 脚本）已具备，仍待用户在隔离栈实跑后回填结果，**本条不记为 TE-X1-02 通过**。
- **⑥ 边界**：`docs/STACK-TEST-PREREQ.md`（新增 §4.8）、`deploy/scripts/second-state-smoke.sh`（新增）、`docs/TASKS.md`。

### CORE-J2-IDENTITY-STRICT-RESTORE

**2026-12-18 恢复被放宽的 J2 身份判据，并让同步 `event_kernel` 路径真正产出五身份** [P1] ✅ 2026-12-18（静态/单测/真库腿条件执行；真栈未实跑）

> 关联：`CORE-STACK-SMOKE-CLOSEOUT`、`TE-J2-01`。**本条撤回上一轮把 `TE-J2-01` 从「五身份非空 + `risk_rules_hash` 非空时 64hex + binding 显式 bound/unbound」放宽为「`identity_json` 合法 JSON 即可（允许 `{}`）」的判据修改**；判据强度不低于原版，且不再改判据适配实现。

- **① 目标**：`TE-J2-01` 恢复严格身份判据；同步 `event_kernel` 回测路径在 `quant.reference_runs.identity_json` 产出显式身份视图，五身份与 binding 均可从 `reference_runs` 或响应机械断言。
- **② 实现口径（`{key,status:bound|unbound,value?,reason?}`，宁可写 `unbound` 也不留空）**：
  - `identities.dataset_snapshot_hash`：**bound**（64hex）；复用 `DatasetSnapshotInput` 与 `data_version` 派生口径，取数口与日频引擎共用（analysis / worker 同址同配置）。
  - `identities.params_hash`：**bound**（64hex）；对生效策略参数（默认 ⊕ 覆写）与入口 `locked_params` 做稳定哈希。
  - `identities.version_hash`：带策略资产引用时 **bound**（资产服务签发 hash）；未带时 **unbound** + `reason=strategy_ref_not_provided`。
  - `identities.risk_rules_hash`：本路径（事件内核不消费规则快照）**unbound** + `reason=not_consumed_by_engine`（不得静默省略）；消费时记录绑定值。
  - `identities.fill_timing`：**bound** + `value=same_close`（同时仍在响应顶层 / `result.fill_timing` / `/report` / `metrics_json->>'fill_timing'`）。
  - `binding`：显式 `bound|unbound`；未声明 V3 身份时 **unbound** + `reason=not_provided`，四字段逐项显式 `unbound` + reason；`{}` 不再出现且判据不接受。
  - 身份视图（五身份 + binding）并入派生 `run_id`：改参数 / 数据版本 / 策略版本 / 成交口径得到新坐标；名单公告时间等不在身份视图内的环境因素仍由 metrics 冲突闸拦下（E-V31-3）。
- **③ 读面与文档**：同步路径不写 `run_provenance` 保留为设计；文档区分「`/provenance` 404 是驱动表无留痕」与「身份是否齐备」（前者不能替代后者断言）；`TE-J2-01` / `STACK-TEST-PREREQ` / `SPEC` / `v3-e2e.md` 同步严格判据。
- **④ 回归（Go 单测 + 真库腿按 CI 条件）**：同参数两次身份一致；改 `locked_params` / `strategy_params` / `data_version` 后 `params_hash` / `dataset_snapshot_hash` 与坐标随之变化；未带策略引用 `version_hash=unbound` 带 reason；`{}` 与缺项 / bound 无值 / unbound 无 reason 均不通过；真库腿 `TestReferenceRunDB_EventKernelIdentityStrictPersisted` 在 `TEST_DATABASE_DSN` 下执行、`SKIP_DB_TESTS=1` 时按既有约定跳过。
- **⑤ 边界**：`cmd/analysis/wiring/{event_kernel,reference_runs,strategy_asset,reference_runs_db_test}.go`、`cmd/analysis/{handlers_backtest,setup}.go`、`cmd/worker/main.go`、`pkg/backtest/{run_identity,dataset_version}.go`、`docs/{TASKS,SPEC,STACK-TEST-PREREQ}.md`、`docs/test-plans/v3-e2e.{yaml,md}`；不改 contracts / risk / broker 仓。
- **未验证**：真栈复验（本沙箱无 Docker / PG）；真库腿需在 CI 的 PG 腿执行。

### CORE-V2-W5-LIVE-FILL-FEED · 实盘路径缺成交回报流：冷却 / 熔断 / 换手预算在真实链上不可达 [P0] ⛔ 2026-12-01 登记

> 档 5（v2 门禁）· 来源：2026-12-01 收口 `RISK-V35-COOLDOWN-UNWIRED` 时的施工前核查 · 关联：~~`CORE-V2-W5-V35-COOLDOWN-PRODUCER`~~（2026-12-16 已并入本条）、`CORE-V2-W5-V36-BREAKER-TAKEOVER` ⑥、risk 仓 `RISK-V35-COOLDOWN-UNWIRED`

> **合并记录（2026-12-16，主任决定）**：`CORE-V2-W5-V35-COOLDOWN-PRODUCER` 并入本条。冷静期触发侧唯一写入口已接（`cmd/analysis/main.go` 装配 `risk.NewPersistentCooldownController`，经 `wiring.CooldownStopLossProducer` 挂在手工单成交侧；2026-12-15），但**外部成交回报流**（非本服务提交的成交）仍缺，与本条同一前置。子条从活跃列表移除，原文与重开条件见 [归档 §三十三](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V35-COOLDOWN-PRODUCER)。本条**不关闭**：真实链上三道门仍不可达。

- **① 目标**：让三道依赖「成交侧事实」的门在**实际跑的那条链**上可判 —— 冷静期（要止损成交的已实现盈亏）、熔断（要权益的时序观测，日度快照即可）、换手预算（要成交额）。前提是先有**成交回报流**；在此之前这三道门在真实路径上不是「没接线」，是「**不可达**」。
- **② 事实与证据（2026-12-01 实测，均可复现）**：
  - 构造点：`git grep -n "NewLiveEngine(" -- "*.go"` 的非测试命中只有定义处 `pkg/trading/engine.go:85`；`NewLiveEngine(` 只出现在 `pkg/trading/*_test.go` 与 `e2e/v2/cooldown_parity_test.go` ⇒ **生产零构造点**。
  - 权益端口：`git grep -n "func .*GetAccountBalance" -- "*.go"` 只命中测试实现；`pkg/brokerhttp` 的 `AccountInfo.TotalAssets` 属于另一条链（`trading.LiveTrader`）的端口，不是 `trading.Broker` 的实现。
  - 真实链：`cmd/analysis` 走 `trading.LiveTrader`（`pkg/brokerhttp`）→ `NewExecutionHandler`（`handlers_execution.go`）。`LiveTrader` 的方法集只有 `GetPositions` / `GetAccount` / `SubmitOrder` / `GetOrders`，**没有成交回报订阅**；`ExecutionHandler` 不消费成交事件 ⇒ 「止损成交 → 已实现盈亏」在这条链上**不产生**。
- **③ 影响面（点名，不泛指）**：
  - **冷静期**：唯一把「止损成交 → 判据 → 状态 → 库」串起来的是 `LiveEngine.handleStopLossCooldown`，它挂在不跑的引擎上 ⇒ 真实链上 `quant.risk_cooldown_state` 永远没有生产写入行，闸门 `pass` 只说明「库里没有记录」。
  - **熔断**：`BreakerState.ObserveContext` 需要权益/回撤观测；真实链只有 `AccountInfo.TotalAssets` 的点值，无持久化时序、无调度（见 `CORE-V2-W5-V36-BREAKER-TAKEOVER` ⑥「权益曲线观测生产者仍缺」）。
  - **换手预算**：`TurnoverBudget` 需要成交额；真实链上没有任何成交额累计点。
- **②′ 成交回报面核查（2026-12-01 实测，结论：不能直接接，缺口不在「有回执没接」）**：
  - **已有、不必重造**：broker `GET /api/broker/accounts/{accountID}/fills`（`tellurion-broker/internal/httpapi/httpapi.go:77,159`）+ `Gateway.QueryFills(ctx, accountID, since)`（`internal/gateway/ports.go:29`，`since` 含边界、按 `(FilledAt, FillID)` 升序）+ core 侧 `trading.FillReceiptSource` 与 `LiveLedgerWriter.Ingest`（`pkg/trading/live_ledger.go:275`：`fill_id` 幂等、费用三态、确认链）。
  - **阻断 A（tellurion-broker · 谁补：broker 仓）**：真实网关 `XTPTrader.QueryFills`（`internal/gateway/xtp.go:128`）**恒返回 `down()`（`ErrChannelDown`）**；回执只有 `Mock` 产生（`internal/gateway/mock.go:538`）。更关键的是**服务端今天装配的就是 Mock**（`cmd/…/main.go:109` `Gateway: mock`）⇒ 现在把消费者接上去，读到的会是**合成回执**——拿假成交去触发冷却/换手预算，比没有数据更糟。**今天券商不返回真实成交回执。**
  - **阻断 B（数据项 · 谁补见括注）**：`broker.Fill` 有 `Side` / `Quantity` / `Price` / `Commission+StampTax+TransferFee` / `FilledAt`（方向与成交额可得出），但**没有**判据要的两项：
    - **成交前成本**（谁补：维护持仓成本的唯一所有者，须单独立口径）——`pkg/ledger.FillLedgerEntry` 只记成交，不含平均成本/已实现盈亏 ⇒ 减仓成交的已实现盈亏在实盘链上根本不产生；
    - **成交时刻的账户权益点值**（谁补：**券商回执**）——`Fill` 无此字段；`GetAccount().TotalAssets` 是轮询点值且 XTP 未实现，**滞后值不能替代**（会与本条⑥的分母口径冲突）。
  - **阻断 C（core · 前置小项）**：`trading.FillReceipt` 丢了 `Side` 与 `Symbol`（映射 `pkg/brokerhttp/fills.go:50` 只带 id/数量/价/费用/时间）⇒ 接线前必须补；补了今天也无消费者，故登记为前置而非本单改动。
  - **阻断 D（host）**：`NewLiveLedgerWriter` / `FillReceipts` **零生产调用点**——没有进程轮询回执（`cmd/analysis` 的 `ExecutionHandler` 不消费成交）。
  - **口径已达标的一半（别改坏）**：`Ingest` 把回执源报错原样上抛（`live_ledger.go:283-286`），**不会**把「拉不到」读成「没有成交」；`FillReceipt.Fee` 三态（nil = 通道没带，不得记 0）。
  - **重开顺序（写死）**：A（券商真实回执）→ C（core 补 `Side`/`Symbol`）→ B②（回执带成交时刻权益点值）→ B①（持仓成本/已实现盈亏的唯一维护点）→ D（宿主轮询）。任一步未落地就接「回执 → 判据 → 落库」，都只会得到一条恒空的链。
- **④ 重开施工时的要求**：① 成交回报流必须有**唯一生产者**与明确职责方（broker 回调 / 对账轮询二选一，写明谁的职责）；② 每笔成交至少带：成交前成本、方向、数量、成交额、成交时刻、**当时账户总权益点值**；③ 三道门接在**同一个**成交回报点上（一次成交同时喂冷却 / 换手预算 / 熔断观测），禁止各自轮询出三份「事实」；④ 冷静期落库走 `risk.NewPersistentCooldownController`，core 侧唯一装配入口是 `pkg/trading.NewWiredLiveEngine`（缺 store / policy / 权益口径 / scope / 时钟即构造失败）。
- **⑤ 重开条件**：出现第一条**生产**成交回报流（真实下单后，库里能读到该笔成交及其已实现盈亏）。三条门任一声称「已可判」时，必须在真实栈上有一条可读的状态行，不以用例通过为据。
- **⑥ 关闭禁令**：本条**不得以「`LiveEngine` 已接冷却」为由关闭**。`NewWiredLiveEngine` 交付的是「能力就绪 + 宿主接线只有一条路」（守卫 `TestLiveEngineOnlyBuiltThroughWiredConstructor` 禁止生产代码直接调 `NewLiveEngine`），**不是**「冷却在真实下单里生效」——真实链上没有它的构造点，也没有成交回报。**也不得**以「回测/研究侧已接成交记账」为由关闭（见 `CORE-V2-W5-V42-TURNOVER-FILL-WIRING`）：研究成交记进 `backtest:<runID>` 的 run 作用域日账，不是实盘账户的成交事实。

### CORE-V2-W5-V42-CLIP-CONSUME · 订单链裁剪结果未被执行入口消费（流动性裁剪后仍按原量报单）[P0] ✅ 2026-12-18（代码修复 + 单测 + B-2 真栈步骤 3/5 于 `f4f83c0` 通过；§5.3 步骤 3 另因夹具缺 `visible_at` 待修复合入后复跑，**不记为整体通过**）

> 来源：2026-12-17 V42 真栈验收（用户报告）· 关联：`CORE-V2-W5-V42-MANUAL-ORDER-SOURCES`（后端默认值让流动性门默认可判）、ADR-055（参与率运行期覆盖）、ADR-046 补篇 §12.5（流动性门）

- **① 目标**：让闸门链的**裁剪结论**在真实下单路径上被执行 —— `OrderChainDecision.Clip` 裁后量 > 0 ⇒ broker 收到裁后量；裁后为 0 ⇒ 明确拒绝（`code` + `gate`）；任何情况下不得静默按原量提交。
- **② 缺陷与真栈证据（2026-12-17，用户报告；本机未复跑真栈）**：`risk.liquidity.participation_cap` 由 `0.1` 经 `runtime_override` 改为 `0.005` 后，`600000.SH` long limit `350,000` 股 @10；ADT≈`65,743,697`，按 cap 上限约 `328,718` 股。**实际**：HTTP 201、`verdict=adjudicated`、liquidity `status=pass`、broker accepted `remaining_quantity=350000`，无拒绝无裁剪。
  **根因**：`cmd/analysis/handlers_execution.go` 用原始 `req.Quantity` 调 `trader.SubmitOrder`；`evaluateOrderChain` 返回的 `riskChainReport` 只搬逐门明细、不含 `OrderChainDecision.Clip`；裁剪只在 `pkg/risk/order_chain.go` 的 `applyLiquidity` 内改写局部 `clipState`，结果没有传出链。
  **B-2 真栈复验失败证据（2026-12-18，core `a3e9bd2`）**：首轮修复后链已把 350,000 股裁到 `submitted_quantity=328718`（reason `participation→0.005`），但 broker 返回 HTTP 400 `invalid_order: quantity 328718 is not a multiple of lot size 100`，查单 404，未形成订单；100,000 股单未触发裁剪，201 受理且 broker `remaining_quantity=100000`（证明上限已生效）。回滚后 350,000 股单同样卡在 328,718 整手 —— 问题不在风控上限，而在裁剪结果未按板块申报规则归一（链给出 328,718 直接报送）。
- **③ 要求（已落地，含 2026-12-18 B-2 后续）**：① `riskChainReport` 新增可选 `Clip *risk.ClipResult`（`json:"clip,omitempty"`，仅 `Clipped=true` 时出现），链的裁剪结论随响应与执行入口一起走；② **整手归一位于 `pkg/risk/order_chain.go` 裁剪收尾 `finalizeClipLot`**（执行层不做最后一跳静默取整）：买入/开仓侧复用 `pkg/risk/lot.go` 的 `NormalizeOrderQuantity` 板块规则（主板/创业板 100 股整手向下归一、科创板 ≥200 / 北交所 ≥100 之上保留整股），归一只向下、不抬升突破裁剪上限（不足最小申报单位保留原始裁剪量，交执行层拒绝 422）；卖出/减仓（`IsSell`）保留零股、不归一；③ `Clip.Quantity` 是归一后的可申报量（600000.SH `328,700`），原始裁剪上限 `328,718` 写入 `ClipResult.RawQuantity` 并留在 `reasons`（`board_lot_rounding→328700（原始裁剪量 328718）`）与 audit，不静默改单；④ 执行提交层 `clipSubmission` 只做 post-clip `risk.ValidateOrderQuantity` fail-closed：裁后量 > 0 且通过校验 ⇒ 报送该量；裁后为 0 或未通过校验（非整手/不足门槛）⇒ 422 `code=order_clip_unexecutable` + `gate`，broker 零调用（`ClipResult.ClippingGate()` 把 reason 前缀映射回闸门）；无裁剪 ⇒ 原量（行为逐字节不变）；⑤ 日志/响应同时保留 `requested_quantity` / `clipped_quantity`（原始裁剪 328,718，来自 RawQuantity）/ `submitted_quantity`（链归一后 328,700），`risk_chain.clip.quantity` = 328,700，风控口径与订单有效性可区分；另保留 `clip.reasons`（含 `participation→0.005` 与原始裁剪量 328,718）/ 边界版本与 hash / 流动性门 reason（`participation=…@adt=…@asof=…`）；⑥ 减仓（`DirectionShort`/`DirectionClose`）**不套开仓侧裁剪与整手/板块归一**（零股卖不截断）—— 与 `CheckOrder` ④ 跳过卖出权重、`Firewall.AdmitReduce` 不阻断减仓同源；把买入侧权重/流动性上限套到减仓上会把「清仓」截成「卖 10%」。
- **④ 约束与非目标与分层决定**：不发明新裁剪语义（沿用 `ClipResult.Clipped/Quantity/Reasons`）；不改链顺序/`GatePreset`/`CheckOrder` 规则；**不改 `pkg/risk` 的风险上限口径**（参与率/单票权重裁剪公式不变，原始 cap 328,718 仍可审计）；**分层决定（2026-12-18 B-2 按开发视角会前材料修订）**：板块感知向下整手由 **`pkg/risk/order_chain.go` 裁剪收尾 `finalizeClipLot`** 负责（复用 `lot.go` 的 `NormalizeOrderQuantity`，买入侧归一、卖出保留零股）；执行层 `cmd/analysis/handlers_execution.go` 的 `clipSubmission` **不做最后一跳静默取整**，只做 post-clip `ValidateOrderQuantity` fail-closed（不合法 422）；此前落点在执行层的方案已回退，改为「链产出可申报量 + 原始裁剪值进 reasons/audit + 响应三量可区分」；不碰 contracts / UI / `tellurion-risk` 仓。
- **⑤ 验收（本机实测，2026-12-17 首轮 + 2026-12-18 B-2 后续）**：
  - `go test ./pkg/risk/... -count=1` → `ok tellurion/pkg/risk`（`TestOrderChainLiquidityClipExposesQuantity` 期望同步更新：350k/cap 0.005 ⇒ `Clip.Quantity=328700`（整手归一）+ `RawQuantity=328718` + `Weight` 自洽 + reasons 含 `participation→0.005` 与原始 328718 + `ClippingGate=liquidity`；新增 `TestOrderChainClipLotRoundingBoardAware`：主板/创业板 328,718→328,700、科创板/北交所门槛之上保留整股、不足门槛不抬升（99/150）、卖出 `IsSell` 保留零股不归一；`TestClipResultClippingGate`：空 reasons 不得读成 bounds）。
  - `go test ./cmd/analysis -run 'TestExecution_(LiquidityClip|ClipToZero|ClipBelowOneLot|Unclipped|Reduce)|TestClipSubmission|TestManualOrderDefaults' -count=1` → `ok`（`TestExecution_LiquidityClipDrivesSubmittedQuantity`：broker 收到 `328700`、回执 `quantity=328700`、`requested_quantity=350000`/`clipped_quantity=328718`/`submitted_quantity=328700`、`risk_chain.clip.quantity=328700` 且 reasons 保留 328718；`TestExecution_ClipBelowOneLotRejectsInsteadOfSubmittingRequested`：裁后 99 股未通过 `ValidateOrderQuantity` → 422 + `order_clip_unexecutable` + `gate=liquidity` + broker 0 次；`TestExecution_UnclippedOrderKeepsRequestedQuantity`：未裁剪 10,000 股保持原量；`TestExecution_ReduceOrderIsNotTruncatedByOpenSideClip`：卖出 350,050 股（零股）不被裁剪也不整手取整；`TestClipSubmissionConsumesChainClipAndValidates`：执行层只校验不改单、`RawQuantity` 映射到 `clipped_quantity`、科创板 250 股合法放行）。
  - `go test ./internal/repoguard -count=1` → `ok`（守卫 `TestExecutionOrderSubmitConsumesChainClip`：`clipSubmission` 必须读 `Clip.Clipped/Quantity` 并调用 `risk.ValidateOrderQuantity`，不得调用 `risk.NormalizeOrderQuantity`/`risk.LotSize`（禁止执行层最后一跳静默取整），`createOrder` 必须调用 `clipSubmission`，`SubmitOrder` 报送量实参必须是 `submitQuantity`；新增 `TestOrderChainClipFinalizesLotWithBoardRules`：`finalizeClipLot` 必须存在、调用 `NormalizeOrderQuantity`、检查 `IsSell`）。
  - `go build ./...` exit 0；`go vet ./...` exit 0；`gofmt -l .` 空；`python3 tools/check_doc_links.py --include-archive` → 0 坏链。
  - `go test ./cmd/analysis -count=1` 全量仅既有沙箱红 `TestAIProxy_UnresolvableHostFailsOnFirstCallNamingEnv`（403≠503，与本单无关），另有 DB 用例因未设 `TEST_DATABASE_DSN` 按约定跳过（未声称通过）。
  - **提交路径盘点（要求 2）**：全仓非测试 `SubmitOrder` 调用点中，只有 `cmd/analysis/handlers_execution.go` 走 `risk.OrderChain`；其余是模拟/传输/账本路径（`pkg/trading/paper_session.go`、`paper_exec_algo.go`、`live_ledger.go`〔零生产调用点〕、`order_manager.go`、`pkg/brokerhttp`、`pkg/backtest/execution/live_bridge.go`、`cmd/analysis/wiring/live_trader_port.go`），不经过闸门链，无裁剪结论可消费。
  - **真栈复验（2026-12-18，基线 `f4f83c0`，用户本地隔离栈）**：B-2 步骤 3/5 **通过** —— HTTP 201、`clipped_quantity=328718`、`risk_chain.clip.quantity=328700`、`submitted_quantity=328700`、broker `accepted`、`risk_chain.clip.reasons` 含 `board_lot_rounding→328700（原始裁剪量 328718）`。本条据此转 ✅；**不代表 §5.3 步骤 3 通过**（该项因夹具 `market.ohlcv_daily_qfq` 缺 `visible_at` 而 500，修复见 `CORE-STACK-SMOKE-PIT-FIX`，待修复合入后由用户复跑）。
- **⑥ 边界**：`pkg/risk/order_chain.go`（`finalizeClipLot` / `OrderChainRequest.IsSell`）+ `pkg/risk/clipper.go`（`RawQuantity` / `ClipRequest.IsSell`）+ `pkg/risk/order_chain_test.go`、`cmd/analysis/handlers_execution.go`（`clipSubmission` post-clip 校验 + 三量响应/审计）+ 其测试、`internal/repoguard/clip_consume_guard_test.go`、`docs/SPEC.md` 对应节、本文件；复用 `pkg/risk/lot.go` 现有板块规则但**不改其口径**；不碰 contracts / UI / `tellurion-risk` 仓；broker 对整手裁后量的接受度归 `tellurion-broker`。

> ✅ 2026-12-01 `CORE-V2-W5-V36-BREAKER-TAKEOVER` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V36-BREAKER-TAKEOVER)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-FRESHNESS-ASOF` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-FRESHNESS-ASOF)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-GATE-ORDER-PERSISTENCE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-GATE-ORDER-PERSISTENCE)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-TURNOVER-LEDGER` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-TURNOVER-LEDGER)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-TURNOVER-RESTORE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-TURNOVER-RESTORE)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-TURNOVER-FILL-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-TURNOVER-FILL-WIRING)。

> ✅ 2026-12-01 `CORE-STORAGE-DB-TEST-CONN-BUDGET` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-STORAGE-DB-TEST-CONN-BUDGET)。

> ✅ 2026-12-08 `CORE-MARKET-SCHEMA-QUALIFY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-MARKET-SCHEMA-QUALIFY)。

> ✅ 2026-12-01 `CORE-V2-V08-P4-PACK-PROVENANCE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V08-P4-PACK-PROVENANCE)。

> ✅ 2026-12-01 `CORE-E2E-STACK-PRECONDITIONS` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-E2E-STACK-PRECONDITIONS)。

> ✅ 2026-12-01 `CORE-V2-W5-V30-P6-PIT-AUDIT-PROD-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V30-P6-PIT-AUDIT-PROD-WIRING)。

> ✅ 2026-12-01 `CORE-V2-W5-V42-ROUTER-PROD-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W5-V42-ROUTER-PROD-WIRING)。

> ✅ 2026-12-01 `CORE-V2-V17-ARRIVAL-LEDGER-WRITE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V17-ARRIVAL-LEDGER-WRITE)。

> ✅ 2026-12-01 `CORE-NT-SIDECAR-RC9-UPGRADE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-NT-SIDECAR-RC9-UPGRADE)。

> ✅ 2026-12-15 `CORE-NT-K15-RERUN-RC9` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-NT-K15-RERUN-RC9)。

> ✅ 2026-12-15 `CORE-NT-K15-RERUN-RC10` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-NT-K15-RERUN-RC10)。

> ✅ 2026-11-30 `CORE-BACKTEST-ASYNC-WRITETIMEOUT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-BACKTEST-ASYNC-WRITETIMEOUT)。

### CORE-ANALYSISARTIFACT-RETENTION · `internal/analysisartifact` 生产分析产物，是否属本仓 [P2] ⏸ 等 T1（当前未触发）

> **状态（2026-11-12 复核）**：ADR-039 T1 **未触发**，判据「core 报告出口归零」不成立 ——
> `GET /api/backtest/:id/report` 仍由 core 产出（`cmd/analysis/handlers_backtest.go:758`
> 调 `reporting.RenderHTML`），`internal/analysisartifact` 仍在组装并向 analytics 发布产物。
> 本条是**等 T1 的挂起**（不是含糊的「暂缓」）：T1 触发前不施工、不迁组装。

> **合并记录（2026-12-16，主任决定）**：本条**无独立施工**，已并入 **ADR-039 T1 触发跟踪**（不关闭）；退出信号（⑤：ADR-039 T1 触发 = core 报告出口归零、analytics 成为唯一报告产出面）与重开条件原样保留，**不改变 T1 的触发条件**。保留期口径的对应挂点见 [`docs/result-retention.md`](result-retention.md) §9（清理放 core、与 T1 解耦）。

- **① 目标**：记录「core 在生产分析产物」这一上下文渗出的**保留决定与退出条件**，防止它继续无声扩张。
- **② 上下文**：`internal/analysisartifact/builder.go` 从 core 的 run 终态 + `factor_returns` + 因子 z-score 组装 `PortfolioSnapshot`/`FactorExposures`，再发布给 analytics（`publisher.go:198-236`）。DDD 审查 C6 判它是「分析上下文的渗出」；但产物输入全在 core 进程内、analytics 又不回写，迁走会制造跨仓取数。
- **③ 要求**：**本轮不改代码**。保留在 core，条件：① 只组装 core 已持有的 run 终态，不做新计算；② 不新增对外读面（analytics 仍通过现有 artifact 指针消费）；③ 产物形状变更必须同步 analytics 的消费侧（`internal/analysis` 的 reader）。
- **④ 约束与非目标**：不迁 analytics、不新增 `analysis.*` 写者；不据此扩产新产物类型。
- **⑤ 验收**：本条无施工；以 ADR-039 T1 是否触发作为退出信号（2026-11-12 复核：未触发）。
- **⑥ 边界**：产物组装与发布；指标公式归 core `pkg/backtest/metrics`（ADR-039）。
- **重开条件**：**等 T1（当前未触发）** —— ADR-039 T1 触发（core 报告出口归零、analytics 成为唯一报告产出面）⇒ 届时再把组装迁往 analytics 并新立 ADR。

> **重开条件复核（2026-11-30）**：仍不成立 —— T1 的两条判据都还差：`cmd/analysis/handlers_backtest.go:758`
> 仍调 `reporting.RenderHTML`、`:791` 仍调 `CompareReports`（生产调用点未归零）。差的是 analytics 侧报告端点
> 成为唯一产出面。见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。

> **保留期（本单已拍板部分）✅ 2026-12-15**：按已确认口径把 `quant.run_analysis_artifacts`
> 的清理落在 core（365 天、按 `created_at`、**不等 T1**）。到期产物与结果行 / provenance
> 同档同事务删除：**先删到期产物再复核引用**，以打破「产物自身指向 run」的引用死锁；
> 已发布（`run.run_artifacts` 身份指针）/ 被引用 / 未到期的产物不删；引用判据沿用
> `pkg/storage/run_retention.go` 既有口径，**不新造「已发布」定义**（仓内无独立 published
> 标志，唯一发布信号就是 `run.run_artifacts`）。Migration 088 加
> `idx_run_analysis_artifacts_created_at`。判据：`TestRunRetention_AnalysisArtifactTier` /
> `_TxFailureRollsBack` / `_IndexExists`（integration 腿）+
> `TestSelectExpiredArtifacts` / `TestAnalysisArtifactRetentionIndexDDL`（无库腿）。
> 破坏验证两条真做真还原（摘掉保留期判断 ⇒ `TestSelectExpiredArtifacts` 红；摘掉 Migration 088
> 追加 ⇒ 索引判据红），均在与共享树隔离的临时 worktree 完成。口径见
> [`docs/result-retention.md`](result-retention.md) §1 / §6 / §9。commit / PR 见本条回报。

> ✅ 2026-12-13 `CORE-MARKET-INDEX-DAILY-EXCEPTION` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-MARKET-INDEX-DAILY-EXCEPTION)。

### CORE-BROKER-RUNTIME-RECHECK · broker 通道性质只在启动期核对一次 [P1] ⏸

- **① 目标**：运行期对端被替换 / 重启成 mock 时，core 能发现并拒绝下单，而不是沿用启动期那一次核对结论。
- **② 上下文**：`pkg/brokerhttp/trader.go:122` 定义 `verifyPeerChannel`，`:177` 在构造期调一次（读对端 `/version` 的 `channel` 并与 `BROKER_CHANNEL` 比对，不一致 / 不可达 / 无 `channel` 一律拒绝启动），此后整个进程生命周期不再复校；`pkg/brokerhttp/trader_channel_test.go` 只覆盖构造期四条分支。今天把 broker 换成 mock 实例再重启，core 不会知道。
- **③ 要求**：① 在「下单前」或「固定周期」二者中定死一种复核时机并写明理由；② 失败语义与启动期同口径（fail-closed，绝不 fake success）；③ 复核失败要有可观测计数，不能只留一行日志。
- **④ 约束与非目标**：不改启动期核对与 `BROKER_CHANNEL` 契约；不引入服务发现；不做多副本。
- **⑤ 验收**：真进程把对端换成另一 channel 的替身后，下一笔下单被拒且错误码与启动期一致；破坏验证 = 去掉复核 ⇒ 用例红。
- **⑥ 边界**：只改 core 消费面；对端 `/version` 的内容归 `tellurion-broker`。
- **重开条件**：交易面进入「多环境共用一套 core」，或 `X6c` 真钱通道重开（真钱场景下运行期换端不可接受）。

> **重开条件复核（2026-11-30）**：仍不成立 —— `tellurion-broker:docs/TASKS.md` 的 `X6c` 仍 ⏸（外部依赖：
> XTP 全量适配器）；部署仍是单环境单栈（`BROKER_URL` / `BROKER_CHANNEL` 单值）。且 v2 目标 §4/§8 明写
> broker **继续维持 Mock 边界**、完整订单生命周期与 broker 重连**不进入 P0~P2 前置**，不得提前复活。
> 见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。

### CORE-S1-EXIT-EVIDENCE · S1 出口整链验收：无人干预连续 100 次实验 [P1] ⛔ 未达成（100 轮已由 agent run8 达成；断 LLM key：证据层已修 `f9e7f01`，服务层仍 `completed/admitted`；重试口径待裁）

> 档 2（产品设计）· 来源：01-product-design P1-1 · 顺序 2-1 · 依赖：agent 探索循环、data 数据面、risk、orchestration；开工前先证伪 LLM 配额与数据覆盖

- **① 目标**：用可复现证据证明 S1 出口——无人干预连续跑完 100 次实验，产出逐轮终态、失败分类与可追溯 run id。
- **② 上下文**：`ROADMAP.md:18` 明写"今天尚未达成"；core/agent 台账均无整链连续运行记录，现有证据只到单轮与三策略全栈验收（本文件 `CORE-AUDIT-FULLSTACK-2026-11` 施工记录）。瓶颈可能是 LLM 配额、沙箱、数据缺口或稳定性，未验证前不得假设。
- **③ 要求**：① 先做 10 次连续预跑，逐轮记录终态 / 耗时 / 失败原因；任一失败先定位，再决定是否扩到 100；② 用 opt-in 集成用例或脚本驱动，不把 100 轮塞进单测；每轮留 run id、策略、数据集 hash；③ 结果按「completed / invalid / 环境失败」三类出表，环境失败单列、不计入成功率；④ 证据按版本化/CI artifact 口径留存（与档 4 `CORE-TEST-EVIDENCE-VERSIONED` 一致）。
- **④ 约束与非目标**：不用 mock 冒充 LLM 或数据；不把失败轮静默重试到成功；不改 S1 出口定义；不借本条顺手改探索算法。
- **⑤ 验收**：100 次连续运行完成并附三类结果表；成功率与失败原因可复核；至少一条破坏验证（如断掉 LLM key ⇒ 明确环境失败，而非假 `completed`）。
- **⑥ 边界**：验收驱动与证据归 core；agent 探索循环的缺陷在 agent 另立单，不在本条修。
- **前置**：若 10 次预跑暴露阻塞缺陷，本条转 ⛔ 并先修缺陷；环境不满足时如实记"未覆盖 + 原因"，不得改判为通过。
- **状态（2026-12-16 起；取代下方 2026-11-13 裁决）**：**⛔ 阻塞，计入开放项**。前置三项（隔离全栈 / LLM 配额 / 消耗授权）已满足并已实跑——agent 侧 `run8` 达成 100/100 `completed`、`not_s1_exit_evidence=false`；但 S1 出口**未成立**，卡点两条：
  ① **服务层终态口径未裁** —— 断 LLM key 时证据层已落 `failure_class=environment_failed`（agent PR #23 / `f9e7f01`），服务层仍写 `completed` / `admission=passed`，以哪一层作为 ⑤「明确环境失败」的判据尚未裁；
  ② **透明重试代理是否合法未裁** —— 100/100 依赖 QA 宿主侧传输层重试代理（对连接拒绝 / 502 / 503 / 504 自动重试），与本条 ④「不把失败轮静默重试到成功」是否相容待主任裁决。
  明细见下方「执行记录（2026-12-16）」与「🔍 2026-12-16 收口核验」。

> **历史块（下面「状态（2026-11-13 主任裁决）」与「重开条件（主任原话）」两段，已被 2026-12-16 实测取代；原文逐字保留，不作现状读）**
>
- **状态（2026-11-13 主任裁决）**：**⏸ 挂起**。本条的前提在现状下不成立，且不得为关账
  借用/消耗正在运行的 `tellurion-next` 栈（那是唯一活跃全栈，且 LLM 凭证只注入其容器内）。
  证据：① 可用的**隔离**全栈不存在（本地 8085/8765/8086 未起，`docker ps` 无隔离实例；
  `tellurion-next` 禁碰）；② 100 次真实实验需要 LLM 配额，本单④ 明确「不用 mock 冒充
  LLM」，无配额即无法产生合法证据；③ 无授权消耗。三项都不是 core 代码缺陷，
  因此不转 ⛔（没有待修的阻塞缺陷），保持 ⏸、不计入开放项。
- **重开条件（主任原话）**：用户提供**可用的隔离全栈**（含 **LLM 配额**）并**授权消耗**；
  满足后另立施工单，先 10 次预跑再决定是否扩到 100，按 ③ 的三类结果表留证。

> **重开条件复核（2026-11-30）**：仍不成立 —— 今天唯一活跃全栈是共享的 `tellurion-next`（另一路会话在用），
> `docker exec tellurion-next-ai-service-1 env` 实测 `AI_API_KEY` / `AI_MODEL` **只注入该容器**；无第二套
> 隔离全栈、无消耗授权。三项前置（隔离全栈 / LLM 配额 / 授权）**缺一不可**。
> 见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。
>
> **2026-12-16 主任指示**：继续保持暂停、不执行；等明确通知再开（隔离全栈 + LLM 配额 + 消耗授权缺一不可）。
> **（该口径已被同日「执行记录」取代：用户提供 `~/qa-llm.env` 并授权消耗，前置满足后已实跑，本条状态转 ⛔。）**
>
> **QA 前置复核（2026-12-16，只读）**：QA 隔离全栈存在（`qa` namespace 13 pod Running），但 QA `ai-service`
> 无任何 LLM 凭证/模型配置（env 仅 `CORE_SERVICE_URL` / `CORE_SERVICE_TOKEN` / DB / JWT，无 `AI_API_KEY` /
> `AI_MODEL`，无挂载 volume、唯一 secret `qa-app-secrets` 无 LLM 键）⇒ 前置「LLM 配额」仍不成立、亦无消耗授权 ⇒
> **未执行任何轮次**（不借用共享 `tellurion-next`、不伪造 dry-run 为证据）。证据：QA 宿主
> `~/qa-evidence/2026-12-16/07-agent-s1-exit-evidence-precheck.log`。保持 ⏸。
> **（该结论已被同日「执行记录」取代：前置补齐后实跑，状态 ⏸ → ⛔。）**
>
> **执行记录（2026-12-16，QA 隔离栈实测；用户提供 `~/qa-llm.env` 并授权消耗 ⇒ 前置满足）**：
> 接线 = QA 隔离全栈（独立 `env_s1_evidence` 库经 `qa-ops create_env` 每次重建、结束 `destroy_env`）+
> 独立 `ai-service`（`tellurion-agent@703520e`，127.0.0.1:18086）+ 真实 LLM
> （`deepseek-v4.1-flash-1214`，`~/qa-llm.env` 的 `AI_API_URL` 只到 base，运行时补全 `/chat/completions` 后 200；
> 预算 10 USD）+ 数据集清单 `dataset-qa-2025-8sym.json`（2025 全年 8 只，1944 行，
> `sha256:78d64152…`）。驱动 = `tools/s1evidence@703520e`。
> - **10 轮预跑**：10/10 `completed`（avg 10.6s/轮），LLM intent+causal 均 `ok`（20 calls / USD 0.010741），
>   产物 `~/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/pre-run-10-tpe/`。
> - **100 轮证据轮（全部 `not_s1_exit_evidence=true`）**：
>   ① 首次因 ai-service per-IP 限流连续请求不复位（默认 100/min）4 轮后 429 中止（隔离实例改
>   `RATE_LIMIT_PER_MINUTE=100000` 重试）；② max_tries=1：**99 成功 / 1 失败**——round 80 LLM 抽取产出
>   `direction="positive"` 被 `yaml.ResolveExpression` 拒绝（只认 long/short/close/hold）；③ max_tries=2：
>   **98 成功 / 2 环境失败**——round 49/50 全部 attempt 报 `Post core /api/backtest: connection refused`
>   （同窗 QA analysis-service pod 被重新部署），驱动误归 `committee_rejected`；DB：200 experiments
>   （192 completed / 8 failed），LLM 298 calls / 152,938+194,451 tokens / USD 0.1396；④ 再次尝试：39 成功 /
>   3 环境失败（data-service 滚动致日历读 503）/ 58 未执行（`-max-consecutive-failures=3` 提前停）。整个会话
>   QA namespace 被 ArgoCD 连续滚动（ai-service/data-service/risk/strategy/broker/analytics/orchestration
>   先后换 ReplicaSet），未取得稳定 100 轮窗口。
> - **破坏验证**：A 断 LLM key（`AI_API_KEY` 改成无效值）→ run 仍 terminal `completed`/`admission=passed`，
>   但库内 `degraded.intent`/`causal` 均 `failed`（HTTP 401）落库可见，驱动记 success —— 与验收示例
>   「断 LLM key ⇒ 明确环境失败，而非假 completed」不一致（agent 降级继续的设计 + 证据驱动未把
>   LLM degraded=failed 归环境失败）；B 无效 bearer token → 明确 `failure_class=auth_rejected`、
>   `not_s1_exit_evidence=true`，无假 completed。
> - **结论**：S1 出口证据**未成立**（无一次 100/100；不静默重试、不 mock、不借用共享 `tellurion-next`）。
>   阻塞项：① QA namespace 需稳定窗口；② 以下 agent 侧发现待另立单：yaml 方向参数归一化、证据驱动把
>   attempt 基础设施错误与 LLM degraded 归环境失败、per-IP 限流连续请求复位。完整证据（各次 manifest/
>   report/DB 审计/破坏验证）QA 宿主 `~/qa-evidence/2026-12-16/08-agent-s1-exit-evidence/08-agent-s1-exit-evidence.log`。
>   **重开条件更新**：前置已满足；待 QA 稳定窗口可直接复跑 100 轮（先改 agent 侧三项缺陷可显著提高一次通过率）。
>
> **🔍 2026-12-16 收口核验（docs-governance，只改文档；状态维持 ⛔，不改验收条件）**：本条上文「无一次 100/100」
> 已被后续事实超出 —— agent 仓 `AGENT-S1-1A-EVIDENCE-PIPELINE` 在同一 QA 会话的 `run8`（`generated_at=2026-12-16T00:05:43Z`，
> 晚于上文 00:35 CET 的回写）达成 **100/100 completed、`not_s1_exit_evidence=false`**，四件套已入仓
> `tellurion-agent:reports/s1/1a/live-2026-12-16/{pre-run-10-tpe,evidence-100-tpe}/`（本机核：`evidence.jsonl`
> 100 行、100 个互异 `run_id`、`counts` 自洽、`synthetic=false`）。**但 S1 出口仍不成立**，卡点已换：
> ① **破坏验证腿未过** —— 断 LLM key 时 agent 按设计降级继续，终端仍 `completed`/`admission=passed`，
> 与 ⑤「断掉 LLM key ⇒ 明确环境失败，而非假 completed」不符（agent 侧已登记为待另立单第 ④ 项）；
> ② **静默重试口径存张力** —— agent 收口记录自述 100/100 依赖 QA 宿主侧「透明传输层重试代理」
> （对连接拒绝 / 502 / 503 / 504 重试），而本条 ④ 明写「不把失败轮静默重试到成功」，是否算合法环境隔离需主任裁决；
> ③ 三类结果表本身已具备（表 A 100 / 表 B 0 / 表 C 0），该项不再是缺口。故保持 ⛔。

> **🔍 2026-12-16 精确状态订正（docs-governance，只改文档；状态维持 ⛔、不标 ✅）**：上文「断 LLM key ⇒ 终端仍假
> `completed`」需按层拆开读，两层结论不同：
> ① **agent 证据层已修** —— `tellurion-agent` PR #23 / merge `f9e7f01` 后，断凭证轮次在**证据驱动**层落
> `failure_class=environment_failed`，不再把 LLM degraded=failed 记成 success；
> ② **服务层仍未过** —— `ai-service` 的 run 终态仍写 `completed` / `admission=passed`（agent 按设计降级继续）。
> 因此：**S1 出口的签收判据若落在服务层（run 终态 / admission）仍未通过**；只有把判据落在证据层才成立。
> 本条**不因 ①**改状态、不标 ✅ —— ⑤ 的验收示例以服务层终态为判据，判据口径本身要改须主任裁决。
> 重试口径（上文 ②）仍是独立待裁项。本次台账订正落地 **PR #54 / merge `2f8f26b`**（docs-only）。

> `CORE-STOCKSTATE-DISPOSITION` 已按主任裁决 **B 退役**（2026-11-13），原文与施工记录见 [归档 §二十七](archive/tasks-archive-2026-11.md)。

#### 2026-11-13 五角审查 · 档 3（实现）

> 来源：`tellurion-docs:docs/reviews/2026-11-13/02-implementation.md`。以下均为只读静态审查确认的实测项；`stockstate` 的去留已由档 2 裁决为退役（2026-11-13），本档只补护栏与分叉收敛。

> 本轮（2026-11-13）档 3 已完成 4 条（`CORE-REPOGUARD-HANDLER-WIRED` / `CORE-DATA-URL-SINGLE-DEFAULT` / `CORE-API-V1-INDEX` / `CORE-BACKTEST-REQUEST-UNION`），原文与施工记录已逐字移入 [归档 §二十六](archive/tasks-archive-2026-11.md)。

### CORE-V2-P1D-FREEZE-V1 · P1d 冻结一个静态确定性 champion 与对照口径 [P2] ⏸

> 档 5（v2 门禁）· 来源：v2 目标 §6 P1d / §5.3 · 依赖：P1b、P1c 通过 + `tellurion-strategy:STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`（身份来源，先立）

- **① 目标**：冻结 **1 个**静态、确定性 champion（V1）及其身份与对照口径，作为后续唯一默认基线。
- **② 上下文**：全仓 grep `champion|freeze|V1` 无业务落点；P1d 要求前序 P1b（`hypothesis_source` + 完整验证）与 P1c（相关性 / 退市）先过；strategy 侧身份落在 `STRATEGY-V2-P1D-EVIDENCE-REGISTRATION`（精验凭证）与 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`（不可变身份）两单。
- **③ 要求**：① 选定 champion 并固定参数与 seed；② 记录身份四元组（strategy ref + 版本 hash + `run_spec_hash` + 数据集身份）与对照口径（成本、滑点、区间）；③ 复用 P1a② 用例提供「同身份重跑即同结果」引证。
- **④ 约束与非目标**：**不要求凑参数包数量、不建参数高原库**（目标 §5.3）；不做选包 / 保持 / 防抖（那是 V2）。
- **⑤ 验收**（可机械执行）：① `docs/v1-champion.md` 冻结节落库，字段固定为「strategy ref + 版本 hash + `run_spec_hash` + `dataset_snapshot_hash`（含 `data_version`）+ seed + 对照口径（成本 / 滑点 / 区间）+ 冻结节 hash」；② `go test ./cmd/analysis/... -run TestV1ChampionIdentityStable -count=1` PASS（重复计算身份 hash 恒等；任一字段改动 ⇒ hash 变）；③ `V2_REPLAY_IT=1` 的 P1a② 用例以该身份跑通（同身份 ⇒ 同结果）；④ 破坏验证：把封存身份里的 seed 改 1 ⇒ 身份 hash 变、用例 ② 红；⑤ 改 champion 必须新立单（本单完成后关闭，不得原地改身份）。
- **⑥ 边界**：身份与对照口径在 core；资产登记归 `tellurion-strategy`。
- **重开条件**：P1b 与 P1c 通过，且 `STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` 与 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` 均落地。

> **重开条件复核（2026-11-30，2026-12-16 按事实更新）**：仍不成立 —— P1c 已过（退市腿 ✅ `b20bade`，相关性已裁归 analytics ODR-075 D3）；
> strategy 两条身份单（`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` / `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`）
> 已 ✅ 2026-12-15，不再是阻塞项；**唯一剩余 = P1b 未过**：`tellurion-agent:docs/TASKS.md` 的
> `AGENT-S2-HYPOTHESIS-SOURCE` 仍 ⏸（等 S1 出口）。差 P1b。
> 见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。
>
> **2026-11-30 追加（ODR-076 D2）**：本单拆两段 —— **机制半边已落**
> `CORE-V2-P1D-A-CHAMPION-IDENTITY`（✅ 同日），剩余工作量收窄为「填值 + 引证」；
> **本单本身仍 ⏸，不出 ✅**。

> ✅ 2026-11-30 `CORE-V2-P1D-A-CHAMPION-IDENTITY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1D-A-CHAMPION-IDENTITY)。

### CORE-V2-P2A-MONITOR-WIRING · P2a regime + drift 接入主流程 [P2] ⏸

> 档 5（v2 门禁）· 来源：v2 目标 §6 P2a · 依赖：P1d

- **① 目标**：让 regime 判定与指标漂移检测进入主流程，能回答「策略是否退化、何时该停」，支撑原 S4 两问。
- **② 上下文（实测）**：`pkg/strategy/monitor/monitor.go:180-236` 的 `StrategyMonitor` 与 `DriftDetector` 存在但**零生产调用**（仅测试引用）；analytics 侧指标漂移只有 golden 对拍，真实 run artifact 腿 ⏸（`tellurion-analytics` 归档条目重开条件）。
- **③ 要求**：① 定死调用点（run 收尾 / 周报）与失败降级口径；② 输出可见的健康度与漂移结论；③ 刷新 / 计算失败不得静默。
- **④ 约束与非目标**：只做监控即可停在本门；**不预埋** Block Bootstrap 与 HMM 基线（仅启动动态路由时，见 analytics 单）。
- **⑤ 验收**（可机械执行）：① `go test ./cmd/analysis -run 'TestP2A_MonitorWired|TestP2A_MonitorFailureVisible' -count=1` PASS；② 一次 run 收尾后读面（run 详情）出现 `regime` 与 `drift` 两类结论字段，字段非空且带计算时间；③ 失败腿：让监控计算返回错误 ⇒ 读面出现显式 `monitor_unavailable` 告警（**不得**静默返回旧值或空对象）；④ 破坏验证：删除调用点 ⇒ 用例 ① 红。`monitor_unavailable` 不算通过（属未覆盖，必须显式告警）。
- **⑥ 边界**：监控装配与读面在 core；压力检验归 `tellurion-analytics`；调度归 `tellurion-orchestration`。
- **重开条件**：P1d 冻结 V1 之后。

> **重开条件复核（2026-11-30）**：仍不成立 —— P1d 未开工（其重开条件「P1b 通过 + strategy 两单落地」未满足，
> 见 `CORE-V2-P1D-FREEZE-V1` 的复核块）。见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。
>
> **2026-11-30 追加（ODR-076 D3）**：本单拆两段 —— **接线骨架已落**
> `CORE-V2-P2A-A-MONITOR-SKELETON`（✅ 同日：drift 实现 + run 收尾汇总 + `/monitor` 读面），
> 剩余只有「基线对照 / 周报口径」；**本单本身仍 ⏸，不出 ✅**。
>
> **2026-12-15 追加**：b 段（基线缺失三态 + 周报口径）已落
> `CORE-V2-P2A-B-MONITOR-BASELINE`（✅ 同日）—— 没有 champion 基线时读面显式
> `unavailable` / `baseline_missing`，不用滚动历史窗伪造。真实基线值与对照结论
> 仍等 P1d 冻结填值，**父单仍 ⏸**。

> ✅ 2026-11-30 `CORE-V2-P2A-A-MONITOR-SKELETON` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P2A-A-MONITOR-SKELETON)。

> ✅ 2026-12-15 `CORE-V2-P2A-B-MONITOR-BASELINE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P2A-B-MONITOR-BASELINE)。

### CORE-E2E-QA-EXEC-01 · V3 E2E 迁移到 QA 环境落地执行（池 A Docker 隔离栈 + 池 B K3s qa-e2e） [P1] 🔶 2026-12-31 立单；Round A 已执行，准入清理已落 v1.3.1 PR（待审），Round B/Full 待主任确认

> 档 V3.0 综合测试（QA 执行） · 来源：用户 2026-12-31 裁决（所有 E2E 在 QA 执行）与 `docs/test-plans/v3-e2e.md` §14 · 建议顺序：第 1 步清理授权与池 A 建栈 → G0 preroll → Round A（A1/A2）→ Round B / Full；池 B 与 C-DBNAME 并行推进 · 跨仓依赖：tellurion-devkit（fixture-loader/db-observer/persona-token/e2e-runner/qa-ops）、tellurion（homelab-terraform 与 k8s-gitops 的 `qa-e2e` namespace 与镜像 PR）

- **① 目标**：把 `docs/test-plans/v3-e2e.md`（`v1.2`）+ `docs/test-plans/v3-e2e.yaml`（86 条）的全部执行放到 QA 宿主（`ruoxi@192.168.0.102`）隔离执行池中完成，产出带完整证据三件套与独立 verifier 判读的五态分项报告（不放宽 oracle、不把未跑/skip/blocked 冒充 pass）。
- **② 上下文**：依据冻结契约 `tellurion-docs:docs/design/v3-0-target-design-whitepaper.md`（最高产品基准）与 `tellurion-docs:docs/adr/adr-054-qa-cluster-gitops-and-agent-ops.md`（QA GitOps / `qa-ops` 网关边界），以及 `docs/test-plans/v3-e2e.md` §4、§5–§9、§11、§14 和 `docs/STACK-TEST-PREREQ.md` §2/§4.1/§4.7/§4.8。基线：core `origin/main=3eb7f5b`（PR #73，含 `v1.2` 计划），devkit `origin/main=d573003`（PR #7 已交付 fixture-loader/db-observer/persona-token）。2026-12-18 的 A1（10 pass/0 fail/1 blocked）/A2（7 pass/0 fail/7 blocked）是 `core@abd43ab` 与旧 devkit 下的历史快照，其 blocked 理由部分已过时（`docs/test-plans/v3-e2e.md` §14.5）。2026-12-31 只读实测 QA 现状：(1) 旧测试栈 `tellurion-qa-435422e` 10 容器 healthy 在跑，占 `127.0.0.1:15432` 与 `8085`–`8092` 端口，独占卷 `tellurion-qa-435422e_next-pgdata`、`tellurion-qa-435422e_strategy-artifacts`；(2) K3s 无 `qa-e2e` namespace，且集群 `CreateNamespace=false`；`qa` 由 ArgoCD `qa-apps`（`prune+selfHeal`）托管、`postgres-0` 单实例；(3) `observability` 观测栈（含 Grafana/Prometheus/Loki/Tempo）已健康运行 16 天，`v3-probe` CronJob 每 10 分钟在跑（有 Completed 也有历史 Error）；(4) `qa-ops` 二进制在 `127.0.0.1:8199` 健康（`qa` 库 `ops.audit` 中 `create_env`/`destroy_env` 各 ok 10 次、`silence_alert` 0 次），但由 2026-12-15 nohup 启动，无 systemd 单元、`Linger=no`，且 `QA_OPS_ALERTMANAGER_URL` 与 `QA_OPS_LOKI_URL` 未设置；(5) QA 宿主 PATH 有 `jq 1.7`/`python3`/`curl`/`git`/`docker`，**无 `go` 二进制**，Docker 本地有 `golang:1.26.12-alpine`/`1.26.11-alpine` 镜像，而 core `go.mod` 要求 `go 1.26.12`。
- **③ 要求**：
  - 前置清理与环境准备（**须先获用户确认第 1 步授权后执行**）：备份并清理 `tellurion-qa-435422e` 的 10 个容器、网络及上述两个具名卷（**保留 `/home/ruoxi/qa-rounda-1218` 源码与证据目录**）；在 QA 用户目录安装/部署 Go `1.26.12`（无需 sudo）并配置独立 `GOCACHE`/`GOPATH`；建立 `${WORKSPACE}` 同级根目录（`${WORKSPACE}/tellurion` 为被测 checkout），按 core `go.mod` pin 挂载/检出 runner 所需兄弟仓（含 `contracts`/`kit`/`ui`/`agent`/`devkit` 等，见 §14.7），不在工作区留 `go.work*`。
  - 池 A 建栈与自证：Compose 项目名 `tellurion-next`，PG 映射 `127.0.0.1:15432`（严禁宿主 5432 与项目名 `tellurion`），用**仓库外** Compose override 注入业务库名 `tellurion_e2e_<runid>`（不改 `isolated-test.override.yml` 文件本体），确认 core `/healthz.commit == BUILD_COMMIT`、`docker inspect` 镜像 ID 落档、`/readyz` 就绪、迁移计数 159、至少跑通一次 `fixture-loader` apply→`db-observer`→`cleanup` 闭环；外部 override 与 `BUILD_COMMIT` 记录进 run manifest。
  - 池 B（K3s `qa-e2e`）：经 `homelab-terraform` PR 创建 `qa-e2e` namespace（**禁止 `kubectl create namespace`**、禁止直推 `main`、禁止 `replace` 绕过），`k8s-gitops` 声明经 PR 合并由 ArgoCD 同步，镜像一律使用 `127.0.0.1:5000/...`，资源配额与 `maxSurge=0` 与集群约束对齐；在 Terraform PR 合并且 namespace 实测就绪前，池 B 相关目标如实记未就绪。
  - 按 `docs/test-plans/v3-e2e.md` §6、§8、§9、§14 分轮执行 G0 preroll（移出正式用例窗口计时）、Round A（25 条；若按 §6.1 拆 A1 环境/鉴权/订单链与 A2 orchestration/UI/主链两个 2h 子窗口，须在执行方案中预先固定 A1/A2 精确 ID 清单并随报告留档，不得事后调整分档凑预算）、Round B、Full 及 P0 负控（8 条 `bound` 在独立 `git worktree` 改坏→红→逐路径还原并 `hash-object` 核对→绿；78 条 `gap` 如实标负控未完成）。
- **④ 约束与非目标**：不改 `docs/test-plans/v3-e2e.yaml`、不改 `docs/test-plans/v3.yaml`（sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`）、不改本计划 oracle 与 `pass_when/fail_when/inconclusive_when`、不改业务代码（判据与实现不同 commit）。不动 K3s `qa` 业务 Pod、`postgres-0`、ArgoCD、`qa-registry`、`observability` 观测栈与 `v3-probe` CronJob。严禁用 PgBouncer 别名或 DSN 解析差异绕过 devkit `isolateddb`（§14.3），严禁另建非服务所用的 `tellurion` 库充当被测库。16 条 `availability: blocked` 在 YAML 正式解锁前 `status` 恒为 `blocked`（手动跑通只记 `reopen_evidence`）；skip 与零用例严格区分 `skipped` 与 `fail`，`TE-J2-04` 已知缺陷未修按 `fail`（`ci=diagnostic` 不作 gate 阻断）记。token/kubeconfig/`jwt_secret`/Secret 值/tfstate 不进会话与证据。本单当前非挂起（`⬜`），执行产出的未闭环 `inconclusive` 必须如实列出（§8 出口 6：存在未登记 `inconclusive` 本轮不出结论）。非目标：不在本单修被测业务缺陷，不替用户拍板扩 `isolateddb` 白名单。
- **⑤ 验收**：以下证据全部落 QA 本地仓外证据目录并同步归档（每个文件带 sha256， manifest 记录命令与真实退出码）：
  1. 计划未漂移证明：`git diff` 仅含本单授权的计划/台账修订（第 0 步 PR 仅 `docs/TASKS.md` 与 `docs/test-plans/v3-e2e.md`），`v3.yaml` sha256 实测仍等于 `6a20dbd7…5471`，`python tools/check_doc_links.py --include-archive`、`python tools/check_deploy_consistency.py`、`python tools/check_repo_autonomy.py`、`go test ./internal/repoguard/... -count=1` 全绿；
  2. 池 A 自证报告：Compose 配置合并渲染结果（证明无文件被篡改、库名为 `tellurion_e2e_*`、端口为 `15432`）、`docker inspect` 镜像与容器健康状态、`/healthz`（`commit` 匹配）与 `/readyz` 响应、迁移计数 159 输出、`fixture-loader` apply/cleanup 与 `db-observer` JSON 输出；
  3. 逐轮测试报告与独立 verifier 签发件：G0 preroll 报告、A1/A2/Round B/Full 各轮五态分项计数（`pass`/`fail`/`blocked`/`skipped`/`inconclusive`，`ci=gate` 与 `ci=diagnostic` 分列、`layer` 白/灰/黑与 `execution_form` 分列、三态与五态分列）、P0 负控逐条结果（8 bound 独立 worktree 红→绿证据，78 gap 清单）；所有 `fail` 按 §9.8/§12.3 给出预期 vs 实际、复现命令、commit 与回仓工单号，`blocked`/`skipped`/`inconclusive` 均带 reason 与重开条件/owner；池 B 部分若未完成须明确标「未就绪/未执行」，不得写成通过。
- **⑥ 边界**：本单负责 QA 执行环境建设、用例执行、证据归档与缺陷/缺口回仓登记。被测业务代码缺陷修复在各归属仓（core 按 §9.8/§12.3 另立缺陷单）独立 commit；库名/容器名硬编码冲突与计划参数化修订归 `CORE-E2E-DBNAME-01`；devkit 工具代码改动归 tellurion-devkit 仓（遵守该仓「默认只本地提交、是否 push 由人决定」规则）；`qa-e2e` namespace 与 K3s 部署清单改动在 homelab-terraform / k8s-gitops 仓各自走 PR 与台账，本单只登记跨仓依赖指针。

- **施工记录（2026-12-31，Round B 准入清理 / 计划 v1.3.1）**：
    - **已完成**：① `TE-J8-01` 在池 A 正式补跑 pass，`CORE-E2E-DBNAME-01` 闭环归档；② `TE-J6-03` 测试侧 runner 修订（CST 已收盘工作日锚点 + 唯一 `client_order_id` + `participation_cap=0.005` 前置与 rollback）在池 A 连续 3 次 pass，副作用（审计表 `stored_value` null→`0.1`）已披露；③ `TE-J2-01` runner 补 `E2E_USER_TOKEN` 与 `binding.status=='bound'` 分支断言，池 A 实证干净坐标两连同值 exit=0、原坐标确定性 409；④ 逐条实测核查 16 条 `availability: blocked`，按统一 C1/C2/C3 标准解锁 5 条（`TE-J4-03`、`TE-J7-03`、`TE-J7-04`、`TE-J11-02`、`TE-X5-02`，均 `round-b`，其中 `TE-J11-02` 为本轮唯一新增 `ready` gate），保留 11 条并修正 5 条过时 `blocked_reason`；⑤ 计划升 v1.3.1（ready 75 / blocked 11；`round-b` ready 46 / blocked 4；oracle/pass/fail/inconclusive/negative_control 零改动），详见 `docs/test-plans/v3-e2e.md` §14.10。
    - **新立缺陷单**：`CORE-REFRUN-INPUT-DRIFT-01`（P1，TE-J2-01 同五身份重算 metrics 漂移撞 409）、`CORE-API-UNKNOWN-FIELD-01`（P1，补登记 `TE-J2-04` 并关联解锁的 `TE-J4-03` 未知字段返回 200）。
    - **待主任裁决（未裁决前不合并 v1.3.1 PR、不启动 Round B / Full）**：
        1. 是否评审合并 v1.3.1 正式计划修订 PR；
        2. `TE-J2-01` 因 `CORE-REFRUN-INPUT-DRIFT-01` 在池 A 当前业务库保留 09:26 参考行时必撞 409（gate 预期 `fail`）：是**先修 `CORE-REFRUN-INPUT-DRIFT-01` 再跑 Round B**，还是授权在干净隔离业务库执行 / 接受该预期 `fail` 开跑；
        3. `TE-J11-02` 解锁依据是其 oracle 本身未要求 HTTP（服务层 19 个测试全 pass 覆盖全部 oracle 子句），若主任坚持要求 HTTP two-reviewer 覆盖才准入 gate，可在合并前将其退回 `blocked`。
    - **环境诚实披露**：准入实测中清理 `tellurion-analytics/reports` 临时输出时误用 `rm -rf` 删到该仓 tracked 报告文件（80 个），已当场从 HEAD 逐路径全部恢复并复验 `ws/` 下 13 仓 `git status --porcelain` 全空（`dirty=0`）；后续脚本禁止对仓内目录做递归删除。


- **施工记录（2027-01-01，PR #78 合入、DRIFT-01 修复与验收、Round B 启动前置清零）**：
    - **主任裁决与落地**：PR #78（v1.3.1 准入清理）已合入 `main`（merge `f26f763bdc3187882c2e3d0651b4829a488dce6d`，CI 6 项检查全 `SUCCESS`）；主任选择方案 (a) 先修 `CORE-REFRUN-INPUT-DRIFT-01` 再跑 Round B。`TE-J11-02` 未改挂 `ready`（随 PR #78 原样合入；负控仍 `gap` 不冒充 bound）。
    - **根因修复**：`CORE-REFRUN-INPUT-DRIFT-01` 由 PR #79 合入 `main`（merge `49c6c25ac4087e3d258e6fadf0120630e3ad0ea5`，CI `Build & Test` / `Docker image build` / `NT sidecar tests` / `Dual-run alignment gate` / `Doc link check` / `agent-compat (core→agent 编译护栏)` 6 项全 `SUCCESS`）；PR #79 仅给 `momentum`/`value`/`quality`/`value_screen`/`multi_factor`/`volume_price_trend`/`volatility_breakout`/`example` 等策略 TopN/打分排序补 `(score desc, symbol asc)` tie-break、更新 `docs/SPEC.md` 排序口径、新增 `topn_tie_break_test.go` 与 `reference_run_determinism_test.go` 及本台账，未动 `E-V31-3`、五身份派生、oracle 与 v1.3.1 正式 runner（`git diff f26f763 49c6c25 -- docs/test-plans/` 为空）。
    - **⑤① 反证破坏验证（旧实现变红、修复后变绿）**：在隔离临时 worktree 的 PR #79 前旧代码 `f26f763` 上只放入两个新增测试文件：`go test -run <新用例> ./pkg/strategy/plugins/` rc=1（`TestTopNRankingTieBreakBySymbolAsc` 及 9 个策略子测试全 `--- FAIL`）、`./cmd/analysis/wiring/`（`TestReferenceRunTieMomentumSameInputIdempotent` / `TestReferenceRunTieMomentumChangedInputsBoundaries`）rc=1（对应用例 `--- FAIL`）；在同一临时 worktree 只叠上 `49c6c25` 的 7 个插件源文件后重跑 `./pkg/strategy/plugins/` 同批用例 rc=0 全 PASS（0 FAIL），临时 worktree 逐文件显式还原至 `git status --porcelain` 为空后移除。证据 QA `~/qa-e2e-poolA/evidence/drift01-break-verif-20261231T185345Z/`（`break_verification.json` + `old_plugins.log` / `old_wiring.log` / `new_plugins.log`）。
    - **池 A 重建与真库腿验收**：`core` 已部署 `49c6c25ac4087e3d258e6fadf0120630e3ad0ea5`（镜像 `pool-a/tellurion-core:49c6c25ac408`，业务库 `tellurion_e2e_38a7ed8b`、10 容器基线 healthy、不启动 `orchestration-worker` profile 的 `worker`，与 `pool_a_rebuild_new_sha.sh` 基线一致）。临时 `_test` 库真库腿：`go test -list 'TestReferenceRun.*TieMomentum' ./cmd/analysis/wiring` 核实真实用例名后，在一次性库 `tellurion_test_drift01dbleg`（`applymigrations` rc=0、不设 `SKIP_DB_TESTS`）跑 3 个真实用例全 `--- PASS`（含 `TestReferenceRunDB_TieMomentumReplayIdempotent`），测试后该库 `reference_runs=0` 行、用完删库、`tellurion_test_%` 剩余 0、业务库未触碰。证据 QA `~/qa-e2e-poolA/evidence/drift01-db-leg-20261231T184921Z/`。
    - **池 A ⑤③ 未修改原 runner 验收（干净隔离库 `env: isolated-stack`）**：新建空隔离库 `tellurion_test_drift01acc`（灌业务库 `pg_dump --schema-only` 纯结构零业务行 + `core_schema_migrations` 159 行 + `deploy/seed/isolated-smoke.sql`），临时把 `analysis-service` 与 `data-service` 同时指向该库并确认两者 healthy；用**未修改原 runner**（sha256 `8a7bc2b3fbf2d1c9bda4eece696717bd1925b8807d8ff7d58adc9b33bab1c598`）连续跑 **3 次全部 `exit=0` / `http_code=200`**：`run_id` 均为 `e9e939193db969e4fd94bb6c95116a24d4636cfcc942d7646bee0dd778ff2d97`（同一原坐标，未改声明 `definition_hash`，`request.json` 不含 `definition_hash`）、`detail.json` 的 `binding.status=unbound`、隔离库 `quant.reference_runs` 恒为 **1 行**（幂等回放无 409）、`total_return=0.008266861660000286`（业务库修复前旧行值为 `0.008278861780000268`）、三次 `metrics_json` 规范化 sha256 均为 `1f6011147cfdfdcaf7257b0fdae9f4396599fe913bc8f32f3b1bb7a2ca735ac8`、三次 `post5` sha256 均为 `e53a9c6c31a5ede9b285735cb99dcb976fae5b7ea78ef7886056de054a425f32`。业务库 `quant.reference_runs` **62 行、整表哈希 `015d79b8bce0cd1a03f87016d4d8aacb6dcb2914e354f75c5a29ed7be3677cb2` 前后完全不变**（未手删/未改任何历史参考行，`E-V31-3` 未触碰）。跑完 `analysis-service`、`data-service` 均复原回 `tellurion_e2e_38a7ed8b` 并健康、临时库删除（剩余 `_test` 库 0 个）、10 容器全部 `healthy`、13 仓 `porcelain` 全干净。证据 QA `~/qa-e2e-poolA/evidence/drift01-accept-v2-20261231T184455Z/`（独立裁定 `acceptance-verdict.json` `acceptance_pass=true`；原始 `acceptance.json` 原样保留未改，其中 `idempotent_replay_no_409_ok` 因脚本表达式笔误落成字符串而非布尔值的事实已在 `acceptance-verdict.json` 的 `note_on_source_script_boolean_field` 说明）。`CORE-REFRUN-INPUT-DRIFT-01` 闭环移入归档。
    - **如实说明「业务库原坐标 409 与隔离库验收 pass 并存」**：`run_id` 由身份输入内容寻址（不含代码修复哈希），业务库保留的 `e9e93919…` 行是修复前非确定性 bug 于 09:26 写入的错误 metrics 历史行；修复后同一输入算出的 `run_id` 仍是 `e9e93919…` 但 `metrics_json` 已与该脏行不同，故在业务库不删该行直接重跑会被 `E-V31-3` 正确判 409（拒绝覆盖历史行）。按纪律保留业务库历史行不删；`TE-J2-01` 属 `phase: round-a` 不在 Round B 50 条清单内；若未来需在池 A 业务库原坐标复跑 `TE-J2-01` 至 exit=0，须由主任显式裁决是否做受控清理。
    - **新发现拆出立单跟踪**：`locked_params.fill_timing` 锁校验假通过（锁闸验 `next_open`、事件内核实际 `same_close`）及 `slippage_rate`/`commission_rate` 待核查项另立 `CORE-LOCKED-FILLTIMING-01`（`[P2] ⬜`），不混入 `DRIFT-01` 范围。
    - **Round B 执行口径（本 PR 合入后执行）**：池 A 部署合并后的最新 `origin/main` → G0 预检（`G0-S3-STATICCHECK-EXTRA` 按 v1.3.1 为 `observation_only` 单列观察项、不计入 G0 门禁，其存量发现如实披露不隐藏；`v3.yaml` G0 5 条 + preflight 与 G0 附加 gate 项须全 pass）→ Round B（50 条 = 46 `ready` + 4 `blocked` 记 `inconclusive` 并带 `reason`/`owner`；P0 bound 负控 4 gate 条 + 1 P1 diagnostic `TE-X6-02` 在独立 worktree 实测 `pre pass → mutated red → restore pass`；独立 verifier rerun 复核；新 `fail` 与 `inconclusive` 原因回仓立单）→ **Full 不执行**（本轮授权范围为 Round B，Full 不在授权范围内，报告如实标「未执行」不冒充通过）。`CORE-API-UNKNOWN-FIELD-01`（`TE-J2-04` 与 `TE-J4-03`，均 `ci: diagnostic`）按该单 ④ 不阻塞 Round B 执行，预期 `fail`（diagnostic，`gate_pass=None`）如实登记不改写成 `pass`。

2027-01-01 Round B 施工记录（池 A 正式执行已完成，Round B 门禁未通过、Full 未执行，本单保持 🔶）：

- **证据坐标与指纹**：Round B 证据目录 `/home/ruoxi/qa-e2e-poolA/evidence/round-b-20261231T200410Z`（G0 目录 `/home/ruoxi/qa-e2e-poolA/evidence/g0-20261231T191410Z`；独立补充探针另存平级目录 `round-b-20261231T200410Z-post-supp`，不改写任何官方/verifier 裁决）。池 A core 部署 `f95bfd0462761f8d5031958b19b57ac4d1d9803a`（`pool-a.env` `CORE_SHA` 与 `CORE` HEAD 一致；业务库 `tellurion_e2e_38a7ed8b` 隔离）；`v3.yaml` sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`、`v3-e2e.yaml` sha256 `437a87e90c2626a301ebc2c615bf1ee084573a885389985f307d7641213a3d56` 运行前后均与 v1.3.1 pin 一致。Round B 自带 preflight **12/12 PASS**。运行窗口 UTC `2026-12-31T20:04:10Z`～`20:07:55Z`（北京时间 `2027-01-01 04:04:10`～`04:07:55`），产物含 `summary.json` / `summary.md` / `verdicts/*.json` / `manifest.json` / `negative-control/negctl.json`。
- **G0 结果（先决门槛全绿，非门禁项如实披露）**：`gate_included=true` 共 **6 项全 `pass`**（`v3.yaml` G0 5 条 `TP-G0-01`/`TP-G0-02`/`TP-G0-04`/`TP-G0-05`/`TP-G0-06` ＋ `G0-S2-GOVULNCHECK`）。`G0-S3-STATICCHECK-EXTRA` 按主任裁决为 `observation_only`（`gate_included=false`、`gate_pass=null`、48 条 findings，归 `CORE-STATICCHECK-BASELINE` 跟踪）。非门禁 `TE-X1-02`（不在 Round B 50 条内，`gate_included=false`）`oracle_status=fail` 已实证根因为 `secrets.env` 中 `E2E_VIEWER_TOKEN` 过期（`exp=1798741898` 早于 G0 运行时刻），viewer-admin 检查收到 401 而非预期 403（6 格过 5 格），已在 `preflight-summary.json` 披露，不冒充 G0 全项通过。其余 5 个非门禁项（`G0-PREFLIGHT-TREE-PLAN`、`G0-POOLA-PG-RULE3`、`G0-S1-CI-STATIC`、`G0-S4-MIGRATION-RETENTION-GUARDS`、`G0-POST-HYGIENE`）均 `pass`。
- **状态闭集差异显式披露**：本轮按主任明确指令采用**四态闭集** `pass`/`fail`/`blocked`/`inconclusive`（绝不产出 `skip`/`skipped` 状态）；测试级 skip（无 fail 时）统一裁 `inconclusive` 并附 `skip_evidence`，绝不计 pass。因此 4 条 `availability: blocked` 记为 `status=blocked`（`reason_code=availability_blocked`，`reason`/`owner`/`reopen_condition` 非空、不执行 runner、不折 pass），与上方「Round B 执行口径」早期括注「4 `blocked` 记 `inconclusive`」的字面写法不同——差异原因是本轮四态闭集显式包含 `blocked`，两类口径在此写明，不混用。
- **总量与多维分列**：50 条（46 `ready` 执行 + 4 `blocked` 未执行）合计 `pass=37 / fail=1 / blocked=4 / inconclusive=8`。
  - `ci`/`gate` 分列：`ci=gate` 43 条 `gate_pass=33`、`gate_failed=10`，`gate_all_pass=false`（gate 非 pass 共 10 条：`TE-J3-03`、`TE-J5-02`、`TE-J5-06`、`TE-J9-04`、`TE-J9-05`、`TE-J11-04`、`TE-J11-05`、`TE-X4-02`、`TE-X6-01`、`TE-X6-03`）；`ci=diagnostic` 7 条全部 `gate_included=false` 且 `gate_pass=None`（pass 4 条：`TE-J7-03`/`TE-J7-04`/`TE-X5-02`/`TE-X6-02`；fail 1 条：`TE-J4-03`；blocked 1 条：`TE-X5-04`；inconclusive 1 条：`TE-J4-01`）。
  - `layer` 分列：`white` 27 条（22 pass / 4 inconclusive / 1 blocked）、`gray` 12 条（9 pass / 3 inconclusive）、`black` 11 条（6 pass / 1 fail / 3 blocked / 1 inconclusive）。`execution_form` 字段在 v1.3.1 `v3-e2e.yaml` 用例 schema 中不存在（runner 形态按实际 `runner` 文本区分 go test `-json`、HTTP curl+jq、grep 文本扫描与 Playwright UI 腿）。
- **独立 verifier 与卫生**：全部 46 条 `ready` 用例经新 `run_id`、新铸 24h persona token 串行重跑，`verifier_consistency_counts={"match": 46, "not_applicable_blocked": 4}`，`mismatches=[]`（官方与重跑四态 100% 一致）。50 个封盘目录 `files.sha256` 复验全部通过。业务库 `public.reference_runs` 全程 **62 → 62**（50/50 用例前后相等），`public.core_schema_migrations` 恒 **159** 且 `max_applied_at` 不变，池 10 容器全部 healthy 且 `started_at` 零变化，13 仓终态 `porcelain` 干净，`leftover_temp_dbs_final=[]`。
- **5 条 bound 负控**：`pass=4`（`TE-J3-03`、`TE-J4-02`、`TE-X2-01`、`TE-X6-02`：在 `$BASE/evidence/rb-nc-workspaces/` 独立 worktree 完成 `pre green → apply → mutated red（精确测试 fail）→ 逐文件显式 checkout 且 hash-object==HEAD → post green`，`worktree_remove_rc=0`、共享 13 仓零污染）；`inconclusive=1`（`TE-X6-03`，`nc.runner="本条 runner"` 复用正控的 `tellurion-ui/src` 错误路径致基线即 `rc=2` 未进基线绿，记 `inconclusive` 不冒充 NC 通过也不误判守卫失效）。其余 45 条 `negative_control.status="gap"` 未做负控，如实登记。
- **13 条非 pass 去向与立单映射（每条均非空 `reason` 与字符串 `owner`）**：
  - 唯一 `fail`：`TE-J4-03`（diagnostic，`known_defect_unknown_field_returns_200`）→ 既有 `CORE-API-UNKNOWN-FIELD-01`（已补 Round B 施工记录），其 runner 请求体 `ma` 算子与缺腿问题另立 `CORE-E2E-RB-HTTP-RUNNER-01`。
  - runner 锚点/包范围假执行 3 条（`TE-X6-01`、`TE-J11-04`、`TE-X4-02`）→ 新立 `CORE-E2E-RB-ANCHOR-01`。
  - UI 源码路径错误 1 条（`TE-X6-03` 正控与 NC，另含 `forbidden_changes` 中 `../tellurion-ui/src/`）→ 新立 `CORE-E2E-RB-UI-PATH-01`。
  - `env: hermetic` 下 DB/活栈依赖测试 skip 2 条（`TE-J3-03` gate、`TE-J4-01` diagnostic）→ 新立 `CORE-E2E-RB-SKIP-ENV-01`。
  - 真栈鉴权 401 / 缺 worker / C3 坐标前置 1 条（`TE-J9-04` gate）→ 新立 `CORE-E2E-RB-J904-AUTH-01`。
  - oracle 修订子句测试覆盖缺口 1 条（`TE-J9-05` gate，5 个 runner 测试全 pass 但 oracle 子句未全测）→ 新立 `CORE-E2E-RB-ORACLE-COV-01`（同族关联 `TE-X5-04` strategy hash 子句测试缺口）。
  - HTTP 请求体与断言缺口（`TE-J5-02` blocked 的 runner `windows`/`test("unknown_field")`/缺腿部分，及 `TE-J4-03` runner 三腿与 `ma`）→ 新立 `CORE-E2E-RB-HTTP-RUNNER-01`。
  - 其余 3 条 `blocked` 的跨仓重开条件（不改 oracle）：`TE-J5-06` 需 `tellurion-devkit` fixture-loader 交付 WFA 折数窗口夹具 `FIXTURE_WFA_REQUEST` 与 scope 清理；`TE-J11-05` 需 `tellurion-devkit` 交付 promotion 缺证据/齐备夹具与 `tellurion-ui` 路由清单可用路由；`TE-X5-04` 需 `tellurion-strategy:internal/definition` 补 `UniverseRef`/`LabelRef`/`CostModelRef` 各自变化均改变 `definition_hash` 的单测（strategy 仓独立 PR）。三者具体原文见 YAML 各条 `reopen_condition` 与正式报告，跨仓部分须在对应仓台账独立立单施工，不在 core 本单越界改代码。
- **Full 未执行**：不在本轮授权范围内，不标通过、不作为 v3.yaml 准入通过证据；v1.3.1 冻结的 `v3.yaml`/`v3-e2e.yaml`/runner/oracle 本轮一字未改，所有 runner/oracle 修正均须另走获批正式计划修订（升 `plan_version`）PR。

### CORE-LOCKED-FILLTIMING-01 · 修复 `locked_params.fill_timing` 锁校验假通过（锁闸验 `next_open`、事件内核实际 `same_close`） [P2] ⬜ 2027-01-01 立单

> 档 ①（V3.0 综合测试缺陷） · 来源：`CORE-REFRUN-INPUT-DRIFT-01` 根因核实过程中顺带发现（原记录于该单收口归档 ③，拆出独立跟踪） · 建议顺序：独立修复单；不阻塞 Round B（本单所涉 `TE-J2-01` 属 `phase: round-a`，不在 Round B 50 条内），但修复涉及回测撮合口径与锁闸语义，施工前须先核契约定位 · 跨仓依赖：无（均在 core 仓 `cmd/analysis`）

- **① 目标**：消除 `locked_params.fill_timing` 的「锁闸校验通过但撮合时点不生效」假通过：要么使锁块声明的 `fill_timing` 成为事件内核真实成交时点并与五身份 `fill_timing` 一致，要么在 `k3_after` 事件内核对锁块 `fill_timing` 不支持时按 fail-closed 显式拒绝（返回非 2xx 与明确错误码/原因，绝不打 `backtest params lock verified` 后静默按另一时点撮合）。具体选哪条路须先核 `docs/api-schema.md` 与事件内核设计（ADR）确定 `locked_params` 的契约定位，不得自行选最省事的一边。
- **② 上下文（已核实确定事实，行号精确对应 `origin/main` `49c6c25ac4087e3d258e6fadf0120630e3ad0ea5`）**：
  - 锁闸侧：`cmd/analysis/handlers_backtest.go:534` 调 `enforceLockedParams(req, req.EffectiveFillTiming(), ...)`，其中 `req.EffectiveFillTiming()` 在请求未顶层指定 `fill_timing` 时取默认 `next_open`；`cmd/analysis/backtest_locked_params.go:49-68` 的 `enforceLockedParams` 拿 `lockCaliber.FillTiming`（该默认/顶层解析值）去比对 `locked_params.fill_timing`（若调用方锁的是 `"next_open"` 则比对相等、放行），随后 `handlers_backtest.go:546` 打 `backtest params lock verified` 并把 `FillTiming: lockCaliber.FillTiming` 写进日志；异步腿 `handlers_backtest.go:324` 同样用 `contracts.DefaultFillTiming` 构造 `lockCaliber`。
  - 撮合侧：`cmd/analysis/wiring/event_kernel.go:239-241` 直接写死 `resp.FillTiming = string(cengine.FillTimingSameClose)`（注释「事件内核按当日 bar 收盘成交」），并在 `cmd/analysis/wiring/event_kernel.go:285-288` 调 `event.NewKernel(barSource, event.KernelConfig{Blacklist: blacklist, Logger: &logger})` 时 `KernelConfig` 仅传 `Blacklist` 与 `Logger`，未把 `lockCaliber.FillTiming` 或请求 `fill_timing` 传入事件内核。
  - 直接后果：请求体只带 `"locked_params": {"fill_timing": "next_open", ...}`（不带顶层 `fill_timing`）时，锁闸与锁参数日志认为锁定的是 `next_open` 且校验通过，实际成交却按 `same_close` 执行；`TE-J2-01` runner 断言身份 `fill_timing` 的 `value` 为 `same_close` 恰好暴露了「锁 `next_open` 却跑 `same_close`」的矛盾。
  - **待核查项（尚未断言为缺陷，不混入上述确定结论）**：成本锁比对基准——`cmd/analysis/backtest_locked_params.go:106-114` 的 `newBacktestRunCaliber` 用日频引擎 `engine.EffectiveCostCaliber()` 的滑点/佣金作 `lockCaliber`，而 `event_kernel.go:285-288` 未向事件内核显式传 `m.cfg.Cost`（走事件内核自身默认成本口径）。事件内核实际生效滑点/佣金是否与 `EffectiveCostCaliber()` 一致、锁 `slippage_rate`/`commission_rate` 是否存在同类「锁值与实际撮合成本口径不同」假通过，须构造带明确成本锁的请求对拍实际成交价/费用核实；核实结果无论是否发现问题都回填本单施工记录。
- **③ 要求**：
  1. 先查 `docs/api-schema.md`、`docs/dataflow.md` 及 `k3_after` 事件内核 ADR，确认 `locked_params.fill_timing` 与顶层 `fill_timing` 的契约优先级和 `next_open`/`same_close` 支持范围；据此选定「贯通锁定时点到事件内核」或「对未支持锁值显式 4xx fail-closed 拒绝」并同步改三份真相源文档（改接口行为 → `docs/api-schema.md`，改流向 → `docs/dataflow.md`），不得出现文档说一套、代码跑一套。
  2. 若选贯通：成交时点、锁闸比对基准（`handlers_backtest.go:534` 与 `:324`）、身份派生的 `fill_timing` 与 `resp.FillTiming` 必须使用**同一个已解析生效值**，禁止继续用 `req.EffectiveFillTiming()` 顶替事件内核实际成交时点。
  3. 若选显式拒绝：只对锁值与内核唯一支持时点冲突的请求明确拒绝（如 400 并点名 `locked_params.fill_timing` 冲突原因），锁值与内核一致时仍正常通过；同步检查异步腿（`handlers_backtest.go:324`）口径一致。
  4. 对 `slippage_rate`/`commission_rate` 待核查项给出「锁值 == 事件内核实际撮合成本口径」对拍测试；若查出确为假通过，按同一口径原则一并修复（若范围明显超出本单先向主任说明）。
- **④ 约束与非目标**：不改 `E-V31-3` 判据本身语义（不改历史行覆盖保护原则）；不改 `momentum` 等已修复的并列排序 tie-break；不顺手改 `docs/test-plans/v3-e2e.yaml` 中 `TE-J2-01` 的 runner/oracle（若 runner 预期因此变化，另走独立正式计划修订 PR）；不为让测试过而放宽锁闸比对或删掉 `binding.status` 断言。
- **⑤ 验收**：
  1. 新增定向单测覆盖「反证法」用例：锁 `fill_timing="next_open"` 与锁 `"same_close"` 两档分别在 `k3_after` 路径断言「要么实际成交时点与锁值一致且锁闸通过，要么被明确 4xx 拒绝」——禁止出现「锁闸日志 `verified next_open` 而 `resp.FillTiming == "same_close"`」的组合仍返回 200。
  2. 破坏验证（负控）：把锁闸比对或内核时点改回「验一套、跑一套」的旧行为，上述新用例必须变红；还原后恢复绿，证据含真实退出码与 `--- FAIL`/`--- PASS` 用例名。
  3. 若改动触碰 HTTP 行为，`go test ./cmd/analysis/... ./internal/repoguard/... -count=1` 全绿，`python tools/check_doc_links.py`（含 `--include-archive`）通过；收口时附修复 commit / PR 链接、测试结果与 `api-schema.md`/`dataflow.md` 同步 diff 位置，并回填 `slippage_rate`/`commission_rate` 核查结论。
- **⑥ 边界**：core 仓 `cmd/analysis` 锁参数校验/装配与 `cmd/analysis/wiring` 事件内核装配层及对应测试与接口文档；不改 oracle/测试计划文件，不动 `reference_runs` 历史数据。
- **立单记录（2027-01-01）**：由 `CORE-REFRUN-INPUT-DRIFT-01` 收口时拆出独立立单（确定事实按 `origin/main` `49c6c25` 代码行核实，成本口径部分单列为「待核查项」未断言为缺陷）；仅台账登记，本轮不改业务代码。

### CORE-API-UNKNOWN-FIELD-01 · core 部分 HTTP API 顶层未知字段未严格拒绝返回 200 [P1] ⬜ 2026-12-31 立单

> 档 ① · 来源：CORE-E2E-QA-EXEC-01（TE-J2-04 既有 known_defect 补立独立单 + TE-J4-03 解锁实测） · 建议顺序：立即（独立修复，不阻塞 Round B diagnostic）

- **① 目标**：使 core 对外声明拒绝未知顶层字段的 HTTP 接口按各自契约严格拒绝（非 2xx，如 400）并给出可定位的错误信息，消除客户端拼错参数被静默忽略后拿到 `200` 的假成功。
- **② 现状实测（QA 池 A `127.0.0.1:8085`）**：
  - `TE-J2-04`（`phase: round-b`、`ci: diagnostic`、`availability: ready`、`known_defect` 已登记）：原 runner 在 Round A 实测 HTTP **200**（预期 400 类拒绝），`known_defect` 至今保留；此前 `TASKS.md` 仅在 `CORE-E2E-QA-EXEC-01` 正文顺带提及，**无独立缺陷单**，本单补齐登记；
  - `TE-J4-03`（`POST /api/expression/validate`，原 `blocked` 经 v1.3.1 核实前置已具备后解锁为 `ready` / `ci: diagnostic`）：池 A 注入 `E2E_USER_TOKEN` 实测 HTTP **200**、body `valid=false`，但错误原因是表达式里的 `ma` 不在引擎算子清单（报 `root.right: unknown operator "ma"`，可用算子如 `ts_ewma` 等），而请求中的 `unknown_field` 被静默忽略；runner 因 `test "$code" = "400"` 失败以 exit=1 退出（证据 `QA:/home/ruoxi/qa-e2e-poolA/evidence/blocked-recheck-20261231T162102Z/TE-J4-03`）。
- **③ 要求**：
  - owner 主归 **core**（HTTP handler / 请求解码层）：逐接口核对契约文档 `docs/api-schema.md` 是否承诺拒绝未知字段；凡承诺严格解码的接口统一启用严格字段校验（如 `DisallowUnknownFields` 或等价校验）并对非法未知键返回契约规定的 4xx 与明确错误码/错误文本；
  - 修复时对齐两处现有测试断言的字符串格式（不在本单改测试 oracle）：`TE-J2-04` runner 检查其 `jq`/错误匹配模式（`test("unknown_field")` 下划线 vs 标准库 `unknown field "x"` 空格格式），`TE-J4-03` runner `jq` 断言 `.error` / 错误信息含 `unknown_field`（下划线）——若接口返回标准库空格格式导致测试断言不匹配，应在接口错误体中给出稳定的结构化字段（如 `code:"unknown_field"` 或 `field:"unknown_field"`）或经独立测试修订对齐匹配式，**不得为迁就字符串匹配而放宽「未知字段必须被拒」语义**；
  - 对 `TE-J4-03` 表达式中的 `ma`：确认它是测试夹具选错算子名还是应支持的别名；若是夹具选错算子名，core 修复字段拒绝后该请求仍会因 `ma` 报 `valid=false` 但 HTTP 码与 `unknown_field` 错误呈现须满足接口契约——如接口对校验失败统一返回 400 则直接满足 `code=400`；若接口对业务表达式不合法返回 200 + `valid=false` 而对请求 schema 未知字段返回 400，则两条子句可同时满足（`unknown_field` 属请求体字段还是表达式内标识符须先核实请求 JSON 结构！见施工提示）。
- **④ 依赖与影响**：不阻塞 Round B 执行（两条均为 `ci: diagnostic`）。修复前 `TE-J2-04` 与 `TE-J4-03` 预期均为 `fail (diagnostic)`，不得从报告中删除或改成 `pass`。
- **⑤ 验收**：
  1. 对 `TE-J2-04` 与 `TE-J4-03` 涉及接口分别提供「含未知字段请求被拒（契约规定 4xx 且错误点名该字段）」与「完全合法请求正常成功（200/契约成功码）」两组正反测试；
  2. 在 QA 池 A 用 `v3-e2e.yaml` 当时的原 runner 原样运行 `TE-J2-04` 与 `TE-J4-03` 均 `exit=0`（若 `TE-J4-03` 的 `ma` 属请求体内表达式字符串而非顶层 JSON 字段、或测试表达式本身需换合法算子，须另走正式计划修订 PR 说明并同步核对 oracle「含未知字段」语义不被削弱）；
  3. 实测转 pass 后再走正式计划修订移除对应 `known_defect` 标注，并同步 `docs/api-schema.md`。
- **⑥ 边界**：不把「未识别参数静默忽略」当作设计特性保留在已承诺严格校验的接口上；不通过修改 `TE-J2-04`/`TE-J4-03` oracle 把 200 洗成合法。

- **施工记录（2026-12-31）**：立单（补登记 `TE-J2-04` 既有 `known_defect` + 登记 `TE-J4-03` 解锁实测 200）。施工提示：开工前先打印 `docs/test-plans/v3-e2e.yaml` 中 `TE-J2-04` 与 `TE-J4-03` 的 `runner` 请求体，确认 `unknown_field` 究竟位于顶层 JSON 还是嵌套对象/表达式内，再决定解码层修法与测试对齐方式（本轮准入清理未改这两条 runner）。

- **Round B 复现与补充探针记录（2027-01-01，北京时间；UTC `2026-12-31` 晚，池 A 正式 Round B）**：
  - **官方与 verifier 裁决（不改写）**：`TE-J4-03` 官方与独立 verifier 重跑均为 `http_code=200`、runner `rc=1`，统一裁 `status=fail`、`reason_code=known_defect_unknown_field_returns_200`、`ci=diagnostic`、`gate_included=false`、`gate_pass=None`。官方 runner 请求体为 `{"expression":"close > ma(close,5)","unknown_field":1}`——其中 `ma` **不是表达式引擎已注册算子**（算子目录中对应均值算子是 `ts_mean`），返回体为 `{"valid":false,"error":"root.right: unknown operator \"ma\"（可用算子：… ts_mean …）","stage":"gate"}`，错误串里不含 `unknown_field`，因此 `jq` 的 `test("unknown_field")` 失败使 runner `rc=1`，但根因侧 `http_code` 仍实测为 **200**。此外官方 runner 只执行了 oracle 三腿中的第 1 腿（expression/validate 未知字段），未覆盖「`POST /api/backtest` 未知枚举/格式错误不产生新任务」与「合法请求 200」两腿。runner 侧修正归新单 `CORE-E2E-RB-HTTP-RUNNER-01`，**接口缺陷修复仍归本单**（状态保持 ⬜ 不关闭）。
  - **补充探针（独立证据目录 `/home/ruoxi/qa-e2e-poolA/evidence/round-b-20261231T200410Z-post-supp/TE-J4-03-legs-probe/`，仅作 `supplementary_observations`，`official_result_overridden=False`）**：
    1. 把 `ma` 换成已注册合法算子 `ts_mean`：`POST /api/expression/validate` body `{"expression":"close > ts_mean(close,5)","unknown_field":1}` → **HTTP 200**，响应体 `{"valid":true,"inputs":["close"],"ast":"(close > ts_mean(close, 5))"}`——**顶层 `unknown_field` 被服务端完全静默忽略**，响应体里连 `unknown_field` 字样都没有。这直接回答了上方 2026-12-31 施工提示：接口侧真实缺陷是**严格解码缺失（未知顶层字段静默收下且判合法）**，不是表达式算子报错冒充；而接口修好返回点名未知字段的错误后，错误信息中的字段名写法须同时满足契约（含 `unknown_field` 或与契约一致的显式字段名）。
    2. 合法表达式腿：`{"expression":"close > ts_mean(close,5)"}` → **HTTP 200 `{"valid":true}`**（合法 200 子句在池 A 实测成立，仅补充观察）。
    3. `POST /api/backtest` 坏枚举/非法格式腿（`definition_hash="not-a-valid-hash"`，其余 `symbol=600519.SH`、`start_date=2025-01-01`、`end_date=2025-02-01`）：返回 **HTTP 400** `{"code":"bad_request","error":"invalid request body: must provide strategy+stock_pool (old format) or strategy_id+universe (new format)"}`——先被必填顶层结构检查拒绝，尚未点名 `definition_hash`；独立 psql 核对 `run.backtest_jobs` 与 `run.parent_jobs` 行数均 **0**（注意真实表在 `run` schema，不存在 `public.backtest_jobs`），无新后台任务或结果行落库。修正后的 runner 须用「合法基座请求体 + 单点非法 `definition_hash`」才能打到目标校验分支（详见 `CORE-E2E-RB-HTTP-RUNNER-01`）。

> ✅ 2026-12-31 `CORE-E2E-DBNAME-01` · isolateddb 库名/容器名参数化已随 PR #77 合入 main，`TE-J1-03` 正控+负控与 `TE-J8-01` 均在 QA 池 A 实测 pass；原文与收口记录见 [归档 · 解决 isolateddb 库名白名单冲突](archive/tasks-archive-2026-12.md#task-CORE-E2E-DBNAME-01)。

> ✅ 2026-12-31 `CORE-E2E-X503-ORACLE-01` · TE-X5-03 oracle 第 3 子句等价化（v1.3）已落地并在 QA 池 A 复跑 pass（`engine_version=d5c33a0b…` / `source=versionOverride`）；原文与施工记录见 [归档 · TE-X5-03 oracle 等价化单收口](archive/tasks-archive-2026-12.md#task-CORE-E2E-X503-ORACLE-01)。

> ✅ 2027-01-01 `CORE-REFRUN-INPUT-DRIFT-01` · `momentum` 等打分量排名策略并列排序补 `(score desc, symbol asc)` tie-break（PR #79 合入 main `49c6c25`），池 A 干净隔离库用 v1.3.1 未修改原 runner 连续 3 次 exit=0、同坐标同 metrics 幂等回放、业务库 62 行参考行 sha256 未变；原文与收口记录见 [归档 · reference_runs 五身份未覆盖全部计算输入](archive/tasks-archive-2026-12.md#task-CORE-REFRUN-INPUT-DRIFT-01)。

### CORE-STATICCHECK-BASELINE · 清理存量 staticcheck 48 条发现基线（单列观察项，不卡 v3.yaml G0 5 条门禁） [P2] ⬜

- **① 目标**：清理 core 存量 `staticcheck@v0.8.2 ./...` 发现（2026-12-31 首轮 G0 实测 48 条），使该补充静态检查达到 0 发现（rc=0），或对确需保留的个别项给出经评审的逐条豁免理由。
- **② 上下文**：来源 = 2026-12-31 首轮 G0 预检（证据目录 `g0-20261230T184627Z` 的 `G0-S3-staticcheck.log`），`go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` 实测发现 48 行；core `.github/workflows/ci.yml` 当前无 `staticcheck` job，`docs/test-plans/v3-e2e.md` §8 把 staticcheck 列为补充基线项，而 `docs/test-plans/v3.yaml` 的 G0 门禁仅 `TP-G0-01` / `TP-G0-02` / `TP-G0-04` / `TP-G0-05` / `TP-G0-06` 5 条（`v3.yaml` sha256 = `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`）。2026-12-31 主任裁决：**G0 门禁按 `v3.yaml` G0 5 条为准**，`staticcheck` 48 条作为单列观察项如实报告（`observation_only`），不单独卡 Round A 门禁，另立本 backlog 单跟踪收口。
- **③ 要求**：① 先在最新 main 重跑 `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` 导出当前清单，按规则码与包归类登记真实条数（不以 2026-12-31 的 48 条硬编码为准）；② 按「疑似真缺陷（SA 类优先，逐条核实是否掩盖 bug）→ 其他正确性/简化类 → 纯风格类」分批小 PR 清理，每批附独立测试或既有测试绿证据；③ 确属误报或收益不抵改动成本的条目，优先最小范围逐行豁免并在注释写明理由，禁止大面积 `//lint:file-ignore` 或全局关规则凑 0。
- **④ 约束与非目标**：不改 `docs/test-plans/v3.yaml` 及其 sha、不改 `v3-e2e.yaml` oracle；不在本单内把 `staticcheck` 塞进 `ci.yml` 强制门禁或改 `Makefile`（是否纳入 CI 门禁属另一裁决，需另立单）；不为消 lint 改变业务行为、鉴权三态、错误码、接口契约或表结构——若某条 SA 发现指向真实业务 bug，先确认复现再修并补回归测试；避免触碰同期 E2E `forbidden_changes` 造成混淆。
- **⑤ 验收**：在最新 main 上 `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` 实测 0 发现且退出码 0（或剩余条目附逐条评审豁免记录）；`go build ./...`、`go vet ./...`、`gofmt -l .`（空输出）、`go test ./internal/repoguard -count=1` 与涉及包测试全绿；台账收口时把本单移入月度归档并在 §一 留 `> ✅` 指针。
- **⑥ 边界**：core 仓内 `staticcheck` 报告涉及的 Go 源文件及对应测试文件；不动 `docs/test-plans/` 下任何计划/oracle 文件、不动 `.github/workflows/ci.yml` 与 `Makefile`（除非另立 CI 接线单获批）。

### CORE-E2E-RB-ANCHOR-01 · 修正 Round B 三条 gate 用例 runner 测试锚点正则与包范围遗漏（`TE-X6-01`/`TE-J11-04`/`TE-X4-02`） [P1] 🔶 2027-01-01 立单；v1.3.2 计划修订已交付 PR，待合并后池 A 正式复跑收口

> 档 ④（V3.0 综合测试 / runner 锚点与包范围交付缺口） · 来源：2027-01-01 池 A Round B 正式测试（证据目录 `/home/ruoxi/qa-e2e-poolA/evidence/round-b-20261231T200410Z`，补充探针在平级 `round-b-20261231T200410Z-post-supp`） · 建议顺序：与 `CORE-E2E-RB-UI-PATH-01`、`CORE-E2E-RB-HTTP-RUNNER-01` 合并评估后可拆同一份正式计划修订 PR，但每条独立提交/独立验收记录 · 跨仓依赖：需读取 `tellurion`（`e2e/v3m1`、`e2e/v3m3`、`e2e/v3m4`、`cmd/analysis`）与 `tellurion-orchestration`（`internal/evidencebundle`、`internal/httpapi`）既有测试，无跨仓代码改动前置

- **① 目标**：让 `TE-X6-01`、`TE-J11-04`、`TE-X4-02` 三条 `ci=gate` 用例的 runner 精确命中其 `oracle`/`steps` 声明的真实测试集（0 假 0 匹配、0 漏包），使它们在池 A 用正式修订后的 runner 实跑达到 `exit=0`、`run_top>0`、0 fail、0 skip，并由独立 worktree 破坏验证证明每条守卫测试确实能被抓红。
- **② 上下文**：Round B 三条官方与 verifier 均裁 `inconclusive`（`gate_pass=False`），`mismatches` 无分歧；池 A 补充探针仅作观察（`official_result_overridden=False`）：
  - `TE-X6-01`（`reason_code=runner_anchor_regex_matched_zero_tests`）：官方 runner 为 `go test -json ./e2e/v3m1/ ./e2e/v3m3/ ./e2e/v3m4/ -run '^(EventKernelRegisteredButNotAuthoritative)$' -count=1 -v`（包路径已对，但精确锚定 `^(…)$` 漏了 `Test` 前缀与 `V3M1`/`V3M3`/`V3M4` 段），匹配 **0 个测试**，`rc=1` 来自 `test "$ec" -eq 0` / `test "$n" -gt 0` 双守门（`go test` 零匹配自身退 0，但 `n=0` 使 `test "$n" -gt 0` 失败；实测官方 `runner_exit_code=1`）。真实测试名（已 `go test -list`/源码核实）有 3 个：`TestV3M1EventKernelRegisteredButNotAuthoritative`（`tellurion:e2e/v3m1/chain_test.go:426`）、`TestV3M3EventKernelRegisteredButNotAuthoritative`（`tellurion:e2e/v3m3/dual_run_test.go:513`）、`TestV3M4EventKernelRegisteredButNotAuthoritative`（`tellurion:e2e/v3m4/model_fallback_e2e_test.go:376`）。补充探针在 `./e2e/v3m1/ ./e2e/v3m3/ ./e2e/v3m4/` 用 `-run '^Test.*EventKernelRegisteredButNotAuthoritative$'` 实跑 **3/3 pass、0 skip、rc=0**。
  - `TE-J11-04`（`reason_code=runner_anchor_regex_matched_zero_tests`）：官方在 `tellurion-orchestration` 跑 `go test -json ./internal/evidencebundle/... ./internal/httpapi/ -run '^(TestBundle|TestEvidenceBundle)$' -count=1 -v`（包路径已对，但交替分支被两端 `^(` 与 `)$` 锚成完整字面量 `TestBundle` 或 `TestEvidenceBundle`），匹配 **0 个测试**，`rc=1` 来自 `test "$n" -gt 0` 守门。经补充探针 `-json` 实测 **10/10 pass、0 skip、rc=0** 的真实测试名为：`TestBundleSevenClassesComplete`（`tellurion-orchestration:internal/evidencebundle/bundle_test.go:190`）、`TestBundleContentHashMatchesManualCanonical`、`TestBundleNonProtocolRunIsUnavailable`、`TestBundleAbsentVsUnavailable`、`TestBundleDefinitionReaderUnwired`、`TestBundleResolvesEvidenceFromParentChildren`、`TestBundleEmptyRunIDWithoutChildrenIsUnavailable`、`TestBundleProtocolNotFoundAndInvalidInput`、`TestEvidenceBundleEndpoint`（`tellurion-orchestration:internal/httpapi/strategy_evidence_test.go:179`）、`TestEvidenceBundleUnwiredDefinitionReader`。
  - `TE-X4-02`（`reason_code=expected_literal_test_not_all_passed`）：官方 `-run` 含 4 个字面测试名，但 `./pkg/risk/` 包腿只覆盖其中 3 个；官方实测 `./pkg/risk/` 与 `tellurion-orchestration ./internal/monitor/...` 共 **16 run / 16 pass / 0 skip / rc=0**，`missing_literal=["TestExecution_FreshnessGateUndecidableIsNotPass"]`。该测试真实存在于 `tellurion:cmd/analysis/handlers_execution_chain_test.go:44`（不在 `./pkg/risk/`）。补充探针单独跑 `go test -json ./cmd/analysis -run '^TestExecution_FreshnessGateUndecidableIsNotPass$' -count=1 -v` → **rc=0、run_top=1、pass_top 含该测试、0 fail 0 skip**。冻结基准：`docs/test-plans/v3-e2e.yaml` v1.3.1 sha256 `437a87e90c2626a301ebc2c615bf1ee084573a885389985f307d7641213a3d56`；`docs/test-plans/v3.yaml` sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`。
- **③ 要求**：
  1. `TE-X6-01`：把 `-run` 改为能命中全部 3 个 `TestV3M{1,3,4}EventKernelRegisteredButNotAuthoritative` 的表达式（如 `^TestV3M[134]EventKernelRegisteredButNotAuthoritative$` 或显式三名交替），并在 runner 内用 `go test -list` 预核命中集合恰为预期集合（不多抓无关测试、不少抓），保留 `n>0` 与 `pass` 断言；核对三条对应 `steps` 子句断言是否均由这 3 个测试覆盖，若 oracle 有超出测试断言的子句须如实说明而非默认覆盖。
  2. `TE-J11-04`：把错误的分组锚定改为 `^(TestBundle.*|TestEvidenceBundle.*)$`（或精确 10 名交替），并先 `cd tellurion-orchestration` 用子 shell `( cd … && go test … )` 隔离工作目录；按 `steps` 核对 `internal/evidencebundle` 与 `internal/httpapi` 两包是否都要进 runner（补充探针已证实两包各有目标测试，`strategy_evidence_test.go` 在 `internal/httpapi`）。
  3. `TE-X4-02`：为 `./cmd/analysis` 增加独立 `go test -json ./cmd/analysis -run '^TestExecution_FreshnessGateUndecidableIsNotPass$' -count=1` 腿（用子 shell 防 cwd 泄漏到后续腿），要求 4 个字面测试名**全部**出现在合并后的 `pass_top` 且 `skip_top`/`fail_top` 为空。
  4. 正式计划修订 PR 须同步升 `plan_version`、更新 `docs/test-plans/` 对应准入/校验摘要（若仓内有 pin 记录）并在 PR 描述写明三条旧 runner 缺陷证据。
- **④ 约束与非目标**：**绝不直接改 v1.3.1 冻结的 `docs/test-plans/v3-e2e.yaml`、`v3.yaml` 原件或其 pin sha 冒充原判据通过**；不修改/放宽三条用例的 `oracle`、`pass_when`、`inconclusive_when` 文本语义（若核对发现 `steps` 与 `oracle` 子句覆盖本身有缺口，另立 oracle 修订评审，不在本单偷改）；不修改产品代码或既有测试断言去凑 runner 通过；不用 `-run` 宽匹配把无关测试拉进来充 `run_top`；本单台账阶段不改任何业务代码。
- **⑤ 验收**：
  1. 在每个目标包执行 `go test -list '<拟定正则>' ./<pkg>/...`，核对输出测试名清单与预期集合**逐一相等**（`TE-X6-01` 3 个、`TE-J11-04` 覆盖两包预期 10 个、`TE-X4-02` 4 个字面名 0 缺失）。
  2. 在池 A（或同等 13 仓工作区）执行修订后 runner 文本：三条均 `exit=0`、`-json` 解析 `run_top` 分别 =3 / ≥10（按拟定包集精确认定）/ 字面 4 名全 pass，`skip_top=[]`、`fail_top=[]`。
  3. **破坏验证（必须在独立 git worktree 做「改坏→变红→还原」）**：分别为三条各挑至少 1 个目标测试对应的生产断言/分支注入真实行为变异（如 `TE-X4-02` 破坏 freshness 未决不判 pass 的分支、`TE-J11-04` 破坏 bundle 缺证据 `unavailable` 分支、`TE-X6-01` 破坏 event kernel 未获权威判据），证明修订后 runner `exit!=0` 且对应测试出现 `fail` 事件；随后逐文件显式 `git checkout -- <path>` 还原并用 `git hash-object` 核对与 HEAD 一致、复跑转绿、`git status --porcelain` 为空。
  4. `go test ./internal/repoguard -count=1`、`python tools/check_doc_links.py`、`python tools/check_doc_links.py --include-archive`、`python tools/check_repo_autonomy.py` 全绿；合并正式修订后于池 A 复跑三条四态裁决均为 `pass` 且 `gate_pass=true`。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 跟踪与经审批的正式计划修订 PR（计划修订载体若在 devkit/其他仓按其归属仓流程）；读取 `tellurion:e2e/`、`tellurion:cmd/analysis`、`tellurion-orchestration:internal/` 核对测试名，不改这些目录下任何 Go 源码或测试文件。契约：不涉及 `tellurion-contracts` 变更。

- **施工与预合并验收记录（2027-01-01，计划升 v1.3.2，独立提交；状态 `🔶` 待合并后池 A 正式复跑收口）**：
    - **正式修订载体与范围**：`docs/test-plans/v3-e2e.yaml` `meta.version` `"1.3.1" → "1.3.2"`，只改 `TE-X6-01`、`TE-J11-04`、`TE-X4-02` 三条 `runner`；`meta.pinned_plan_sha256`（`v3.yaml` 的 sha `6a20dbd7…`）与其余 `meta.*`、全部 86 条 `oracle`/`pass_when`/`fail_when`/`inconclusive_when`/`ci`/`steps`/`availability`/`blocked_reason`/`negative_control`（三条仍为 `gap`）/`forbidden_changes` 零改动；`ready` 75 / `blocked` 11 不变；`docs/test-plans/v3.yaml` 零改动（sha256 仍为 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`）。不篡改 v1.3.1 冻结原件冒充原判据；§14.10 历史记录与 v1.3.1 sha `437a87e9…` 保持不动，修订说明与 `steps`/`oracle` 覆盖核对见 `docs/test-plans/v3-e2e.md` §14.11.A。
    - **③ 修订要点**：① `TE-X6-01` `-run` 改显式三名精确交替 + `go test -list` 预核精确 3 名 + python JSON 断言（run/pass 恰为 3 名、0 fail 0 skip、rc=0）；② `TE-J11-04` 子 shell 隔离 `cd ${WORKSPACE}/tellurion-orchestration` 跑 `./internal/evidencebundle/... ./internal/httpapi/` 两包，精确 10 名交替（窄于宽前缀正则、0 多抓），`-list` 预核并集精确 10 名；③ `TE-X4-02` 拆三腿子 shell——leg1 `./pkg/risk/` 3 名、leg2 `./cmd/analysis` 独立 `-run '^TestExecution_FreshnessGateUndecidableIsNotPass$'` 腿（补上 `steps[0]` 错放在 `./pkg/risk/` 的第 4 个字面名，该测试真身在 `cmd/analysis/handlers_execution_chain_test.go:44`）、leg3 对齐 `steps[1]` 跑 `internal/monitor/...` 全包。新 runner sha256：`TE-X6-01` = `357a5264f8bfa1f7b8c6cb12ca6d04f755810a5ae6602b423b3e3db9acbd7035`，`TE-J11-04` = `9808548152d5726b7dd83cd2628632026a4c47e7db80f85bd5ee372d6fe65117`，`TE-X4-02` = `1817f25ae85aa31e46e4d29d56f143e8c853a2c6f1912ad2b5ebd321501a3b7e`。
    - **`oracle`/`steps` 覆盖核对如实说明（③.1/④，不偷改文本）**：`TE-J11-04` oracle 中「不落表、不写 run_evidence」的 DB 表级零写入负命题未由 runner 做 DB 行数快照（仅部分由单测覆盖）；`TE-X4-02` oracle 末句「缺一维 coverage 不得 complete」在本 runner 所选 17 个测试中无直接断言 `complete` 不可达的具名测试（leg3 `TestReportRecordsUnavailableCoverageAsIs` 仅部分相关）；`steps[0]` 自身把 `TestExecution_FreshnessGateUndecidableIsNotPass` 错放进 `./pkg/risk/`。以上超出项均如实登记，归 `CORE-E2E-RB-ORACLE-COV-01` 评审域，不在本单改 `oracle`/`steps`。
    - **⑤①②④ 池 A 隔离预合并官方函数验收（PASS）**：证据目录池 A `~/qa-e2e-poolA/evidence/w1-v132-premerge-20261231T214419Z/`（官方 run_id `ra-w1-pre-20261231T214423Z`（`plan/v3-e2e.yaml` sha256 `699c6c8da5b6cd371c817b370273d441dcb8903c535f780a5d4f1909165bf30e`））。未改 `$QA/run/` 任何官方脚本（绕过硬编码 v1.3.1 sha 的 preflight，直接 import 官方 `rb_executor.execute_case` / `rb_verifier.run_verifier_reruns` / `rb_verifier.judge_case` 对 v1.3.2 计划对象实跑）。结果：`TE-X6-01` official/verifier 均 `pass`、`gate_pass=true`、`consistency=match`、两轮 `runner_exit_code=0`、`run_top=3/pass_top=3`、`forbidden_clean=true`；`TE-J11-04` official/verifier 均 `pass`、`gate_pass=true`、`consistency=match`、两轮 `rc=0`、`run_top=10/pass_top=10`（含 `internal/httpapi` 的 `TestEvidenceBundleEndpoint` 与 `TestEvidenceBundleUnwiredDefinitionReader`）、`forbidden_clean=true`；`TE-X4-02` official/verifier 均 `pass`、`gate_pass=true`、`consistency=match`、两轮 `rc=0` 且 `leg_exits=0,0,0`（leg1 3 run/3 pass + leg2 1/1 + leg3 monitor 13/13 ⇒ 合并 run_top=17、pass_top=17，`pass_top` 含全部 4 个字面名），全部 `fail_top=[]`、`skip_top=[]`、子测试 `skip=0`、`forbidden_clean=true`、官方 `hygiene_official_issues=[]` 与 `hygiene_verifier_issues=[]`（迁移 159 与 `max_applied_at` 不变、`reference_runs` 不变、池 healthy、无容器重启、共享 13 仓 `ws_tracked_dirty_after={}` 全干净）。三条 `judge_case.negative_control.verdict` 均为 `not_applicable_gap_in_yaml`（因 YAML `status: gap` 原样保留，不冒充 bound）。
    - **⑤.3 独立 git worktree 生产变异破坏验证（3/3 PASS，共享 ws 零写入）**：在池 A 证据目录 `mutations/<cid>/` 下分别建独立 worktree（`tellurion` @ `f95bfd04…`、`tellurion-orchestration` @ `9d673ec…`，其余 11 仓 symlink；`WORKSPACE` 指向隔离工作区跑**未改一字**的正式 runner）：① `TE-X6-01` 改 `pkg/backtest/metric_authority.go`（hunk `@@ -91,7 +91,7 @@`） `!a.DualRun` → `a.DualRun` → runner `exit=1`，`TestV3M1/…` 3 个测试**全部出现 `fail` 事件**（`fail_top` 3/3）；② `TE-X4-02` 改 `pkg/risk/order_chain.go` 新鲜度无 `AsOf` 分支 `GateStatusNotEvaluated` → `GateStatusPass` → runner `exit=1`，`TestExecution_FreshnessGateUndecidableIsNotPass` 出现 `fail`；③ `TE-J11-04` 改 `tellurion-orchestration` 的 `internal/evidencebundle/bundle.go` 非协议分支 `StatusUnavailable` → `StatusAbsent` → runner `exit=1`，`fail_top` 恰为 2 个顶层测试 `TestBundleNonProtocolRunIsUnavailable` 与 `TestEvidenceBundleEndpoint` 出现 `fail`（精确名单见 `mutations/TE-J11-04/mutation_result.json`）。三次均在变异后单文件显式 `git checkout -- <path>` 还原，`git hash-object` 与 `HEAD:<path>` 完全一致且文件 sha256 与改前一致，复跑 runner 全部 `exit=0` 转绿（3/3、17/17、10/10），两 worktree `git status --porcelain` 均为空并 `worktree remove` 清理；终检共享 `$QA/ws` 13 仓 `porcelain` 全空、与开工前基线零差异、无残留 worktree（`mutations/` 证据目录留在隔离证据根下，不在共享仓内）。
    - **⑤.4 本地仓守卫与 CI 文档门禁全项**：`go test ./internal/repoguard -count=1`、`python tools/check_doc_links.py`、`python tools/check_doc_links.py --include-archive`、`python tools/check_deploy_consistency.py`、`python tools/check_repo_autonomy.py`（含 `--self-test`）、`python tools/check_contract_pin.py`（含 `--self-test`）均 EXIT=0（提交前实测；池 A 13 仓真实布局下 `check_repo_autonomy.py` 输出 `12 仓全部满足 R1~R6（含 1 条已登记缺口、2 条豁免）` GREEN）。
    - **原始 `summary.json` 汇总布尔笔误披露（原文件未改）**：验证脚本对 `ws_tracked_dirty_after` 用 `in (None, [], "")` 判空，而官方 `meta.executor.json` 该字段为 dict（干净时 `{}`），使顶层 `checks_pass` / `stages.official_four_cases_pass` 落成 `false`；官方 `judge_case` 裁决本身全为 `pass`/`gate_pass=true`/`match` 且 `hygiene_official_issues`/`hygiene_verifier_issues` 全 `[]`。原始 `summary.json` 保留未改（sha256 `65737a4511edc46b9aae983ccfe2880b8fdbee00e111890427c4269e933329b8`），另在同目录写 `summary_reeval.json` 直接复核四个远端 `meta.executor.json` 原始回执（`migrations_after` 全 `count=159` 且 `max_applied_at='2026-12-30 18:40:24.431603+00'`、`ws_tracked_dirty_after` 全 `{}`、`forbidden_clean` 全 `true`、`runner_exit_code` 全 `0`），`verified_all_invariants=true`、`checks_pass_reevaluated=true`。池 A 完整 HEAD：`orchestration` `9d673ecf10ec731ce4c9883beb04572da87e4fe0`、`ui` `3ad46b58b8f0f40937b0869df519c77ce6eda8ef`、`agent` `4aea5466c9fe42a298e8d5916001b22096e00bb9`；`$QA/run` 四个核心 `.py` sha256 对 `rb_expected_hashes.json` 4/4 一致。
    - **合并后复跑约定**：与 `CORE-E2E-RB-UI-PATH-01` 同 PR 合并后，在池 A 用合并后 `origin/main` 的正式 `v3-e2e.yaml` 同批复跑 4 条正控 + `TE-X6-03` NC 五阶段（各单归档记录引用同一合并后 run_id 与各自裁决子集），确认本单三条 `pass` 且 `gate_pass=true` 后再归档。
    - **收口剩余步骤（两段 PR 纪律，未标 ✅）**：本 PR 合并入 `rx-dev-s/tellurion` `main` 后，在池 A 以合并后 `main` 上 `docs/test-plans/v3-e2e.yaml`（v1.3.2）重跑官方 `execute_case` + `run_verifier_reruns` + `judge_case` 确认三条仍 `pass` 且 `gate_pass=true`，（含 `TE-X6-03` NC 五阶段），再标 ✅ 并归档入 `docs/archive/tasks-archive-2026-12.md`。

### CORE-E2E-RB-UI-PATH-01 · 修正 `TE-X6-03` runner 与 `forbidden_changes` 的 `tellurion-ui` 路径错误并复核对齐其绑定负控 [P1] 🔶 2027-01-01 立单

> 档 ④（V3.0 综合测试 / runner 路径与负控前置交付缺口） · 来源：2027-01-01 池 A Round B 正式测试与 bound 负控（证据目录 `/home/ruoxi/qa-e2e-poolA/evidence/round-b-20261231T200410Z/negative-control/negctl.json`） · 建议顺序：P1 优先（同时卡 `TE-X6-03` 正控与 bound 负控两条 gate 证据），可与 `CORE-E2E-RB-ANCHOR-01` 同一批正式计划修订评审 · 跨仓依赖：只读 `tellurion-ui`（HEAD `3ad46b58` 目录布局），无 `tellurion-ui` 代码改动前置

- **① 目标**：修正 `TE-X6-03`（并顺带修正 `TE-J11-05` `forbidden_changes`）中不存在的 `tellurion-ui/src` 路径，使 `TE-X6-03` 正控 grep 真正扫描前端真实源码目录且 `n>0` 前置可达成，同时使其绑定负控（`negative_control.runner="本条 runner"`）五阶段前提「未变异基线绿」成立；复核对齐 NC `apply` 注入内容与 oracle 禁用语境豁免之间的口径张力。
- **② 上下文**：
  - `TE-X6-03`（`ci=gate`、`layer=white`）：官方与 verifier 均 `rc=2`、统一裁 `inconclusive`，`reason_code=runner_precheck_missing_path_zero_scan_executed`：runner 开头预检 `for p in ./cmd ./pkg ./docs/openapi.yaml "${WORKSPACE:?}/tellurion-ui/src" "${WORKSPACE:?}/tellurion-agent/pkg"; do test -e "$p" || { echo "missing path: $p" >&2; exit 2; }; done` 因 `tellurion-ui/src` 不存在直接 `missing path` 退出 2，后面的 `grep -RIn …` **一次都没执行**（脚本本身已区分 grep `rc=1` → `no forbidden hits` 退 0、`rc=0` → 打印 `hits.txt` 退 1、其他 → `grep failed`；不能把预检的 `rc=2` 读成「扫到了违规端点」，也不能读成「守卫通过」）。
  - 绑定负控：`TE-X6-03` 是 Round B 5 条 bound 负控之一，`negative_control.runner="本条 runner"`、`expected_exit="nonzero"`，`apply` 为向 core 的 `cmd/analysis/api_index.go` 追加一行纯注释 `printf '\n// webmcp\n' >> cmd/analysis/api_index.go`。负控实测阶段 `1-baseline-green` 即 `rc=2`（`run_top_count=0`），五阶段前提「前置基线绿」不成立，按规则裁 **`inconclusive`**（既不判 pass 也不判 fail）。其余 4 条 bound 负控（`TE-J3-03`/`TE-J4-02`/`TE-X2-01`/`TE-X6-02`）均 `pass`。
  - 目录实测（池 A `tellurion-ui` HEAD `3ad46b58`）：仓顶层是 `web/` 与 `e2e/`（`e2e/playwright.config.ts` 与 `e2e/tests` 均真实存在），**顶层 `src/` 不存在**，前端源码实际在 **`tellurion-ui/web/src`**（含 `App.vue`、`pages/`、`router/` 等，已核实 `tellurion-ui/web/src/App.vue` 存在）。
  - 补充探针（`…-post-supp` 平级目录，`official_result_overridden=False`）：把 runner 中 `tellurion-ui/src` 换成真实存在的 5 个路径（含 `tellurion-ui/web/src`）后跑原 grep 表达式 → **`exit_code=1`（grep 零命中）、`hits_count=0`**，即在当前源码上正控语义可通过。
  - `forbidden_changes` 平凡真问题：`TE-X6-03` 与 `TE-J11-05` 的 `forbidden_changes` 均列了 `../tellurion-ui/src/`（`exists=False`）。Round B 汇总里这两条目的 `forbidden_clean=True` 对该路径而言是「不存在路径前后都不存在」的**平凡真**，不能当作对 UI 源码目录的真实改动守卫证据；而 `../tellurion-ui/e2e/` 是真实存在的目录。冻结基准同 `CORE-E2E-RB-ANCHOR-01`（`v3-e2e.yaml` sha256 `437a87e9…`）。
- **③ 要求**：
  1. 正式计划修订中把 `TE-X6-03` runner 的预检与 grep 路径里的 `tellurion-ui/src` 改为真实路径 `tellurion-ui/web/src`（同时核对其余预检路径逐一 `test -e` 存在），保留预检失败非零退出与扫描命中数守门，保证「grep 因路径不存在退出 2」与「grep 扫完零命中退出 1」在 runner 输出/退出码上严格可区分。
  2. 把 `TE-X6-03` 与 `TE-J11-05` 的 `forbidden_changes` 中 `../tellurion-ui/src/` 改为 `../tellurion-ui/web/src/`（并核对是否还需列 `../tellurion-ui/e2e/`）；修订后在验证报告里单独证明被改路径 `exists=True` 且前后快照真实比对。
  3. **复核绑定负控与 oracle 的张力并给出对齐方案**：现 NC `apply` 注入的是纯注释 `// webmcp`，修正路径后 grep 若因命中注释返回非零，`expected_exit="nonzero"` 可满足，但 `TE-X6-03` 的 `oracle` 允许「纯注释/文档禁用语境出现同名字符串、不形成端点」。须核对 oracle 原文并二选一处理（均走正式计划修订 PR 说明）：(a) 若 oracle 要求「纯注释不判违规」，则 NC `apply` 改为注入**真实违规调用/路由引用**（非注释）使正控 grep 稳定命中且 oracle 判违规；(b) 若 runner 的 grep 本身已排除注释行，则保留注释型负控并验证其按设计不误报、另补真实调用负控。不得两边含糊地同时声称「注释算命中」又「注释被豁免」。
  4. 复核 `TE-J11-05` 的 runner（Playwright `--grep 'promotion|evidence|missing'`）路径与 `../tellurion-ui/e2e/` 的一致性（其 `blocked` 主因仍是 fixture loader 缺失，见 `CORE-E2E-QA-EXEC-01` Round B 施工记录，本单只修其 `forbidden_changes` 路径，不越权解 fixture 阻塞）。
- **④ 约束与非目标**：不改 v1.3.1 冻结 `v3-e2e.yaml`/`v3.yaml` 原件与 pin sha；不放宽 `TE-X6-03` `oracle` 对「WebMCP 未开放端点不得暴露」的实质要求（不把 grep 改宽到永不命中）；不为让 NC 变 pass 而把 `expected_exit` 改成 `zero` 或删掉 `1-baseline-green` 阶段；不在本单解决 `TE-J11-05` 的 promotion fixture loader 缺口（跨仓归 devkit）；本单台账阶段不改业务代码。
- **⑤ 验收**：
  1. 在 13 仓工作区对每个预检路径执行 `test -e` 全部通过；运行修订后 `TE-X6-03` 正控 runner：打印实际扫描文件/路径清单非空、grep 真实执行（有明确扫描完成标记）、未注入变异时 `exit=0`。
  2. **破坏验证（独立 git worktree「改坏→变红→还原」）**：先跑 NC 五阶段并记录 `1-baseline-green rc=0` → `2-mutate` 应用正式修订后的 `apply` 且 `git diff` 非空 → `3-mutated-red` runner 非零退出（若 `expected_exit=nonzero` 且断言了 grep 命中，还需证明命中来自非豁免语境的真实端点引用）→ `4-restore` 逐文件 `git checkout -- cmd/analysis/api_index.go`（显式路径）后 `git hash-object` 与 HEAD 完全一致且 `git status --porcelain` 为空 → `5-post-green rc=0`；worktree remove 后共享工作区 13 仓 `porcelain` 仍全空。NC 裁决须转为 `pass`。
  3. 反向预检用例：临时把 runner 预检循环内一个路径改为不存在目录，验证脚本**仍明确报 `missing path:` 并退出码 2**（与 grep 零命中 `rc=1` 分支严格分离），随后还原脚本。
  4. 顺带核查 `TE-J5-06` 与 `TE-J11-05` 的 Playwright 调用目录（本单只记录核查结论供 fixture 解阻单使用，不改其 fixture 前置）：两条 runner 都是 `cd "${WORKSPACE:?}/tellurion-ui"` 后直接 `npx playwright test --list --grep …`，未传 `--config`；实测池 A `tellurion-ui` 的 `playwright.config.ts` 位于 `tellurion-ui/e2e/playwright.config.ts`（仓根是否有配置以 `ls` 实测为准）。解阻施工单须确认 `--config`/`webServer` 能正确加载，避免 fixture 补齐后又卡在 Playwright 配置发现。
  4. `go test ./internal/repoguard -count=1` 与 `python tools/check_doc_links.py`（含 `--include-archive`）全绿。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 与正式计划修订 PR 中 `TE-X6-03` 的 `runner`/`negative_control`/`forbidden_changes` 及 `TE-J11-05` 的 `forbidden_changes`；只读核对 `tellurion-ui` 目录，不修改 `tellurion-ui` 与 `tellurion:cmd/analysis` 业务代码。契约：不涉及 `tellurion-contracts` 变更。
- **施工与预合并验收记录（2027-01-01，计划升 v1.3.2，独立第二提交；状态 `🔶` 待合并后池 A 正式复跑收口）**：
    - **正式修订载体与范围（本单对应 v1.3.2 第二个独立 commit）**：在 `ANCHOR-01` commit（已把 `meta.version` 升为 `"1.3.2"`）之上，本提交 YAML 只改 4 处字段——`TE-X6-03` 的 `runner`（sha256 `bc16e5e8…` → `9f5f9ef499c70e9829b71fee05cffc92a2e17825fa2c21846b83607f66512522`）、`forbidden_changes`（`../tellurion-ui/src/` → `../tellurion-ui/web/src/`）、`negative_control.apply`；`TE-J11-05` 仅 `forbidden_changes`（`../tellurion-ui/src/` → `../tellurion-ui/web/src/`，**保留 `../tellurion-ui/e2e/`**）。合并后 v1.3.2 完整 `v3-e2e.yaml` sha256 = `699c6c8da5b6cd371c817b370273d441dcb8903c535f780a5d4f1909165bf30e`。`TE-X6-03` 的 `oracle`/`pass_when`/`fail_when`/`inconclusive_when`/`steps`/`summary`/`expected_exit: nonzero`/`status: bound`/`file` 与 `TE-J11-05` 的 `runner`/`availability: blocked`/`blocked_reason`/`reopen_condition`/`negative_control` 全部零改动；`ready` 75 / `blocked` 11 不变，`v3.yaml` 未动，§14.10 未改，详见 `docs/test-plans/v3-e2e.md` §14.11.B。
    - **③.1 路径与扫描可区分性**：预检 5 路径在 `mkdir`/`cd` 前做 `test -e`（缺项 stderr `missing path:` 且 `exit 2`）；扫描根 P4 改为 `$WS/tellurion-ui/web/src`，保留 7 词禁用正则原表达式不放宽；`find` 非空文件清单落 `scanned_files.txt` 并全量打印 stdout（预合并实测 5 路径、**1,689** 个文件），`nfiles<=0` 亦 `exit 2`；grep `rc=1` → `summary.txt` 写 `no forbidden hits`/`scan_complete=true`/`grep_rc=1`/`hits_count=0`/`exit=0`，`rc=0` → 打印命中并 `exit 1`，与预检 `exit 2` 严格分离。
    - **③.3 NC `apply` 与 oracle 张力对齐（选方案 (a)）**：`apply` 由纯注释 `// webmcp` 改为非注释 Go 包级变量声明 `var _negativeControlWebMCPRoute = "/api/webmcp"`（带路由形态字符串值，非注释/非文档豁免语境），`expected_exit="nonzero"` 与 `1-baseline-green` 全部保留，未两边含糊声称豁免。
    - **⑤①②③④ 池 A 隔离预合并验收（PASS）**：证据根目录池 A `~/qa-e2e-poolA/evidence/w1-v132-premerge-20261231T214419Z/`（官方 run_id `ra-w1-pre-20261231T214423Z`，`plan/v3-e2e.yaml` sha256 `699c6c8d…`；与 `ANCHOR-01` 同一批官方函数直调执行，`$QA/run` 四文件 sha256 对 `rb_expected_hashes.json` 实测 4/4 未改，未调用硬编码 v1.3.1 sha 的 preflight、未伪造 G0）。原始 `summary.json` 顶层 `checks_pass=false` 系验证脚本把 dict 类型 `ws_tracked_dirty_after`（干净为 `{}`）按 `in (None, [], "")` 判空导致的汇总笔误，原始文件一字未改（sha256 `65737a4511edc46b9aae983ccfe2880b8fdbee00e111890427c4269e933329b8`），另在同目录 `summary_reeval.json` 复核远端原始 `meta.executor.json` 与 `verdicts/*.json` 得 `verified_all_invariants=true`、`checks_pass_reevaluated=true`（迁移全 159 且 `max_applied_at='2026-12-30 18:40:24.431603+00'` 不变、`reference_runs` 前后 62→62、13 仓 `ws_tracked_dirty_after={}`、池 healthy 零容器重启、官方 `hygiene_official_issues`/`hygiene_verifier_issues` 全 `[]`）。
      - **正控**：`TE-X6-03` official/verifier 均 `pass`、`oracle_status=pass`、`consistency=match`、`gate_pass=true`、`reason_code=grep_scan_zero_forbidden_hits`；两轮 `rc=0` 且 `summary.txt` 均含 `no forbidden hits` / `scan_complete=true` / `grep_rc=1` / `hits_count=0` / `scanned_files_count=1689` / `exit=0`（`hits.txt` 0 行、`grep_stderr.txt` 0 字节、`scanned_files.txt` 1,689 行）。`forbidden_clean=true`（3 个 `forbidden_changes` 全部实测 `exists=True` 且前后快照 sha256 完全相等，`../tellurion-ui/web/src/` 224 文件 sha256 `ed22fe1a…`；非「不存在路径」平凡真）。
      - **绑定 NC 五阶段**：官方 `NC.run_one_negctl` 在隔离 git worktree（`core_head` `f95bfd04…`）跑正式 `apply` 与正式 runner——`verdict="pass"`、五项 `*_ok` 全 `true`：`1-baseline-green rc=0` → `2-mutate` 仅改 `cmd/analysis/api_index.go`（`apply_exit_code=0`、diff +2 行、无 untracked）→ `3-mutated-red rc=1`（`exit_red=true`、`guard_assertion_red=true`，stdout 恰 1 行命中且为非注释代码 `cmd/analysis/api_index.go:237:var _negativeControlWebMCPRoute = "/api/webmcp"`）→ `4-restore` 单文件显式 `git checkout -- cmd/analysis/api_index.go` 后 `worktree_hash_object == head_blob == f2be68060beacc0a62627547ea9f7a8cd26b4f2a` 且 `remaining_porcelain=[]` → `5-post-green rc=0`；`worktree_remove_rc=0`、`nc_workspace_removed=true`、worktree list 无残留、共享 `ws` 13 仓 `porcelain` 全干净（`shared_ws_13_repos_still_clean=true`）。`judge_case` 中 `negative_control.verdict="pass"`（bound 已执行通过，非 `not_applicable`）。
      - **反向预检 ⑤③**：scratch 副本两条反例（① `WORKSPACE` 指向不存在目录；② 仅 `P4` 改为不存在目录 `$WS/tellurion-ui/nonexistent_src_dir_w1`）均 **`exit_code=2`**、stderr 含 `missing path:`、stdout/stderr 均不含 `no forbidden hits`，共享 `ws` 未产生对应测试 `run_id` 报告目录（`leftover_in_shared_ws=false`）；正式 `case.runner` 未原地改动，收尾复算 YAML 与归档 `runner.sh` sha256 不变。`TE-J11-05` 两条新 `forbidden_changes` 静态核查 `../tellurion-ui/web/src/` 与 `../tellurion-ui/e2e/` 均 `exists=true`、前后快照一致（`before_equals_after=true`；因保持 `blocked` 未跑正控，`forbidden_clean_official_meta=null` 如实登记不虚称）。
    - **③.4 / ⑤ Playwright 调用目录核查结论（只记录不改 runner，供解阻单使用）**：池 A `tellurion-ui` @ `3ad46b58b8f0f40937b0869df519c77ce6eda8ef` 仓根**无** `playwright.config.*`、**无** `package.json`、**无** `src/`；Playwright 配置在 **`tellurion-ui/e2e/playwright.config.ts`**（另有 `playwright.visual.config.ts` 与独立 `e2e/package.json`），spec 在 `tellurion-ui/e2e/tests/`，前端源码在 `tellurion-ui/web/src/`。`TE-J11-05` 与 `TE-J5-06` 的 runner 均 `cd "${WORKSPACE:?}/tellurion-ui"` 后直接 `npx playwright test --list --grep …`（未传 `--config`），在仓根会找不到 `e2e/playwright.config.ts` 且仓根无本地 `npx` 包上下文。按本单边界两条 `runner` 均**未改**、`TE-J11-05` 的 promotion fixture loader 阻塞与 `TE-J5-06` 的 WFA fixture 阻塞均**未解**（跨仓归 devkit/后续 UI runner 修订单）；解阻施工单须将 Playwright 腿放到 `tellurion-ui/e2e` 下执行（或显式 `--config e2e/playwright.config.ts` 并核实 `testDir`/`webServer`/`baseURL`）。
    - **本地守卫**：`go test ./internal/repoguard -count=1`、`python tools/check_doc_links.py`、`python tools/check_doc_links.py --include-archive`、`python tools/check_deploy_consistency.py` 均 EXIT=0（提交前实测）。
    - **收口剩余步骤（两段 PR 纪律，未标 ✅）**：与 `ANCHOR-01` 同 PR 合并入 `rx-dev-s/tellurion` `main` 后，在池 A 以合并后 `main` 的正式 `v3-e2e.yaml`（v1.3.2）同批复跑 `TE-X6-03` 官方 `execute_case` + `run_verifier_reruns` + `judge_case` 与 `run_one_negctl` NC 五阶段，确认正控 `pass` 且 `gate_pass=true`、NC `verdict="pass"` 后，标 ✅ 移入 `docs/archive/tasks-archive-2026-12.md`（2026-12 立单条目沿用本月度归档）。

### CORE-E2E-RB-SKIP-ENV-01 · 解决 hermetic 标注用例扫入 DB/活栈依赖测试导致 skip→inconclusive 及 oracle 口径冲突（`TE-J3-03`/`TE-J4-01`） [P1] ⬜ 2027-01-01 立单

> 档 ④（V3.0 综合测试 / runner 环境分层与测试选择交付缺口） · 来源：2027-01-01 池 A Round B 正式测试与隔离临时库/只读服务补充探针（证据目录 `…/round-b-20261231T200410Z` 与 `…-post-supp`） · 建议顺序：P1（`TE-J3-03` 属 gate 非 pass；方案涉及 oracle/env 口径裁量，须在动 runner 前先定分层口径） · 跨仓依赖：需 `tellurion-agent`（`pkg/ai/...` 测试的环境变量契约）与池 A `analysis-service`（`ANALYSIS_URL=http://127.0.0.1:8085`）可达，跨仓测试改动若需要则在归属仓独立立单

- **① 目标**：消除 `TE-J3-03`（`ci=gate`）与 `TE-J4-01`（`ci=diagnostic`）因 runner 在 `env: hermetic` 下扫入需 DB / 活栈环境变量的测试而产生测试级 skip（官方与 verifier 均裁 `inconclusive`），使每条 runner 所声明环境、`-run` 测试集与 `oracle` 三者一致，且不把一个 skip 洗成 pass。
- **② 上下文**：
  - `TE-J3-03`（`ci=gate`，`env: hermetic`，`reason_code=test_skipped_prerequisite_not_met`）：官方 runner 在 `tellurion` 跑 `go test -json -run '^Test' ./pkg/marketdata/... -count=1`，官方与 verifier 均 **82 run / 79 pass / 3 skip / rc=0**，`skip_top=["TestRouterDailyPathNotSpanCapped","TestRouterRegressionDailyUnchanged","TestRouterSameRouteThreeFrequencies"]`（位于 `tellurion:pkg/marketdata/router_integration_test.go:235`、`:182`、`:98`，该文件 `:62` 注释说明契约：未设 `TEST_DATABASE_DSN` 时 `t.Skip`）。**补充探针**：用 `B.create_temp_db` 建 159 迁移的独立临时库并设 `TEST_DATABASE_DSN` 实跑 `./pkg/marketdata/...` → **82/82 pass、0 skip、rc=0**，3 个 router 测试全部 PASS，临时库已删（`verified_absent=True`）。该条的 bound 负控本轮已 `pass`——注意其 YAML `negative_control.runner` **不是**「本条 runner」，而是独立指定的 `go test ./internal/repoguard/ -run '^(TestRetiredDataPlaneTablesHaveNoInlineDDL|TestNoFutureAccess)$' -count=1 -v`（向 `pkg/storage/postgres.go` 追加 `market.ohlcv_daily_qfq` DDL 字符串变异），所以 NC 基线不受那 3 个 DB skip 影响；正控 `inconclusive` 与 NC `pass` 不矛盾，问题纯在正控 runner 的环境分层/DSN 供给。`TE-J3-03` 官方 oracle 原文：「退出码 0；Turnover/TradeDays 缺失为 nil 且不被折成 0；未来数据访问只允许唯一 PIT 入口；core 对 market.* 零建表（含 index_daily —— 2026-12-13 该例外已撤销，core 不新增 market.* DDL）」。业务库 `reference_runs` 保持 62。
  - `TE-J4-01`（`ci=diagnostic`，`env: hermetic`，`gate_pass=None`）：官方 runner 为 `cd tellurion-agent && go test -json ./pkg/ai/... -run '^Test' -count=1`，官方与 verifier 均 **1209 run / 1196 pass / 13 skip / rc=0**。
    - **oracle 与 runner 的口径张力（必须先裁决）**：`TE-J4-01` 的 `oracle` 除要求测试通过外还包含「不得直连数据库或读文件」一类约束，而 runner 用 `./pkg/ai/...` 全包扫把 `pkg/aistore` / `agent` DB 集成测试（需要 `TEST_DATABASE_DSN`）也扫了进来——按 oracle 的 hermetic/不直连库语义，这些 DB 测试本不该在这条 hermetic 腿里跑，但 runner 又把它们算进 `run_top` 并把 skip 触发为 `inconclusive`。
    - **补充探针实测拆解（均独立落盘，不改写官方裁决）**：① 独立临时库（`aistore.Migrate` 由测试自调）+ `-p 1` + `TEST_DATABASE_DSN` 实跑 `./pkg/ai/...`：1209 run / **1200 pass / 9 skip / 0 fail / rc=0**，4 条 DB 测试（`TestCalibration_GrowsAfterResolve_F7`、`TestExperimentLog_RealDB_RoundTrip`、`TestPools_WriteOnlyAiSchema`、`TestRun_RealPipelineAndRealDB`）全部转 PASS，临时库已删（`verified_absent=True`）；② 剩余 9 个 skip 中有 **8 个只需要 `ANALYSIS_URL`**（只调只读 `GET /api/expression/catalog` 与 `POST /api/expression/validate`，支持 `ANALYSIS_BEARER_TOKEN` 头；涉及 `pkg/ai/yaml`、`pkg/ai/gene_pool`（`generator_gate_test.go:218`）、`pkg/ai/tools/builtin`（`default_expression_test.go:19` 等））：以 `ANALYSIS_URL=http://127.0.0.1:8085` + 新铸 `ANALYSIS_BEARER_TOKEN` 显式 `-run` 这 8 个测试名实跑 → **8/8 pass、0 skip、rc=0（约 1.4s）**；③ 最后 1 个 `TestLiveRegister_WasmCarrierGetsArtifactHash`（`tellurion-agent:pkg/ai/expression/live_register_test.go:73`，需 `STRATEGY_ASSET_LIVE_URL`）会向 strategy 注册表写入 WASM 资产注册行，**刻意未在共享池 A `tellurion-next-strategy-1`（`127.0.0.1:8090`）上执行**（避免污染共享注册表），如实登记未验证而非 pass。
- **③ 要求**：
  1. `TE-J3-03` 二选一并写进正式计划修订说明（推荐 b 或 a+独立隔离库腿组合，由 owner 按 `env: hermetic` 定义裁决）：(a) 保持 `env: hermetic` 时把 runner `-run` 收窄为 `./pkg/marketdata/...` 下**不依赖 `TEST_DATABASE_DSN`** 的纯单测显式集合（先用 `go test -list` 核对名单，并在 runner 中断言 3 个 router DB 测试不在本轮集合内，或明确标注由独立腿覆盖），保证 hermetic 腿 `skip_top=[]`；(b) 若 oracle 要求覆盖上述 3 个 router 测试，则把该用例 `env` 标签与 runner 正式修订为「独立临时库腿」（仿照 `TE-J3-03` 补充探针：新建带全量迁移的临时库、注入 `TEST_DATABASE_DSN`、跑完 `DROP DATABASE` 并验证库不存在，**绝不连业务库 `tellurion_e2e_38a7ed8b` 或共享 PG 默认库跑迁移**）。不得把「3 个 skip 但 rc=0」直接写成 `pass_when` 放行。
  2. `TE-J4-01` 先裁决 oracle「不得直连数据库或读文件」与 `./pkg/ai/...` 全包扫的关系，按裁决把 runner 拆成互不混淆的显式腿（写进同一条 runner 的分段 `-json` 汇总，每段都要求 0 fail 0 skip）：
     - **hermetic 纯单测腿**：从 `./pkg/ai/...` 中显式排除需 `TEST_DATABASE_DSN` / `ANALYSIS_URL` / `STRATEGY_ASSET_LIVE_URL` 的测试（给出经 `go test -list` 核实的正则或 `-skip` 清单，说明排除理由），该腿对应 oracle 的 hermetic 语义；
     - **如需保留 DB 覆盖**：另列隔离临时库腿（`TEST_DATABASE_DSN` 指向新建临时库、`-p 1`、跑完删库验证 `verified_absent=True`），并同步核对是否需在正式修订中调整 `env` 标注/ oracle 对应子句表述（任何 `oracle` 文本改动须单独评审批准，不能静默改）；
     - **如需覆盖 `ANALYSIS_URL` 8 测试**：在隔离环境或明确授权的只读 catalog/validate 腿中注入 `ANALYSIS_URL=http://127.0.0.1:8085` 与临时铸造的 `ANALYSIS_BEARER_TOKEN`（token 只从环境注入、不落日志/证据），跑前确认这两个端点为只读；
     - **`TestLiveRegister_WasmCarrierGetsArtifactHash`**：默认不进共享池 A 注册表腿；若正式计划要求覆盖，必须在一次性隔离 strategy 实例/独立栈上运行并验证注册表隔离清理，否则保留显式排除说明且不把它算作已验证 pass。
  3. 所有排除清单在正式计划修订 PR 中逐项列出「测试名 → 依赖的环境变量 → 为什么不属于本腿/由哪条腿覆盖」，杜绝用 `-run` 悄悄把失败或 skip 测试筛掉。
- **④ 约束与非目标**：绝不把 `t.Skip` 或 skip 数 >0 折算成 `pass`；绝不连业务库 `tellurion_e2e_38a7ed8b` 跑 `TEST_DATABASE_DSN` 集成测试；不在共享池 A `tellurion-next-strategy-1` 上跑会写资产注册表的 `TestLiveRegister_*`；不改 v1.3.1 冻结原件与 pin sha；不为消 skip 去改 `tellurion`/`tellurion-agent` 的测试断言或把 `t.Skip` 改成 `t.Fatal`（测试自身 skip 契约属各归属仓独立单）；本单台账阶段不改业务代码。
- **⑤ 验收**：
  1. 正式修订后 `TE-J3-03` 与 `TE-J4-01` 在池 A 实跑：官方 runner 与独立 verifier（新 `run_id`、新铸 token）均 `rc=0`、`run_top>0`、`fail_top=[]`、**`skip_top=[]`**（子测试 skip 也为 0），`reason_code` 为正常通过码，四态裁决 `pass`。
  2. 若保留独立临时库腿：证据中附临时库名（匹配允许前缀）、建库迁移版本数、`DROP` 后 `pg_database` 查询不存在的记录，以及全局 `B.leftover_rb_temp_dbs()` 为空、业务库 `reference_runs` 前后相等（=62）、`run.backtest_jobs`/`run.parent_jobs` 无测试残留新增。
  3. **破坏验证（独立 git worktree「改坏→变红→还原」）**：对 `TE-J3-03` 保留在 runner 集合内的 router/行情守卫测试注入 1 处生产分支变异使其断言失败，证明修订后 runner `rc!=0` 且该测试出现在 `fail_top`（同时证明它不是靠 skip 躲过）；还原用逐文件显式路径 `git checkout -- <path>` + `git hash-object` 核对 HEAD + `git status --porcelain` 为空后复跑转绿。`TE-J4-01` 同样对其 hermetic 集合内至少 1 个目标测试做变异抓红与逐字节还原验证。
  4. `go test ./internal/repoguard -count=1`、`python tools/check_doc_links.py`（含 `--include-archive`）全绿。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 与正式计划修订 PR 中 `TE-J3-03`、`TE-J4-01` 的 `runner`（及经批准的 `env` 标注说明）；测试环境供给可调用现有 `rb_common` 临时库机制，不改 core/agent/strategy 业务实现与既有测试文件。契约：不涉及 `tellurion-contracts` 变更。

### CORE-E2E-RB-J904-AUTH-01 · 补齐 `TE-J9-04` 真栈 replay 测试鉴权、worker 与数据坐标前置 [P1] ⬜ 2027-01-01 立单

> 档 ④（V3.0 综合测试 / 真栈环境前置与跨仓测试接线交付缺口） · 来源：2027-01-01 池 A Round B 正式测试（证据目录 `/home/ruoxi/qa-e2e-poolA/evidence/round-b-20261231T200410Z`，用例目录 `TE-J9-04/`） · 建议顺序：P1（跨三处前置：orchestration 测试 token 支持、池 A worker/坐标前置、计划 runner env 修订；先立 orchestration 子单再改 runner，否则 runner 注入了 token 测试也不发） · 跨仓依赖：`tellurion-orchestration`（`internal/researche2e/real_replay_test.go` 增加可选 Bearer header 读取，独立仓独立立单 PR）+ 池 A `tellurion-next` 编排 worker 运行形态与对应数据快照坐标

- **① 目标**：让 `TE-J9-04`（`ci=gate`）的 `TestRealReplayAgainstStack` 在池 A 真栈上越过鉴权闸、真实提交 replay 并等待 worker 收敛，产出 `oracle` 要求的真实 HTTP 链路三态结论之一且证据可查，同时不把「往 `run.*` 主账只造行不跑引擎」洗成通过。
- **② 上下文**：
  - 官方与独立 verifier 均裁 **`inconclusive`**（`gate_pass=False`、`ci=gate`、`layer=black`、`env=isolated-stack`），`runner_exit_code=1`、`run_top=1`、`fail_top=["TestRealReplayAgainstStack"]`，`reason_code` 为真栈前置未满足类（runner rc 非 0 但失败点在入口鉴权而非 replay 业务断言；详见下）。失败日志原文（`tellurion-orchestration:internal/researche2e/real_replay_test.go:266` 附近）：`POST /api/research/specs = 401, want one of [201 200]: {"error":"authentication required","code":"unauthenticated"}`（耗时约 0.67s 即返回）。
  - 源码核实：`real_replay_test.go` **全文 grep `Authorization|Bearer|TOKEN|Token|jwt` = 0 命中**，HTTP helper `call` 只在 `:99` 设 `req.Header.Set("Content-Type", "application/json")`，完全没有发送任何 Bearer token 的能力；文件 `:8-9` 注释写明「缺 `C3_REAL_ORCHESTRATION_URL` 时 skip…不是通过」，`:11` 写明坐标来自环境变量（带 C3 栈默认值），`C3_E2E_PROTOCOL_ID`/`C3_E2E_UNIVERSE_*`/`C3_E2E_LABEL_*` 等 env 在 `:37-43` 读取。因此即使 runner 在 shell 里 export 了 token，当前测试代码也不会把它放进请求头——**必须先在 `tellurion-orchestration` 改测试支持读取 token env（如 `C3_E2E_BEARER_TOKEN` 或 `E2E_USER_TOKEN`）**。
  - 官方 runner 原文关键行：`cd "${WORKSPACE:?}/tellurion-orchestration" && C3_REAL_ORCHESTRATION_URL=http://127.0.0.1:8088 go test -json ./internal/researche2e/ -run TestRealReplayAgainstStack -count=1 -v`——只设了 URL，未注入 token，也未按池 A 实际数据快照覆盖 `C3_E2E_*` 坐标（默认值指向原 C3 栈快照）。oracle 原文：「退出码 0；真实 HTTP 链路产出三态结论之一且证据可查；只造行不跑引擎判失败」。
  - 池 A worker 前置核实：compose project `tellurion-next` **全部容器（含已停止，`docker ps -a`）只有 10 个，不存在 `orchestration-worker` 容器**（与本轮重建池 A 基线一致）。该测试注释（`:7`）说明「干净栈上一次约 6 分钟…往 `run.*` 主账写行」，需要真提交 + 真 worker 收敛。本轮 `TE-J9-04` 在 401 阶段即失败，业务库 `run.parent_jobs` count=0、`run.backtest_jobs` count=0、`reference_runs` 恒 62（零测试落库）。
  - **补充探针诚实披露（防止误读）**：Round B 执行器内置的 `TE-J9-04` 补充探针记录了 `probe_exit_code=0`，但**它实际因未传 `C3_REAL_ORCHESTRATION_URL` 触发了测试内的 `t.Skip`**（`run_top_count=1`、`skip_top=["TestRealReplayAgainstStack"]`）——**这个 `rc=0` 是 skip，绝不是探针通过**，正式报告与本单均显式标注。另外，测试运行会向 `run.*` 主账写行：施工复跑须在获授权的隔离窗口执行、如实记录新增 `run.parent_jobs`/`run.backtest_jobs` 行数与 `run_id` 清单（禁止事后删改业务库历史行；若池 A 复跑窗口要求 `run.*` 主账零新增，则须在池 A 独立隔离栈或临时库指向的栈实例执行，交环境 owner 裁决并写入 `reopen_condition`）。
- **③ 要求**：
  1. **跨仓测试侧（`tellurion-orchestration` 仓独立立单、独立 PR）**：在 `internal/researche2e/real_replay_test.go` 的 `call`（或共用 HTTP client/request 构造处）增加可选 token header：当环境变量（建议 `C3_E2E_BEARER_TOKEN`，为空时回退读 `E2E_USER_TOKEN`）非空时设置 `req.Header.Set("Authorization", "Bearer "+tok)`；未设置时保持现状（不打 token），且缺 `C3_REAL_ORCHESTRATION_URL` 时 `t.Skip` 语义不变。补一条纯单测用 `httptest.NewServer` 断言：设了 token env 时请求带正确 `Authorization: Bearer …` 头、未设时不带该头；该测试 PR 合并后把 commit sha 回填本单施工记录。
  2. **池 A 环境前置（环境 owner）**：明确并落地池 A replay worker 供给方案（在池 A compose 增开隔离的 worker 容器，或提供指向池 A 的既有 worker 实例，不得扰动其它环境的 worker；worker 启动需核 `pool-a.env` DB/队列指向与并发上限，避免消费非本测试消息）。核对并导出池 A 数据快照实际存在的 `C3_E2E_PROTOCOL_ID`/`C3_E2E_UNIVERSE_*`/`C3_E2E_LABEL_*` 等坐标（取自池 A PG `quant.*`/`public.*` 已落库协议与快照），写入池 A 专用环境配置而非硬编码进冻结计划。
  3. **正式计划修订 PR（`v3-e2e.yaml` 新版本，不改 oracle 文本）**：在 `TE-J9-04` runner 中从受控环境（`secrets.env`/`pool-a.env`，不写死 token 值到 yaml/日志）注入 `C3_REAL_ORCHESTRATION_URL`、token env（对应 `E2E_USER_TOKEN` 或 `C3_E2E_BEARER_TOKEN`）以及池 A `C3_E2E_*` 坐标文件引用；保留 `run_actions` 计数 `>0`、`ec -eq 0` 守门；核对 `oracle` 第 3 子句「只造行不跑引擎判失败」由 `TestRealReplayAgainstStack` 内哪段断言覆盖（如证据 ref / child job 状态核对），并在 runner 汇总或 verifier 检查里确认该断言真实执行而非被注释/提前 return 跳过；运行超时预算须 ≥ 测试自报单次约 6 分钟收敛耗时（含 go test `-timeout` 与外层 timeout，留足余量）。
- **④ 约束与非目标**：绝不把 401/`t.Skip`/runner `rc=0`（skip 所致）写成 `pass`；绝不为了过 401 去关 orchestration 鉴权或改 auth 三态策略（鉴权三态是硬约束）；不改 `TE-J9-04` 的 `oracle`/`pass_when`/`inconclusive_when` 实质判据、不改 v1.3.1 冻结原件与 pin sha；不在 `real_replay_test.go` 里硬编码长期有效 token 或绕过中间件的内部后门；不手删 `quant.reference_runs` 或任何业务历史行；本单台账阶段不改业务代码或跨仓测试文件。
- **⑤ 验收**：
  1. `tellurion-orchestration` 子单 PR 合并后，在其仓跑新增 header 单测 `go test ./internal/researche2e/ -run '<新header测试名>' -count=1 -v` 全绿；破坏验证（临时删掉 header 设置行）该单测变红，还原后转绿。
  2. 池 A 前置核验：`docker ps` 可见目标 worker 容器 healthy/running 且其 DB/队列环境变量经脱敏核对指向池 A；`C3_E2E_*` 坐标在池 A 数据库逐一查询存在。
  3. 正式修订 runner 在池 A 授权隔离窗口实跑（官方 + 独立 verifier 串行）：两者 `exit=0`、`run_top>=1`、`skip_top=[]`、`fail_top=[]`（`-json` 实测），测试真实走完提交→worker 执行→证据回读断言（日志/产物含真实 `parent_job_id`、终态与证据坐标，且状态属于 oracle 允许的三态结论之一），无「只造行不跑引擎」。`run.*` 新增行清单与坐标逐条登记在证据目录；若环境裁决要求主账零污染，则提供隔离实例证据并写明。
  4. **破坏验证（独立 git worktree「改坏→变红→还原」）**：在 `tellurion-orchestration` 独立 worktree 中按 `negative_control.summary`（「只插行不调用引擎 → 证据与 run 行对不上，本条红」）注入对应变异（使 replay 路径只写行/跳过引擎或证据校验），证明 runner `exit!=0` 且测试失败；随后显式逐文件 `git checkout -- <path>` 还原、`git hash-object` 核对与 HEAD 一致、`git status --porcelain` 为空、复跑转绿（或绑定正式 `negative_control` 后把该条从 `gap` 转为 `bound` 并走正式修订 PR）。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 跟踪与经审批的 `TE-J9-04` 正式计划修订；跨仓代码改动仅限 `tellurion-orchestration:internal/researche2e/real_replay_test.go` 及其同包测试文件（在 `tellurion-orchestration` 仓独立立单 PR 完成）；池 A compose/worker 配置改动仅作用于 `/home/ruoxi/qa-e2e-poolA` 隔离环境，不碰宿主其他环境进程或 `qa` namespace。契约：不涉及 `tellurion-contracts` 变更。

### CORE-E2E-RB-ORACLE-COV-01 · 补全 oracle 子句测试覆盖缺口（`TE-J9-05` 协议修订/参数扰动预算，`TE-X5-04` definition hash 跨仓衔接） [P1] ⬜ 2027-01-01 立单

> 档 ④（V3.0 综合测试 / oracle 子句测试覆盖交付缺口） · 来源：2027-01-01 池 A Round B 正式测试与源码逐字核对（`TE-J9-05` 证据在 `…/round-b-20261231T200410Z/TE-J9-05/`，`TE-X5-04` 为 `availability: blocked` 未执行） · 建议顺序：`TE-J9-05` 属 gate 非 pass 优先（先在 `tellurion-orchestration` 独立立单补测试 PR，再走正式计划修订纳入名单）；`TE-X5-04` 同步转 `tellurion-strategy` 台账立单 · 跨仓依赖：`tellurion-orchestration`（`internal/research/research_test.go` 补测试，独立 PR）、`tellurion-strategy`（`internal/definition` 补 `definition_hash` 测试，独立 PR）

- **① 目标**：为 `TE-J9-05` oracle 中当前没有任何测试断言的两个子句（「修订生成新版本且旧版本仍可读」「参数扰动计预算/attempt 不静默」）补齐真实可执行、能抓变异的单元测试，并把测试名正式纳入 `TE-J9-05` runner（同时把已存在却漏列的 `TestTrialRetryCounts` 纳入预算腿），使 `pass_when` 要求的「oracle 全部断言成立」在证据上真实成立；并把 `TE-X5-04` 的 strategy hash 子句测试缺口按跨仓指针移交 `tellurion-strategy` 立单跟踪。
- **② 上下文**：
  - `TE-J9-05`（`ci=gate`、`layer=gray`、`env=hermetic`）：官方与独立 verifier 均 `rc=0`、`run_top=5`、5 个测试全 pass（`TestBudgetCountsAttempts`、`TestProtocolFrozen`、`TestProtocolRefMismatch`、`TestReplayUsesFrozenPlan`、`TestTrialBudgetExhausted`），但按规则统一裁 **`inconclusive`**，`reason_code=oracle_clause_coverage_gap_revision_and_param_perturbation_untested`。runner 的 `-run` 原文为 `'^(TestProtocolFrozen|TestReplayUsesFrozenPlan|TestProtocolRefMismatch|TestTrialBudgetExhausted|TestBudgetCountsAttempts)$'`（在 `tellurion-orchestration` 跑 `./internal/research/...`）。
  - `oracle` 逐字原文：「退出码 0；修订生成新版本且旧版本仍可读；ref 不匹配拒绝；参数扰动计预算/attempt 不静默；现有测试未覆盖的修订场景必须在报告登记缺口；执行数>0」；`pass_when` 逐字：「runner 退出码 0 且 oracle 全部断言成立，证据三件套（命令+真实退出码+带 sha256 留存件）齐全，且不在 blocked/inconclusive 状态」。oracle 第 5 句明确要求「现有测试未覆盖的修订场景**必须在报告登记缺口**」——正式报告已登记这两个缺口，且按 `pass_when`（oracle 全部断言成立才可 pass）未测子句不能折 pass，也不能把「测试没写」当成「产品行为已验证失败」判 `fail`，因此裁 `inconclusive` 完全符合 YAML 自身逻辑。
  - 源码逐字核实（`tellurion-orchestration:internal/research/research_test.go` 及同目录测试文件）：
    1. 全 `internal/research` 测试文件中 **`V2` 字面出现次数 = 0**，`Version:` 字段赋值只有 `V1`；`GetProtocol` 在全测试文件只被调用 1 次（`TestProtocolFrozen` 内以 `GetProtocol(id, proto.Version)` 读回 V1，另测同身份同字节幂等、同身份不同内容返回 `ErrConflict`、`frozen_at` 非零）。没有任何测试在同一 `ProtocolID` 下用新 `Version` 注册修订协议后再分别 `GetProtocol(id, V1)` 与 `GetProtocol(id, V2)` 断言「新版本生成且 V1 旧版本字节/内容仍可原样读回」。故「修订生成新版本且旧版本仍可读」**确实未测**。
    2. `TestBudgetCountsAttempts` 与 `TestTrialBudgetExhausted` 只测**同一 `TrialID` 重试**时 `Attempt` 递增计入预算；未测「改变 trial 参数（参数扰动）形成新尝试时，预算/attempt 计数不被静默吞掉或原地覆盖」。`research_test.go` 已有现成的 `TestTrialRetryCounts`（验证 `attempt=2`、旧 attempt 行保留、`CountAttempts=2`），但它**不在** runner 的 5 条 `-run` 名单里；且即便加入它，也只覆盖 retry attempt 保留，不等于「参数扰动」身份场景，仍需专门测试。
  - `TE-X5-04`（`ci=diagnostic`、`gate_included=false`、`gate_pass=None`、`layer=white`）：`availability: blocked`（`reason_code=availability_blocked`，`status=blocked`），`blocked_reason` 逐字：`oracle-coverage-gap: tellurion-strategy 在 QA 池 A 已挂载（HEAD 4529dfe）且原测试 29 run / 0 skip / exit=0，但 strategy:internal/definition/definition_test.go 现有 Test* 只测 hash 确定性、golden 与空字段拒绝，没有「更换 UniverseRef/LabelRef/CostModelRef 后 definition_hash 改变」的断言，不能证明 oracle 对应子句。` `reopen_condition` 逐字：`在 tellurion-strategy:internal/definition 增加（由 strategy 仓独立 PR 落地并记录 commit）针对 UniverseRef、LabelRef、CostModelRef 各自变化均导致 definition hash 改变的单元测试；再在 v3-e2e.yaml 正式修订 PR 中把对应测试名纳入 runner 并核对 exit=0、0 skip。` 已核对 `tellurion-strategy/docs/TASKS.md` 当前尚无该条目；`definition_test.go` 虽引用了 `UniverseRef`/`LabelRef`/`CostModelRef` 字段名，但无「改任一 ref 必换 `definition_hash`」断言。附带发现：该条 YAML `inconclusive_when` 仍写 `repo 未挂载（blocked repo-not-mounted）…` 的旧模板文案，与现行 `blocked_reason`（`oracle-coverage-gap`）不符；本轮因 `availability=blocked` 正确走 `blocked` 分支未受影响，正式修订时可顺手把 `inconclusive_when` 对齐现行阻塞类型（**不得放宽 `pass_when`**）。
  - 冻结基准：`docs/test-plans/v3-e2e.yaml` v1.3.1 sha256 `437a87e90c2626a301ebc2c615bf1ee084573a885389985f307d7641213a3d56`；`docs/test-plans/v3.yaml` sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`。
- **③ 要求**：
  1. **`tellurion-orchestration` 仓独立立单 + 独立 PR**（建议 ID 形如 `ORCH-E2E-RB-PROTOCOL-REV-01`，由该仓按命名习惯定）补两组测试（放 `internal/research/research_test.go` 或同包新 `_test.go`）：
     - 多版本协议修订测试（建议命名 `TestProtocolRevisionKeepsOldVersionReadable`）：同一 `ID` 先注册 `Version: V1`，再以新 `Version: V2`（不同内容摘要/标签字段）注册修订协议；断言两次注册均成功、二者 content hash/身份不同，`GetProtocol(id, V1)` 与 `GetProtocol(id, V2)` 分别读回各自原始字节与内容（逐字段比对 V1 未被原地改写）；若产品 API 当前不支持同 ID 多版本并存或行为与 oracle 子句不符，**如实停下报缺陷**，不得改测试去迁就错误行为，先回核 `docs/api-schema.md`/`docs/dataflow.md` 对 `GetProtocol(id, version)` 的版本契约。
     - 参数扰动计预算测试（建议命名 `TestTrialParamPerturbationCountsBudget`）：先确认 `internal/research` 的 trial/预算接口入参是否包含参数/spec 指纹或每次提交生成新 `TrialID` 的语义；按真实契约构造「参数扰动后的新尝试」与「同参数重试」对照，断言扰动尝试独立计数（预算 `CountAttempts`/attempt 序号按契约递增、旧记录保留不静默覆盖、超预算被拒），并与已有 `TestTrialRetryCounts` 区分场景。若当前 `ResearchService` 接口根本不接收参数指纹（只有 `TrialID`+`Attempt`），须先在 PR 中说明接口形状事实：明确「参数扰动产生新 TrialID（或新 attempt）」的调用方契约，并针对该契约测试或提请主任裁决 oracle 子句映射，不得伪造不存在的参数入参。
     - 同步为这两条新测试写 `go test -list` 可命中的稳定名称，供 core 正式计划修订引用。
  2. **core 正式计划修订 PR**：`TE-J9-05` runner 的 `-run` 名单在原 5 个测试基础上加入 `TestTrialRetryCounts` 与上述两个新测试名（确认总数与 `n` 一致、0 skip）；`oracle` 文本不改（覆盖补齐后 `pass_when` 自然可满足），若需把「缺口已补」记入证据，runner 末尾输出覆盖子句清单映射表（子句 → 测试名）供报告核对。
  3. **`TE-X5-04` 跨仓移交**：在 `tellurion-strategy/docs/TASKS.md` 立对应条目（按该仓格式与 ID 习惯，独立 PR 只改 `tellurion-strategy` 台账与后续 `internal/definition/definition_test.go`），要求补三个独立子测试/断言：以合法基准 `StrategyDefinition` 为基座，分别仅改 `UniverseRef`、`LabelRef`、`CostModelRef` 其中一个字段（各自改成另一个合法值），断言每次得到的 `definition_hash` 都与基座不同、且三次结果两两不同（防字段被排除在 canonical 之外）；随后 core 正式计划修订 PR 把该测试名写入 `TE-X5-04` runner（其现 runner 已是 `go test -json -run '^Test' ./internal/definition/... -count=1`，纳入 `./internal/definition` 后自动被 `-run '^Test'` 覆盖，核对 `exit=0`、0 skip 且新测试名出现在 `pass_top`，并按 `CORE-E2E-QA-EXEC-01` 流程把 `availability` 从 `blocked` 正式修订为 `ready`）。
- **④ 约束与非目标**：未补测试前绝不让 `TE-J9-05` 或 `TE-X5-04` 以「5/29 个测试全绿」冒充 `pass`；不改 `TE-J9-05` 与 `TE-X5-04` 的 `oracle`/`pass_when` 实质要求（`TE-X5-04` 仅允许对齐过时的 `inconclusive_when` 模板措辞）；不改 v1.3.1 冻结原件与 pin sha；不跨仓直接替 `tellurion-orchestration`/`tellurion-strategy` 提交代码（各仓独立台账单、独立 worktree、独立 PR）；测试失败若是真实产品缺陷必须如实上报，不得放宽断言掩盖；本单台账阶段不改业务代码。
- **⑤ 验收**：
  1. 跨仓测试 PR 合并后记录 merge commit sha 与 `go test -list` 输出，证明新测试名真实存在且被 runner `-run` 命中；在池 A 分别运行两包目标测试：`go test -json ./internal/research/... -run '<正式修订后名单>' -count=1 -v` 与 `cd tellurion-strategy && go test -json -run '^Test' ./internal/definition/... -count=1`，均 `rc=0`、`skip_top=[]`、`fail_top=[]`、新测试名全部出现在 `pass_top`。
  2. **破坏验证（必须在独立 git worktree 做「改坏→变红→还原」）**：
     - `TE-J9-05` 两组变异：① 在 `tellurion-orchestration` 协议注册/存储实现中注入「同 ID 写新版本时覆盖/删除 V1 旧版本行（或忽略 version 查询参数）」变异 → 新修订测试必须 `fail`；② 注入「新 attempt/扰动提交不计数或原地覆盖旧 attempt」变异 → 新预算测试（及 `TestTrialRetryCounts`）必须 `fail`；另验证 `TE-J9-05` `negative_control` 可从 `gap` 绑定为 `bound`（绑定后走正式计划修订 PR）。
     - `TE-X5-04` 变异：在 `tellurion-strategy` 独立 worktree 中从 `definition_hash` 的 canonical 编码里临时剔除 `UniverseRef`（再分别对 `LabelRef`/`CostModelRef` 各做一次）→ 对应新测试必须变红；三次变异逐一显式 `git checkout -- <file>` 还原并用 `git hash-object` 核对与 HEAD 一致、复跑全绿、`git status --porcelain` 为空。
  3. `TE-J9-05` 在池 A 用正式修订后的 runner 由官方与独立 verifier 复跑均四态 `pass` 且 `gate_pass=true`；`TE-X5-04` 在 `availability` 修订为 `ready` 后复跑 `pass`（diagnostic，`gate_pass=None`）。
  4. 两仓各自 `go test ./internal/repoguard -count=1`（或该仓等价台账/结构守卫）与 `python tools/check_doc_links.py` 全绿。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 与正式计划修订 PR 的 `TE-J9-05`、`TE-X5-04` 条目；跨仓部分仅在 `tellurion-orchestration`（`internal/research/` 测试文件及其 `docs/TASKS.md`）与 `tellurion-strategy`（`internal/definition/definition_test.go` 及其 `docs/TASKS.md`）各自仓内按各仓单独立项 PR 落地；若测试暴露出产品接口缺陷，另立产品缺陷单，不在本测试覆盖单内顺手改产品实现。契约：不涉及 `tellurion-contracts` 变更（若发现 `research` 契约形状本身缺版本入参则另行评估，不在本单默认假设）。

### CORE-E2E-RB-HTTP-RUNNER-01 · 修正 HTTP 类用例 runner 请求体/断言脚本与 oracle 腿缺失（`TE-J4-03` runner 侧，`TE-J5-02` 解阻） [P1] ⬜ 2027-01-01 立单

> 档 ④（V3.0 综合测试 / HTTP runner 载荷与断言脚本交付缺口） · 来源：2027-01-01 池 A Round B 正式测试与三腿补充探针（`TE-J4-03` 官方 fail 证据在 `…/round-b-20261231T200410Z/TE-J4-03/`，补充探针在 `…-post-supp/TE-J4-03-legs-probe/`，`TE-J5-02` 为 `blocked`） · 建议顺序：`TE-J5-02` 的 runner 修正不依赖 `CORE-API-UNKNOWN-FIELD-01`（walkforward 已有 `DisallowUnknownFields` 返回 400），可先行提正式计划修订解 `TE-J5-02` 阻塞；`TE-J4-03` 的接口缺陷仍等 `CORE-API-UNKNOWN-FIELD-01` 修复后联调（本单只修 runner 载荷与腿结构，可与接口单协调同一正式修订批次但不得提前摘掉 `known_defect`） · 跨仓依赖：无跨仓代码前置（均在 core `analysis-service` HTTP 面 `:8085` 与 PG 只读核对）

- **① 目标**：修正 `TE-J5-02` 与 `TE-J4-03` 两条 HTTP runner 的请求体构造、字段名断言表达式与 oracle 多腿覆盖缺口，使 runner 真正检验 oracle 声明的全部 HTTP 子句，而不是因无关算子报错、下划线/空格字面差异或漏跑腿而产生假失败/假通过。
- **② 上下文**：
  - **`TE-J5-02`**（`ci=gate`、`layer=black`、`env=isolated-stack`、`availability=blocked`，Round B `status=blocked`、`gate_pass=False`，未执行 runner）：
    - 官方 runner 请求体逐字：向 `POST http://127.0.0.1:8085/api/walkforward` 发送 `-d '{"windows":[{"start":"2026-01-01","end":"2026-02-01"}],"unknown_field":1}'`；断言为 `test "$code" = "400"` 与 `jq -e '(.error // .message // .code // "") | test("unknown_field")'`。
    - `blocked_reason` 逐字：`test-interface-missing: runner 字段 schema 与 oracle 子句缺口（persona/token 工厂已交付，不再构成阻塞）。① runner 请求体带过时字段 windows，触发 walkforward DisallowUnknownFields 先报 json: unknown field "windows"（池 A 实测 HTTP 400、0 落库已生效），但 runner 的 jq 断言 test("unknown_field")（下划线）匹配不到标准库错误串 "unknown field"（空格），故 HTTP=400 却 exit=1；② oracle 要求「未知字段返回 400 并点名具体字段；不产生任何后台任务或落库行；合法请求 200」，runner 未覆盖合法请求 200 子句，且未用独立对拍证明 0 新增落库行。`（注意：接口 `DisallowUnknownFields` 本身工作正常、400 与 0 落库已生效；问题在 runner 字段与断言/腿，不需要改产品接口。）
    - `reopen_condition` 逐字：`走正式计划修订 PR（不改 oracle）：① runner 改用 walkForwardRequestPayload 合法字段集（strategy/stock_pool/start_date/end_date/initial_capital/walk_forward_params/purge_embargo 且 purge_embargo 非空合法）+ 一个明确顶层未知字段，断言 http_code=400 且响应含该未知字段名（使 test("unknown_field") 或等价字段名断言成立），并用 db-observer/psql 独立核对请求前后业务表行数增量为 0；② 另发一条合法请求断言 HTTP 200 且返回有效报告（注意服务端测试窗锁对同一 identity 的幂等/冲突语义，写明窗口隔离方式）。经池 A 实证后重开。`
    - 冻结基准：`docs/test-plans/v3-e2e.yaml` v1.3.1 sha256 `437a87e90c2626a301ebc2c615bf1ee084573a885389985f307d7641213a3d56`。
  - **`TE-J4-03`**（`ci=diagnostic`、`gate_included=false`、`gate_pass=None`、`layer=black`）：Round B 唯一 `fail`（`status=fail`、`reason_code=known_defect_unknown_field_returns_200`），官方与 verifier 均为 `http_code=200`、runner `rc=1`，裁决一致。其 `oracle` 逐字：「当前实现会返回 200（已知缺陷，owner=core API）；修复后未知字段/未知枚举返回 400 并点名具体字段或枚举值；合法表达式 200。当前运行不得计 pass」。`known_defect` 接口修复归既有 `CORE-API-UNKNOWN-FIELD-01`（本单**不重复修接口、不越权关闭该单**）。runner 侧三个已核实问题：
    1. 第 1 腿打 `POST /api/expression/validate` 的 body 为 `{"expression":"close > ma(close,5)","unknown_field":1}`：`ma` 是**未注册算子**（合法均值算子是 `ts_mean`），服务端先报 `root.right: unknown operator "ma"`（`valid:false`、`stage:gate`），错误串不含 `unknown_field` → 即使接口修好未知字段拒绝逻辑，若未知字段校验排在表达式 AST gate 之后仍会被 `ma` 抢先报错或测试意图混淆；应换用合法算子表达式 `close > ts_mean(close,5)` 把唯一变量收敛为顶层未知字段。
    2. **字段名字符串匹配与接口返回结构的耦合风险**：runner 用 `jq '(.error // .message // .code // "") | test("unknown_field")'`。补充探针实测在接口未修时 `unknown_field` 被静默忽略，200 响应 `{"valid":true,...}` 不含该串；`CORE-API-UNKNOWN-FIELD-01` 修复后返回 400 时，须确认错误体字段名以何种形式出现（`unknown field "unknown_field"` 会含 `unknown_field`，而 `unknown field` 空格串只含 `unknown` 不含下划线字段名——两者务必用「含具体字段名 `unknown_field`」断言，而不是仅断言 `unknown field` 前缀）。`TE-J5-02` 的教训正是只匹配通用短语而没匹配具体字段名，或反之用了错误的字段名；两条单统一原则：**断言 400 且响应文本包含本次注入的具体未知字段名本身（如 `unknown_field` 这个字面字段名）**。
    3. **oracle 多腿缺失**：oracle 含「未知字段返回 400」「未知枚举返回 400」「合法表达式 200」三个实质判据，官方 runner 只跑了第 1 腿 `POST /api/expression/validate`。补充探针实测（见 `CORE-API-UNKNOWN-FIELD-01` Round B 施工记录）：
       - 合法表达式 `{"expression":"close > ts_mean(close,5)"}` → **HTTP 200 `{"valid":true}`**（池 A 已成立）；
       - `POST /api/backtest` 若简单塞 `{"definition_hash":"not-a-valid-hash",...}` 但不给必填结构，会先返回 400 `must provide strategy+stock_pool (old format) or strategy_id+universe (new format)`，**根本没测到 `definition_hash` 枚举/格式校验**。正确姿势是先取一份**能通过基础结构校验的合法 `POST /api/backtest` 基座请求体**（`strategy`+`stock_pool` 或 `strategy_id`+`universe` 按现行契约配齐，参考 `TE-J2-*` 已通过用例的合法请求构造），再把其中枚举/哈希字段（如 `fill_timing` 传 `"not_a_timing"` 非法枚举值，或 `definition_hash` 传非法格式）单点改坏，断言返回 400/4xx 且错误点名该字段或非法枚举值，并独立用 psql 核对 `run.backtest_jobs`、`run.parent_jobs`、`run.backtest_results` 行数增量为 0。
    4. `TE-J4-03` 的 `negative_control` 已声明方向：`file="cmd/analysis/handlers_expression.go"`、`apply="修复后去掉顶层严格解码开关后重跑 runner，期望非零"`、`owner="core API（与缺陷修复同批补负控）"`、`status="gap"`（`expected_exit="nonzero"`）。因此接口修复单落地时须提供一个真实的严格解码开关/解码点供此 NC 绑定。

- **③ 要求**：
  1. **`TE-J5-02` 正式计划修订（不改 `oracle`）**：严格按 `reopen_condition` 执行——
     - 先从 `tellurion` 源码（`walkForwardRequestPayload` 结构体及 json tag，`cmd/analysis` 内 grep 核实字段名与必填校验）取得合法字段集 `strategy`/`stock_pool`/`start_date`/`end_date`/`initial_capital`/`walk_forward_params`/`purge_embargo`（`purge_embargo` 非空且合法），构造能正常通过字段解码与业务校验的基座 payload；
     - **未知字段腿**：基座 payload 外加一个明确的顶层未知字段（若继续用 `unknown_field`，则标准库 `DisallowUnknownFields` 报错 `json: unknown field "unknown_field"` 天然同时含 `unknown field` 与字段名 `unknown_field`，`test("unknown_field")` 即成立——这就是 `reopen_condition` 设计「显式加一个名为 `unknown_field` 的未知键」的用意），断言 HTTP 400 且响应含该字段名；在请求前后用 `docker exec tellurion-next-pg-1 psql -U postgres -d tellurion_e2e_38a7ed8b -X -At -c`（或环境提供的 `db-observer`）独立查询相关任务/结果表（先核表所在 schema：`run.*` 而非不存在的 `public.backtest_jobs`）行数，断言前后增量严格 = 0；
     - **合法请求腿**：另发一条合法 payload 断言 HTTP 200 且返回有效报告（核响应含 `windows` 等契约必需字段、非空）；事先在 runner 注释与 PR 说明里写明测试窗锁幂等/冲突语义与窗口隔离方式（例如每次用带 `${RUN_ID}` 派生的独立窗口日期区间或核 `test_window` 锁冲突键，避免重复运行撞 409/锁冲突），并确认合法请求落库行是预期业务产物而非把「未知字段 0 落库」与「合法请求落库」混在同一个行数差里（**先测未知字段腿并独立算 0 增量，再测合法 200 腿**）。
     - 核对后按 YAML 流程把 `availability` 由 `blocked` 正式修订为 `ready`（移除/更新 `blocked_reason` 状态说明，不动 `oracle`/`pass_when`），并在池 A 正式实证。
  2. **`TE-J4-03` runner 三腿正式修订（与 `CORE-API-UNKNOWN-FIELD-01` 状态联动）**：
     - 第 1 腿（未知字段）：`POST /api/expression/validate` body 改为合法算子 `{"expression":"close > ts_mean(close,5)","unknown_field":1}`；在接口未修前该腿预期非零（200 或不含 `unknown_field`），**保持 `known_defect` 与 `fail` 裁决如实呈现，绝不提前摘掉**；接口修复合入并池 A 实测 400 且点名 `unknown_field` 后，走 `CORE-API-UNKNOWN-FIELD-01` ⑤ 的正式修订移除 `known_defect` 并把 oracle 首句「当前实现会返回 200（已知缺陷…）/当前运行不得计 pass」按既有 ⑤ 流程等价化更新为修复后口径（若需改 oracle 文本，须经计划修订评审明确记录，不得偷改）。
     - 第 2 腿（未知枚举）：用合法基座 `POST /api/backtest` 请求体单点改坏一个枚举/格式字段（优先选服务端明确做白名单校验的枚举字段，先用一次只读/负向 curl 实测确认返回 400 且错误串点名该字段/枚举值；前后用 psql 对 `run.backtest_jobs`/`run.parent_jobs`/`run.backtest_results` 做行数快照，断言未知枚举请求 0 新增行）。
     - 第 3 腿（合法请求 200）：`POST /api/expression/validate` 发 `{"expression":"close > ts_mean(close,5)"}` 断言 HTTP 200 且 `jq -e '.valid == true'`；runner 汇总段须同时输出三腿各自的 `http_code`、断言结果与行数前后差，三腿全部满足才 `exit 0`。
     - 顺带补齐 `TE-J4-03` 绑定负控：在接口严格解码开关合入后，于独立 worktree 按 `negative_control.apply` 去掉顶层严格解码开关，重跑修订后 runner 期望非零退出，验证 `status` 可从 `gap` 转 `bound`（若负控绑定字段需改 YAML，走同一正式修订 PR 并写清）。
- **④ 约束与非目标**：不改 `TE-J5-02` 的 `oracle`（`reopen_condition` 明令「不改 oracle」）；不在接口未修前把 `TE-J4-03` 洗成 `pass` 或提前删 `known_defect`；不改 v1.3.1 冻结 `v3-e2e.yaml`/`v3.yaml` 原件与 pin sha；不用 `|| true` 吞掉任一腿的 curl/jq/psql 失败；不对业务库执行任何 DELETE/TRUNCATE/UPDATE 清理测试行（用独立窗口隔离与前后差计数）；不把 `public.backtest_jobs` 这种不存在的表名写进 psql 校验导致脚本报错后静默跳过；本单台账阶段不改业务代码或接口解码逻辑（接口修复归 `CORE-API-UNKNOWN-FIELD-01` 自己的实现 PR）。
- **⑤ 验收**：
  1. 源码核对证据：在 PR 描述附 `walkForwardRequestPayload` 字段定义行号、`POST /api/backtest` 未知枚举校验分支文件:行号，证明请求体字段名与枚举目标真实存在；在池 A 对每条 curl 的原始响应落盘并算 sha256（满足「命令+真实退出码+带 sha256 留存件」三件套）。
  2. `TE-J5-02` 池 A 实证（官方 runner + 独立 verifier 新 `run_id` 新 token 各跑一遍）：
     - 未知字段腿 `http_code=400`、响应点名 `unknown_field`、psql 独立前后快照相关表行数差 = 0；
     - 合法请求腿 `http_code=200` 且响应含有效 `windows` 报告，连续跑两次（官方+verifier）均不因窗口锁误报非预期失败（若同 payload 幂等回放，需断言回放身份一致而非新造重复冲突）；
     - 整条 runner `exit=0`、`status=pass`、`gate_pass=true`。
  3. `TE-J4-03` 分阶段验收：接口修复前，修订后 runner 在未知字段腿如实非零、官方裁决仍 `fail`（diagnostic，`gate_pass=None`）；接口修复合入后，三腿全 `exit=0`（未知字段 400 含 `unknown_field`、未知枚举 400 且错误含目标字段/枚举且 0 新增任务行、合法表达式 200 `valid:true`），按 `CORE-API-UNKNOWN-FIELD-01` ⑤ 摘除 `known_defect` 后正式复跑裁决 `pass`。
  4. **破坏验证（独立 git worktree「改坏→变红→还原」）**：
     - `TE-J5-02`：在 `tellurion` 独立 worktree 对 walkforward handler 的请求解码去掉 `DisallowUnknownFields()`（或改为忽略未知字段继续执行）→ 重跑 `TE-J5-02` 修订后 runner 必须**非零退出**（第 1 腿 400 断言失败），证明「忽略未知字段继续执行」这条 `negative_control.summary` 真被抓红；另做一次把 400 状态码硬改为 200 的变异抓红；随后显式逐文件 `git checkout -- <handler 文件路径>` 还原、`git hash-object` 与 HEAD 一致、`git status --porcelain` 为空、复跑转绿（若正式绑定该 `negative_control`，随正式修订 PR 把其 `status` 从 `gap` 改 `bound` 并填 `file`/`apply`）。
     - `TE-J4-03`（接口修复合入后）：按 `cmd/analysis/handlers_expression.go` 严格解码开关去掉开关跑修订后三腿 runner，预期非零退出；逐文件显式还原并核 `hash-object` 后复跑转绿。
  5. `go test ./internal/repoguard -count=1`、`python tools/check_doc_links.py`（含 `--include-archive`）全绿；业务库 `reference_runs` 全程 =62 不变。
- **⑥ 边界**：core 仓 `docs/TASKS.md` 与正式计划修订 PR 中 `TE-J5-02`（`runner`、`availability`/`blocked_reason` 状态字段、正式绑定后的 `negative_control`）与 `TE-J4-03`（`runner`、接口修复获批后的 `known_defect`/oracle 首句状态更新、`negative_control` 绑定）；接口严格解码实现只归 `CORE-API-UNKNOWN-FIELD-01` 的实现 PR，本单不直接改 `cmd/analysis` 业务源码。契约：若接口严格解码改变对外错误码契约表述，由 `CORE-API-UNKNOWN-FIELD-01` 按 `docs/api-schema.md` 变更触发规则同步，本单无额外 `tellurion-contracts` 变更。

## 二、跨仓指针（不在本仓，勿双写）

| 事项 | 去哪 |
|---|---|
| 六服务各自的就绪门、挂起项与重开条件 | `tellurion-data` / `tellurion-strategy` / `tellurion-risk` / `tellurion-analytics` / `tellurion-orchestration` / `tellurion-broker` 的 `docs/TASKS.md` |
| 契约形状与工具层 | `tellurion-contracts:docs/TASKS.md` / `tellurion-kit:docs/TASKS.md` |
| 文档、ADR 与 NT 侧车升级 | `tellurion-docs:docs/TASKS.md` |
| agent / ui 本仓任务 | 各自 `docs/TASKS.md` |

> 旧的「八、跨仓任务索引」逐条状态快照（多数已过期）随本轮重整移入归档，**状态以各仓台账为准**。

## 三、DDD 边界审查 13 条冲突台账（2026-11-11）

> 来源：`tellurion-docs:docs/design/ddd-boundary-review-2026-11-11.md` §4。**每条都有落点**：要么对应一个六字段任务，要么写明「不改的理由」或「判定不存在」。状态以本表为准；各仓任务细节看对应仓台账。

| # | 冲突（一句话） | 处置 | 落点 | 状态 |
|---|---|---|---|---|
| C1 | agent 三个因子工具打向 core 不存在的端点 | 改代码：显式「未提供」，不补端点 | 跨仓 ADR-041；`tellurion-agent:AGENT-FACTOR-TOOLS-UNAVAILABLE` | ✅ 2026-11-11 |
| C2 | data `db-schema` 的 SPEC-R-02 把因子域 owner 写成 data | 改文档（已改） | `tellurion-data:DATA-FACTOR-OWNER-DOC`（`docs/db-schema.md` §1.3/SPEC-R-02 + `docs/ARCHITECTURE.md` §2.1；收口记录在该仓 `docs/archive/tasks-archive-2026-11.md`） | ✅ 2026-11-11 |
| C3 | `factor_returns`/`ic_analysis` 孤儿表、产物组装静默跳过 | 裁决归 core + 改代码（说明缺失原因） | 跨仓 ADR-038；`CORE-FACTOR-DERIVED-GUARD`（见归档 §二十三） | ✅ 2026-11-11 |
| C4 | core 与 analytics 指标双实现、无权威条款 | 新建 ADR + 漂移检测 | 跨仓 ADR-039；`tellurion-analytics:ANALYTICS-METRIC-DRIFT` | ✅ 2026-11-11（真实 run artifact 腿 ⏸，见 Analytics 归档重开条件） |
| C5 | risk 自持 `Snapshot`，与 `contracts/risk` 双定义 | 改代码：别名引用 contracts | 跨仓 ADR-040；`tellurion-risk:RISK-CONTRACTS-SNAPSHOT-MIGRATION` | ✅ 2026-11-11（真栈 hash 对拍腿 ⏸，见 Risk 归档重开条件） |
| C6 | core `internal/analysisartifact` 生产分析产物 | 保留 + 记退出条件（本轮不改代码） | `CORE-ANALYSISARTIFACT-RETENTION` | ⏸ 挂起（保留期 ✅ 2026-12-15） |
| C7 | core ↔ agent 运行期「双向调用」的文档口径 | 改文档：core→agent 是 HTTP 反代，无领域语义 | `tellurion-docs:DOC-15`（`DOC-CORE-AGENT-PROXY-NOTE`，`docs/REPO-MAP.md` 依赖图脚注；收口记录在该仓 `docs/archive/tasks-archive-2026-11.md`） | ✅ 2026-11-11 |
| C8 | `GET /api/factors/:name` 死链（反代 data 已撤路由） | 改代码：显式退役 | `CORE-FACTOR-DEAD-PROXY`（见归档 §二十三）；UI 消费方登记为 `tellurion-ui:UI-FACTOR-CITATION-RETIRED` | ✅ 2026-11-11 |
| C9 | compose/agent 注释称 `/api/factor/*` 已注册 | 改注释（事实订正） | `CORE-COMPOSE-FACTOR-COMMENT`（见归档 §二十三）+ agent 同批 | ✅ 2026-11-11 |
| C10 | `analysis.benchmarks` 零写者（K7） | 不改（维持挂起，重开=出现写消费者） | `tellurion-analytics` K7 条目 | ⏸ 已挂起 |
| C11 | contracts 版本列 v0.9.0 与 `go.mod` 实测 v0.10.0 不一致 | 改文档（已改） | `tellurion-docs:DOC-16`（`DOC-REPO-MAP-VERSION-CORRECTION`，`docs/REPO-MAP.md` 版本列与推进顺序；收口记录在该仓 `docs/archive/tasks-archive-2026-11.md`） | ✅ 2026-11-11 |
| C12 | `market.index_daily` 由 core 建表（跨 schema 例外） | ✅ 已迁移 tellurion-data（2026-12-13），core 零建表；撤销第三轮裁决 ⑰ | `CORE-MARKET-INDEX-DAILY-EXCEPTION`（见 ODR-080） | ✅ 2026-12-13 |
| C13 | `public.factor_cache` 无写者、表未收尾 | 裁决 + 按需求值实现；表删除另立单 | 跨仓 ADR-037 §6；`CORE-FACTOR-CACHE-WRITER` ✅ 2026-11-12（见归档 §十三）；`CORE-FACTOR-CACHE-RETIRE` ✅ 2026-11-12（删表，见归档 §十五） | ✅ 2026-11-12（实现 + 删表） |

**判定「不存在」的条目**：无。13 条全部有代码或文档证据，无一条因前提不成立而关单。

**清单外的顺手发现**：只登记、不实现；本轮未新增此类条目（如后续发现，追加到本表末尾并标注「清单外」）。

## 四、跨仓批次（X-，本仓为协调伞）

> 这些是**跨多仓的协调批次**，不是 core 单仓施工。本仓台账是总序伞（docs 仓 AGENTS §4 禁止施工单进 docs），故登记在此；**每仓的实际改动落该仓自己的 commit**，按单号串行。批次内各仓的子项在各仓台账以指针引用本批，不双写正文。

> ✅ 2026-11-30 `X-PROBE-CANONICAL-HEALTHZ` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-X-PROBE-CANONICAL-HEALTHZ)。

> ✅ 2026-11-30 `X-COVERAGE-FLOOR` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-X-COVERAGE-FLOOR)。

> ✅ 2026-12-15 `X-CI-RED-UNMASKED-BY-GOVULN` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-X-CI-RED-UNMASKED-BY-GOVULN)。

## 五、W5 起栈追加验收（2026-11-12）

> 目的：验证 `CORE-MIGRATION-REPLAY-GUARD` 的迁移账本在**新镜像 + 空库**上的真实行为（首启记账完整、二次启动零重放），**不复用部署库数据**。

- **隔离方式**：独立网络 `w5net` + 独立卷 `w5-pgdata` + 独立容器 `w5-pg`（`postgres:16-alpine`，库名 `tellurion`）；analysis-service 以 `w5-analysis-1` 单跑。全程不指向宿主机 5432 上的部署库，验收后容器/卷/网络全部删除。
- **镜像**：`tellurion-core:w5-20261112`（`sha256:c745594c1c70...`，由 `Dockerfile.service` 本地构建）。
- **启动前提**（缺一即 fatal，实测踩过）：`BROKER_URL` + `BROKER_CHANNEL=mock` + `BROKER_ALLOW_MOCK=true` + `BROKER_SERVICE_TOKEN`（装配期 GET 对端 `/version` 对拍）、`AUTH_INSECURE=true` + `AUTH_INSECURE_EXPOSURE=loopback-published`、**`RISK_SERVICE_RESOLVE_ENABLED=false`**（否则尝试 POST `http://localhost:8089/api/risk/resolve` 后退出）。
- **首启（空库）**：
  - `select count(*), min(version), max(version), max(applied_at) from core_schema_migrations` → `85|1|85|2026-11-12 15:24:00.889372+00`；与代码侧 `allMigrationStatements()` 条数 **85** 一致（版本 1..85 连续、无空洞、无重复）。
  - 账本指纹摘要 `md5(string_agg(version||':'||checksum, ',' order by version))` = `81dde09be08d9935678748fb789bb0a6`（用于二启对拍）。
  - `/health` → `{"service":"analysis-service","status":"healthy",...}`；日志 `fatal` 命中 0。
- **二启（`docker restart w5-analysis-1`，同卷同库）**：
  - 账本仍 `85|1|85`、`max(applied_at)` 不变、指纹摘要仍 `81dde09b…`；
  - 日志 `Applying migration` 命中 **0** 次、`Analysis Service starting` 2 次、`fatal` 0 次 ⇒ **零重放**；且不是靠整段跳过迁移换来的（账本读取与指纹校验照常执行）。
- **结论**：新镜像首启的账本行数 = 代码实际迁移数，二次启动幂等不重放，`CORE-MIGRATION-REPLAY-GUARD` 在真实镜像形态下成立。同一组证据写入 `tellurion-docs:docs/archive/odr/odr-072-audit-wave5-security-reliability-deps.md` 的「追加验收（2026-11-12）」节。

## 六、v2.0 V-06 / V-08 与依赖 pin 升级（2026-12-01）

> ✅ 2026-12-01 `CORE-V2-KIT-V060-CAPABILITY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-KIT-V060-CAPABILITY)。

> ✅ 2026-12-01 `CORE-V2-V06-OU-CONSUMPTION` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V06-OU-CONSUMPTION)。

> ✅ 2026-12-01 `CORE-V2-V06-PROCESS-PROVENANCE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V06-PROCESS-PROVENANCE)。

> ✅ 2026-12-01 `CORE-V2-CONTRACTS-V013-READSIDE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-CONTRACTS-V013-READSIDE)。

> ✅ 2026-12-15 `CORE-V2-V08-HMM-CONSUMPTION` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V08-HMM-CONSUMPTION)。

> ❌ 2026-12-16 `CORE-V2-V06-GBM-BASELINE` · 关闭为「不做，退回设计澄清」；原文与重开条件见 [归档 §三十三](archive/tasks-archive-2026-12.md#task-CORE-V2-V06-GBM-BASELINE)。

> ✅ 2026-12-01 `CORE-REGIME-TREND-SLOPE-SIGN` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-REGIME-TREND-SLOPE-SIGN)。

> ✅ 2026-12-01 `CORE-REGIME-TREND-BRANCH-SAFETY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-REGIME-TREND-BRANCH-SAFETY)。

> ✅ 2026-12-01 `CORE-RISK-REGIME-REQUIRED` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-RISK-REGIME-REQUIRED)。

> ✅ 2026-12-01 `CORE-RISK-TREND-MULTIPLIER-CAP-ORDER` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-RISK-TREND-MULTIPLIER-CAP-ORDER)。

> ✅ 2026-12-01 `CORE-RISK-STOPLOSS-REGIME-SOURCE-SPLIT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-RISK-STOPLOSS-REGIME-SOURCE-SPLIT)。

> ✅ 2026-12-01 `CORE-TEST-THRESHOLD-FROM-MEASUREMENT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-TEST-THRESHOLD-FROM-MEASUREMENT)。

> ✅ 2026-12-01 `CORE-V2-V43-P1-STAGE-GATE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V43-P1-STAGE-GATE)。

> ✅ 2026-12-01 `CORE-V2-OOS-GAP-ZERO-DIRECT-CALL` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-OOS-GAP-ZERO-DIRECT-CALL)。

> ✅ 收口日期未记 `CORE-V2-V25-P2-SHADOW-CALIBER-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V25-P2-SHADOW-CALIBER-WIRING)。

> ✅ 2026-12-01 `ORCH-V2-V25-P2-SHADOW-SPEC-HASH-PRODUCER` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-ORCH-V2-V25-P2-SHADOW-SPEC-HASH-PRODUCER)。

> ✅ 2026-12-01 `CORE-V2-EV44-2-OOS-REPORT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-EV44-2-OOS-REPORT)。

## 七、V3.0 M1 边界登记（2026-12-07，core 腿；M1 已于 2026-12-07 获用户授权）

> 本段不是新开施工单，而是 **M1 的三条边界**的正式登记：它们决定 M1 出口能走多远，登记在此是为了让后续 agent 不把它们当「顺手能补的缺口」。每条都写明**不做什么**。
>
> 证据：身份缺口那一环已从「代码在 main」升级为「有可复核证据」——[`reports/v2/E-V44-3/real-stack.md`](../reports/v2/E-V44-3/real-stack.md)（六条单元判据逐条 PASS + 真实 PG 落库后 `version_hash` 非空且与契约编码器逐字复算相等）与 [`reports/v2/E-V44-3/baseline.md`](../reports/v2/E-V44-3/baseline.md)（不带 DSN / 带 DSN 两张失败清单 + 13 条 opt-in 跳过项）。代码坐标 `pkg/backtest/strategy_source_identity.go`（`ad2fc53`）。**历史 749 行 `version_hash` 仍为空：只读事实，不得回填。**

> ✅ 2026-12-07 `CORE-V3-M1-DECISION-ID-LEGACY-CANONICAL` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M1-DECISION-ID-LEGACY-CANONICAL)。

> ✅ 2026-12-16 `RISK-V3-M1-RISK-EVENTS-DECISION-ID` · 边界关闭：审计闭环已由 `quant.decision_ledger` + `RebalanceDecision.rejected[]` 覆盖；risk 仓裁决 `risk.risk_events` 不加列（写重开条件）；原文见 [归档 §三十三](archive/tasks-archive-2026-12.md#task-RISK-V3-M1-RISK-EVENTS-DECISION-ID)。

> ✅ 2026-12-09 `CORE-V3-M1-EVENT-KERNEL-ABSENT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M1-EVENT-KERNEL-ABSENT)。

> ✅ 2026-12-15 `CORE-V3-K3-AUTHORITY-SWITCH` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-K3-AUTHORITY-SWITCH)。

### CORE-V3-GENERATIVE-FEATURE-KNOWLEDGE-CUTOFF · 生成式特征的知识截止隔离未触发 [P2] ⏸ 2026-12-09 登记

> 来源：V3 审计偏差 **V3A-06**（12 仓 Go 代码搜 `knowledge cutoff` / `KnowledgeCutoff` / `知识截止` 零命中）。

- **① 目标**：在**引入任何 LLM 生成式特征之前**先把「知识截止隔离 + 标注」立成契约；当前判为**未触发**，只登记重开条件，不提前建设。
- **② 上下文**：core / agent 目前没有任何生成式特征落点；白皮书 §7.2 要求一旦引入 LLM 特征，必须能隔离并标注其知识截止，否则「用未来信息生成的特征」会被当成合法因子进热路径。
- **③ 重开条件**：任一生成式特征要进入特征池 / 策略 / 回测输入之前 —— 先在 `tellurion-contracts` 落生成式特征纯形状（含 `knowledge_cutoff` / 训练语料窗）并发版，core / agent 同批升 pin；**未落契约前不得引入**。
- **④ 约束与非目标（不做什么）**：当前**不实现**（ADR 纪律「未触发不建设」）；不新建表 / DDL；不引入生成式依赖；不把「未触发」写成「已覆盖」。
- **⑤ 验收（可机械执行）**：本条无施工；退出信号 = 生成式特征是否进入特征池 / 热路径（进入即必须先落契约并改本条）。
- **⑥ 边界**：契约形状归 `tellurion-contracts`，生成归 `tellurion-agent`，core 只消费形状。

> **最近复核（2026-12-16）：维持挂起**。主任 2026-12-16 决定继续挂起，不关闭；重开条件（生成式特征进入特征池 / 策略 / 回测输入前先落契约并发版）不变，未触发。

## 八、V3.0 M3 施工单（2026-12-08，已授权）

> 来源：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4 / §6 / §7 / §9（T3 / T5 / T8 / T13 core 腿 / T15 core 腿）；用户 2026-12-08 授权 M3（D-1 控制面归 orchestration、D-4 五维 core 算、D-7 不扩 bundle v1）。三单按 M3a → M3b → M3c 顺序开工，段门不过不进入下一段。

> ✅ 2026-12-08 `CORE-V3-M3A-DUAL-RUN-EXEC` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M3A-DUAL-RUN-EXEC)。

> ✅ 2026-12-08 `CORE-V3-M3B-ACTUAL-EXPECTED` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M3B-ACTUAL-EXPECTED)。

> ✅ 2026-12-08 `CORE-V3-M3-P0C-DRIFT-EVIDENCE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M3-P0C-DRIFT-EVIDENCE)。

> ✅ 2026-12-08 `CORE-V3-M3C-REVALIDATION-SOURCES` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M3C-REVALIDATION-SOURCES)。

> ✅ 2026-12-08 `CORE-V3-M3-EXIT-E2E` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M3-EXIT-E2E)。

## 九、V3.0 M4 施工单（2026-12-08，已授权）

> ✅ 2026-12-08 `CORE-V3-M4-BASELINE-FALLBACK` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M4-BASELINE-FALLBACK)。

> ✅ 2026-12-08 `CORE-V3-M4-E2E` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M4-E2E)。

> ✅ 2026-12-08 `CORE-V3-M4-MODEL-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-M4-MODEL-WIRING)。

## 已知边界长期登记（不计任务、不占施工槽）

> 2026-12-16 主任决定：原 `### CORE-V2-GATES-UNWIRED` 从「挂起 / 施工队列」降级为**已知边界**长期登记。
> 它不再是任务、不列入开放清单；原文、逐条现状与重开条件见
> [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md#task-CORE-V2-GATES-UNWIRED)。

- **`CORE-V2-GATES-UNWIRED`（四条孤立门禁未接线）**：broker `GateForTCA` 已接线 ✅（2026-12-15）；
  data 质量门 `EvaluateQuality` / 一致性审计 `AuditConsistency` 因**质量账本 / 期望集不存在**而
  `not_evaluated`；strategy `EvaluateV2Gate` 因 **`I-V42.P1~P3` 判定口径与 `V2ParameterPackRef`
  生产者不存在**而 `not_evaluated`。
  **纪律**：不接线、不伪造输入；反证用例（`TestQualityGate_NotEvaluatedCannotPass` /
  `TestConsistencyAudit_OneSidedInputIsNotAPass` / `TestV2GateUndecidable`）保持可红。
  **重开条件**：任一门禁接进生产调用点并配「负例必须红」用例；或 data 质量账本 / 期望集落地；
  或 strategy 的 `I-V42.P1~P3` 判定口径与参数包生产者落地。

## 维护本文件

- 新增 task 必须按 [AGENTS.md §8.5](../AGENTS.md) 写全六字段；**六字段里必须显式引用冻结契约的路径与节号**（本代 wave-0 的冻结文本在 `docs/design/qt-decoupling/p0-round2-review.md` §8、`p0-remediation-design.md`、`adr-029-amendment-host-api-v2.md`）。
- 完成即标 ✅（附日期）并移入 `archive/`；本文件只留未完成项。换代时整篇加时间戳归档（`archive/TASKS-YYYY-MM-DD-archived.md`），旧代正文不改写。
- **派工前必须先证伪工单前提**（读码核对 → 不符就停下回报 + 给拆法，不硬做、不扩范围）。
- **执行顺序（偏序，非全序；refactor-plan-review M4）**：硬链 **S-1(QT-60 ✅) → QT-61 → S0（QT-06 → QT-18 → QT-08）→ W0 → S1(QT-05)**；S2 段（QT-17 → QT-07 → QT-19 → QT-09）须在 W0 + QT-05 全绿后；**W1 不依赖 S2**——W0 后即可开工，且 **仅 QT-17 可与 W1 并行**（QT-07/09/19 不与 W1 抢档）；W2 在 W1 后、W3 在 W2 后。同波次内撞文件的按 QT 序号串行，一单一 commit。**W0 完成前不开 W1 的代码单**——否则 artifact 与基准都要重做。
- **冻结 schema 变更评审（硬规则；refactor-plan-review H1）**：凡触碰 `ResultSpec` / `RunSpec` / `SignalSpec` / `docs/SPEC.md` 冻结字段的单，六字段内必须列「**schema 变更评审项 + 需同步更新的 SPEC 节号**」，并按固定顺序执行：**先触发合规测试红 → 更新 SPEC 文本 → 走正式变更评审记录 → 才许合入**；未列评审项的单一律不得改冻结面（含「顺手加一列/加一字段」）。
- **合入门禁（硬约束，不是建议）**：⓪ ~~QT-60 未完成前 QT-06 不得开工~~ → **已满足（QT-60 于 2026-10-20 完成）**，tag 现在可以打在新仓；新增 ⓪' **QT-61 的「gofmt + doc-links」两项绿之前，QT-06 的「两仓 CI 绿」验收不可达**——要么先做 QT-61，要么把 QT-06 验收改成「本次改动相关的 job 绿 + 其余 known-fail 登记」；① **QT-18 未合入 main 前，QT-01 不得合入**——第一个 breaking 就在 QT-01 的 abi v2，护栏不在就会漏；② QT-05 未合入前，QT-07 不得开工；③ QT-07/QT-09 未绿前，不得在任何仓新增跨仓 `replace`（D29 §9 C1）。
- **新需求优先于存量未完成任务**；与旧任务重叠的可合并或直接删除，跨仓迁移的任务条目保留可追溯指针。
- 归档文件的状态标记若与自身完成记录矛盾，**只在文件头加订正说明**，条目正文与标题的历史措辞不改写。
