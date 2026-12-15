---
status: active
last-verified: 2026-12-15
verified-by: 2026-12-15 CORE-V2-P2A-B-MONITOR-BASELINE 口径定义（读面 `baseline` 字段 + 本文；未实现周报聚合与调度）
---

# 监控周报口径（P2a-b）

> 任务：`CORE-V2-P2A-B-MONITOR-BASELINE`。本文只定义**周报的字段与三态口径**，
> 不实现聚合、不写库、不做调度。调度归 `tellurion-orchestration`；core 只提供
> 每条 run 的只读结论 `GET /api/backtest/{id}/monitor`。
>
> 实现坐标：`pkg/backtest/state/monitor_report.go`（`BaselineSummary` 与三态常量）、
> `pkg/backtest/monitor_report.go`（`MissingMonitorBaseline`，run 收尾恒填缺失）、
> `cmd/analysis/handlers_backtest.go`（读面加 `baseline` 字段）。

## 1. 数据来源

周报的每条 run 结论来自 `GET /api/backtest/{id}/monitor`（CORE-V2-P2A-A 读面，
CORE-V2-P2A-B 增 `baseline`）。读面回答三种情况，措辞不可合并：

| 情况 | 响应 |
|---|---|
| 内存态里有结论 | 200 + 完整结论（`status` 为 `ok` / `degraded`） |
| 内存态在、结论没有 | 200 + `status=monitor_unavailable` + `reason=monitor_report_missing` |
| 内存态没有（别的进程跑 / LRU 已驱逐） | 200 + `status=monitor_unavailable` + `reason=persisted_run_has_no_monitor_evidence`；run 不存在才 404 |

**周报不得把 `monitor_unavailable` 计入通过**；它是「未覆盖」，必须在周报里逐条点名。

## 2. 单 run 字段

| 字段 | 类型 | 三态 / 取值 | 说明 |
|---|---|---|---|
| `backtest_id` | string | — | run 坐标 |
| `status` | string | `ok` / `degraded` / `monitor_unavailable` | run 级监控结论（本 run 的 regime + drift + 指标算出来了没） |
| `computed_at` | RFC3339 | — | 结论计算时间；周报按它归入自然周 |
| `regime` | object | — | 日循环 regime 分布；`fallbacks` 是检测失败回落默认值的天数 |
| `drift` | object | `available` / `detected` | `available=false` = 没测（未装配 / 报错），不是「没漂移」 |
| `performance` | object | — | 滚动 Sharpe / 最大回撤 / 胜率 / 期末连亏 |
| `baseline` | object | `status`：`ok` / `degraded` / `unavailable` | champion 基线对照；见 §3 |
| `unavailable` | string[] | — | run 级缺口原因（非空 ⇒ `status=monitor_unavailable`） |

> `baseline` 是**独立轴**：它不改写 run 级 `status`。没有 champion 基线的 run
> 仍可能是 `ok`（本 run 的监控算出来了），周报必须同时读 `status` 与
> `baseline.status`，只看前者会把「没对照」误读成「对照通过」。

## 3. 基线三态

`baseline.status` 的闭集与含义：

| `status` | 含义 | 周报处置 |
|---|---|---|
| `ok` | 有 champion 基线，本次 run 未劣于基线 | 计为「对照通过」 |
| `degraded` | 有 champion 基线，本次 run 劣于基线 | 计为「对照退化」，必须点名 |
| `unavailable` | **没法对照**（没有 champion 基线） | 计为「未对照」，**不得计入通过** |

`baseline` 对象字段：

| 字段 | 何时出现 | 说明 |
|---|---|---|
| `status` | 恒有 | 上表三态 |
| `reason` | `status=unavailable` 时必须有 | 当前唯一取值 `baseline_missing`：P1d 尚未冻结 / 填值，本仓没有诚实基线 |
| `identity_hash` | 仅 `status` 为 `ok` / `degraded` | 所对照 champion 的身份 hash（`sha256:<hex>`）；缺失状态下必须为空 |

**禁止的基线来源**（任何一条都会把「没对照」洗成「对照通过」）：

- 用本 run 的滚动历史窗（前 N 天 / 前 N 次 run）顶替 champion 基线；
- 用上一次 run 或同周其它 run 的结论顶替；
- 在没有 `identity_hash` 的情况下报 `ok` / `degraded`；
- 把 `baseline.status=unavailable` 省略不报，或写成 `ok`。

## 4. 无基线时的表达

单 run（`baseline` 恒出现，不省略）：

```json
"baseline": {"status": "unavailable", "reason": "baseline_missing"}
```

周报汇总（消费方按本节口径组装，core 不实现聚合）：

| 周报字段 | 取值 | 说明 |
|---|---|---|
| `runs_total` | int | 本周纳入的 run 数 |
| `runs_ok` / `runs_degraded` / `runs_unavailable` | int | 按 `status` 计数；三者之和 = `runs_total` |
| `baseline_comparable_runs` | int | `baseline.status` 为 `ok` / `degraded` 的 run 数 |
| `baseline_missing_runs` | int | `baseline.status=unavailable` 的 run 数 |
| `baseline_status` | `ok` / `degraded` / `unavailable` | 见下方聚合规则 |
| `baseline_reason` | string，可空 | `baseline_comparable_runs=0` 时必须是 `baseline_missing` |

周级 `baseline_status` 聚合（fail-closed，缺失不得被通过掩盖）：

1. 任一 run 为 `degraded` ⇒ 周级 `degraded`；
2. 否则任一 run 为 `unavailable` ⇒ 周级 `unavailable`（`baseline_reason=baseline_missing` 当且仅当全部不可对照）；
3. 否则（全部可对照且为 `ok`）⇒ 周级 `ok`。

全部 run 都不可对照时，周报必须显式写出「本周无 champion 基线，未做基线对照」，
不得输出「无退化 / 通过」这类结论。

## 5. 非目标

- 不做周报调度、不发通知、不落库（调度与投递归 `tellurion-orchestration`）；
- 不填 P1d 的 champion 身份与基线值（父单 `CORE-V2-P1D-FREEZE-V1` ⏸）；
- 不改 `BacktestResponse` 冻结 DTO、不新增数据库列、不改 contracts；
- 不定义「退化到什么程度该停」的停机阈值（基线可用后另立口径）。
