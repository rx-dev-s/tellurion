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
