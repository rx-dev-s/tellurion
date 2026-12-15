package risk

// CORE-RISK-SNAPSHOT-RELOAD：限额换出的库侧判据。
//
//  1. 换出后热路径**真的**用新限额（8% → 2% 的同一笔单从放行变拒绝）；
//  2. 校验不过的 policy 一律拒换（`Validate` 那道闸在换出路径上同样成立）；
//  3. 新快照带 `governance_blacklist` 而本进程没有名单读取器 ⇒ 拒换 ——
//     否则名单门会在运行期悄悄消失（ADR-046 D4）；
//  4. 一次裁决只取一次限额：规则链内部不会出现「前半笔旧上限、后半笔新上限」。

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// policyWithMaxWeight 返回一份只改单票上限的限额（其余取出厂值）。
func policyWithMaxWeight(maxWeight float64) Policy {
	p := gatePolicy()
	p.Source = "risk_snapshot"
	p.RiskRulesHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	cfg := p.Config
	cfg.MinPositionWeight = 0.01
	cfg.MaxPositionWeight = maxWeight
	p.Config = cfg
	return p
}

func TestStandardRiskEngine_ApplyPolicyTakesEffect(t *testing.T) {
	engine := newGate(t, &fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil)

	// 2,500 股 × 20 元 = 5 万元 = 100 万权益的 5%。
	intent := buyIntent("000001.SZ", 2_500, 20)

	// 出厂 10% 上限 ⇒ 放行。
	verdict, err := engine.CheckOrder(context.Background(), intent)
	require.NoError(t, err)
	require.True(t, verdict.Allowed, "出厂 10%% 上限下 5%% 权重的订单应放行：%s", verdict.Reason)

	// 换出 2% 上限 ⇒ 同一笔单被权重门拒绝。
	next := policyWithMaxWeight(0.02)
	require.NoError(t, engine.ApplyPolicy(next))
	assert.Equal(t, next.RiskRulesHash, engine.Policy().RiskRulesHash)
	assert.InDelta(t, 0.02, engine.Policy().Config.MaxPositionWeight, 1e-12)

	verdict, err = engine.CheckOrder(context.Background(), intent)
	require.NoError(t, err)
	assert.False(t, verdict.Allowed, "换出后必须按新上限拒绝")
	assert.Equal(t, string(GateOrderPositionWeight), verdict.Gate)

	// 换回去也立刻生效（换出是双向的，不是一次性开关）。
	require.NoError(t, engine.ApplyPolicy(gatePolicy()))
	verdict, err = engine.CheckOrder(context.Background(), intent)
	require.NoError(t, err)
	assert.True(t, verdict.Allowed)
}

func TestStandardRiskEngine_ApplyPolicyRejectsInvalidPolicy(t *testing.T) {
	engine := newGate(t, &fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil)
	before := engine.Policy()

	bad := policyWithMaxWeight(0) // max_position_weight 非正 ⇒ Validate 必须拒
	err := engine.ApplyPolicy(bad)
	require.Error(t, err)
	assert.Equal(t, before.RiskRulesHash, engine.Policy().RiskRulesHash, "拒换后必须原样保留旧限额")
	assert.Equal(t, before.Config, engine.Policy().Config)

	var nilEngine *StandardRiskEngine
	assert.Error(t, nilEngine.ApplyPolicy(gatePolicy()), "nil 引擎上换出必须报错而不是 panic")
}

func TestStandardRiskEngine_ApplyPolicyRejectsBlacklistWithoutReader(t *testing.T) {
	engine := newGate(t, &fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil)
	before := engine.Policy()

	next := policyWithMaxWeight(0.05)
	next.Blacklist = &BlacklistPolicy{
		ListID:          "gov-1",
		ListVersionHash: strings.Repeat("a", 64),
		AsOf:            time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		SourcePolicy:    BlacklistSourcePolicyFailClosed,
	}
	err := engine.ApplyPolicy(next)
	require.Error(t, err, "带黑名单却没有名单读取器 ⇒ 必须拒换（否则名单门静默消失）")
	assert.Contains(t, err.Error(), "BlacklistReader")
	assert.Equal(t, before.RiskRulesHash, engine.Policy().RiskRulesHash)
}

// TestStandardRiskEngine_PolicySwapIsRaceFree 是 `-race` 腿：一边换出、一边热路径读。
func TestStandardRiskEngine_PolicySwapIsRaceFree(t *testing.T) {
	engine := newGate(t, &fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil)

	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				_, _ = engine.CheckOrder(context.Background(), buyIntent("000001.SZ", 100, 20))
				_ = engine.Policy()
			}
		}()
	}
	for i := 0; i < 50; i++ {
		require.NoError(t, engine.ApplyPolicy(policyWithMaxWeight(0.02)))
		require.NoError(t, engine.ApplyPolicy(policyWithMaxWeight(0.08)))
	}
	close(stop)
	wg.Wait()
}
