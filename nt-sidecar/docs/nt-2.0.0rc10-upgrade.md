# NT 2.0.0rc9 → rc10 升级记录与破坏性变更评估

- 日期：2026-12-15
- 对象：`nt-sidecar`（NautilusTrader 侧车）与它的三处 pin（`requirements.txt` / `Dockerfile` / `docker-compose.yml` 镜像 tag）+ README 版本口径
- 口径：先把 rc10 的 105 条破坏性变更**逐条**登记影响面，再改 pin，再跑测试 / API 探测 / 冒烟 / 载荷对拍。测不过照实写，不靠放宽断言过关。
- 上游同步：rc10 发布 2026-11-30；本单收口时上游已发 rc11（2026-12-14），**不在本单范围**（另立单，检查清单见 §8）。

---

## 0. 结论

| 项 | 结论 |
|---|---|
| 升级可行性 | **可升，零代码改动**。rc10 已在 PyPI 发布且未 yank，`cp313` / `cp314` / `cp315` 轮子齐备，`Requires-Python` 与 rc9 相同（`>=3.13,<3.16`）。 |
| 必须的前置 | 不变：Python ≥ 3.13（rc7 起无 `cp312` 轮子）。 |
| 真正打破我们的变更 | **0 条**。 |
| 触碰我们 API 面、实测无差异的变更 | **4 条**：`BacktestEngineConfig` 超时参数改名（我们一个都没传）、`OrderDeniedReason` 新增枚举（只当字符串读）、Python 回测报告 float 精度策略、float 时间换算改四舍五入。 |
| 其余 101 条 | 不适用（适配器面 / 存储面 / 期权面 / order book 面 / live 与执行恢复面 / 网络面；依据见 §3 判定码）。 |
| 数值等价性 | 同一份 catalog、同一批 RunSpec 下，rc9 与 rc10 侧车的**完整业务载荷逐字节相同**（`buy_and_hold` 与 `weight_replay` 两条腿，见 §4），差异只有每次运行随机的 `run_config_id`。 |
| 遗留尾巴 | §7 逐条列明（K15 `dualrun -gate` 双腿在 rc10 上重跑、`docker build` 镜像内版本、`export_bars.py` 真取数），每条都写清这轮为什么没做。 |

---

## 1. 事实基线

| 维度 | rc9（原 pin） | rc10（新 pin） |
|---|---|---|
| PyPI 发布 | 2026-11-10 | 2026-11-30 |
| `Requires-Python` | `>=3.13,<3.16` | `>=3.13,<3.16`（**未变**） |
| 轮子 | cp313 / cp314 / cp315 | cp313 / cp314 / cp315（**未变**） |
| 破坏性变更条数 | 89 条（rc9 单版，见 rc9 文档） | **105 条**（全部登记于 §3） |
| 发布说明其它段 | — | Enhancements 35 · Security 7 · Fixes 187 · Internal 92 · Docs 6 |

> 版本清单的判断口径同 rc9 文档 §1：**不要**用当前解释器上的 `pip index versions` 判断版本是否存在（它会按解释器过滤轮子；镜像源也可能落后）。以 PyPI JSON API 的 `releases["2.0.0rc10"]` 为准。

---

## 2. 取证方法与 rc9↔rc10 API 面对拍

```bash
# 1) 版本清单与 Python 门槛
curl -s https://pypi.org/pypi/nautilus_trader/json   # releases["2.0.0rc10"]：cp313/cp314/cp315，yanked=false

# 2) 逐条破坏性变更
curl -s -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/nautechsystems/nautilus_trader/releases/tags/v2.0.0rc10"

# 3) 两个干净 venv（Python 3.13.5，rc9 / rc10 各一）+ 同一份探测脚本
#    逐个 dump 本仓 import 面的签名，再 diff 两份输出
/tmp/venv-rc9/bin/python  probe.py > rc9.json
/tmp/venv-rc10/bin/python probe.py > rc10.json
diff -u rc9.json rc10.json
```

探测覆盖本仓实际用到的全部符号（`backtest` / `common` / `config` / `execution` / `model` / `persistence` / `trading` 七个面）。**两份输出唯一的差异**：

| 符号 | rc9 | rc10 | 本仓用法 |
|---|---|---|---|
| `config.BacktestEngineConfig` | `timeout_connection` / `timeout_reconciliation` / `timeout_portfolio` / `timeout_disconnection` / `delay_post_stop` / `timeout_shutdown` | 前四个改名 `*_secs`、`delay_post_stop` → `delay_post_stop_secs`、**删掉** `timeout_shutdown` | `engine.py:186` 只传 `logging=`，**一个超时参数都不传** ⇒ 无影响 |

其余全部相同，逐项实测：

| 我们用的 API | rc10 实测 |
|---|---|
| `BacktestDataConfig(data_type=Bar, catalog=DataCatalogConfig(path=…), instrument_id=…, bar_types=[…], start_time=…, end_time=…)` | 可用，签名与 rc9 逐字相同 |
| `BacktestVenueConfig(...)` / `BacktestRunConfig(...)` / `DataCatalogConfig(path=…)` / `LoggerConfig(stdout_level=…)` | 可用，签名与 rc9 逐字相同 |
| `ParquetDataCatalog(str(path))` + `instruments(instrument_ids=[...])` | 可用，**返回 `list[Equity]`**（不是 builder）——rc10 的 typed-query builder 变更（#66/#67）没有落到这个入口 |
| `Equity(...)` / `Price(12.345, precision=2)` → `12.35` / `Quantity.from_int` / `Currency.from_str` / `Symbol` / `InstrumentId.from_str` / `Venue` / `BarType.from_str` / `Bar(...)` | 全部可用，行为与 rc9 相同 |
| `MakerTakerFeeModel(maker_rate=Decimal, taker_rate=Decimal)` / `FeeModel.get_commission` | 签名未变 |
| `BacktestNode.build / add_strategy / run / dispose / generate_fills_report / generate_account_report / get_engine_portfolio` | 全部存在，签名未变 |
| `BacktestResult.stats_returns / stats_pnls / stats_general / total_orders / total_positions / iterations / run_config_id` | 全部存在 |
| `BacktestRunConfig.raise_exception` / `dispose_on_completion` 默认值 | 两版都是 `None`（失败 run 的跳过策略默认值未变） |
| `Portfolio.equity(venue)` | `{Currency: Money}`，`Money.as_double()` 取数（`_parse_money` 未变） |

> `python:3.13-slim` 镜像内的版本自报：本单在宿主 venv 上取到 `2.0.0rc10 / 3.13.5`；镜像内版本未取（本机无 docker，见 §7）。

---

## 3. 破坏性变更逐条影响登记（rc10，105 条）

判定词表：**命中（已实测）** = 触碰我们的 API 面且已用测试 / 载荷对拍证明无影响；**命中（无需改）** = 触碰但现状即满足；**不适用** = 该子系统本仓零使用（括号里是复用的判定码）。

判定码（可机械复核）：

- **A** 适配器面 —— `grep -rn "nautilus_trader.adapters" nt-sidecar/` → 0 命中，只 import `backtest` / `common` / `config` / `execution` / `model` / `persistence` / `trading`。
- **S** 存储面 —— 服务零 Redis/Postgres 客户端（`psycopg` 只被离线工具 `tools/export_bars.py` 使用；ADR-031 D5 禁止服务连库）。
- **O** 期权 / Greeks 面 —— 本仓无相关代码。
- **B** order book 面 —— catalog 只有 `data/bars` 与 `data/equity`，无 book / delta 数据。
- **L** live / 执行恢复面 —— 本仓只跑 `BacktestNode` 离线回放，不用 `LiveNode`、不下撤改单、不做对账。
- **N** 网络面 —— sidecar 不出网。
- **C** cache 面 —— 不构造 `CacheConfig`，不用外部 cache DB（`BacktestEngineConfig` 默认）。

| # | 变更（原文摘要） | 影响判定 |
|---|---|---|
| 1 | Removed `ProxyKind`; parse proxy URLs with `ProxyTarget::parse` | 不适用（N） |
| 2 | Removed `nautilus_cryptography::signing` and Python `nautilus_trader.cryptography` | 不适用（A） |
| 3 | Removed `nautilus-cryptography` features `python`, `extension-module` | 不适用（A）· 用官方 wheel 默认特性 |
| 4 | Removed `with_delay_shutdown_secs` from `LiveNodeBuilder` | 不适用（L） |
| 5 | Removed `LiveNodeConfig.timeout_shutdown` / `timeout_shutdown_secs` / `NautilusKernelConfig::timeout_shutdown` | 不适用（L） |
| 6 | Removed blockchain cache `toggle_performance_settings` / `toggle_perf_sync_settings` | 不适用（A） |
| 7 | Removed `nautilus blockchain` CLI and `defi` feature | 不适用（A） |
| 8 | Removed Bybit `api_key` getters | 不适用（A） |
| 9 | Removed OKX spot margin position reports from `spotInUseAmt` | 不适用（A） |
| 10 | Removed `OKXHttpClient::request_spot_margin_position_reports` | 不适用（A） |
| 11 | Renamed `CacheConfig.tick_capacity` → `data_capacity` | 不适用（C） |
| 12 | Renamed `ParquetDataCatalog` `quote_ticks`/`trade_ticks` queries → `quotes`/`trades` | 不适用 · 只调 `instruments()` 与 `write_instruments`/`write_bars`（两版都没有 Python `bars()`/`quotes()`/`trades()` 方法，实测） |
| 13 | Renamed Python `ParquetDataCatalog` `*_quote_ticks`/`*_trade_ticks` methods | 不适用 · 同上 |
| 14 | Renamed `LiveNodeBuilder` timeout setters to end in `_secs` | 不适用（L） |
| 15 | Renamed Binance `instrument_refresh_interval_secs` | 不适用（A） |
| 16 | Changed `Position` layout; `PositionReplayEvents` | 不适用 · 不构造 `Position`（只读 fills/account 报告） |
| 17 | Changed `Position` literals to require `allows_negative_price` | 不适用 · 同上 |
| 18 | Changed `PortfolioSnapshot` literals to require `is_registration` | 不适用 · 不构造快照；`equity(venue)` 读面未变（实测） |
| 19 | Changed `LiveNode` to allow one instance per process | 不适用（L） |
| 20 | Changed repeat option-chain subscribes to no-ops | 不适用（O） |
| 21 | Changed `UnsubscribeOptionChain` literals | 不适用（O） |
| 22 | Changed option chains to require supported `greeks_convention` | 不适用（O） |
| 23 | Changed option-chain Greeks feeds to use default convention coverage | 不适用（O） |
| 24 | Changed delta chains to keep up to 42 discovery contracts | 不适用（O） |
| 25 | Changed `OptionContract` / `CryptoOption` literals | 不适用（O） |
| 26 | Changed simulated option expiry fields | 不适用（O） |
| 27 | Changed option fee pricing (needs underlying / Greeks) | 不适用（O） |
| 28 | Changed capped linear option fees currency match | 不适用（O） |
| 29 | Changed PostgreSQL option columns; run `nautilus database init` | 不适用（S） |
| 30 | Changed PostgreSQL cache startup to require `instrument.premium_style` | 不适用（S） |
| 31 | Changed PostgreSQL cache startup to require `betting_instrument` | 不适用（S） |
| 32 | Changed PostgreSQL OMS recovery `UNSPECIFIED` for legacy positions | 不适用（S） |
| 33 | Changed PostgreSQL `Cache::add` to persist per trader | 不适用（S） |
| 34 | Changed Redis cache startup / PostgreSQL bulk loads to fail on unreadable records | 不适用（S） |
| 35 | Changed `purge_from_database` to purge Redis account events | 不适用（S） |
| 36 | Changed Redis account writes to require `LRANGE` | 不适用（S） |
| 37 | Changed Redis `DatabaseOperation` to include `PurgeAccountEvents` | 不适用（S） |
| 38 | Changed Redis `DatabaseOperation::Flush` signature | 不适用（S） |
| 39 | Changed `Cache::add` to reject reserved `position_oms:` prefix | 不适用（C） |
| 40 | Changed `Cache::add_order` to reject venue order ID conflicts | 不适用（C） |
| 41 | Changed `BinaryOption` Parquet writes to require registered tick schemes | 不适用（O） |
| 42 | Changed `TickSchemeError` with `TicksNotIncreasing` | 不适用 · 不匹配 tick 错误枚举 |
| 43 | Changed `OptionValuationError` with `UnsupportedConvention` | 不适用（O） |
| 44 | Changed `InstrumentCloseType` with `Settlement` | 不适用 · 只读 fills/account 报告，不匹配该枚举 |
| 45 | Changed local Greeks / implied forwards to reject inverse and mixed-currency | 不适用（O） |
| 46 | Changed `GreeksCalculator::cache_futures_spread` | 不适用（O） |
| 47 | Changed local option valuation to require currency evidence | 不适用（O） |
| 48 | Changed `OrderDeniedReason` / `OrderDeniedCode` with `MarketExitInProgress` | **命中（已实测）** · `weight_replay.py:263` 只把 `event.reason` 当字符串记录，不按枚举分支；108 测试腿全绿 |
| 49 | Changed `ExecutionAlgorithmConfig` literals (`use_hyphens_in_client_order_ids`) | 不适用 · 不用执行算法 |
| 50 | Changed Python `ExecutionAlgorithmConfig` argument order | 不适用 · 同上 |
| 51 | Changed `SimulatedExchange::process_liquidations` to return `Result` | 不适用 · Rust 内部调用面；Python 走 `BacktestNode.run()` |
| 52 | Changed Python `PortfolioAnalyzer.add_positions` to raise at precision 17/18 | 不适用 · 不调 `add_positions`（只 `get_engine_portfolio().equity()`） |
| 53 | Changed Python backtest reporting to raise on unsupported float precision; `BacktestNode` skips failed runs by default | **命中（已实测）** · 只用默认 float 精度、单 `run_config`；rc10 两腿 `completed`、无跳过；`raise_exception` 默认值两版相同（`None`），失败仍落到 `results` 空 → 本仓显式 `SidecarError` |
| 54 | Changed float time conversions and `UnixNanos` float-second parsing to round to nearest | **命中（已实测）** · bar 的 `ts_event/ts_init` 由 export 工具写整数 ns，回放路径不经过 float 秒解析；载荷逐字节相同（§4） |
| 55 | Changed `submission_recovery_policy` default to `RetainUnresolved` | 不适用（L） |
| 56 | Changed pending cancel/update timeouts to restore orders | 不适用（L） |
| 57 | Changed open-only checks to query missing orders | 不适用（L） |
| 58 | Changed PostgreSQL account state storage to preserve `info` | 不适用（S） |
| 59 | Changed WebSocket SOCKS `proxy_url` to return an error | 不适用（N） |
| 60 | Changed followed HTTP redirects to fail on HTTPS→HTTP downgrades | 不适用（N） |
| 61 | Changed cross-origin redirects to drop custom headers | 不适用（N） |
| 62 | Changed book delta start snapshots to exclude deltas at/after `start` | 不适用（B） |
| 63 | Changed book delta requests to fail when a source leaves an event open | 不适用（B） |
| 64 | Changed book delta requests to fail when start snapshot cannot be rebuilt | 不适用（B） |
| 65 | Changed time-range book delta requests to rebuild first window only | 不适用（B） |
| 66 | Changed `ParquetDataCatalog::query` to a builder + `execute()` | 不适用 · Rust 面；Python 侧本仓只调 `instruments()`（实测仍返回 list） |
| 67 | Changed typed queries such as `bars()` to return a builder | 不适用 · 两版 Python `ParquetDataCatalog` 都没有 `bars()` 方法；`instruments()` 两版都直接返回 `list`（实测） |
| 68 | Changed `ParquetDataCatalog::from_uri` to take `impl AsRef<Path>` | 不适用 · Rust 面；Python 走 `ParquetDataCatalog(str(path))` |
| 69 | Changed Architect AX derived `cid` values | 不适用（A） |
| 70 | Changed `BinanceDataClientConfig` to require `use_usdm_raw_trades` | 不适用（A） |
| 71 | Changed `BinanceFuturesTradeMsg` to require `trade_type` | 不适用（A） |
| 72 | Changed `HypersyncLog` / `transform_hypersync_block` | 不适用（A） |
| 73 | Changed `BybitExecutionClientConfig` literals (`load_ids`) | 不适用（A） |
| 74 | Changed Bybit HTTP reports to fail on uncached instruments | 不适用（A） |
| 75 | Changed Bybit `use_ws_execution_fast` to reject Option product | 不适用（A） |
| 76 | Changed Python `CoinApiDataLoader` history to tz-aware `datetime` | 不适用（A） |
| 77 | Changed `CoinbaseDataClientConfig` to require `book_snapshot_timeout_secs` | 不适用（A） |
| 78 | Changed Databento/IB share-class stock IDs to use a space | 不适用（A） |
| 79 | Changed Databento generic loader bounds to `dbn::v3::HasRType` | 不适用（A） |
| 80 | Changed Databento GLBX to skip futures without multipliers | 不适用（A） |
| 81 | Changed Python `FinFeedDataLoader` history to tz-aware `datetime` | 不适用（A） |
| 82 | Changed `FinFeedHttpConfig` literals (`kalshi_metadata_url`) | 不适用（A） |
| 83 | Changed FinFeed HTTP errors with `KalshiMetadata` | 不适用（A） |
| 84 | Changed `KalshiExecutionClientConfig` literals (`subaccount`) | 不适用（A） |
| 85 | Changed `KalshiHttpClient::amend_order`/`decrease_order` signature | 不适用（A） |
| 86 | Changed Kalshi `collect_snapshot` signature | 不适用（A） |
| 87 | Changed `FuturesEditOrderResponse` literals and reads | 不适用（A） |
| 88 | Changed `KrakenSpotHttpClient::modify_order` to return `Result<Option<VenueOrderId>>` | 不适用（A） |
| 89 | Changed `KrakenDataClientConfig` literals (`book_snapshot_timeout_secs`) | 不适用（A） |
| 90 | Changed `KrakenWsOrderResponse.result` | 不适用（A） |
| 91 | Changed `KrakenWsExecutionData` literals | 不适用（A） |
| 92 | Changed Kraken Spot checksum recovery | 不适用（A） |
| 93 | Changed order IDs in Kraken Spot L3 books | 不适用（A） |
| 94 | Changed Lighter derived `client_order_index` | 不适用（A） |
| 95 | Changed Lighter `TryFrom<LighterTradeType>` | 不适用（A） |
| 96 | Changed Lighter position/asset frame literals | 不适用（A） |
| 97 | Changed Lighter venue enums | 不适用（A） |
| 98 | Changed `LighterMarketConfig` literals | 不适用（A） |
| 99 | Changed Lighter `fresh_k` to return `Result` | 不适用（A） |
| 100 | Changed Lighter `PrivateKey::sign` to return `Result` | 不适用（A） |
| 101 | Changed Lighter `AuthTokenError` | 不适用（A） |
| 102 | Changed OKX algo order models to require chase fields | 不适用（A） |
| 103 | Changed `OKXAlgoOrderMsg::advance_ord_type` | 不适用（A） |
| 104 | Changed `OKXExecutionClientConfig` literals | 不适用（A） |
| 105 | Changed Polymarket `UserWsMessage` with `AutoRedeem` | 不适用（A） |

**统计**：不适用 101 条 · 命中（已实测）4 条 · 命中（无需改）0 条 · **真正要改代码的 0 条**。

---

## 4. rc9 ↔ rc10 等价性证据

同一份 catalog、同一批 RunSpec，分别在 rc9（`/tmp/venv-rc9`，Python 3.13.5）与 rc10（`/tmp/venv-rc10`，Python 3.13.5）上跑 `sidecar.engine.run_backtest`，比较**完整业务载荷**（`status` / 指标 / `trades` / `equity_curve` / `nt_stats`）。

catalog 由确定性构造（2 标的 × 2024 全年交易日，md5 式固定随机源、2 位小数价、200 万股/日），两条腿与 K15 门用的策略一致：

| 用例 | 指标 | rc9 | rc10 | 相同 |
|---|---|---|---|---|
| `buy_and_hold`，`000001.SZ`+`600000.SH`，2024-01-02→2024-12-31 | `total_return` | 0.0136 | 0.0136 | ✅ |
| | `sharpe_ratio` | 0.39488508359984853 | 0.39488508359984853 | ✅ |
| | `sortino_ratio` | 0.5720670942313631 | 0.5720670942313631 | ✅ |
| | `total_orders` / `total_positions` / `iterations` | 2 / 2 / 522 | 2 / 2 / 522 | ✅ |
| | 期末净值 `nt_end_equity` | 1013600.0 | 1013600.0 | ✅ |
| | `trades` / `equity_curve` 行数 | 2 / 261 | 2 / 261 | ✅ **逐字节** |
| `weight_replay`，同池 + 6 条 caller 权重行 | `total_return` | 0.03153191000000003 | 0.03153191000000003 | ✅ |
| | `sharpe_ratio` / `sortino_ratio` | 0.4045023340951251 / 0.5887538547026759 | 同左 | ✅ |
| | `total_orders` / `total_positions` / `iterations` | 464 / 2 / 522 | 464 / 2 / 522 | ✅ |
| | 期末净值 `nt_end_equity` | 1031531.91 | 1031531.91 | ✅ |
| | `trades` / `equity_curve` 行数 | 464 / 261 | 464 / 261 | ✅ **逐字节** |

**整段业务 JSON 在归一化唯一的随机字段 `run_config_id` 后逐字节相等**（12 万字符，`json.dumps(sort_keys=True)` 对比）。也就是说 rc10 的 105 条破坏性变更里，没有一条改变我们路径上的数值或报文形状。

> 结论边界：这只证明「**侧车口径**在 rc9↔rc10 之间没有变化」，不替代 K15 对齐门本身（Go 内核 ↔ 侧车的真双跑）。门的复验见台账 `CORE-NT-K15-RERUN-RC10` 的 5b 记录。

---

## 5. 本次改了什么

| 文件 | 改动 |
|---|---|
| `nt-sidecar/requirements.txt` | `nautilus_trader==2.0.0rc9` → `==2.0.0rc10`；Python 区间注释同步 rc10 的 `>=3.13,<3.16` |
| `nt-sidecar/Dockerfile` | 版本注释改 rc10（`FROM python:3.13-slim` 不变，rc10 仍支持 3.13） |
| `docker-compose.yml` | `tellurion/nt-sidecar:2.0.0rc9` → `:2.0.0rc10` |
| `nt-sidecar/README.md` | 前置版本、pin 说明、版本历史（rc9→rc10）与本文指针 |
| `nt-sidecar/sidecar/engine.py` | 两处 `Money` / `equity` 注释的版本标注改 rc10 实测；`catalog_path` 失效注释补 rc10 |
| `nt-sidecar/docs/nt-2.0.0rc10-upgrade.md` | 本文 |

**代码零改动**：rc10 没有触碰本仓的 import 面（§2 / §3）。不为「看起来做了适配」而改代码。

---

## 6. 验收记录（真实输出）

本轮环境：Linux sandbox，Python **3.13.5**，无 docker（见 §7），无既有 catalog（用确定性合成 catalog）。

**① 全量单测**（`nt-sidecar/` 根，按 CI 同参 `-B` + `PYTHONDONTWRITEBYTECODE=1`）：

```
$ python -B -m unittest discover -s tests -t .
Ran 108 tests in 2.203s

OK (skipped=1)
```

跳过的那 1 条是 `tests.test_k15r1_fees.FillReportFeeRegressionTest.test_fills_report_commission_is_full_fee_schedule`，原因是 `nt-sidecar/catalog` 生成物缺失（QT-61 已登记的显式 skip，与 rc10 无关）。

**② 侧车进程自报版本 + `/healthz`**：

```
$ python -c "import nautilus_trader,sys;print(nautilus_trader.__version__, sys.version.split()[0])"
2.0.0rc10 3.13.5

$ python -m sidecar --host 127.0.0.1 --port 9199 --catalog /tmp/nt-catalog-rc10 &
$ curl -s http://127.0.0.1:9199/healthz
{"status": "ok", "kernel": "nautilus"}
```

**③ HTTP 冒烟（真跑一次回测）**：

```
$ curl -s -X POST http://127.0.0.1:9199/v1/backtest -H 'Content-Type: application/json' \
    -d '{"strategy":"buy_and_hold","stock_pool":["000001.SZ","600000.SH"],
         "start_date":"2024-01-02","end_date":"2024-12-31",
         "kernel":"nautilus","fill_timing":"same_close"}'
200 · status=completed · total_return=0.0136 · sharpe=0.39488508359984853
    · orders=2 · positions=2 · trades=2 · equity_points=261 · nt_end_equity=1013600.0
```

**④ rc9↔rc10 载荷对拍**：见 §4（归一化 `run_config_id` 后逐字节相同）。

**⑤ API 面 diff**：`diff -u probe-rc9.json probe-rc10.json` 唯一差异是 `BacktestEngineConfig` 的超时参数名（本仓不传）。

---

## 7. 未覆盖项（如实，不标通过）

| 项 | 状态 | 为什么这轮不做 / 风险有多大 |
|---|---|---|
| `docker build` 与镜像内版本自报 | **未跑** | 本沙箱无 docker（`docker: command not found`）。Dockerfile 只改注释，`FROM python:3.13-slim` 与 rc9 相同；rc10 的 `Requires-Python` 与轮子覆盖 3.13，故镜像可构建的判据与 rc9 同源。**镜像内 `2.0.0rc10 / 3.13.x` 这一条本轮没有证据**，由下一次有 docker 的环境或 CI 镜像构建腿补。 |
| `tools/export_bars.py` 真取数（PG → catalog） | **未跑** | 需要 Postgres + `market.ohlcv_daily_qfq`；且重导会改写 gitignore 的运行产物 `catalog/`。rc10 未改 `write_bars`/`write_instruments`（§2 实测签名相同），写入路径由 `test_k14_replay` 覆盖并全绿。 |
| compose 的 `network host` 容器形态 | **未跑** | 与版本无关的既有约束（ADR-031 D5 回环绑定；README 已写明 Windows 走宿主 `python -m sidecar`）。 |
| K15 `dualrun -gate` 双腿 | 见台账 `CORE-NT-K15-RERUN-RC10` 5b 记录 | 这是本单的下一步，不在升级文档里下结论。 |
| 上游 rc11（2026-12-14 发布） | **不在本单** | 本单按台账锁 rc10；rc11 另立单，用 §8 同一清单。 |

---

## 8. 下一次升级的检查清单（复用本文方法）

1. PyPI JSON API 看 `releases[<ver>]` 的轮子与 `Requires-Python`；**不要**用当前解释器上的 `pip index versions`（会按解释器过滤），也不要相信可能落后的镜像源 —— 装不上时用 `--index-url https://pypi.org/simple` 直连核对。
2. GitHub Releases API 抓该 tag 的 `### Breaking Changes` 段，逐条对照本仓 import 面（`backtest` / `common` / `config` / `execution` / `model` / `persistence` / `trading`）。
3. 在**目标 Python 版本的干净 venv** 里装新 pin，dump 本仓 import 面签名并与上一版 `diff`（§2 的探测脚本即模板）。
4. 先只换依赖、不改代码跑测试，把红点逐个归因。
5. 改完再跑测试 + 服务冒烟；用**同一 catalog、同一 RunSpec** 与上一版做载荷逐字节对比（`trades` + `equity_curve` 最关键，唯一允许的差异是随机 `run_config_id`）。
6. pin 三处（`requirements.txt` / `Dockerfile` 注释 / `docker-compose.yml` 镜像 tag）与 README 的版本口径必须同批改。
7. 有 docker 时补 `docker build` + 镜像内版本自报。
