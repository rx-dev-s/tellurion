# V3.0 全面测试计划 v1.2（产品旅程 + 治理门）

- **文件**：[v3-e2e.md](v3-e2e.md)（本文件，叙述版）/ [v3-e2e.yaml](v3-e2e.yaml)（机器可读用例表，86 条，ID 一一对应）
- **日期**：2026-12-19；**版本**：v1.2（并入 devkit 一期测试接口与实现订正）
- **最高产品基准**：`tellurion-docs:docs/design/v3-0-target-design-whitepaper.md`；黑盒判定以白皮书为准
- **硬约束**：**不得修改 `docs/test-plans/v3.yaml`** —— 被 `tellurion-devkit/plans/v3/manifest.yaml` 以 sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471` 钉住。新用例只写本文件与 `v3-e2e.yaml`；复用旧用例按 ID 引用（§12）。

> **状态声明**：本计划是「要测什么、怎么判、怎么取证」的契约，不是测试结果。PR 编号与修复结论一律是**前置状态**，不得读成「已通过」。

---

## 1. 范围与非目标（A–F 边界，不扩）

| 层 | 范围 | 处理方式 |
|---|---|---|
| **A 必须 E2E** | J1–J7、J9–J11、X1–X6 | 全量用例；每条配 structured negative_control；blocked 不当 pass |
| **B 带边界** | J8、J12、J13、J11 前瞻活窗口 | P1 用例，Full 档；其中 J13-01/02 按更严口径升为 P0（平台安全基线） |
| **C 未触发/设计挂起** | Tier 2、知识截止、Event 权威、`batch_event_diff`、组合 `authoritative`、自动再验证、M4 生产接线 | **只做守卫**，不测功能；相关守卫用例（TE-X6-02、TE-J10-03、TE-J13-03）不混 P0 主链 |
| **D 外部依赖** | 真钱/XTP、实盘回报、`CORE-BROKER-RUNTIME-RECHECK`、DOC-14 | `excluded`，不排期 |
| **E 已裁不做** | webMCP、多 agent 投票、SaaS、实时行情、期权两融、产业链 UI | 只做「不得出现/不得误判」检查（TE-X6-03） |
| **F G0 准入门槛** | CI、覆盖率、gofmt、staticcheck、govulncheck、文档巡检、迁移与保留期 | 不计入产品旅程；红了 E2E 不启动；**G0 全量 `make test`、镜像重建、起栈迁移、UI 构建、报告汇总移出 Round A 窗口单独计时（preroll）** |

**非目标**：不重写 `v3.yaml`；不造测试专用写端点；不把 blocked/skip/inconclusive 写成 pass；不用 core 进程内指标冒充 analytics；不在本仓新增 `market.*` 建表。

---

## 2. 当前事实（前置状态，不是已通过）与 v1.1 事实订正

1. 裁剪整手已修（PR #64，`42f2daa`）：328,718→328,700，执行层 post-clip fail-closed 422 `order_clip_unexecutable`；**真栈未复验**（TE-J6-01/03/07）。
2. reference metrics 已修（PR #65，`25207e1`）：同 `run_id` 换 metrics 返回 409；真库用例在 CI 跑过（TE-J2-05）。
3. 起栈材料已刷新（PR #66，`435422e`）：override 开 risk resolve + `k3_after` + service token、`BUILD_COMMIT` 注入、`isolated-smoke.sql`；**真栈 smoke 未实跑**。
   - **2026-12-18 QA 隔离栈 smoke 实测（tellurion `435422e`，compose 项目 `tellurion-qa-435422e`，独立卷）**：① 原生 Linux 宿主按 §2 原样起栈时 `STRATEGY_ASSET_RESOLVE_URL` 默认 `host.docker.internal:8090` 不可解析，显式 `http://strategy:8090` 后 10 容器全 healthy；② `quant.run_provenance` 在默认 `k3_after` 的 `event_kernel` 路径下 0 行，`GET /api/backtest/{id}/provenance` 404 `job_not_found`，但 `quant.reference_runs` 有行且 `metrics_json` 与响应 14 指标逐值一致；③ `/readyz` checks 为四项（database/schema/sandbox_pit_audit/universe_listing），`universe_listing=unavailable` 不判失败但须写明；④ 黑名单门日志是 `not_enabled`（快照未下发 `governance_blacklist` 族），另有 `tradability_check: not_configured`；⑤ §5.4 旧示例缺必填 `decision_id`（400 `decision_id_required`），补上后 2,000,000 股被 `position_weight`（18.45% > 12%）前置 422 拒；夹具 `volume=1,000,000` 使裁剪量 5,000 已是整百，触发不了 `328,718→328,700`。收口改动见本仓 PR（覆盖层钉 `STRATEGY_ASSET_RESOLVE_URL`、夹具 `volume=65,743,697`、§5.3/§5.4 与 TE-J2-01/TE-J6-03 口径修正；沙箱无 Docker，真栈复验未执行）。
4. devkit 一期已交付 `cmd/fixture-loader` / `cmd/persona-token` / `cmd/db-observer`（main `d573003`，文档 `docs/v3-e2e-test-interfaces.md`）；`cmd/e2e-runner` 仍只有 0/1/2 退出码语义、**未接真实活栈**、尚无 `--expect-commit/--case` 入口（TE-X3-04 仍 blocked，重开条件归 devkit 二期）。
5. 迁移账本按语句计 **159 条**；`Migration 091` 只是编号上限，不是 91 条。
6. `TP-G0-03` 只在 devkit 侧标 `not_planned`，core 计划文件没有这条。
7. 已知不可用：TinyGo Nightly（需 GitHub workflow scope）、S1 100 轮待无代理复跑、`LIVE-FILL-FEED`。
8. 黑名单门在 core 出厂规则下启动日志报 `not_enabled`（risk 快照未下发 `governance_blacklist` 族）属预期，不算失败；另有 `tradability_check: not_configured`，两者按实际记录。
   - 默认 `k3_after` 下 `event_kernel` 身份记 `quant.reference_runs`（不写 `quant.run_provenance`）；`/provenance` 404 `job_not_found` **只表示驱动表无留痕行**，不是回测不存在，也不能替代「身份是否齐备」的断言——J2 身份判据以 `reference_runs.identity_json` 的五身份 + binding 为证据来源。
9. **v1.1 事实订正**：
   - 历史既有红（ORCH promotion、UI 3 条 vitest）已于 **2026-12-15 修复**，不再列为既有红。
   - J13 里程碑统一为 **V3 M4**（原 V4 M4 是笔误）。
   - `market.index_daily` 例外已于 **2026-12-13 撤销**：core 不新增任何 `market.*` 建表（含 index_daily）。
   - **J2 身份判据（撤回上一轮放宽）**：`identity_json` 必须是显式身份视图（非 `{}`）——`identities` 含五身份 `dataset_snapshot_hash` / `params_hash` / `version_hash` / `risk_rules_hash` / `fill_timing`，每项 `{key,status:bound|unbound,value?,reason?}`（`bound` 必须有值、hash 项 64 位小写 hex；`unbound` 必须有 `reason`）；`binding` 必须显式 `bound|unbound`；本路径 `risk_rules_hash=unbound + reason=not_consumed_by_engine`（事件内核不消费规则快照），未带策略资产引用时 `version_hash=unbound + reason=strategy_ref_not_provided`，`fill_timing=bound + value=same_close`。
   - core JWT 角色只有 **viewer / trader / admin / service**；`human_reviewer` / `approver` 由 **tellurion-orchestration 晋级/审批域签发**，reviewer ≠ approver，agent 永不授予 admin/reviewer/approver。
   - `mounted_repos` 补 `tellurion-devkit`；但仍声明 **v3-e2e 不归 devkit manifest 调度**（见 §11）。
   - `forbidden_changes` 已按实际文件路径订正（`pkg/analysis/→cmd/analysis/`、`walkforward_leakage.go`、`handlers_paper.go`、`revalidation.go`、`engine_f1_exit_tradability_test.go`、`model.go` 等）。
   - core `/healthz` **没有** `image_digest`/`image_revision`，不得声称已对拍；镜像身份用 `docker inspect` 留档或标未接线。
12. **v1.2 事实订正**：
   - devkit 一期交付 3 项测试接口（`fixture-loader` / `persona-token` / `db-observer`）；`test_interfaces` 为 3 delivered / 3 not-delivered，余 3 项（route inventory / 故障注入 / 重试可观测）与 `e2e-runner --case/--expect-commit` 接线归 devkit 二期。
   - TE-J2-01 改回 `availability: ready`（fixture-loader apply → 请求 → db-observer 断言 `reference_runs` 五身份与 metrics → cleanup）；TE-J2-04 用 `persona-token` 提供 user token，保留 known-defect diagnostic 且期望仍为 400；TE-J6-03/TE-J7-05 放行；TE-X1-02 改回 `ready` 指向 `deploy/scripts/second-state-smoke.sh`（需 WSL/Git Bash 或按 §4.8 手工执行）。
   - TE-J7-01/TE-J9-02 如实订正：选中测试用 `NewMemoryStore`，隔离库 DSN 未被消费；已删去「查 DB attempt/重放明细」类 oracle，不再暗示已核对 DB。
10. 挂载范围：core/agent/data/risk/orchestration/broker/ui + devkit；strategy/analytics/contracts/kit 未挂载 → 相关用例 `availability: blocked`（repo-not-mounted）并写可复制重开命令。
11. contracts pin 不一致：core v0.34.0、agent/orchestration v0.33.0、data v0.25.1、risk v0.22.0、broker v0.17.0；靠 conformance 兜底，不假设全对齐。

---

## 3. 分层与配比

**分层口径**：

- **白盒（white）**：可读内部状态与结构；含必须白盒项：逐位一致/制度对拍、订单链门控与裁剪整手、幂等事务、auth 三态决策、数据归属与零未来访问、审批不可自批、reference metrics 冲突语义、未触发/已裁守卫。
- **灰盒（gray）**：真实 PG/隔离栈/worker/事件与账本、只读 observer 与运行日志；含必须灰盒项：事件内核权威与 PIT、幂等与重放、worker 异步、风控快照/黑名单、账本审计证据表、迁移 schema 归属、故障恢复。
- **黑盒（black）**：只经公开 HTTP/UI 观察，不读内部实现；以白皮书为最高基准，输出四态 **符合/部分符合/缺失/不可判**；**只有每一环节都「符合」才可写「主链达标」**。

**配比（v1.1）**：

| 层 | 用例数 | 用例占比 | 工时占比 |
|---|---|---|---|
| 白盒 | 39 | 45.3% | **not_measured** |
| 灰盒 | 30 | 34.9% | **not_measured** |
| 黑盒 | 17 | 19.8% | **not_measured** |
| 合计 | **86** | 100% | — |

- 目标 45/35/20；按用例数整数拆分收敛到 45.3/34.9/19.8。
- **工时占比不再使用 4.1/4.15/4.3 的统一估值**：当前没有实测中位数，如实标 `not_measured`；公式 `Σ(cases_l × median_min_l) / Σ`，待首轮 Full 实测中位数回填后再给出工时加权占比（不用估值冒充）。
- 12 条原「env 写活栈、runner 跑单测」的用例已按评审 A1 降到 hermetic/white 或改写成带状态码/字段断言的 HTTP 脚本（见 §13 对照）。

---

## 4. 环境与 fixture

| env（只允许四项） | 含义 | 判定与清理 |
|---|---|---|
| `hermetic` | 无网络无 PG 的进程内/源码级 | `-count=1`；不依赖缓存 |
| `temp-db` | 一次性测试库 `tellurion_test_<ts>`（`TEST_DATABASE_DSN`；`make test/testrun` 建删） | 不连宿主部署库；测试只走 `NewPostgresStoreConnected` |
| `isolated-stack` | Compose 项目 `tellurion-next` + 独立 PG `127.0.0.1:15432`（`docs/STACK-TEST-PREREQ.md` §2） | runner 必须断言 HTTP 状态码 + 响应字段；严禁宿主 5432/项目 `tellurion` |
| `ui-stack` | 隔离栈 + 同源构建的 `tellurion-ui` | Playwright 先 `--list` 断言匹配数>0 再 `--workers=1` 执行；截图/DOM 留存 |
| **availability（不再放 env）** | `ready` / `blocked`；blocked 必须带 `blocked_reason` + `reopen_condition` | 随结果字段汇总，绝不计 pass |

**钉住与 fixture 规则**：

1. 任何依赖数据的用例须由**场景 fixture loader（带 scope 清理）**造数；**`/tmp/*.json` 手写文件不算 loader 已交付**。
2. fixture 写 `market.*` 仅是**测试装填，不计入数据归属判据**；core 仍零 `market.*` DDL（含 index_daily）。DDL owner 是 `tellurion-data`。
3. 首次起栈迁移账本 `count=159`；重启后 `max(applied_at)` 不变；空库重放零新增。
4. 黑名单未下发时门报 `not_enabled`（另有 `tradability_check: not_configured`）属预期，不伪造黑名单夹具。
5. 每个真栈用例记录 HEAD、`BUILD_COMMIT`、`/healthz.commit`、`docker inspect` image id；`/healthz` 无 image_digest/revision，不作对拍声明。
6. **夹具清单（devkit fixture-loader 已交付，场景文件在 `docs/test-plans/fixtures/`）**：已交付 J2-01 回测（market 表含 PIT 列 `visible_at`/`as_of`）、J6-03 手工单（RebalanceDecision + 账户权益/持仓 + liquidity 输入）、J7-05 promotion（reviewer/approver）、J5-04 WFA/leakage 数据、X4-03 三态数据；均带 `scope` 清理。仍待补：停牌/涨跌停/ST 分段/退市/分钟线/listing/黑名单/forward paper active spec/第二态栈；J5-04 与 X4-03 因缺 UI route inventory 与 e2e-runner 接线仍 blocked（devkit 二期）。
7. "测试装填"与"数据归属"：夹具 INSERT 不作为 core 数据归属证据。

---

## 5. 证据格式（run 级 manifest）

**每条 runner** 以 `set -euo pipefail` 运行：

```bash
E="reports/test-plans/v3-e2e/${RUN_ID:-local}/<case-id>"; mkdir -p "$E"
{ <runner 命令>; } 2>&1 | tee "$E/stdout.log"
ec=${PIPESTATUS[0]}; echo "exit=$ec" | tee "$E/summary.txt"
```

- 每条用例 YAML 带 `evidence_path: reports/test-plans/v3-e2e/<run-id>/<case-id>/` 与 `evidence_hash: sha256`。
- **run 级 manifest**（每轮一份，字段固定）：`id`、`status`（`pass|fail|blocked|skipped|inconclusive`）、`command`、`exit_code`、`artifacts[{path, sha256}]`、`env_commit`、`started_at`、`finished_at`、`reason`、`owner`。
- 每条 evidence 至少含 **sha256**，或显式 `hash: n/a` + 理由；报告只能从证据汇总，禁止手写结论。
- `go test` 统一 `-json`、`-run '^Name$'`/`^('A|B')$'`，并断言 `"Action":"run"` 执行数>0（YAML runner 已实现）。
- Playwright 先 `--list` 断言匹配数>0，防 `-g` 0 匹配退 0 的假绿。
- 执行器（executor）只产证据；结论由独立 verifier 出；写实现者不得宣布测试有效。
- 黑盒四态只能从证据映射；`pass_when` / `fail_when` / `inconclusive_when` 已逐条写入 YAML，verifier 按此一致判定。

---

## 6. 三档预算（v1.1）

### 6.1 Round A（A1 2h + A2 2h = 4h，或整体放宽到 4h）

> 评审 A10：2h 不现实。Round A 拆 **A1**（环境/鉴权/订单链）与 **A2**（orchestration/UI/主链），总窗口 4h；以下开销**移出用例窗口单独计时（preroll）**：G0 全量 `make test`（含覆盖率门）、镜像重建、起栈与 159 条迁移、UI 构建、报告汇总。

- phase=round-a 共 25 条（含 blocked 3 条：`TE-J5-04, TE-X3-04, TE-X4-03` 等按 availability 计 blocked，不计入有效执行时长）；有效可执行 = 22 条。
- 分层：scheduled 25 = 白 8 / 灰 11 / 黑 6（32% / 44% / 24%）；目标 25/50/25，因必须白盒项（订单链裁剪/auth 三态）整数拆分与 blocked 变动产生偏差，已在 meta `round_a_split` 如实记录。
- **`not_planned`（Round A 明确不排，留待 Round B / Full）**：`phase: round-b` 的 50 条 + `phase: full` 的 11 条（全部 ID 可直接从 `v3-e2e.yaml` 过滤 `phase != round-a` 得到；例如 `TE-J2-02/03/06, TE-J3-01/02/03, TE-J4-01/02/03/04/05/06/07, TE-J5-02/03/05/06, TE-J6-05/06/07, TE-J7-02/03/04, TE-J8-01/02, TE-J9-01/03/04/05, TE-J10-01/02/04/05/06, TE-J11-02..07, TE-J12-01..04, TE-J13-01..03, TE-X1-02, TE-X2-01..03, TE-X3-01..04, TE-X4-01..03, TE-X5-02/04, TE-X6-01..04`）。
- 纳入 G0（F 层，不计 25 条）：`TP-G0-01/02/04/05/06` + CI staticcheck/govulncheck + `tools/check_doc_links.py` + 迁移/保留期守卫；`TP-G0-03` 仅 devkit 侧 not_planned。
- blocked 用例不得充数：Round A 报告中 blocked 单独计数。

### 6.2 Round B（3.5–4h）

- 补齐全量 UI **32 spec**（含 `--list` 断言）、数据质量（J3）、orchestration 研究面（J7/J9/J10/J11）、AI 红线（X2）、失败语义（X3）、三态（X4）与新增 B 缺口用例。
- 覆盖 `phase: round-b` 的 50 条（其中 blocked 单独计数）；入口：Round A P0 无未登记 fail。

### 6.3 Full（1–2 天）

- 覆盖全量 86 条（含 `phase: full` 的 11 条：`TE-J8-01/02, TE-J11-06, TE-J12-01..04, TE-J13-01..03, TE-J6-06`）。
- 全量 P0 复跑；**逐条 P0 negative_control**（独立 worktree 改坏→红→还原→绿）；J8 备份/恢复；故障恢复/故障注入；manifest 汇总与独立 verifier 复核；黑盒四态汇总。

---

## 7. 角色与权责分离

| 角色 | 权责 | 禁止 |
|---|---|---|
| 计划主笔（测试工程师） | 定义用例/oracle/预算/诚实性规则；维护 ID | 改 oracle 迁就实现 |
| 执行器（executor / 被测 agent） | 只执行命令、采集证据 | **被测 agent 不授予 admin/reviewer/approver**；不得宣布测试有效 |
| 独立 verifier | 按证据 + oracle + `pass_when/fail_when/inconclusive_when` 出结论 | 不得把 skip/blocked/inconclusive 计 pass |
| 产品 | 对齐验收标准与白皮书解释 | 不替执行器改证据 |
| 开发 | 确认修复范围、提供 mutation 点与修复 PR | 判据与实现不得同 commit 改动 |
| devkit / QA | 判据所有权 | 不在 core 写业务实现 |

- **core JWT 角色**：`viewer` / `trader` / `admin` / `service`。
- **reviewer / approver**：由 `tellurion-orchestration` 晋级/审批域签发；**reviewer ≠ approver**；agent 永不授予审批角色。
- 执行与判定分离；判据修改必须先走计划修订（v1.2）与评审。

---

## 8. 入口 / 出口判据

**入口（任一不满足则 E2E 不启动）**：
1. G0/F 全绿：CI 基线、build/vet、`gofmt -l .` 空、staticcheck、govulncheck、`tools/check_doc_links.py`、迁移与保留期守卫；`v3.yaml` sha256 仍 `6a20dbd7…5471`。
2. 隔离栈按当前提交构建，`/healthz.commit == BUILD_COMMIT`（镜像身份用 `docker inspect` 留档）；八服务 healthy（broker `/readyz` 404 属设计）。
3. 夹具可灌可清（scope）；迁移 `count=159`；risk resolve 可用（`k3_after`）；TE-X1-02 按 `deploy/scripts/second-state-smoke.sh` 执行（需 WSL/Git Bash，或按 §4.8 手工执行矩阵）。
4. 证据目录可写；persona/token 工厂与其余 5 个测试接口按 §10 状态标注（未交付即 blocked，不降口径）。
5. 未提交工作区或陈旧镜像 → 入口不成立，不出结论。

**出口（全部满足才可收口）**：
1. 全量 P0（58 条）执行并有三件套；无零用例；无未登记 `inconclusive`。
2. `pass/fail/blocked/skipped/inconclusive` 分项计数齐全；fail 有复现步骤/环境/预期实际/归属；blocked/skipped 有原因+重开条件。
3. 每条 P0 negative_control：bound 的已执行红→还原→绿；gap 的在 §9 缺口表登记并说明未覆盖，不得写成已负控。
4. 黑盒四态表已出；仅每环节「符合」才写「主链达标」。
5. 未覆盖项单列（未挂载仓、接口未交付、外部依赖、未触发项、不可用项）。
6. 独立 verifier 签收；存在未登记 inconclusive → **本轮不出结论**。

---

## 9. 诚实性硬规则（强制条款）

1. **未跑不得写 pass**；`skip` 单独计数并说明原因；**零用例判 fail**。
2. **每条 P0 必须有 negative_control**：
   - `status: bound`：写清改哪个文件、可执行 `apply` 命令、预期非零退出码、独立 `git worktree` 执行（当前 8 条已绑定）；
   - `status: gap`：**明确登记为缺口**（逐条在 YAML `negative_control.status=gap` + `owner` + `reason`，元数据 `meta.negative_control_gaps` 列出 78 条），由开发补 mutation 点后转 bound；**未转 bound 前不得宣称该 P0 的负控已验**，相关结论只能记「未完成负控」。
   - 改坏与还原只在独立 worktree/副本进行，共享工作树保持干净。
3. **证据三件套**：命令 + 真实退出码 + 留存件（sha256 或 `hash: n/a` + 理由）；报告只能从证据汇总。
4. **除 `pass` 外一切状态不计通过**；未登记 `inconclusive` 本轮不出结论；`blocked` 不得伪装覆盖。
5. **白皮书 draft/歧义处**标 `inconclusive (draft/ambiguity)` + `human_review` 并点名待裁问题与 owner。
6. 既有红已按 2026-12-15 修复事实移除，不再列旧红；若新出现失败必须登记。
7. oracle 与实现不得同 commit 修改；修复 oracle 先评审。
8. 只读 DB observer 用于取证；不得用写库「制造通过」；**禁止测试专用写端点**。

---

## 10. 测试接口状态（3 delivered / 3 not-delivered；未交付项归 devkit 二期）

| # | 接口 | 状态 | 边界 |
|---|---|---|---|
| 1 | 场景 fixture loader（带 scope 清理） | delivered | devkit `cmd/fixture-loader`（apply/cleanup/dry-run，单事务、每表行数与 exports、硬拒共享 `tellurion-next` 与非白名单库）；本计划场景文件见 `docs/test-plans/fixtures/` |
| 2 | 只读 DB observer | delivered | devkit `cmd/db-observer`（白名单只读 SELECT 模板 + `--sql`，JSON 输出行数与结果） |
| 3 | persona / token 工厂 | delivered | devkit `cmd/persona-token`（core viewer/trader/admin/service + orchestration reviewer/approver/human_reviewer；原始 token 只写 0600 文件；agent 命中审批角色非零退出） |
| 4 | 运行时路由清单与 OpenAPI 对拍 | not-delivered | 归 devkit 二期；只读，差异即红；UI route inventory 仍缺 |
| 5 | 故障注入边界 | not-delivered | 归 devkit 二期；断 data/risk/broker/ai、杀 worker、坏响应、commit 不匹配；只作用隔离栈可恢复 |
| 6 | 重试可观测 | not-delivered | 归 devkit 二期；只读 attempt/幂等键/终态原因 |

**禁止**用「测试专用写端点」代替。

---

## 11. devkit 接线声明与运行变量

- **不归 manifest 调度**：`v3-e2e.yaml` 当前**不归** `tellurion-devkit/plans/v3/manifest.yaml` 调度（core 仓不得改 devkit manifest；待 devkit 侧把 `v3-e2e.yaml` 的 sha256 与阶段映射加入 `sources` 后再纳入）。
- **e2e-runner 目标入口**（尚未接线，TE-X3-04 blocked）：
  `${WORKSPACE}/tellurion-devkit/cmd/e2e-runner --plan ${WORKSPACE}/tellurion/docs/test-plans/v3-e2e.yaml --case TE-XXX --expect-commit=$(git -C ${WORKSPACE}/tellurion rev-parse HEAD)`
- **环境变量语义**：`E2E_REQUIRE_STACK=1`（缺栈直接非零）、`E2E_EXPECT_COMMIT`（与 `/healthz.commit` 不一致即非零）、`E2E_SERVICE_TOKEN`（service 角色，脱敏留存）、`E2E_USER_TOKEN`、`E2E_TRADER_TOKEN`、`RUN_ID`、`WORKSPACE`。
- **严禁明文 token 进证据**：manifest/日志只留脱敏值（长度/哈希或 `<redacted>`）。
- **镜像身份**：`/healthz` 无 `image_digest`/`image_revision`，不得声称已对拍；用 `docker inspect` 留档或标未接线。
- **mock 成交标注**：所有 mock 通道回执必须标 `channel=mock`，不得当真实成交。

---

## 12. 覆盖表、未覆盖项、缺陷回仓

### 12.1 覆盖表（86 条；与 YAML 逐条对应）

| 旅程 | 用例数 | P0/P1 | 用例 ID |
|---|---|---|---|
| J1 环境/身份就绪 | 3 | 3/0 | TE-J1-01, TE-J1-02, TE-J1-03 |
| J2 手工回测 | 6 | 4/2 | TE-J2-01, TE-J2-02, TE-J2-03, TE-J2-04, TE-J2-05, TE-J2-06 |
| J3 数据准备 | 3 | 3/0 | TE-J3-01, TE-J3-02, TE-J3-03 |
| J4 AI 探索与采纳 | 7 | 6/1 | TE-J4-01, TE-J4-02, TE-J4-03, TE-J4-04, TE-J4-05, TE-J4-06, TE-J4-07（blocked：J4-03） |
| J5 WFA/批量 | 6 | 3/3 | TE-J5-01, TE-J5-02, TE-J5-03, TE-J5-04, TE-J5-05, TE-J5-06（blocked：J5-02, J5-04, J5-06） |
| J6 纸面与手工单风控 | 7 | 5/2 | TE-J6-01, TE-J6-02, TE-J6-03, TE-J6-04, TE-J6-05, TE-J6-06, TE-J6-07（blocked：J6-06） |
| J7 协议→证据→八级→策略资产 | 5 | 2/3 | TE-J7-01, TE-J7-02, TE-J7-03, TE-J7-04, TE-J7-05（blocked：J7-03, J7-04） |
| J8 备份/恢复/升级 | 2 | 0/2 | TE-J8-01, TE-J8-02 |
| J9 V3 M0 协议主线 | 5 | 5/0 | TE-J9-01, TE-J9-02, TE-J9-03, TE-J9-04, TE-J9-05 |
| J10 V3 M1 组合主线 | 6 | 5/1 | TE-J10-01, TE-J10-02, TE-J10-03, TE-J10-04, TE-J10-05, TE-J10-06 |
| J11 V3 M2 证据/晋级/FP | 7 | 4/3 | TE-J11-01, TE-J11-02, TE-J11-03, TE-J11-04, TE-J11-05, TE-J11-06, TE-J11-07（blocked：J11-02, J11-05, J11-06） |
| J12 V3 M3 双跑/监控/退役 | 4 | 0/4 | TE-J12-01, TE-J12-02, TE-J12-03, TE-J12-04（blocked：J12-03, J12-04） |
| J13 V3 M4 模型宿主 | 3 | 2/1 | TE-J13-01, TE-J13-02, TE-J13-03 |
| X1 鉴权写面 | 4 | 3/1 | TE-X1-01, TE-X1-02, TE-X1-03, TE-X1-04 |
| X2 AI 红线 | 3 | 3/0 | TE-X2-01, TE-X2-02, TE-X2-03 |
| X3 失败语义 | 4 | 3/1 | TE-X3-01, TE-X3-02, TE-X3-03, TE-X3-04（blocked：X3-04） |
| X4 三态不互借 | 3 | 2/1 | TE-X4-01, TE-X4-02, TE-X4-03（blocked：X4-03） |
| X5 身份与版本 | 4 | 2/2 | TE-X5-01, TE-X5-02, TE-X5-03, TE-X5-04（blocked：X5-02, X5-04） |
| X6 未触发守卫 | 4 | 3/1 | TE-X6-01, TE-X6-02, TE-X6-03, TE-X6-04 |

**总计 86 条：P0 58 / P1 28；白 39 / 灰 30 / 黑 17；blocked 16。**

### 12.2 未覆盖 / 未验证项

1. **blocked repo-not-mounted（7 条，P1）**：TE-J7-03、TE-J7-04、TE-J12-03、TE-J12-04、TE-X5-02、TE-X5-04、TE-J6-06；重开条件（可复制命令）已逐条写在 YAML `reopen_condition`。
2. **blocked test-interface-missing（8 条，P1）**：TE-J4-03、TE-J5-02、TE-J5-04、TE-J5-06、TE-J11-02、TE-J11-05、TE-J11-06、TE-X4-03；其中 J5-04/X4-03 的数据侧夹具已交付，仍缺 UI route inventory 与 e2e-runner 接线，重开条件为 devkit 二期。
3. **blocked devkit-not-wired（1 条）**：TE-X3-04（devkit 二期交付 `cmd/e2e-runner --expect-commit --case` 入口与真栈接线后重开）。
4. **真栈/真库未实跑**：PR #64 真栈复验、PR #65 真库重跑、PR #66 起栈 smoke、devkit 接活栈；在跑出证据前不得写通过。
5. **C 类未触发项**：Tier 2、知识截止、Event 权威、`batch_event_diff`、组合 `authoritative`、自动再验证、M4 生产接线只守卫（TE-X6-01/02/04、TE-J10-03、TE-J13-03，均不混 P0 主链）。
6. **D 类 excluded**：真钱/XTP、实盘回报、`CORE-BROKER-RUNTIME-RECHECK`、DOC-14。
7. **已知不可用**：TinyGo Nightly、S1 100 轮无代理复跑、`LIVE-FILL-FEED`。
8. **负控缺口**：78 条 `negative_control.status=gap`（见 `meta.negative_control_gaps`），待开发补 mutation 点后转 bound；未转前相关 P0 只能记「负控未完成」。
9. **既有红已核实修复**（2026-12-15），不再列既有红。

### 12.3 缺陷回仓

| 缺陷归属 | 回仓 | 附件 |
|---|---|---|
| core 引擎/撮合/存储/API/auth | tellurion | 最小复现命令、commit/BUILD_COMMIT/镜像 id、预期 vs 实际、证据路径 |
| agent | tellurion-agent | 脱敏请求/响应、trace、角色 |
| data | tellurion-data | 窗口、原始/规范化坐标 |
| risk | tellurion-risk | 快照 hash、下发状态（黑名单 not_enabled / tradability_check not_configured 注预期） |
| orchestration | tellurion-orchestration | job/run、幂等键、attempt、审计行 |
| broker | tellurion-broker | 回执、channel=mock/live、client_order_id |
| UI | tellurion-ui | 截图/DOM、Playwright trace、构建 commit |
| 计划/oracle/runner | tellurion-devkit 或本计划 v1.2 | 判据与实现分 commit |

**已登记缺陷（known_defect）**：`/api/backtest` 与 `/api/expression/validate` 顶层未知字段当前不过滤返回 200（TE-J2-04、TE-J4-03，owner=core API）；修复前 ci=diagnostic，不得签 pass；negative_control 方向已订正为「关闭/去掉 DisallowUnknownFields → 本条红」。

---

## 13. 旧用例复用与 v1.1 评审对照

- 复用 `v3.yaml` 的 `TP-G0-01/02/04/05/06`、`TP-G1-04/05`、`TP-G2-01..06`、`TP-G3-03/04/06`、`TP-G4-01..04`、`TP-G5-01..05`、`TP-G6-01..04`、`TP-G7-01..05`、`TP-G8-01..04`、`TP-G9-01..04`、`TP-G10-01..03`、`TP-G11-01..04`；`v3.yaml` sha256 保持 `6a20dbd7…5471`。
- 评审 52 条逐条改动见本轮 PR 描述与主笔回复的「评审意见 → 改动」对照表；结构性改动摘要：A1 降级/HTTP 脚本、A2 7 条 HTTP 断言化、A3 测试名与 `-json` 执行数断言、A4 J6-03 decision_id 夹具、A5 两条 diagnostic+缺陷登记、A6 X1-02 blocked+矩阵、A7 J1 readyz 四项/迁移 159、A8 6 接口 blocked、A9 manifest/证据 sha256、A10 Round A 拆 A1/A2 + preroll + 不编造工时、A11 devkit 声明与变量语义、A12 事实/路径订正、A13 负控结构化（bound/gap）、A14 优先级/ci/env 收紧、A15 三态判定字段；B 新增 14 条用例；C 修 X5-01/X6-03/J8/多步 runner/绝对路径/夹具清单/Playwright list/fixture 归属声明。

---

*Last updated: 2026-12-19（v1.2：接入 devkit 一期接口并订正实现描述；86 条用例；未改 `v3.yaml` 与业务代码）*
