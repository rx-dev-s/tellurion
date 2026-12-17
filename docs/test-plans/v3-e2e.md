# V3.0 全面测试计划 v1（产品旅程 + 治理门）

- **文件**：[v3-e2e.md](v3-e2e.md)（本文件，叙述版）/ [v3-e2e.yaml](v3-e2e.yaml)（机器可读用例表，72 条，ID 一一对应）
- **日期**：2026-12-18
- **主笔**：测试工程师（dev-rx 团队）；v1 交稿后由产品与开发各出一份评审意见，再修订合并为 v1.1（ID 保持稳定）
- **最高产品基准**：`tellurion-docs:docs/design/v3-0-target-design-whitepaper.md`；黑盒判定以白皮书为准
- **硬约束**：**不得修改 `docs/test-plans/v3.yaml`**。它被 `tellurion-devkit/plans/v3/manifest.yaml` 以 sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471` 钉住，改一个字节 manifest 就对不上。新用例只写 `v3-e2e.{yaml,md}`，复用旧用例一律按 ID 引用（见 §12）。

> **状态声明**：本计划是「要测什么、怎么判、怎么取证」的契约，不是测试结果。本文件里出现的 PR 编号与修复结论一律是**前置状态**，不得读成「已通过」。

---

## 1. 范围与非目标（边界分层 A–F，不扩）

| 层 | 范围 | 本计划处理方式 |
|---|---|---|
| **A 必须 E2E** | J1–J7、J9–J11、X1–X6 | 全量写成用例，P0 必跑，每条配 negative_control |
| **B 带边界** | J8、J12、J13、J11 前瞻活窗口 | 写成 P1 用例，Full 档执行；标清边界与不可用条件 |
| **C 未触发/设计挂起** | Tier 2、知识截止、Event 权威、`batch_event_diff`、组合 `authoritative`、自动再验证、M4 生产接线 | **只做守卫**（不得落地/不得冒充），不测功能；转正须先过设计闸门并另立施工单 |
| **D 外部依赖** | 真钱/XTP、实盘回报、`CORE-BROKER-RUNTIME-RECHECK`、DOC-14 | 标 `excluded`，不排期、不出结论；需要时由 owner 另立单 |
| **E 已裁不做** | webMCP、多 agent 投票、SaaS、实时行情、期权两融、产业链 UI | 只做「不得出现/不得误判」检查（TE-X6-03） |
| **F G0 准入门槛** | CI、覆盖率、gofmt、staticcheck、govulncheck、文档巡检、迁移与保留期 | 不计入产品旅程；**红了 E2E 不启动**（见 §7 入口判据） |

**非目标**：不重写 `v3.yaml`；不在 core 补建 `market.*` 或 AI 实现；不允许在兄弟仓写文件（跨仓用例只读调用其已有测试）；不以 mock 替代真栈后宣称真栈通过；不把「未触发能力」测成功能；不新增「测试专用写端点」。

---

## 2. 当前事实（前置状态，不是已通过）

| # | 事实 | 计划里的使用方式 |
|---|---|---|
| 1 | 裁剪整手已修（PR #64，`42f2daa`）：328,718→328,700，执行层 post-clip fail-closed 422 `order_clip_unexecutable`；**真栈未复验** | TE-J6-01/03 的 oracle 写死 328,700 / 422；**当前只能算代码路径已验证，不得写「真栈通过」** |
| 2 | reference metrics 已修（PR #65，`25207e1`）：同 `run_id` 换 metrics 返回 409；真库用例在 CI 跑过 | TE-J2-05 以真库 integration 用例为 runner，仍需本轮重跑留证 |
| 3 | 起栈材料已刷新（PR #66，`435422e`）：override 开 risk resolve + `k3_after` + service token、`BUILD_COMMIT` 注入、`isolated-smoke.sql`；**真栈 smoke 未实跑** | TE-J1-01/03、TE-J2-01、TE-J6-03 为真栈首跑判据 |
| 4 | devkit 已有 `cmd/e2e-runner`：退出码 0/1/2，零用例/全 skip/缺栈/commit 不匹配均非零；**未接真实活栈** | TE-X3-04 只验 runner 自身契约；不得写成端到端 runner 已验 |
| 5 | 迁移账本按语句计 **159 条**，`Migration 091` 只是编号上限 | TE-J1-03 / TE-J8-02 判据写 `count=159`，**不得写 91** |
| 6 | `TP-G0-03` 只在 devkit 侧标 `not_planned`，core 计划文件里没有这条 | 本文件不新造 `TP-G0-03` 条目；G0 门槛按 §7 引用既有 `v3.yaml` |
| 7 | 已知不可用：TinyGo Nightly（需 GitHub workflow scope）、S1 100 轮待无代理复跑、`LIVE-FILL-FEED` | 列入 §11 未覆盖/未验证，不作为通过项 |
| 8 | 黑名单门在 core 出厂规则下报 `not_configured`，**属预期，不算失败** | TE-J6-03 oracle 明示；不得为变绿去伪造黑名单夹具 |
| 9 | 既有红需先认账：`ORCH-TEST-PROMOTION-REVIEW-RED`；UI 3 条既有 vitest 失败（palette×2、runStatus×1） | 报告单列既有红，不计入「本轮新失败」，更不得当通过 |
| 10 | 仅挂载 core/agent/data/risk/orchestration/broker/ui；strategy/analytics/contracts/kit 未挂载 | 6 条用例标 `blocked (repo-not-mounted)` 并写重开条件（§11） |
| 11 | contracts pin 不一致：core v0.34.0、agent/orchestration v0.33.0、data v0.25.1、risk v0.22.0、broker v0.17.0 | 跨服务形状靠 conformance 兜底，不假设全对齐（TE-X5-02） |

---

## 3. 分层与配比（白盒 45% / 灰盒 35% / 黑盒 20%）

**分层口径**（与工程约束对齐）：

- **白盒（white）**：可读内部状态与结构。必须白盒的项：逐位一致/制度对拍、订单链门控与裁剪整手、幂等事务、auth 三态决策、数据归属与零未来访问、审批不可自批、reference metrics 冲突语义；另含未触发/已裁守卫。
- **灰盒（gray）**：真实 PG / 隔离栈 / worker / 事件与账本，允许只读 DB observer 与运行日志。必须灰盒的项：事件内核权威与 PIT、幂等与重放、worker 异步、风控快照/黑名单、账本审计证据表、迁移 schema 归属、故障恢复。
- **黑盒（black）**：只经公开 HTTP / UI 观察，不读内部实现、不直连应用内部表结构。判定以白皮书为最高基准，输出四态：**符合 / 部分符合 / 缺失 / 不可判**；**只有每一环节都为「符合」才可写「主链达标」**。

**配比计算（用例数 + 工时加权）**：

| 层 | 用例数 | 用例占比 | 单条基线工时（估） | 加权工时 | 工时占比 |
|---|---|---|---|---|---|
| 白盒 | 33 | 45.8% | 4.1 min | 135.3 min | 45.2% |
| 灰盒 | 25 | 34.7% | 4.15 min | 103.75 min | 34.7% |
| 黑盒 | 14 | 19.4% | 4.3 min | 60.2 min | 20.1% |
| **合计** | **72** | **100%** | — | **299.25 min ≈ 5.0h** | **100%** |

- 用例数因整数拆分无法正好落在 45/35/20，取 33/25/14（最大偏差 0.8pp）；按工时加权后收敛到 45.2 / 34.7 / 20.1。
- 上表只计「执行判据」的纯工时，不含起栈、夹具装载、UI 构建与报告汇总；这些开销计入 §6 三档预算。
- 黑盒单条略高是因为需要栈/UI 就绪与留证（截图/DOM/响应体），不是因为它更权威。

---

## 4. 环境与 fixture

| env | 含义 | 判定与清理 |
|---|---|---|
| `hermetic` | 无网络/无 PG 的进程内或源码级测试 | 每次 `-count=1`；不依赖开发机缓存 |
| `temp-db` | 一次性 PG 库（`tellurion_test_<ts>`，`make test` / `tools/ci/testrun` 管建删） | 从不连宿主部署库；测试不得调迁移入口，只走 `storage.NewPostgresStoreConnected` |
| `isolated-stack` | Compose 项目 `tellurion-next`（独立卷 + 127.0.0.1:15432 测试库），按 `docs/STACK-TEST-PREREQ.md` §2 起栈 | 严禁宿主机 5432 / 项目 `tellurion`；每个场景结束按 scope 清理 |
| `ui-stack` | 隔离栈 + 同源构建的 `tellurion-ui` | Playwright `--workers=1`；截图+D渲染证据留存 |
| `blocked (repo-not-mounted)` | 依赖未挂载仓（strategy/analytics/contracts/kit） | **未覆盖**；写重开条件，不得用桩替代后宣称覆盖 |

**fixture 规则**：

1. 任何依赖数据的用例必须自己造数并通过「场景 fixture loader」按 `scope` 命名空间写入、结束按 scope 清理，不得依赖开发机遗留数据。
2. 行情/日历夹具默认走 `deploy/seed/isolated-smoke.sql`（anchor 可 `-v anchor=` 覆盖，贴近执行日）；core 只 INSERT 数据行，**不建 `market.*` 表**（DDL owner 是 `tellurion-data`）。
3. 首次起栈的迁移账本预期 `count=159`（按语句计数，编号上限 091）；空库重放必须零新增行。
4. 风险规则集由 risk 启动时 `SeedFactory` 提供；黑名单未下发时门报 `not_configured` 属预期，**不伪造黑名单夹具**。
5. 每个真栈用例记录 `HEAD sha`、`BUILD_COMMIT`、`/healthz.commit`、镜像提交时间，防陈旧镜像。

---

## 5. 证据格式

每条用例的证据必须落为**三件套**：

1. **命令**：可直接执行的完整命令（即 YAML 的 `runner` 或 `steps` 中的命令原文）；
2. **真实退出码**：进程退出码原值（非 0 即非通过；预期非 0 的负向用例须在用例里明示预期码）；
3. **留存件**：如 `junit.xml`、`stdout/stderr`、响应 JSON、DB 行快照（只读 observer 导出）、`screenshot`/`dom_snapshot`、`trace`、`digest`，路径写入证据目录（如 `reports/test-plans/v3-e2e/<run-id>/TE-XXX/`，不入库竞态、可归档）。

**汇总规则**：

- 报告只能从证据汇总，禁止手写「测试通过」而无证据路径。
- 每条用例的结果状态只允许：`pass` / `fail` / `blocked` / `skipped`（带原因）/ `inconclusive`（带原因与 owner）。除 `pass` 外一切状态**不计通过**。
- 执行器（executor）只产证据；结论由独立 verifier 依据证据与 oracle 出；写实现的人不得同时宣布测试有效。
- `skip` 单独计数并说明原因；**零用例执行判 `fail`**；出现任何未登记的 `inconclusive`，**本轮不出结论**。
- 黑盒四态（符合/部分符合/缺失/不可判）只能从证据映射，不得凭印象写「符合」。

---

## 6. 三档预算

### 6.1 Round A — 2h（准入 + 订单链 + 鉴权 + G10 跨仓主链 + UI 关键回归）

- **配比**：24 条，白/灰/黑 = 6/12/6 = **25% / 50% / 25%**（与全局配比不同，Round A 刻意加重灰盒主链）。
- **纳入用例（24 条）**：`TE-J1-01, TE-J1-02, TE-J1-03, TE-J2-01, TE-J2-04, TE-J2-05, TE-J5-01, TE-J5-04, TE-J6-01, TE-J6-02, TE-J6-03, TE-J6-04, TE-J7-01, TE-J7-05, TE-J9-02, TE-J10-03, TE-J11-01, TE-X1-01, TE-X1-02, TE-X1-03, TE-X3-04, TE-X4-03, TE-X5-01, TE-X5-03`
- **纳入 G0（F 层，不计入 24 条）**：`TP-G0-01`（build/vet/gofmt）、`TP-G0-02`（全量测试+覆盖率 67/77）、`TP-G0-04`（pin 祖先）、`TP-G0-05`（conformance 双侧无 skip）、`TP-G0-06`（设计追溯）；外加 CI 的 staticcheck/govulncheck（以仓库现有 CI 口径为准）、文档巡检（`tools/check_doc_links.py`）、迁移与保留期守卫。`TP-G0-03` 只在 devkit 侧 `not_planned`，本仓不造这条。
- **`not_planned`（Round A 明确不排，留待 Round B / Full）**：
  - 白盒：`TE-J2-02, TE-J2-03, TE-J4-02, TE-J7-02, TE-J3-03, TE-J7-03, TE-J9-01, TE-J10-01, TE-J10-02, TE-J11-04, TE-J12-01, TE-J13-01, TE-J13-02, TE-X2-01, TE-X2-02, TE-X2-03, TE-X3-01, TE-X3-02, TE-X3-03, TE-X4-01, TE-X4-02, TE-X5-02, TE-X5-04, TE-X6-01, TE-X6-02, TE-X6-03, TE-X6-04`
  - 灰盒：`TE-J3-01, TE-J3-02, TE-J4-04, TE-J5-03, TE-J7-04, TE-J8-01, TE-J8-02, TE-J10-04, TE-J11-06, TE-J12-02, TE-J12-03, TE-J12-04, TE-J13-03`
  - 黑盒：`TE-J4-01, TE-J4-03, TE-J5-02, TE-J9-03, TE-J9-04, TE-J11-02, TE-J11-03, TE-J11-05`
  - 说明：上列 `not_planned` 是**日程未排**，不是「不做」；Round A 结果不得覆盖这些用例。

### 6.2 Round B — 3.5–4h

- 补齐全量 UI **32 个 spec**（Playwright `workers=1`），补齐数据质量（J3 三条）、orchestration 研究面（J7/J9/J10/J11）、AI 红线（X2）、失败语义（X3）与三态（X4）白盒腿。
- 覆盖 YAML 中 `phase: round-b` 的 38 条用例，外加既有 `v3.yaml` 中与 G1–G11 对应的复跑（按 ID 引用，不复制）。
- 入口：Round A 的 P0 不得存在未登记 `fail`；Round A 的 `not_planned` 在此档转为 `planned` 后逐条产出证据。

### 6.3 Full — 1–2 天

- 覆盖全量 72 条（含 `phase: full` 的 10 条：`TE-J8-01, TE-J8-02, TE-J11-06, TE-J12-01, TE-J12-02, TE-J12-03, TE-J12-04, TE-J13-01, TE-J13-02, TE-J13-03`）。
- 必做：全量 P0 复跑；**逐条 P0 破坏验证**（独立 worktree 改坏 → 目标用例必须红 → 逐字节还原 → 复跑必须绿）；备份/恢复演练（J8）；故障恢复（隔离依赖/杀 worker/断 risk resolve）与故障注入；证据归档与 verifier 独立复核。
- 黑盒四态汇总（以白皮书为最高基准）：只有每个环节均为「符合」时才写「主链达标」；出现「不可判」必须点名待裁问题与 `human_review`。

---

## 7. 角色与权责分离

| 角色 | 权责 | 禁止 |
|---|---|---|
| 测试计划主笔（测试工程师） | 定义用例、判据、预算与诚实性规则；维护 ID 稳定 | 不改 oracle 去迁就实现；不宣布未跑项通过 |
| 执行器（executor / 被测 agent） | 只执行命令、采集证据 | **被测 agent 不授予 admin/reviewer/approver**；不得同时宣布测试有效 |
| 独立 verifier | 依据证据与 oracle 出结论、汇总四态、签收 | 不得只读报告不核对证据；不得把 skip/blocked/inconclusive 计为 pass |
| 产品 | 对齐验收标准与白皮书解释；评审 v1→v1.1 | 不替执行器改证据 |
| 开发 | 确认修复范围、提供复现与修复 PR；配合破坏验证 | 判据与实现不得同 commit 改动（防「改 oracle 凑绿」） |
| devkit / QA | 判据所有权（计划 runner / 探针 / manifest 绑定） | 不在 core 写业务实现 |

**硬规则**：reviewer ≠ approver（不可同一人兼任）；被测 agent 永不获得审批角色；执行与判定分离。

---

## 8. 入口 / 出口判据

### 入口（Entry）— 任一不满足则 E2E 不启动

1. **G0/F 层全绿**：CI 基线、`go build ./...`、`go vet ./...`、`gofmt -l .` 空、（如有）staticcheck、govulncheck、`tools/check_doc_links.py`、迁移与保留期守卫；`v3.yaml` sha256 仍等于 `6a20dbd7…5471`。
2. 隔离栈按当前提交构建（`BUILD_COMMIT` 注入），`/healthz.commit` 与 HEAD 一致；八服务健康（broker 用 `/healthz`，其 `/readyz` 404 属设计）。
3. 夹具可灌且可清理（scope 化）；迁移账本 `count=159`；风险快照 resolve 可用（`k3_after`）。
4. 证据目录可写；persona/token 工厂可用，角色符合「agent 不给 admin/reviewer/approver」。
5. 若被测代码为未提交工作区或镜像陈旧 → 判入口不成立，不出结论。

### 出口（Exit）— 全部满足才可发布/收口

1. 全量 P0 已执行并有证据三件套；**无零用例**；无未登记 `inconclusive`。
2. `pass / fail / blocked / skipped / inconclusive` 分项计数齐全；`fail` 有可复现步骤、环境、预期/实际与归属；`blocked/skipped` 有原因与重开条件。
3. 每条 P0 至少一条 `negative_control` 已完成「改坏→红→还原→绿」，证据保留。
4. 黑盒四态表已出；「主链达标」仅在每一环节均「符合」时成立。
5. 未覆盖项（未挂载仓、外部依赖、未触发项、已知不可用）单列；不得用 `部分覆盖` 冒充 `通过`。
6. 独立 verifier 签收；若存在任意未登记 `inconclusive`，**本轮不出结论**。
7. 缺陷已按 §10 回仓并登记（或原地不修但登记在案，不得新红当既有噪声）。

---

## 9. 诚实性硬规则（强制条款）

1. **未跑不得写 pass**；`skip` 单独计数并说明原因；**零用例判 fail**。
2. **每条 P0 至少一条 `negative_control`**；改坏必须红，改坏与还原只在独立 worktree/副本进行，共享工作树保持干净。
3. **证据三件套**：命令 + 真实退出码 + 留存件；报告只能从证据汇总，不得手写结论。
4. **除 `pass` 外一切状态不计通过**；出现未登记的 `inconclusive`，本轮不出结论；`blocked` 不得伪装成覆盖。
5. **白皮书 draft/歧义处**标 `inconclusive (draft/ambiguity)` + `human_review`，并点名具体待裁问题与 owner；不得自行补全设计语义。
6. 既有红先认账（`ORCH-TEST-PROMOTION-REVIEW-RED`、UI 3 条既有 vitest 失败），单列为「既有红」，既不掩盖也不混入新失败。
7. 判据与实现不得同 commit 改动；修 oracle 必须先走计划修订（v1.1）与评审。
8. 只读 DB observer 用于取证，不得用写库方式「制造通过」；禁止测试专用写端点。

---

## 10. 需补的测试接口（当前缺口，禁止用测试专用写端点代替）

| # | 接口 | 用途 | 边界 |
|---|---|---|---|
| 1 | **场景 fixture loader（带 scope 清理）** | 按 `scope` 灌行情/日历/协议/证据夹具并在结束清理 | 只写隔离库；不建 `market.*` DDL；不清宿主库 |
| 2 | **只读 DB observer** | 导出 `quant.run_provenance`、结果面、审计证据行快照 | 只读连接；不得直接改业务表 |
| 3 | **persona / token 工厂** | 生成 admin / human_reviewer / approver / user / service token；区分 reviewer 与 approver | **绝不为 agent 签发 admin/reviewer/approver**；token 脱敏留存 |
| 4 | **运行时路由清单与 OpenAPI 对拍** | 核对已注册路由与 `docs/openapi.yaml` / 路由清单一致，防「已裁能力或隐藏端点」漏网 | 只读；差异即红，不做自动改写 |
| 5 | **故障注入边界** | 断 data/risk/broker/ai、杀 worker、灌损坏响应、模拟 commit 不匹配 | 只作用于隔离栈；可一键恢复；注入点写证据 |
| 6 | **重试可观测** | 暴露异步/重试次数、attempt、幂等键与终态原因 | 只读观测面；不自动放宽预算/重试上限 |

> **禁止**：以「测试专用写端点」代替上述接口（会制造第二写面并污染被测语义）。若现有能力不足，登记缺口，不用后门。

---

## 11. 覆盖表、未覆盖项与缺陷回仓

### 11.1 旅程覆盖表（与 YAML 逐条对应）

| 旅程 | 用例数 | P0 / P1 | 用例 ID | 说明 |
|---|---|---|---|---|
| J1 环境/身份就绪 | 3 | 3 / 0 | TE-J1-01, TE-J1-02, TE-J1-03 | 栈就绪、persona/token、夹具与 159 条账本 |
| J2 手工回测 | 5 | 5 / 0 | TE-J2-01, TE-J2-02, TE-J2-03, TE-J2-04, TE-J2-05 | invalid_reasons 空、五身份、确定性、跌停顺延、409/400 |
| J3 数据准备 | 3 | 3 / 0 | TE-J3-01, TE-J3-02, TE-J3-03 | schema 限定、as_of PIT、可空字段与零未来访问 |
| J4 AI 探索与采纳 | 4 | 4 / 0 | TE-J4-01, TE-J4-02, TE-J4-03, TE-J4-04 | 主链、纯反代、畸形拒绝、不可自批 |
| J5 WFA / 批量 | 4 | 4 / 0 | TE-J5-01, TE-J5-02, TE-J5-03, TE-J5-04 | folds 一致、未知字段 400、async worker、UI 上屏 |
| J6 纸面与手工单风控 | 4 | 4 / 0 | TE-J6-01, TE-J6-02, TE-J6-03, TE-J6-04 | 328,700 整手/422、减仓与零截断、真链、paperday |
| J7 协议→证据→八级→策略资产 | 5 | 5 / 0 | TE-J7-01, TE-J7-02, TE-J7-03, TE-J7-04, TE-J7-05 | 2 条 blocked（contracts/strategy） |
| J8 备份/恢复/升级 | 2 | 0 / 2 | TE-J8-01, TE-J8-02 | P1 边界，Full 档 |
| J9 V3 M0 协议主线 | 4 | 4 / 0 | TE-J9-01, TE-J9-02, TE-J9-03, TE-J9-04 | 冻结、幂等、预算、真栈三态 |
| J10 V3 M1 组合主线 | 4 | 4 / 0 | TE-J10-01, TE-J10-02, TE-J10-03, TE-J10-04 | 确定性、三跳、内核权威、身份绑定 |
| J11 V3 M2 证据/晋级/FP | 6 | 5 / 1 | TE-J11-01, TE-J11-02, TE-J11-03, TE-J11-04, TE-J11-05, TE-J11-06 | 缺证据 409、两位人类 reviewer、FP 409、活窗口 P1 |
| J12 V3 M3 双跑/监控/退役 | 4 | 0 / 4 | TE-J12-01, TE-J12-02, TE-J12-03, TE-J12-04 | P1 边界；2 条 blocked（strategy/contracts/analytics） |
| J13 V4 M4 模型宿主 | 3 | 0 / 3 | TE-J13-01, TE-J13-02, TE-J13-03 | P1 边界；生产接线未触发只守卫 |
| X1 鉴权写面 | 3 | 3 / 0 | TE-X1-01, TE-X1-02, TE-X1-03 | 三态决策、写面 503、默认拒绝 |
| X2 AI 红线 | 3 | 3 / 0 | TE-X2-01, TE-X2-02, TE-X2-03 | 无 AI 实现、纯反代、agent 角色红线 |
| X3 失败语义 | 4 | 4 / 0 | TE-X3-01, TE-X3-02, TE-X3-03, TE-X3-04 | fail loud、负结论不折 0、错误码、runner 退出码 |
| X4 三态不互借 | 3 | 3 / 0 | TE-X4-01, TE-X4-02, TE-X4-03 | unavailable/absent/not_evaluated 永不计 pass |
| X5 身份与版本 | 4 | 4 / 0 | TE-X5-01, TE-X5-02, TE-X5-03, TE-X5-04 | pin/祖先、canonical+conformance（blocked）、构建身份、definition_hash（blocked） |
| X6 未触发守卫 | 4 | 4 / 0 | TE-X6-01, TE-X6-02, TE-X6-03, TE-X6-04 | 事件内核、未触发能力、已裁不做、导入者/K3 闸 |
| **合计** | **72** | **62 / 10** | — | 白 33 / 灰 25 / 黑 14 |

### 11.2 未覆盖 / 未验证项（如实列出）

1. **`blocked (repo-not-mounted)`（6 条，未覆盖）**：
   - `TE-J7-03`（contracts：八级晋级/八态闭集）——重开：挂载 `tellurion-contracts` 并按 core pin `v0.34.0` checkout。
   - `TE-J7-04`（strategy + contracts：策略资产生命周期）——重开：挂载两仓并对齐 pin。
   - `TE-J12-03`（contracts + strategy：退役八态留痕）——重开同上。
   - `TE-J12-04`（analytics：TCA / 实际vs预期真栈）——重开：挂载 analytics 并起 :8087，按 V3A-11 真栈判据复跑。
   - `TE-X5-02`（contracts：canonical/严格解析 + 双侧 conformance）——重开：挂载 contracts 与对端，双侧执行数>0 且零 `[skip]`。
   - `TE-X5-04`（strategy：definition_hash 复算）——重开：挂载 strategy 并对齐 pin。
2. **环境/真栈未实跑**：PR #64 裁剪整手真栈复验、PR #65 真库重跑、PR #66 起栈 smoke、devkit `e2e-runner` 接真实活栈——均为「未验证」，在本轮跑出证据前不得写成通过。
3. **C 类未触发项**：Tier 2、知识截止、Event 权威、`batch_event_diff`、组合 `authoritative`、自动再验证、M4 生产接线——只做守卫（TE-X6-01/02/04、TE-J13-03），不测功能。
4. **D 类外部依赖（excluded）**：真钱/XTP、实盘回报、`CORE-BROKER-RUNTIME-RECHECK`、DOC-14。
5. **已知不可用**：TinyGo Nightly（缺 GitHub workflow scope）、S1 100 轮待无代理复跑、`LIVE-FILL-FEED`。
6. **J11 前瞻活窗口（P1）**：需真实窗口推进，缺环境时 `inconclusive`；窗口未结束不得提前宣布达标。
7. **完整 UI 32 个 spec**：Round B 执行；Round A 只跑关键回归（TE-J5-04、TE-X4-03 等）。
8. **既有红**：ORCH 晋级评审红、UI 3 条既有 vitest 失败——需 owner 给出处置，不计本轮新失败。

### 11.3 缺陷回仓

| 缺陷归属 | 回仓 | 附件要求 |
|---|---|---|
| core 引擎/撮合/存储/API/auth | `tellurion`（core） | 最小复现命令、环境（commit/BUILD_COMMIT/镜像时间）、预期 vs 实际、首次失败输出、证据路径 |
| agent 探索/生成/工具 | `tellurion-agent` | 请求/响应脱敏、trace、使用的 persona/token 角色 |
| data connector/归一化/universe | `tellurion-data` | 数据窗口、原始/规范化记录坐标、SQL 可见性 |
| risk 规则/快照/黑名单 | `tellurion-risk` | 规则快照 hash、下发状态（`not_configured` 需注记预期） |
| orchestration 研究/晋级/FP/worker | `tellurion-orchestration` | job/run 行、幂等键、attempt、审计行 |
| broker 通道/整手/拒单语义 | `tellurion-broker` | 请求/回执、mock/live 模式、client_order_id |
| UI 页面/交互 | `tellurion-ui` | 截图/DOM、Playwright trace、前端构建 commit |
| 计划/oracle/runner 问题 | `tellurion-devkit` 或本计划修订（v1.1） | 不改 oracle 迁就实现；判据与实现分 commit |

缺陷必须附严重度排序与可复现步骤；修复后由执行器回归取证、独立 verifier 复核；未修缺陷登记在案，不得当既有噪声吞掉。

---

## 12. 旧用例复用（按 ID 引用 `v3.yaml`，不改它）

本计划复用下列 `TP-*` 用例作为前置/配套，不复制正文：`TP-G0-01/02/04/05/06`（入口 G0）、`TP-G1-04/05`、`TP-G2-01..06`、`TP-G3-03/04/06`、`TP-G4-01..04`、`TP-G5-01..05`、`TP-G6-01..04`、`TP-G7-01..05`、`TP-G8-01..04`、`TP-G9-01..04`、`TP-G10-01..03`、`TP-G11-01..04`。`docs/test-plans/v3.yaml` 的 sha256 必须保持 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`；任何改动都会让 devkit manifest 失配并判红。

---

*Last updated: 2026-12-18（v1 全面测试计划，72 条用例；只新增本文件与 `v3-e2e.yaml`，未改 `v3.yaml` 与业务代码）*
