# V-08 · E-V08-1 core 腿（HMM 在线推断消费：因果滤波 + 后验/熵/状态转移）

- 会话/任务：`CORE-V2-V08-HMM-CONSUMPTION`（2026-12-15）
- 设计 `I-V08.P3`（在线推断）与 `I-V08.P4`（消费）；验收 `E-V08-1`（滤波复现）；kit 依赖 `v0.9.0`（`statistics/process` 的 `FitHMM` / `Filter`）。
- 本会话文件域：`pkg/risk/{regime_filter.go,regime.go,manager.go,regime_hmm_test.go}`、
  `pkg/backtest/{engine.go,run_context.go,monitor_report.go,provenance.go}`、
  `pkg/backtest/state/monitor_report.go`、
  `pkg/backtest/{engine_hmm_wiring_test.go,hmm_provenance_test.go}`、
  `docs/{TASKS.md,openapi.yaml}`、`reports/v2/E-V08-1/`。
- **未改**：`pkg/risk/regime_routing.go` / `regime_pack_provenance.go`（纯映射腿，保持原样）；
  `tellurion-contracts`（参数包来源未裁决，新增快照族要动契约）。

## [T] 单测证据

- `E-V08-1`（core 腿）— 「特征只用历史窗、同一 asOf 两次推断逐位一致」+「后验进入生产判定」：
  `go test ./pkg/risk -run 'TestHMMConsumption|TestHMMUnavailable|TestHMMSession|TestHMMObservationsCausal' -count=1 -v`。
  - `TestHMMConsumption`：`AssessRegime` 必须给出可用 HMM（后验和为 1、长度 = 状态数、熵 ∈ [0,1]、
    自转移 ∈ (0,1) 且等于转移行对角、隐含停留 ≥ 1、窗口 60、kit 版本与 go.mod 一致）；趋势必须等于
    「规则 + OU 过滤」——HMM 不改写基线；同输入两次逐位一致。
  - `TestHMMUnavailable`：观测不足 / 价格非正 ⇒ `State=-1`、后验与转移为空、原因非空；第二次不可用
    不得沿用第一次的后验（无默认后验、无缓存）。
  - `TestHMMSession`：生产日循环的会话「每 `window/3` 观测重估一次」，重估次数 ≤ 上限且 > 0；
    同输入序列两个会话逐位一致；不可用时零重估。
  - `TestHMMObservationsCausal`：截断行情构造的观测 == 全量观测的历史前缀；同一 asOf 追加未来观测
    不改变推断。
- 接线腿（引擎日循环 → run 读面）：`SKIP_DB_TESTS=1 go test ./pkg/backtest -run 'TestEngineRecordsHMMObservation|TestHMMEstimateSummary|TestHMMEstimateProvenance' -count=1 -v`。
  `TestEngineRecordsHMMObservation` 用 90 天真 run（in-process RiskManager）证明日循环真的算了 HMM、
  写进观测并汇总到 `/monitor` 读面；另两条钉汇总语义（可用/不可用分天、Last = 最后一次可用）与身份校验
  （缺版本 / 不可用却带后验 ⇒ `hmm_provenance_invalid`）。
- 破坏验证（独立 worktree，五刀全红、逐字节还原复绿）：`reports/v2/E-V08-1/mutation.log`。

## [T] 未接线（能力可用、来源未裁决）

HMM **不改写** `Trend`：`V-08.P4` 把规则基线定为 fallback，HMM 上位要先过 `E-V08-3`（OOS 增益）；
analytics 的 regime study 今天只有合成夹具（adopted / keep_rules 两态），没有真实行情的 adopted 结论。
因此本单的消费口径是「算出来、带可用性与身份进读面」，不是「用后验覆盖仓位」。

参数包路由（`RegimeRoutingTable` → `Policy`/`manager` → run provenance）仍无装配来源：
快照里没有承载 packs 的规则族，新增一族属 `tellurion-contracts` 变更，按本单约束**停下不改**。
重开条件见 `reports/v2/COVERAGE.d/w5-v08-3-regime-routing.md` 与 `docs/TASKS.md` 该条目末尾。
