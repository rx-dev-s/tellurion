---
status: active
last-verified: 2026-12-15
verified-by: 2026-12-15 `CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE` 立单并补接线/判据（E-V31-2 生产调用点集成判据、E-V31-3 引擎接入点 + run 起点守卫、E-V32-3 判定 not_evaluated；三条的裁决面与单测已在 main，缺的是生产装配；破坏验证三刀真做真还原，见 reports/v2）；此前 2026-12-15 `CORE-TASKS-FULL-ARCHIVE` 台账全量归档（只改文档 + 守卫）：活跃层当时全部 69 条 ✅ 条目原文逐字移入 `docs/archive/tasks-archive-2026-12.md` §三十二（补 69 行检索索引 + 每条 `<a id="task-<ID>"></a>` 锚点），活跃层原位只留一行 ✅ 指针（收口日期 + 锚点）；69 条里含相对链接的按 `docs/` → `docs/archive/` 重算层级、`docs/archive/README.md` 索引补登；活性守卫 `internal/repoguard/tasks_census_test.go` 由「活卷 `###` ≥40」改为「活卷 + `docs/archive/tasks-archive-*.md` 的 `###` 合计 ≥40」（census 仍只解析活卷；归档目录为空或任一归档零条目即红），补解析器单测 4 条 + 两条破坏验证（清空活卷 ⇒ 红、归档解析失效 ⇒ 红，独立 worktree 真做真还原）；`check_repo_autonomy.py` 的 `KNOWN_GAPS`（core R3 → `QT-08`）仍能命中活卷 `## 维护本文件` 的执行顺序行，脚本零改动；此前：2026-12-15 `CORE-V2-GATES-UNWIRED` 的「agent 表达式对拍未验证」收口（重开条件 ②「落 core 快照对拍」成立：core 新增 `cmd/analysis/expression_snapshot_dump_test.go` 快照生成器；快照落 agent `pkg/ai/gene_pool/testdata/`，agent 侧两条对拍腿由 SKIP 转常态执行，`tools/core_snapshot -check` 增加算子名单过期报警（CI 已在跑）；破坏验证三条真做真还原；两条 not_evaluated 门禁与其余三处接线状态不变，本单整体仍 ⏸）；此前：2026-12-15 `CORE-NT-K15-RERUN-RC10` 收口（5a：三处 pin 升 rc10 + README/engine.py 版本口径，105 条破坏性变更逐条判定 = 不适用 101 / 实测无差异 4 / 改代码 0，同一 catalog 与 RunSpec 下 rc9↔rc10 侧车载荷归一化随机 `run_config_id` 后逐字节相同；5b：用 rc10 侧车在自建 PG 17 + 仓内 CI 合成 fixture 上重跑 `dualrun -gate` 双腿 bh/quarterly 均 exit 0、六项阈内、mismatch=0、两侧确定性腿一致；`CORE-NT-K15-RERUN-RC9` 按其「pin 变动」触发条件由本单接续收口，挂起计数行 §一 10→9 / 合计 13→12）；此前：2026-12-15 `CORE-V2-P1A-DATA-VERSION-READSTATUS` 收口（ADR-043 D2 派生口径写进 DTO 注释 + 三条冻结守卫：读面 15 键、旧 run 不派生标记、`RunProvenanceRecord` 列集 20 列；wire 形状与三态日志零变化，两道破坏验证在独立 worktree 真做真还原）；此前：2026-12-15 `TASKS-SWEEP` 台账巡视（只改文档）：DD-10 下游两项 `X-ANALYTICS-REGIME-ROUTE-MISSING-KEY` / `X-AGENT-REGIME-SAMPLE-STALE` 按归属仓已收口事实移入 `docs/archive/tasks-archive-2026-12.md` §三十一，活跃层只留未完成；`CORE-AI-GEN-WASM-CARRIER` 标题按正文订正（C3 已于 2026-12-12 ✅）并把状态由 `⬜` 改 `⏸`（唯一剩余为 ⑤ 压测票池受数据面限制），挂起计数行同步为 §一 10 / §六 1 / 合计 13；未改任何业务代码；此前：2026-12-14 `X-QA-AGENTIC-OPS` 收口 P1/P3 主体（P1 两个 infra 仓 PR 已合并、TF `Apply Infrastructure` run `49263176934` success，仅剩宿主 `kubectl apply` 引导待人工；P3 kit `v0.9.0` 已发版 `cc5f9da`，core `813a9dd` + agent / data / risk / strategy / broker / orchestration / analytics 逐仓接线一仓一 commit，判据 = 响应头 `X-Trace-ID` 等于入站 traceparent 的 trace_id，破坏验证各自真红真还原；core 回测与下单链路补业务 span `bd4cf06`；P3 部署面 `k8s-gitops#3` 合并 `e80b317`（八服务 OTEL_* env + V3 语义探针 CronJob）；P4 仪表盘 `k8s-gitops#2` 合并 `2e799a2`；剩余飞书中继 / worker span / UI 浏览器侧三项各有阻塞）；此前：2026-12-14 `X-QA-AGENTIC-OPS` 登记 P0–P4 进展（P0 devkit 技能 `fc5afd6`；P1 观测栈两个 infra 仓 PR 已开未合：`homelab-terraform#1` / `k8s-gitops#1`（含 P4 三条黑盒探针 `09485c6`）；P2 网关 devkit `f07830d`；P3 kit `otel` 包 `68f387f`，跨仓接线 blocked 于 `v0.9.0` tag）；此前：2026-12-14 `X-QA-AGENTIC-OPS` 登记 P0/P1 进展（P0 devkit 技能 `fc5afd6`；P1 观测栈两个 infra 仓 PR 已开未合：`homelab-terraform#1` / `k8s-gitops#1`；P2 网关落 `tellurion-devkit/cmd/qa-ops` 代裁）；此前：2026-12-14 新增跨仓伞 `X-QA-AGENTIC-OPS`（QA 环境智能体运维：观测层 / 只读 MCP / 白名单写网关 / OTel 埋点，对应 ADR-054；只立单、未施工）；此前：2026-12-13 ODR-078 D5 收口（票池来源**结果级**标注：contracts `v0.34.0` 新增 `engine.UniverseProvenance` + `BacktestResponse.universe_provenance` 可选指针字段；core 在 run 起点落定、写路径 `buildBacktestResponse` 与内存读路径 `ResponseFromState` 同源取 `BacktestState`；无日历 ⇒ `pool_source=current` + `degraded` + `reason`，有日历 ⇒ `point_in_time` 并实数 `windows`/`delisted`/`uncovered`；证据 = `pkg/backtest` 5 条用例绿、`SKIP_DB_TESTS=1` 下 `pkg/backtest`/`e2e/guard`/`internal/repoguard` 全绿、3 条破坏验证（`%TEMP%` 隔离副本）各自变红后弃副本、`python tools/check_contract_pin.py` 16 腿全绿；同批订正 analytics 冻结快照第 5 处引用（`internal/orchestrationworker/executor.go` → `metrics`，来自 ODR-078 D2 的 `metrics_basis` 上报，此前该 guard 已红）；此前：2026-12-12 后端测试有效性审计 17 单落地（A1/A2 · B1–B4 · C1–C4 · D1–D5 · E1–E3；core `152ce64`…`3e581e4`，其余 data/risk/broker/orchestration/analytics/agent/kit/strategy 各仓 atomic commit；A2 静态守卫落到 core + 7 个代码仓，contracts/kit/devkit 一次性扫描零命中；四条孤立门禁与表达式对拍按裁决标「未接线/未验证」并登记为 ⏸ `CORE-V2-GATES-UNWIRED`；施工记录与逐单证据见 `docs/archive/tasks-archive-2026-12.md` §三十）；此前：2026-12-09 V3 测试计划覆盖补齐轮（G2/G6–G11 共 29 条用例落 `docs/test-plans/v3.yaml` v0.2.0；两条新 devkit 探针；TP-G4-05 破坏点订正；证据 `%TEMP%/v3runs/20261209T1115Z-v3-353f338/report.md`）；此前：2026-12-08 V3.0 M4 全面收口轮（三条既有红收口：E-V44-3 维持 absent 但理由重登记 + 新增 `reports/v2/E-V44-3/mutation.log` 与 `COVERAGE.d` 登记（`[R]` 四要素齐）；`docs/TASKS.md` §八 census 行补 `§八 0`；core 真库腿 `-tags=integration ./pkg/storage/... ./pkg/backtest/...` 在隔离库 `tellurion_core_m4_test` 全绿；`cmd/analysis` 测试侧 `gin.SetMode` 数据竞争按 AUD-12 既有规则清除（16 个测试文件删冗余调用，`TestMain` 保留唯一一次写）后带 DSN `-race` 复跑绿）；此前：2026-12-07 V3.0 M1 core 腿边界登记（§七 三条：`CORE-V3-M1-DECISION-ID-LEGACY-CANONICAL` / `RISK-V3-M1-RISK-EVENTS-DECISION-ID` / `CORE-V3-M1-EVENT-KERNEL-ABSENT`；证据 `reports/v2/E-V44-3/real-stack.md` 六条判据全 PASS + 真实 PG 落库 `version_hash` 与契约编码器逐字复算相等，`reports/v2/E-V44-3/baseline.md` 两张基线清单（不带 DSN 3 包 7 条全为缺 DSN 的 fail-loud；带 DSN 0 红、13 条 opt-in 跳过）；`go build`/`go vet` exit 0、`gofmt -l` 空）；此前：2026-12-01 kit `v0.6.0` + contracts `v0.13.0` 双 pin 升级与 V-06.P3/P4/P5 落地（判据 `TestProcessConsumption` / `TestEstimateUnavailable` / `TestProcessProvenance` 真跑绿，能力收紧回归 `TestLegacyServiceTokenIsRejectedByParseServiceToken` 绿，全仓 `go build`/`go vet`/`go test` 绿；`CORE-REGIME-TREND-SLOPE-SIGN`（DD-10）同日修复并补方向可达判据）；此前：2026-12-01 I-V17.P7 决策时点价捕获落地（E-V17-4 绿、4 条破坏验证红/还原绿、design 计数 260/155 自洽；实盘账本写点按裁决挂起为 `CORE-V2-V17-ARRIVAL-LEDGER-WRITE`，重开条件 = X6c）；此前：2026-12-01 V2.0 W0 core 侧 14 条落地（`3162b50`…`191015f`，判据 15 条全绿、破坏验证 12 条真做真还原、覆盖率 69.2% ≥ 67%；唯一红为 `e2e/tests` 两条外部栈数据前置缺失，已逐条写明不声称通过）；此前：2026-12-01 `CORE-V2-P1A-DATA-VERSION-READSTATUS` 按 ADR-043 改判（状态不落冻结读面，由内容指纹/版本派生；原「加列 + 第 16 键」作废，改立派生口径 + 两条冻结守卫）；此前：2026-11-30 订正 `CORE-V2-P1A-REPLAY-BITWISE`（真栈复跑 114 vs 108 笔的根因 = `pkg/strategy/expression/risk.go` top-N 的 map 序 + 无平手裁决，与 seed 无关；删掉引擎墙钟播种、补默认路径 3 连跑用例、原结论范围收窄，破坏验证红/逐字节还原绿）；此前：2026-11-30 W7 总验收收口 `CORE-AUDIT-FULLSTACK-2026-11`（对齐门 bh/quarterly 双腿 exit 0；破坏验证三腿改坏必红/还原必绿；五角审查 core 侧 21 条发现重核无悬空项，新发现 R1 登记不修复）+ 7 条 ⏸ 重开条件复核（全部仍不成立，逐条证据见 `reports/test-2026-11-30/summary.md` §7/§8）；此前：2026-11-30 收口 `CORE-BACKTEST-ASYNC-WRITETIMEOUT`（长任务载体选异步，同步腿单请求写截止时间延长 `cd02b6c`；真栈 300 只 × 20 日 HTTP 200/144.7s）、`X-PROBE-CANONICAL-HEALTHZ`（compose ai-service 探针改 `/healthz` + 护栏）、`X-COVERAGE-FLOOR`（11 个有测试的仓逐仓核销）；此前：2026-11-30 立单 `CORE-BACKTEST-ASYNC-WRITETIMEOUT`（同步回测 60s `WriteTimeout` 致大池长区间 EOF；实测 300 只 × 11 日 66.4s，判据 300 只 × 20 日不 EOF）；此前：2026-11-30 迁入并收口 `CORE-XREPO-MIGRATION-023-COLDSTART`（迁移器加 advisory lock `8e6bdec`，去锁稳定复现 pg_type 唯一键）；此前：2026-11-30 真栈跨仓验收收口（`CORE-V2-P1A-SNAPSHOT-ASOF-NOT-IDENTITY` ✅：data `c0aa3c8` 修复后同一请求连跑两次均 200/completed，`dataset_snapshot_hash=363e2c72…` 两行一致）；此前：2026-11-30 真栈跨仓联跑取证（core `6cf6d381…` == data `6cf6d381…`，六分量一致；同请求二次 500 立单）；此前：2026-11-30 v2 P1a② 收口三单（`CORE-V2-P1A-DATASET-HASH-PARITY` core 腿 `78816ff` / `CORE-V2-P1A-RESOLVE-AUTH` `ee4b2af` / `CORE-V2-P1A-ENGINE-VERSION-STAMP` `f41d7e3`）；此前：2026-11-30 v2.0 门禁立单并按 ODR-075 落四条裁决（C-2 入 hash ⇒ P1a② 拆为 `CORE-V2-P1A-DATA-VERSION-WIRING`（填空）+ `CORE-V2-P1A-REPLAY-BITWISE`（重放证据）；C-1 接线 ⇒ P1a④ 转 ⬜；P1c 归 analytics；ADR 只起草 ① 并推进 Accepted（授权代裁）；施工顺序 C-2 → C-1；P1c 退市证据 / P1d ⏸ / P2a ⏸ 见 §一 末「v2.0 门禁任务单」）；`CORE-BACKTEST-ENGINE-SPLIT` 的作废标记由 ✅ 改 ❌，原文与裁决原样保留）；此前：2026-11-13 九条挂起裁决 · core 侧落账——`CORE-STOCKSTATE-DISPOSITION` 退役 / `CORE-DEAD-PACKAGE-DISPOSITION` 交易三包退役 / `CORE-TEST-EVIDENCE-VERSIONED` CI artifact / `BROKER-LIVE-LOOPBACK-GUARD` 保持 Warn 并成文 / `X-CI-WINDOWS` 交叉编译门（五条原文与施工记录移入 `archive` §二十七）；`CORE-BACKTEST-ENGINE-SPLIT` 裁决不做（原文保留在本文件、标 ✅ 作废，引擎代码零改动）；2026-11-13 五角审查立单 → 同日施工收口 10 条并归档（档 3 四条 / 档 4 四条 / 档 5 两条，正文与施工记录逐字移入 `archive` §二十六；`CORE-S1-EXIT-EVIDENCE` 按主任裁决落 ⏸；`X-COVERAGE-FLOOR` / `X-CI-BASELINE-PIN` / `X-PROBE-CANONICAL-HEALTHZ` 标注 core 腿已落、留伞待对侧仓）；2026-11-13 五角审查立单（只立单不施工）——档 2（产品设计）新立 `CORE-S1-EXIT-EVIDENCE` ⬜ 与 `CORE-STOCKSTATE-DISPOSITION` ⏸；档 3（实现）新立 `CORE-REPOGUARD-HANDLER-WIRED` / `CORE-DATA-URL-SINGLE-DEFAULT` / `CORE-API-V1-INDEX` / `CORE-BACKTEST-REQUEST-UNION` ⬜、`CORE-BACKTEST-ENGINE-SPLIT` / `CORE-DEAD-PACKAGE-DISPOSITION` ⏸，并新增 §四 跨仓伞 `X-PROBE-CANONICAL-HEALTHZ`；档 4（测试）新立 `CORE-E2E-FAIL-LOUD` / `CORE-INTEGRATION-TAG-CI` / `CORE-COVERAGE-FLOOR` / `CORE-TEST-HERMETIC` ⬜、`CORE-TEST-EVIDENCE-VERSIONED` ⏸，§四 伞 `X-COVERAGE-FLOOR` / `X-CI-BASELINE-PIN` / `X-CI-WINDOWS`；档 5（文档与代码一致性）新立 `CORE-OPENAPI-MEASUREMENT-INDEX` / `CORE-CONTRACTS-DIR-NAMING`；此前：2026-11-11 全面审查 W7 台账立单（A5 授权）——§一 新立 12 条 core 六字段单（`CORE-PG-BACKUP-DR` / `CORE-CI-IMAGE-GATE` / `CORE-REDIS-EXIT` / `CORE-MIGRATION-REPLAY-GUARD` / `CORE-K8S-EXIT` / `CORE-DEAD-PROXY-SCREEN-VERIFY` / `CORE-CI-ARCHIVE-LINKS-FIX` / `CORE-DEPLOY-DRIFT-PARAM` / `CORE-RUNNER-FLAKE-RESIDUAL` / `CORE-FEE-ROUNDING-ASSERT` / `CORE-RESULT-RETENTION` / `CORE-REFS-TRAILER-RULE`），新增 §四 5 条跨仓批次伞（`X-DEP-BUMP-CONSUMERS` / `X-AGENTS-DEPENDENCY-TABLE` / `X-CI-RACE-STATICCHECK` / `X-PROBE-NAMING` / `X-LOW-CLEANUP`）；证据坐标引 ODR-068~073（`tellurion-docs:docs/archive/odr/`）；本轮只立单不修复，施工另逐单授权；2026-11-11 DDD 边界审查落单（新增 §三 13 条台账；新立 `CORE-FACTOR-DERIVED-GUARD` / `CORE-FACTOR-DEAD-PROXY` / `CORE-SPEC-FACTOR-ENDPOINTS-STALE` / `CORE-COMPOSE-FACTOR-COMMENT` / `CORE-ANALYSISARTIFACT-RETENTION` / `CORE-MARKET-INDEX-DAILY-EXCEPTION`；跨仓裁决 ADR-038~041）；2026-11-11 `CORE-FACTOR-CACHE-WRITER` 裁决（ADR-037：`factor_cache` 是分析上下文的读模型，owner=core、形态=消费点按需实时，不新增数据库写者；否决 core 预热作业与归 data，四条落地卡点与重开条件已写入任务单，本轮不实现）；2026-11-11 本地编排收敛为单一 `docker-compose.yml`（撤销 QT-79 代裁 `D-DEPLOY-1 = A`，见归档 §二十三 `CORE-COMPOSE-UNIFY`）：默认 4 服务 + `--profile full` 4 服务、broker 进默认栈、数据库走宿主机原生 16.15、e2e 高额度改命令行 env；2026-11-11 登记 `CORE-RISK-REMOTE-FALLBACK-DEAD`（`risk_service.url` 的三处远程回落恒不可达，本轮只文档化：`config/analysis-service.yaml` 注释 + `docs/SPEC.md` §主要配置段 写实，代码零改动，待裁决删 or 接线）；改写 `CORE-BROKER-STARTUP-PRECONDITION` 的前提（实测三种编排都没给 core 注入 `BROKER_URL`，先后顺序问题排在接线之后）并给 `CORE-BROKER-RUNTIME-RECHECK` 补行号；2026-11-10 data-service 部署面收口（compose 改跨仓镜像 + `DATABASE_URL`/`DATA_MARKET_SCHEMA`，e2e 删死覆盖，k8s configmap/deployment 补 schema 与 DSN，`check_deploy_consistency.py` 新增 5e + 跨仓读取点；checker `exit 0`，四条破坏验证真做真还原；Docker daemon 不可达，未跑容器腿）；2026-11-10 晚 `QT-32` 真资产服务端到端取证（新增 opt-in `cmd/analysis/wiring/strategy_asset_live_test.go`：对真 `assetservice` 进程走 create → source → 登记 artifact → validate → promote(`X-Actor`) → `promotions` 审计读 → `CheckStrategyRef` 放行 `{id}@{v1}` 与 latest；拒绝两条真实路径 = v2 版本 hash 404 `strategy_not_found` / v2 artifact hash 409 `strategy_not_promoted`；`ASSET_SERVICE_URL=http://127.0.0.1:18090 go test ./cmd/analysis/wiring -run TestStrategyAssetGate_LiveAssetService -count=1 -v` PASS，未设 env 时 SKIP；破坏验证把状态位判定临时 `&& false` ⇒ 红，按备份还原本文件 `sha256=E2CBBAC6…712DFF4A` 一致、复跑绿）；2026-11-10 有库腿实测 + `QT-82` 收口（独立 PG 16.15 `:5433` 库 `tellurion_core`：先补 `NewPostgresStore` 运行时迁移、再按序 psql 应用 `migrations/0000000{1,2,3}/up.sql`，`pkg/storage` 11 条有库用例全绿；`pkg/marketdata` 3 条 / `pkg/backtest` 1 条 / `pkg/expression` 1 条原因 `ohlcv_minute`、`market_activity`、`stock_sector_map` 已随数据面退役且全仓无 DDL 而红，裁决 ①a 后新增 `pkg/testenv/market_tables.go` 形状镜像夹具并接入三处测试，5 条全绿（`EXIT=0`），破坏验证删表 + 撤夹具 ⇒ 重回 42P01 红、还原后复绿；`docs/SPEC.md` §数据归属 与 `AGENTS.md` 第 3 条已写跨仓只读表清单）；`QT-32` K11 执行侧闸门（2026-11-10：`strategy_ref` 非空先在资产服务过「`status=promoted` + promote 审计留痕」闸门，同步 handler / worker 旁路 / provenance 身份覆盖三处落地，空 ref 内置路径逐字节不变；三条破坏验证真做真还原、`gofmt -l` 空、`go vet ./...` = 0、`go test ./... -count=1` = 0（ok=70）；strategy 侧读面 `SVC-STRAT-G3-B` 同步 commit `92573b5`）；`QT-32` 收口（2026-11-10 晚：dsl 载体 promote 代裁 B = 不开放无 artifact 载体的版本级 promote，strategy `Promote` 对 builtin/dsl/external 显式 400 `unsupported_carrier` + 两条测试腿 + 破坏验证真做真还原；core 侧闸门无需改动——这三类版本 resolve 恒 404、不会被假放行；`tellurion-strategy` 全套 `gofmt -l` 空 / `go vet` = 0 / `go test ./... -count=1` = 0）；`QT-78` 收口（2026-11-10：真栈真 run `203ae0a198dd02f0530aeb70dfc0c036` 产出 portfolio-snapshot / factor-exposures 两类载荷且 hash 非空、analytics 两条归因恒等式 |Δ|=0、删持仓反证腿真跑出 409 `missing=holdings`；同批修掉「收尾强平清空期末持仓」与「发布期误读引擎级因子缓存」两条生产路径缺陷，`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-AI-RETIRE` 收口（2026-11-10：七表 DDL/索引/读写实现/启动 seed 清零，当场实测 ①写点 6→0 ②seed 3→0 ③DDL 7→0；core 新增 `internal/repoguard/storage_ai_tables_retired_test.go` 三条反向护栏 + agent 侧缺表尝试，三处破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-RISK-G3` 跨仓收口证据（2026-11-10：core 侧新增 `pkg/risk` 新旧限额对拍测试；真 PG + 真 risk 进程的告警投递演练跑出真实行、停服后 outbox 转 `failed/attempts=3` 不静默丢；演练痕迹已清、生产代码零改动）；`SVC-CORE-AN-RETIRE` 收口（2026-11-09：归属裁决 = 保留并冻结；生产侧 import 冻结为 3 条、repoguard 新增/减少均红、破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-RISK-RETIRE` 收口（2026-11-09：14 个 `risk_manager.*` 读点归零、5 个 `alert.*` 阈值改代码常量、`resolve_enabled` 出厂 true、新增 `pkg/risk` 快照换算与 wiring 装配测试、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-STRAT-RETIRE` 收口（2026-11-09：三条 grep 生产侧归零 0/0/0、删 DDL / storage 5 方法 / `pkg/strategy/db.go` DB 腿、新建退役护栏 + 两条破坏腿真做真还原、`go build/vet/test ./... -count=1` 全 0）；`SVC-CORE-RUN-RETIRE` WF 半边收口（2026-11-09）；`SVC-CORE-DATA-RETIRE` 收口（2026-11-08：④ 四条 grep 生产侧归零 0/0/0/0、新建退役护栏 + 破坏验证真做真还原、`go build/vet/test ./... -count=1` 全 0；库侧用例因未设 `TEST_DATABASE_DSN` 按既有约定 skip）；`SVC-DEPLOY-01` 收口（2026-11-08：聚合 compose 栈 `up -d --build --wait` EXITCODE=0、7/7 容器 healthy；同轮修 `strategy` 缺 `JWT_SECRET` 的启动闸缺陷；宿主机 PG 占 5432 ⇒ postgres 宿主端口用临时 override 5433，已在正文如实登记）；跨仓补裁 #11~#13 落档（2026-11-08）；QT-77 结案（2026-11-07 晚：真 PG + 真服务补齐风险 resolve 200 / data ingest 200 / 无 token 401 与空 token 破坏腿；同批在 risk 修 PG approve 撞主键缺陷，见 QT-77 ⑥/⑥b/⑦）；QT-51 收口合入（2026-11-07：`task/qt51-execution-port` rebase 到本地 `main@b3f100e` → 唯一冲突 `docs/TASKS.md`（保留 main 侧）→ ff merge `a2e388a`；回滚点 tag `archive/qt51-execution-port`；四道门禁真退出码全 0、`ok`=70 / `FAIL`=0；等价性摘要 `60a2713b…` 与归档报告同值；破坏验证真做真还原）；第五轮·ADR-036 并行服务化 MVP（2026-10-26：六仓=服务、G0/G1/G2 并行、G3 切读串行、旧实现退役总单）；第四轮·目的对齐审计（2026-10-26，见 `docs/design/qt-decoupling/purpose-alignment-audit-2026-10-26.md`；不改既有单状态，只加审计指针）。第 4 代换代（2026-10-20）；**2026-10-20 补分仓批次（ADR-D29 / QT-05~09）与改名批次（ADR-D30 / QT-60）**。来由：ADB-029 abi v2 裁决（D24/D25/D26/D28）+ P0 第二轮深度审查（`docs/design/qt-decoupling/p0-round2-review.md`，N1~N9）。本代 30 张新工单**全部可追溯到设计文档的具体节**（无一条来自猜测）；第 3 代 6 项（DBT-13~18）经前提复核后原样延续。第 3 代正文已归档到 `archive/TASKS-2026-10-20-archived.md`。**2026-10-21 任务台账批量重分布**：QT-05 主单 → `tellurion-contracts`（kit 腿拆 QT-05-B → `tellurion-kit`）、QT-17 → `tellurion-agent`、QT-40~45 + QT-41b → X 线 6 个服务仓（各自 `docs/TASKS.md` 正式六字段单，「占位仓不写正式任务单」旧约定作废）、QT-61 按腿拆分登记（agent/ui 各留本腿记录，core 本文件为完整四腿权威版）；本仓台账收缩为**总序 + 指针**，迁出单正文不镜像。**2026-10-23 B6**：QT-10/11/22 落点已核（只加「落点已核」注记，不改六字段语义），W1 七单仓归属见 `docs/design/qt-decoupling/w1-repo-ownership.md`。**2026-10-23 C1**：QT-07 S2 ①~⑤ 与 QT-09 ①~⑤ 落地（双仓 tag、pin/仓边护栏 18 腿、契约语料 33 条三侧自检、`make contracts-conformance`）；⑥ S3 仍等 QT-50 + QT-17。**2026-10-25 B6-1**：QT-07 ⑥ **S3 结案**——agent 侧已删 `replace tellurion => ../tellurion`（三查：零 import / `go.mod` 无 require 无 `=>` / CI 不 checkout core），core 侧同批清空两条为它开的过期容忍（`check_contract_pin.py` 的 `LOCAL_REPLACE_WHITELIST` 清空 + `check_repo_autonomy.py` 的 `KNOWN_GAPS` R1 行），夹具腿翻成「不在白名单 → 红」；18 腿自证、9 pin 实扫、12 仓全量三查全绿，取证与破坏验证见 QT-07 ⑥ 结案两条。**同日 裁-17**：B6-2「服务间凭证传递」的派工前提经源码实测订正为三条面（只有 `core→risk` 与 `analytics→上游` 是真 401；本仓 `authz` 不管读面；compose 里 `data-service` 未接 `JWT_SECRET`；`tellurion-data` 那四条路径没进策略表 ⇒ 403，token 不解决）—— 0 代码，落 QT-50 未落第 5 条。2026-11-12 `CORE-FACTOR-CACHE-WRITER` 按 ADR-037 D2 实现收口（run 级按需求值 + 门禁只读 run 级物化；`public.factor_cache` 标为退役遗留表，删表与读面清理另立 `CORE-FACTOR-CACHE-RETIRE`）；`CORE-REDIS-EXIT` / `CORE-BACKTEST-RANGE-COVERAGE` / `CORE-BACKTEST-OPS-TEXT` / `CORE-FACTOR-CACHE-RETIRE` 同日收口并归档；2026-11-12 `CORE-MIGRATION-REPLAY-GUARD` 收口（迁移改为「每条一事务 + 账本 `core_schema_migrations`（版本 + 指纹 + 应用时间）」：已应用同指纹跳过，指纹不符或账本领先于代码拒绝启动，存量库首次接管重放幂等 DDL 并记账；集成用例覆盖半途失败、重启续跑、接管与拒绝启动）；2026-11-12 `CORE-CI-ARCHIVE-LINKS-FIX` 收口（归档层 60 条相对链接补层级、2 处失效配置引用加「已删除」注记；`check_doc_links.py --include-archive` 由 60+2 条红转绿，两条破坏验证真做真还原）；2026-11-12 `CORE-STRATEGY-SCREEN-FALLBACK-DEAD-UPSTREAM` 按裁决 B1 收口（`value_screen` 多票删死腿、改为可诊断 `contracts.ErrDataGap` ⇒ 逐日 `data_gap_skipped`、终态 `invalid`；`multi_factor` 只删死腿、控制流不变；`retiredUpstreamAllowlist` 归零 + 4 条正向对照；真验红：改前同一引擎用例 `completed`、改后 `invalid`）。2026-11-12 `CORE-STRATEGY-MULTIFACTOR-PSEUDO-VALUE` 收口（本地价量路径的 `valueScore` 实为价格区间，裁决选 ②：价值维度缺席、quality/momentum 重归一化，Factors/Metadata 标记可追溯）；同批 `CORE-STRATEGY-SCREEN-LOCAL-VALUE` 立单（C 方案，值维度读路径 `pkg/storage/daily_basic.go` 已就位：PIT `trade_date <=` 取最近一条、`pe_ttm`→`pe` 回退且来源可见、市值万元→元单点换算、NULL = 该票当日不参与筛选；映射单测 + 真库反例绿）；2026-11-12 `CORE-STRATEGY-SCREEN-LOCAL-VALUE` 收口并归档（C 方案落地：run 内 daily_basic 快照 + fundamentals ROE，`pe<=`/`pb<=`/`roe>=` 单多票统一生效，零覆盖与 <50% 低覆盖按 B1 报 `ErrDataGap`，provenance 暴露 `pe_source`/覆盖数；commit `1317934`、`de85f71`）；2026-11-12 `CORE-CI-IMAGE-GATE` 收口并归档（CI 新增 `image-build` job 真跑 `docker build -f Dockerfile.service .`，检查器补 compose build 面与 `go build ./cmd/xxx` 目标目录两项静态检查；破坏验证改坏构建目标 ⇒ 检查器 exit 1 + 真构建 exit 1，还原后 SHA256 一致；commit `dd5a98f`）；2026-11-12 `CORE-K8S-EXIT` 收口并归档（7 份清单移入 `deploy/k8s/archive/`，检查器加「活跃层必须零清单」守卫、退役态明说跳过范围；12 仓 grep `kubectl apply`/kustomize/helm 零命中；破坏验证放回一份清单 ⇒ exit 1、删除后 exit 0；commit `480aab9`）；2026-11-12 `CORE-REFS-TRAILER-RULE` 收口并归档（`Refs:`/`Reviewed:` 改可选、任务号可追溯仍为硬约束、不回填历史；取证按实测订正为「少数带 trailer」并写入 AGENTS；commit `cca11ec`）；2026-11-12 `CORE-RESULT-RETENTION` 收口并归档（明细 90 天 / run 级汇总与 provenance 365 天 / 被引用的结果永不删；时间基准 `finished_at`、清理留 `detail_purged_at`、引用判定按真实表且拿不准即保留、运行中跳过、逐 run 事务 + 幂等 + dry-run；commit `f50affe`、`1d07a39`、`5af46cb`）；2026-11-12 `CORE-RISK-REMOTE-FALLBACK-DEAD` 收口并归档（裁决 = 删：删三处恒不可达的 HTTP 回落与 `risk_service.url`，无 RiskManager 即 fail-closed；AST 护栏 + 三条 fail-closed 行为腿、破坏验证真做真还原；commit `5729395`）；同日 `CORE-RISK-CREDENTIAL-PATH` 三态鉴权真跑取证（无 token 401 / viewer 403 / service 200，隔离实例、凭证不入库；commit `a916a51`）；`X-PROBE-NAMING` 收口归档（data 摘 `/health` 别名后 e2e 复验全绿）；`CORE-ANALYSISARTIFACT-RETENTION` 复核 T1 未触发（commit `ee9a8cf`）；台账口径订正：挂起 23 条中 core/risk 两条 CREDENTIAL-PATH 为同一缺口两侧；2026-11-12 `CORE-AUDIT-FULLSTACK-2026-11` 全栈运行时验收（复用运行中的 `--profile full` 栈：8/8 健康、开放态鉴权、数据面读写、momentum / multi_factor / value_screening 三策略 completed、UI 四路由渲染通过；4 项未覆盖各有原因，W1~W7 未完成，保持 🔶）；2026-11-12 `CORE-BROKER-STARTUP-PRECONDITION` 收口归档（文档腿补齐：deploy README 启动前置 + 三类失败原文、runbook 补 `wait-for-deps` entrypoint 阶段；k8s 腿随 `CORE-K8S-EXIT` 退役消失；隔离容器真跑 broker 不可达 ⇒ exit 1 且点名依赖）；2026-11-12 四条 X 伞逐仓只读复核：`X-DEP-BUMP-CONSUMERS`（kit pin **6 仓**均为 `v0.5.0`；broker **未引入 kit**、不是 pin 落后；7 仓 pgx `v5.11.0` / go `1.26.11` + `govulncheck` 门，本轮独立复跑 EXIT=0）、`X-AGENTS-DEPENDENCY-TABLE`（6 仓 AGENTS §4 与 `go.mod` 一致；broker 未引入 kit）与 `X-LOW-CLEANUP`（5/5 腿）关账归档；`X-CI-RACE-STATICCHECK` 收口归档（7/7 腿：CI 步骤 8/8 + ui 构建门；AGENTS §2 覆盖面 data `8bc33e8` / strategy `4839b54` / risk `b79de84` / orchestration `37349eb` / analytics `6f05d20` / contracts `4fdcb53` / broker `984646e`，逐仓只读核对与各自 `ci.yml` 一致）。2026-11-12 新登记 `CORE-BENCH-CALENDAR-FIXTURE`（⏸：`BenchmarkBacktest` 缺交易日历、一跑即 fail；重开 = 提供 fixture 或改用合成日历）；同日 W3 回测审计实跑后新登记 `CORE-LISTING-SEED-UNWIRED`（⏸：上市日历种子无生产调用者 + 偏差标记未实现，幸存者偏差修正在真实路径未生效）与 `CORE-CI-DB-LEGS-SKIPPED`（⏸：CI Test job 无 PG/DSN，PIT 与迁移账本用例长期 skip）。2026-11-12 台账卫生批次：活跃层 8 条已完成项（`CORE-COMPOSE-UNIFY` / `CORE-STRATEGY-MULTIFACTOR-PSEUDO-VALUE` / `CORE-FACTOR-DERIVED-GUARD` / `CORE-FACTOR-DEAD-PROXY` / `CORE-SPEC-FACTOR-ENDPOINTS-STALE` / `CORE-COMPOSE-FACTOR-COMMENT` / `CORE-RISK-CREDENTIAL-PATH` / `OPS-X1D-PROD-MIGRATION`）原文逐字移入归档 §二十三并补索引行；同批把共享内存/竞态硬化的 4 个提交（`5e8b433` / `fac3a3f` / `b25fb6a` / `4054f52`）补登为伞条目 `CORE-MEMORY-HARDENING-2026-11`，验证证据坐标见该条（CI run `43225020965` / `43226869498`）。2026-11-12 `CORE-FACTOR-ANALYTICS-SURFACE` 收口并归档（B-05 后端腿：`factor_returns` / `ic_analysis` 的生产者 + 横截面聚合读面 `/api/factor-analytics/*` 4 条；不复活 ADR-041 D1 禁止的 per-symbol 求值面；真库 `ON CONFLICT` 幂等与 summary 用例 PASS）。2026-11-12 `CORE-SIGNAL-FEED-READ` 收口并归档（A-09 后端腿：`GET /api/signals` 倒序信号流，读能力缺失 503 不伪装空流；真库 `ListRecent` 用例 PASS）。2026-11-12 `CORE-REVIEW-PENDING-AGGREGATE` 收口并归档（A-04 断言 5 / G1：`GET /api/review/pending` 多源聚合，任一源未知即 `pending:null` — 不画恒 0 角标；agent 侧 `GET /api/explore/review/pending` 契约定稿写在 openapi 与归档条目）。2026-11-12 `CORE-BENCH-CALENDAR-FIXTURE` 收口并归档（按 fixture 日期合成交易日历，`BenchmarkBacktest` 恢复 `88979200 ns/op` + PASS；新增 `TestBenchmarkTradingDaysMatchFixture` 钉住口径）。2026-11-12 `CORE-LISTING-SEED-UNWIRED` 收口并归档（data `72b96aa` 的 `GET /api/v1/stocks/listing-windows` 接线：新增 `internal/listingseed`，启动期与 walk-forward 窗口引擎都注入 `SetListingWindows`；失败**不合成**窗口、快照 `degraded` + `pool_source=current`；新增 `GET /api/listing-windows/status` 偏差标记读面）。2026-11-12 `CORE-CI-DB-LEGS-SKIPPED` 收口并归档（CI Test job 设 `TEST_DATABASE_DSN` + `tools/ci/applymigrations` 显式迁移步，PIT / 迁移账本用例不再 skip；补齐 `ohlcv_daily_qfq` / `market.stocks` 外仓表镜像；隔离 PG 上全套件 `EXIT=0`、总量覆盖率 72.5%，破坏验证改公告日判定即红）。2026-11-12 W5 起栈追加验收（隔离卷/独立库：新镜像 `tellurion-core:w5-20261112` 首启 ledger 85 行 = 代码 85 条、二启 digest 不变零重放；结论已记入 ODR-072 追加节，详见 §五）。2026-11-12 台账口径按活跃层实际条目重算为 **18 条**（§一 5 + §三 13），`CORE-CI-DB-LEGS-SKIPPED` 正文「没有 services: postgres」的过时描述已订正。
---

# TASKS — tellurion 未完成项

> **归档说明（2026-11-11 起；2026-12-15 全量归档）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12-15 又把当时活跃层**全部 69 条 ✅ 条目**原文逐字移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) §三十二，活跃层原位只留一行 ✅ 指针（收口日期 + 锚点）。两份归档顶部都有「检索索引」表（ID / 标题 / 收口日期 / commit / 证据链接）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-12.md`。原分区标题与未完成条目（⏸ / ⏳ / ⛔ / 🔶 / ❌，23 条）一字未动。
>
> **`QT-08` 的登记点**：`tools/check_repo_autonomy.py` 的 `KNOWN_GAPS`（core 的 R3 缺口）按**活卷**检索工单号 `QT-08`；该单原文早在 [`tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)，活卷的登记点是本文件 `## 维护本文件` 的「执行顺序」行（本次归档未改动它）。删掉那行会让自治自检变红 —— 要么保留它，要么同批改 `KNOWN_GAPS`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `❌ 作废（主任裁决不做或前提证伪；**不计完成、不计入开放项**，留裁决记录）` / `✅ 完成（附日期，随即移入归档）`

> **挂起计数（判据维护，勿手改）**：§一 9 · §二 0 · §三 0 · §四 0 · §五 0 · §六 1 · §七 1 · §八 0 · §九 1 · 合计 12
> 口径 = 各分区内 `### ` 条目标题含 `⏸` 的条数；判据 = `internal/repoguard/tasks_census_test.go`，手改数字一位即红并点名差在哪几条。下方 2026-11-12 的「18 条」是历史审计快照，不作现状读。

> **台账口径订正（2026-11-12 复核查出）**：
> - **挂起计数 18 条**（2026-11-12 只读复核后，按**活跃层实际条目逐条计数**，不再用「加减推算」）：§一 5 条（`CORE-ANALYSISARTIFACT-RETENTION` / `CORE-BROKER-RUNTIME-RECHECK` / `CORE-RISK-SNAPSHOT-RELOAD` / `CORE-MARKET-INDEX-DAILY-EXCEPTION` 不改 / `CORE-AUDIT-FULLSTACK-2026-11` 🔶；`CORE-DATA-MIGRATIONS-EXIT` 已标 ✅ 作废，不计）+ §三 13 条 = 18。此前写 23 是错的：处置稿收口的 8 条从未从计数里减掉，`CORE-BENCH-CALENDAR-FIXTURE` 又漏加，两处误差叠在旧数上。
> - `CORE-RISK-REMOTE-FALLBACK-DEAD` 旧写「本轮只文档化、代码零改动、待裁决」容易被读成「什么都没做」；准确口径是**文档化已落、等的是删/接线裁决**。2026-11-12 裁决 = 删，已收口并归档（commit `5729395`）。
> - `CORE-RISK-CREDENTIAL-PATH` 的验收从「200/401/401」订正为「200/401/403」（无凭证 401、凭证有效但角色不足 403）；真跑取证见归档（commit `a916a51`）。
> - `X-PROBE-NAMING` 收口归档：data 已摘 `/health` 别名，core 侧 e2e 复验全绿。
> - `CORE-ANALYSISARTIFACT-RETENTION` 复核：ADR-039 T1 **未触发**，保持「等 T1」挂起（commit `ee9a8cf`）。

## 一、未做 / 挂起 / 外部依赖

> 本节 = 本轮（2026-11-11）台账重整时登记的遗留边界。已收口单的正文与施工记录一律在归档里：2026-10 及以前的 74 张 → [`tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12-15 全量归档的 69 条（横跨 §一 / §四 / §六 / §七 / §八 / §九）→ [`tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) §三十二。本文件不再镜像正文，只在原位留一行 ✅ 指针。

### CORE-DEAD-CODE-CLEANUP-2026-12 · 只读评审后的五件死代码清理 [P2] 🔶 2026-12-15

> 来源：2026-12-15 产品+开发只读评审结论——core 是模块化单体、不拆；约 6.7k 生产行无导入，其中真死代码约 1.2k。
> 裁决：按五件清理，均**不碰** `pkg/backtest` 热路径、不碰 contracts、不碰其他仓；一件一个原子提交 + PR + merge。

- **① 目标**：删除/退役「无调用且无计划」的死壳；保留的未接线包补齐到期日 / owner / 接线条件；修唯一层次倒置；清 panic 桩与未接线桩。
- **② 上下文**：评审证据为 grep 级调用面（生产 + 测试）；`internal/repoguard/package_wiring_test.go` 的 `unwiredPackages` 是「保留但未接线」的唯一白名单；`pkg/sandbox/runner` 白名单理由「消费者在 agent 仓、经 module 依赖」与 AGENTS §0 硬规则 1（module path 单段、任何仓无法 require）矛盾。
- **③ 要求（五件）**：① 零风险死壳：`cmd/analysis/setup.go` 三个 auth shim、`pkg/observability/middleware.go` 七个 request-id 符号、`pkg/marketdata/realtime_provider.go`、`pkg/strategy/registry.go` 兼容区与 `plugin.Open`/`LoadPlugins`、`pkg/backtest/options.go` 九个零调用 `WithXxx`；② retire `pkg/sandbox/runner` + `pkg/sandbox/staticcheck`（先从 `unwiredPackages` 摘除）；③ 删 `pkg/testutil`、`pkg/id`；保留 `pkg/api`、`pkg/alert/systemalert` 并给白名单加到期字段；`pkg/sync` 立 `tellurion-data` 迁移单（blocked）；④ `GateOrderHash`/`RequireGateOrder` 下沉 `pkg/domain`，扩 `execution_plane_imports_test.go` 扫描到 `pkg/storage`/`pkg/persistence`；⑤ `StandardRiskEngine` 三个 panic 方法改组合、去掉 `domain.RiskManager` 断言，`PGProvider` 等未接线桩逐条分类（只删无调用且无计划者）。
- **④ 约束与非目标**：不删任何有生产/测试调用的符号（有测试依赖先改测试替身）；不改行为；不动 contracts 与其他仓；不借机重构 `pkg/backtest` 热路径；本机 `CGO_ENABLED=0`，`-race` 以 CI 为准并如实注明。
- **⑤ 验收**：每件给 grep 证据；`go build ./...`、`go vet ./...`、`gofmt -l .`、相关包测试、`internal/repoguard` 全绿；每件独立 commit + PR + merge；失败的项如实标红、不硬删不伪造。
- **⑥ 边界**：只改本仓 `cmd/analysis`、`pkg/{backtest,marketdata,observability,strategy,sandbox,testutil,id,storage,persistence,risk,domain}`、`internal/repoguard`、`docs/TASKS.md`（+ 归档）；超出即另立单。
- **施工记录（逐件回写）**：
  1. ✅ 2026-12-15 零风险死壳：`setup.go` 三个 shim 与未用别名、`observability` 七个 request-id 符号（保留 `HTTPTransport` 只留指标）、`realtime_provider.go`、`strategy` 兼容区 + `LoadPlugins`（`ListStrategies` 调用点改 `GlobalList`，删两条只测兼容区的用例）、9 个零调用 `WithXxx`（`provenanceOff` 随之删除，repoguard 白名单同步）。证据：grep 零调用、`go build/vet`、`gofmt`、`pkg/{backtest,strategy,marketdata,observability}` + `internal/repoguard` 全绿；`cmd/analysis` 仅既有环境红 `TestAIProxy_UnresolvableHostFailsOnFirstCallNamingEnv`（main 同红）。
  2. ✅ 2026-12-15 `pkg/sandbox/runner` + `pkg/sandbox/staticcheck` retire：grep 生产/测试零导入（仅注释与白名单）；删包、从 `unwiredPackages` 摘除并写入 `retiredPackages`（module path 单段 ⇒ agent 仓物理上无法依赖 core），同步 `docs/SPEC.md` / `docs/design/qt-decoupling/target-module-topology.md` / `pkg/mining/sandbox.go` 的失效引用。证据：`go build/vet`、`gofmt`、`internal/repoguard` 全绿。
  3. ✅ 2026-12-15 停用包到期：删 `pkg/testutil` 根包（`pkg/testutil/scan` 保留，护栏底座）与 `pkg/id`（进 `retiredPackages` 防复活）；`unwiredPackages` 改为结构化条目（`Reason`/`Owner`/`ExpiresOn`/`WiringCondition`），`pkg/api` / `systemalert` / `state` / `sync` 带 `2027-06-30` 到期与接线条件，`strategy/examples` / `testutil/scan` 标「不接线」；新增 `TestUnwiredPackagesAreOwnedAndTimeBoxed` 强制「到期未接则删」。`pkg/sync` 另立 ⛔ `CORE-SYNC-MIGRATE-TO-DATA`（本任务不删、不迁代码）。证据：`go build/vet`、`gofmt`、`internal/repoguard` 全绿。
  4. ✅ 2026-12-15 层次倒置：闸门顺序身份（版本/顺序/渲染/摘要/校验/哨兵）与冷静期持久化端口/行形状下沉 `pkg/domain`；`pkg/risk` 保留同名别名，既有调用点零改动；`pkg/persistence/types.go` 与 `pkg/storage/cooldown.go` 改依赖 domain；新增 `TestStoragePersistenceDoNotImportRisk`（扫两个根的生产 `.go`，禁止 `tellurion/pkg/risk`，测试文件不在此判据内）。证据：`go build/vet/gofmt`；`pkg/{risk,persistence,storage,backtest}` 与 `internal/repoguard` 全绿；改坏验证在独立 worktree 里把 risk import 加回 `pkg/persistence`，守卫变红后已还原。
  5. ⬜ 待做：`StandardRiskEngine` panic 桩改组合 + 未接线桩分类。

### CORE-SYNC-MIGRATE-TO-DATA · pkg/sync 迁移/退役到数据服务（依赖 tellurion-data）[P2] ⛔ 2026-12-15 登记

> 由 `CORE-DEAD-CODE-CLEANUP-2026-12` 第 3 件派生：本单只登记，**不删、不迁代码**。

- **① 目标**：把 core 的 `pkg/sync`（约 1,692 行，同步作业队列 / worker pool）迁到 `tellurion-data` 或书面确认退役，core 不再保留无生产入口的同步实现。
- **② 上下文**：唯一生产入口 `cmd/data` 已随 `SVC-CORE-DATA-RETIRE`（2026-11-08）整目录删除；`pkg/sync` 现零生产导入者，保留在 `internal/repoguard/package_wiring_test.go` 的 `unwiredPackages`（到期 `2027-06-30`）；数据同步的 owner 是 `tellurion-data`。
- **③ 要求**：① 在 `tellurion-data` 评估现有同步实现是否覆盖 `pkg/sync` 的作业队列 / `SetRunningCanceller` 取消语义；② 覆盖则 core 删包，未覆盖则迁实现并补 data 侧入口；③ 同批删 `unwiredPackages` 条目与 core 侧用例。
- **④ 约束与非目标**：本任务不删、不迁代码；不在 core 重建第二套同步入口；不借迁移顺手改 `pkg/sync` 语义。
- **⑤ 验收**：data 侧有对应能力与用例（或书面裁决不需要）；core `grep "tellurion/pkg/sync"` 零命中且目录已删；`go build ./...` / `go test ./...` 绿。
- **⑥ 边界**：`pkg/sync` 与 `tellurion-data` 的对应实现；core 其他包不在此单。
- **阻塞**：依赖 `tellurion-data` 仓评估/实现（跨仓）；解除前不得认领。

### CORE-V2-GATES-UNWIRED · 四条孤立门禁未接线（agent 表达式对拍已收口）[P1] ⏸

> 来源：后端测试有效性审计（2026-12-12）E2 / C2 的裁决——**标注不接线**，不是接线。
> 审计与修复计划：`tellurion-docs:docs/reviews/2026-12-10/backend-test-validity-audit.md` 与
> `...-remediation-plan.md`；17 单施工记录见 [`archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) §三十。

- **四条门禁（代码已被标注，但没有生产调用方）**：
  - data `internal/ingest/gate.go EvaluateQuality` —— 质量门未接进 `POST /ingest/points` 写面；
  - data `internal/evidence/consistency.go AuditConsistency` —— 一致性审计未接进证据链；
  - strategy `internal/asset/v2_gate.go EvaluateV2Gate` —— v2 门未接进编译 / 登记链路；
  - broker `internal/reconcile/gate.go GateForTCA` —— TCA 门未接进对账链路。
  四处函数注释均已写「⚠️ 未接线（E2 裁决 2026-12-12）…不得作为能力已生效证据」。
- **表达式对拍（✅ 2026-12-15 收口，见下方处理结果末条）**：agent `pkg/ai/gene_pool/mutation_registry_test.go`
  的两条腿原需活 core（或 core 端等价复算），CI 只 checkout 本仓，曾在测试注释显式标「未验证」。
- **重开条件**（任一成立则另立施工单）：① 上述任一门禁接进生产调用点，并配「负例必须红」的用例；
  ② ~~agent CI 起 core 或落 core 快照对拍，表达式对拍从「未验证」变成可执行判据~~ —— **2026-12-15 已成立**（落 core 快照对拍，见处理结果末条），此项不再是本单的挂起来源。
- **处理结果（2026-12-15，逐条判定「已接 / 不可判」）**：
  - **broker `GateForTCA` —— 已接线 ✅**：新增 `POST /api/broker/reconcile`（生产调用点），
    两侧快照先 `Reconcile` 再出口闸，或直接交外部 `discrepancies`；未分类 → 400、未处置 critical/warning
    → `publishable=false`。判据 `TestReconcileEndpoint_*`，破坏验证（独立 worktree：摘掉闸调用 ⇒ critical/未分类两腿变红）。
    commit `f14b8fd`，`rx-dev-s/tellurion-broker#3`。消费方（core 账本 / analytics 报告链）仍按 `publishable` 阻断，不在本仓。
  - **data `EvaluateQuality` —— not_evaluated ⏸（接不上，非忘记接）**：七项里 3 项（复权账本 / 跨源裁决留痕 /
    universe 覆盖率）在两条生产写路径（`POST /ingest/points`、sync `ETLPipeline.Process`）都无实测输入；
    零值兜底会造假（`Coverage=0` 整批拒、其余三项假通过）。反证 `TestQualityGate_NotEvaluatedCannotPass`。
    commit `9419f5c`，`rx-dev-s/tellurion-data#3`。
  - **data `AuditConsistency` —— not_evaluated ⏸（接不上）**：需同时取同键湖侧行（`lake.ReadHeap`）与宽表侧行
    （`store`）；本仓无一处把两个物化态组装成抽检输入，也无巡检/发布端点触发。反证
    `TestConsistencyAudit_OneSidedInputIsNotAPass`。同上 commit/PR。
  - **strategy `EvaluateV2Gate` —— not_evaluated ⏸（接不上）**：两条可达路径都返回 `undecidable`，接进
    `Service.Promote` 会让**每次 V1 晋升**撞「不可判⇒保持原级」而锁死 V1；且 V2 晋升路径不存在
    （`V2ParameterPackRef` 无生产者，`I-V42.P1~P3` 未落地）。反证 `TestV2GateUndecidable`（undecidable/rejected
    的 `Promote()` 恒 false）。commit `719eeef`，`rx-dev-s/tellurion-strategy#2`。
  - **agent 表达式对拍 —— ✅ 已收口（2026-12-15，重开条件 ②「落 core 快照对拍」）**：
    core 新增快照生成器 `cmd/analysis/expression_snapshot_dump_test.go`（`SNAPSHOT_IN`/`SNAPSHOT_OUT` opt-in，
    用**真实 handler** 产出算子目录 + 逐例闸门判定，判定现算、不读旧结论，输出只含确定性字段故逐字节可复现），
    快照落 `tellurion-agent:pkg/ai/gene_pool/testdata/core_expression_snapshot.json`（36 算子 / 6 探针；
    `provenance` 记 `expr-registry-v1` / `registry_hash` / 算子集摘要 `b47e78cd…8171`）。agent 侧新增两条
    **常态执行**（无需活 core）的对拍腿：名单腿（候选 ⊆ 目录）、行为腿（每条候选包裹基准表达式后，快照里必须有
    core 判定且 `valid=true`；新增候选未刷快照即红），活栈腿（`ANALYSIS_URL`）保留为直连确认。
    **过期防护两把锁**：agent 的 `tools/core_snapshot`（CI 的 `cross-repo-guards` job 已 checkout core main 并跑
    `-check`）新增比对——从 core `pkg/expression/registry.go` 抽 `operatorRegistry` 算子名单与快照对照，
    改名 / 删名 / 加算子而没人刷新即非零退出并打印重生成命令（逐例判定只能由 core 生成器现算刷新，工具只比名单）；
    agent 侧另自证 `provenance.operator_set_digest` 等于 `operators` 实算（手改名单即红）。
    **验证**：core 生成器对真 handler 实跑且连跑两次逐字节一致；`tools/core_snapshot -core <core> -check` 对真 core
    通过；把 core 表达式 handler 挂真 HTTP 端口后 agent 四条腿全 PASS（快照判定与活 core 一致）；破坏验证三条真做
    真还原（新增候选未刷快照 ⇒ 行为腿红 / 候选写 `cs_bogus` ⇒ 名单腿红 / core 注册表注入一个算子 ⇒
    `tools/core_snapshot -check` 非零退出并打印重生成命令）。commit core `85a13a2` + 收尾 `2a9d777`（生成器去掉易变字段、撤 pin 用例，`#13`）+ agent `7d82871`，
    PR `rx-dev-s/tellurion#12` / `#13` + `rx-dev-s/tellurion-agent#11`。
    **残留边界**：快照是取证件，不是活体探针——core 侧改注册表 / 闸门判定由 CI 新鲜度腿强制暴露，但**部署中的**
    服务与 core main 的差异仍只能靠活栈腿（本机无栈，未跑）。另：agent 仓 `pkg/ai/yaml/generator_gate_test.go`
    的模板对拍仍为 env-gated（本单只覆盖台账点名的 gene_pool），未纳入本次收口。
  三条 not_evaluated 的「破坏验证」均为「摘掉输入源即红」的守卫测试（上列反证用例本机真跑 PASS、独立 worktree 变异后真红）。

### CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE · 治理黑名单与隔夜缺数据降级的 core 执行面（I-V31.P4/P5、I-V32.P5）[P0] 🔶 2026-12-15

> 来源：`tellurion-risk:docs/TASKS.md` §3.1（2026-12-01 挂起表）的重开条件「core 立单实现
> `I-V31.P4` / `I-V31.P5` / `I-V32.P5`」；设计矩阵 `v2-0-implementation-design.md` §3 第 681 / 682 / 697 行
> （`E-V31-2` / `E-V31-3` / `E-V32-3`）。
> 依赖（risk 侧已交付，**不重复施工**）：`internal/rule/blacklist.go`（`BlacklistEntry` + `ActiveAt`
> `[effective_from, expires_at)`、`VerifyBlacklistListHash`）、`internal/rule/overnight.go`
> （`ConservativeCapMultiplier` / `DegradeReason` / `ValidateForActivation`）；内容寻址编码唯一实现在
> `tellurion-contracts v0.34.0` 的 `risk/blacklist.go`（`BlacklistList.Hash()`）。本单只改 core，**不碰 contracts**。

- **① 目标**：三条已承诺的门禁在 core 的**订单/回测路径上真的生效**，且判不了的部分如实标 `not_evaluated`
  ——命中黑名单的买单被拒（`E-V31-2`）、回测按公告时间生效且事后名单回灌即失败（`E-V31-3`）、
  盘前缺数据按 `conservative_default` 保守降仓而不是放行（`E-V32-3`）。
- **② 上下文（2026-12-15 实测）**：三条的**裁决面与单测已在 main**（施工记录 `V2-W2-GOVERNANCE-OVERNIGHT-CORE`，
  证据 `reports/v2/{E-V31-2,E-V31-3,E-V32-3}/mutation.log`，登记 `reports/v2/COVERAGE.d/w2-governance-overnight-core.md`）：
  `pkg/risk/blacklist.go` + `checkorder.go` 的 ② 黑名单闸门、`pkg/risk/overnight.go` 的
  `ApplyOvernightDegrade`、`pkg/backtest/blacklist_pit.go` 的 PIT 视图。**缺的是接入点/装配**：
  `WithBlacklistReader` 与 `NewBlacklistPIT` / `ApplyOvernightDegrade` 在生产代码里零调用方
  （`cmd/analysis/kernel_wiring.go:263` 构造 `NewStandardRiskEngine` 时不注入 reader）。
  risk 侧**没有名单内容端点**（`api-schema.md` 只有复核四端点）；core 按 schema 归属不读 `risk.*` 表。
- **③ 要求（本单落地）**：
  ① `E-V31-3`：`Engine.SetBlacklistPIT` / `BlacklistPIT()`（与 `riskManager` 同一把 `e.mu`，run 期间写装配字段
  会把 `-race` 变成真竞争）+ run 起点知识边界（首个回放日早于名单 `as_of` ⇒ run 失败）+ 开仓闸门
  （`processSignalsAndExecuteTrades` 与 `processSignalsFallback` **两条**路径；卖出/减仓不受限）；
  ② `E-V31-2`：生产调用点的集成判据 —— `ExecEngine.Submit` 上被拒的买单**不得**送达 broker，卖出放行；
  ③ 未接线（`nil` 视图 / 无 reader）时行为与接线前逐位一致，**不填默认名单、不把不可判当放行**。
- **④ 约束与非目标**：不新增名单内容通道（不读 `risk.blacklist_entries`，不加 core→risk 的 DB 边）；
  不改 `CheckOrder` 的职责边界与六门闸门链；不做盘前作业（`I-V32.P3` 在 orchestration）；
  不给 `RiskManager` 加运行期改配置入口（那会把「降级」变成新的热更新特性，须另立单）；
  **不得用 0 / 上次值 / 初始资金顶替权益**；测试不得 SKIP 冒充通过。
- **⑤ 验收（本机实测，2026-12-15）**：
  - 判据命令：`go test ./pkg/risk -run 'TestBlacklistGate|TestOvernightDegrade' -v`（裁决面，存量）、
    `go test ./pkg/backtest -run 'TestBlacklistPIT|TestBlacklistPITEngineGate|TestBlacklistAdmitOpen_FailClosedAndSellNotGated' -v`、
    `go test ./pkg/trading -run TestExecSubmitRejectsBlacklistedBuy -v`；全部 exit 0。
  - 破坏验证（独立 worktree `git worktree add --detach`）：摘掉开仓闸门两处调用 ⇒ `TestBlacklistPITEngineGate`
    处理组红（对照组仍绿）；摘掉 run 起点守卫 ⇒ 事后名单腿红；把 `CheckOrder` 的黑名单分支短路 ⇒
    `TestExecSubmitRejectsBlacklistedBuy` 红。三刀逐字节还原后复绿，留痕见 `reports/v2/E-V31-2/mutation.log`
    与 `reports/v2/E-V31-3/mutation.log` 的「接线腿」小节。
- **⑥ 边界**：`pkg/backtest/{engine.go,engine_daily.go,blacklist_pit.go}` 及其用例、
  `pkg/trading/exec_submit_blacklist_test.go`、本文件与两份 mutation.log；risk 侧名单/参数与 contracts 形状**不在**本单。
- **未做项与判定（如实）**：
  1. **`E-V31-2` 装配面 `not_evaluated`**：`BlacklistReader` 的生产实现需要「按 `list_version_hash` 取名单内容」的来源，
     而 risk 今天没有该端点、core 又不读 `risk.*` 表。今天的行为是**fail-closed**：快照带 `governance_blacklist`
     而未注入 reader ⇒ `NewStandardRiskEngine` 构造失败 ⇒ 服务拒绝启动（不是静默放行）。重开 = risk 提供名单内容
     端点（或裁决允许 core 只读 `risk.blacklist_entries`），装配层据此构造 `WithBlacklistReader`。
  2. **`E-V31-3` 装配面 `not_evaluated`**：`pkg/bootstrap.BuildBacktestEngine` 同样拿不到名单内容，`SetBlacklistPIT`
     今天没有生产调用点；接入点与判据已就位（摘掉调用即红）。重开条件同上，另可评估「回测请求携带名单版本」。
  3. **`E-V32-3` 判据面 `not_evaluated`（core 无挂点）**：`ApplyOvernightDegrade` 的调用方是**盘前作业**
     （`I-V32.P3`，orchestration）；core 没有盘前/日初作业入口，`RiskManager` 也没有运行期改配置入口。
     硬加一个「日初调用」会是新特性 + 新的并发语义，超出本单；降级乘数与非「放行」结构已由
     `ConservativeCapMultiplier`（halt→0）与 `TestOvernightDegrade` 钉住。
  4. 逾期/移除/公告未到的条目只放行开仓、不主动平仓：这是 `E-V31-2` 的既有口径（卖出不受限），不是缺口。
- **重开条件**：① risk 提供名单内容按 `list_version_hash` 的读取面（或裁决允许 core 只读名单表）⇒ 接 `E-V31-2` / `E-V31-3`
  的生产装配；② orchestration 落地盘前作业并需要 core 执行降仓 ⇒ 接 `E-V32-3`。

### CORE-AI-GEN-WASM-CARRIER · AI 生成源码的载体口径收敛（C1–C6 已落地；⑤ 压测票池受数据面限制）[P2] ⏸ 2026-12-15 复核

> 来源：2026-12-10 主任质询「Go 与 WASM 为什么两个都有，像多次设计遗留」。第一轮只统一口径；
> 同日第二轮按本单拆单，C1（agent 登记前形状校验 + carrier 默认值）已施工。

- **现状（已文档化）**：策略载体是「一条主线、两个台阶」——dsl（表达式，YAML → `ExpressionStrategy`，不编译）
  与 wasm（Go 源语言 → TinyGo → `.wasm` → wazero 沙箱）。Go 源码不是草稿，是 wasm 台阶的源语言；
  「不执行」只指不原生加载（禁 `plugin.Open`）。口径已同步 `AGENTS.md` §1、`docs/SPEC.md` §策略执行载体、
  `tellurion-agent:pkg/ai/prompts.go` 注释。
- **两处未收敛（本单要做）**：① 生成侧 `go build` 校验的是 core `strategy.Strategy` 形状，而 TinyGo 编译目标是
  `//go:wasmexport OnBar` + host imports 形状 —— 双语法，过前者不保证过后者；② AI 生成的默认
  `strategy_asset.carrier=dsl`（2026-10-25 裁决⑩「仅 L3 才 wasm」）与生成物是 Go 源码错配，生产链路里两级未接通。
- **拆单**（一仓一单，施工期按此顺序）：
  - **C1 · agent 登记前形状校验 + carrier 默认值（✅ 2026-12-10）**：`pkg/ai/client` 新增
    `ErrSourceCarrierMismatch` / `ValidateSourceForCarrier`，`Register` 在**任何 HTTP 之前**校验
    （dsl 拒 Go 源码；wasm 要求 `//go:wasmexport <entry>` 且禁 import core；so 拒 AI 产物；
    builtin/external 不接收源码）；删除客户端静默 `dsl` 缺省（carrier 必填）；
    `config/ai-service.yaml` 默认 `dsl → wasm`。判据：`go test ./pkg/ai/client -run
    'TestValidateSourceForCarrier|TestStrategyAssetClient_Shape' -v`，含「形状不符 ⇒ 零请求」腿。
  - **C2 · agent 生成目标改 wasm ABI（✅ 2026-12-10，agent `f23b2f0`）**：提示词从 core
    `strategy.Strategy` 形状改为 wasm ABI 形状；本地门与资产服务编译门用同一 target。
    落地：`copilot.BuildExecutor.Run(..., env []string)` + `wasmBuildEnv`（`GOOS=wasip1`
    `GOARCH=wasm` `CGO_ENABLED=0` `GOFLAGS=-mod=mod` 独立 `GOCACHE`）+ `WASMWorkingDir`
    （`config/copilot-wasm` 空模块，不把 core module 塞进预检）；`cmd/ai/builders.go` 透传
    `runner.Options.Env`；`tellurion-agent` 仓的 `ai-service.yaml` 落 `abi_version: on_bar/2` / `scope: market` /
    `toolchain: tinygo 0.34.0`；判据 `go test ./pkg/ai ./pkg/copilot ./pkg/ai/client`（`pkg/ai`
    的模板用例在 `GOOS=wasip1 GOARCH=wasm` 下**真编译**）。
    **C5 期间订正（本单补丁）**：模板导出名由 `OnBar` 改为宿主真正调用的
    `initialize` / `on_bar` / `finalize`（TinyGo 允许任意导出名，实测编译通过）；client 的
    `entry` 缺省与 `tellurion-agent` 仓的 `ai-service.yaml` 同步改 `on_bar` —— 否则制品「导出存在、宿主找不到」。
    边界不变：生产镜像无 Go 工具链（`AGENT-COPILOT-WORKING-DIR` ⛔），C2 只保证 CI/dev 的
    本地门与编译门同形状。
  - **C3 · strategy 编译门形状诊断（✅ 2026-12-12，draft 端点除外）**：build job 终态
    `error_code` 现在区分 `entry_export_missing`（编译成功但入口不在导出表里）、
    `toolchain_failed`（工具链非零退出 / 产物缺失）与既有的 `imports_not_allowed`
    （服务端 Verify 的 wire code，编译器原样透传）；`compile_failed` 仍是兜底。
    实现：`internal/asset` 自写 wasm export section 解析（不引新依赖）并接进 `Verify`；
    `compile.Runner` 失败同时包 `ErrToolchainFailed`；`compilerjob.ServiceRejection`
    透传服务端 wire code。判据：`TestWasmExports_*`、`TestVerify_EntryExportMissing`、
    `TestErrorCodeFor`（toolchain / entry / 透传三行）。
    **draft 编译端点（2026-12-12 补做）**：`POST /api/strategies/drafts/build`，service-only。
    请求 `{carrier, abi_version, entry, source, toolchain?}`，同步返回
    `{artifact_hash, size_bytes, imports, exports, compile_log, toolchain}`；形状错误按
    400 + `error_code` 返回；不写 `strategy_build_jobs`、不登记 artifact、不落定义。
    实现为 `cmd/compiler -draft -report` 模式 + `compilerclient.CompileDraft`（复用同一
    exec 模型，不把 tinygo 塞进 assetservice 进程）。判据：`TestRunDraft_*`（3 条）、
    `TestCompileDraft_*`（3 条）、`TestDraftBuild_*`（2 条）、`TestServedPolicyIsServiceOnly`
    的条目数更新；破坏验证：摘掉 `RunDraft` 里的 Verify ⇒ 入口用例红。
  - **C4 · core 取件 + 宿主接线（✅ 2026-12-10，C4a + C4b）**：
    - **C4a 批量内核**：`wiring` 的 resolve 视图补齐 `abi_version/scope/toolchain`；新增
      `CheckStrategyRefResolved` / `GateResolved`（复用同一次 resolve）与 `FetchWASMArtifact`
      （64 MiB 上限、`X-Artifact-Hash` 必须等于过闸 artifact、Content-Type 白名单、
      abi/scope 必须可解析，全部 fail-closed 的 `GateError`）。制品经
      `backtest.WithWASMArtifact` 按**run 作用域**进 ctx（不写引擎级映射，不缓存）；
      `newSignalProvider` 同名优先，`RunBacktestWithIdentity` 拒绝名字不符的注入。
    - **C4b 事件内核宿主**：导出 `backtest.NewWASMSignalProvider`；宿主的工厂在
      ctx 制品同名时跳过注册表探测，直接开 wasm 会话（RunID / axis / RunUniverse /
      OHLCV 全交给 `BeginRun`，release 里 `EndRun`）；信号缺 `target_weight` 在该路径
      fail-closed（没有 `Weight()` 可回落）。
    - 判据：`go test ./pkg/backtest ./cmd/analysis/wiring -run
      'TestRunScopedWASMArtifact|TestFetchWASMArtifact|TestStrategyHostWASMArtifact|TestExportedWASMProvider'`；
      破坏验证（独立 worktree：摘优先级 / 摘 hash 校验 / 摘 wasm 分支 / 摘 EndRun）四条腿均变红。
    - **已知边界**：① `cmd/worker` 的异步 run 路径**已接取件**（2026-12-12，本单
      C4c）：`Executor.StrategyResolve` 返回身份 + `AssetSpec`，`ArtifactFetcher`
      取回制品并按 run 作用域注入 ctx；取件失败 / wasm 缺取件器均 fail-closed
      （判据 `TestExecutor_FetchesWASMArtifactIntoRunContext` /
      `TestExecutor_WASMFetchFailureFailsClosed` / `TestExecutor_WASMWithoutFetcherFailsClosed`，
      破坏验证：摘注入 / 吞取件错误两条腿变红）；
      ② 取件不做跨请求缓存（重复 run 重新下载）；③ 事件内核只支持多头，
      wasm 发负权重会被 `validateTargetWeight` 拒（与内核口径一致，不静默取绝对值）。
  - **C5 · 端到端（✅ 2026-12-10，真栈 `tellurion-next`）**：真 TinyGo 0.34.0 编译 ABI v2 模板
    → 资产服务 `create → source → 注册 artifact → validate → promote`（`entry=on_bar`，
    `version_hash=8fa12aae…aae9`，`artifact_hash=e9272e3d…07f4`，703 B）
    → core（当前 HEAD 镜像）`POST /api/backtest` 带 `strategy_ref`：
    **批量内核 200/completed/total_trades=5**，**事件内核 200/completed/total_trades=22**
    （`quant.reference_runs` 落 `engine=event_kernel, authority_phase=k3_before`，run_id
    `1a317c82…fe6d5`）。日志三连：`strategy_ref passed the asset promote gate` →
    `wasm artifact fetched and bound to this run`（`artifact_bytes=703`）→
    `abi_diagnostic=scalar_host_region_absent`。
    **C5 暴露并同批修掉的两处宿主门缺陷**（都是「生成物永远跑不起来」级）：
    - ① **族判定误杀合法 v2**：`get_symbol_count` 是 v1 引入但 v2 同样可用的共享函数，
      旧判定把 `Since==1` 一律当 v1 标记 ⇒ `get_bar2 + get_symbol_count` 被判「混导」。
      修法：只有 `get_bar`/`get_series_len`（v2 有对应能力的 v1 专属）才是 v1 标记；
      共享函数不参与混导，也不单独自证 v2（无 v2 导入按 v1 兜底）。判据
      `TestDetectHostAbiFamily_SharedV1FunctionIsNotAV1Marker`。
    - ② **v2 无条件要求宿主区 global**：TinyGo 无法从 Go 代码导出 wasm global。裁决 A（主任
      2026-12-10）：只有消费宿主 scratch 的制品（导入 `get_state`）强制声明；标量族缺省
      ⇒ `hasRegion=false` + `DiagScalarHostRegionAbsent`，**不写 params**（非空参数
      fail-closed，不覆盖 offset 0），日志可见。判据
      `TestNewOnBarSession_V2ScalarArtifactWithoutHostRegion` /
      `TestWASMProvider_ScalarArtifactWithoutHostRegion` /
      `TestNewOnBarSession_V2MissingHostRegionExports`（改用 `get_state` 载体，语义不变）。
    - ③ **WASI reactor 时序**：TinyGo/Go 产物导出 `_initialize`，宿主不先调它，业务导出
      一调就 `unreachable`（真栈实测症状）。修法：`NewSession` 在 params 写入前、以独立
      5s 上限调一次 `_initialize`（只在导出存在时）；判据
      `TestNewOnBarSession_RunsReactorInitializeBeforeBusinessExports`。
    - **未覆盖（C6 已解，见下条）**：① 资产编译走的是 `POST /internal/strategies/{id}/artifacts`
      直接登记（栈内 strategy 无 `-compiler-bin`，`build` 端点按设计 503
      `compile_unavailable`），编译字节由本地一次性 `tinygo/tinygo:0.34.0` 容器产出；
      **C6 已把编译器进程接回资产服务并重跑本腿**（2026-12-10，见下）。
      ② 手工 v2 fixture（导出宿主区三 global）也跑过两内核
      （batch 200/2 笔、event 200/14 笔），证明严格路径未回归。
  - **C6 · 真编译接回资产服务（✅ 2026-12-10）**：`tellurion-strategy` 新增
    `Dockerfile.service`（`tinygo/tinygo:0.34.0` 基底 + `cmd/assetservice` + `cmd/compiler`，
    **构建期**按镜像里那颗 tinygo 的 sha256 生成 `/app/toolchains.lock`；`USER nobody` +
    `HOME/TMPDIR=/tmp` 供 TinyGo 的 GOCACHE 落盘），core 侧
    `deploy/compose/strategy-compiler.override.yml` 把 `strategy` 服务换成该镜像并带全部
    `-compiler-*` 参数（`-compiler-bin /app/compiler`、
    `-compiler-toolchain-path /usr/local/tinygo/bin/tinygo`、6 个 `-compiler-arg`、3 个 `-compiler-env`）。
    基础 compose 仍用 lean `Dockerfile` ⇒ build 端点恒 503（fail-closed，不变）。
    **真栈实测（`tellurion-next`，2026-12-09T23:11Z）**：
    - 装配日志 `storage=postgres compiler="external (cmd/compiler)"`；`/healthz` `/readyz` 均 200。
    - `POST /api/strategies/{id}/build` **202**（不再是 503）→ `state=succeeded`、
      `artifact_hash=e9272e3d…07f4`（703 B，imports `env.get_bar2` / `get_series_len2` /
      `get_symbol_count` / `emit_target2`）；负向 `toolchain="tinygo 9.9.9"` ⇒
      `400 unsupported_toolchain`（文案点出 configured `tinygo 0.34.0`）。
    - **可复现**：两条独立 definition（`version_hash` 不同）编出**逐字节相同**的
      `artifact_hash=e9272e3d…07f4`；且与 C5 时本地 `tinygo/tinygo:0.34.0` 容器产出的字节
      **完全一致** —— 两条编译路径互证。
    - `validate` 200 / `promote` 200（`memory_limit_bytes=67108864`）/ `resolve` 200。
    - **用真编译产物重跑内核**（`strategy_ref=st_88f48a38…@284e85cc…`）：
      批量内核 `POST /api/backtest` **200/completed/total_trades=5/total_return=0.0161**
      （run `36ce16f5…fb6`）；事件内核 **200/completed/total_trades=41/total_return=0.0196**
      （run `d961fcb4…affb`；`quant.reference_runs` 落 `engine=event_kernel,
      authority_phase=k3_before`）。日志三连同 C5：`strategy_ref passed the asset promote gate`
      → `wasm artifact fetched and bound to this run`（`artifact_bytes=703`）→
      `abi_diagnostic=scalar_host_region_absent`。
    - **agent 侧活栈腿**：`tellurion-agent:pkg/ai/client/live_register_test.go`
      （`STRATEGY_ASSET_LIVE_URL` 为空即 skip）真栈 PASS：
      `strategy_id=st_19d090d1…66c6`，`artifact_hash=0c93dc8b…3a9`，1.03s。
    - **JWT 全闸下的编译回写（2026-12-12 已解）**：`cmd/compiler` 回写 `/internal/*` 现在
      从环境变量 `STRATEGY_COMPILER_ASSET_TOKEN` 取 service token（只走 env，不进 argv），
      判据 `TestStatusReporter_SendsServiceToken` / `TestStatusReporter_NoTokenNoHeader`；
      全闸部署需给 assetservice 注入该变量（`compilerclient` 以 `os.Environ()` 传给子进程），
      并在 core 侧配 `strategy_asset.resolve_token`。无 secret 部署留空，行为逐字节不变。
- **约束与非目标**：不改 ADR-024「不原生执行」结论；不为让校验通过放宽沙箱白名单；`carrier` 变更须三仓同步
  （core 文档 / agent 提示词与 `tellurion-agent` 仓的 `ai-service.yaml` / strategy 编译面）。
- **验收**：同一份生成源码在「生成侧校验」与「资产服务编译」两处得到同一可编译结论；
  `carrier` 与源码形状一致；「形状错配 ⇒ 注册即拒且零请求」已有判据（C1）。
- **边界**：跨 `core` / `tellurion-agent` / `tellurion-strategy` 三仓；施工期按仓拆单。
- **剩余能力收口（2026-12-12，④ / ① token / ② C3 / ③ 沙箱 / ⑤ 验证）**：
  - **代码与单测腿全部落地**：④ worker 取件（core）、① compiler token（strategy + core 文档）、
    ② C3 归因码（strategy）、③ 构建沙箱（agent + core override）。
    判据：core `TestExecutor_FetchesWASMArtifactIntoRunContext` 等 3 条、strategy
    `TestStatusReporter_SendsServiceToken`、`TestWasmExports_*` / `TestVerify_EntryExportMissing`、
    `TestErrorCodeFor`、agent `TestValidate_Whitelist` / `TestRemoteBuildExecutor_*`；
    每条护栏都在独立 worktree 做过「改坏 ⇒ 红」。
  - **core 全量 + DB 腿 + 覆盖率门（2026-12-12 实测）**：`go run ./tools/ci/testrun` 通过——
    一次性库注入 DSN 跑 `go test ./... -count=1 -race`，末行 `PASS: 总量 76.8% ≥ 67.0%，
    包级阈值全部达标`（含 `pkg/backtest` ≥77）。strategy / agent 全量 `go test ./...` 均 0 失败
    （agent `-p 1`）。
  - **真栈腿（2026-12-12，Rancher Desktop containerd + nerdctl；Docker Desktop 引擎本机不可用）**：
    栈 = `strategy-realtest` 容器（`tellurion-strategy:compiler`，127.0.0.1:18090，DSN
    `tellurion_strategy_realtest`，JWT 全闸 + `STRATEGY_COMPILER_ASSET_TOKEN`）+ 宿主 risk `:18089`
    （内存档、出厂四条 global 规则 active，`risk_rules_hash=84a95d7d…`）+ orchestration `:18088`
    （新库 `tellurion_orch_realtest`）+ data-service `:8081`（`DATA_MARKET_SCHEMA=market`、
    `DATA_TIMESCALE_VERIFY=off` 本地研究形态）+ core worker（`-kernels go,event_kernel`）。
    - **① 全闸 build**：无 token 的 `POST /api/strategies` / `POST /internal/.../artifacts` → 401
      `unauthenticated`；带 token create 201 → source 200 → build 202 → `state=succeeded`
      `artifact_hash=e9272e3d…07f4`（703 B）→ validate 200 → promote 200（`X-Actor`）→ resolve
      `status=promoted`；promote 缺 `X-Actor` → 400 `actor_required`。编译回写 401 的修复
      （strategy `c26d6fb`）由本腿复验证：`STRATEGY_COMPILER_ASSET_TOKEN` 经
      `compilerclient` 的 `os.Environ()` 到子进程，回写登记不再 401。
    - **② 三码实测**：draft 合法源 200（exports 含 `on_bar`）；缺入口 → 400
      `entry_export_missing`；`wasi_snapshot_preview1` 导入 → 400 `imports_not_allowed`
      （strategy `6d52785`：编译器拒绝按服务端 wire 码归因，此前落 `compile_failed`）；
      语法错 → 400 `toolchain_failed`；draft 无 token → 401；draft 前后
      `strategy.strategy_definitions` 计数 19→19（不落定义）。
    - **④ 异步 run 真栈**：`POST /api/runs/jobs`（`strategy_ref=st_c5408c27…@0c9f202c…`，3 票 ×
      2024H1）→ job `ad74e848…0fd2` **completed**；worker 日志三连
      `strategy_ref passed the asset promote gate` → `wasm artifact fetched and bound to this run`
      （`artifact_bytes=703`、`abi_version=on_bar/2`、`scope=market`）→ 引擎 `Starting backtest`；
      `run.backtest_results` 落 19 笔、`total_return=0.0270`。负向腿：data-service 不在时同一
      spec 落 `failed`（`[DATA_QUALITY] trading calendar not synced`），fail-closed 不静默跑空。
    - **③ 构建沙箱（容器级）**：nerdctl `internal` 网络 + `read_only` + `cap_drop ALL` 跑
      `go build` exit 0、产物 1,821,780 B 落共享卷；越界/畸形 4 条负向全 400；出网
      `Network is unreachable`。
    - **③ generate 端到端（真栈，同一会话补跑）**：`POST /api/copilot/generate`（真 LLM
      provider，走 `AI_API_URL/AI_API_KEY`）→ 202 job `007be9a9…3ba7`；LLM 产出 →
      staticcheck 过 → **沙箱构建 exit 0** → 资产登记 `strategy_id=st_195cd28b…` /
      `version_hash=27567d89…`，`strategy.strategy_artifacts.status=built`（993 B）→ 终态停在
      promote 人工闸门（`sandbox_rejected`，`blocked_reason=promote_gate`，按 QT-32 设计）。
      `ai.generation_chain` attempt 0 `build_state=passed`（source 1518 B）。共享卷同路径
      验证：沙箱 `POST /v1/exec` exit 0，ai-service 侧 `ls /work/verify` 见 `out.wasm`
      （1,851,573 B）。**本腿暴露并当批修掉两个真缺陷**（agent `f9f0f53` / `af29efd`）：
      ① `wasmBuildEnv` 曾转发整个 `os.Environ()`，容器里的 `HOSTNAME` / DB 口令 / LLM key
      撞沙箱 env 白名单（400，且 chain 的 `build_error` 被空 stderr 吞成空串）；
      ② 沙箱把调用方 PATH 交给子进程，构建报 `go: exec: line 6: go: not found`
      （PATH/HOME/TMPDIR 现由沙箱自持）。负向：带 `HOSTNAME=` 仍 400，白名单 9 条拒绝腿不变。
  - **⑤ 30 票 × 2 年压测（2026-12-12 实测，票池受数据面限制）**：
    - 池 = 数据面**全部可用标的 20 只**：`market.ohlcv_daily_qfq` 共 22 个 symbol，其中 19 只覆盖
      2024-01-02～2025-12-31 各 485 根（另 `600519.SH` 仅 22 根、`600000.SH` 仅 59 根且断档）；
      区间 = 2024-01-02～2025-12-31（2 年）。**库里没有 2023 年数据**，计划的「2023–2024 × 30 票」
      做不到——按 plan §6.2「缺就如实登记」处理，不伪造票池、不把 20 票写成 30 票。
    - 批量内核（`kernel=go`）：job `cac6356c…e435` **completed**，222 笔，`total_return=0.1627`，
      提交→终态 191.8s（服务端 `created_at→completed_at` 191.3s），worker RSS 40.4 MiB。
    - 事件内核（`kernel=event_kernel`）：job `645baf41…c2d5` **completed**，168 笔，
      `total_return=0.5027`，1.15s，RSS 56.4 MiB；两腿均无 5xx。
    - 判据「事件内核耗时 < 批量内核 5×」成立（1.15s vs 191.8s）。
  - **未完成（环境阻塞，如实登记，不得写成通过）**：④ / ① / ② / ③ 五条真栈腿已全部跑通；
    唯一偏差是 ⑤ 的票池与年份受数据面限制（20 票 × 2024–2025，见上），重开条件 =
    data-service 补齐 2023 年与 30 票池后按 plan §6.2 复跑同一脚本。
- **2026-12-15 台账巡视（`TASKS-SWEEP`）**：标题旧写「C3 编译门诊断待做」与正文不符——C3 已于
  2026-12-12 ✅（含 draft 端点），C4 的 worker 取件 / C6 也已落地。状态由 `⬜` 改 `⏸`：
  代码与单测腿全部完成，唯一剩余是 ⑤ 的票池 / 年份受数据面限制（外部依赖），
  重开条件已写在正文；按图例不计入开放项。


> ✅ 2026-12-09 `CORE-V3-TESTPLAN-COVERAGE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V3-TESTPLAN-COVERAGE)。

> ✅ 2026-12-09 `CORE-G0-02-TESTRUN-HARNESS` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-G0-02-TESTRUN-HARNESS)。

> ✅ 2026-12-01 `CORE-V2-V17-ARRIVAL-CAPTURE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V17-ARRIVAL-CAPTURE)。

### CORE-V2-W5-V42-MANUAL-ORDER-SOURCES · 手工单剩余四道闸门的输入腿（触发源/取数口）[P0] ⏸ 2026-12-01 更新

> 档 5（v2 门禁）· 来源：2026-12-01 上级裁决「`OrderChain.Evaluate` 必须从 HTTP 入口被走到；但『走到』不等于每道闸门对每一类订单都适用……未评估的闸门不得显示成通过，也不得因为缺输入就把整单拒掉；『手工单缺预测/ADT/熔断触发源』按 P0 前置单登记，写清**补的是触发源，不是补一个默认值**」· 前置：`pkg/risk` 闸门链与顺序版本化已落（`docs/design/adr-046-amendment-gate-order.md`）
>
> **2026-12-01 进展：硬边界（V-33）已从「不适用」转为真判。** 依据是它的输入腿本来就在场 —— 单票权重上限与版本来自 `CheckOrder` 同一份限额（`risk.ManualOrderBounds`），目标权重由 handler 用 `quantity × 参考价 / 权益` 从同一个 `PortfolioReader` 折出。手工单现在 `verdict=adjudicated`、`evaluated=1`。
>
> **2026-12-01 第二笔：熔断（V-36）已适用，但只裁决接管态。** 接管态读面（`quant.risk_breaker_state`）已在，装配期挂上并启动加载；`active`/读不到 ⇒ `reject`，`clear` ⇒ **仍记 `not_evaluated`**（阈值触发因无权益观测生产者为不可判）。故 `evaluated` 仍是 1、`not_evaluated` 仍是 5（四道不适用 + 熔断适用但未判完）—— 计数看不出这次接线，接线证据是 breaker 行的 reason；查过一半不算判过，这是计数的诚实代价（见 ADR-046 §12）。**剩余四道**（新鲜度/冷静期/换手/流动性）仍不适用，原因见下。
>
> **2026-12-01 第三笔：新鲜度（V-42）的取数口与交易时钟判据已接进手工单链，但阈值未配置 ⇒ 仍不适用。** `ReferenceQuoteReader`（`wiring.LivePortfolioReader.ReferenceQuote`）已注入 handler，链走 `EvaluateContext` + `SessionFreshnessConfig`；三态为 pass/reject/not_evaluated（缺 as-of、日历读不到都记 not_evaluated 并点名，不是 pass）。阈值 `risk.freshness.max_trading_age` / `max_wall_age` **不写代码默认值**：两个都没配 ⇒ 不声明适用，不适用原因显式改写为「阈值未配置」（不再沿用「没有行情时戳取数口」——取数口已经接了）；只配一半 ⇒ 拒绝启动。真实栈仍是 `evaluated=1`、`not_evaluated=5`（见 ADR-046 §12.2）。
>
> **2026-12-01 第四笔：冷静期（V-35.P1）已从「不适用」转为真判。** 接的是**持久化读面**（`quant.risk_cooldown_state` + 只增的触发/解除事件），不是一个新的触发源：`OrderChainConfig.PersistentCooldown` + 启动 `Restore`，请求期按决策时刻判「解冻日是否已过」。三态：active ⇒ `reject`（点名解冻日与触发理由）／读不到或 unknown ⇒ `reject`（未知不是未冷却）／明确 clear ⇒ **`pass`**（冷静期不依赖权益曲线，clear 是真裁决）。真实栈计数变为 **`evaluated=2` / `not_evaluated=4`**。**已知缺口（如实）**：触发侧落库（成交 → `PersistentCooldown.TriggerIfWarranted`）今天没有生产调用点，所以库为空、这道门稳定 `pass` —— 那是「库里确实没有冷却记录」的真话，**不等于冷却机制在生效**（另立 `CORE-V2-W5-V35-COOLDOWN-PRODUCER`）。见 ADR-046 §12.3。

> **2026-12-01 第五笔：流动性门的上限来源已由契约 `v0.22.0` 给出（`parameter_bounds.participation_cap`），ADT 取数口仍缺。** 契约增可选 `ParticipationCap *float64`（`(0,1]`；nil = **未登记**，消费方不得启用门、也不得读成「参与率无限」；显式 0/负/NaN/Inf/`>1` = 非法）。core 读侧 `risk.ManualOrderBounds` 把它填进 `Bounds.ParticipationCap`；装配层据此决定适用性：未登记 ⇒ 门**不在适用集**（**不 503**，reason 点名「上限未登记」）；已登记 ⇒ 声明适用，本链没有 ADT 读数时门记 `not_evaluated` 并点名缺读数（不阻塞下单）；超限才 `reject`。503 只保留给「preset 声明适用、链上却没配置」。`pass` 必须点名 `participation/adt/asof`（新输入 `ADTAsOf`，缺基准日记 not_evaluated）。判据 `TestManualOrderParticipationCapThreeState`（六条子用例）。**仍未收口**：ADT 取数口（`ComputeADT` 在 `pkg/backtest`，`pkg/risk` 不能 import）—— 没有它，登记上限只把门推到 `not_evaluated`。见 ADR-046 §12.5。

> **2026-12-15 第六笔（本批）：四条输入腿全部落地，能真判的仍只有「有真实输入」的那几道。**
> ① **新鲜度**：`wiring.LivePortfolioReader.ReferenceQuote` 对原始日线按 `market.DailyVisibleAt(Date)`
> 补出规范可见时刻（同一根 bar 的 as-of，不是墙钟），`config/analysis-service.yaml` 启用
> `risk.freshness.max_trading_age=4h / max_wall_age=72h`。持仓行仍无时戳 ⇒ 那种情况继续记
> `not_evaluated` 并点名「不可判」。
> ② **换手**：`wiring.TurnoverFillProducer` 在手工单被回执确认成交后按账户记账（与读面共用同一个
> `turnover.Source`）；`risk.turnover.account_id / daily_fraction` 仍是部署事实，**默认未配置 ⇒ 门保持
> `not_evaluated` 并点名「未配置」**（不为凑绿编账户或比例）。
> ③ **流动性**：`wiring.NewADTSource` 把行情 provider 接成 `risk.ADTSource`（口径/算法仍唯一在
> `pkg/backtest`，并剔除截至 as-of 不可见的 bar）；handler 经 `risk.ResolveADT` 填 `ADT/ADTAsOf`。
> 适用性仍由治理面 `participation_cap` 决定，**未登记 ⇒ 不在适用集**。
> ④ **冷静期**：触发侧唯一写入口已接 `risk.NewPersistentCooldownController`，手工单卖出成交
> （成交前成本 + 成交时权益都可算出）经 `ObserveStopLoss` 跑判据，满足阈值才落库；判据不满足时库为空
> 是真话（外部成交回报流仍缺，见 `CORE-V2-W5-LIVE-FILL-FEED`）。
> 判据同批更新：`TestGatePresetGolden`、`TestManualOrderChainAdjudicated_AssertionIsLive` /
> `TestManualOrderChain_RealStack`（evaluated ∈ {2,3}；换手/流动性仍点「未配置/未登记」）。

- **① 目标**：让 HTTP 手工单（`POST /api/execution/orders`）在 `risk.SourceManualOrder` 下把**剩余三道**（新鲜度/换手/流动性）从 `not_evaluated` 变成「逐门有真实输入」——**补的是触发源/取数口**，不是给闸门填默认值。（熔断已于 2026-12-01 接上接管态，只剩阈值触发这一半缺生产者；冷静期已于同日接上持久化读面，只剩触发侧落库的生产调用点；流动性已于同日由契约 `v0.22.0` 补上上限来源，只剩 ADT 取数口。）
- **② 上下文（2026-12-01 实测，事实）**：`ExecutionHandler.createOrder` 只有 symbol/side/type/qty/price；`risk.RiskEngine.CheckOrder` 裁订单（数量/停牌/单票权重），不带参数包语义。剩余三道的输入腿现状：输入新鲜度（2026-12-01 已接线：`ReferenceQuoteReader` 取数口 + `SessionFreshnessConfig` 交易时钟判据；仍缺**制度阈值配置**与**带时戳的行情生产者** —— 持仓行 `broker_position` 无 as-of，门如实记 `not_evaluated`，不为凑 pass 造时戳）／**熔断已接（2026-12-01）：接管态读面接进手工单链，只裁决接管态；仍缺权益观测生产者，阈值触发不可判**／**冷静期已接（2026-12-01）：持久化读面接进手工单链，active/未知 ⇒ 拒、clear ⇒ pass；仍缺触发侧落库的生产调用点（见 `CORE-V2-W5-V35-COOLDOWN-PRODUCER`）**／换手（无日度记账面与当日权益归属）／流动性（**上限来源已解（2026-12-01，契约 `v0.22.0` 的 `participation_cap`，nil = 未登记）**；仍无 ADT 取数口；`ComputeADT` 在 `pkg/backtest`，`pkg/risk` 不能 import，必须由调用方按单一口径算好传入）。
- **③ 要求（重开后）**：① 每个触发源都要有**生产者**（谁在什么时候喂观测/触发/预算开账），没有生产者不许把该门改成适用；② `ManualOrderPreset()` 的适用集只能与触发源同批扩，改一条必须同时改 golden 用例、`e2e/v2/TestManualOrderChain_RealStack`（它断言 `evaluated==2`：硬边界 + 冷静期）与 ADR 台账；③ 闸门需要的数拿不到时仍然 fail-closed（该门拒绝），不得退化成「无约束」。
- **④ 约束与非目标**：**不为凑「全绿」造默认值**（默认 ADT、默认熔断未触发、默认冷却未命中都属于把不可判洗成可判）；杠杆口径已作为**结构性事实**处理（本通道无融资字段，`risk.ManualOrderLeverage`），谁加融资字段必须同批接上这道门；不改 `CheckOrder` 的职责边界（ADR-046 §5.4）；不把 `pkg/backtest` 的 ADT 算法复制进 `pkg/risk`。
- **⑤ 验收（重开后）**：`ManualOrderPreset()` 中每道「适用」门都有真实输入来源的文件/行号或守卫；`go test ./pkg/risk -run 'TestGatePresetGolden|TestOrderChain|TestManualOrderFreshness|TestManualOrderCooldown|TestManualOrderBreaker'`、`go test ./cmd/analysis -run 'TestExecution_(OrderChain|FreshnessGate)'` 与 `./e2e/v2 -run TestManualOrderChain` 同步更新并通过；把任一门的输入源摘掉 ⇒ 对应用例红。
- **⑥ 边界**：触发源归属由各自的产出方决定（权益曲线归组合状态机，ADT 归 `pkg/backtest` 口径，时戳归行情面）；`pkg/risk` 只消费，不生产。
- **部署期决策项：新鲜度阈值**（`risk.freshness.max_trading_age` / `max_wall_age`，2026-12-01 裁决）：
  - **谁定**：部署方运维 / 风控主任，按本部署所服务策略的频率选定；必须**成对**给出（只配一半 ⇒ 服务拒绝启动，因为两条上界互补：只判交易龄会放过「节前收盘价在节后开市那一刻」，那时交易龄恰为 0）。
  - **定了之后行为怎么变**：该门从「不适用（阈值未配置）」变成「适用」。若 as-of 生产者仍未落地，它会**稳定落在 `not_evaluated`**（持仓行 `broker_position` 无时戳 / 取数口无 as-of），`evaluated` 计数不变（仍为 1），响应里新鲜度行的 reason 从「阈值未配置」变成「不可判（缺 as-of）」。
  - **依赖**：必须先有 **as-of 生产者**（带时戳的行情快照，或持仓行提供时戳）。**今天打开阈值不增加任何判断力** —— 只是把「没配」换成「配了但永远判不了」，读起来像接了，实际什么都没判。等生产者落地后，打开阈值是一行配置的事。
  - 推荐值与推导（日线 4h/72h；**66.5h** 是「周五 15:00 收盘 → 周一 09:30 开盘」的墙钟下界，上界低于它每个周一都会被判陈旧）写在 `config/analysis-service.yaml` 的注释里，**不进代码默认值**。
- **重开条件**：① 任一门出现**真实生产者**（例如权益曲线观测开始喂进生产风控、或行情面提供带时戳的快照）；或 ② 出现第一个生产 `Blend` 生产者（与 `CORE-V2-W5-V42-ROUTER-PROD-WIRING` 的重开条件②同源）；或 ③ 实盘通道开启前的门禁评审要求手工单必须逐门可评。三条任一成立即重开。

### CORE-V2-W5-V35-COOLDOWN-PRODUCER · 冷静期触发侧落库（成交 → 判据 → 状态 → 库）[P0] ⏳ 2026-12-01 登记

> 档 5（v2 门禁）· 来源：2026-12-01 冷静期接线时实测「门读的是 `quant.risk_cooldown_state`，但没有任何生产调用点会往里写」· 关联：`CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` ② 的冷静期一行

- **① 目标**：把成交侧的止损已实现亏损接成**唯一写入口** `PersistentCooldown.TriggerIfWarranted`（经 `NewPersistentCooldownController`），使状态行在真实交易里真的会被写、解除真的会留痕。
- **② 上下文（实测，2026-12-01）**：`pkg/trading` 的 `LiveEngine` 已接 `CooldownController`（判据），但用的是 `NewCooldownController`（无持久化，不落库）；`NewPersistentCooldownController` 全仓零生产调用点；`pkg/backtest` 的 run 路径用内存状态机（tick 推进、可复现，故意不落库）。
  - **2026-12-01 更新**：生产构造入口 `pkg/trading.NewWiredLiveEngine` 已落地并调用 `NewPersistentCooldownController`（落库 + 构造时 `Restore`），但**该入口在生产上零调用方**（真实链是 `LiveTrader` + `ExecutionHandler`，没有成交回报流）⇒ 本条仍未收口，见 `CORE-V2-W5-LIVE-FILL-FEED`。
- **③ 要求**：① 落库失败必须上报（不得 `_ =`）：内存保持冷却、库没写 = 重启会丢；② 解除只走 `ReleaseBy(actor, reason)`（落库成功才改内存）；③ 到期与人工放行分 kind（`expired` / `release`）；④ 装配 scope 必须与读面同源（`risk.CooldownScopeDefault`），否则门永远读到「没有冷却」。
- **④ 边界**：不改闸门链与适用集（已由 `CORE-V2-W5-V42-MANUAL-ORDER-SOURCES` 接完）；不把触发判据的阈值接进 `cmd/analysis` 的放行判断（门只按库判到期）；回测路径保持不落库（确定性优先）。
- **⑤ 重开判据**：真实栈的手工单 cooldown 行从「库中没有记录」变成能读出 active／已解除的那一刻。在那之前，这道门的 `pass` 只说明「库里没有记录」，不说明冷却机制在生效 —— 这句话必须同时写在 ADR-046 §12.3 与启动日志里。
- **2026-12-15 进展（写入口已接，本条仍未收口）**：`cmd/analysis/main.go` 在装配持久化读面时同批构造
  `risk.NewPersistentCooldownController`（同一个 `PersistentCooldown`、同一 scope/窗口/判据），经
  `wiring.CooldownStopLossProducer` 挂到手工单成交侧：卖出且成交前持仓成本与成交时权益都可得时，
  按 `(成交价 − 成交前成本) × 成交量 − 费用` 算已实现盈亏并调 `ObserveStopLoss` ⇒ 满足阈值才落库。
  缺成本/权益时**跳过并 Warn**（不拿默认值触发冷却）。单测 `TestExecution_CooldownObserverGetsRealizedLoss`
  钉住「用成交前成本」；`TestExecution_NoRealFillNoProducers` 钉住「未成交不产生观测」。**仍未收口**：
  外部成交回报流（非本服务提交的成交）不在这条链上，且真实栈要出现 active 行还取决于阈值是否被真实亏损命中
  —— 库为空仍是诚实的「没有触发」，不是「冷却已生效」。

### CORE-V2-W5-LIVE-FILL-FEED · 实盘路径缺成交回报流：冷却 / 熔断 / 换手预算在真实链上不可达 [P0] ⛔ 2026-12-01 登记

> 档 5（v2 门禁）· 来源：2026-12-01 收口 `RISK-V35-COOLDOWN-UNWIRED` 时的施工前核查 · 关联：`CORE-V2-W5-V35-COOLDOWN-PRODUCER`、`CORE-V2-W5-V36-BREAKER-TAKEOVER` ⑥、risk 仓 `RISK-V35-COOLDOWN-UNWIRED`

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

### CORE-RISK-SNAPSHOT-RELOAD · risk 快照只在启动期加载一次，无热更新 [P1] ⏸

- **① 目标**：运行期新增 / 调整审批规则后，core 的进程内风控能生效，不必重启。
- **② 上下文**：`cmd/analysis/wiring/risk_rules.go` 在装配期把 risk 快照换算进 `pkg/risk`（`SVC-CORE-RISK-RETIRE` 收口时落的快照换算与 wiring 测试），运行期不再拉取；`config/analysis-service.yaml` 的 `risk_service.resolve_enabled` 也只控制启动期那一次。改风控 = 重启 core。
- **③ 要求**：① 定死刷新触发（定时 / risk 推送 / 审批通过后回调）与失败时的降级口径（继续用旧快照并告警，不是清空）；② 快照切换必须原子，不得出现半份规则；③ 刷新失败不得静默。
- **④ 约束与非目标**：不把 risk 的裁决权搬回 core；不改 `pkg/risk` 的快照格式（那是 `contracts/risk` 的冻结形状）。
- **⑤ 验收**：真栈里改一条规则 → 不重启 core → 下一次判定按新规则执行；破坏验证 = 关闭刷新通道 ⇒ 新规不生效且告警可见。
- **⑥ 边界**：规则真相源归 `tellurion-risk`；本条只做 core 侧的消费与刷新。
- **重开条件**：出现「不重启就要改风控」的运维需求，或 risk 侧提供版本化快照的推送端点。

> **重开条件复核（2026-11-30）**：仍不成立 —— `tellurion-risk:docs/api-schema.md:35` 明写「**未落地**：
> 外部推送通道」，`POST /api/risk/events` 是 core→risk 的回传而非 risk→core 推送；全仓无该运维需求记录。
> 差 risk 的推送端点（或该需求出现）。见 [`reports/test-2026-11-30/summary.md` §8](../reports/test-2026-11-30/summary.md)。

> ✅ 2026-11-30 `CORE-AUDIT-FULLSTACK-2026-11` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-AUDIT-FULLSTACK-2026-11)。

#### 2026-11-13 五角审查 · 档 2（产品设计）

> 来源：`tellurion-docs:docs/reviews/2026-11-13/01-product-design.md`。本档每条先判性质（能力已具备未暴露 / 承诺写高 / 不该做 / 真缺功能），再决定立单或挂起；需主任拍板的标 ⏸ 并写重开条件。

> ✅ 2026-12-01 `CORE-S1-UNATTENDED-AUTH-PATH` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-S1-UNATTENDED-AUTH-PATH)。

### CORE-AGENT-BACKTEST-INITIAL-CAPITAL-DRIFT · agent 的 explore 回测请求缺 `initial_capital`，AD-3 之后必然 400 [P1] 🔶 ①②③ 已落（`tellurion-agent d7df2e3`），④ 被锁闸门挡住 2026-12-01

> 来源：`CORE-S1-UNATTENDED-AUTH-PATH` 第二批重验（重建镜像后实测）· 跨仓：修在 `tellurion-agent`

- **① 判定**：契约漂移，不是鉴权也不是环境。core 侧 `contracts.BacktestRequest.Validate()` 与 [engine.go:671-679](file:///c:/Users/ruoxi/Workspace/tellurion/pkg/backtest/engine.go#L671-L679) 自 AD-3 起要求 `initial_capital` 为正有限值（未填与 0 都拒、不再兜 1e6）；agent 侧 `pkg/ai/client/backtest_client.go:178` 的 `BacktestRequest` 结构**没有这个字段** ⇒ 出网请求恒缺该键，第一次回测就 400。
- **② 证据（2026-12-01，真鉴权隔离栈，镜像按当时 HEAD 重建）**：两轮 explore（服务身份一轮 / admin JWT 一轮）attempt 均 `failed`，错误原文「用户输入错误（client.RunBacktest）：回测请求（HTTP 400，code=bad_request） —— core 以 4xx 拒绝：initial_capital 必填…得到 0」，`ai.experiments` 两行同因；同上栈的负向/正向鉴权探针全绿，说明卡点是请求形状而非凭证。open 姿态同样会红。
- **③ 要求（修复口径）**：① 本金来源必须**单一且可追** —— 取 agent 侧 `pkg/ai/yaml` 生成配置里已有的 `backtest.initial_capital`（现按意图默认 1e6），不另造常量、不在 explore handler 里替用户填；② 出网 body 必须带 `initial_capital`（`omitempty` 不得吃掉它）；③ 判据：单测钉住「出网 body 含 `initial_capital` 且 > 0」，破坏验证 = 去掉该字段 ⇒ 用例红；④ 真栈一轮 explore 的 attempt 到 `completed`（或研究级 `invalid`），且 `ai.experiments` 有终态。
- **④ 约束与非目标**：不在 core 侧恢复 1e6 兜底（AD-3 的裁决就是删掉它）；不改 walk-forward 的必填口径；不用「驱动脚本手工补字段」代替修复。
- **⑤ 边界**：修在 `tellurion-agent`（客户端与 runner）；core 只消费，本仓不动作。

- **施工记录（2026-12-01，`tellurion-agent d7df2e3`）**：
  - **口径实现**：`client.BacktestRequest` 增 `InitialCapital float64`（json tag `initial_capital`，**不带 `omitempty`**：缺键要看得见）。唯一来源 = 本次运行 YAML 的 `backtest.initial_capital`：pipeline 在 `runBacktest` 里唯一一次经 `client.WithInitialCapital` 下传（跨仓冻结的 `BacktestRunner` 签名装不下第四个参数，ctx 是本仓既有的运行期声明通道，同 `WithStockPool`/`WithDateRange`）；`cmd/ai` 与 `agents` / `strategy` 四处 DTO 构造点只搬运、不补默认值。YAML 没声明时下传 0，由闸门拒绝。
  - **出网前闸门**：`RunBacktest` 对「≤0 / NaN / ±Inf」返回 `ErrInitialCapitalInvalid`（三要素：平台配置 / 点名 `initial_capital` / 指向 YAML 来源）且**一次请求都不发** —— 没有声明面的通路（`backtest.run` 工具直接调适配器、无 YAML）就是这样 fail-closed，不发明 1e6。
  - **判据**：agent 仓 `go build ./... && go test ./...` 全绿；新用例 `pkg/ai/client/backtest_capital_test.go`（出网体必带且为正有限；0/负数/NaN/+Inf 必红且零请求；tag 不带 `omitempty`）、`cmd/ai/http_runner_test.go` 两条（250000 原样搬运 / 无声明 fail-closed）、`pkg/ai/pipeline/capital_declaration_test.go`（两次运行 250000 / 700000 各取各的；YAML 缺声明不得补 1e6）。
  - **破坏验证（复红后逐字还原复绿）**：pipeline 来源改写死 `1_000_000` ⇒ 两条 pipeline 用例红；`http_runner` 改 `1_000_000.0` ⇒ 搬运用例红；去掉客户端闸门 + tag 加 `omitempty` ⇒ 负面腿与线上形状用例红。
  - **真栈（`tellurion-realauth`，镜像按 `d7df2e3` 重建）**：`ai.experiments` 10 的「initial_capital 必填…得到 0」不再出现；出网体取证（客户端临时打印 marshal 后 body，抓完逐字还原并重建镜像）为 `…"end_date":"2026-11-13","initial_capital":1000000,"strategy_params":{…}`；同栈 core 探针「带锁（`next_open`/0.001/0.0003）不带本金 ⇒ 400 initial_capital」「同一锁 + `initial_capital=1000000` ⇒ 200 且跑到终态 `invalid`（现金 1e6 未动）」—— 确认 AD-3 未被放宽，且锁闸门先于本金闸门。
  - **④ 未达成（不声称通过）**：三次 explore（run `94b605e1` / `b527e832` / `c70bec66`）attempt 全 `failed`、`stopped=exhausted`、admission `rejected`，错误已从 `initial_capital` 换成 `params_unlocked` —— 卡点是**下一道门**：探索链路没有任何 `locked_params` 声明面（core 闸门 `754cfd9` 之后，无人干预探索按设计一步都跑不下去）。已立 `tellurion-agent:AGENT-V2-V40-EXPLORE-LOCKED-PARAMS`（⏸ 待裁决锁的来源面 A/B/C，推荐 A：YAML 即产物声明面）。**未用驱动脚本手工补字段顶替修复**。
  - **附带发现（本仓不改，另单）**：`docs/openapi.yaml` 的 `BacktestRequest.initial_capital` 仍写 `default: 1000000` 且不在 `required` 列表，与 AD-3「必填、删掉 1e6 兜底」的口径不一致 —— core 文档侧漂移。

> ✅ 2026-12-01 `CORE-WALKFORWARD-REPORT-NONFINITE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-WALKFORWARD-REPORT-NONFINITE)。

### CORE-WALKFORWARD-LEAKAGE-ENTRY · 生产 WFA 入口：隔离带强制 + 服务端测试窗锁 + 报告自证（含跨仓消费者破坏性变更）[P1] 🔶 core 腿已落，消费方待跟

> 来源：2026-12-01 对抗复核（临时仓 `tw-adv-v27` @ `40b8151`，`adv_purge_embargo_test.go` / `adv_oos_lock_test.go`）· 依赖：无

- **① 目标**：`POST /api/walkforward` 与 `/api/batch` 的 walk-forward 一律带**真**隔离带；未锁定测试窗的 WFA 报告不得声称「OOS 有效」；批量侧 WFA 失败必须是**任务失败**。
- **② 上下文（三处 fail-open）**：(a) `cmd/analysis/handlers_walkforward.go` 与 `pkg/backtest/batch/batch.go` 都不设 `PurgeEmbargo`/`TestWindowLock` ⇒ 所有真实 WFA 报告折间 gap 恒为 0；(b) `batch.runSingleTask` 把 `wfErr` 只写成一条 Debug（"Walk-forward skipped for this task"）后任务仍 completed ⇒ 泄漏触发的作废退化成「少一份报告」；(c) 锁可选且可重铸 —— `OOSLock.Digest` 是无密钥自算指纹，客户端把 `test_days` 改大后重铸一把自洽的锁，`Verify` 照样放行。
- **③ 要求**：① 缺隔离带（缺字段 / 两项皆 0 / 负数）⇒ 400 且不产出报告，不代填魔数默认值；② 测试窗锁由服务端按同一份交易日历签发并进程内登记，**不接受客户端递交的锁**（带 `test_window_lock` 直接 400），同一身份（策略⊕股票池⊕起止日期）改参即拒；③ 每份报告带 `leakage_control` 自证块（生效隔离带 + 来源、锁 Digest/折数/签发时间、`oos_valid`/`oos_status`）；④ 批量 `run_walk_forward=true` 要求 `wf_purge_days + wf_embargo_days ≥ 1`，批量不签发锁 ⇒ 结果显式 `oos_valid=false`/`unlocked` + 警告；⑤ WFA 任一失败（含引擎未装配、股票池为空、日历取不到）⇒ 该任务 `failed`。
- **④ 约束与非目标**：只动 `cmd/analysis`、`pkg/backtest/batch`、`docs/openapi.yaml` 与对应测试；不动 `pkg/ledger` / `pkg/risk` / `pkg/mining` / `internal/repoguard/**` / `pkg/backtest/walkforward`；不引入存储（`walk_forward_reports` 持久化已退役）；不改回测数值语义。
- **⑤ 验收（可机械执行）**：`TestADV_BandCanNeverBeSkippedSilently`（隔离带缺失/为 0/为负 ⇒ 400 且零窗口请求）、`TestADV_LockOmission_CannotBypass`（摘掉锁的改参请求仍被拒且不再跑窗口）、`TestADV_LockForgery_ClientLockRejected`（库内自洽的伪造锁 ⇒ 入口 400）、`TestADV_BandAndLockAreAttested`（报告 Digest 与同日历同参数独立算出的锁一致）、`TestADV_BatchWalkForwardRequiresBand` / `...FailureFailsTask` / `...BandIsAppliedAndUnlocked` 常驻绿；破坏验证：去掉 handler 的 `purge_embargo` 守卫 ⇒ 隔离带用例复红，把批量 `wfErr` 改回 Debug ⇒ 任务失败用例复红（临时 worktree 内做，共享树只留终态）。
- **⑥ 边界 / 跨仓消费方（破坏性变更）**：`POST /api/walkforward` 现在要求 `purge_embargo`、带 `test_window_lock` 直接 400；`/api/batch` 的 `run_walk_forward=true` 需要 `wf_purge_days`/`wf_embargo_days`。**待跟**：`tellurion-ui:UI-WALKFORWARD-LEAKAGE-ENTRY`（`web/src/pages/WalkForwardBatch.vue` 的 `handleWalkForward` 未带 `purge_embargo`；批量 tab 未带 `wf_purge_days`/`wf_embargo_days`）、`tellurion-agent:AGENT-WALKFORWARD-LEAKAGE-ENTRY`（`pkg/ai/tools/builtin/walkforward_tool.go` 未带 `purge_embargo`，部署后该工具会 400）。core 侧不改这两仓；锁记录的已知边界（进程内存、重启后首跑重签、身份键不含 `strategy_params`/数据版本）写进 openapi 与代码注释。

- **施工记录（2026-12-01，`e4e13ac`）**：`cmd/analysis/walkforward_leakage.go` 新增自证块与服务端锁登记（`LeakageControl` / `oosLockRegistry`：按身份签发、复判、失败回滚）；`handlers_walkforward.go` 强制 `purge_embargo`（缺/0/负 ⇒ 400）、拒收客户端 `test_window_lock`、成功响应并入 `leakage_control`（先让报告自己的 `MarshalJSON` 处理 NaN/Inf，再挂自证块，不破坏 `null + undefined_metrics` 口径）；`pkg/backtest/batch` 增 `wf_purge_days`/`wf_embargo_days` 与 `Run` 守卫、WFA 失败判任务失败、结果带未锁定自证块。
  - **判据（实跑）**：`go test ./pkg/backtest/batch/ ./cmd/analysis/ -count=1` → `ok 0.129s` / `ok 6.696s`（含 `TestADV_BandCanNeverBeSkippedSilently` / `TestADV_LockOmission_CannotBypass` / `TestADV_LockForgery_ClientLockRejected` / `TestADV_BandAndLockAreAttested` / `TestADV_BatchWalkForward*`）。
  - **破坏验证（临时 worktree `tw-leak-verify` @ `e4e13ac`，用完即删，共享树只留终态）**：① 把 handler 的 `purge_embargo` 守卫拆掉 ⇒ `TestADV_BandCanNeverBeSkippedSilently` 复红（缺隔离带的请求从 400 变 500）；② 把 `runSingleTask` 的 `wfErr` 改回「只记 Debug、照常 completed」⇒ `TestADV_BatchWalkForwardFailureFailsTask` 与 `...ConfigMissingIsTaskFailure` 复红（`got "completed"`）。两处逐字节还原后复绿。
  - **顺带发现（登记不实施，属 contracts 仓）**：`domain.WalkForwardParams` 没有 json tag，`encoding/json` 只做大小写不敏感匹配 ⇒ 原 handler 直接绑 `backtest.WalkForwardRequest` 时，openapi/前端/agent 发的 `walk_forward_params`（snake_case）**整段被静默丢弃**、按默认 250/60/60 跑。本单在 handler 侧新增线上形状 DTO（`walkForwardRequestPayload`）显式绑定，使「请求里写的窗口参数」真的生效；contracts 加 tag 属另一仓，未动。

### CORE-V2-V43-P5-REPORT-EVIDENCE · core 消费报告类证据 + walkforward 产 OOS 证据（B3）[P1] ✅ 2026-12-15

> 拆分来源：`tellurion-orchestration:docs/TASKS.md` 的 `ORCH-V2-V43-P5-REPORT-EVIDENCE`（B1/B2 已落，B3 待做；该单重开条件 ① = 开始 B3，落点在 core）· 设计：`tellurion-docs:docs/design/v2-0-implementation-design.md` §1 `I-V43.P5` / §3 `E-V43-1`；裁决 [ADR 0007](https://github.com/rx-dev-s/tellurion-orchestration/blob/main/docs/adr/0007-evidence-assembly-ownership.md)（证据账本归 orchestration，core 只消费成品）· 契约：`tellurion-contracts v0.34.0` 的 `evidence/`（`OOSPayload` / `Pack` / `Class` / `Status`）· 依赖：编排 `POST /api/runs/jobs/{id}/oos-evidence` 已注册且策略表登记 `service` 角色（orch 2026-12-15 补齐）

- **① 目标**：让「样本外过没过」在证据账本里有**结论**：core 的 `POST /api/walkforward` 算完报告后，按调用方给的锚点把 `kind=oos` 结论写进编排账本；core 的 champion 阶段面消费账本成品（`absent` 进 missing、`unavailable` 透传 503）。
- **② 上下文（实测）**：消费侧已落（`cmd/analysis/champion_evidence.go` 读 `GET /api/runs/{id}/evidence-pack`，`ledgerClassOf` 三态；`champion_stage_source.go` 的 `mergeEvidence` 把 `shadow_comparison` / `oos_conclusion` 填进 `champion.StageRequest`；`handlers_champion.go` 遇 `unavailable` 回 503 `evidence_unavailable`）。生产侧此前缺失：`handlers_walkforward.go` 只计算并返回报告、不落账本，账本的 `oos_conclusion` 永远 `absent`。
- **③ 要求**：① 请求新增可选锚点 `evidence{candidate_run_id, candidate_version_hash}`（严格解码下也是已知字段；缺省 = 纯计算、不产证据）；② 报告算完后构造 `evidence.OOSPayload`（`basis=out_of_sample`、`report_ref=core://walkforward/<run_id>`、`report_hash=sha256(报告 JSON，加入 oos_evidence 之前)`、`completed=true`、`passed=report.overall_pass`、`windows=len(report.windows)`、`isolation_gap_days` / `train_days` / `test_days` / `step_days` 取**服务端签发锁**的解析值）并 `POST` 编排；③ 响应新增 `oos_evidence` 状态块：`present`（201/200 写入成功）/ `not_evaluated`（无锚点或构造不出合格载荷，点名缺什么）/ `unavailable`（未接线或写入失败）——**写入失败不改报告 200 语义**；④ 判不了就 `not_evaluated` 并写明原因，不构造半成品、不把未判定伪装成 pass。
- **④ 约束与非目标**：只动 `cmd/analysis`、`docs/openapi.yaml` 与对应测试；不碰 contracts（复用 v0.34.0 的 `evidence.OOSPayload`）；不改 `tellurion-orchestration` 仓代码；不新增存储（WFA 仍是纯计算，不复活 `walk_forward_reports`）；不改引擎数值语义与既有 `leakage_control` 口径。
- **⑤ 验收（可机械执行）**：`go test ./cmd/analysis/ -run 'TestOOSEvidence|TestWalkForwardHandlerOOSEvidence|TestWriteWalkForwardReport' -count=1 -v`；`TestOOSEvidencePayload_*` / `TestOOSEvidencePublisher_*` / `TestPublishWalkForwardOOSEvidence_*` / `TestWalkForwardHandlerOOSEvidence_*` 全绿。破坏验证（独立 worktree，还原后复绿）：① 写入失败改成 500 ⇒ `..._PublishFailureKeepsReport` 红；② 无锚点也发布 ⇒ `..._NoAnchorDoesNotPublish` 红；③ `report_hash` 覆盖到「加了 oos_evidence 的终态体」⇒ 响应自证复算用例红。
- **⑥ 边界 / 跨仓**：`report_ref=core://walkforward/<run_id>` 是 core 侧身份坐标（core 不持久化 WFA 报告，`SVC-CORE-RUN-RETIRE`），内容由 `report_hash` 钉住；调用方保留响应即保留证据内容，账本只存结论与坐标。编排侧无需改动（B1 写入口 + 2026-12-15 的 `service` 策略表已就位）；消费侧三态口径见 `champion_evidence.go` 文件头。
- **重开条件**：① 编排侧要求 core 额外报告类 kind；② WFA 报告改为持久化（那时 `report_ref` 应指向真正的取回端点）；③ 调用方要求 core 自行解析 `candidate_version_hash`（需先有「策略 → 当前版本」的权威读口）。

- **施工记录（2026-12-15）**：新增 `cmd/analysis/walkforward_evidence.go`（`oosEvidencePublisher` + HTTP 写入口、`newOOSEvidencePayload` 载荷构造、`publishWalkForwardOOSEvidence` 三态折装）；`handlers_walkforward.go` 请求增可选 `evidence` 锚点、成功响应增 `oos_evidence` 状态块（摘要覆盖「报告 + leakage_control」去掉 `oos_evidence` 的规范 JSON）、`mergeJSONObject` 泛化为 `mergeJSONKey`；`main.go` 装配 `newOOSEvidencePublisher`；`docs/openapi.yaml` 增 `WalkForwardRequest.evidence`、`WalkForwardReport.oos_evidence` 与 `OOSEvidenceStatus`。消费侧沿用 2026-12-01 既有实现（`champion_evidence.go` / `champion_stage_source.go`），本单未改其代码。
  - **判据（实跑）**：`go test ./cmd/analysis/ -run 'TestOOSEvidence|TestPublishWalkForwardOOSEvidence|TestWalkForwardHandlerOOSEvidence|TestWriteWalkForwardReport' -count=1` → `ok tellurion/cmd/analysis`（新增 12 条顶层用例：载荷构造 4 / HTTP 写入 5（4 子用例 + 半成品拒绝）/ 状态折装 4，含写入失败、未接线、缺版本、无锚点）。消费侧 `go test ./cmd/analysis/ -run 'TestChampionHandlers|TestFactorStageSource|TestLedgerClassOf|TestOrchestrationEvidencePackReader|TestProductionStageSource|TestShadowComparisonOf'` 全绿；`go build ./cmd/analysis/` / `go vet ./cmd/analysis/` / 改动文件 `gofmt -l` 均无输出。
  - **全包实跑**：`go test ./cmd/analysis/ -count=1` 唯一红为 `TestAIProxy_UnresolvableHostFailsOnFirstCallNamingEnv`（本沙箱出网策略对该请求返回 403；在干净 HEAD `403dfb0` 的独立 worktree 复跑同样红，与本单无关），其余（含 DB 用例按 `TEST_DATABASE_DSN` 未设置 SKIP）全绿。
  - **破坏验证（独立 worktree `/tmp/wt-b3-verify` @ `dafbe4d`，逐字节还原后复绿）**：① 写入失败改 `500` ⇒ `TestWalkForwardHandlerOOSEvidence_PublishFailureKeepsReport` 红（want 200 got 500）；② 无锚点也发布 ⇒ `..._NoAnchorDoesNotPublish` 红；③ `report_hash` 改成 hash 空体 ⇒ `..._PresentIsVerifiable` 红（响应删键重编码复算不一致）。

### CORE-V2-V40-LOCKED-PARAMS-ENTRY · 回测入口强制 `locked_params`：未锁定拒跑 + 锁定但改过检出 [P1] 🔶 core 腿已落，消费方待跟

> 档 5（v2 门禁）· 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §W5 `I-V40.P2` / 判据 `E-V40-1`；高层设计 V-40.P2「锁定不可改：调用方只能提供允许变化的输入；试图覆盖锁定参数即失败」· 依赖：无（`I-V40.P1` 的 Skill 契约是锁的**来源**，不是本单前置 —— 本单只保证「声明值 == 实际值」）

- **① 目标**：`POST /api/backtest`（同步 legacy 与异步 job 两条腿）在**执行/提交之前**强制参数锁定：没有 `locked_params` 的运行不得被当作可复现结果（拒跑，不产出任何产物）；声明了锁定但与实际运行参数不一致的，必须被检出并拒绝。
- **② 上下文（门禁未建时的实测口径）**：入口此前对「这次 run 用什么测量口径跑」没有任何前置声明 —— `slippage_rate` / `commission_rate` 来自部署配置、`fill_timing` 来自请求或默认，结果面与 provenance 都没有可区分「同一口径下的两个样本」与「两个口径」的声明。施工中还实测到一个更要紧的缺陷：**滑点有两套默认值并存** —— 撮合（执行服务 fixed 模型）未配置时用 `fees.FixedSlippageRate`（0.1%），`backtest.Config` 的默认却是 `fees.DefaultSlippageRate`（0.01%），于是①同一个 run 里进场走执行服务付 0.1%、止损/止盈出场走 `Tracker.ExecuteTrade` 只付 0.01%；②配置里写 0.0001 既不等于「不配置」，也不等于文档声称的默认值 —— 配置项在骗人。已在同一收口批次里合并为单一口径（见下条施工记录）。
- **③ 要求**：① 三个键全部必填（`fill_timing` / `slippage_rate` / `commission_rate`），半套锁定等于没锁；② 缺锁定 ⇒ `params_unlocked` + 400，**不执行、不落库、不提交编排**；③ 锁定值 ≠ 实际值 ⇒ `locked_params_drift` + 400，点名键、锁定值、实际值；④ 未知键 / 缺项 / 非已知成交口径 ⇒ `locked_params_invalid` + 400（fail-closed，不静默忽略）；⑤ 「实际值」单源取自引擎读口（`EffectiveCostCaliber` + `EffectiveFillTiming`），闸门不得自己另算一套。
- **④ 约束与非目标**：只动 `cmd/analysis`、`pkg/backtest`（新增只读访问器）、`docs/openapi.yaml` 与对应测试、`e2e/tests` 的那条真栈用例；不动 `pkg/risk` / `pkg/ledger` / `internal/repoguard/**` / `pkg/backtest/walkforward`；**不改**冻结四契约（`locked_params` 是 API 层声明，不进 `BacktestRequest`、不进 `run_spec_hash`）；不改引擎算法与指标口径；不新增存储（provenance 列清单仍冻结在 QT-63）。
- **⑤ 验收（可机械执行）**：`go test ./cmd/analysis/ -run TestLockedParams -v` 全绿（11 条：缺块拒跑 / 覆盖检出 / 配置旋钮≠实际口径 / 一致放行 / 未知键 / 缺项 / 空块 / 野成交口径 / 异步缺块不提交 / 异步改过不提交 / 异步一致提交）；两条腿都断言「零执行、零落库、零提交」。
- **⑥ 边界 / 跨仓消费方（破坏性变更）**：core 的锁只保证「声明值 == 实际值」，**锁的来源可信性**（谁能签发锁定值）归 `tellurion-agent` 的 Skill 契约（`I-V40.P1`）。当前入口要求锁定块 ⇒ 任何还没带 `locked_params` 的消费方会 400。**待跟**：`tellurion-agent:AGENT-V2-V40-LOCKED-PARAMS`（`pkg/ai/tools/builtin` 的回测工具未带 `locked_params`，部署后会 400；同时是 Skill 契约的落点）、`tellurion-ui:UI-V2-V40-LOCKED-PARAMS`（`web/src/pages` 的回测提交未带 `locked_params`）。**2026-12-01 真栈实测补一条**：无人干预探索链路（`pipeline.runBacktest` → `HTTPBacktestRunner`）同样没有锁声明面，本金补齐后每次回测仍 400 `params_unlocked`，见 `tellurion-agent:AGENT-V2-V40-EXPLORE-LOCKED-PARAMS`（⏸ 待裁决锁的来源面）。**挂起（本仓后续单）**：见 `CORE-V2-V40-LOCKED-PARAMS-RECORD`。

- **施工记录（2026-12-01，`754cfd9`）**：
  - `cmd/analysis/backtest_locked_params.go`（新）：闸门本体。三个 wire code 分开（`params_unlocked` / `locked_params_invalid` / `locked_params_drift`），`DisallowUnknownFields` + 三键必填 + 成交口径枚举校验；费率比对容差 1e-12（只为吸收末位浮点差，远小于任何有经济含义的档位）。
  - `pkg/backtest/cost_caliber.go`（新）：`Engine.EffectiveCostCaliber()` —— 实际口径的唯一读口，滑点复用 `effectiveExecutionCost`（与 provenance 的 `run_spec_hash` 同源）、佣金取 `WithDefaults` 后的 `config.CommissionRate`；零值引擎（`&backtest.Engine{}`）不 panic，如实回落 `config`（0/0）。
  - `cmd/analysis/handlers_backtest.go`：`backtestRequestEnvelope` / `asyncBacktestRequest` 各加 `locked_params`（API 层字段，同 `market` 的理由不进冻结契约）；同步腿在 `runner.RunBacktest` 与放宽写超时**之前**过闸门，异步腿在 `tasks.Submit` **之前**过闸门；通过后记一条 Info（成交口径 + 两项费率）作为审计留痕的起点。`api_index.go` 描述同步更新。
  - `docs/openapi.yaml`：`BacktestRequest` / `CreateJobRequest` 增 `locked_params`（指向新 `components/schemas/LockedParams`），`POST /api/backtest` 的 `400` 写明三种 code 的语义与「两条腿同一道闸门」。
  - **判据（实跑）**：`go test ./cmd/analysis/ -run TestLockedParams -count=1 -v` → 11/11 通过；`go test ./cmd/analysis/ -count=1` → `ok 6.622s`；`go build ./... && go vet ./...` 全绿。
  - **本仓全量（实跑）**：`go test ./... -count=1` → 除 `tellurion/e2e/tests` 外全绿；该包含两条**需要活栈**的用例（`TestOHLCVAPI_DataRetrieval` 报 `start_date and end_date required`、`TestExecutionService_OrderPersistence` 报 `OHLCV not found`），失败原因是本机没有已同步数据的 e2e 栈，与本单无关（同包含 `TestBacktestAPI_EndToEnd`，本单已给它补上锁定块，待活栈复跑）。
  - **破坏验证（临时 worktree `tw-v40-verify` @ `754cfd9`，用完即删，共享树只留终态）**：① 让 `enforceLockedParams` 直接 `return nil`（闸门未建）⇒ 9 条拒跑/检出用例复红（`MissingBlock` / `Override` / `ConfiguredRate` / `UnknownKey` / `Partial` / `Empty` / `UnknownFillTiming` / `AsyncUnlocked` / `AsyncDrift`），3 条放行型用例仍绿（符合预期）；② 把 `EffectiveCostCaliber` 的滑点源从 `effectiveExecutionCost()` 改成 `e.config.SlippageRate`（比对了但比错了）⇒ `ConfiguredRateIsNotEffectiveRate` 与两条放行用例复红。两处逐字节还原后复绿。
  - **顺带发现（登记不实施，属其他仓/其他单）**：异步信封仍接收 `commission_rate` / `slippage_rate` 却**不写进 run_spec**（`buildAsyncRunSpec` 不转发），所以这两个字段在异步腿上一直是装饰；本条不改它的语义，只把「声明值 == 实际值」钉死 —— 异步腿的锁定口径因此按部署实际值比对。
  - **同批收掉的缺陷（`滑点两套默认值`）**：`pkg/backtest/constants.go` 的 `DefaultSlippageRate` 改为别名 `fees.FixedSlippageRate`（0.1%，= 撮合口径），`engine.go` 的 `NewEngine` / `NewEngineWithOptions` 都把 config 的生效值显式交给执行服务（删掉 REV-19 的 `explicitSlippageRate` 与「传 0 让执行服务回落」）。效果：未配置 ⇒ 两条成交路径都 0.1%（生产进场数值不变）；显式配 0.0001 ⇒ 两条路径都 0.01%（此前 tracker 那条是否跟随纯属巧合）。**行为变更只有一处**：止损/止盈出场与无执行服务兜底路径从 0.01% 提到 0.1%（更保守），已写进 `docs/SPEC.md`「滑点口径」。
    - 用例：新 `pkg/backtest/slippage_caliber_test.go` 钉「未配置时 配置默认值 == 执行服务值 == 闸门读口值 == fees.FixedSlippageRate」、「显式 0.0001 两条路径同值」、两个构造器同默认；`constants_drift_test.go` 把该常量的别名目标改为 `fees.FixedSlippageRate` 并加 `NotEqual(fees.DefaultSlippageRate, ...)`；原 `engine_rev19_slippage_test.go` 被上述用例取代后删除（REV-19 的装配语义仍在，只是不再需要「抓默认值覆盖前的原始值」这套绕法）。
    - **破坏验证**：① 把 `DefaultSlippageRate` 改回 `fees.DefaultSlippageRate` ⇒ `TestSlippageCaliber_*` 与 constants 漂移守卫复红；② 删掉 `NewEngine` 里 `SlippageRate: config.SlippageRate` 那一行（回到「传 0 回落」）⇒ 两条 `TestSlippageCaliber_*` 复红。逐字节还原后复绿（在隔离 worktree `tw-v40-caliber` 做，共享树只留终态）。
  - **顺带发现的残留（已升级为缺陷 + 外发单，见下两条）**：`fees.DefaultSlippageRate`（0.01%）仍留在 contracts，且仍是 `fees.DefaultAShareFees` 的默认 —— 「回测 0.1%、模拟盘 0.01%」的对比失真，登记为 `CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT`，外发给 `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH`。

> ✅ 2026-12-01 `CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT)。

> ✅ 收口日期未记 `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH)。

### CORE-V2-V40-LOCKED-PARAMS-RECORD · 锁定值的持久化与执行侧复验 [P2] 🔶 (b) 已交付：异步车道显式标 `unverifiable`；(a) 待冻结重开

> 档 5（v2 门禁）· 来源：`CORE-V2-V40-LOCKED-PARAMS-ENTRY` 施工中实测的两处缺口 · 跨仓：`tellurion-agent`（`I-V40.P6` 审计）· 依赖：(b) 已按 2026-12-01 裁决落地（异步车道显式 `unverifiable`）；(a)「锁定块进 run 身份面」转登记为 ADR-043 §7 下的冻结重开条件（需 core/contracts/orchestration 三仓同批）

- **① 目标**：一次 run 的锁定值能被**事后审计**（不是只留在入口日志里），且异步腿在**执行期**（worker 领取后）再验一次口径，防止「创建期口径一致、执行期部署配置被改」。
- **② 上下文**：本条（`754cfd9`）只在入口比对一次并打结构化日志；`run.quant.run_provenance` 的列清单冻结（14 列，QT-63），加列要 core/data/orchestration 三仓同批，故未落库。异步腿的真实执行在 worker 进程（`internal/orchestrationworker/executor.go`），入口无法替它复验。
- **③ 要求**：① 锁定值（或它的摘要）+ 校验结论进入 run 的机器可读身份面；② worker 执行前按同一读口复验，不一致即让作业失败并点名键，不得「照跑」；③ 读面若新增字段，须同时更新 openapi 与跨仓消费口径。
- **④ 约束与非目标**：不为此解冻 provenance 列；不在入口重复实现执行期校验；不改变 `run_spec_hash` 口径。
- **⑤ 验收（2026-12-01 裁决改写）**：异步回测车道的 run 从 **202 回执 / 任务面读 / 结果面读** 三处都读得到 `locked_params_verification = unverifiable`；同步（含技能宿主）车道读 `verified`；存量行读 `unrecorded`。破坏验证：去掉标注、或让两路都报 `verified`，判据必红。(a) 落地时再补「锁定值从身份面读得出 + 执行期漂移 ⇒ failed」两条。
- **⑥ 边界**：审计读面归 `tellurion-agent`（`I-V40.P6`）；core 只记**校验结论**，不复制锁定值原字节（原字节归 `run.skill_jobs` / `run.run_evidence` 承载）。
- **重开条件（2026-12-01 主任裁决改写；原「三条同时成立才开工」的口径作废）**：
  1. **（保留为 (a) 的重开条件）锁定值进 run 的身份面**：`quant.run_provenance` 加列，或 run_spec 携带锁定块且 `run_spec_hash` 口径不变 —— 二者都要 core/contracts/orchestration 三仓同批。**冻结面出现合法重开窗口时一次性落，不得分期**；在此之前不动那 14 列、不在别的仓的表上补键。
  2. **（已满足）技能车道已承载**：`tellurion-orchestration` 的 `run.skill_jobs`（`locked_params_raw` 原字节 + `locked_params_hash`）与 `run.run_evidence`（+ `core_run_id`）是锁定值的机器可读身份面；core 同步入口每次执行都复验，`internal/coreskill` 把 `locked_params_drift` 等三码按不可重试落 failed。
  3. **（本条交付）异步车道显式标注不可复验**：异步回测车道**不得静默地**没有执行期复验 —— 它必须在读面显式说自己是 `unverifiable`，同步/技能车道说 `verified`，存量行说 `unrecorded`；三处读面（202 回执 / 任务面 / 结果面）口径一致，且任何一处都不得回落成 `verified`。
- **本轮交付（2026-12-01，按 (b) 收口）**：
  - 结果面：`run.backtest_results.locked_params_verification`（Migration 076，`verified` / `unverifiable` / `unrecorded` 三值 CHECK，列默认 `unrecorded` 只服务存量行与旁路 SQL）；`storage.SaveBacktestResult` **写入期强制表态**，空值 / `unrecorded` 直接拒（错误点名字段与两条车道的正确取值）。
  - 写入口径：同步与技能车道（走 core 同步入口）由 `job.SaveSyncResult` 写 `verified`；worker 异步车道由 `ResultStoreSink` 与 `Executor.recordFailure` 写 `unverifiable`。签名加参数，编译期强制每个写入点想一次「我是哪条车道」。
  - 读面：`GET /api/backtest/{id}` 的 `locked_params_verification`、异步 202 回执的同名字段、任务面 `jobMapFromTaskState` / `jobMapFromTaskView` 的同名字段；`openapi.yaml` 已同步。存量行（无该键）由 `job.mapToJobRecord` 显式回落 `unrecorded`。
  - 判据：`go test ./cmd/analysis -run TestLockedParams -v`（13 条，其中 4 条 `TestLockedParamsVerification_*`）、`go test ./internal/orchestrationworker -count=1`、`go test ./pkg/backtest/job -count=1`、`go test ./pkg/storage -run "TestBacktestResultLockVerificationDDL|TestSaveBacktestResultRequiresLockVerification" -v`；破坏验证见 `reports/v2/E-V40-1/mutation.log`（三种改坏：摘掉异步标注 / 两路都报 verified / 空值回落 verified）。
  - (a) 的登记：ADR-043 §7「未来消费者要求一条 API 拿到状态必须回到本条评审」之下，追加「锁定块进 run 身份面」的**重开条件**（tellurion-docs 同批提交）。
  - **执行期复验（2026-12-09，`I-V40.P3` 成本侧已落）**：worker 的 `specEnvelope` 现解析 `commission_rate/slippage_rate/seed`（`CaliberFromSpec`），`Executor.Execute` 在 `RunBacktest` **之前**用引擎实际读口（`EffectiveCostCaliber` / `EffectiveSeed`）比对——成本声明了且不等 ⇒ **拒跑**（`locked_params_drift`，写 failed 行、错误点名键，不落正常产物）；成本相等 ⇒ `ResultStoreSink` 写 `verified`（不再恒 `unverifiable`）；`seed` 声明但引擎不同（引擎无随机路径，seed 只进 provenance/hash）⇒ 如实 `unverifiable`（不冒充 verified）。**边界**：锁定值来自 run_spec 顶层（研究协议 / 任何携三键的 spec 都覆盖），**不依赖** (a) 的「锁定块进身份面」——那条仍冻结。判据：`go test ./internal/orchestrationworker -run TestExecute_ -v`（3 条：drift 拒跑 / match verified / seed unverifiable）+ 独立 worktree 破坏验证（关掉核对 ⇒ `TestExecute_CostDriftRefusedPreRun` 红）。

- **重开条件复核（2026-12-01 裁决前记录；结论已被上面的裁决与交付覆盖，保留作证据）**：
  1. **落点（不成立）**：`run.backtest_jobs.request_json` 必须是 `contracts.BacktestRequest`（`tellurion-orchestration:internal/queue/skilljob.go:8`、`internal/queue/ddl.go:337`），而 core 的异步 run_spec 是固定键拼装、**不转发锁定块**（`cmd/analysis/orchestration_jobs.go:291-312`）—— 往里补键＝在别的仓的表与契约上自造列。编排侧确有「等价物」，但不在本车道：技能走独立车道 `run.skill_jobs`（`locked_params_raw` 原字节 + `locked_params_hash`，`internal/queue/ddl.go:344-358`），审计落 `run.run_evidence`（同名两字段 + `core_run_id`），执行时由 `internal/coreskill` 把原字节拼进 core 的 `POST /api/backtest`（`internal/coreskill/client.go:245-269`）。那是 `I-V40.P3` 的宿主腿，不是 run_spec 携带；orch 也没有「同一 spec 带/不带锁定块 ⇒ hash 不变」的用例。
  2. **审计读面（不成立）**：agent 的技能契约仍自述「内部契约、跨仓 wire 挂起」（`tellurion-agent:pkg/ai/skill/spec.go:8-14`），未声明「锁定值从哪个读面取」；`ai.skill_runs` 是 agent 自持的调用流水（`pkg/aistore/schema.go:332-360`），不是 core run 的身份面 ⇒ core 侧仍无对应写入点。
  3. **失败语义（core 单实现已具备；两路一致性用例写不出）**：`enforceLockedParams` 唯一实现、三码唯一（`cmd/analysis/backtest_locked_params.go`）；技能车道的每次执行都打 core 的同步信封（含 `strategy`），经**同一道**闸门复验（`cmd/analysis/handlers_backtest.go:431`），400 三码在 `internal/coreskill` 是「不可重试 ⇒ 立即 failed + 原码」（`internal/coreskill/client.go:166-176`）—— 执行期复验在技能车道上事实上已生效。但异步**回测**车道只在创建期比一次（`handlers_backtest.go:282-286`），执行期 `Executor.Execute` 直接进内核（`internal/orchestrationworker/executor.go:111`），没有锁定块可复验 ⇒ 第 3 条要求的两路断言只能覆盖一半。
  - **记账落点（原始卡点，未变）**：`quant.run_provenance` 仍是 QT-63 ⑦ 的 14 列（`pkg/persistence/types.go:17-32`）；ADR-043 D1 冻结读面 15 键 / 14 列，§4.1 明确**不采纳**可扩展 envelope，§7 要求「不得自行往 `ProvenanceView` 加键」；`params_json` / `strategy_ref_input` 各有既定语义，混装锁定块即污染 `params_hash` / 策略引用；「事后从结果反推」被本条验收明确排除。
  - **解锁方式（已于 2026-12-01 裁决为 (b)，见上方「本轮交付」；(a) 转登记为冻结重开条件）**：原二选一 —— (a) 给 `run_spec`（或 `BacktestRequest`）一个受控锁定块字段，并同批钉住 `run_spec_hash` 不变 + provenance 加列（core/contracts/orchestration 三仓同批）；(b) 承认「锁定值只由技能车道的 `run.skill_jobs` / `run.run_evidence` 承载」，据此改写本条 ①③（core 只保留技能车道的执行期复验）。



### CORE-S1-EXIT-EVIDENCE · S1 出口整链验收：无人干预连续 100 次实验 [P1] ⏸ 前置不成立（等隔离全栈 + LLM 配额）

> 档 2（产品设计）· 来源：01-product-design P1-1 · 顺序 2-1 · 依赖：agent 探索循环、data 数据面、risk、orchestration；开工前先证伪 LLM 配额与数据覆盖

- **① 目标**：用可复现证据证明 S1 出口——无人干预连续跑完 100 次实验，产出逐轮终态、失败分类与可追溯 run id。
- **② 上下文**：`ROADMAP.md:18` 明写"今天尚未达成"；core/agent 台账均无整链连续运行记录，现有证据只到单轮与三策略全栈验收（本文件 `CORE-AUDIT-FULLSTACK-2026-11` 施工记录）。瓶颈可能是 LLM 配额、沙箱、数据缺口或稳定性，未验证前不得假设。
- **③ 要求**：① 先做 10 次连续预跑，逐轮记录终态 / 耗时 / 失败原因；任一失败先定位，再决定是否扩到 100；② 用 opt-in 集成用例或脚本驱动，不把 100 轮塞进单测；每轮留 run id、策略、数据集 hash；③ 结果按「completed / invalid / 环境失败」三类出表，环境失败单列、不计入成功率；④ 证据按版本化/CI artifact 口径留存（与档 4 `CORE-TEST-EVIDENCE-VERSIONED` 一致）。
- **④ 约束与非目标**：不用 mock 冒充 LLM 或数据；不把失败轮静默重试到成功；不改 S1 出口定义；不借本条顺手改探索算法。
- **⑤ 验收**：100 次连续运行完成并附三类结果表；成功率与失败原因可复核；至少一条破坏验证（如断掉 LLM key ⇒ 明确环境失败，而非假 `completed`）。
- **⑥ 边界**：验收驱动与证据归 core；agent 探索循环的缺陷在 agent 另立单，不在本条修。
- **前置**：若 10 次预跑暴露阻塞缺陷，本条转 ⛔ 并先修缺陷；环境不满足时如实记"未覆盖 + 原因"，不得改判为通过。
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

> `CORE-STOCKSTATE-DISPOSITION` 已按主任裁决 **B 退役**（2026-11-13），原文与施工记录见 [归档 §二十七](archive/tasks-archive-2026-11.md)。

#### 2026-11-13 五角审查 · 档 3（实现）

> 来源：`tellurion-docs:docs/reviews/2026-11-13/02-implementation.md`。以下均为只读静态审查确认的实测项；`stockstate` 的去留已由档 2 裁决为退役（2026-11-13），本档只补护栏与分叉收敛。

> 本轮（2026-11-13）档 3 已完成 4 条（`CORE-REPOGUARD-HANDLER-WIRED` / `CORE-DATA-URL-SINGLE-DEFAULT` / `CORE-API-V1-INDEX` / `CORE-BACKTEST-REQUEST-UNION`），原文与施工记录已逐字移入 [归档 §二十六](archive/tasks-archive-2026-11.md)。

### CORE-BACKTEST-ENGINE-SPLIT · 回测引擎超大文件切分（登记不实施）[P2] ❌ 2026-11-13 作废（主任裁决不做）

> 档 3（实现）· 来源：02-implementation P2-5 · 顺序 3-5 · 依赖：无

- **① 目标**：降低 `pkg/backtest` 撮合核心的单文件影响面（本轮只登记，不施工）。
- **② 上下文**：`pkg/backtest/engine.go` 2237 行 + `engine_daily.go` 1128 行；`pkg/backtest` 下测试文件 70+ 个（单文件最大 1341 行）。测试密度是优点，但引擎核心体量让局部改动的影响面难以静态评估。
- **③ 要求（重开时）**：先补 characterization tests，再按"纯撮合 / 日频编排 / 数据访问"切分；禁止纯格式化搬迁。
- **④ 约束与非目标**：不改变撮合、对账、滑点、涨跌停语义；不为切分而切分。
- **⑤ 验收（重开时）**：切分后全量测试与基准同量级（`BenchmarkBacktest` 约 88979200 ns/op 不得显著劣化）。
- **⑥ 边界**：`tellurion:pkg/backtest`。
- **重开条件**：下一次需要同时改 `engine.go` 与 `engine_daily.go` 的撮合/日频语义，或新增交易所口径时。

> **裁决记录（2026-11-13，主任裁决 = 不做，原文保留）**：
> 切分是纯结构收益，当前没有触发「必须同时改 `engine.go` 与 `engine_daily.go`」
> 的燃眉需求；在没有 characterization tests 保护的前提下动引擎，风险大于收益。
> **本轮不动任何引擎代码**（`git show --stat` 本条提交应只含 `docs/TASKS.md` /
> 归档指针）。原六字段与重开条件原样保留；若未来触发上述重开条件，按本条
> ③~⑤ 执行，不另起新单。

> `CORE-DEAD-PACKAGE-DISPOSITION` 已按主任裁决 **工具 9 包保留 / 交易三包退役**（2026-11-13），原文与施工记录见 [归档 §二十七](archive/tasks-archive-2026-11.md)。

#### 2026-11-13 五角审查 · 档 4（测试）

> 来源：`tellurion-docs:docs/reviews/2026-11-13/03-testing.md`。core 的 CI DB 腿已于 2026-11-12 收口（见归档 `CORE-CI-DB-LEGS-SKIPPED`），本档不再重复立 DB 腿；7 个服务仓的 DB 腿与覆盖率门在各仓立单。

> 本轮（2026-11-13）档 4 已完成 4 条（`CORE-E2E-FAIL-LOUD` / `CORE-INTEGRATION-TAG-CI` / `CORE-COVERAGE-FLOOR` / `CORE-TEST-HERMETIC`），原文与施工记录已逐字移入 [归档 §二十六](archive/tasks-archive-2026-11.md)。

> `CORE-TEST-EVIDENCE-VERSIONED` 已按主任裁决 **B（CI artifact + 仓内摘要）** 落地（2026-11-13），原文与施工记录见 [归档 §二十七](archive/tasks-archive-2026-11.md)。

#### 2026-11-13 五角审查 · 档 5（文档与代码一致性）

> 本轮（2026-11-13）档 5 已完成 2 条（`CORE-OPENAPI-MEASUREMENT-INDEX` / `CORE-CONTRACTS-DIR-NAMING`），原文与施工记录已逐字移入 [归档 §二十六](archive/tasks-archive-2026-11.md)。

#### 2026-11-30 v2.0 门禁任务单（只立单不施工）

> 来源：`tellurion-docs:docs/design/v2-0-target-architecture.md` §6 九段门禁 + §4 仓级增量。只按门禁拆可执行单，不从目标文档自造范围；**冲突项标 ⛔ 待裁决，不在文档里替主任选解释**（目标 §10「冲突即停」）。
> 证伪边界：条目里的代码坐标均已本轮实测；未实测的写「未覆盖」，不写成通过。

| 门禁 | 本仓落点 | 状态 |
|---|---|---|
| P0a 最小 S1 | `CORE-S1-EXIT-EVIDENCE`（既有单，不另立） | ⏸ 等隔离全栈 + LLM 配额 + 授权消耗 |
| P1a① provenance 可读 | **不立项**：三 hash + `seed` + `/provenance` 读面已可用（`pkg/backtest/provenance.go:242-374`、`cmd/analysis/handlers_backtest_provenance.go:69-93`） | ✅ 现状即证据 |
| P1a② 重放逐位一致 | `CORE-V2-P1A-DATA-VERSION-WIRING`（填空）+ `CORE-V2-P1A-REPLAY-BITWISE`（重放证据）；连带 `CORE-V2-P1A-DATA-VERSION-READSTATUS`（ADR-043：派生口径 + 冻结守卫）✅ 2026-12-15 / `CORE-V2-P1A-DATASET-HASH-PARITY` ✅ / `CORE-V2-P1A-RESOLVE-AUTH` ✅ | ✅ 2026-11-30（`4000ca9`）；跨仓口径对齐与 resolve 鉴权同日收口（PARITY 的 core 腿 `78816ff` 留本地、与 data 侧同批放行）；READSTATUS 的派生口径与冻结守卫 2026-12-15 补落（wire 形状零变化） |
| P1a③ 未来数据反例 | `CORE-V2-P1A-VISIBLE-AT-CROSS-REPO` | ✅ 2026-11-30（`b5bad16` + `7cbca28`，常态 CI） |
| P1a④ 拒绝零报送 | `CORE-V2-P1A-CHECKORDER-ZERO-BROKER` | ✅ 2026-11-30（`862e657`） |
| P1b 原 S2 出口 | **本仓不新立**：`hypothesis_source` 在 agent 侧（`AGENT-S2-HYPOTHESIS-SOURCE` ⏸），且须 P0a 先过 | ⏸（外部） |
| P1c 相关性 <0.5 / 含退市标的 | 退市腿落 `CORE-V2-P1C-DELISTED-UNIVERSE`（✅ `b20bade`）；相关性判定已裁归 `tellurion-analytics`（ODR-075 D3） | ✅ 退市腿 2026-11-30 |
| P1d 冻结 V1 | `CORE-V2-P1D-FREEZE-V1` + 机制半边 `CORE-V2-P1D-A-CHAMPION-IDENTITY`（✅ 2026-11-30） | ⏸ 父单仍等 P1b/strategy 两单；机制已落 |
| P2a regime + drift 接主流程 | `CORE-V2-P2A-MONITOR-WIRING` + 接线骨架 `CORE-V2-P2A-A-MONITOR-SKELETON`（✅ 2026-11-30） | ⏸ 父单仍等 P1d；接线与读面已落，基线对照待 P2a-b |
| P2b challenger 对照 | **不立项**：未触发（需 P2a 通过 + 动态选包 ADR Accepted） | — |
| P3 V3 蒸馏 | **不立项**：未触发 | — |

> **不立项补充**：向量粗筛 / Python 侧车在 core **不做**（目标 §5.2 只给淘汰权；粗筛属 agent 侧，且 `ADR-042` 已于 2026-11-30 生效（授权代裁），边界由它约束）；V2 选包执行 / 保持 / 防抖 / fail-safe **本轮不立**（触发条件 = 主任启动 V2，目标 §4「仅在启动 V2 时」）。

> **施工顺序（2026-11-30 裁决，ODR-075）**：**先做 C-2 的填空**（`CORE-V2-P1A-DATA-VERSION-WIRING`：成本最低、修已发生的双值 bug，且同时解锁 P1a② 与 orchestration 的重放证据）→ **C-1 接线次之**（`CORE-V2-P1A-CHECKORDER-ZERO-BROKER`）→ P1a③ / P1c 退市证据并行 → P1d / P2a 等前置。C-2 的 data 侧语义单 `DATA-V2-DATA-VERSION-SEMANTICS` 是 core 填空的硬前置。

> ✅ 2026-11-30 `CORE-V2-P1A-DATA-VERSION-WIRING` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-DATA-VERSION-WIRING)。

> ✅ 2026-12-01 `CORE-V2-W0-EXECUTION-PLANE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-W0-EXECUTION-PLANE)。

> ✅ 2026-12-15 `CORE-V2-P1A-DATA-VERSION-READSTATUS` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-DATA-VERSION-READSTATUS)。

> ✅ 2026-11-30 `CORE-XREPO-MIGRATION-023-COLDSTART` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-XREPO-MIGRATION-023-COLDSTART)。

> ✅ 2026-11-30 `CORE-V2-P1A-DATASET-HASH-PARITY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-DATASET-HASH-PARITY)。

> ✅ 2026-11-30 `CORE-V2-P1A-SNAPSHOT-ASOF-NOT-IDENTITY` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-SNAPSHOT-ASOF-NOT-IDENTITY)。

> ✅ 2026-11-30 `CORE-V2-P1A-RESOLVE-AUTH` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-RESOLVE-AUTH)。

> ✅ 2026-11-30 `CORE-V2-P1A-ENGINE-VERSION-STAMP` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-ENGINE-VERSION-STAMP)。

> ✅ 2026-11-30 `CORE-V2-P1A-REPLAY-BITWISE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-REPLAY-BITWISE)。

> ✅ 2026-11-30 `CORE-V2-P1A-VISIBLE-AT-CROSS-REPO` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-VISIBLE-AT-CROSS-REPO)。

> ✅ 2026-11-30 `CORE-V2-P1A-CHECKORDER-ZERO-BROKER` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1A-CHECKORDER-ZERO-BROKER)。

> ✅ 2026-11-30 `CORE-V2-P1C-DELISTED-UNIVERSE` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P1C-DELISTED-UNIVERSE)。

### CORE-V2-P1D-FREEZE-V1 · P1d 冻结一个静态确定性 champion 与对照口径 [P2] ⏸

> 档 5（v2 门禁）· 来源：v2 目标 §6 P1d / §5.3 · 依赖：P1b、P1c 通过 + `tellurion-strategy:STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`（身份来源，先立）

- **① 目标**：冻结 **1 个**静态、确定性 champion（V1）及其身份与对照口径，作为后续唯一默认基线。
- **② 上下文**：全仓 grep `champion|freeze|V1` 无业务落点；P1d 要求前序 P1b（`hypothesis_source` + 完整验证）与 P1c（相关性 / 退市）先过；strategy 侧身份落在 `STRATEGY-V2-P1D-EVIDENCE-REGISTRATION`（精验凭证）与 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`（不可变身份）两单。
- **③ 要求**：① 选定 champion 并固定参数与 seed；② 记录身份四元组（strategy ref + 版本 hash + `run_spec_hash` + 数据集身份）与对照口径（成本、滑点、区间）；③ 复用 P1a② 用例提供「同身份重跑即同结果」引证。
- **④ 约束与非目标**：**不要求凑参数包数量、不建参数高原库**（目标 §5.3）；不做选包 / 保持 / 防抖（那是 V2）。
- **⑤ 验收**（可机械执行）：① `docs/v1-champion.md` 冻结节落库，字段固定为「strategy ref + 版本 hash + `run_spec_hash` + `dataset_snapshot_hash`（含 `data_version`）+ seed + 对照口径（成本 / 滑点 / 区间）+ 冻结节 hash」；② `go test ./cmd/analysis/... -run TestV1ChampionIdentityStable -count=1` PASS（重复计算身份 hash 恒等；任一字段改动 ⇒ hash 变）；③ `V2_REPLAY_IT=1` 的 P1a② 用例以该身份跑通（同身份 ⇒ 同结果）；④ 破坏验证：把封存身份里的 seed 改 1 ⇒ 身份 hash 变、用例 ② 红；⑤ 改 champion 必须新立单（本单完成后关闭，不得原地改身份）。
- **⑥ 边界**：身份与对照口径在 core；资产登记归 `tellurion-strategy`。
- **重开条件**：P1b 与 P1c 通过，且 `STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` 与 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` 均落地。

> **重开条件复核（2026-11-30）**：仍不成立 —— P1c 已过（退市腿 ✅ `b20bade`，相关性已裁归 analytics ODR-075 D3），
> 但 **P1b 未过**：`tellurion-agent:docs/TASKS.md` 的 `AGENT-S2-HYPOTHESIS-SOURCE` 仍 ⏸（等 S1 出口）；
> strategy 两条身份单（`EVIDENCE-REGISTRATION` / `FROZEN-V1-IDENTITY`）均 ⏸。差 P1b + strategy 两单。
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

> ✅ 2026-11-30 `CORE-V2-P2A-A-MONITOR-SKELETON` · 原文与施工记录见 [归档 §三十二](archive/tasks-archive-2026-12.md#task-CORE-V2-P2A-A-MONITOR-SKELETON)。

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

### X-CI-BASELINE-PIN · CI 工具链版本与执行次数收敛 [P3] 🔶（core 腿已落，其余仓待各自施工）

> 档 4（测试）· 来源：03-testing P3-1 · 顺序 4-6 · 依赖：无

- **① 目标**：10 个 Go 仓的 staticcheck 版本一致、agent 有 gofmt 门、避免同一套件跑两遍。
- **② 上下文**：data/risk/strategy 固定 `staticcheck@v0.8.2`，core/agent 等用 `@latest`；agent CI 无 `gofmt -l` 门（本地可能带格式漂移）；部分仓先全量 `go test` 再 `-race` 全量，重复执行。
- **③ 要求**：① 选定一个已在 CI 验证过的 staticcheck 版本并写入 10 仓 CI（施工时先确认当前可用版本，不凭空指定）；② agent 加 `gofmt -l` 门（非空即红）；③ 把"全量 + 全量 -race"改为"`-short` 全量 + `-race` 关键包/全量二选一"，并写明理由。
- **④ 约束与非目标**：不引入新工具；不改业务代码；不在本条改 Windows runner（另见 `X-CI-WINDOWS`）。
- **⑤ 验收**：10 仓 CI 的 staticcheck 版本一致；agent 故意留一处未格式化 ⇒ 红；CI 总时长不高于现状（贴前后对比）。
- **⑥ 边界**：各仓 CI；伞只做口径与对账。

> **core 腿施工记录（2026-11-13，E1 实跑）**：
> - **③① 的前提在 core 已被现状证伪**：② 写「core/agent 等用 `staticcheck@latest`」，
>   但 core 的 CI **根本没有 staticcheck 步**（`grep -rn staticcheck .github/ Makefile`
>   零命中；历史条目 X-CI-RACE-STATICCHECK 也只给 6 个服务仓 + agent + contracts 补，
>   明文「core/kit 的 CI 未被改动」）。实测 `go run staticcheck@v0.8.2 ./...` 在 core
>   报出**成片** U1000/S1009/SA4006/SA1019/ST1005（示例：`pkg/strategy/registry.go`
>   5 条、`pkg/strategy/examples/value_momentum.go` 6 条、`pkg/trading/order_store.go`、
>   `pkg/sync/worker.go` 的 kit 弃用符 …）。按 ④「不改业务代码」，**本单不新装
>   这道门** —— 装了就是当场红，修它要动业务代码，超出本条范围。core 若要接这条
>   staticcheck 腿，需另开一单：先清 finding（或引 baseline 机制）再接门。
> - **core 能落的部分 = 工具版本钉死**：`.github/workflows/ci.yml` 的 Govulncheck
>   由 `govulncheck@latest` 改为 `@v1.9.0`（施工时 `go list -m -versions
>   golang.org/x/vuln` 确认的当前最高可用版；本仓实测 `./...` EXIT=0、0 个可达漏洞）。
> - **③③ 在 core 无需改动**：core 一直是「一次全量 `go test ./... -count=1 -race`」，
>   不存在「先全量再 -race 全量」的重复执行（`Test` 步只有一条 `go test ./...`）。
>   护栏把这一形态钉住，防止将来被改成两遍。
> - **新增护栏** `internal/repoguard/ci_tool_pin_test.go:TestCIToolVersionsArePinned`：
>   run 里不得出现任何 `@latest`；`govulncheck@vX.Y.Z` 必须存在；`go-version`
>   不得是 `stable`/`latest`/`1.26.x`；`go test ./...` 必须恰好出现 1 次且带 `-race`。
> - 破坏验证：把 `@v1.9.0` 改回 `@latest` ⇒ 护栏 FAIL 并点名 `govulncheck@latest`；
>   逐字节还原（`SHA256=994AE72D…3DE87` 一致）⇒ `go test ./internal/repoguard` 全 PASS。
> - **对侧仓要求（回报给各仓）**：agent 仓需 ①加 `gofmt -l` 非空即红门（③②）；
>   ② 若 agent 的 CI 沿用 `staticcheck@latest`，统一钉到已在 data/risk/strategy/
>   contracts CI 上验证过的 `v0.8.2`；orchestration/broker 现为 `@latest`（见归档
>   X-CI-RACE-STATICCHECK 对账表），同批收敛。core 侧**不代改**。

> `X-CI-WINDOWS` 已按主任裁决 **不引入 Windows runner、改交叉编译门** 落地（2026-11-13），原文与施工记录见 [归档 §二十七](archive/tasks-archive-2026-11.md)。

### X-QA-AGENTIC-OPS · QA 环境智能体运维（观测层 / 只读 MCP / 白名单写网关 / OTel 埋点）[P1] 🔶 2026-12-14

> 跨仓伞（ADR-054）· 来源：2026-12-14 主任确认的四项口径（K3s 只承载 QA、社区 MCP 只读 + 薄网关、只读 + 白名单审计直写、12 仓 OTel 埋点）· 与 `X-QA-HOMELAB-FOLLOWUPS` 同环境但不同关注点：后者管 PAT / 备份 / admin token / 业务级验收，本单管「AI 怎么监控、调度、调整」。

- **① 目标**：让会话能在 QA 环境（`192.168.0.102` 单节点 K3s + ArgoCD + GitOps）完成「监控 → 诊断 → 调整 → 验证」闭环，且每个写动作都可审计、可回滚；不把裸 kubectl / ArgoCD 写权限交给会话。
- **② 上下文（2026-12-14 只读取证）**：
  - 运行面已在：`rx-dev-s/k8s-gitops` 的 `apps/`（11 个工作负载 + `postgres` StatefulSet）由 `argocd/qa-apps.yaml` 递归同步到 `qa`，`prune + selfHeal` 全开、`CreateNamespace=false`；`rx-dev-s/homelab-terraform` 建 namespace / quota / secret，`local` backend 在 `/home/ruoxi/tf-state`，CI 在 self-hosted runner 上 **push main 即 apply**。
  - 容量与入口：宿主 8C/15Gi；`qa` 配额 requests 4C/8Gi、limits 14C/20Gi；Traefik 占 80/443，入口为 `*.192.168.0.102.nip.io`；镜像来自 `127.0.0.1:5000`；PG 是 `postgres-0` + local-path 30Gi。
  - 缺口：观测层为零（无 Prometheus / Grafana / Loki / Tempo / Alertmanager）；工具层为零；无写网关；ADR-017 记录 OTel 未实施。
  - 冻结参照：ADR-054（本单裁决）；`CORE-K8S-EXIT`（core 仓 `deploy/k8s/` 活跃层必须保持零清单）；`X-QA-HOMELAB-FOLLOWUPS`（PAT / 备份 / admin token 已有单，本单不重复）。
  - 工具现状：`grafana/mcp-grafana`（官方开源）、`containers/kubernetes-mcp-server`（RBAC / read-only toolset）、`argoproj-labs/mcp-for-argocd`（注意 CVE-2026-82456：HTTP 绑全网卡且不校验调用方，只允许 stdio 或 loopback + token）、Traefik MCP（只读）。
- **③ 要求**：
  - **P0 地图（devkit）**：新增 `skills/qa-env-map/SKILL.md`，只写四层归属（Terraform = 基础设施 / k8s-gitops = 期望状态 / ArgoCD = 实际状态 / 12 仓 = 代码与镜像）、不变量（`CreateNamespace=false`、TF push=apply、selfHeal 回滚手工改动、quota 数字、`risk` 必填、`maxSurge=0`、token 由 `mint_qa_tokens.py` 派生、tfstate 含明文）与禁止项；**不复制两个仓的清单正文**，只写 `repo:path` 指针。
  - **P1 观测层（两个 infra 仓）**：Terraform 新增 `observability` namespace + 独立 quota；k8s-gitops 新增 `qa-platform` Application（kube-prometheus-stack、Loki + Alloy、Tempo、blackbox-exporter、postgres_exporter、Alertmanager → 飞书 webhook 中继）；Prometheus / Loki / Tempo 保留 7 天、trace 采样 10–20%。
  - **P2 写网关（落仓待裁决：devkit `cmd/` 或新仓）**：8 个白名单动词 `gitops_patch / gitops_revert / restart_pods / run_smoke / silence_alert / create_env / destroy_env / infra_plan`；期望状态只经 git commit，kubectl 只做瞬态动作，回滚用 git revert；策略校验（`qa-*` namespace、副本上下界、TTL 上限、拒绝 prod）、审计 fail-closed（`ops.audit` + Loki + commit SHA）、失败自动回退；网关绑 loopback，会话经 SSH 隧道访问，写凭证只在网关进程。
  - **P3 OTel（kit + 12 仓）**：`tellurion-kit` 新增 `otel` 包（init、gin 中间件、http transport、W3C `traceparent` 与既有 `X-Request-ID` 关联、采样配置），各仓 `main` 接线；回测引擎与下单链路补业务 span。
  - **P4 临时环境与合成监控**：`create_env / destroy_env` 复用同一 PG 建独立 database；devkit 的 V3 探针做成 CronJob 推指标；blackbox 打 `/healthz`、`/readyz` 与一次回测 smoke。
- **④ 约束与非目标（不做什么）**：
  - 不把 core `deploy/k8s/` 恢复成活跃清单（`CORE-K8S-EXIT` 不变），清单只在 `k8s-gitops`；
  - 不让 AI 直写 `homelab-terraform`（push=apply），只能只读或提 PR；
  - 不把 kubeconfig / ArgoCD token / tfstate / secret 值带进会话；MCP 不绑 LAN 地址；
  - 不新增第二套 registry / 第二份清单真相 / 第二本审计账；不引入付费服务；不上 Chaos Mesh / 服务网格 / Argo Rollouts；不碰生产；
  - 不重复 `X-QA-HOMELAB-FOLLOWUPS` 的 PAT / 备份 / admin token 项。
- **⑤ 验收（可机械执行）**：
  - P0：AI 能回答五问——某服务属于哪个 app、镜像 tag、最近同步状态、剩余配额、最近 20 条事件；
  - P1：Grafana 能查到 core `/metrics`、Traefik RED、Pod 日志；一条测试告警送达飞书；
  - P2：破坏验证四类必须拒绝（越界 namespace / 超副本上下界 / TTL 超限 / 审计写失败）；重启失败自动回退；每次写动作返回 commit SHA 与审计记录；
  - P3：一次 UI → analysis → data 请求在 Tempo 是完整一条 trace，错误 span 带 `request_id`；
  - P4：一条命令起环境、TTL 自动回收、探针红进入 Grafana 告警。
- **⑥ 边界**：本单是跨仓伞；devkit 技能、两个 infra 仓清单、kit + 12 仓埋点、网关实现分别落各自仓 commit。QA 业务功能缺陷、跨仓契约变更不在本单。

**施工进展（2026-12-14）**

- **P0 ✅**（devkit `fc5afd6`）：`skills/qa-env-map/SKILL.md` + `references/mcp-wiring.md` 落盘——四层归属、11 条不变量、禁止项、四个只读 MCP 的接线与 SSH 隧道口径。只写 `repo:path` 指针，未复制任何清单正文。
- **P1 ✅ 两个 PR 已合并（2026-12-14），宿主引导待人工**（按 ADR-054 D4「期望状态只经 git」，两个 infra 仓一律 PR、不直推 main）：
  - `rx-dev-s/homelab-terraform#1`：新增 `observability.tf`（namespace + 独立 quota，requests 1C/2Gi / limits 3C/4Gi），`terraform fmt -check -recursive` 本地 1.9.8 实跑 exit 0。**已合并**，`Apply Infrastructure` run `49263176934` conclusion=**success**（`observability` namespace 已建）。
  - `rx-dev-s/k8s-gitops#1`：新增 `argocd/qa-platform.yaml`（app-of-apps → `platform/`，`prune + selfHeal`、`CreateNamespace=false`）、`argocd/repos.yaml`（两个 Helm 仓库登记）、`platform/` 五份子 Application（kube-prometheus-stack / loki / alloy / tempo / blackbox-exporter）与 `apps/postgres-exporter/workload.yaml`。验证：5 个 chart 逐个 `helm template --include-crds` 真渲染通过（`65.*` / `6.55.0` / `0.*` / `1.24.4` / `8.*`）、8 份 YAML pyyaml 解析通过、exporter 清单 `kubectl --dry-run=client` 通过、镜像 tag 在 Docker Hub 存在。**已合并**（`mergedAt=2026-12-14T10:17:37Z`）。
  - **与 ③ 的偏差（已写进 PR 说明）**：① `postgres_exporter` 落 `qa` 而非 `observability`（DSN 只来自 `qa-app-secrets`，跨 namespace 不能引用 Secret，复制即第二份密钥真相）；② Tempo 用上游已 deprecated 的 `grafana/tempo` 单二进制并锁 1.24.x（`tempo-distributed` 在 8C/15Gi 上放不下，迁移条件写在文件头）；③ Alertmanager 只留 null receiver（飞书中继形态未裁决，见 ADR-054 §6 第 2 条）；④ 本批不放 Probe / ServiceMonitor（CRD 由同组 chart 安装，放太早会让 `qa-apps` 因缺 CRD 同步失败）。
  - **宿主 bootstrap 已完成（2026-12-14，SSH 代执行）**：`kubectl apply -f argocd/repos.yaml -f argocd/qa-platform.yaml` 实测返回 `configmap/argocd-cm configured`、`application.argoproj.io/qa-platform created`；随后 `qa-platform` 派生五个子 Application（kube-prometheus-stack / loki / alloy / tempo / blackbox-exporter），`kubectl -n argocd get app` 全部 `Synced / Healthy`。
  - **旧监控栈已退役（同批）**：`helm uninstall monitor`（旧 kube-prometheus-stack 94.7.1）+ `helm uninstall loki`（loki-stack），删除 `monitoring` 命名空间及其 PVC，避免与 `observability` 里新栈双跑抢端口/重复抓取。
  - **quota / LimitRange 两轮实测修正（已回写 TF + 现网 patch 双写，TF run 会收敛）**：`observability` quota 从 requests 1C/2Gi·limits 3C/4Gi 抬到 **requests 2C/4Gi·limits 6C/8Gi**（依据实测峰值 791m/1477Mi + Prometheus 250m/576Mi，旧值让 KPS 起不来）；新增 `kubernetes_limit_range.observability_defaults`（default 200m/256Mi、defaultRequest 50m/64Mi）兜住无 resources 的边车（kps admission-create Job、loki-sc-rules、alloy config-reloader 否则被 quota 拒）。
  - **两处现网数据修复（已随 PR 回写 git）**：① data-service 的 `TUSHARE_TOKEN` 改 `optional: true`（QA 无厂商凭证，否则 `CreateContainerConfigError`）；② 探针目标路径 `/health` → `/healthz`（data 的 `/health` 别名早已摘除，`k8s-gitops#5`）。
- **P2 落仓裁决（代裁，施工时可迁移）**：`qa-ops` 网关落 `tellurion-devkit/cmd/qa-ops`。理由：它只服务 devkit 的作业指导与 V3 探针，且业务仓禁止承担「工具面」；若日后要独立发版或多人共用，再迁新仓（网关只暴露 HTTP，迁移成本低）。
- **P2 ✅ 代码已落、宿主二进制已部署、启动期 fail-closed 与请求期真栈验收均已实测**（devkit `f07830d`；审计 UPSERT 修复 `3209008`）：8 个白名单动词、启动期硬校验（回环 / token ≥32B / 副本 ≤3 / TTL ≤24h / 目录 / DSN）、请求期拒绝码（命名空间 / env 禁词 / 镜像 registry / smoke 域名 / TTL）、审计 fail-closed（`ops.audit` required + Loki best-effort）、失败回退、TTL reaper；验证 = `go build`/`go vet`/`gofmt` 全绿 + 15 条单测 + 3 条破坏验证（`%TEMP%` 副本改坏必红、还原复绿）。
  - **宿主二进制已部署（2026-12-14，Windows 交叉编译 `GOOS=linux GOARCH=amd64 CGO=0`）**：`~/qa-bin/qa-ops`（16MB）。宿主无 `go`，故在开发机交叉编译后 scp——这条路子后续沿用即可，不必在宿主装 Go。
  - **启动期 fail-closed 已实测（不需要任何凭证，校验发生在连 PG 之前）**：逐一喂坏配置，6 条全部 `exit=1` 且报错精确——A 非回环绑定（`0.0.0.0:8199` → 「必须绑回环地址」）、B token 过短（5 字节 → 「至少 32 字节」）、C 缺 AdminDSN、D 缺本地仓目录、E 副本上限 5（`max 必须 ≤ 3`）、F TTL 48h（`必须在 (0,24h]`）；G 全配置合法 → 越过 Validate 卡在连 PG（`connection refused`），证明整份校验链通过。
  - **请求期真栈验收已通过（2026-12-14，QA 集群，devkit `3209008`）**：4 类拒绝全 403（`forbidden_namespace` / `replicas_out_of_range` / `ttl_out_of_range` / `forbidden_target`）；3 条正常路径全 200——`restart_pods`（滚动 `successfully rolled out`）、`run_smoke`（`GET /healthz → 200`）、`create_env`（建库 `env_qa_acc1` + TTL）、`destroy_env`（删库 + 清 `tellurion.dev/env` 负载）；`ops.audit` 四条 `status=ok`；停 PG 转发后动作 503 `audit_unavailable`（fail-closed 生效）。PG DSN 由宿主 `$(kubectl get secret qa-app-secrets ... | base64 -d)` 注入 env 文件、**不经 agent 上下文**。
  - **验收中暴露并修复的真实缺陷（`3209008`）**：`Perform` 用同一 `audit_id` 先写 `started` 再写 `finished`，但 `PgAdmin.AppendAudit` 是裸 INSERT → 收尾撞 `audit_pkey`（`duplicate key`），3 条正常路径即便动作 `status=ok` 也被判 503。改 `ON CONFLICT (audit_id) DO UPDATE`（与 `RecordLease` 同款），保留开始时间 `at`。修复前 3 正常路径 503、修复后全 200——这是真栈验收才能抓到的洞（内存审计器不落 PK，单测恒绿）。
  - **未纳入本次运行期验收（宿主缺工具，另立）**：`gitops_patch` / `gitops_revert` 的开 PR 腿（宿主无 `gh`，且需 git 推送凭证）、`infra_plan`（宿主无 `terraform`）、`silence_alert`（本项目已裁决不接 Alertmanager，见 ADR-054 §6）；这些动词的**拒绝路径**已由 4 类拒绝覆盖、**成功路径**靠单测。
  - 依赖变化：devkit 新增 `pgx/v5 v5.11.0`（审计与临时库直连 QA PG）。
- **P3 ✅ 共享能力已发版、8 个 Go 服务仓已接线**（一仓一 commit）：
  - kit `68f387f` 新增 `otel` 包——`Init`/`NewProvider`（OTLP HTTP、`ParentBased(TraceIDRatioBased)`、resource 只写 service.name/version）、`ConfigFromEnv`（标准 `OTEL_*`）、gin 与 stdlib 两版 server span 中间件（入站 traceparent 优先、`X-Request-ID` → `http.request_id`、`trace_id` 回写 `X-Trace-ID`）、出站 `Transport`；6 条用例 + 3 条破坏验证（去掉 inject / 去掉 request_id 属性 / 跳过 propagator 安装，各自变红后还原复绿）；三条门禁绿（`api-surface` 340 行、`check_scope` 14 包、`check_release_matrix` 一致）。
  - **发版**：`v0.9.0` 打在 `cc5f9da`（含 `README.md` 矩阵 v0.9 行与 CHANGELOG `## [v0.9.0] - 2026-12-14`），已 push；`check_release_matrix` 复跑绿（矩阵 9 / CHANGELOG 13 / tag 13）。
  - **接线账**（每仓：`go get kit@v0.9.0` + tidy → server span 中间件挂最外层 → 启动期 `Init` + defer shutdown → 专用判据「响应头 `X-Trace-ID` == 入站 traceparent 的 trace_id」→ 一仓一 commit → 独立 worktree 破坏验证）：
    | 仓 | 服务名 | 装配点 | 出站 traceparent | commit |
    |---|---|---|---|---|
    | core（本仓） | `analysis-service` | `cmd/analysis/setup.go` 的 `buildRouter`（gin） | `bootstrap.HTTPClient` 套 `otel.Transport` | `813a9dd` |
    | agent | `ai-service` | `cmd/ai` 的 `buildRouter`（gin，Recovery 之后、CORS 之前） | `outboundHTTPClient` 套 `otel.Transport`（Base 仍是 observability 的 HTTPTransport） | 见该仓 `git log` |
    | data | `data-service` | `internal/httpapi` 的 `Routes()`（stdlib） | **不注入**：出站全是外部 vendor，内部链路 ID 不发第三方 | 同上 |
    | risk | `risk-service` | `internal/httpapi` 的 `Handler()` | — | 同上 |
    | strategy | `strategy-service` | `internal/httpapi` 的 `Handler()` | — | 同上 |
    | broker | `broker-service` | `cmd/brokergateway` 的 `newHandler`/`newRouter` | — | 同上 |
    | orchestration | `orchestration-service` | `cmd/orchestrationservice` 的 `newMux` | — | 同上 |
    | analytics | `analytics-service` | `cmd/analyticsservice` 的 `newMux` | — | 同上 |
  - **判据形态的坑（已避开）**：broker 第一版测试自己包了 `otel.Handler(...)` 再喂 `newRouter`，改成「从 `newHandler` 里摘掉追踪」时不红 —— 测的是测试自己的包装，不是生产链路。改成 `newHandler(mock, writeToken)` 作为唯一装配入口后，破坏验证才真红。
  - **业务 span（core 先行）**：`backtest.run`（属性：策略 / 内核 / 标的数 / 区间；成功补 `run_id`+`status`，失败置 Error）与 `execution.order.submit`（属性：symbol / side / type / quantity / decision_id；风控或整链拒绝、报送失败均置 Error，成功补 `order.id`+`order.status`）。入口统一在 `pkg/observability/trace.go`（`StartSpan` / `EndSpan`），业务代码不直接依赖 otel API。判据 `cmd/analysis/tracing_business_span_test.go`（真 provider + 内存 exporter，断言属性与状态，不是「能编过就算」）。
  - **观察点**：异步 worker（`cmd/worker`）的回测执行尚未埋业务 span（worker 是独立进程，span 需从编排任务携带 traceparent，另立单）；面板画出来之前不预先埋大量自定义 span，避免先造一份没人验证的名字表。
  - **部署面（`k8s-gitops#3`，merge `e80b317`；端点修正 `k8s-gitops#6`，merge `47a76a3`）**：八个 Deployment 注入 `OTEL_SERVICE_NAME` / `OTEL_EXPORTER_OTLP_ENDPOINT` / `OTEL_EXPORTER_OTLP_INSECURE=true` / `OTEL_TRACES_SAMPLER_ARG=0.15`。缺这一段，kit 的 `Init` 是 no-op（只传播不导出）——镜像里接了线、集群里照样没 trace，这是最容易「以为做完了」的坑。
  - **端点必须带 `/v1/traces`（2026-12-14 集群内实测修正）**：kit v0.9.0 用 `otlptracehttp.WithEndpointURL`，该选项把 URL 当**完整 URL**——路径为空时落到根 `/`，Tempo 返回 `404 page not found`，span 全被丢弃（analysis 日志实测 `traces export: failed to send to http://tempo...:4318/: 404 Not Found`）。`ConfigFromEnv` 读的是标准 `OTEL_EXPORTER_OTLP_ENDPOINT`（规范里是 base URL），却直传 `WithEndpointURL` ⇒ 全部消费方都会 404。八个 workload 统一补 `/v1/traces`（兼容 kit 现有实现）；**kit 侧默认路径修复另立单**（改 `otel.NewProvider`：URL 路径为空时补 `DefaultTracesPath`），届时 base URL 与显式路径两形态都成立。
  - **trace 实据（2026-12-14 集群内验证）**：Tempo `/api/search?tags=service.name=analysis-service` 返回 7 条根 span（`GET /api/health` / `GET /metrics`），`inspectedTraces=19`；analysis 日志 `traces export` 报错清零。
  - **未接**：`tellurion-ui`（Vue；浏览器侧 traceparent 需 Web SDK + collector CORS，另立单）、`contracts` / `kit`（库，不是服务）、`docs` / `devkit`（无 HTTP 服务）。
- **P4 ✅ 落地（探针 + 仪表盘 + V3 语义探针，均集群内实测）**：`create_env` / `destroy_env`（同 PG 一库一 database + TTL + reaper）与 `run_smoke` 已在 `f07830d` 内；`k8s-gitops` 追加 `platform/probes.yaml`（analysis `/api/health`、data `/healthz`、ai `/healthz` 三条黑盒探针，走集群内 Service 以区分「服务挂」与「入口挂」）。
  同分支 `fb3b0c9` 补上「指标有人抓」这一段：`platform/servicemonitor-analysis.yaml`（抓 `analysis-service-svc:8085/metrics`，只选带 `metrics.tellurion.dev/scrape=true` 的 Service —— 同名别名 Service 也匹配 `app=analysis-service`，两个都抓会让同一批指标出现两套 instance 序列）+ Grafana 数据源 Loki(:3100)/Tempo(:3200) 固定 uid 与 `tracesToLogsV2`。`/metrics` 在 core `pkg/auth` 的 publicPaths 里，不需要 token。
  **仪表盘已落**（`k8s-gitops#2`，merge `2e799a2`）：`platform/dashboards/qa-overview.yaml`（ConfigMap + `grafana_dashboard: "1"`，sidecar 自动装载；放 `observability` 而不是 `qa`，因为 sidecar 只保证 watch 自己所在 namespace）。15 个 panel：黑盒探针 / qa 抓取目标 / 宿主根盘 / 容器重启与 Pod 状态 / CPU 与内存（对 quota 4C·8Gi / 14C·20Gi）/ core 出站请求速率 / 回测 p95 与活跃 run / PG 存活与连接数 / qa 日志（Loki）/ 一张「怎么找一条 trace」的文本面板（`X-Trace-ID` + 三条 TraceQL + 已接线业务 span 属性）。**每个 expr 的指标名都可追溯不猜**；校验 = pyyaml + 内嵌 JSON 解析 + `kubectl apply --dry-run=client`。面板曲线要等观测栈真跑起来复核（文件头写了复核步骤）。
  **V3 语义探针已落**（`k8s-gitops#3`，merge `e80b317`）：`platform/v3-probe-cronjob.yaml` —— CronJob 每 10 分钟用 `curlimages/curl:8.11.1` + ConfigMap 脚本查 analysis `/api/health`、data `/health`、ai `/healthz`，**不只要求 200，还要求响应头有 `X-Trace-ID`**（200 但无该头 = 跑的还是接线前镜像或 `OTEL_*` 没注入，脚本非零退出让 Job failed）。放 `observability` 不占 qa 配额；uid 100、只读根文件系统、`/tmp` emptyDir、drop ALL。镜像 tag 已核实存在；8 份 workload + CronJob 全部 `kubectl apply --dry-run=client` 通过。
  **探针服务名修正 + 实测验收（2026-12-14）**：`platform/probes.yaml` 三个 Probe 的 `prober.url` 原写 `blackbox-exporter.observability.svc`，但 chart 实际生成的 Service 名是 `blackbox-exporter-prometheus-blackbox-exporter`，Prometheus 每次抓取 `DNS no such host`，`probe_success` 永远空（`k8s-gitops#6`，merge `47a76a3`）。修正 + ArgoCD hard refresh 后集群内实测：`probe_success{job=~"qa-.*"}` = **1**（`qa-analysis-health` / `qa-data-health` / `qa-ai-healthz` 三条全 1），`up{job=~"qa-.*"}` 同步为 1；Grafana `/api/health` = `ok`（v11.3.0，Service 端口 80 而非 3000）；仪表盘 ConfigMap `qa-observability-dashboards` 在 `observability` 且带 `grafana_dashboard=1`（sidecar 自动装载）。Loki `/ready`=200，标签已含 `namespace/pod/service_name`。
  **未做（各有明确阻塞 / 已裁决不做）**：① Alertmanager → 飞书中继——**已裁决不做**（主任 2026-12-14 定：先只用 Grafana 告警，不接飞书机器人；ADR-054 §6 第 2 条据此收敛）；② 异步 worker（`cmd/worker`）的回测业务 span——worker 是独立进程，traceparent 需随编排任务携带，另立单；③ UI 浏览器侧 traceparent（Web SDK + collector CORS 暴露），另立单；④ kit `otel.NewProvider` 的 base-URL 默认路径修复——需 kit 发版 + 8 仓升 pin，另立单（当前以 workload 显式 `/v1/traces` 兼容）。

### X-CI-RED-UNMASKED-BY-GOVULN · govulncheck 修好后暴露的下游 CI 红（跨仓登记）🔶 2026-12-14

> 跨仓伞 · 来源：`X-QA-AGENTIC-OPS` 的工具链批次（Go 1.26.11→1.26.12 + x/net v0.64.0）把各仓 CI 的 **govulncheck** 红修绿；此前被它挡在**前面的步骤**、从未真跑的 staticcheck / 测试 / 对齐门首次执行，暴露一批**既有**红。它们不是本批次引入的代码缺陷，但必须登记在案、逐仓认领另修（不得当噪声）。

- **core（本批次已修三处，仅剩对齐门）**：
  - `fix(risk)` kit 版本兜底常量 `regimeKitVersionFallback` `v0.7.0→v0.9.0`（`TestRegimeFilter` 读 go.mod 交叉校验，kit 升 pin 后回退路径即红）——已修 `cf695d6`。
  - `ci` 的 `TEST_DATABASE_DSN` / `POSTGRES_DB` / 对齐 fixture `psql -d` 全改 `tellurion_test`（`pkg/testenv` 的 fail-loud 守卫要求库名含 `_test`，原 CI 指向 `tellurion`，全部库侧用例被拒）——已修 `317e1a3`。
  - `docs(tasks)` 去掉 TASKS.md 头部 UTF-8 BOM（`check_doc_links.py` 因 BOM 认不出 frontmatter）——已修 `ffb52d0`，本地 checker 三条全绿。
  - **实测进展（run `49285785330`）**：`Build & Test` 已**转绿**（kit 版本常量 + `TEST_DATABASE_DSN` 改 `tellurion_test` 两处生效，全部库侧用例 + 覆盖率门通过）；`agent-compat` / `NT sidecar tests` / `Docker image build` 绿。`ci` 的 DB 改名有个 follow-up（`dba51b7`）：首版整份 replace 误伤 align-gate（dualrun 无 DSN、默认连 `tellurion`），已改回——单元 Test 用 `tellurion_test`，align-gate 保持 `tellurion`。
  - **已修（2026-12-15）**：`Dual-run alignment gate` 的 `trades/mismatch` 是**配对断言过严**，不是 sidecar 费用口径——两侧费用公式同源，差额全部由既知价源精度（PG 4 位小数 vs catalog 0.01 tick，按 qty × 半 tick × 有效费率放大）与 NT `Money` 到分量化构成（实测 `5.664994 vs 5.67`、`201.333 vs 201.29`）。`cmd/dualrun/diff.go` 把固定半分钱公差改为按笔计算的 `feeTolerance`（半 tick 价差 × 有效费率 + 半分量化的上界），真费用漂移（如缺过户费）仍判 mismatch；`diff_test.go` 增正/反两条用例。本地真栈 bh/quarterly 双腿 `-gate` 均 exit 0。`win_rate` 本就不设阈（K15 归因④），不参与门禁。**`Doc link check` 已修**（`071bd7c`）：`check_deploy_consistency.py` 的注入点从 `Makefile` 换成 `tools/ci/testrun/main.go`（该 `-X` 早已按 Makefile 注释移入 testrun；检查器滞后导致恒报），独立 worktree 破坏验证通过（键在→绿；从 testrun 删键→红并点名 testrun）。
- **broker（已修）**：`Staticcheck` 曾报 `internal/repoguard/cleanup_scope_test.go:31 field reason is unused (U1000)`；broker 豁免表为空、`reason` 无人读，删字段即消警（`cbf4cd0`），守卫逻辑不变。
- **analytics（已修）**：`Staticcheck` 曾报 `internal/analysis/labelspec.go:59 var coreVersionedRefPattern` 与 `internal/analysis/stress/garch_test.go:34 func garchTruth.params` 两个 U1000；均无引用（校验实际用 `versionedRefPattern`），删死代码即消警（`ecaaf9a`）。
- **agent**：`Test(-race)` 的 `TestAdoptionLedger_EndToEnd`（断言「快照含 holdout 与 pending 行」）+ `Cross-repo guards` 的 `tools/core_snapshot -core ./core -check` 快照新鲜度检查。未修。
- **orchestration**：`Test` 的 `TestPromotionReviewEndpoint`（既有登记 `ORCH-TEST-PROMOTION-REVIEW-RED`）连带把覆盖率门拉红。未修。
- **重开条件**：broker/analytics 已删未用符号且 CI 实测转绿（`cbf4cd0` / `ecaaf9a`）；`docs` job 的 Makefile/checker 滞后已修（`071bd7c`）；**core** align-gate 已修（`cmd/dualrun` 按笔费用公差，2026-12-15）；**agent** 修 `TestAdoptionLedger_EndToEnd` 与 core→agent 快照；**orchestration** 修 promotion review 端点。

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

### CORE-V2-V06-GBM-BASELINE · GBM 基准消费点（I-V06.P3 的另一半）⏸

> 档 5（v2 门禁）· 来源：v2 实现设计 V-06 P3 的 `factor_derive.go` 半 · 依赖：设计澄清

- **① 目标**：`pkg/backtest/factor_derive.go` 按设计「接 GBM 基准」。
- **② 上下文（实测）**：`factor_derive.go` 现有因子派生走「截面稳健 z-score → top-N」，没有任何位置需要几何布朗运动基准；设计只写了「接 GBM 基准」，未定义它在这里判定什么（漂移基准？波动基准？用于哪一步比较？）。kit 侧 GBM 估计（`FitGBM`）已可用。
- **③ 要求**：先由设计澄清「GBM 基准在因子派生里判什么」，再实现；不得为了消掉条目录入一个没有消费者的基准。
- **④ 约束与非目标**：不为凑任务发明需求。
- **重开条件**：实现设计 V-06 P3 或 ADR 明确 GBM 基准在 `factor_derive` 的比较对象与用途。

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

### RISK-V3-M1-RISK-EVENTS-DECISION-ID · `risk.risk_events` 的 `decision_id` / `gate` 写入面未定（待 risk 仓裁决）[P1] ⛔ 2026-12-07 登记

> 来源：M1 审计闭环设计（`tellurion-docs:docs/design/v3-0-m1-implementation-design.md` §3.5 相邻节）；`risk.risk_events` 的 schema owner = **risk 仓**。

- **① 目标**：明确 M1 的审计闭环**改走** `RebalanceDecision.rejected[]` + `quant.decision_ledger`；`risk.risk_events` 的 `decision_id` / `gate` 两列**由 risk 仓裁决后**再接线。**此条不进 M1 出口。**
- **② 上下文**：该表 schema owner 是 risk 仓，**core 全仓无任何 `INSERT INTO risk.*` 先例**（本仓对该 schema 只有只读消费）；M1 的「订单→决策」身份链在 core 侧已落在 `quant.decision_ledger`（本仓自有表）与 `RebalanceDecision.rejected[]`（响应体），两处均可复核。再往 `risk.risk_events` 写 = 由非 owner 仓替别人定义表语义。
- **③ 要求（重开后）**：risk 仓先裁决三件事——**谁写**（core 写 / risk 裁决时写 / 总线消费写）、**写哪列**（`decision_id` / `gate` 的取值域与 NULL 语义）、**payload 契约**（事件类型、幂等键、失败重试与丢弃策略）；裁决落档后 core 再接线。
- **④ 约束与非目标（不做什么）**：**不写 `risk.*`**（含 `INSERT` / `UPDATE` / 迁移 / 索引，本单零 DDL）；**不为凑审计闭环在 risk 表里造行或补默认值**；**不把 M1 出口挂在这两列上**；不新增跨 schema 写权限。
- **⑤ 验收（重开后）**：risk 仓裁决记录（谁写 / 写哪列 / payload 契约）+ core 侧接线 diff + 一条「拒单 → `decision_id` 可追到决策」的真库用例。
- **⑥ 边界**：本条只登记「写入面未定」这一事实；M1 出口只认 `RebalanceDecision.rejected[]` + `quant.decision_ledger` 的可复核性。
- **重开条件**：risk 仓就上述三件事给出裁决。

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

### X-QA-HOMELAB-FOLLOWUPS · QA 集群（Ubuntu + k3s，GitOps/Terraform）收尾项 [P2] ⏸ 2026-12-11

- **① 目标**：把 homelab QA 环境（`192.168.0.102` 单节点 k3s、`rx-dev-s/k8s-gitops` + `rx-dev-s/homelab-terraform`）当前**已知但未收口**的运维与验证缺口逐项记账，每项都有可机械判定的完成条件；不把「零件齐了」当成「通电路了」。
- **② 上下文**：QA 栈已跑通（11 个工作负载 Running，同步 / 异步回测 200，`e2e/tests` 9/9 PASS）。以下缺口都是 2026-12-11 试点中观察到的真实状态，不是推测：① `GITOPS_PAT` 是带过期时间的 PAT，过期后 8 个仓的 `deploy-qa.yml` 会在「Update Manifest and Push」步失败，而镜像其实已推成功（症状是清单停在旧 tag，容易误判成 ArgoCD 坏了）；② `homelab-terraform` 用 `local` backend，state 在 `/home/ruoxi/tf-state/homelab.tfstate`，无锁（靠 workflow `concurrency` 串行）、无备份；③ PostgreSQL 数据只在 `postgres-0` 的 local-path PVC 上，单节点、无备份；④ `QA_E2E_ADMIN_TOKEN`（role=admin）长期驻留在 `qa-app-secrets`；⑤ ai-service 只验过 `/healthz`，四族 AI 路由（core 纯反代）未做业务级验证；⑥ analytics 只验过 `/healthz`，对已完成 run 的指标读取链路未做业务级验证；⑦ UI（`tellurion-ui`）的 nginx 把 `/api` 反代到 `analysis-service:8085`，集群里该名字必须可解析（现有 Service 名是 `analysis-service-svc`），且同源链路未验收。
- **③ 要求**：① 建立 PAT 到期提醒，或换 Deploy Key / GitHub App 这类不随个人账号过期的凭证；且 `GITOPS_PAT` 失效时 CI 必须**显式红**，不能「镜像推成功、清单没改」；② 给 tfstate 加定期备份（含一次恢复演练记录）；③ 给 postgres 加定时 `pg_dump`（落到非 PVC 路径或外部存储），含一次恢复演练；④ 决定 `QA_E2E_ADMIN_TOKEN` 去留——要么改为跑 e2e 时临时 mint（不进长期 secret），要么在风险登记里明确接受；⑤ ai-service 至少一条真实路由的端到端判据（请求 → 上游反代 → 响应形状）；⑥ analytics 对已完成 run 的指标读取与 core 同源核对；⑦ UI 部署后补「nginx `/api` → `analysis-service:8085`」同源链路验收（页面 200 + 一次真实 `/api` 调用 200）。
- **④ 约束与非目标（不做什么）**：不改 QA 的 GitOps 形态（ArgoCD 仍是唯一同步入口，禁止手工 `kubectl edit/patch`）；不新建第二套 registry / 第二份清单真相；不为收尾引入付费服务；不写「只跑一次、坏了没人知道」的备份脚本——每项都必须有可判定的检查。
- **⑤ 验收（可机械执行）**：① 让 `GITOPS_PAT` 失效后跑一次 `deploy-qa.yml`，期望「Update Manifest」步红且日志点名 token 失效（或换凭证后连跑 3 次绿）；② `ls /home/ruoxi/tf-state/backups/` 有按日文件，且从备份 `terraform plan` 无 drift；③ `pg_dump` 产物存在且 `pg_restore --list` 能读出表；④ `kubectl -n qa get secret qa-app-secrets -o jsonpath='{.data}'` 不再含长期 admin token，或风险条目有明确接受记录；⑤/⑥/⑦ 各一条真实 HTTP 判据（200 + 关键字段），**不是** healthz。
- **⑥ 边界**：本单只登记与收口 QA homelab 的运维 / 验证缺口；业务功能缺陷、core / agent 代码改动、跨仓契约变更不在本单（各自立单）。

## 维护本文件

- 新增 task 必须按 [AGENTS.md §8.5](../AGENTS.md) 写全六字段；**六字段里必须显式引用冻结契约的路径与节号**（本代 wave-0 的冻结文本在 `docs/design/qt-decoupling/p0-round2-review.md` §8、`p0-remediation-design.md`、`adr-029-amendment-host-api-v2.md`）。
- 完成即标 ✅（附日期）并移入 `archive/`；本文件只留未完成项。换代时整篇加时间戳归档（`archive/TASKS-YYYY-MM-DD-archived.md`），旧代正文不改写。
- **派工前必须先证伪工单前提**（读码核对 → 不符就停下回报 + 给拆法，不硬做、不扩范围）。
- **执行顺序（偏序，非全序；refactor-plan-review M4）**：硬链 **S-1(QT-60 ✅) → QT-61 → S0（QT-06 → QT-18 → QT-08）→ W0 → S1(QT-05)**；S2 段（QT-17 → QT-07 → QT-19 → QT-09）须在 W0 + QT-05 全绿后；**W1 不依赖 S2**——W0 后即可开工，且 **仅 QT-17 可与 W1 并行**（QT-07/09/19 不与 W1 抢档）；W2 在 W1 后、W3 在 W2 后。同波次内撞文件的按 QT 序号串行，一单一 commit。**W0 完成前不开 W1 的代码单**——否则 artifact 与基准都要重做。
- **冻结 schema 变更评审（硬规则；refactor-plan-review H1）**：凡触碰 `ResultSpec` / `RunSpec` / `SignalSpec` / `docs/SPEC.md` 冻结字段的单，六字段内必须列「**schema 变更评审项 + 需同步更新的 SPEC 节号**」，并按固定顺序执行：**先触发合规测试红 → 更新 SPEC 文本 → 走正式变更评审记录 → 才许合入**；未列评审项的单一律不得改冻结面（含「顺手加一列/加一字段」）。
- **合入门禁（硬约束，不是建议）**：⓪ ~~QT-60 未完成前 QT-06 不得开工~~ → **已满足（QT-60 于 2026-10-20 完成）**，tag 现在可以打在新仓；新增 ⓪' **QT-61 的「gofmt + doc-links」两项绿之前，QT-06 的「两仓 CI 绿」验收不可达**——要么先做 QT-61，要么把 QT-06 验收改成「本次改动相关的 job 绿 + 其余 known-fail 登记」；① **QT-18 未合入 main 前，QT-01 不得合入**——第一个 breaking 就在 QT-01 的 abi v2，护栏不在就会漏；② QT-05 未合入前，QT-07 不得开工；③ QT-07/QT-09 未绿前，不得在任何仓新增跨仓 `replace`（D29 §9 C1）。
- **新需求优先于存量未完成任务**；与旧任务重叠的可合并或直接删除，跨仓迁移的任务条目保留可追溯指针。
- 归档文件的状态标记若与自身完成记录矛盾，**只在文件头加订正说明**，条目正文与标题的历史措辞不改写。
