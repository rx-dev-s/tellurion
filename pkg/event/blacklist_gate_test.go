package event

// E-V31-3（I-V31.P5）在**事件内核**上的判据。
//
// 为什么需要本文件：名单 PIT 此前只挂在日频 legacy engine 上，而
// `engine.authority_phase: k3_after` 下同步 / 批量 / walk-forward 的唯一权威
// 执行内核是事件内核 —— 生产路径上等于没有这道门。QA 真栈 2026-12-17 实测三条
// 判据全失败（公告后仍买入、as_of 晚于首回放日的 run 仍 completed、公告时间
// 回灌后仍成交）。本文件钉住修复后的四条口径：
//
//  1. 公告前放行、公告后同一标的拒绝开仓（不成交 + `Open skipped` 日志）；
//  2. 首回放日早于名单 as_of ⇒ run 失败（事后名单不得回灌），不静默完成；
//  3. 公告时间回灌会改变结果 —— 同一份 bar / 信号，公告提前即不再成交
//     （证明判定真的读了公告时间，而不是恒放行）；
//  4. 判据走 `Kernel.RunBacktest`（生产 `EngineRunner` 入口），而不只是
//     `RunDaily` 这个内部函数。

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
	cengine "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/risk"
)

const eventBlacklistSymbol = "600000.SH"

// eventBlacklistView 造一份只拦 `eventBlacklistSymbol` 的名单视图。
// `asOf` 是名单快照时点；`announce` / `effective` 是条目公告与生效时间。
func eventBlacklistView(t *testing.T, asOf, announce, effective time.Time) *risk.BlacklistPIT {
	t.Helper()
	list := risk.BlacklistList{
		ListID: "gov-event-e2e",
		Entries: []risk.BlacklistEntry{{
			Symbol:        eventBlacklistSymbol,
			Reason:        "event kernel governance block",
			Source:        "csrc",
			AnnounceTime:  announce,
			EffectiveFrom: effective,
			ExpiresAt:     effective.AddDate(0, 1, 0),
			Status:        risk.BlacklistStatusActive,
		}},
	}
	view, err := risk.NewBlacklistPIT(asOf, list)
	require.NoError(t, err)
	return view
}

// eventBlacklistBars 造三段平盘日线（首日由 `start` 决定）。
func eventBlacklistBars(t *testing.T, start time.Time) []market.MarketBar {
	t.Helper()
	return []market.MarketBar{
		mkK1Bar(t, start.UnixMilli(), eventBlacklistSymbol, 10, 1e9),
		mkK1Bar(t, start.AddDate(0, 0, 1).UnixMilli(), eventBlacklistSymbol, 10, 1e9),
		mkK1Bar(t, start.AddDate(0, 0, 2).UnixMilli(), eventBlacklistSymbol, 10, 1e9),
	}
}

// eventBlacklistSignals 让标的从首日起持有 90% 权重。
func eventBlacklistSignals(start time.Time) []cengine.SignalWeight {
	return []cengine.SignalWeight{{
		Symbol: eventBlacklistSymbol, Weight: 0.9, AsOf: start.Format("2006-01-02"),
	}}
}

func TestEventKernelBlacklistGate(t *testing.T) {
	start := time.Date(2026, 11, 11, 0, 0, 0, 0, time.UTC)
	bars := eventBlacklistBars(t, start)
	signals := eventBlacklistSignals(start)

	t.Run("公告前放行：首次买入发生在公告之前", func(t *testing.T) {
		var buf bytes.Buffer
		logger := zerolog.New(&buf)
		cfg := DailyConfig{
			InitialCapital: 1_000_000,
			// 名单快照在窗口之前；条目 11-12 才公告、才生效 ⇒ 11-11 的买入必须放行。
			Blacklist: eventBlacklistView(t, start.AddDate(0, 0, -1), start.AddDate(0, 0, 1), start.AddDate(0, 0, 1)),
			Logger:    &logger,
		}
		res, err := RunDaily(bars, signals, cfg)
		require.NoError(t, err)
		require.NotEmpty(t, res.Trades, "公告之前的开仓必须成交（同一把 PIT 尺子）")
		assert.Equal(t, start, res.Trades[0].Timestamp.UTC(),
			"首次成交应发生在公告前的那一天")
	})

	t.Run("公告后拦截：不成交 + Open skipped 日志", func(t *testing.T) {
		var buf bytes.Buffer
		logger := zerolog.New(&buf)
		cfg := DailyConfig{
			InitialCapital: 1_000_000,
			// 公告与生效都在窗口之前 ⇒ 窗口内每一天的开仓都必须被拦。
			Blacklist: eventBlacklistView(t, start.AddDate(0, 0, -10), start.AddDate(0, 0, -6), start.AddDate(0, 0, -6)),
			Logger:    &logger,
		}
		res, err := RunDaily(bars, signals, cfg)
		require.NoError(t, err, "被拒的是开仓，不是 run")
		assert.Empty(t, res.Trades, "名单生效窗口内的开仓不得成交")
		assert.Zero(t, res.Fills)
		assert.Contains(t, buf.String(), "Open skipped: symbol blocked by governance blacklist",
			"拦截必须留日志（QA 判据口径：Open skipped ... blacklist）")
		assert.Contains(t, buf.String(), eventBlacklistSymbol)
	})

	t.Run("公告时间回灌会改变结果", func(t *testing.T) {
		buyDay := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
		replayBars := eventBlacklistBars(t, buyDay)
		replaySignals := eventBlacklistSignals(buyDay)
		asOf := buyDay.AddDate(0, 0, -2)

		// 公告在买入日之后 ⇒ 买入日不可见 ⇒ 成交。
		late := eventBlacklistView(t, asOf, buyDay.AddDate(0, 0, 1), buyDay.AddDate(0, 0, 1))
		lateRes, err := RunDaily(replayBars, replaySignals, DailyConfig{InitialCapital: 1_000_000, Blacklist: late})
		require.NoError(t, err)
		require.NotEmpty(t, lateRes.Trades, "公告尚未发生时买入必须成交")

		// 把公告时间回灌到买入日之前 ⇒ 同一天的买入必须被拦 ⇒ 结果改变。
		early := eventBlacklistView(t, asOf, buyDay.AddDate(0, 0, -1), buyDay.AddDate(0, 0, -1))
		earlyRes, err := RunDaily(replayBars, replaySignals, DailyConfig{InitialCapital: 1_000_000, Blacklist: early})
		require.NoError(t, err)
		assert.Empty(t, earlyRes.Trades, "公告回灌到买入日之前 ⇒ 同一笔买入不得成交")
		assert.NotEqual(t, lateRes.Digest, earlyRes.Digest,
			"公告时间必须真的参与判定：回灌前后结果不得相同")
	})

	t.Run("首回放日早于名单 as_of ⇒ run 失败", func(t *testing.T) {
		cfg := DailyConfig{
			InitialCapital: 1_000_000,
			// as_of 落在窗口中间：11-15 才成立的名单不能拿来判 11-11 的决策。
			Blacklist: eventBlacklistView(t, start.AddDate(0, 0, 4), start.AddDate(0, 0, 4), start.AddDate(0, 0, 4)),
		}
		_, err := RunDaily(bars, signals, cfg)
		require.Error(t, err, "事后名单回灌必须让 run 失败，而不是按它拦截")
		assert.Contains(t, err.Error(), "事后名单不得回灌")
		assert.Contains(t, err.Error(), "2026-11-11", "错误必须点名首个回放日")
	})
}

// TestEventKernelRunBacktestHonoursBlacklist 走生产入口 `Kernel.RunBacktest`
// （`contracts.EngineRunner`）：证明闸门在**可路由 / 权威的内核**上生效，
// 而不是只存在于一个内部推进函数里。
func TestEventKernelRunBacktestHonoursBlacklist(t *testing.T) {
	bars := k1Bars(t)
	signals := k1Signals()
	firstDay := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	req := cengine.BacktestRequest{
		Strategy:       WeightReplayStrategy,
		InitialCapital: 100000,
		StartDate:      "2026-09-01",
		EndDate:        "2026-09-03",
		Signals:        signals,
		RunID:          "ev31-blacklist-kernel",
	}

	t.Run("未接线：同一请求正常成交（对照组）", func(t *testing.T) {
		k := NewKernel(fakeBarSource{bars: bars}, KernelConfig{})
		resp, err := k.RunBacktest(context.Background(), req)
		require.NoError(t, err)
		assert.NotEmpty(t, resp.Trades, "对照组未接线时必须成交")
	})

	t.Run("公告已生效：事件内核不成交", func(t *testing.T) {
		var buf bytes.Buffer
		logger := zerolog.New(&buf)
		k := NewKernel(fakeBarSource{bars: bars}, KernelConfig{
			Blacklist: eventBlacklistView(t, firstDay.AddDate(0, 0, -5), firstDay.AddDate(0, 0, -5), firstDay.AddDate(0, 0, -5)),
			Logger:    &logger,
		})
		resp, err := k.RunBacktest(context.Background(), req)
		require.NoError(t, err)
		assert.Empty(t, resp.Trades, "名单生效窗口内事件内核不得成交")
		assert.Zero(t, resp.TotalTrades)
		assert.Contains(t, buf.String(), "Open skipped: symbol blocked by governance blacklist")
	})

	t.Run("as_of 晚于首回放日：内核入口直接失败", func(t *testing.T) {
		k := NewKernel(fakeBarSource{bars: bars}, KernelConfig{
			Blacklist: eventBlacklistView(t, firstDay.AddDate(0, 0, 1), firstDay.AddDate(0, 0, 1), firstDay.AddDate(0, 0, 1)),
		})
		_, err := k.RunBacktest(context.Background(), req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "事后名单不得回灌")
	})
}
