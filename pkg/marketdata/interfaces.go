// data-engine 契约（K0 切片 2）—— 本文件只冻结接口，不含实现逻辑。
//
// 模块职责（蓝图 §5 data-engine 行）：数据入口唯一闸口。
//   - 回测：Snapshot(symbols, start, end) 一次性把整个回测窗口物化到
//     内存（底层即 Provider.BulkLoadOHLCV，1 次 / run），此后 VirtualClock
//     只在内存中推进，不再触碰数据源；
//   - 实盘：Subscribe(symbols) 建立推送订阅，feed → bar 聚合 → 发布
//     msgbus.TopicDataBar。
//
// ⚠️ 回测侧禁止 per-bar / per-day 取数（ADR-030 OBS-11 已登记为反模式：
// 在日循环内部发 HTTP、body 带整个股票池的完整 K 线——per-day 而非
// per-run，ADR-027 已判「应当删除，而不是优化」）。
// **Snapshot 是回测取数的唯一入口**：物化边界在 run 开始处，绝不在
// bar 循环内。这条是回测确定性与性能的共同前提。
//
// Provider（pkg/marketdata/provider.go，冻结、逐字不改）是数据源契约
// 入口：回测 = PG 快照源，实盘 = 推送 feed。
//
// 2026-12-15：K0 的 panic 契约 stub（SnapshotDataEngine / RealtimeDataEngine /
// PGProvider）已退役——core 的数据面唯一入口在 `tellurion-data`，这三个类型
// 零调用且无接线计划。接口本身（方法集与签名）仍由方法表达式守卫与反射
// 合规测试冻结，删除 stub 不改变契约。
package marketdata

import (
	"context"
	"time"

	"tellurion/pkg/domain"
)

// DataEngine 是数据入口的唯一闸口。策略 / 回测引擎 / 实盘引擎一律经本
// 接口取数，禁止直接持有 Provider 按 bar 查询。
//
// 方法语义（冻结）：
//   - Snapshot：回测专用。一次性返回 [start, end] 窗口内 symbols 的全量
//     OHLCV（按 symbol 索引）。返回前必须已物化完毕；调用方此后不得再
//     就同一窗口取数。窗口内缺数据的 symbol 直接缺席 map，不补零值
//     （fail-loud 优于静默填充）。
//   - Subscribe：实盘专用。建立 symbols 的推送订阅；返回后 bar 经
//     msgbus.TopicDataBar 逐根投递。在回测模式（VirtualClock）下调用
//     一律返回 error——回测没有推送语义。
//   - Provider：返回本引擎背后的数据源契约入口（回测=PG 快照源，
//     实盘=推送 feed），供需要原始 provider 能力的调用方（如基本面、
//     交易日历）显式取用。
type DataEngine interface {
	Snapshot(ctx context.Context, symbols []string, start, end time.Time) (map[string][]domain.OHLCV, error)
	Subscribe(ctx context.Context, symbols []string) error
	Provider() Provider
}

// ─── 契约 stub 已退役（2026-12-15，CORE-DEAD-CODE-CLEANUP-2026-12 第 5 件）──
//
// 原 `SnapshotDataEngine` / `RealtimeDataEngine` / `PGProvider` 三个 panic stub
// 在 core 内零调用、也没有接线计划：数据面唯一入口已迁 `tellurion-data`
// （SVC-CORE-DATA-RETIRE，2026-11-08），core 不再重建 PG 快照源或推送 feed。
// 它们原本承担的「方法集漂移即编译失败」职责由本文件的接口方法表达式守卫
// 与 `interfaces_compliance_test.go` 的反射断言承担，删除不降低护栏强度。

// ─── 编译期合规检查 + 方法存在性守卫 ────────────────────────────────
//
// 方法表达式守卫：从 DataEngine 删除任一方法，`DataEngine.<Method>` 即未定义，
// 本包 go build 直接编译失败——这是 K0 验收破坏验证的护栏。
var (
	_ func(DataEngine, context.Context, []string, time.Time, time.Time) (map[string][]domain.OHLCV, error) = DataEngine.Snapshot
	_ func(DataEngine, context.Context, []string) error                                                    = DataEngine.Subscribe
	_ func(DataEngine) Provider                                                                            = DataEngine.Provider
)
