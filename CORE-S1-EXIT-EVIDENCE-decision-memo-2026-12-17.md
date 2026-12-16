# CORE-S1-EXIT-EVIDENCE 两处待裁决口径 · 决策备忘

- 日期：2026-12-17
- 性质：只读分析材料（未改代码、未改文档、未 commit；仅新增本备忘文件）
- 读者：主任（拍板人）
- 关联任务：`tellurion:CORE-S1-EXIT-EVIDENCE`（S1 出口整链验收）
- 关联下游：`tellurion-agent:AGENT-S2-HYPOTHESIS-SOURCE`、`tellurion:CORE-V2-P1D-FREEZE-V1`、`tellurion:CORE-V2-P2A-MONITOR-WIRING`

---

## 0. 结论先行（推荐）

1. **口径选 B（签收判据落证据层）**，但附三条硬条件：真栈破坏验证、签收声明、下游误读登记。
2. **透明重试代理选「有条件合法」**；且先取证代理日志：run8 期间重试次数为 0 ⇒ 直接合法；大于 0 ⇒ 必须按条件声明并核对副作用；日志拿不到 ⇒ 不能据此签收。
3. **口径 A 不阻塞 S1**：另立 `AGENT-*` 单，作为「服务层是否应 fail-closed」的产品语义决策单独走，不拿 S1 签收当人质。

> 三条推荐不是「降低标准」：S1 出口仍要求 100/100 + 断凭证腿通过；区别只在「断凭证时由哪一层作出环境失败判定」，以及「宿主传输重试是否必须显式入证」。

---

## 1. 事实汇总

### 1.1 任务定义与验收（core 侧，唯一权威）

`tellurion:docs/TASKS.md:463` 标题即现状：

> `CORE-S1-EXIT-EVIDENCE · S1 出口整链验收：无人干预连续 100 次实验 [P1] ⛔ 未达成（100 轮已由 agent run8 达成；断 LLM key：证据层已修 f9e7f01，服务层仍 completed/admitted；重试口径待裁）`

关键验收条款（同文件 `:469-471`）：

- ③ 要求：先 10 轮预跑；100 轮留 run id / 策略 / 数据集 hash；按「completed / invalid / 环境失败」三类出表，**环境失败单列、不计入成功率**；证据按版本化 / CI artifact 口径留存。
- ④ 约束：不用 mock 冒充 LLM 或数据；**不把失败轮静默重试到成功**；不改 S1 出口定义；不借本条顺手改探索算法。
- ⑤ 验收：100 次连续运行完成并附三类结果表；成功率与失败原因可复核；**至少一条破坏验证（如断掉 LLM key ⇒ 明确环境失败，而非假 `completed`）**。

现行卡点（同文件 `:474-477`）：

1. **服务层终态口径未裁**：断 LLM key 时证据层已落 `failure_class=environment_failed`，服务层仍写 `completed` / `admission=passed`；以哪一层作为 ⑤ 的判据未裁。
2. **透明重试代理是否合法未裁**：100/100 依赖 QA 宿主侧传输层重试代理（对连接拒绝 / 502 / 503 / 504 自动重试），与本条 ④「不把失败轮静默重试到成功」是否相容待裁。

台账对两层的精确描述见 `tellurion:docs/TASKS.md:545-552`：

> ① agent 证据层已修（PR #23 / merge `f9e7f01`）；② 服务层仍未过（`ai-service` 的 run 终态仍写 `completed` / `admission=passed`）。**S1 出口的签收判据若落在服务层（run 终态 / admission）仍未通过；只有把判据落在证据层才成立。**

### 1.2 两侧现状（一句话）

| 侧 | 现状 | 证据坐标 |
|---|---|---|
| core（任务 owner） | 任务仍 ⛔；认可 100/100 已取得，但破坏验证腿与重试口径未裁 | `tellurion:docs/TASKS.md:463-477`、`:534-552` |
| agent 服务层 | 断 LLM 凭证时 run 终态仍 `completed`、`admitted=true`；这是 agent「模型挂了按规则继续」的设计 | 代码：`tellurion-agent:cmd/ai/handlers_explore.go:1033-1046`；台账：`tellurion:docs/TASKS.md:549` |
| agent 证据层 | 断凭证轮次会在**证据驱动**层改判 `terminal_state=failed` + `failure_class=environment_failed`；已落代码与单测 | `tellurion-agent:tools/s1evidence/live.go:275-281`、`:439-502`；`tellurion-agent:docs/s1-evidence-pipeline.md:91-99`、`:143-149` |
| agent 证据轮 | 100/100 completed、admission passed、failure 0、not_executed 0、`not_s1_exit_evidence=false` | `tellurion-agent:reports/s1/1a/live-2026-12-16/evidence-100-tpe/manifest.json:1-39`；`report.md:9-16` |

### 1.3 证据文件与报告位置（带行号）

| 文件 | 关键内容 | 行 |
|---|---|---|
| `tellurion-agent:reports/s1/1a/live-2026-12-16/evidence-100-tpe/manifest.json` | 100 轮、tpe、seed 20261215、max_tries 2、数据集 sha256、counts 100/100/0/0、`not_s1_exit_evidence=false` | `:1-39` |
| `.../evidence-100-tpe/evidence.jsonl` | 100 行，逐轮 `completed/passed/none`、`attempts=2`、`synthetic=false`、100 个互异 run_id | 实测统计（本次只读复算） |
| `.../evidence-100-tpe/report.md` | 表 A 100 行成功；表 B / 表 C 为空；首句写「仍需人工签收」 | `:9-16`、`:121-131` |
| `.../evidence-100-tpe/run.log` | `status=evidence rounds=100 success=100 failure=0 not_executed=0 not_s1_exit_evidence=false` | `:1-2` |
| `tellurion-agent:reports/s1/1a/live-2026-12-16/pre-run-10-tpe/manifest.json` | 预跑 10 轮、`max_tries=1`、`not_s1_exit_evidence=true` | `:1-39` |
| `tellurion-agent:docs/s1-evidence-pipeline.md` | 证据 schema 与诚实性口径；`environment_failed` 定义；破坏验证**仅 httptest、真实全栈未复跑** | `:45-99`、`:137-149` |
| `tellurion-agent:docs/archive/tasks-archive-2026-12.md` | 收口记录：100/100 与重试代理；4 项待另立单发现 | `:550-566`（重试代理在 `:564`，发现 ②④ 在 `:565`） |
| `tellurion-agent:docs/TASKS.md` | `AGENT-S1-EXIT-LLM-ENV-FAILURE` 已完成；S2 仍 ⏸ | `:5-6`、`:44-56` |
| `tellurion:reports/external-deps-2026-11-30.md` | S1 是 P1d/P2a 链唯一真前置的级联说明 | `:227-234` |

### 1.4 100/100 是怎么构造出来的

已核实（来自 manifest / report / evidence.jsonl / 台账）：

- 环境：QA 隔离全栈；独立 `env_s1_evidence` 库（每次重建、结束销毁）；独立 `ai-service`（`tellurion-agent@703520e`，`127.0.0.1:18086`）；真实 LLM `deepseek-v4.1-flash-1214`，预算 10 USD（`tellurion:docs/TASKS.md:505-510`）。
- 数据集：`dataset-qa-2025-8sym.json`，2025 全年 8 只，`sha256:78d64152…`，608 字节（manifest `:28-32`）。
- 驱动：`tools/s1evidence -mode live -phase evidence -rounds 100 -strategy tpe -max-tries 2 -seed 20261215`（report `:5-9`）。
- 轮次：1–100，首轮 `2026-12-15T23:44:34Z`，末轮 `2026-12-16T00:05:31Z`；逐轮 `duration_ms` 合计 1,268,968 ms（均值约 12.7 s/轮），总墙钟约 21 分钟。
- 每轮 `attempts=2`（100/100 全部为 2），`terminal_state=completed`、`admission=passed`、`failure_class=none`、`synthetic=false`；100 个互异 `run_id`。
- 预跑对照：10 轮预跑用 `max_tries=1`，10/10 completed（`pre-run-10-tpe/manifest.json:13`）；更早的 100 轮尝试中，`max_tries=1` 得 99/100（1 轮 `direction="positive"` 被 yaml 拒绝），`max_tries=2` 且无代理时得 98/100（2 轮 core pod 重启 connection refused），另一次因 data-service 滚动 503 提前停（`tellurion:docs/TASKS.md:513-522`、`tellurion-agent:docs/archive/tasks-archive-2026-12.md:563`）。

需要点明的口径细节（已核实 + 小推断）：

- **`attempts=2` 是 agent 循环的设计参数，不是「失败后重试」**：`pkg/ai/loop/loop.go:376` 的 `for seq := 0; seq < cfg.MaxTries; seq++` 固定跑满 `MaxTries`；一轮的成败由跑完后的交易委员会裁决决定（`:535-546`）。所以「100/100」是**轮级 100/100**，不等于「200/200 次尝试全部成功」。
- **证据行不记录逐次尝试的 OK/Err**：`roundRecord` 只有 `attempts` 计数（`tools/s1evidence/evidence.go:136-149`），没有 `failed_attempts` 或逐次 `ok`。因此若某轮第一次尝试因 yaml 拒绝失败、第二次通过，报告里看不出来（按 2 次/轮推算 `ai.experiments` 应为 200 行，但本次未读取该库，不能确认）。
- 结论：`max_tries=2` 把「单次尝试的业务失败」在轮级报告里吸收掉了；它是**产品搜索预算**，有据可查、可配置，但在证据层是**不可见**的。这与「宿主透明重试」是两件事，不能混为一谈。

### 1.5 重试发生在哪一层（把「重试」拆成三层）

| 层 | 机制 | 是否改动被测轮次 | 是否在证据里可见 | 事实依据 |
|---|---|---|---|---|
| L1 agent 循环 | `MaxTries=2`：每轮固定跑 2 次尝试；委员会在轮末裁决 | 轮级成功可由「至少一次可用尝试」支撑 | **仅见 `attempts=2`，逐次失败不可见** | `pkg/ai/loop/loop.go:376`、`:535-546`；`evidence.go:136-149` |
| L2 QA 宿主透明重试代理 | 仅对连接拒绝 / 502 / 503 / 504 重试；不改写响应、不伪造数据；指向 analysis / data / strategy 三个 ClusterIP | 可能把一次本应失败的环境抖动变成成功 | **不可见**（证据行无 retry 字段；代理日志未入仓/未引用） | `tellurion-agent:docs/archive/tasks-archive-2026-12.md:564` |
| L3 证据驱动 | **不重试**；每轮只发一次启停/轮询请求，失败即分类 | 不改 | 全部可见（失败分类） | `tools/s1evidence/live.go:87-130`、`:305-344` |
| L4 agent LLM 客户端 | `pkg/ai/retry.go` 的 3 次退避重试（429/5xx/网络错误） | 只影响 LLM 调用，不影响回测请求 | LLM 降级状态落 `attempts[].degraded` | `pkg/ai/retry.go:12-50` |

**重试代理的作用点**：不是驱动层（L3 明确不重试），而是 **agent → analysis / data / strategy 的出站 HTTP**。它正是为了抵消前一轮实测到的「QA namespace 被 ArgoCD 连续滚动、core pod 重启、data-service 503」；加代理后 100/100 达成（`tasks-archive-2026-12.md:564`）。

**一个关键风险（已核实代码，后果为推断）**：agent 的 `POST /api/backtest` 客户端**不发送 `Idempotency-Key`**，且只发一次（`pkg/ai/client/backtest_client.go:633-668`，请求构造在 `:643`，`Do` 在 `:648`）。core 的 OpenAPI 快照明确 `Idempotency-Key` 是可选能力（`pkg/ai/client/testdata/core_openapi.snapshot.yaml:309-340`）。因此：

- 代理对 **connection refused / 连接前拒绝** 的重试是安全的（请求未被处理）；
- 代理对 **502 / 504** 的重试**有重复副作用风险**（请求可能已被 core 处理，只是响应丢失），除非补幂等键；`503` 需要区分「处理前拒绝」与「处理中失败」。
- 代理日志未入仓，**今天无法证明 run8 期间到底有没有发生 502/504 重试、发生了多少次**。

### 1.6 破坏验证现状（两层要分开读）

| 层 | 现状 | 判定 |
|---|---|---|
| 证据层 | 已改代码：只在「原本会判成功」的轮次上，读 `attempts[].degraded` / 回读 `run.result.tries[].result.degraded` 的 `intent` / `causal`，命中无 key、401/402/403 等改判 `failed` + `environment_failed`（`live.go:275-281`、`:439-502`） | **代码与单测在**；但 `docs/s1-evidence-pipeline.md:149` 明写「真实隔离全栈本轮未复跑；证据来自 httptest 构造」 |
| 服务层 | 未改：`runErr == nil` ⇒ `completed`；`admitted` 只看委员会 `Admission.Passed()`（`handlers_explore.go:1037-1046`） | **未过**：断 key 仍 `completed/admitted` |
| 证据层识别范围 | 只识别 LLM 凭证类降级；**不识别 attempt 级基础设施失败**（connection refused / 启动 503 / 超时） | 已知缺口：`tasks-archive-2026-12.md:565` 发现 ②，未修；`live.go` 的 `liveAttemptView` 只解 `degraded`（`:66-84`） |

---

## 2. 口径 A 与口径 B

### 2.1 判定规则

#### 口径 A · 签收判据落「服务层终态」

**规则（建议表述）**：

> S1 出口成立 ⇔ ① 连续 100 轮，`ai.explore_runs.status='completed'` 且 `admitted=true`；② 破坏验证：断 LLM 凭证时，**服务层**终态不再是 `completed/admitted`，而是显式环境失败（`failed` 或新增 `environment_failed`），且原因在台账可见。

**今天的结果**：① 成立；② 不成立（服务层仍 `completed/admitted`）。所以 A 口径下 S1 仍 ⛔。

#### 口径 B · 签收判据落「证据层」

**规则（建议表述）**：

> S1 出口成立 ⇔ ① `agent.s1.explore_evidence/v1` 的 `status=evidence`、`rounds>=100`、`counts.success=100`、`not_s1_exit_evidence=false`；② 破坏验证：断 LLM 凭证轮在证据里为 `terminal_state=failed` + `failure_class=environment_failed`、`success=0`、驱动退出码 3；③ 服务层终态如实记录，但不作为签收判据；其 `completed/admitted` 在签收记录中显式声明为「已知降级设计」。

**今天的结果**：① 成立；② **只到 httptest，真栈未复跑**；③ 缺显式声明。所以 B 口径下 S1**接近成立但还差一次真栈取证 + 声明**。

### 2.2 各自能覆盖与漏掉的情形

| 维度 | 口径 A（服务层） | 口径 B（证据层） |
|---|---|---|
| 能覆盖 | 服务层台账是 UI / terminal eval / orchestration / analytics 读到的唯一真相；A 能防止「服务层假成功」被下游继承；环境失败在运行台账可见 | 证据产物是「跑过什么」的机器可读记录；不碰产品语义；成本低；与已落地的 `f9e7f01` 一致；能覆盖 LLM 无 key / 401 / 402 / 403 |
| 漏掉 | 不解决重试代理（代理可在服务层之前把 transport error 抹掉，服务层仍 completed）；不区分「agent 降级继续」是否合法产品行为；不覆盖轮内单次尝试失败；改造成本高 | 服务层仍 `completed`，其他消费者可能误读；驱动只识别 LLM degraded，**不识别 attempt 级基础设施失败**（发现 ②），可能把环境导致的 run failed 记成 `committee_rejected` 或直接算成功；100/100 仍受代理影响；B 不提供「服务 fail-closed」的语义保证 |
| 判据可伪造性 | 较低：要改服务层行为才能过，难以用驱动口径绕过 | 较高：判据在证据层，若驱动分类有洞，可能「看起来诚实」但漏掉真实环境失败 |
| 与 ⑤ 原文的贴合度 | 高：⑤ 写的是「假 `completed`」，`completed` 是服务层终态词 | 中：⑤ 只要求「明确环境失败」，未规定必须在服务层；但「而非假 completed」的措辞更偏向服务层 |

### 2.3 对下游任务的解锁影响

依赖链（已核实）：

- `AGENT-S2-HYPOTHESIS-SOURCE` 重开条件 = `CORE-S1-EXIT-EVIDENCE` 达成 **且** 主任启动 S2（`tellurion-agent:docs/TASKS.md:44-54`）。
- `CORE-V2-P1D-FREEZE-V1` 重开条件 = P1b + P1c；P1c 已过，strategy 两条身份单已 ✅ 2026-12-15，**唯一剩余 = P1b = `hypothesis_source`**（`tellurion:docs/TASKS.md:572-578`）。
- `CORE-V2-P2A-MONITOR-WIRING` 重开条件 = P1d 冻结 V1 之后（`tellurion:docs/TASKS.md:596-608`）。
- 跨仓级联说明：S1 是 P1d / P2a 整条链的**唯一真前置**（`tellurion:reports/external-deps-2026-11-30.md:227-234`）。

| 选项 | 对 S2 | 对 P1D | 对 P2A |
|---|---|---|---|
| A | S1 签收要等 agent 服务层改造 + 可能的 DDL + 真栈破坏验证；S2 启动被推迟 | 技术依赖不变，但启动时间随 S2/P1b 顺延 | 再顺延一跳 |
| B | 只需一次真栈断凭证取证 + 声明即可签收；S2 可立即启动 | 比 A 更早进入 P1b→P1D | 比 A 更早进入 P2A |

**重要区分**：A/B 不改变 P1D / P2A 的**技术依赖**，只改变**起始时间**。P1D 本身不消费 S1 证据产物；它等的是 P1b 的字段落地。

### 2.4 改造成本与风险

#### 口径 A 的成本

| 项 | 内容 |
|---|---|
| 代码 | `cmd/ai/handlers_explore.go` 的 `persistExploreRunFinish` 增加「环境失败」判定（需要从 `out.Tries` 读取 `Result.Degraded`，或在 pipeline 侧把结论带出来） |
| DDL | 若新增终态 `environment_failed`：`pkg/aistore/schema.go:329` 的 CHECK 约束、`pkg/aistore/explore_run.go:15-19` 的终态词表、`FinishExploreRun` 的校验 `:65-70` 都要改，并走 `aistore.Migrate`；若复用 `failed` 则免 DDL，但区分度下降，只能靠 `error_message` / `result` 里的标记 |
| 消费方 | `cmd/ai/handlers_terminal_eval.go:142` 要求 `completed`；UI 状态映射；`docs/api-schema.md` / `docs/db-schema.md` / `SERVICE.md` 同批更新 |
| 决策 | 这是**改产品语义**（LLM 故障时 run 从「降级继续」改为「失败」），按仓库规则需要 ADR；且要回答「临时 LLM 抖动是否也让整轮失败」 |
| 验证 | 新增单测 + 真栈断 key 破坏验证；100/100 证据本身不必重跑（它用有效 key） |

**风险**：

- 与 agent 既有设计相抵（「模型挂了按规则继续」是刻意设计，`s1-evidence-pipeline.md:134-135` 明写不改该设计）。
- 终态语义变更会波及 UI、terminal eval、orchestration 的读面；新增 DDL 无 down 迁移，回滚只能靠新迁移。
- 「为过验收而改被测对象」的观感风险：④ 明确「不改 S1 出口定义」，A 若把「环境失败」重新定义到服务层，需要主任明确这是修口径而不是改定义。

#### 口径 B 的成本

| 项 | 内容 |
|---|---|
| 代码 | **零代码**（`f9e7f01` 已落）；可选补两条透明化：证据行增加「失败尝试数」、代理重试次数（会升 `agent.s1.explore_evidence/v2`，另立单） |
| 取证 | **必须**在真栈上重跑一次「断 LLM key」破坏验证，拿到证据层 `environment_failed` 产物（当前只有 httptest） |
| 文档/台账 | 签收记录写明「签收层 = 证据层；服务层 `completed/admitted` 为已知降级设计」；core / agent 台账同步一行 |
| 风险 | 服务层仍可能被下游误读为成功；驱动分类有洞（发现 ② / LLM 429 未纳入凭证失败标记）时可能漏判；若日后要求服务层 fail-closed，A 的活还要再做一遍 |

### 2.5 对比表

| 维度 | A · 服务层 | B · 证据层 |
|---|---|---|
| 今天能否签收 | 不能 | 差「真栈取证 + 声明」 |
| 是否要改 agent 代码 | 要 | 不要 |
| 是否可能要 DDL | 要（新终态） | 不要 |
| 是否要 ADR | 要（产品语义） | 不要（但需签收口径记录） |
| 是否要重跑 100 轮 | 不要 | 不要（100/100 产物可用） |
| 是否要真栈断 key | 要 | 要 |
| 下游误读风险 | 低 | 中（需登记） |
| 锁死 S2/P1D/P2A 的程度 | 高 | 低 |

---

## 3. 「透明重试代理」的三个判定选项

### 3.1 选项与判据

| 选项 | 判据 | 今天的适配度 |
|---|---|---|
| **① 算合法隔离** | 重试属于「测试环境隔离」，不改变被测语义；代理只做传输层恢复，不伪造数据；S1 测的是 agent 循环而非基础设施零抖动 | 方向成立，但**缺可见性**：代理日志未归档，无法证明重试次数与错误类 |
| **② 不算** | 任何宿主侧重试都属「静默重试失败轮」；100/100 必须在不含代理的稳定窗口重跑 | 最严格；会把 S1 绑在 QA 环境稳定性上（ArgoCD 滚动导致稳定窗口难求） |
| **③ 有条件算（推荐）** | 满足下列 C1–C7 才算合法；否则按 ② 处理 | 条件多数可执行；今天 C4/C6 未满足（日志与声明缺失） |

### 3.2 若选「有条件算」：可执行条件清单

| 编号 | 条件 | 为什么 | 今天的核验结果 |
|---|---|---|---|
| C1 | 只重试「请求未被处理」的错误：连接拒绝、连接前超时、明确的处理前 503 | 避免重复副作用 | 代理具体实现与错误判定未归档 ⇒ **未核实** |
| C2 | 对非幂等 `POST /api/backtest`，**禁止**重试 502/504，除非带 `Idempotency-Key` | 502/504 可能「已处理、响应丢失」，重试会重复建 run | agent 当前不发幂等键（`backtest_client.go:633-668`）⇒ **不满足** |
| C3 | 不改写请求/响应、不缓存、不重放已成功请求、不伪造数据 | 防止改变被测语义 | 台账自述「不改写、不伪造」，但无实现可核 ⇒ **部分核实** |
| C4 | 每次请求重试次数有上限（建议 ≤2）、有总退避上限、不突破单轮 30m 超时 | 防止无限重试把超时叠长 | 代理配置未归档 ⇒ **未核实** |
| C5 | 重试耗尽后，原始错误必须原样返回；驱动按既有分类记失败，不得把失败轮变成功 | 保证失败仍可观测 | 驱动侧成立（`live.go:508-535`）；代理侧未核实 |
| C6 | 代理必须产出可归档日志：逐请求 attempt / 状态码 / 耗时 / 重试原因；S1 报告附录汇总 | 让重试**不静默**，满足 ④ | **没有代理日志路径入仓或引用** ⇒ **不满足** |
| C7 | 签收记录显式声明：100/100 在含传输重试的宿主上取得、重试类别、总次数、未重试 LLM/鉴权/业务失败；代理版本/命令/配置 hash 入证 | 让「环境隔离」可复现、可审计 | **不满足** |

**边界条件（必须先回答）**：S1 出口到底测什么？

- 若测「agent 探索循环能否无人干预连续跑完 100 轮」⇒ 传输层重试属于环境隔离，**可以**在 C1–C7 下合法。
- 若测「整个栈（含基础设施）连续 100 轮零抖动」⇒ 重试会掩盖被测对象的抖动，**不合法**，必须在不含代理的窗口重跑。

这条边界是主任的产品判断，不是工程判断；建议在裁决里写死，避免下一次再争。

### 3.3 今天能做的第一件事（成本最低）

向 QA 宿主取 run8 时间窗（`2026-12-15T23:44Z`–`2026-12-16T00:05Z`）的代理日志：

- **重试次数 = 0** ⇒ 代理未实际介入，100/100 可视为干净；重试口径问题自动消解。
- **重试次数 > 0，且只有连接拒绝** ⇒ 按 C1/C4/C5/C6/C7 补声明，可签收。
- **出现 502/504 重试** ⇒ 追加核对：core 侧该窗口 run 数是否 = 100（是否存在重复 run）；无法核对 ⇒ 不能签收。
- **日志不存在** ⇒ 100/100 只能算「未充分观测」，建议按 ② 处理或带日志复跑。

> 这是本备忘里最值得先执行的一步：它可能直接把「待裁」变成「无需裁」。

---

## 4. 推荐与理由

### 4.1 推荐条文（可直接进台账）

**裁决 1（口径）**：S1 出口签收判据落在**证据层**（口径 B）。服务层 `completed/admitted` 如实保留，作为「agent 降级继续」的已知设计，在签收记录中显式声明，不作为 S1 判据；「服务层是否应 fail-closed」另立 agent 单，不阻塞 S1。

**裁决 2（重试代理）**：透明重试代理「**有条件合法**」。先取 run8 代理日志：0 次重试 ⇒ 直接合法；>0 次 ⇒ 必须满足 C1–C7（尤其 C2：非幂等 POST 不得重试 502/504，除非带幂等键）；日志缺失 ⇒ 不据此签收。

**裁决 3（破坏验证）**：口径 B 成立前，必须在真栈重跑一次「断 LLM key」，取得证据层 `environment_failed` 产物（`success=0`、退出码 3）；httptest 不算真栈取证。

**裁决 4（透明化，可延后）**：证据 schema 升版，逐轮记录「失败尝试数」与「代理重试次数」，让 L1 / L2 的重试都不再不可见；另立 agent 单，不阻塞 S1。

### 4.2 理由

1. **⑤ 的原文允许 B**：验收只要求「明确环境失败，而非假 `completed`」，没有规定必须由服务层作出判定；证据层已经能给出机器可读的 `environment_failed`。
2. **B 不碰产品语义**：A 会把「LLM 故障时降级继续」改成「整轮失败」，这是产品行为变更，需要 ADR；为一个验收口径改产品行为，代价与风险都高于收益。
3. **B 的缺口是可见、可补的**：真栈取证 + 声明 + 下游误读登记，三件事都能在现有产物上完成；A 的缺口是「改代码 + 可能 DDL + 改消费方 + ADR」，链条长得多。
4. **下游解锁收益最大**：S1 是 S2 → P1b → P1D → P2A 的唯一真前置（`external-deps-2026-11-30.md:227-234`）；B 能让这条链尽早启动，A 会把整条链再压后。
5. **重试代理不能一刀切**：它确实掩盖了环境抖动，但 S1 测的是 agent 循环；只要重试有界、只碰安全错误类、有日志、有声明，它就是「隔离」而不是「作弊」。反之，没有日志与声明，它就是 ④ 说的「静默重试」。

### 4.3 若主任仍选 A：最小施工轮廓

1. agent 新单 `AGENT-S1-EXIT-SERVICE-FAIL-CLOSED`：
   - 在 `persistExploreRunFinish` 里判定「LLM 凭证类降级」⇒ 终态 `failed`（先复用 `failed`，避免 DDL；`error_message` 写 `environment_failed: ...`，`result` 保留完整降级信息）。
   - 同步 `docs/api-schema.md` / `docs/db-schema.md` / `SERVICE.md`。
   - 新增单测 + 真栈断 key 破坏验证。
2. 若坚持新增 `environment_failed` 终态：补 DDL（`ai.explore_runs.status` CHECK）、终态词表、`FinishExploreRun` 校验、所有读面映射；按 Ask First 先请裁决。
3. 100/100 证据不必重跑；只需重跑破坏验证腿。

**A 的关键提醒**：即便选 A，也**必须同时裁重试代理**——代理可以在服务层之前把 transport error 抹掉，A 并不能自动解决 ②。

### 4.4 已核实事实 vs 推断

| 类型 | 内容 |
|---|---|
| **已核实（读代码/读产物复算）** | 100/100 的 counts、100 个互异 run_id、逐轮 completed/passed/none、attempts=2、首末时间与总耗时；manifest / report / run.log 内容；服务层 `completed/admitted` 的写入逻辑（`handlers_explore.go:1033-1046`）；agent 循环固定跑满 MaxTries（`loop.go:376`）；证据层环境失败改判只覆盖 LLM degraded（`live.go:275-281`、`:439-502`）；DB CHECK 约束（`schema.go:329`）；backtest 客户端不发幂等键（`backtest_client.go:633-668`）；破坏验证仅 httptest（`s1-evidence-pipeline.md:149`）；重试代理的存在与错误类（归档 `:564`） |
| **推断（需补证）** | run8 期间代理实际重试了多少次、有没有 502/504 重试、有没有重复 run；100 轮里是否每轮的两次尝试都成功（证据未记逐次 OK/Err，DB 未读）；代理配置是否有界（C4）；「100/100 在无代理的稳定窗口能否复现」未验证 |
| **产品判断（待主任裁）** | S1 出口测的是「agent 循环」还是「整栈零抖动」；服务层是否应 fail-closed；口径 A/B 的选择 |

---

## 5. 请主任拍板的问题（带推荐答案）

| # | 问题 | 推荐答案 |
|---|---|---|
| 1 | S1 签收判据落服务层还是证据层？ | **证据层（B）**；服务层另立单，不阻塞 |
| 2 | 透明重试代理算不算合法隔离？ | **有条件合法**；先取 run8 代理日志，按 C1–C7 判 |
| 3 | 断 LLM key 的破坏验证，httptest 够不够？ | **不够**；必须在真栈重跑一次并归档 |
| 4 | 是否要求证据 schema 记录逐次尝试失败与代理重试次数？ | **要求，但可延后**（不阻塞 S1；另立 agent 单） |
| 5 | 若日后要求服务层 fail-closed，是否现在一起做？ | **不**；另立 `AGENT-*` 单，按产品语义独立裁决 |

---

## 6. 附：本备忘未做的事

- 未修改任何代码、文档、台账、数据库。
- 未运行会写库的测试；未复跑 QA 栈（该会话已拆除）。
- 未读取 QA 宿主的代理日志 / `env_s1_evidence` 库（不在本工作区可达范围）。
- 本文件为新增的 untracked 交付件，不构成仓库文档变更。
