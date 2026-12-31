# V3.0 全面测试计划 v1.3.2（产品旅程 + 治理门）

- **文件**：[v3-e2e.md](v3-e2e.md)（本文件，叙述版）/ [v3-e2e.yaml](v3-e2e.yaml)（机器可读用例表，86 条，ID 一一对应）
- **日期**：2026-12-31（v1.3.2 修订落盘 2027-01-01）；**版本**：v1.3.2（Round B 锚点与路径 P1 修正：`TE-X6-01`/`TE-J11-04`/`TE-X4-02` 三条 gate runner 精确测试锚点与包范围见 §14.11.A；`TE-X6-03` runner/`forbidden_changes`/`negative_control.apply` 与 `TE-J11-05` `forbidden_changes` 路径对齐见 §14.11.B；`meta` 仅 `version` 变动，`ready` 75 / `blocked` 11 （Round B `ready` 46 / `blocked` 4）与全部 `oracle`/`pass_when`/`fail_when`/`inconclusive_when`/`ci`/`steps`/`availability` 零变化。前序 v1.3.1 见 §14.10、v1.3 见 §14.9）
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
- 覆盖 `phase: round-b` 的 50 条（v1.3.1 实算：其中 **ready 46 条**、`blocked` **4 条**单独计数；原 v1.3 为 ready 41 / blocked 9）；入口：Round A P0 无未登记 fail。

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
| J4 AI 探索与采纳 | 7 | 6/1 | TE-J4-01, TE-J4-02, TE-J4-03, TE-J4-04, TE-J4-05, TE-J4-06, TE-J4-07 |
| J5 WFA/批量 | 6 | 3/3 | TE-J5-01, TE-J5-02, TE-J5-03, TE-J5-04, TE-J5-05, TE-J5-06（blocked：J5-02, J5-04, J5-06） |
| J6 纸面与手工单风控 | 7 | 5/2 | TE-J6-01, TE-J6-02, TE-J6-03, TE-J6-04, TE-J6-05, TE-J6-06, TE-J6-07（blocked：J6-06） |
| J7 协议→证据→八级→策略资产 | 5 | 2/3 | TE-J7-01, TE-J7-02, TE-J7-03, TE-J7-04, TE-J7-05 |
| J8 备份/恢复/升级 | 2 | 0/2 | TE-J8-01, TE-J8-02 |
| J9 V3 M0 协议主线 | 5 | 5/0 | TE-J9-01, TE-J9-02, TE-J9-03, TE-J9-04, TE-J9-05 |
| J10 V3 M1 组合主线 | 6 | 5/1 | TE-J10-01, TE-J10-02, TE-J10-03, TE-J10-04, TE-J10-05, TE-J10-06 |
| J11 V3 M2 证据/晋级/FP | 7 | 4/3 | TE-J11-01, TE-J11-02, TE-J11-03, TE-J11-04, TE-J11-05, TE-J11-06, TE-J11-07（blocked：J11-05, J11-06） |
| J12 V3 M3 双跑/监控/退役 | 4 | 0/4 | TE-J12-01, TE-J12-02, TE-J12-03, TE-J12-04（blocked：J12-03, J12-04） |
| J13 V3 M4 模型宿主 | 3 | 2/1 | TE-J13-01, TE-J13-02, TE-J13-03 |
| X1 鉴权写面 | 4 | 3/1 | TE-X1-01, TE-X1-02, TE-X1-03, TE-X1-04 |
| X2 AI 红线 | 3 | 3/0 | TE-X2-01, TE-X2-02, TE-X2-03 |
| X3 失败语义 | 4 | 3/1 | TE-X3-01, TE-X3-02, TE-X3-03, TE-X3-04（blocked：X3-04） |
| X4 三态不互借 | 3 | 2/1 | TE-X4-01, TE-X4-02, TE-X4-03（blocked：X4-03） |
| X5 身份与版本 | 4 | 2/2 | TE-X5-01, TE-X5-02, TE-X5-03, TE-X5-04（blocked：X5-04） |
| X6 未触发守卫 | 4 | 3/1 | TE-X6-01, TE-X6-02, TE-X6-03, TE-X6-04 |

**总计 86 条：P0 58 / P1 28；白 39 / 灰 30 / 黑 17；blocked 11（ready 75）。**

### 12.2 未覆盖 / 未验证项

1. **blocked test-interface-missing（4 条，v1.3.1 实算 `meta.blocked_summary`）**：TE-J5-02、TE-J5-06、TE-J11-05、TE-J11-06。其中 `J5-06/J11-05/J11-06` 缺场景 fixture 变量（`FIXTURE_WFA_REQUEST` / `FP_RUN_DAY_BODY`）与对应 UI/e2e 接线；`TE-J5-02` 的 persona/token 工厂已交付，保留原因是 runner schema 断言（`windows` 字段 + `test("unknown_field")` 匹配不到空格的 `unknown field`）与 oracle「合法请求 200」子句未覆盖（重开条件见 YAML `reopen_condition`）。
2. **blocked oracle-coverage-gap（4 条，v1.3.1 新增分组，原 `repo-not-mounted` 组仓已全部在池 A 挂载）**：TE-J12-03、TE-J12-04、TE-X5-04、TE-J6-06。仓挂载已不再阻塞，保留 `blocked` 是因现有 runner 不能自足证明 oracle 全部子句（账本测试未跑 + `rollback` 语义歧义、`UniverseRef/LabelRef/CostModelRef` 换值改 hash 断言缺失、真栈 TCA/归因与 core 账本同源对照未执行且包测试有 14 个 skip）。逐条实测依据与重开条件见 YAML 与 §14.10。原 `repo-not-mounted` 组中 `TE-J7-03`、`TE-J7-04`、`TE-X5-02` 已在本版解锁为 `ready`（diagnostic）。
3. **blocked devkit-phase2 / devkit-not-wired 接线缺口（`devkit-phase2` 组 3 条）**：`TE-J5-04`、`TE-X3-04`、`TE-X4-03`（在 `meta.blocked_summary` 中实算键名为 `devkit-phase2`；其中 `TE-J5-04`/`TE-X4-03` 缺 devkit 二期 UI route inventory 与 `e2e-runner --plan/--case` 接线，`TE-X3-04` 按 §14.5 既有裁决保留 `blocked` 不变，历史称 `devkit-not-wired`）。三组相加 4 + 4 + 3 = **11** 条，与 `meta.blocked_count` 一致。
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

## 14. QA 环境执行补充口径（2026-12-31 增补，docs-only）

### 14.1 效力与边界（只增执行说明，不改判据）

- 本节只补充「在 QA 环境执行时如何核对前置、如何分组报告、遇到已核实的工具/环境冲突如何记账」，**不改 `v3-e2e.yaml` 一个字**（86 条 ID、`layer`、`env`、`priority`、`ci`、`availability`、`oracle`、三个条件字段、`runner`、`negative_control` 全部不动），**不改 `v3.yaml`**（sha256 仍为 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`），**不改业务代码**，版本号保持 `v1.2`。（以上为 2026-12-31 增补 §14 时的口径；同日 v1.3 正式修订见 §14.9，按 `CORE-E2E-DBNAME-01` 只改 `TE-J1-03`/`TE-J8-01` 的 runner 与前置、`TE-X5-03` 的 oracle 等价判据及元数据版本，`v3.yaml` 仍零改动。）
- 本节不修改 §1–§13 任何 oracle 或状态定义。涉及 oracle / `pass_when` / `fail_when` / `inconclusive_when` 的判定仍以 YAML 字段与 §7–§9 为准；本节解释的是「多条字段同时命中时如何按既有条文裁决」与「当前 `origin/main` 工具源码的真实行为」。
- 关联工单：`docs/TASKS.md` 的 `CORE-E2E-QA-EXEC-01`（QA 落地执行与全量重跑）与 `CORE-E2E-DBNAME-01`（§14.3 库名/容器名硬编码冲突的计划修订）。

### 14.2 执行位置、目标隔离池与 QA 共存约束

- **用户裁决（2026-12-31，已生效决策；执行落地属后续步骤）**：所有 E2E 在 QA 环境执行；Windows 开发机只作控制端与证据归档端，不在 Windows 本机跑 E2E 充当有效覆盖。
- **池 A（Docker Compose 隔离栈，QA 宿主 Docker）**：
  - 目标承接 `env=isolated-stack`（14 条）以及 `runner` 中指向 `127.0.0.1:8085`（9 条）、`:8088`（`TE-J7-05`、`TE-J9-04`）、`:8092`（`TE-J11-06`）的用例。
  - 对齐 §4 与 `docs/STACK-TEST-PREREQ.md` §2：Compose 项目名 `tellurion-next`，PG 发布在 `127.0.0.1:15432`；**严禁宿主 `5432`，严禁 Compose 项目名 `tellurion`**。
- **池 B（K3s 独立命名空间 `qa-e2e`）——当前未就绪**：
  - 截至 2026-12-31 只读核查，K3s 中**不存在 `qa-e2e` namespace**。本集群 `CreateNamespace=false`，新建 namespace **必须先经 `homelab-terraform` PR 并由 CI apply**；**禁止 `kubectl create namespace`**，禁止直推 `homelab-terraform` / `k8s-gitops` 的 `main`，禁止手工改 ArgoCD 管理下的 `qa`（`qa-apps` 为 `prune+selfHeal`，手改会被回滚）。
  - K3s 内 Pod 镜像只能来自 `127.0.0.1:5000` 本地 registry。agent 会话对集群的写操作只走 `qa-ops` 白名单动词或人工 PR，不持直连 `kubectl` 写权限。
  - 池 B 未就绪前，任何要求 K3s `qa-e2e` 隔离拓扑的项如实记未就绪/前置不满足，**不得拿共享 `qa` namespace（`postgres-0`、在跑业务 Pod）冒充池 B 做故障注入**。
- **QA 共享环境共存红线（2026-12-31 实测）**：
  - 现有旧测试栈 Compose 项目 `tellurion-qa-435422e` 的 **10 个容器全部 healthy 在跑**（已运行 12 天），占用 `127.0.0.1:15432` 以及 `8085`–`8092` 端口；独占卷为 `tellurion-qa-435422e_next-pgdata` 与 `tellurion-qa-435422e_strategy-artifacts`。起池 A 项目 `tellurion-next` 前**必须先经用户明确授权清理该旧栈的容器/网络/上述两个卷**，不得擅自删栈或删卷，不得顺手删除 `/home/ruoxi/qa-rounda-1218` 源码与历史证据目录。
  - K3s `qa` namespace 的 `postgres-0`、ArgoCD、`qa-registry`、`observability` namespace 观测栈（Prometheus/Grafana/Loki/Tempo/Alertmanager 已运行 16 天且健康）**一律不动**。`observability` 内有 `v3-probe` CronJob **每 10 分钟**运行一次（12-31 观测：最近 3 次 Completed，此前多次 Error）——证明 QA 存在后台定时活动，池 A/B 不得占用或依赖其他租户的共享服务实例。
  - `qa-ops` 实况（2026-12-31 只读核实）：进程 `/home/ruoxi/qa-bin/qa-ops` 在 `127.0.0.1:8199` 提供 `/healthz=ok`，但**由 nohup 直接拉起（2026-12-15 起未重启），无 systemd 单元托管、用户 `Linger=no`**，宿主重启后不会自动恢复；环境变量由 `~/qa-ops.env` 注入，`QA_OPS_ALERTMANAGER_URL` 与 `QA_OPS_LOKI_URL` **均未设置**（`silence_alert` 生产审计调用次数为 0，告警静默当前不可依赖）。若测试依赖告警静默，必须把该项作为前置不满足处理，不得假定 `silence_alert` 可用。
- **QA 用户级工具链现状与缺口（2026-12-31 实测）**：
  - 已在 PATH：`jq 1.7`、`python3`、`curl`、`git`、`docker`、`bash`；`psql`/`pg_dump` 等 libpq 客户端不在宿主 PATH（相关 runner 用 `docker exec "$PG" psql/pg_dump/createdb/dropdb` 调用容器内工具，不依赖宿主 `psql`）。
  - **宿主用户 PATH 中无 `go` 二进制**（全盘未见用户态 Go 安装；Docker 本地已有 `golang:1.26.12-alpine` 与 `golang:1.26.11-alpine` 镜像），而 core `go.mod` 要求 `go 1.26.12`。YAML runner 内有大量 `go test` 与 `go run ./cmd/fixture-loader|persona-token|db-observer`，因此**池 A 正式执行前必须在 QA 用户目录安装/部署 Go `1.26.12` 并加入执行会话 PATH**（无需 sudo），并设置独立的用户级 `GOCACHE`/`GOPATH`（避免污染或争用 self-hosted runner 的缓存）。本机现有兄弟仓 `go.mod` pin 须核对兼容（core `go.mod` 当前要求 Go `1.26.12`）。

### 14.3 池 A 库名/容器名与 `isolateddb` 白名单硬冲突（C-DBNAME）

以下三方事实均已在 `origin/main` 源码中逐字核实：

1. `deploy/compose/isolated-test.override.yml` 固定 `POSTGRES_DB: tellurion`，PG 发布 `127.0.0.1:15432`（容器名由 Compose 项目名派生：项目 `tellurion-next` ⇒ 容器 `tellurion-next-pg-1`）。`TE-J1-03` 与 `TE-J8-01` 的 `runner` 及其 `negative_control` 均**硬编码 `docker exec tellurion-next-pg-1 psql -U postgres -d tellurion`（或 `PG=tellurion-next-pg-1; DB=tellurion`）**，且 `TE-J1-03` runner 内含 `cd "${WORKSPACE}/tellurion" && docker compose -p tellurion-next restart analysis-service`。
2. devkit `internal/isolateddb/dsn.go` 的 `ValidateDSN`（`fixture-loader` 与 `db-observer` 连库前必过此守卫）：
   - 库名必须匹配 `^(env_[a-z0-9_]{2,40}|tellurion_test_[a-z0-9_]{2,40}|tellurion_e2e_[a-z0-9_]{2,40})$`；
   - 显式拒绝库名 `tellurion` / `tellurion-next` / `tellurion_next`、系统库 `postgres`/`template0`/`template1`，并拒绝 host 或连接串参数中出现子串 `tellurion-next` / `tellurion_next`。
3. 因此**同一个物理数据库不可能同时满足两侧字符串约束**：库名 `tellurion` 过不了 `isolateddb`；库名改成 `tellurion_e2e_<runid>` 能过 `isolateddb`，但 `TE-J1-03`/`TE-J8-01` 里写死的 `-d tellurion` 连的不是业务库。

**处置规则（不绕过守卫、不制造假验证）**：

- **v1.3 前处置（历史）**：池 A 曾采用隔离业务库名 `tellurion_e2e_<runid>`（`<runid>` 仅用 `[a-z0-9_]`，整库名长度控制在 47 字符内），通过仓库目录外的 Compose override 统一设置 `POSTGRES_DB` 与各服务 DSN 的库名，把池 A Compose 项目名设为 `tellurion-next`（容器名自然为 `tellurion-next-pg-1`）；`TE-J1-03` 与 `TE-J8-01` 因 runner 硬编码 `-d tellurion` 无法作用于业务库，**如实判 `inconclusive`**（reason_code=`interface_env_conflict`，owner=`CORE-E2E-DBNAME-01`）。
- **v1.3 修订（2026-12-31，`CORE-E2E-DBNAME-01` 已落地）**：`deploy/compose/isolated-test.override.yml` 的 `POSTGRES_DB`、PG healthcheck 与八个有库服务的 DSN/`DATABASE_DATABASE` 统一参数化为 `${E2E_DB_NAME:-tellurion}`（不设该变量时行为与旧版一致；隔离真栈起栈注入 `E2E_DB_NAME=tellurion_e2e_<runid>` 即可让全部服务与 PG 同库，无需再靠仓库外 override 改库名）。`TE-J1-03`/`TE-J8-01` 的 `runner` 与 `TE-J1-03` 的 `negative_control.apply` 参数化 `E2E_DB_NAME`（默认 `tellurion_e2e_isolated`，须匹配 `isolateddb` 白名单 `tellurion_e2e_*`/`tellurion_test_*`/`env_*`）、`E2E_PG_CONTAINER`（默认 `tellurion-next-pg-1`）、`E2E_COMPOSE_PROJECT`（默认 `tellurion-next`）、`E2E_SERVICE_CONTAINER`（默认 `${E2E_COMPOSE_PROJECT}-analysis-service-1`）；运行前断言变量非空、PG 与 service 容器存在、且 `$E2E_DB_NAME` 等于 analysis-service 容器环境 `DATABASE_DATABASE`（不一致直接前置失败，不静默查另一库）。`TE-J1-03` 另修两处计划缺陷：① 注入 `TEST_DATABASE_DSN`（须指向同实例 `tellurion_test_*` 临时库；缺 DSN 前置失败，不再让 `TestPaperDayDBMigrationReplayZero` 因 `SkipNoDB` 被跳过）；② `-run` 正则改为 `^(TestPlanMigrations.*|TestNewestMigrationIsLast)$`（`pkg/storage` 无精确 `TestPlanMigrations`，旧正则零匹配）。**oracle 数值/逻辑断言一字未改**（对照表见 §14.9）。
- **两条绝对禁令**：
  1. **严禁在 `tellurion_e2e_<runid>` 业务栈旁另建一个空的/非服务所用的 `tellurion` 库给 `TE-J1-03`/`TE-J8-01` 充数**——`TE-J1-03` 的「重启前后 `max(applied_at)` 不变」若查在无人写入的库上就是假通过，`TE-J8-01` 备份恢复也会偏离真实业务库；
  2. **严禁用 PgBouncer/代理把名为 `tellurion_test_*`/`tellurion_e2e_*` 的逻辑库映射到物理库 `tellurion`，或利用 DSN 解析差异欺骗 `ValidateDSN`**——这等于把名为隔离测试库的 DSN 实际写入 `tellurion`，属于绕过安全守卫本意（违反 `qa-env-map` §2 与 §9.8 诚实原则）。
- **解锁状态**：已由 `CORE-E2E-DBNAME-01` 在 v1.3 落地（正式计划修订 PR，只动计划文件、compose override 与文档，无业务代码改动）；oracle 数值断言（迁移计数 159、`max(applied_at)` 重启前后相等、备份恢复前后表级 hash 相等）一字不改。QA 复验记录归执行报告与台账，本计划不写测试结果。

### 14.4 `execution_form`（runner 实际执行形态；仅作报告分组维度）

§3 已有黑/灰/白盒 `layer`（white 39 / gray 30 / black 17），§4 已有 `env` 四项（hermetic 66 / isolated-stack 14 / temp-db 3 / ui-stack 3）。`execution_form` 描述的是 **`runner` 脚本实际用什么方式取证**，三者正交，报告中每行并列展示 `layer`、`env`、`execution_form`，**`execution_form` 不回写 YAML、不改 §3 配比、不改 oracle**。

按以下**互斥优先级**（自上而下首条命中即定）对 86 条 `runner` 静态归类（归类规则不变，下表 ready/blocked 分布已按 v1.3.2 现行 YAML 复核实算不变，总和断言为 86；归类总数列不变）：

| `execution_form` | 判定规则（按优先级） | 条数 | 说明 / 代表 |
|---|---|---|---|
| `ui-playwright` | `runner` 调用 `playwright` / `npx playwright` | 4 | `TE-J5-04, TE-J5-06, TE-J11-05, TE-X4-03`（需 UI 依赖与可达 `baseURL`） |
| `db-admin` | 非 UI，`runner` 含 `pg_dump`/`pg_restore`/`createdb`/`dropdb` | 1 | `TE-J8-01`（`docker exec "$PG" pg_dump/createdb/dropdb`） |
| `script-static` | 非以上，`TE-X1-02` / `TE-X5-01` / `TE-X6-03` | 3 | `TE-X1-02` 跑 `second-state-smoke.sh`（Linux 原生 bash 即可，无需 §8 L168 针对 Windows 所写的 WSL）；`TE-X5-01` 跑 `check_contract_pin.py --self-test`/`--offline`；`TE-X6-03` 跑跨仓路径检查与禁用词 `grep`（命中为 0 才通过） |
| `go-test-http` | 非以上，同时含 `go test` 与 `curl` | 2 | `TE-J1-03`（另含 `docker exec` psql 与 `docker compose ... restart`）、`TE-X5-03` |
| `http-flow` | 非以上，含 `curl`（主判据为 HTTP 状态码与响应字段；前置可 `go run` fixture-loader/persona-token） | 8 | 含 `TE-J1-01, TE-J2-01, TE-J2-04, TE-J4-03, TE-J5-02, TE-J6-03, TE-J7-05, TE-J11-06`（成员以规则实算为准） |
| `go-test` | 其余以 `go test` 为判据的 runner（前置可含 `go run` 工具或 `cd`） | 68 | 完整成员由上方规则直接对 `v3-e2e.yaml` 计算生成，不在文档手抄第二份清单防漂移 |

`execution_form` 与 YAML `availability` 的交叉分布（脚本从 `v3-e2e.yaml` 实算）：

| `execution_form` | `availability: ready` | `availability: blocked` | 成员明细（`go-test` 的 ready 成员由规则导出） |
|---|---|---|---|
| `go-test` | 63 | 5 | ready 代表：`TE-J1-02`, `TE-J2-02`, `TE-J2-03`, `TE-J2-05`, `TE-J3-01` 等；blocked（全部 5 条）：`TE-J12-03`, `TE-J12-04`, `TE-X3-04`, `TE-X5-04`, `TE-J6-06` |
| `http-flow` | 6 | 2 | ready 代表：`TE-J1-01`, `TE-J2-01`, `TE-J2-04`, `TE-J4-03`（v1.3.1 解锁）, `TE-J6-03`, `TE-J7-05`；blocked（全部 2 条）：`TE-J5-02`, `TE-J11-06` |
| `go-test-http` | 2 | 0 | ready 代表：`TE-J1-03`, `TE-X5-03` |
| `script-static` | 3 | 0 | ready 代表：`TE-X1-02`, `TE-X5-01`, `TE-X6-03` |
| `ui-playwright` | 0 | 4 | ready 代表：无；blocked：`TE-J5-04`, `TE-J11-05`, `TE-X4-03`, `TE-J5-06` |
| `db-admin` | 1 | 0 | ready 代表：`TE-J8-01` |
| **合计** | **75** | **11** | **86** |

从交叉表可见两个必须明说的事实：

1. **`ui-playwright` 4 条当前全部是 `availability: blocked`（`ready=0`）**——按本 YAML 现行状态，**没有任何一条 ready 的 Playwright UI 用例**。因此 UI 真实链路在 `availability` 正式解锁前只能作为重开证据出现，**不得用 `go-test` 里的内存/桩测试冒充「UI 浏览器 E2E 已覆盖」**。
2. `ready` 的 **75** 条（v1.3.2）不等于「开箱即绿」，已知注意项如下（与 §14.7 裁决规则一致）：① `TE-J1-03` 与 `TE-J8-01` 的库名/容器名参数化已在 v1.3 落地并池 A 实测 pass（`CORE-E2E-DBNAME-01` 已闭环归档），但要求显式注入合规 `E2E_DB_NAME`（`TE-J8-01`）/ 满足其库名一致性前置；② `TE-J2-04`（`ci=diagnostic` + `known_defect`）与新解锁的 `TE-J4-03`（同为 `ci=diagnostic` + `known_defect`）在 `CORE-API-UNKNOWN-FIELD-01` 未修前预期 **`fail (diagnostic)`**，不进 gate 计数但如实计入 `fail`；③ `TE-J2-01`（`round-a` `ci=gate`）虽已补齐 token 与 `bound` 分支断言，但因 `CORE-REFRUN-INPUT-DRIFT-01` 未闭环、当前池 A 业务库已有 09:26 UTC 落库的 `reference_runs` 行 `e9e93919…`，当前库原样重跑预期撞 E-V31-3 冲突闸返回 HTTP 409 → **`fail (gate)`**（见 §14.10.A.3）；④ 新解锁的 `TE-J7-03`（contracts）、`TE-J7-04`（strategy）、`TE-J11-02`（orchestration）、`TE-X5-02`（contracts/core/agent 三侧 conformance）与既有 `TE-X5-01` 等跨仓用例要求 `${WORKSPACE}` 下挂载对应兄弟仓且执行环境提供 `go`（QA 池 A 宿主 `PATH` 无 `go`，本轮经 `golang:1.26.12` 容器执行；兄弟仓缺失按前置不足判 `inconclusive`）；⑤ `TE-J11-02` 覆盖的是 orchestration 进程内服务层（`internal/pipeline` / `internal/promotion` 等，实测 `./internal/promotion/...`），不宣称 HTTP 级 two-reviewer；⑥ `TE-X1-02` 需 `E2E_FULL_AUTH_URL`/`E2E_VIEWER_TOKEN`，`TE-X5-01` 需 `${WORKSPACE}` 下 `contracts` 与 `kit`（缺失按其专属 `inconclusive_when` 判 `inconclusive`）。

### 14.5 三套「状态 / 就绪」概念分离（防旧结论与字段混同）

1. **YAML `availability`（v1.3.2 现行 `ready` 75 / `blocked` 11；历史 v1.2–v1.3 为 `ready` 70 / `blocked` 16）——静态契约声明**：
   - 每条 `pass_when` 都含「且不在 blocked/inconclusive 状态」，§6.1 亦明写「按 availability 计 blocked」。
   - 因此，**v1.3.2 现行 11 条 `availability: blocked`（按 `meta.blocked_summary` 实算分组：`test-interface-missing` 4 条、`oracle-coverage-gap` 4 条、`devkit-phase2` 3 条；历史 v1.3 为 16 条：`repo-not-mounted` 7、`test-interface-missing` 8、`devkit-not-wired` 1）在正式计划修订把 YAML `availability` 改为 `ready` 之前，用例 `status` 一律保持 `blocked`**（填 YAML 的 `blocked_reason` 与 `reopen_condition`）。
   - 若在 QA 已挂载兄弟仓、工具已部分交付，为收集解锁证据手动运行了某条 `blocked` 的 `runner` 且退出码为 0，**只允许把该事实记入非状态附注字段 `reopen_evidence`**（执行命令、退出码、产物 sha256、观测时间、满足的 `reopen_condition` 子项），作为后续申请计划修订解锁的依据；**严禁据此把 `status` 写成 `pass`，严禁据此宣称 `blocked` 覆盖已达成**。`known_defect` 本身不改变 `availability`：例如 `TE-J2-04` 与 v1.3.1 新解锁的 `TE-J4-03` 均为 `availability: ready` + `ci: diagnostic` + `known_defect`，因此按正常 `ready` 流程执行并按实测裁决（未修前 `status=fail`、附 `known_defect`、不计入 gate）；仍处 `blocked` 的用例在解锁前无论手动跑出什么结果都只记 `reopen_evidence`。
2. **历史轮次结果（如 2026-12-18 A1/A2）——只代表当时快照**：
   - A1（`core@abd43ab`）为 10 pass / 0 fail / 1 blocked（`TE-X1-02`）；A2 为 7 pass / 0 fail / 7 blocked。这些数字属于历史证据，**不得沿用到新轮次**。
   - A2 的 7 条 `blocked` 理由部分已过时（当时早于 devkit PR #7 与 core PR #73 落地/生效）：
     - 「fixture-loader / persona-token 未交付」已不适用于 `origin/main`：devkit `origin/main`（`d573003`）已有 `cmd/fixture-loader`、`cmd/db-observer`、`cmd/persona-token`，§10 已标为 delivered；`TE-J2-04`、`TE-J6-03` 等 runner 已在脚本内调用它们。当前真实前置是**活栈 `JWT_SECRET` 与 runner 注入的 `JWT_SECRET` 一致、夹具可 apply/cleanup、DSN 过 `isolateddb`**。
     - 「`e2e-runner` 尚无 `--expect-commit`」已过时：devkit `origin/main` 的 `cmd/e2e-runner` 已有 `-expect-commit`（`cmd/e2e-runner/main.go` L43）。但 `-plan` 与 `-case` **仍不存在**（详见 §14.6），`TE-X3-04` 的 `availability: blocked`（YAML `blocked_reason` 前缀为 `devkit-phase2`，历史称 `devkit-not-wired`）与 §12.2 第 3 条重开条件不变。
3. **当前轮次结果 `status`（§9.4 五值 `pass`/`fail`/`blocked`/`skipped`/`inconclusive`）——唯一计入本轮结论的状态列**：
   - 报告与 `manifest.json` 中，每条 `status` 只能取这五个字符串之一；`execution_form`、`layer`、`env`、`ci`、`yaml_availability`、`reopen_evidence` 等一律放在独立字段，**禁止拼成第六种状态字符串**（如 `pass-diagnostic`）。
   - 执行者只产出原始证据（命令、真实退出码、`stdout.log`、`go test -json` 流、HTTP 响应体、SQL 查询结果、`docker inspect` 留档等）；**独立 verifier** 依 `oracle` + `pass_when`/`fail_when`/`inconclusive_when` + 本节裁决规则判读并写 `summary.json` 与 `sha256.txt`，执行者不得自签 `pass`（§5、§7）。

### 14.6 `e2e-runner` 源码核对口径（防误用目标入口）

以下结论逐行核对自 devkit `origin/main`（`d573003`）的 `cmd/e2e-runner/main.go` 与 `runner.go`：

- **实际 CLI 旗标只有 12 个**（`main.go` L40–L51）：`-base-url`（默认 `http://localhost:8085`）、`-require-stack`（默认 `E2E_REQUIRE_STACK=1`）、`-force-skip`、`-expect-commit`（默认 `E2E_EXPECT_COMMIT`）、`-expect-image-digest`、`-expect-image-revision`、`-token`、`-health-path`（默认 `/healthz`）、`-auth-probe-path`（默认 `/api/strategies`）、`-test-cmd`（必填，须输出 `go test -json` 事件流）、`-workdir`、`-json`。
  - **没有 `-plan`，也没有 `-case`**；`parseConfig` 走 `fs.Parse(args)` 后不读位置参数，**也不解析 `v3-e2e.yaml` 的 `oracle` 字段**。因此 §11「目标入口 `cmd/e2e-runner --plan ... --case ...`」目前**不可执行**，§2.4 中「尚无 `--expect-commit`」已过时（目标入口描述留待后续计划修订统一更新，本节先给出事实纠偏）。
- **退出码与真实分支**（`ExitPass=0`、`ExitFail=1`、`ExitInconclusive=2`）：
  - 参数解析失败返回 `ExitFail`（=**1**，fail-closed），**不是 2**；`ExitInconclusive`（=2）仅用于 `OutcomeInconclusive`。
  - `-require-stack=1` 时：缺 `-expect-commit`（或环境 `BASE_SHA`）→ `fail`（1）；`/healthz` 不可达或 `commit` 为 `unknown`/不匹配 → `fail`（1）；`force-skip` 与 `require-stack` 同开 → `fail`（1，reason `config`）。
  - **镜像字段陷阱**：若设了 `-expect-image-digest`（或 `E2E_EXPECT_IMAGE_DIGEST`）/ `-expect-image-revision`，runner 会要求 **HTTP `/healthz` JSON 自报** `image_digest`/`image_revision`，缺失即 `fail`（1）。而 core `/healthz` **没有这两个字段**（§2.9、§11 已核实）——因此**用 `e2e-runner` 检查 core 活栈时严禁设置这两个变量**，镜像身份改由 `docker inspect <容器>` 的 `.Image` 与 image `.Id`/RepoDigests 落盘留档。
  - `-auth-probe-path` 默认 `/api/strategies`：跑 `:8085`（analysis-service）等其他服务时必须显式换成该服务**真实存在且未带 token 返回 401/403、带 service token 返回 2xx** 的受保护端点，并先手动 `curl` 验证两端状态码，再传 `-token`。
  - 测试判读：测试命令退出码非 0 或 `fail>0` → `fail`（1）；`run` 执行数为 0（零用例或全 skip）→ `fail`（1）；存在 `skip`（但有非零执行）时，`-require-stack=1` → `fail`（1），否则 → `inconclusive`（2）。不带 `-require-stack` 时栈不可达判 `inconclusive`（2）。
- **QA 推荐执行方式**：
  1. **正式用例计数以直接运行 YAML 各条 `runner` 脚本为准**（`bash` 执行、记录 `PIPESTATUS`/真实退出码、`go test -json` 事件流落盘），避免 `e2e-runner` 把「部分测试 skip」映射成退出码 1 后与 YAML 的 `skipped`/`fail` 语义产生二次映射歧义；
  2. `e2e-runner` 用于 **G0 / preroll 活栈版本与存活预检**（参数 `-require-stack -expect-commit=<BUILD_COMMIT> -token=<service token 文件内读取> -base-url=... -auth-probe-path=<已核实端点> -test-cmd='<最小 smoke go test -json 命令>'`，不设 image digest/revision），其输出作为 `preroll` 证据单独计时与存档，不计入 §6 用例执行窗口。

### 14.7 前置变量、工作区布局与运行时状态裁决顺序

**`WORKSPACE` 与兄弟仓挂载（86 条 runner 全部引用 `${WORKSPACE:?}`）**：

- `WORKSPACE` 必须指向一个同级父目录，使 `${WORKSPACE}/tellurion` **恰好是本论被测的 core checkout**（`WORKSPACE=/path/to/ws`，`cd $WORKSPACE/tellurion` 后执行各条 `runner`）；这样 runner 中的相对路径 `../tellurion-*`（如 `TE-X6-03` 检查 `../tellurion-ui/src`、`../tellurion-agent/pkg`）与 `${WORKSPACE}/tellurion-<repo>` 同时成立。
- YAML `meta.mounted_repos` / `unmounted_repos` 是制定计划时 Windows 沙箱的挂载快照，**不是 QA 挂载白名单**：例如 `TE-X5-01`（`ready`）需要 `${WORKSPACE}` 下有 `contracts` 与 `kit`，而它们在 `meta.unmounted_repos` 中。因此 **QA 的 `${WORKSPACE}` 下应挂载/检出 runner 所需全部兄弟仓**（`tellurion`、`tellurion-devkit`、`tellurion-contracts`、`tellurion-kit`、`tellurion-ui`、`tellurion-agent`，以及跨仓测试实际需要的 `tellurion-strategy` / `tellurion-contracts` / `tellurion-orchestration` / `tellurion-agent` 等（以各条 `preconditions` 与 runner 中 `cd` 的目录为准）。
- runner 的 `${VAR:?}` **硬必填环境变量**（未设置即 bash 立即非零退出、在业务断言前失败；具体用例清单由 `v3-e2e.yaml` 实时检索生成并随轮次前置核验表留档，重点包括 `BUILD_COMMIT`、`FIXTURE_DATABASE_DSN`、`DB_OBSERVER_DSN`、`E2E_USER_TOKEN`、`JWT_SECRET`、`TEST_DATABASE_DSN`、`E2E_SERVICE_TOKEN`、`FP_RUN_DAY_BODY`、`E2E_FULL_AUTH_URL`、`E2E_VIEWER_TOKEN`、`FIXTURE_WFA_REQUEST`）：
  - `JWT_SECRET` 必须与池 A 活栈 core 的 `JWT_SECRET` **逐字节相同**（供 `persona-token` 签发 trader/reviewer 等角色 token）；token 落临时目录后权限 0600，用后清理。
  - `FIXTURE_DATABASE_DSN` / `DB_OBSERVER_DSN` 指向 `tellurion_e2e_<runid>` 业务库（host 用 `127.0.0.1:15432`），**必须过 `isolateddb` 白名单**。
  - `TEST_DATABASE_DSN`（`TE-J8-02`）按 Go 测试自身的隔离库要求指向 `tellurion_test_*` 临时库，**不得指向业务库或宿主 `5432`**。
  - `E2E_FULL_AUTH_URL` / `E2E_VIEWER_TOKEN`（`TE-X1-02`）指向第二态鉴权栈；`FP_RUN_DAY_BODY`（`TE-J11-06`）当前属 `blocked` 前置之一，未交付时不编造请求体。


`${VAR:?}` 硬必填变量 → 用例精确映射（`WORKSPACE` 全部 86 条必填，其余如下，由脚本从 `runner` 实算）：

| 变量 | 条数 | 用例 ID |
|---|---|---|
| `BUILD_COMMIT` | 2 | `TE-J1-01`, `TE-X5-03` |
| `DB_OBSERVER_DSN` | 2 | `TE-J2-01`, `TE-J7-05` |
| `E2E_FULL_AUTH_URL` | 1 | `TE-X1-02` |
| `E2E_SERVICE_TOKEN` | 1 | `TE-J11-06` |
| `E2E_USER_TOKEN` | 4 | `TE-J2-01`, `TE-J4-03`, `TE-J5-02`, `TE-J5-06` |
| `E2E_VIEWER_TOKEN` | 1 | `TE-X1-02` |
| `FIXTURE_DATABASE_DSN` | 3 | `TE-J2-01`, `TE-J6-03`, `TE-J7-05` |
| `FIXTURE_WFA_REQUEST` | 1 | `TE-J5-06` |
| `FP_RUN_DAY_BODY` | 1 | `TE-J11-06` |
| `JWT_SECRET` | 3 | `TE-J2-04`, `TE-J6-03`, `TE-J7-05` |
| `TEST_DATABASE_DSN` | 2 | `TE-J1-03`, `TE-J8-02` |

**运行时状态裁决顺序（仅用于 `availability: ready` 且入口闸已通过的用例；与 `pass_when/fail_when/inconclusive_when` 不冲突）**：

为什么需要显式顺序：当 `${VAR:?}` 未设置、DSN 被 `isolateddb` 拒绝、目标端口连接拒绝时，bash runner 同样以**非零退出码**结束，字面上同时命中 `fail_when`（「runner 非零退出码」）与 `inconclusive_when`（「前置不满足……环境不可达」）。YAML 已给出优先级范例：`TE-X5-01` 的专属 `inconclusive_when` 明写「contracts/kit 未 checkout → 记 inconclusive，不得折成 pass」，覆盖了它自身 `python3 ... --offline` 的非零退出。据此统一按以下顺序裁决（**向严取值，举证责任在 `inconclusive`**）：

1. **`blocked`**：仅 `availability: blocked`（§14.5 第 1 条），未执行或手动执行但未解锁；结论恒为 `blocked`。
2. **`inconclusive`**：满足以下全部条件——(a) 已有**落盘的前置失败证据**证明失败发生在业务断言执行之前（bash `${VAR:?}` `required` 报错行、`isolateddb` 拒绝日志、目标端口 `connection refused`、兄弟仓路径不存在检查 `missing path` 输出、`CORE-E2E-DBNAME-01` 库名冲突说明、`TE-X5-01` 的 contracts/kit 缺失证据等）；且 (b) **没有任何业务断言被执行并失败的证据**；且 (c) 不属于「零用例」或「白皮书 draft 以外的 oracle 矛盾」。必须填 `reason` 与 `owner`。
3. **`fail`**（满足其一即判，且**优先级高于 `inconclusive`** 当 (a) 不成立时）：
   - **有任何业务断言失败证据**（例如 `TE-J2-04` 的 `curl` 已打到活栈并返回 HTTP `200` 而 runner `test "$code" = "400"` 失败；或 `go test -json` 中出现目标测试 `Action:"fail"`；或响应字段/状态码与 `oracle` 不符）→ 一律 `fail`。**特别警示**：部分 runner 用 `go test -json ... | tee ...` 后未校验 `${PIPESTATUS[0]}` 而只统计 `"Action":"run"` 数（实测 `TE-J1-03` 即是：后两行 `go test` 管道退出码被 `tee` 吞掉，只要 `run` 计数 `n > 0` 脚本就会成功退出）——因此 verifier **绝不能只看 runner 退出码 0**，必须检查落盘的 `*-test.json` / `storage-test.json` / `paperday-test.json` 事件流中目标测试有 `Action:"pass"` 且无 `Action:"fail"`（哪怕同时伴随其他环境告警，也不许用 `inconclusive` 掩盖已发生的真实失败）；
   - **零用例执行**：`go test -json` 中目标测试 `Action:"run"` 事件数为 0（测试名不存在/`-run` 未匹配到）→ `fail`（§9.1「零用例判 fail」）；
   - runner 非零退出但不满足第 2 条严格前置举证（即**默认非零退出 = `fail`**）。
4. **`skipped`**：`go test -json` 中目标测试 `Action:"run"` 事件数 > 0，但 `pass+fail=0`（测试被 `t.Skip` 跳过、进程退出码为 0）→ 按 §9.1 记 `skipped`（单独计数，写明 skip 原因与重开条件；若该条 `oracle`/`pass_when` 明确要求 skip 即不成立，则按该 oracle 判 `fail`）。**严禁因 `go test` 退出码 0 就把 skip 写成 `pass`**。
5. **`pass`**：仅当 `availability: ready`、runner 退出码为 0、`oracle` 全部断言经 verifier 复核成立、证据三件套齐全且 sha256 校验一致、无 skip/零用例、且不满足任何 `inconclusive` 条件。`ci=diagnostic` 的用例（如 `TE-J8-01`）若符合上述条件可得 `pass`，但只计入 `ci=diagnostic` 分项，**不混入 `ci=gate` 门禁通过计数**。
6. **关于 `TE-J2-04` 与 `TE-J4-03`（v1.3.1 解锁）的 `ci=diagnostic` + `known_defect`（专门消歧）**：`ci=diagnostic` 的含义是「**不作 CI gate 阻断项**」，**不是**「失败改记非 fail」或「可签 pass」。`TE-J2-04` 与 `TE-J4-03` runner 均断言 `http_code == "400"`；缺陷未修返回 `200` 时按第 3 条判 **`fail`**，附注 `known_defect` 与归属（core API owner，`CORE-API-UNKNOWN-FIELD-01`），因 `ci=diagnostic` 不计入 CI gate 阻断，但如实计入五态 `fail` 计数；缺陷修复后由正式计划修订把 `ci` 改为 `gate` 并移除 `known_defect`。
7. **入口闸优先于一切用例状态（§8）**：若 §8 入口条件未满足（G0/F 未全绿、`v3.yaml` sha256 不符、`/healthz.commit != BUILD_COMMIT`、容器非 healthy 等），**整轮 E2E 不启动**，不产出假装执行过的 86 条 `manifest.json`；轮次报告只记录 G0/入口失败详情与「本轮未启动用例数」，绝不把未运行条目标为任何非阻断通过态。此外，P0 中 78 条 `negative_control.status=gap` 在出口报告必须单列「P0 负控未完成 N 条」（§9.2、§12.2.8），8 条 `bound`（`TE-J1-01, TE-J1-03, TE-J3-03, TE-J4-02, TE-X2-01, TE-X5-01, TE-X6-02, TE-X6-03`）须在**独立 `git worktree`**（严禁在共享 checkout）完成「改坏→红→逐路径还原并 `git hash-object` 核对→绿」，还原纪律遵守 core `AGENTS.md` §8.5；`TE-J1-03` 的负控已随 v1.3 参数化（`E2E_DB_NAME`/`E2E_PG_CONTAINER` 可指向独立临时库），须在独立临时库/独立 `git worktree` 上完成「改坏→红→还原→绿」并留存证据，不得污染业务库或伪造负控证据。

### 14.8 QA 执行安全与脱敏清单

- **token / secret 处理**：SSH 远端执行时 token 只在远端 shell 内从 0600 权限文件读取（`TOKEN=$(cat ...)`），**关闭 `set -x`**，不把 token 字面量拼进 SSH 命令行，不写进 `stdout.log`、`summary.txt`、`manifest.json` 或 Git；落盘的 curl 证据仅保留状态码与脱敏响应体。QA 上历史遗留的 `~/qa-gov/*.jwt` 等文件**不读取、不复制进证据**。所有 YAML/配置/命令行 URL 入档前剔除内嵌凭证（`user:pass@`）。
- **集群与数据库红线复核**：禁止把 kubeconfig、`jwt_secret`、ArgoCD 密码/token 或 tfstate 读进会话或写进证据；禁止 `kubectl get secret -o yaml`；写集群只走 `qa-ops` 白名单动词或 `homelab-terraform`/`k8s-gitops` PR；池 A 负控/恢复演练只操作池 A 专属 PG 容器与 `tellurion_e2e_<runid>`/`tellurion_restore_*` 临时库（`TE-J8-01` 自建自删 `RDB`，清理时核对库名前缀不误删业务库）。
- **资源限流**：QA 宿主 8 vCPU / 15 GiB 内存（与 K3s 同机共存），池 A 起栈与 `go test` 限制并发（避免未限流 `-p` 打满 CPU/内存影响 `qa` 命名空间 `postgres-0` 与观测栈），UI 类运行沿用 `--workers=1`。

### 14.9 v1.3 修订记录（2026-12-31，`CORE-E2E-DBNAME-01` + `TE-X5-03` oracle 等价化）

- 元数据：`v3-e2e.yaml` `meta.version` 1.2.0 → 1.3.0、`meta.date` 2026-12-19 → 2026-12-31；86 条 ID / `phase` / `layer` / `env` / `priority` / `ci` / `availability` 与 `v3.yaml`（sha256 `6a20dbd7…`）零改动；无业务代码改动。
- `TE-J1-03`：`preconditions`/`steps` 写明参数化 env；`runner` 与 `negative_control.apply` 去掉硬编码 `tellurion-next-pg-1`/`tellurion`，改为 `E2E_DB_NAME`（默认 `tellurion_e2e_isolated`，须匹配 `isolateddb` 白名单）、`E2E_PG_CONTAINER`（默认 `tellurion-next-pg-1`）、`E2E_COMPOSE_PROJECT`（默认 `tellurion-next`）、`E2E_SERVICE_CONTAINER`（默认 `${E2E_COMPOSE_PROJECT}-analysis-service-1`），运行前断言非空、容器存在且库名与 analysis-service 容器 `DATABASE_DATABASE` 一致；补 `TEST_DATABASE_DSN` 前置（须指向 `tellurion_test_*` 临时库，缺则前置失败而非 skip）；`-run` 正则修正为 `^(TestPlanMigrations.*|TestNewestMigrationIsLast)$`。`oracle` 一字未改。
- `TE-J8-01`：`preconditions`/`runner` 同样参数化并前置校验；`negative_control` 仍为 `gap`（本轮不改状态）。
- `TE-X5-03`：`oracle` 第 3 子句由不可观测的 `run_provenance.engine_version` 改为可观测等价判据（见下表）；`runner` 增加同源 ldflags 探针步骤；`TestModuleVersionReadsBuildInfo`、`/healthz.commit == BUILD_COMMIT`、`docker inspect` 镜像 id 留档均保留。
- `deploy/compose/isolated-test.override.yml`：`POSTGRES_DB`、PG healthcheck、八个有库服务的 DSN/`DATABASE_DATABASE` 改为 `${E2E_DB_NAME:-tellurion}`（不设变量时行为不变）。

**oracle 逐句对照（参数化/等价化前后）**：

| 用例 | 修订前 oracle | 修订后 oracle | 判定 |
|---|---|---|---|
| `TE-J1-03` | 夹具退出码 0；count=159（按语句计，非 91）；重启后 max(applied_at) 不变；TestPaperDayDBMigrationReplayZero 与迁移计划用例通过；执行数>0 | 逐字不变 | 数值/逻辑语义零变化（只改 runner/前置/负控参数化） |
| `TE-J8-01` | 备份/还原退出码 0；关键表（run.backtest_results / quant.run_provenance / core_schema_migrations）行数与聚合哈希一致；无宿主库连接；临时库清理 | 逐字不变 | 数值/逻辑语义零变化（只改 runner/前置参数化） |
| `TE-X5-03` | 退出码 0；/healthz.commit 等于构建传入值；模块版本从 build info 读取不写死；run_provenance.engine_version 与构建身份一致 | 退出码 0；/healthz.commit 等于构建传入值；模块版本从 build info 读取不写死；与镜像同源 ldflags（-X tellurion/pkg/backtest.versionOverride=$BUILD_COMMIT）构建的 tools/ci/versionstamp 探针 EngineVersionStamp() 等于 BUILD_COMMIT 且 source=versionOverride | 第 3 子句改为可观测等价判据：当前 `k3_after` 下日频 go 引擎被 `validateRunAuthority` 拒绝、event_kernel 只写 `quant.reference_runs`，`quant.run_provenance` 恒 0 行（见 `meta.current_facts` 2026-12-18 隔离栈实测），原句不可观测；新判据与镜像共享同一 `backtest.EngineVersionStamp()` 派生逻辑与 ldflags 注入（`Dockerfile.service` 同时注入 `main.Commit` 与 `tellurion/pkg/backtest.versionOverride`），非放宽 |

- 备注：`TE-J1-03` runner 保留 `set -euo pipefail`，`go test ... | tee` 管道失败会使脚本非零退出；verifier 仍按 §14.7 检查 `*-test.json` 事件流（目标测试 `Action:"pass"`、无 `fail`/`skip`、零用例判 fail），不只看 runner 退出码。

**v1.3 QA 复跑实测（2026-12-31，池 A 业务库 `tellurion_e2e_38a7ed8b`，`BUILD_COMMIT=d5c33a0b…`，证据 `~/qa-e2e-poolA/evidence/inconclusive-fix-20261231T101403Z`）**：

- `TE-J1-03`：**pass** —— runner 退出码 0，`migration_count=159`、`max_applied_unchanged=2026-12-30 18:40:24.431603+00` 重启前后一致，storage 7 条 + paperday 1 条测试全 pass 无 skip/fail，`run_actions=8`。
- `TE-J1-03` bound 负控：**pass** —— 在独立临时库 `tellurion_e2e_neg_j103`（从业务库克隆 schema + 迁移账本）上逐字执行 `negative_control.apply`（插入 999999）后 count=160 → runner 退出码 1（停在 count 断言，未触发 restart）→ 删除该行还原 count=159 → runner 退出码 0（8 测试全 pass）；临时容器 `tellurion-neg-analysis-service` 携带 `DATABASE_DATABASE=<tmp>` 以满足 runner 服务库一致性前置；业务库账本全程未变（count=159、`max(applied_at)` 未变）；临时库与临时容器事后已删除。该变异对象是数据库行而非代码，故未使用 git worktree（`isolated_worktree` 在数据面按隔离临时库执行）。
- `TE-X5-03`：**pass** —— `versionstamp.txt` 为 `engine_version=d5c33a0b47a181c3eea2491f850790fcf9724a20` + `source=versionOverride`，`/healthz.commit == BUILD_COMMIT`，`TestModuleVersionReadsBuildInfo` pass 无 skip/fail，镜像 ID 以 `docker inspect` 留档并与活容器一致（`/healthz` 无 image_digest/image_revision，不作对拍声明）。
- 运行影响披露：`analysis-service` 重启两次（正控一次 + 负控还原后绿路径一次）；`TestPaperDayDBMigrationReplayZero` 按设计 drop/create `tellurion_paperday_test`（账本 159 行重建，`max(applied_at)` 更新为 `2026-12-31 10:14:42.94441+00`）。


### 14.10 v1.3.1 修订记录（2026-12-31 UTC，Round B 准入清理）

**性质与边界**：PATCH 修订，承接 `CORE-E2E-QA-EXEC-01` Round A（QA 池 A）结果与主任选定的「路线 A：先准入清理，确认后再跑 Round B」。本版**不改任何业务 Go 代码**，PR 内只改 `docs/test-plans/v3-e2e.yaml`、`docs/test-plans/v3-e2e.md`、`docs/TASKS.md`、`docs/archive/tasks-archive-2026-12.md` 四个文件。86 条用例的 `oracle`、`pass_when`、`fail_when`、`inconclusive_when`、`negative_control` 以及 `id`/`phase`/`priority`/`layer`/`env`/`ci` 相对 `origin/main` **逐字节未变**（已用脚本对 `yaml.safe_load` 后的结构与原文逐字段断言相等）；`v3.yaml` 未动（`meta.pinned_plan_sha256` 保持 `6a20dbd7…`）；所有保留或新增 runner 的 `${VAR:?}` 硬必填变量集合与 `origin/main` **逐条一致**（脚本断言）。附带修正 §14.7 中 v1.3 参数化后漏更的 `${VAR:?}` 映射表一行：`TEST_DATABASE_DSN` 实际引用为 **2 条**（`TE-J1-03`、`TE-J8-02`），原表误写 `1 | TE-J8-02`。

**实测环境快照（QA 池 A，`/home/ruoxi/qa-e2e-poolA`，2026-12-31 16:2x–16:5x UTC 实读）**：`ws/` 下 13 仓全部挂载且 `git status --porcelain` 为 0（实测中一次临时 `reports/` 目录清理误删 `tellurion-analytics` tracked 报告文件，当场全部从 HEAD 逐路径还原并复验 `dirty=0`，其余目录未受影响）。HEAD 实读：core `d5c33a0`（contracts pin `v0.34.0`）、contracts `ecfdc56`（`v0.34.0`）、strategy `4529dfe`（自带 contracts pin `v0.32.0`，如实记录不改写其 `go.mod`）、orchestration `9d673ec`（自带 pin `v0.33.0`）、agent `4aea546`（自带 pin `v0.33.0`）、analytics `1409f34`（自带 pin `v0.32.0`）、kit `c67d75b`（`v0.9.1`）、devkit `d573003`。13 个后端容器在跑：core `analysis-service :8085`、analytics `:8087`（`/healthz`=200）、paperday `:8092`（200）等；PG 容器 `tellurion-next-pg-1`，业务库 `tellurion_e2e_38a7ed8b`（宿主映射 `127.0.0.1:15432`）。宿主 `PATH` 无 `go` 二进制，本轮 `go test` 均在 Docker `golang:1.26.12` 环境执行；devkit 的 `cmd/e2e-runner` 有 `-expect-commit` 但 `-plan` 与 `-case` 仍不存在，UI route inventory、`FIXTURE_WFA_REQUEST`、`FP_RUN_DAY_BODY` 在 devkit 代码检索中未交付。`meta.mounted_repos` / `meta.unmounted_repos` 保留计划编制期基线声明不改，跨环境执行以各条 `preconditions` 为准。

#### A. 准入清理收口事项

**1. `TE-J8-01` 池 A 补跑正式 PASS，`CORE-E2E-DBNAME-01` 闭环归档**

- `TE-J1-03` 正控与负控此前已在池 A pass（`evidence/inconclusive-fix-20261231T101403Z`）；本轮补跑最后一项 `TE-J8-01`：v1.3 runner 原样、`E2E_DB_NAME=tellurion_e2e_38a7ed8b`、`E2E_PG_CONTAINER=tellurion-next-pg-1`，`run_id=admission-clean-20261231T160628Z-j8a`，**exit=0，耗时 11s**。
- 证据目录 `QA:/home/ruoxi/qa-e2e-poolA/evidence/admission-clean-20261231T160628Z/TE-J8-01-official`：三张核对表行数与聚合哈希一致（`artifacts/table-*.txt`）、`backup.sql` sha256 `4f1a76d8e38f805ff8d187c87ddba90a10b55f597abe5fd386db84f3f06db356`、临时恢复库残留 0、git dirty=0。
- `TE-J8-01` 的 `negative_control` 按 v1.3 单 `⑤-3` 约定保留 `gap` 未改 `bound`；`TASKS.md` 活卷移除 `CORE-E2E-DBNAME-01`、留归档指针，原文与收口记录搬入 `docs/archive/tasks-archive-2026-12.md#task-CORE-E2E-DBNAME-01`。

**2. `TE-J6-03`（`phase: round-b` / `ci: gate` / `availability: ready` 均不变）测试侧 runner 修订**

- **根因（纯测试侧，非 core 实现缺陷）**：① 原 runner 未落实 `preconditions` 声明的 `participation_cap=0.005` 风控参数前置；② 行情日期锚点写死，跨时段后不在有效窗口；③ 固定 `client_order_id` 触发幂等回放。
- **runner 改动（判据零改动）**：日期平移到 CST 15:00 前最近已收盘工作日；`client_order_id` 改为 `v3e2e_j603_` + sha256(`RUN_ID`) 前 12 位；用 `JWT_SECRET` 签发 admin token PUT `risk.liquidity.participation_cap=0.005` 前置；`cleanup()` 以 `source:"rollback"` 恢复原 `effective_value` 并写 `$E/risk-param-restored.txt`，保留原非零退出码与 `trap` 清理。`${VAR:?}` 集合不变。
- **池 A 复验**：`admission-v2-20261231T161055Z/TE-J6-03-v2-run1`、`run2`、`run3` 连续三次 **exit=0**，均 HTTP 201、`branch=201_board_lot_328700`、`clipped_quantity=328718`、`submitted_quantity=328700`，精确命中 `floor(0.005 × 65,743,697) = 328718`，三次生成不同裁决/委托号（非幂等回放），行情 cleanup 后 count=0。
- **审计表如实披露**：`quant.risk_param_changes` 为 append-only 且 API 拒绝回写 0，rollback 后 `participation_cap` 的 `effective_value` 已恢复为 `0.1`，但 `stored_value` 从 `null` 变为 `0.1`（审计新增行保留，不删审计）。Round B 的 `round-b` gate 判定等正式轮次按本版 runner 原样运行验收。

**3. `TE-J2-01`（`phase: round-a` / `ci: gate` / `availability: ready` 均不变）runner 补漏 + 409 根因实证 + 新立单 `CORE-REFRUN-INPUT-DRIFT-01`**

- **runner 修订（仅补严、零放宽）**：原 runner 调 `/provenance` 和 `/report` 漏带 `Authorization: Bearer $E2E_USER_TOKEN`（Round A 报 401 的直接原因），现补齐两个请求头；同时 oracle 已写「`binding.status` 为 `bound` 时 `definition_hash`/`protocol_hash`/`universe_ref`/`label_ref` 至少一项为 `bound`」，原 runner 只断言了 `unbound` 分支，现补上 `if b['status']=='bound'` 分支断言。其余断言、DSN 校验与 `trap cleanup EXIT` 生命周期原样保留。
- **时间线与一锤定音证据**：
  - **09:26:03 UTC（Round A）**：POST `/api/backtest` 实际已 200 写入 `quant.reference_runs` 行 `run_id=e9e939193db969e4fd94bb6c95116a24d4636cfcc942d7646bee0dd778ff2d97`（`definition_hash=f9a2116c…`、`total_return=0.008278861780000268`、38 笔交易、`fill_timing=same_close`），随后因 runner 漏 token 在 `provenance` 处失败；
  - **16:06 UTC（补 token 原 runner 重跑，`admission-clean-20261231T160628Z/TE-J2-01-runnerfix`）**：POST 返回 **HTTP 409** `reference run e9e93919... already recorded with a different execution identity or metrics`（`pkg/storage/reference_runs.go` E-V31-3 冲突闸：`ON CONFLICT (run_id) DO UPDATE ... WHERE metrics_json = EXCLUDED.metrics_json AND identity_json = EXCLUDED.identity_json` 不满足即 fail-closed）。当前重算 `total_return` 为 `0.008266861660000286`（差 `0.000012`），且 `run_id` 同为 `e9e93919…` 直接撞冲突闸；
  - **16:18 UTC（指定声明 `definition_hash` 的新坐标连跑两次完全相同请求，`evidence/admission-j201-dh-20261231T161819Z`）**：`J201-dh-A-run1-sameDH` 与 `J201-dh-A-run2-sameDH` 在补 token 下**均 exit=0**，`run_id` 同为 `06a13375e7695b294a7cb04d270c72575001b3ab0593346bbea2b4541d69d821`（与 `e9e93919…` 不同仅因声明 `definition_hash` 改变了 `binding` 参与 `run_id` 派生），两次 `total_return` 完全相同（均 `0.008266861660000286`），`provenance` 按预期 404、`report` 对拍与库表校验全部通过。这证明：**① 补 token + 补 `bound` 断言后的 runner 断言链完整有效；② 当前环境同输入重算结果是确定的（不是引擎随机非确定）**；
  - **根因定位**：对比 09:26 行（`e9e93919…`）与 16:18 行（`06a13375…`）的 `identity_json`：**`identities` 五身份全部相同（含 `dataset_snapshot_hash=79828bda52b73b21f8b92b21442115ee3fcfe0d11add8b0eb1a97bde2e82287a`）**，`params_hash`（`f8e00041…`）与 `definition_hash` 也相同，但 `metrics_json.total_return` 相差 `0.000012`。说明**存在未纳入五身份 / `dataset_snapshot_hash` / `run_id` 的输入或环境漂移**（09:26 至 16:18 之间多轮 fixture apply/cleanup 对共享业务库 `market.stocks` / `trading_calendar` / `market.ohlcv_daily_qfq` 做了覆盖或按场景键清理，改变了未完整进入快照身份的基线输入）。E-V31-3 冲突闸拒绝同 `run_id` 落不同 metrics 属**按设计正确拦截**，缺陷在于参考身份未钉死所有实际影响计算结果的输入。
- **处置与对 Round B 的直接影响**：新立 `CORE-REFRUN-INPUT-DRIFT-01`（P1，owner core）跟踪根因。`TE-J2-01` 保持 `ready` / `ci: gate` 并使用补 token 后的 runner（不按 oracle 未授权改判据，也不靠手删参考行或改 `definition_hash` 绕坐标）。**如实预警**：在当前池 A 业务库保留 09:26 行 `e9e93919…` 且未修复根因的情况下，重跑 `TE-J2-01` 将确定性撞 409，按 §14.7 判 **`fail (gate)`**（`round-a` 的 P0 gate 用例）。是否在启动 3.5–4h Round B 前先闭环此缺陷（或重置到未写入该参考行的干净隔离业务库），**列入提请主任在 Round B 确认时裁决的事项**。

**4. `TE-J2-04` 台账核查与 `CORE-API-UNKNOWN-FIELD-01` 新立单**

- 核查 `TASKS.md`：`TE-J2-04` 的 `known_defect`（core API 顶层未知字段返回 200）此前仅在 `CORE-E2E-QA-EXEC-01` 正文被顺带提及，**没有独立缺陷单**。本轮新立 `CORE-API-UNKNOWN-FIELD-01`（P1，owner core），同时关联 `TE-J2-04` 与 `TE-J4-03`。
- 附带记录两条供 core 修复时对齐的事实（oracle 不改）：① `TE-J4-03` 原 runner 池 A 实测 `POST /api/expression/validate` 返回 **HTTP 200**（`known_defect` 证实），响应体 `valid=false` 的直接错误文本是 `root.right: unknown operator "ma"`——因为测试表达式里的 `ma` 本身不在可用算子清单（清单含 `ts_ewma` 等）中，且 `unknown_field` 被静默忽略；runner 的 `jq` 断言用 `test("unknown_field")`（下划线）匹配，修复字段过滤后若返回 `unknown_field`（下划线）错误文本可满足该断言；② `walkforward` 的 `DisallowUnknownFields` 返回的错误文本是标准库空格格式 `unknown field "..."`（见 `TE-J5-02` 说明），修复时须区分两处的断言文本差异（如需对齐 runner 侧字符串，走独立测试修订，不在本版偷改未解锁用例）。

#### B. 16 条 `availability: blocked` 重开条件实测核对

**统一裁决三标准（同一轮同一口径，无双重标准）**：

- **C1（真实前置已具备）**：仓挂载、工具/工厂、栈端口等前置实测成立；若 `blocked_reason`/`reopen_condition` 写的是已不成立的理由（如「仓未挂载」「persona 未交付」），即使保留 blocked 也同步改为实测真实原因（保持用例诚实）。
- **C2（runner 自足证明 oracle 子句）**：`pass_when` 均要求「runner 退出码 0 且 oracle 全部子句成立」。若 oracle 要求的**仓内已有测试**被 runner 漏跑（如 conformance 对拍），允许通过正式计划修订补全 runner 执行链（不改 oracle、不改被测仓代码）后按实测裁决；若仓内**缺少**对应断言（oracle 子句无测试承载）或 oracle 要求**真栈对照读数**而 runner 只跑包内单测（尤其带 skip），则不以包级绿冒充，保留 `blocked`。
- **C3（不冒充）**：`known_defect` 保留并如实写预期 `fail (diagnostic)`；`TE-X3-04` 按 §14.5 明令保留 `blocked`；纯进程内测试绿不冒充 HTTP 或真栈闭环，覆盖边界写进 `preconditions`。

**B.1 解锁 5 条（`blocked` → `ready`，全部在 `phase: round-b`）**

| 用例 | ci | runner | 池 A 一手实测结果与证据目录（`QA:/home/ruoxi/qa-e2e-poolA/evidence/` 下） | 解锁理由与预期结果 / 口径边界 |
|---|---|---|---|---|
| `TE-J4-03` | `diagnostic` | 原样未改 | `blocked-recheck-20261231T162102Z/TE-J4-03`：注入 `E2E_USER_TOKEN` 后 HTTP **200**，runner 按 `test "$code" = "400"` 以 exit=1 退出（响应 `valid=false`、错误为 `unknown operator "ma"`，`unknown_field` 被忽略） | C1：`persona-token` 已交付、栈 `:8085` 在线，原「接口/persona 未交付」前置已具备；C3：保留 `known_defect` 与 `ci: diagnostic`，解锁后进入执行面，在 `CORE-API-UNKNOWN-FIELD-01` 修复前预期 **`fail (diagnostic)`**，不进 gate。`preconditions` 已写明此预期。 |
| `TE-J7-03` | `diagnostic` | 原样未改 | `blocked-recheck-20261231T162102Z/TE-J7-03`：contracts `./promotion/... ./lifecycle/...` 实测 `exit=0`、`run` 事件 **161**、`skip` **0** | C1：contracts `ecfdc56`（`v0.34.0`）已挂载，原 `repo-not-mounted` 不再成立；C2：原 runner 已覆盖 oracle 要求的晋级阶梯形状与生命周期状态机纯形状子句（contracts `./promotion/... ./lifecycle/...` 实测 161 run、0 skip、exit=0），`inconclusive_when` 残留 `repo-not-mounted` 文案按下方统一说明处理。 |
| `TE-J7-04` | `diagnostic` | 原样未改 | `blocked-recheck-20261231T162102Z/TE-J7-04`：strategy `./internal/lifecycle/` 精确 `-run` 4 个测试（`TestAppendDerivesCurrentFromLatest` 等），`exit=0`、`run` 事件 **13**（含子测试）、`skip` **0** | C1：strategy `4529dfe`（自带 contracts pin `v0.32.0`）与 contracts 已挂载，原 `repo-not-mounted` 不再成立；C2：4 个点名测试覆盖账本 append 派生当前态、重复 ID/越界迁移拒绝等 oracle 子句，实测全 pass 0 skip。 |
| `TE-J11-02` | **`gate`** | 原样未改 | `blocked-recheck-20261231T162102Z/TE-J11-02`：orchestration `go test -json -run '^Test' ./internal/promotion/... -count=1`，`exit=0`、顶层测试 `run=19`、`pass=19`、`skip=0`（19 个测试函数全 pass，含 `TestAgentCannotApprove`、`TestChallengedRequiresDistinctReviewers`、`TestChampionCandidateRejectsApproverSameAsReviewer`） | C1：orchestration `9d673ec` 已挂载，身份语义由服务层测试内构造，`preconditions` 原声明「不宣称 HTTP」。C2/C3：**oracle 原文**为「退出码 0；同人重复/agent 身份不计数；两位不同人类 reviewer 后才成立；执行数>0」，未含「HTTP」二字（「HTTP」出现在旧 `reopen_condition` 描述中），上述 19 个服务层测试覆盖 oracle 全部子句。故解锁为本轮**唯一新增 `ready` gate**。**请主任在合并前特别把关**：若主任要求 `TE-J11-02` 必须有 HTTP two-reviewer 断言才准入 gate，可在合并前要求本条退回 `blocked`（则 gate ready 为 59、blocked 为 7，总 ready 74 / blocked 12，本 PR 说明随之微调）。 |
| `TE-X5-02` | `diagnostic` | **扩展**（原 contracts 段原样保留，追加三侧 conformance 断言） | 原 runner 在 `162102Z/TE-X5-02` 实测 `exit=0`、`run` 事件 **146**、`skip` 0；完整新 runner 原样在 `blocked-x502-final-20261231T162607Z` 实测 **`exit_code=0`**（`162537Z` 为中间一次失败运行，不作为通过证据，已通过运行以 `162607Z` 为准） | C1：contracts `ecfdc56`（`v0.34.0`）、core `d5c33a0`（pin `v0.34.0`）、agent `4aea546`（自带 pin `v0.33.0`）三仓均已挂载、工作树干净；C2：原 runner 只跑 `./canonical/... ./lifecycle/...`，漏了 oracle 明写的「conformance 双侧 PASS 且执行数>0、无 `[skip]`」；扩展 runner 保留原段不动并补跑 contracts `./conformance/...`、core `./pkg/conformance/...`、agent `./internal/conformance/...`，断言各自 exit=0、`run>0`、`skip=0`，实测三侧 `run` 事件分别 **75 / 8 / 5**、`skip` 均 **0**。属「补全已有测试链」，oracle 一字未改。 |

**解锁用例 `inconclusive_when` 残留「repo 未挂载（`blocked repo-not-mounted`）」文案统一说明**：按「oracle 与 `inconclusive_when` 零改动」纪律，上述解锁条的 `inconclusive_when` 原文保留。统一裁决解释为：这些用例 `availability` 已为 `ready`，**严禁再以「YAML 是 repo-not-mounted blocked」为由不执行或判 `blocked`**；但若在另一套 `WORKSPACE` 下执行时对应兄弟仓**确实未挂载/缺失**（如 `${WORKSPACE}/tellurion-contracts` 不存在），仍按该 `inconclusive_when` 的前置不满足语义与 §14.7 举证规则判 `inconclusive`（附缺失路径证据），不得判 `pass` 或因未挂载折成 `fail`。若后续需清理文案本身，走下一版文本修订。

**B.2 保留 `blocked` 11 条（逐条一手实测依据与修订说明）**

其中 **6 条**保持原 YAML 字段不动（`TE-J5-04`、`TE-J5-06`、`TE-J11-05`、`TE-J11-06`、`TE-X3-04`、`TE-X4-03`），另外 **5 条**（`TE-J5-02`、`TE-J12-03`、`TE-J12-04`、`TE-X5-04`、`TE-J6-06`）因原 `blocked_reason` 写「persona 未交付」或「repo 未挂载」与池 A 实测不符，**只更新 `blocked_reason`/`reopen_condition`/`preconditions` 为真实原因（并归入真实分组），`availability` 保持 `blocked`，`runner` 与全部判据字段一字未动**。`meta.blocked_summary` 按各条 `blocked_reason` 冒号前前缀自动分组并与 `blocked_count=11` 对齐。

| 用例 | phase / ci | `blocked_summary` 分组（`blocked_reason` 前缀） | 保留原因（池 A 实测一手数据）与 `reopen_condition` 摘要 |
|---|---|---|---|
| `TE-J5-02` | round-b / `gate` | `test-interface-missing`（文案已修正） | `persona` 已交付可签发 token。原 runner 向 `/api/walkforward` 发送含非法字段 `windows`（过时 schema）与 `unknown_field` 的请求，`bindStrictWalkForwardJSON`（`DisallowUnknownFields`）已正确拒绝返回 HTTP **400** 且 0 落库，但报的是第一个未知字段 `json: unknown field "windows"`（空格分隔），而 runner `jq` 断言 `test("unknown_field")`（下划线）匹配不到 → HTTP 400 却 runner exit=1；此外 oracle 的「合法请求 200」子句与独立核对「0 后台任务/落库行」未被 runner 完整覆盖。重开：走计划修订改 runner 的未知字段断言匹配 `unknown field`（或单独只注入 `unknown_field`）、补合法请求 200 与库表前后行数差=0 断言，池 A 实证后解锁（不改 oracle）。 |
| `TE-J5-06` | round-b / `gate` | `test-interface-missing`（原文未动） | `FIXTURE_WFA_REQUEST` 场景变量未交付（devkit 代码零命中）+ UI `e2e-runner` 接线未交付。原样保留。 |
| `TE-J11-05` | round-b / `gate` | `test-interface-missing`（原文未动） | UI route inventory 与场景 fixture loader 未交付，不能用非 UI 测试冒充页面 `missing_evidence` 断言。原样保留。 |
| `TE-J11-06` | full / `diagnostic` | `test-interface-missing`（原文未动） | runner 硬必填 `${FP_RUN_DAY_BODY:?}`（forward paper run-day 请求体夹具），devkit 中未交付该 fixture 生成器，按纪律不编造请求体。原样保留。 |
| `TE-J5-04` | round-a / `gate` | `devkit-phase2`（原文未动） | 需 devkit 二期 UI route inventory 与 `e2e-runner`（`-plan` / `-case` 尚不存在）执行 Playwright 断言；UI `ready` 保持 0。原样保留。 |
| `TE-X3-04` | round-a / `diagnostic` | `devkit-phase2`（原文未动） | 按 §14.5 / L376 明令保留 `blocked` 不变（历史 `devkit-not-wired` 口径），不因 `-expect-commit` 已存在擅自改判。原样保留。 |
| `TE-X4-03` | round-a / `gate` | `devkit-phase2`（原文未动） | 同 `TE-J5-04`：devkit 二期 UI route inventory 与 `e2e-runner` 未交付。原样保留。 |
| `TE-J12-03` | full / `diagnostic` | `oracle-coverage-gap`（文案已修正） | 两仓已挂载。① 原 runner 只跑 contracts 3 个 `Transition` 形状测试（实测 `41` 个 run 事件含子测试、0 skip、exit=0），未跑 oracle 账本层子句（历史可读、重复 ID 拒、当前态派生、append-only）对应的 strategy `internal/lifecycle` 测试；② oracle「必填 `rollback`」与契约 `transition.go` L56 `RollbackTo`「空 = 没有回退意图」（golden `rollback_to` 为空串合法）存在字面歧义，不擅自改释 oracle。已实测补跑 strategy `./internal/lifecycle/` 整包（含 3 个 PG append-only 测试，临时 `tellurion_test_j1203_*` 隔离库设 `STRATEGY_TEST_DSN`，用后 drop 残留 0）：**13 个顶层测试全 PASS、0 skip、exit=0**（证据 `admission-j1203-j606-20261231T164952Z/TE-J12-03-ext`）。重开：在正式计划修订 PR 中扩展 runner 纳入该包（带临时库 `trap` drop）并由 owner 确认 `rollback` 语义对齐后解锁。 |
| `TE-J12-04` | full / `diagnostic` | `oracle-coverage-gap`（文案已修正） | `tellurion-analytics` 已挂载（`1409f34`），但原 runner 实际跑的是 `cd tellurion-analytics && go test -json -run '^Test' ./... -count=1`（实测 `exit=0`、`run` 事件 **651** 含子测试、**14 个顶层测试 skip**、637 个顶层 pass、0 fail）。而 `oracle` 要求「**真栈同窗口同成本对照的 TCA/实际vs预期读数可复核**；未挂载不得宣称通过」，`preconditions` 明写「起 `:8087` 服务…按 V3A-11 真栈判据复跑；**不得用进程内绿冒充真栈**」。runner 不打 `:8087` 也不做 TCA 对照读数，且 14 个 skip 未解释，故保留 `blocked`。重开：正式修订扩展 runner 对 `:8087` 真栈发起同窗口同成本请求并与独立重算 TCA 对照（同时处理 skip），实证后解锁。 |
| `TE-X5-04` | round-b / `diagnostic` | `oracle-coverage-gap`（文案已修正） | strategy `4529dfe` 已挂载，原 runner 跑 `./internal/definition/...` 实测 13 个测试函数、29 run（含子测试）、0 skip、exit=0。逐一阅读 `definition_test.go` 核实：现有对 `UniverseRef`/`LabelRef`/`CostModelRef` 的 mutate 全部是**缺字段拒绝断言**（`ErrDefinitionRefMissing`），而 hash 改变断言只测了 `RiskPolicyRef`（nil→有值），**没有** oracle 要求的「换合法股票池/标签/成本 ref 后 definition hash 改变；任一组成变化必换 hash」断言。被测仓缺该测试，按纪律不向被测仓临时写测试伪造覆盖，保留 `blocked`。重开：strategy 仓独立 PR 补测试后，计划修订纳入 runner。 |
| `TE-J6-06` | full / `gate` | `oracle-coverage-gap`（文案已修正） | `oracle` 要求「analytics 归因与 core 账本/成交明细同源可复核」。原 runner 与 `TE-J12-04` 除 `E` 子目录名外逐字节相同（跑 analytics `./...`），池 A 对该 runner 原样实测证据见 `blocked-recheck-20261231T162102Z/TE-J12-04`（`exit=0`、651 run、14 顶层 skip、0 fail；本轮为 `J6-06` 单独取证的补充尝试中清理临时目录时误删 analytics tracked `reports/` 文件已当场全部恢复，故不冒称另有 `J6-06` 独立成功归档目录）。包内测试绿未执行「analytics 归因 vs core 账本/成交明细」同源对拍，保留 `blocked`。重开：正式修订 runner 增加两侧独立取数同源核对断言（如需新增 `${VAR:?}` 同步更新映射表）并在池 A 实证。 |

#### C. v1.3.1 计数实算表（脚本 `yaml.safe_load` 核对）

| 维度 | `origin/main`（v1.3） | v1.3.1 | 说明 |
|---|---|---|---|
| 总数 | 86（ready 70 / blocked 16） | **86（ready 75 / blocked 11）** | 解锁 5 条均在 `round-b` |
| `phase: round-a` | ready 22 / blocked 3（25） | **ready 22 / blocked 3（25）** | 未变 |
| `phase: round-b` | ready 41 / blocked 9（50） | **ready 46 / blocked 4（50）** | 解锁 `J4-03, J7-03, J7-04, J11-02, X5-02` |
| `phase: full` | ready 7 / blocked 4（11） | **ready 7 / blocked 4（11）** | 未变 |
| `ci: gate`（总 66） | ready 59 / blocked 7 | **ready 60 / blocked 6** | 唯一 gate 变动为 `TE-J11-02` |
| `ci: diagnostic`（总 20） | ready 11 / blocked 9 | **ready 15 / blocked 5** | 解锁 4 条 diagnostic |
| `blocked_summary` | `repo-not-mounted` 7 / `test-interface-missing` 8 / `devkit-not-wired` 1 | `test-interface-missing` 4 / `oracle-coverage-gap` 4 / `devkit-phase2` 3 | 键名与各条 `blocked_reason` 冒号前前缀严格一致 |
| `negative_control` | `bound` 8 / `gap` 78 | `bound` 8 / `gap` 78 | 零改动 |

**Round B 可执行性结论（提请主任决策）**：本版 PR 合并后，Round B `phase: round-b` 范围内 `ready` 为 **46** 条（gate 与 diagnostic 明细以 YAML `ci` 过滤为准）、`blocked` 4 条。但 **Round B 之前的回归与 Round A 收尾中，`TE-J2-01`（`round-a` gate）在池 A 当前业务库确定性预期 409 `fail`**；且新解锁的 `TE-J4-03`（Round B diagnostic）预期 `fail (diagnostic)` 属已知设计内预期。是否合并本 PR、以及是否在启动 Round B 前先修复 `CORE-REFRUN-INPUT-DRIFT-01`（或经授权在干净隔离业务库重跑），均留待主任裁决，本 PR 不合并即不触发 Round B。

### 14.11 v1.3.2 正式计划修订（Round B runner 锚点与路径 P1 修订单）

**修订定位与冻结纪律**（2027-01-01）：

- **为什么升版本而不原地改 v1.3.1**：Round B 正式测试（证据目录 `~/qa-e2e-poolA/evidence/round-b-20261231T200410Z`）以 v1.3.1 YAML（sha256 `437a87e90c2626a301ebc2c615bf1ee084573a885389985f307d7641213a3d56`）为封盘基线。按 `CORE-E2E-RB-ANCHOR-01` ④ 与 `CORE-E2E-RB-UI-PATH-01` ④ 约束，不篡改封盘原件冒充原判据通过，也不改 §14.10 历史记录，而是通过正式计划修订升 `meta.version` 为 `1.3.2` 交付新计划；v1.3.1 原 runner 的 sha 仅作为历史记录保留在下文对照表中。
- **pin 与契约关系**：`meta.pinned_plan_sha256` 钉的是上游冻结契约 `v3.yaml`（sha256 `6a20dbd72694ad88ee3a1f01efe78aaf32d24c69ddf5fde724be93bb733d5471`），不是 `v3-e2e.yaml` 自身哈希，故保持原值不动；`v3.yaml` 本身零改动；`meta.date`、`meta.plan_id`、`meta.blocked_summary`、`meta.negative_control_gaps`（`bound` 8 / `gap` 78）与全部 `meta` 分布字段除 `version` 外零改动。
- **准入、oracle 与执行字段不变**：`availability` 仍为 `ready` 75 / `blocked` 11（Round B 仍 `ready` 46 / `blocked` 4，`phase_distribution` 不变）；86 条的 `id`、`oracle`、`pass_when`、`fail_when`、`inconclusive_when`、`ci`、`layer`、`phase`、`journey`、`priority`、`env`、`steps`、`preconditions`、`goal` 全量逐值相等；`availability`/`blocked_reason`/`reopen_condition` 零改动。
- **§14.4 `execution_form` 不变**：按互斥优先级规则对 v1.3.2 实算，`ui-playwright` 0/4、`db-admin` 1/0、`script-static` 3/0、`go-test-http` 2/0、`http-flow` 6/2、`go-test` 63/5（ready/blocked）与 §14.4 表逐格一致（`TE-X6-01`/`TE-J11-04`/`TE-X4-02` 仍为 `go-test`，`TE-X6-03` 仍为 `script-static`）。
- **验证方式（不改官方 harness）**：池 A 上 `$QA/run/` 的 `rb_executor.py` / `run_preflight` 与 `run_round_b_official_20261231T200410Z.sh` 把 v1.3.1 sha `437a87e9…` 硬编码为 G0 前置；本修订预合并与合并后验收均**直接 import 官方 `rb_executor` / `rb_verifier` / `rb_negctl` 函数**（`execute_case`、`run_verifier_reruns`、`judge_case`、`run_one_negctl`），对加载自 v1.3.2 YAML 的用例对象（含其正式 `runner` 文本）执行正控、verifier 独立复跑、四态裁决与绑定负控五阶段。`$QA/run/` 下任何 `.py` 与 `rb_expected_hashes.json` **一字节未改**，也不伪造 G0 preflight 结果。

#### 14.11.A `CORE-E2E-RB-ANCHOR-01`：`TE-X6-01` / `TE-J11-04` / `TE-X4-02` runner 锚点与包范围修正

**逐条旧缺陷与新 runner 对照**：

| 用例 | v1.3.1 旧 runner 缺陷（Round B 实测） | v1.3.2 修订内容 | 旧 runner sha256（前 16） → 新 runner sha256 |
|---|---|---|---|
| `TE-X6-01` | `-run '^(EventKernelRegisteredButNotAuthoritative)$'` 漏 `Test` 前缀与 `V3M1/V3M3/V3M4` 段，精确匹配 **0** 个测试，`rc=1` 仅来自 `test "$n" -gt 0` 守门；判 `inconclusive`（`runner_anchor_regex_matched_zero_tests`） | 改为显式三名交替精确正则 `^(TestV3M1EventKernelRegisteredButNotAuthoritative\|TestV3M3EventKernelRegisteredButNotAuthoritative\|TestV3M4EventKernelRegisteredButNotAuthoritative)$`；执行前 `go test -list` 预核命中集合与预期 3 名逐一相等（不符 `exit=3`）；`python3` 解析 JSON 事件断言 `rc==0`、顶层 run/pass 恰为这 3 名、无 fail、无 skip（含子测试 skip） | `1d1d79c4edaf3f4c` → `357a5264f8bfa1f7`（全值 `357a5264f8bfa1f7b8c6cb12ca6d04f755810a5ae6602b423b3e3db9acbd7035`） |
| `TE-J11-04` | `-run '^(TestBundle\|TestEvidenceBundle)$'` 把两个前缀锚成字面完整名 `TestBundle` / `TestEvidenceBundle`，精确匹配 **0** 个测试；判 `inconclusive`（`runner_anchor_regex_matched_zero_tests`） | 改为 `steps` 点名的两包范围 + **精确 10 名交替**（比 `^(TestBundle.*\|TestEvidenceBundle.*)$` 更严，0 宽匹配充 `run_top`），子 shell `( cd "${WORKSPACE}/tellurion-orchestration" && ... )` 隔离工作目录；先 `go test -list` 预核两包并集恰为预期 10 名（`internal/evidencebundle` 8 个 + `internal/httpapi` 2 个），再跑 `go test -json ./internal/evidencebundle/... ./internal/httpapi/ -run <10名交替> -count=1 -v`，python 断言 10 名全 pass、无 fail、无 skip、`rc==0` | `2698fbcee75153a6` → `9808548152d5726b`（全值 `9808548152d5726b7dd83cd2628632026a4c47e7db80f85bd5ee372d6fe65117`） |
| `TE-X4-02` | 4 个字面 `-run` 测试名全部塞进 `./pkg/risk/` 单腿，其中 `TestExecution_FreshnessGateUndecidableIsNotPass` 实际在 `tellurion:cmd/analysis/handlers_execution_chain_test.go:44` 不在 `./pkg/risk`，`pass_top` 缺 1 名；判 `inconclusive`（`expected_literal_test_not_all_passed`） | 拆三条子 shell 腿：leg1 `./pkg/risk/` 精确 3 名；leg2 `go test -json ./cmd/analysis -run '^TestExecution_FreshnessGateUndecidableIsNotPass$' -count=1`；leg3 `( cd "${WORKSPACE}/tellurion-orchestration" && go test -json ./internal/monitor/... -count=1 )`（对齐 `steps[1]` 全包不窄化）；三腿 JSON 落 `$E/leg{1,2,3}.jsonl` 并合并 tee 到 `$E/stdout.log`，前置 `-list` 预核 4 个字面名精确存在，python 断言三腿 `rc=0`、4 个字面名全在 `pass_top`、合并 `run_top ⊆ pass_top`（`judge_go_like` 强制不变量）、无 fail 无 skip | `f78484e0593ed0c3` → `1817f25ae85aa31e`（全值 `1817f25ae85aa31e46e4d29d56f143e8c853a2c6f1912ad2b5ebd321501a3b7e`） |

注：为让 `expected_literal_tests(runner)` 与 `judge_go_like` 的字面 `-run` 集合校验（从 runner 文本提取 `-run` 后单/双引号包裹的 `^Test…$` 字面正则，要求提取集合 ⊆ `pass_top`）严格自洽，三条 runner 的测试执行 `-run` 参数全部写成单引号包裹的显式 `Test…` 名交替（字面集合恰为被测测试全集，实测完全落在 `pass_top` 内）；`go test -list "$PAT"` 预核放在其前，因无 `-run` 参数不被 `expected_literal_tests` 正则误收。

**`oracle` / `steps` 覆盖核对（按 `ANCHOR-01` ③.1 / ④ 如实声明，不偷改 `oracle`/`steps` 文本）**：

1. `TE-X6-01`：`steps` 的三个包与 `EventKernelRegisteredButNotAuthoritative` 目标精确对应 3 个真实测试（`-list` 预核与预期集合相等，无多抓无漏抓）。`oracle`「退出码 0」「注册集合与权威状态变化即红」「K3 切换前不得冒充权威」由这 3 个测试断言覆盖（生产变异翻转 `MetricAuthority.Validate` 的 `!a.DualRun` 条件后 3/3 全红实证）；`oracle` 中「三条用例均读真实注册表」属于测试实现方式声明，runner 只能保证运行这三个针对注册表的测试，**不能从 runner 退出码单独证明测试内部未引入替身**（由测试源码审查佐证）。本单不改 `oracle`/`steps`。
2. `TE-J11-04`：`steps` 的 `./internal/evidencebundle/...` 与 `./internal/httpapi` 两包均纳入 runner，且比 `steps` 的宽前缀 `'TestBundle|TestEvidenceBundle'` 收窄为经 `-list` 核实的精确 10 名（当前该两包内匹配 `TestBundle`/`TestEvidenceBundle` 前缀的测试恰好就是这 10 个，不遗漏既有测试）。`oracle`「三态不互借」由 `TestBundleAbsentVsUnavailable` / `TestBundleNonProtocolRunIsUnavailable` 等直接断言覆盖（生产变异把非协议 `unavailable` 折成 `absent` 被抓红）；`oracle`「bundle 只聚合既有 read 端口，不落表、不写 run_evidence」中**「不向 DB `run_evidence` 表写入」属数据库持久层副作用负命题**，10 个单测通过 read 端口桩/内存态验证了聚合逻辑，但 runner 未对数据库表做前后行数快照，该子句仅部分由测试覆盖，超出部分留待 `CORE-E2E-RB-ORACLE-COV-01` 评审，本单不虚称已完全覆盖、不改 `oracle`/`steps`。
3. `TE-X4-02`：`steps[0]` 原文 `-run '...|TestExecution_FreshnessGateUndecidableIsNotPass'` 写在 `./pkg/risk/` 上存在**测试名与包路径错位**（第 4 个测试名在 `cmd/analysis`，不在 `pkg/risk`，故 `steps[0]` 原样执行永远跑不到该测试）；本单按 ③.3 以独立 `./cmd/analysis` 腿覆盖该真实测试，`steps` 文本一字不改并在此登记错位。`oracle`「未适用/未配置/读不到均保留 not_evaluated 或 unavailable 并写原因，任何情况下不等于 pass」由 leg1 三测试与 leg2 测试覆盖（leg2 变异 `GateStatusNotEvaluated`→`GateStatusPass` 被抓红）；`oracle` 末句「缺一维 coverage 不得 complete」在本 runner 所选 17 个测试中**无直接以 `complete` 不可达为断言的具名测试**（leg3 `TestReportRecordsUnavailableCoverageAsIs` 验证按原样记录 unavailable coverage，是部分相关而非完全等价证明），该超出子句如实登记为覆盖缺口、归 `CORE-E2E-RB-ORACLE-COV-01` 评审，不在本单偷改 `oracle`。

**池 A 隔离预合并验收结果（官方函数直调，正式 v1.3.2 文本）**：

- 证据根目录：池 A `~/qa-e2e-poolA/evidence/w1-v132-premerge-20261231T214419Z/`（`verdicts/`、`<cid>/`、`verifier-rerun/<cid>/`、`mutations/`）。预合并基于池 A `ws/tellurion` HEAD `f95bfd0462761f8d5031958b19b57ac4d1d9803a`、`orchestration` HEAD `9d673ecf10ec731ce4c9883beb04572da87e4fe0`、`ui` HEAD `3ad46b58b8f0f40937b0869df519c77ce6eda8ef`、`agent` HEAD `4aea5466c9fe42a298e8d5916001b22096e00bb9`，池 A 业务库 `tellurion_e2e_38a7ed8b`（已核对 `pool_env` 的 `DB` 与该值一致、`CORE_SHA` 与 `ws/tellurion` HEAD `f95bfd04…` 一致；`CORE-E2E-RB-ANCHOR-01` 三条均为 `env: hermetic`）。
- 官方 `execute_case` + `run_verifier_reruns` + `judge_case`（官方 run_id `ra-w1-pre-20261231T214423Z`，四个 `<cid>/meta.executor.json` 的 `run_id` 实测均为此值；运行窗口 UTC `2026-12-31T21:44:23Z`～`21:45:38Z`，`DONE_RC=0`，证据目录内 `plan/v3-e2e.yaml` sha256 为 `699c6c8da5b6cd371c817b370273d441dcb8903c535f780a5d4f1909165bf30e`）：

| 用例 | official / verifier `status` | `consistency` | `gate_pass` | `runner_exit_code`（official / vrf） | 顶层 run / pass / fail / skip | `forbidden_clean` | 官方卫生 issue |
|---|---|---|---|---|---|---|---|
| `TE-X6-01` | `pass` / `pass` | `match` | `true` | `0` / `0` | run_top=3, pass_top=3, fail=0, skip=0 | `true` | `[]`（含 verifier 侧 `[]`） |
| `TE-J11-04` | `pass` / `pass` | `match` | `true` | `0` / `0` | run_top=10, pass_top=10, fail=0, skip=0 | `true` | `[]`（含 verifier 侧 `[]`） |
| `TE-X4-02` | `pass` / `pass` | `match` | `true` | `0` / `0` | 字面 4 名全在 `pass_top`；合并 run_top=17, pass_top=17, fail=0, skip_top/sub_skip=0 | `true` | `[]`（含 verifier 侧 `[]`） |

  - `TE-X4-02` 逐腿明细（official 与 verifier 两轮完全一致，`summary.txt` 均为 `exit=0`、`leg_exits=0,0,0`）：leg1 `./pkg/risk` 3 run / 3 pass；leg2 `./cmd/analysis` `TestExecution_FreshnessGateUndecidableIsNotPass` 1 run / 1 pass；leg3 `internal/monitor/...` 13 run / 13 pass（13 个顶层测试全 pass 0 skip），合并 `run_top` 17 = `pass_top` 17，满足 `run_top ⊆ pass_top` 与 4 字面名全 pass。
  - `TE-X6-03` 同批在预合并中亦通过（`pass`、`gate_pass=true`、`consistency=match`），其证据见 §14.11.B。
  - 三条 `negative_control.status` 保持 `gap` 未改，因此官方 `judge_case` 的 `negative_control.verdict` 为 `not_applicable_gap_in_yaml`（设计内字段，不冒充 bound pass）；按 ⑤.3 以独立 git worktree 生产变异完成真实破坏验证。
- **⑤.1 `-list` 预核**：runner 内嵌 `go test -list` 与外部预核一致——`TE-X6-01` 精确列出 3 个 `TestV3M{1,3,4}EventKernelRegisteredButNotAuthoritative`；`TE-J11-04` 两包精确列出预期 10 个；`TE-X4-02` 精确列出 4 个字面名（`pkg/risk` 3 个 + `cmd/analysis` 1 个）。
- **⑤.3 独立 worktree 生产变异「改坏→变红→显式还原→复绿」**（各自在池 A 证据目录 `mutations/<cid>/` 下建隔离 worktree，`tellurion` 挂 `f95bfd04…`、`tellurion-orchestration` 挂 `9d673ec…`，其余 11 仓 symlink，**共享 `ws/` 13 仓零写入**；runner 原文一字不改、`WORKSPACE` 指向隔离工作区）：

| 用例 | 生产文件与真实行为变异（patch 存 `production_mutation.patch`） | 变异后 runner `exit` 与 `fail_top` | 还原与复绿证据 |
|---|---|---|---|
| `TE-X6-01` | `tellurion:pkg/backtest/metric_authority.go`（patch hunk `@@ -91,7 +91,7 @@`） 把非权威引擎单跑拒绝条件 `!phase.IsAuthoritative(a.Engine) && !a.DualRun` 改为 `&& a.DualRun`（未获权威在 dual_run 标记下被放行） | `exit=1`；`fail_top` 3 个全中：`TestV3M1EventKernelRegisteredButNotAuthoritative`、`TestV3M3EventKernelRegisteredButNotAuthoritative`、`TestV3M4EventKernelRegisteredButNotAuthoritative` | `git checkout -- pkg/backtest/metric_authority.go`（显式单文件）后 `hash-object` == `HEAD:<path>` 且 sha256 与改前逐字节一致；复跑 `exit=0`、3/3 pass 0 fail；两 worktree `porcelain` 全空；终检 `final_ws_hygiene` `leftover_worktrees=[]`、`worktree_list_unchanged=true` |
| `TE-X4-02` | `tellurion:pkg/risk/order_chain.go:731`（新鲜度 `quote` 无 `AsOf` 分支，patch hunk `@@ -728,7 +728,7 @@`）把 `return gateResult{status: GateStatusNotEvaluated, reason: freshnessUndecidableReason(quote)}` 改为 `GateStatusPass`（不可判洗成 pass） | `exit=1`；`fail_top` 命中 `TestExecution_FreshnessGateUndecidableIsNotPass` | `git checkout -- pkg/risk/order_chain.go` 后 `hash-object` == `HEAD:<path>`、sha256 复原一致；复跑 `exit=0`、leg1 3 + leg2 1 + leg3 13 全 pass；`porcelain` 全空；终检 `final_ws_hygiene` `leftover_worktrees=[]`、`worktree_list_unchanged=true` |
| `TE-J11-04` | `tellurion-orchestration:internal/evidencebundle/bundle.go` 非协议 run 分支（patch hunk `@@ -163,7 +163,7 @@` 的 `Status` 字段）把 `Status: evidence.StatusUnavailable` 改为 `Status: evidence.StatusAbsent`（把 `unavailable` 折成 `absent`） | `exit=1`；`fail_top` 命中 `TestBundleNonProtocolRunIsUnavailable`（该变异共使 2 个顶层测试变红：`TestBundleNonProtocolRunIsUnavailable`, `TestEvidenceBundleEndpoint`） | `git checkout -- internal/evidencebundle/bundle.go` 后 `hash-object` == `HEAD:<path>`、sha256 复原一致；复跑 `exit=0`、精确 10/10 pass；`porcelain` 全空；终检 `final_ws_hygiene` `leftover_worktrees=[]`、`worktree_list_unchanged=true` |

  - **原始 `summary.json` 顶层 `checks_pass=false` 的脚本笔误披露（原文件一字未改）**：预合并验证脚本把 `ws_tracked_dirty_after` 判空写成 `in (None, [], "")`，而官方 `meta.executor.json` 该字段为 dict（13 仓全干净时为 `{}`），导致 `stages.official_four_cases_pass` 与顶层 `checks_pass` 聚合为 `false`。全部官方 `judge_case` 裁决与卫生断言本身均通过；原始 `summary.json` 保留未改（sha256 `65737a4511edc46b9aae983ccfe2880b8fdbee00e111890427c4269e933329b8`），另在同目录写 `summary_reeval.json` 复核远端四个 `meta.executor.json` 原始回执：`migrations_after` 全为 `count=159, max_applied_at=2026-12-30 18:40:24.431603+00`、`ws_tracked_dirty_after` 全为 `{}`、`forbidden_clean` 全 `true`、四条 `runner_exit_code` 全 `0`、`verdicts/*.json` 全 `pass` 且 `gate_pass=true`，`verified_all_invariants=true`、`checks_pass_reevaluated=true`。正式合并后复跑脚本将直接按 dict 判空并显式断言。
  - **官方 harness 未改动实测**：池 A `$QA/run/rb_expected_hashes.json` 登记的 `rb_common.py` / `rb_executor.py` / `rb_verifier.py` / `rb_negctl.py` 四文件 sha256 实测 **4/4 一致（0 mismatch）**，`rb_expected_hashes.json` 本身未改；直接 import 官方函数验收，不调用硬编码 v1.3.1 sha 的 `run_preflight`，不伪造 G0。
  - **证据数字回执核对纪律**：本节引用的 40 位 commit SHA、`official_run_id`、文件行号/patch hunk、sha256 均直接读取池 A 磁盘原始产物（`meta.executor.json`、`verdicts/*.json`、`mutation_result.json`、`production_mutation.patch`、`git rev-parse HEAD`）复核后写入，不按短前缀补全。


#### 14.11.B `CORE-E2E-RB-UI-PATH-01`：`TE-X6-03` 路径、绑定负控与 `forbidden_changes` 修订（含 `TE-J11-05` 路径对齐）

**逐字段修订内容**（全部相对 v1.3.1 的变化；v1.3.2 最终 YAML sha256 = `699c6c8da5b6cd371c817b370273d441dcb8903c535f780a5d4f1909165bf30e`）：

| 用例 | 字段 | v1.3.1 旧值缺陷 | v1.3.2 修订后 |
|---|---|---|---|
| `TE-X6-03` | `runner` | 预检 `${WORKSPACE}/tellurion-ui/src` 不存在，`echo missing path` + `exit 2` 在 `grep` 前退出，`grep` 一次未执行，正控与 NC 基线均 `rc=2` | 预检与 `grep` 目标 P4 改为 `$WS/tellurion-ui/web/src`；预检循环与 `mkdir`/`cd` 前置（失败 `missing path: <p>` 到 stderr 并 `exit 2`）；`scanned_paths.txt`（5 行）与 `scanned_files.txt`（`find … -type f` 排除 `node_modules`/`.git` 后排序）落证据目录并全量打印非空清单；文件数 `nfiles<=0` 判 `scan_complete=false` + `exit 2`；显式区分 grep `rc=1`（`no forbidden hits`、`scan_complete=true`、`grep_rc=1`、`hits_count=0`、`exit=0`）、`rc=0`（打印 `hits.txt` 并 `exit 1`）、其他（`grep failed` 原码退出）。新 runner sha256 `9f5f9ef499c70e9829b71fee05cffc92a2e17825fa2c21846b83607f66512522`（旧 `bc16e5e8ba804bca…`） |
| `TE-X6-03` | `forbidden_changes` | `['cmd/analysis/api_index.go', 'pkg/router/', '../tellurion-ui/src/']`，末项不存在致 `forbidden_clean=True` 成平凡真 | `['cmd/analysis/api_index.go', 'pkg/router/', '../tellurion-ui/web/src/']`（三项实测均 `exists=True`） |
| `TE-X6-03` | `negative_control.apply`（其余 NC 字段全未改） | `printf '\n// webmcp\n' >> cmd/analysis/api_index.go` 只注入纯注释，与 `oracle`「文档/注释禁用语境不形成端点即豁免」存在张力 | 采用 ③.3 方案 **(a)**：`printf '\nvar _negativeControlWebMCPRoute = "/api/webmcp"\n' >> cmd/analysis/api_index.go`——注入**非注释真实 Go 包级变量声明**（Go 允许未使用的包级变量；字符串值为路由形态 `"/api/webmcp"`，落在代码而非文档/注释禁用语境），使 grep 稳定命中且不在 oracle 注释豁免内。`summary`、`expected_exit: nonzero`、`status: bound`、`file`、`runner`、`isolated_worktree` 均未改 |
| `TE-J11-05` | `forbidden_changes`（**`runner` 与 `availability: blocked` 均未改**） | `['../tellurion-ui/src/', '../tellurion-ui/e2e/']` 首项 `../tellurion-ui/src/` 不存在 | `['../tellurion-ui/web/src/', '../tellurion-ui/e2e/']`：**保留 `../tellurion-ui/e2e/`**（实测真实存在且就是 Playwright 测试根目录，见下方 Playwright 核查），首项改为真实 UI 源码目录 `../tellurion-ui/web/src/`；不解 promotion fixture 阻塞，`blocked_reason`/`reopen_condition`/`runner` 全零改动 |

**`TE-X6-03` `oracle`/`steps` 覆盖核对（如实声明，不改 `oracle`/`steps` 文本）**：

- `steps` 两条（「扫描 core / agent / ui 源码与路由清单中上述能力的落点」「核对路由清单与 OpenAPI 无相关端点；UI 无对应入口」）与本 runner 五个扫描根对齐：`core cmd` / `core pkg` / `core docs/openapi.yaml` / `ui web/src` / `agent pkg`。UI 侧只扫 `web/src`（真实前端应用源码，含 `router/` 与页面组件）而不扫 `e2e/`（Playwright 测试目录）：测试目录可能合法出现对禁用能力的反向断言或桩字符串，把测试目录混入产品入口扫描会制造误报；但测试目录本身已列入两条用例的 `forbidden_changes` 由执行器做改动守卫。
- `oracle` 字符串与 `summary`/`pass_when` 的判据分工：本单未改 runner 的 7 词禁用正则（`webmcp|web_mcp|multi-agent-vote|multi_agent_vote|options_margin|industry_chain_ui|saas_billing`，注意 `goal` 的「实时行情」在正则中的对应键不在本单新增，保持 v1.3.1 原表达式不放宽也不扩大）。`oracle` 写「若出现同名字符串必须落在文档/注释禁用语境且不形成端点」，而本 runner 对全部 5 个扫描路径中的任何正则命中一律 `exit 1`（runner 内无注释/文档豁免分支）——即当前 runner 是「零容忍零命中」严格超集（更严，不会假绿；若未来源码注释真出现禁用词，会判 fail 而非按豁免放行）。该「runner 严判口径 vs oracle 文字豁免口径」差异如实登记，不在本单偷改 `oracle`；预合并实测当前 1,689 个文件零命中。

**池 A 隔离预合并验收结果（与 §14.11.A 同一证据根、同一官方 `run_id` `ra-w1-pre-20261231T214423Z`）**：

- 证据目录：`/home/ruoxi/qa-e2e-poolA/evidence/w1-v132-premerge-20261231T214419Z/`；预合并测试的计划文件为完整 v1.3.2（`meta.version="1.3.2"`，本目录 `plan/v3-e2e.yaml` sha256 实测 `699c6c8da5b6cd371c817b370273d441dcb8903c535f780a5d4f1909165bf30e`）。
- **正控（官方 `execute_case` + `run_verifier_reruns` + `judge_case`）**：`TE-X6-03` `status=pass`、`oracle_status=pass`、`official_status=pass`、`verifier_rerun_status=pass`、`consistency=match`、`gate_pass=true`、`reason_code=grep_scan_zero_forbidden_hits`；official 与 verifier `runner_exit_code` 均 `0`、两轮 `summary.txt` 均为 `no forbidden hits` / `scan_complete=true` / `grep_rc=1` / `hits_count=0` / `scanned_files_count=1689` / `exit=0`（`scanned_files.txt` 实测 1,689 行、`scanned_paths.txt` 5 个路径全部 `test -e` 通过、`hits.txt` 0 字节、`grep_stderr.txt` 0 字节、stdout 打印完整 5 路径与非空文件清单）；`forbidden_clean=true`、`runner_sha256_match=true`、`hygiene_official_issues=[]` 与 `hygiene_verifier_issues=[]`、`reference_runs` 前后 `62→62` 不变、迁移 `count=159` 且 `max_applied_at=2026-12-30 18:40:24.431603+00` 不变、池 healthy、无容器重启、`ws_tracked_dirty_after={}`。
- **绑定负控五阶段（官方 `NC.run_one_negctl`，隔离 git worktree @ `f95bfd04…`）**：`verdict="pass"`，`baseline_green_ok`/`mutate_ok`/`mutated_red_ok`/`restored_clean_ok`/`post_green_ok` 五项全 `true`：
  - `1-baseline-green`：`runner_exit_code=0`（基线 grep 零命中绿，解决 v1.3.1 基线 `rc=2` 未进绿的缺陷）；
  - `2-mutate`：`apply` 正式文本执行 `apply_exit_code=0`，`modified_tracked=['cmd/analysis/api_index.go']`、无新增 untracked、`git diff` 非空（+2 行）；
  - `3-mutated-red`：`runner_exit_code=1`、`exit_red=true`、`guard_assertion_red=true`、`expected_exit="nonzero"` 满足；stdout 命中行恰 1 行，为非注释代码 `cmd/analysis/api_index.go:237:var _negativeControlWebMCPRoute = "/api/webmcp"`（`s3_noncomment_code_hits` 记录 `code_part` 为非注释代码语句）；
  - `4-restore`：逐文件显式 `git checkout -- cmd/analysis/api_index.go`（`checkout_rc=0`，官方方法说明 `git checkout -- <single explicit rel> per file + git hash-object vs HEAD:<rel>`，无 `reset`/`--all`/`.`），`worktree_hash_object == head_blob == f2be68060beacc0a62627547ea9f7a8cd26b4f2a`（`matches_head=true`、`all_hash_object_matches_head=true`）、`restored_clean=true`、`remaining_porcelain=[]`；
  - `5-post-green`：`runner_exit_code=0`（还原后复绿）。
  - 清理与终态：`worktree_remove_rc=0`、`nc_workspace_removed=true`、`worktree_absent_from_git_worktree_list=true`、`shared_ws_untracked_quarantined=[]`、`shared_ws_13_repos_still_clean=true`；`judge_case` 的 `negative_control` 字段为 `{"status":"bound","executed":true,"verdict":"pass",…}`（NC 独立判读，不改写正控 `status`）。
- **反向预检（③.3/⑤ 第 3 项，证明 `exit 2` 与 `grep rc=1` 严格分离）**：在 scratch 目录副本上测（正式 `case["runner"]` 对象不原地修改，收尾复算 `plan/v3-e2e.yaml` 与归档 `runner.sh` sha 均未变，共享 `ws` 未建报告目录 `leftover_in_shared_ws=false`）：① `WORKSPACE_nonexistent`（指向不存在工作区）→ `exit_code=2`、stderr `missing path: …/nonexistent-workspace-dir/tellurion/cmd`、stdout/stderr 均无 `no forbidden hits`；② 单目标路径不存在（scratch 副本 `P4` 临时指向 `$WS/tellurion-ui/nonexistent_src_dir_w1`）→ `exit_code=2`、stderr `missing path: /home/ruoxi/qa-e2e-poolA/ws/tellurion-ui/nonexistent_src_dir_w1`、无 `no forbidden hits`、共享仓未产生该测试 run_id 报告目录。两项 `pass=true`。
- **`forbidden_changes` 真实存在与前后快照比对（⑤ 第 2 项 / ③ 第 2 项）**：证据在 `<ev_dir>/forbidden-snapshot/{TE-X6-03,TE-J11-05}.json`：
  - `TE-X6-03`：`cmd/analysis/api_index.go`（file，sha256 `7235bb07896aad521828ed86682acb0075c067f3608045cea0467a38edc7337d`）、`pkg/router/`（dir，目录树 sha256 `bdc0e30b47143a77e615f7c986d2621c3130362ff748f1f7b1ce4be3a9264dd9`）、`../tellurion-ui/web/src/`（dir，224 个文件，sha256 `ed22fe1a3f632d362f9a7bba0f673bdb8f5e9b52047490d1dac9baa31c5a978a`）三项均 **`exists=true`**，前后快照完全相等（`before_equals_after=true`），且官方 `meta.executor.json` 的 `forbidden_clean=true`、`official_meta_forbidden_before_web_src` 亦记录 `exists=true` 与同一 sha256。
  - `TE-J11-05`（因 `availability: blocked` 本单不解阻塞、**未跑正控**，故 `forbidden_clean_official_meta=null` 如实记录，不虚称有官方执行回执）：静态守卫核查对修订后两条 `forbidden_changes` 实测 `../tellurion-ui/web/src/`（224 文件，sha256 `ed22fe1a…`）与 `../tellurion-ui/e2e/`（sha256 `a01f4f7c634ccbbc46f8c482df1ca6f282bd17be2e86b866de3e35be19e8fb73`）**均 `exists=true`**，验证窗口前后快照完全一致（`before_equals_after=true`）。
- **`TE-J11-05` 与 `TE-J5-06` Playwright 调用目录核查结论（③ 第 4 项 / ⑤ Playwright 核查项；只记录供解阻单使用，不改这两条 runner）**：
  - 池 A `tellurion-ui` @ `3ad46b58b8f0f40937b0869df519c77ce6eda8ef` 实测布局：仓根**无** `src/`、**无** `package.json`、**无** `playwright.config.*`、无 `node_modules`；Playwright 是自包含子项目 `tellurion-ui/e2e/`（含 `e2e/package.json`、`e2e/playwright.config.ts`、`e2e/playwright.visual.config.ts`），测试文件在 `tellurion-ui/e2e/tests/*.spec.ts`（另有 `e2e/helpers/`、`e2e/fixtures/`）；前端应用源码在 `tellurion-ui/web/src/`（`web/package.json` 的 `test` 脚本是 `vitest run`，与 Playwright 分离）。
  - 两条 runner 的 Playwright 腿都是 `cd "${WORKSPACE:?}/tellurion-ui"` 后直接 `npx playwright test --list --grep …`（`TE-J5-06` 模式 `'walkforward|leakage|WFA'`；`TE-J11-05` 模式 `'promotion|evidence|missing'`），均**未传 `--config`**。因此在 `tellurion-ui` 仓根执行时：(1) Playwright 默认按当前目录查找 `playwright.config.ts` 找不到 `e2e/playwright.config.ts`（也找不到根级 `testDir` 下对应 spec）；(2) 仓根无 `package.json`/本地安装依赖，`npx playwright` 存在拉取远程包或解析不到 `e2e/node_modules` 的风险。**解阻单施工要求（留作后续工单约束，本单不改 runner）**：fixture 解阻时须把 Playwright 腿改为在 `tellurion-ui/e2e` 目录内执行（或显式传 `--config e2e/playwright.config.ts` 并核实其 `testDir`/`webServer`/`baseURL` 可达），跑通 `--list` 匹配数 >0 后再实跑。本单严格按边界不改 `TE-J5-06` 整条用例与 `TE-J11-05` 的 `runner`/`availability`/`blocked_reason`/`reopen_condition`/`negative_control`。

---

*Last updated: 2027-01-01（v1.3.2 §14.11.A/B 收录 `ANCHOR-01` 与 `UI-PATH-01` 计划修订与池 A 预合并证据；两单保持 🔶 待合并后池 A 正式复跑后归档）*

*Last updated: 2026-12-31（v1.3.1：解锁 `TE-J4-03`/`TE-J7-03`/`TE-J7-04`/`TE-J11-02`/`TE-X5-02` 5 条 `blocked`（`ready` 75 / `blocked` 11，`gate` ready 60/blocked 6），修订 `TE-J6-03`/`TE-J2-01`/`TE-X5-02` runner 并修正 5 条保留 blocked 的过时 `blocked_reason`（新增 `oracle-coverage-gap` 分组），全部 `oracle`/`pass_when`/`fail_when`/`inconclusive_when`/`negative_control` 零改动；新立 `CORE-REFRUN-INPUT-DRIFT-01` 与 `CORE-API-UNKNOWN-FIELD-01`；`CORE-E2E-DBNAME-01` 闭环归档；详见 §14.10。上一版：v1.3：`CORE-E2E-DBNAME-01` 参数化 `TE-J1-03`/`TE-J8-01` 与 override 库名注入；`TE-X5-03` oracle 第 3 子句改为可观测等价判据；oracle 数值/逻辑语义零变化；`v3.yaml` 未改。上一版：2026-12-31 追加 §14 QA 环境执行补充口径（v1.2）；2026-12-19 v1.2）*
