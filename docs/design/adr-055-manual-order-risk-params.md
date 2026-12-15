# ADR-055 手工单两个风险参数的可编辑配置面（B 路线）

- **状态**：Accepted（2026-12-16，主任指令：按 B 路线做 V42 两个风险参数的可编辑配置面）
- **范围**：`tellurion`（core）持全部真相与写面；`tellurion-ui` 只消费 HTTP。
- **关联**：
  - 数值口径与默认值来源 → [ADR-046 补篇 §12.4 / §12.6](adr-046-amendment-gate-order.md)
  - 治理面 `parameter_bounds.participation_cap` → [ADR-046 补篇 §12.5](adr-046-amendment-gate-order.md)
  - 换手日账「开账冻结权益与口径」→ [ADR-046 补篇 §11](adr-046-amendment-gate-order.md)、`pkg/storage/turnover_ledger.go`
  - 台账：core `CORE-V2-W5-V42-RISK-PARAMS-EDITABLE`、ui `UI-V2-W5-V42-RISK-PARAMS-ENTRY`（原 ⛔ 阻塞单转实现）
  - 编号规则：沿用仓内 `adr-<NNN>-<slug>.md`；本次取 055（仓内已引用的最大编号为 054）。

---

## 1. 背景与缺口

两个手工单风险参数今天是**启动期配置**：

| 键 | 默认 | 语义 |
|---|---|---|
| `risk.turnover.daily_fraction` | 0.2 | 换手日账开账时冻结的日度比例（权益比例，(0,1]） |
| `risk.liquidity.participation_cap` | 0.1 | 流动性门单笔 ADT 参与率上限（(0,1]）；治理面已登记时治理面优先 |

现状：`cmd/analysis/manual_order_params.go` 在装配期读 yaml/env，非法值 `Fatal`；**没有任何 HTTP 读写面**；改值只能改配置 + 重启。ui 仓因此立了 ⛔ 阻塞单 `UI-V2-W5-V42-RISK-PARAMS-ENTRY`（PR #4）—— 前端不能直连 DB、不能复制契约，也不持有 core 的配置文件与进程环境，没有写面就只能做「假旋钮」（`ODR-079 F5` 已踩过）。

本 ADR 定清 B 路线的全部前置裁决，后续 core / ui 两张实现单按此施工。

## 2. 决策摘要

| # | 决策 |
|---|---|
| **D1** | 持久化真相落库：`quant.risk_param_changes`（**只增**，每个键的最新一行 = 当前生效覆盖）；同一张表就是审计账。yaml/env 降为**种子默认值**。 |
| **D2** | 优先级：治理面 `parameter_bounds.participation_cap` > 库覆盖 > config/env 种子 > 未登记（= 0，门不适用）。治理语义不变。 |
| **D3** | 热生效：`participation_cap` 即时（与 `StandardRiskEngine.policy` 同类的 `atomic.Pointer` 换出）；`daily_fraction` **自下一交易日起**（当日换手账已冻结口径）。适用集（门是否接线）是启动期部署事实，运行期不可改变。 |
| **D4** | 审计：who / when / old / new / source 与写入同表同事务；**不进**订单/决策账（参数变更不是一次订单裁决）。 |
| **D5** | 鉴权与失败语义：GET 已认证可读；PUT admin。非法值 400、未知键 400、门未接线 409、并发写 409、存储不可用 503。回滚 = 追加一行旧值。 |
| **D6** | 单一真相：写面只写库；不写 env、不改 yaml、不建第二份缓存。内存只是库的投影（启动装载 + 写后换出）。 |

## 3. D1 持久化真相与表结构

**表的选型**：一张**只增**表，而不是「当前值表 + 审计表」两套。理由：

- 「改值」与「留痕」是同一个动作时，**审计不是可选项** —— 没有只改值不留痕的路径；
- 两套表就有两个写者、两份可能漂移的口径（本仓 §7「数据归属禁止双写」的同一条纪律）；
- 回滚天然可表达（追加一行旧值），历史完整。

DDL 按仓规追加在 `pkg/storage/postgres.go` 的 `migrationStatements()` 末尾（Migration 090），`migrations/*.sql` 不执行：

```sql
CREATE TABLE IF NOT EXISTS quant.risk_param_changes (
    id         BIGSERIAL PRIMARY KEY,
    param_key  VARCHAR(64)      NOT NULL
        CHECK (param_key IN ('risk.turnover.daily_fraction','risk.liquidity.participation_cap')),
    old_value  DOUBLE PRECISION,
    new_value  DOUBLE PRECISION NOT NULL CHECK (new_value > 0 AND new_value <= 1),
    source     VARCHAR(32)      NOT NULL CHECK (source IN ('api','rollback')),
    actor      TEXT             NOT NULL CHECK (btrim(actor) <> ''),
    reason     TEXT             NOT NULL DEFAULT '',
    request_id VARCHAR(64)      NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ      NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_risk_param_changes_latest
    ON quant.risk_param_changes (param_key, id DESC);
-- 只增：改历史等于改「某个时点的生效口径」
CREATE OR REPLACE FUNCTION quant.risk_param_changes_reject_mutation() ...
CREATE TRIGGER risk_param_changes_append_only BEFORE UPDATE OR DELETE ...
```

- **生效值** = `SELECT ... WHERE param_key = $1 ORDER BY id DESC LIMIT 1`；没有行 = 无覆盖。
- **不支持「清除覆盖」**（DELETE / null）：删一行会让审计缺口，也说不清「回到哪个种子」。值永远在 (0,1]，回退就是写回旧值。
- `old_value` 由写入事务在**同一把锁**下从库内最新行算出，不由客户端上报（客户端上报的旧值不可信）。
- **库覆盖只在「本进程装配了存储」时存在**：无 PG 的最小装配下本配置面无写面（GET/PUT 503 `unwired`），种子值照旧生效。

**启动装载**：装配期读每个键的最新行；读失败 ⇒ **拒绝启动**（与「显式非法值拒绝启动」同口径 —— 读不到不等于用默认值，风险参数悄悄回落种子是可被利用的扩大敞口）。

## 4. D2 优先级与同屏展示

| 层 | 来源 | 标记 `effective_source` | 说明 |
|---|---|---|---|
| 1 | 治理面 `parameter_bounds.participation_cap` | `governance` | **仅** participation_cap；已登记即压过下面所有层 |
| 2 | `quant.risk_param_changes` 最新行 | `runtime_override` | 本 ADR 新增的写面 |
| 3 | yaml / env（`RISK_*` 同名 env） | `config_seed` | 只在未覆盖时生效；降为**种子** |
| 4 | 三层都没有 | `not_registered` | 值按 0 处理 ⇒ 对应门**不适用**（未登记 ≠ 无约束） |

- `daily_fraction` **没有治理面来源**（治理面只管参与率），因此只有 2/3/4 三层。
- **不改治理语义**：治理面已登记时写入运行时值**仍然受理**（作为治理值撤下后的生效值），但响应与 UI 必须写明 `effective_source=governance` + `effective_value=治理值`，并返回客户端刚写入的 `stored_value`。语义是「已保存、当前不生效」，不是「设置成功」。
- **UI 同屏三列**：`当前生效（值 + 来源）` / `运行时覆盖（可编辑）` / `治理面登记值`。缺键写「未登记」，不得渲染成 0 或默认值。
- 本 ADR 不改 `pkg/risk` 的 `ManualOrderBounds`（治理值仍由快照给出），只在装配层决定「治理面是否已登记」。

## 5. D3 生效时机

### 5.1 `participation_cap`：即时热生效

`OrderChain` 增加 `runtimeParams atomic.Pointer[ManualOrderRiskParams]`，写路径 `ApplyManualOrderRiskParams` 先过 `Validate` 再整份换出 —— 与 `StandardRiskEngine.policy` 同一套语义（读侧只看到旧或新，不存在半份参数；热路径不做数据竞争）。流动性门每次裁决读当前值，`pass` reason 里点名的参与率随之变化。

### 5.2 `daily_fraction`：自下一交易日起

**不能当日热改**，理由是可验证的既有契约：换手日账 `quant.turnover_budget_days` 按 `(account_id, trade_date)` **冻结 equity 与 daily_fraction**，同日重开只在两者逐位一致时幂等，否则 `ErrDayAlreadyOpened`。若当日热改比例，下一次 `EnsureDay` 必然失败 ⇒ 换手门 reject ⇒ **当天所有手工单被拒**。这不是理论风险，而是表契约的直接后果。

因此：日账未为「当前交易日」开账时用新值（当天即生效）；已开账则当日继续用**开账时冻结的比例**，新值自下一交易日起生效。API 与 UI 一律写：

> `effective_hint` = 「当日换手账未开账则立即生效；已开账则自下一交易日起生效（当日账已冻结权益与口径）」

### 5.3 适用集不随写面改变

门是否接线（`configured[Gate]` / `Preset.Applicable`）是**启动期部署事实**：流动性门要 ADT 取数口，换手门要账本 + 交易日历 + 账户身份。运行期改值**不能**把一道未接线的门变为适用 —— 那不是「改数字」，是改部署形态。

故：对一个**不适用**的门 PUT ⇒ `409 gate_not_applicable`，不落库、不静默存一个永不生效的数（死旋钮）。GET 必须返回 `applicable`，UI 对不适用的行只读并写出原因。

### 5.4 不热生效的部分（如实写清）

同一 `risk.turnover.daily_fraction` 也控制**研究/回测侧**成交记账（`wiring.AttachTurnoverRecorder`，run 作用域 `backtest:<run_id>`）。该口径在一次 run 内固定（否则同一 run 内不同成交会用不同比例，且同样会撞日账冻结），**取启动期装配值**，不随运行期覆盖变化；要改它需重启。UI 必须写明这一句（原阻塞单验收判据 ③）。

## 6. D4 审计

- **写哪张表**：`quant.risk_param_changes`（D1）。一次成功写入 = 一条审计行，与生效值同一事务，不存在「改了但没记」。
- **字段**：`who = actor`（JWT `sub` + `role`，不接受客户端自报；鉴权关闭的 open-access 形态下写 `anonymous-open-access`）、`when = created_at`、`old_value`、`new_value`、`source = api/rollback`、`reason`（可选，写入者给出）、`request_id`（`X-Request-ID` 透传）。
- **是否进决策账**：**不进**。`quant.order_ledger` 记的是订单事件，`risk_chain` 记的是某张单的裁决；参数变更既不是订单也不是裁决。哪张单用了哪个参与率，已经由该单 `risk_chain` 的 liquidity reason（`participation=…@adt=…@asof=…`）点名，可回查。
- HTTP 请求级痕迹仍由既有 `AuditMiddleware` 写 `audit_logs`（endpoint/method/status/payload_hash），本 ADR 不改它、不重复记账。

## 7. D5 鉴权、失败语义、并发与回滚

| 场景 | 结果 |
|---|---|
| `GET /api/risk/manual-order-params` | 已认证即可（`ReadOnlyGET` 档，与 `GET /api/backtest/:id/provenance` 同档） |
| `PUT /api/risk/manual-order-params` | `Admin` 档（`authz` 策略 + handler 内 `RequireRole(admin)` 双闸，与执行面同款） |
| 鉴权未启用（open-access） | 沿用三态口径：写面照常受理，但启动 WARN 已声明「写面 / 角色校验无鉴权」 |
| 值非法（≤0 / >1 / NaN / ±Inf / 非数） | `400 invalid_value`，点名键与允许区间，**不落库** |
| 未知键 | `400 unknown_param` |
| 门未接线（D3 §5.3） | `409 gate_not_applicable`，点名缺的是 ADT 取数口 / 账本 / 交易日历 / 账户 |
| 并发写 | 写入事务内 `pg_advisory_xact_lock(7215003)` 串行（`old_value` 与插入同一临界区）；请求可选带 `expected_value`，与库内最新值不一致 ⇒ `409 stale_value`（带上当前值），不覆盖 |
| 存储不可用 / 未装配 | `503`（读面**不得**回落成「种子值即生效」） |
| 回滚 | `PUT` 写回审计里的旧值（`source=rollback`），追加新行；不删不改历史 |
| 写入成功但内存换出失败 | 不应发生（先 `Validate` 后 store）；万一发生回 `500` 并写 ERROR 日志，声明「已落库未生效，需重启」 |

**写入顺序**：校验 → 事务（锁 + 算 old + 插入 + 提交）→ 内存换出 → 返回新快照。DB 失败则内存不动（读侧继续用旧值，与库一致）。

## 8. D6 单一真相（硬约束）

- 写面**只**写 `quant.risk_param_changes`；**不**写进程环境、**不**改 `config/analysis-service.yaml`、**不**在 `quant.*` 之外另存一份。
- 内存中的 `runtimeParams` 是**投影**：启动从库装载一次，每次成功写入后换出；任何读面都必须能从库里重建它。
- 删除键 = 回到种子；本 ADR **不提供**删除接口（D1），避免「值从哪来」出现第二个答案。
- 若将来有人想「顺带写回 yaml」，那就是第二个写者 —— 需另立 ADR。

## 9. 影响面

| 面 | 变化 |
|---|---|
| `openapi.yaml` | 新增 `GET/PUT /api/risk/manual-order-params` 与响应形状；`docs/SPEC.md` 同批补一节 |
| `docs/ARCHITECTURE.md` §3 | 登记 `quant.risk_param_changes` |
| 启动日志 | 两参数逐项点名 `effective_source`（governance / runtime_override / config_seed / not_registered） |
| 回测记账 | 口径固定为启动值（§5.4） |
| e2e | 默认配置不变（种子值仍生效），既有 golden 不应变；新增写—读—生效腿另记 |
| ui | 原 ⛔ 阻塞单转实现：编辑、范围校验、生效提示、治理面优先提示、审计历史 |

## 10. 判据（验收测试名）

- `pkg/risk`：`TestManualOrderRuntimeParams_HotSwapParticipationCapImmediate`、`_DailyFractionAppliesNextTradingDay`、`_RejectsIllegalParams`。
- `cmd/analysis`：`TestManualOrderRiskParamsAPI_GetSources`（四层来源与治理面优先同屏）、`_PutRequiresAdmin`、`_RejectsIllegalValue`、`_RejectsUnknownKey`、`_RejectsInapplicableGate`、`_StaleExpectedValue`、`_UnwiredStore503`、`_AuditFieldsRecorded`。
- `pkg/storage`（`-tags=integration`）：`TestRiskParamChanges_AppendOnlyAndLatest`、`_ConcurrentWritersSerialize`。
- 破坏验证：去掉治理面优先分支 / 去掉「已开账沿用冻结比例」分支 / 去掉 append-only 触发器 ⇒ 对应用例红。

## 11. 修订记录

- 2026-12-16 初版：B 路线六条裁决（库内只增账即真相与审计、四层优先级与治理优先不变、参与率即时/日度比例次日起、审计不进决策账、admin 写面与失败语义、单一真相禁令）。
