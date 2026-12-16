package risk

// A 路线判据：隔夜降级决策落到执行期的单票权重上限
// （CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）。
//
// 覆盖：降级生效 / halt 拒新开仓且卖出放行 / 重放不二次收紧 / 跨日恢复 /
// 与快照热刷新互不覆盖 / 非法与过期决策被拒 / 并发换出无数据竞争。

import (
	"context"
	"sync"
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/domain"
)

// overnightTestNow 是一个固定在工作日盘中的时钟（CST）。
func overnightTestNow() time.Time {
	return time.Date(2026, 12, 17, 9, 30, 0, 0, tradingDayZone)
}

// overnightTestGate 构造一个 base=10% 的裁决闸门，并把时钟固定到测试时点。
func overnightTestGate(t *testing.T) *StandardRiskEngine {
	t.Helper()
	engine, err := NewStandardRiskEngine(gatePolicy(), &fakePortfolio{
		view:   AccountView{Equity: 1_000_000},
		prices: map[string]float64{"000001.SZ": 10},
	}, nil)
	require.NoError(t, err)
	now := overnightTestNow()
	engine.now = func() time.Time { return now }
	return engine
}

// degradeLimit 构造一份合法的 degrade / halt 覆盖层。
func degradeLimit(posture string, multiplier float64, day string) OvernightLimit {
	return OvernightLimit{
		JobKind:             "preopen",
		TradingDay:          day,
		Posture:             posture,
		CapMultiplier:       multiplier,
		ThresholdSetVersion: "tsv-2026-12",
		TriggeredBy:         "preopen-job",
		RecordedAt:          overnightTestNow().Add(-time.Hour),
	}
}

// sellIntent 构造一笔卖出（减仓），卖出不受权重闸门限制。
func sellIntent(symbol string, qty float64) OrderIntent {
	return OrderIntent{
		OrderID:    "ord-sell",
		RunID:      "run-1",
		DecisionID: "6f1b0c2d3e4f5a6b7c8d9e0f1a2b3c4d",
		Symbol:     symbol,
		Side:       cdom.DirectionClose,
		OrderType:  domain.OrderTypeLimit,
		Qty:        qty,
		Price:      10,
		Ts:         overnightTestNow(),
	}
}

func TestOvernightLimit_DegradeCapsBuyWeightAndAllowsSell(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(
		OvernightConservativeDegrade, 0.5, TradingDayOf(overnightTestNow()))))

	// base 10% × 0.5 = 5%：6% 权重（6000 股 × 10 元）被拒，4% 放行。
	over, err := engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 6_000, 10))
	require.NoError(t, err)
	assert.False(t, over.Allowed, "降级后 6%% 权重的买单必须被拒")
	assert.Equal(t, string(GateOrderPositionWeight), over.Gate)
	assert.Contains(t, over.Reason, "max 5.0000%", "拒绝原因必须用降级后的上限")

	under, err := engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 4_000, 10))
	require.NoError(t, err)
	assert.True(t, under.Allowed, "降级后 4%% 权重的买单必须放行：%s", under.Reason)

	sell, err := engine.CheckOrder(context.Background(), sellIntent("000001.SZ", 6_000))
	require.NoError(t, err)
	assert.True(t, sell.Allowed, "卖出 / 保护性减仓不受降级影响：%s", sell.Reason)
}

func TestOvernightLimit_HaltRejectsAllNewBuys_AllowsSell(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	base := engine.Policy().Config.MaxPositionWeight
	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(
		OvernightConservativeHalt, 0, TradingDayOf(overnightTestNow()))))

	// 哪怕只有 0.1% 权重，halt 当天也不许新开仓。
	buy, err := engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 100, 10))
	require.NoError(t, err)
	assert.False(t, buy.Allowed, "halt 当天所有买单都必须被拒")
	assert.Equal(t, string(GateOrderPositionWeight), buy.Gate)
	assert.Contains(t, buy.Reason, "overnight_halt", "拒绝原因必须点名 halt 而不是暗示快照配了 0")

	sell, err := engine.CheckOrder(context.Background(), sellIntent("000001.SZ", 1_000))
	require.NoError(t, err)
	assert.True(t, sell.Allowed, "halt 不得阻止保护性减仓：%s", sell.Reason)

	// 0 只存在于覆盖层；Policy 的 (0,1] 定义没被改坏。
	assert.Equal(t, base, engine.Policy().Config.MaxPositionWeight,
		"halt 不得把 0 写进 Policy.MaxPositionWeight（Policy.Validate 要求 (0,1]）")
}

func TestOvernightLimit_ReplayDoesNotCompound(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	limit := degradeLimit(OvernightConservativeDegrade, 0.5, TradingDayOf(overnightTestNow()))

	for i := 0; i < 3; i++ {
		require.NoError(t, engine.ApplyOvernightLimit(limit), "第 %d 次 apply 必须成功", i+1)
	}
	limits := engine.EffectiveLimits(overnightTestNow())
	assert.InDelta(t, 0.05, limits.EffectiveMaxPositionWeight, 1e-12,
		"重放必须仍等于 base × multiplier（0.10 × 0.5），不得累乘成 0.0125")

	// 4% 仍放行：上限没有被二次收紧。
	ok, err := engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 4_000, 10))
	require.NoError(t, err)
	assert.True(t, ok.Allowed, "重放不得二次收紧：%s", ok.Reason)
}

func TestOvernightLimit_ExpiresNextTradingDay(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	yesterday := TradingDayOf(overnightTestNow().Add(-24 * time.Hour))
	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(
		OvernightConservativeHalt, 0, yesterday)))

	limits := engine.EffectiveLimits(overnightTestNow())
	assert.False(t, limits.OvernightActive, "昨天的决策今天不得生效")
	assert.InDelta(t, 0.10, limits.EffectiveMaxPositionWeight, 1e-12, "跨日恢复：回到快照值")

	// 6% 权重的买单在新的一天放行（halt 不永久收紧）。
	ok, err := engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 6_000, 10))
	require.NoError(t, err)
	assert.True(t, ok.Allowed, "跨日后必须回到快照值：%s", ok.Reason)
}

func TestOvernightLimit_SnapshotAndLimitDoNotOverwriteEachOther(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	day := TradingDayOf(overnightTestNow())
	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(OvernightConservativeDegrade, 0.5, day)))

	// 快照热刷新：base 10% → 20%。覆盖层不得被冲掉，生效上限 = 20% × 0.5 = 10%。
	next := gatePolicy()
	next.Config.MaxPositionWeight = 0.20
	next.Source = "risk_snapshot"
	next.RiskRulesHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	require.NoError(t, engine.ApplyPolicy(next))

	limits := engine.EffectiveLimits(overnightTestNow())
	assert.Equal(t, next.RiskRulesHash, limits.BaseRiskRulesHash, "base hash 必须反映新快照")
	assert.InDelta(t, 0.20, limits.BaseMaxPositionWeight, 1e-12)
	assert.True(t, limits.OvernightActive, "快照换出不得清掉降级覆盖层")
	assert.InDelta(t, 0.10, limits.EffectiveMaxPositionWeight, 1e-12,
		"生效上限 = 新 base × 降级乘数（覆盖层盖在新快照上）")

	// 再换一次覆盖层：base 仍是新快照，乘数从新 base 重算（不基于 10% 累乘）。
	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(OvernightConservativeDegrade, 0.25, day)))
	limits = engine.EffectiveLimits(overnightTestNow())
	assert.InDelta(t, 0.05, limits.EffectiveMaxPositionWeight, 1e-12, "0.20 × 0.25")
	assert.Equal(t, next.RiskRulesHash, limits.BaseRiskRulesHash)

	// 应用后 base 也未被覆盖：Policy 仍是 20%。
	assert.InDelta(t, 0.20, engine.Policy().Config.MaxPositionWeight, 1e-12)
}

func TestOvernightLimit_RejectsInvalid(t *testing.T) {
	t.Parallel()

	day := TradingDayOf(overnightTestNow())
	valid := degradeLimit(OvernightConservativeDegrade, 0.5, day)

	cases := []struct {
		name   string
		mutate func(*OvernightLimit)
	}{
		{"empty job_kind", func(l *OvernightLimit) { l.JobKind = "" }},
		{"bad trading_day", func(l *OvernightLimit) { l.TradingDay = "17-12-2026" }},
		{"empty threshold_set_version", func(l *OvernightLimit) { l.ThresholdSetVersion = "" }},
		{"empty triggered_by", func(l *OvernightLimit) { l.TriggeredBy = "" }},
		{"zero recorded_at", func(l *OvernightLimit) { l.RecordedAt = time.Time{} }},
		{"unknown posture", func(l *OvernightLimit) { l.Posture = "relax" }},
		{"halt with non-zero multiplier", func(l *OvernightLimit) {
			l.Posture = OvernightConservativeHalt
			l.CapMultiplier = 0.5
		}},
		{"degrade with zero multiplier", func(l *OvernightLimit) { l.CapMultiplier = 0 }},
		{"degrade above one", func(l *OvernightLimit) { l.CapMultiplier = 1.5 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := overnightTestGate(t)
			limit := valid
			tc.mutate(&limit)
			require.Error(t, engine.ApplyOvernightLimit(limit), "非法覆盖层必须被拒")
			// 失败不改当前状态（保持快照值）。
			assert.False(t, engine.EffectiveLimits(overnightTestNow()).OvernightActive)
		})
	}
}

func TestOvernightLimit_RejectsStaleTradingDay(t *testing.T) {
	t.Parallel()

	engine := overnightTestGate(t)
	now := overnightTestNow()
	today := TradingDayOf(now)
	yesterday := TradingDayOf(now.Add(-24 * time.Hour))

	require.NoError(t, engine.ApplyOvernightLimit(degradeLimit(OvernightConservativeHalt, 0, today)))
	err := engine.ApplyOvernightLimit(degradeLimit(OvernightConservativeDegrade, 0.5, yesterday))
	require.Error(t, err, "迟到的昨日重放不得放开今天已收紧的上限")

	limits := engine.EffectiveLimits(now)
	assert.Equal(t, today, limits.OvernightTradingDay, "当前覆盖层仍是今天")
	assert.True(t, limits.OvernightActive)
	assert.Zero(t, limits.EffectiveMaxPositionWeight, "halt 的上限 0 不得被昨日重放放开")
}

func TestOvernightLimit_ConcurrentApplyAndCheck(t *testing.T) {
	engine := overnightTestGate(t)
	day := TradingDayOf(overnightTestNow())

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			multiplier := 0.5
			if i%2 == 0 {
				multiplier = 0.25
			}
			_ = engine.ApplyOvernightLimit(degradeLimit(OvernightConservativeDegrade, multiplier, day))
		}(i)
		go func() {
			defer wg.Done()
			_, _ = engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 1_000, 10))
			_ = engine.EffectiveLimits(overnightTestNow())
			_ = engine.Policy()
		}()
	}
	wg.Wait()

	// 最终生效上限必须等于 base × 最后一次成功换出的乘数（0.10 × 0.5 或 0.10 × 0.25），
	// 不允许出现半份状态或累乘。
	limits := engine.EffectiveLimits(overnightTestNow())
	require.True(t, limits.OvernightActive)
	assert.True(t,
		almostEqual(limits.EffectiveMaxPositionWeight, 0.05) || almostEqual(limits.EffectiveMaxPositionWeight, 0.025),
		"生效上限 = %v，既不是 0.05 也不是 0.025（说明出现了半份/累乘状态）",
		limits.EffectiveMaxPositionWeight)
}

func almostEqual(a, b float64) bool {
	const eps = 1e-12
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < eps
}
