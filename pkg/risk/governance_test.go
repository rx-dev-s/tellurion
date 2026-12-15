package risk

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 的**装配接缝**判据。
//
// `blacklist_gate_test.go` 钉的是裁决本身（名单判得对不对）；本文件钉的是
// 「生产装配拿到的来源可用/不可用时，裁决闸门分别处于什么状态」：
//   - 来源不可用 ⇒ 不注入 reader，快照带该族时**构造期**就失败（fail-closed，
//     服务不启动），就绪态是 `not_configured`；
//   - 来源可用 ⇒ 装配项非空，命中名单的买单被拒、卖出与名单外标的放行；
//   - 快照没有该族 ⇒ `not_enabled`（与「判不了」分开），不凭空拦截；
//   - 隔夜降级 ⇒ `no_core_hook`（盘前作业在 orchestration），core 不假装已生效。
//
// 破坏验证（独立 worktree，见 reports/v2/E-V31-2/mutation.log 的装配腿）：
// 把 `RiskGateOptions` 改成恒返回 nil ⇒ 本文件的 wired 腿红；把
// `GovernanceSource.Available` 改成恒 true ⇒ 未注入 reader 的 fail-closed 腿红。

import (
	"context"
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// governanceTestList 造一份只拦 600000.SH 的名单（公告/生效都在 day(1)）。
func governanceTestList(t *testing.T) (BlacklistList, string) {
	t.Helper()
	day := func(d int) time.Time { return time.Date(2026, 3, d, 10, 0, 0, 0, time.UTC) }
	return mustBlacklist(t, BlacklistList{ListID: "gov-w2-wired", Entries: []BlacklistEntry{
		entry("600000.SH", day(1), day(1), day(31), BlacklistStatusActive),
	}})
}

// TestGovernanceSource_UnavailableKeepsFailClosed 钉「没有读取面」时的三件事：
// 不注入、构造期失败、就绪态如实说 not_configured。
func TestGovernanceSource_UnavailableKeepsFailClosed(t *testing.T) {
	t.Parallel()

	src := ResolveGovernanceSource(nil, "")
	require.False(t, src.Available(), "reader 为 nil 时来源必须解析为不可用（不伪造来源）")
	assert.NotEmpty(t, src.Gap, "不可用必须带缺口说明 —— 空原因会被读成「配个开关就好」")
	assert.Empty(t, src.RiskGateOptions(), "来源不可用时不得注入任何 reader 装配项")

	t.Run("快照未下发该族 ⇒ not_enabled，不凭空拦截", func(t *testing.T) {
		t.Parallel()
		readiness := src.Readiness(gatePolicy())
		assert.Equal(t, GovernanceGateNotEnabled, readiness.OrderBlacklist)
		assert.Equal(t, GovernanceGateNotEnabled, readiness.BacktestBlacklist)
		assert.Equal(t, GovernanceGateNotEnabled, readiness.OvernightDegrade)

		engine, err := NewStandardRiskEngine(gatePolicy(),
			&fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil, src.RiskGateOptions()...)
		require.NoError(t, err, "未启用该族时装配不该失败")
		verdict, err := engine.CheckOrder(context.Background(), buyIntent("600000.SH", 100, 10))
		require.NoError(t, err)
		assert.True(t, verdict.Allowed)
	})

	t.Run("快照带该族但来源不可用 ⇒ not_configured，构造期拒绝开跑", func(t *testing.T) {
		t.Parallel()
		list, hash := governanceTestList(t)
		policy, err := PolicyFromSnapshot(snapshotWithBlacklist(t, governanceParamsJSON(t, list, hash)))
		require.NoError(t, err)

		readiness := src.Readiness(policy)
		assert.Equal(t, GovernanceGateNotConfigured, readiness.OrderBlacklist)
		assert.Equal(t, GovernanceGateNotConfigured, readiness.BacktestBlacklist)
		assert.Equal(t, GovernanceBlacklistSourceGap, readiness.BlacklistGap)

		_, err = NewStandardRiskEngine(policy,
			&fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil, src.RiskGateOptions()...)
		require.Error(t, err, "名单判不了时唯一诚实的选择是拒绝开跑（ADR-046 D4）")
		assert.Contains(t, err.Error(), "BlacklistReader")

		_, err = src.ResolveVerifiedList(context.Background(), policy)
		require.Error(t, err, "来源不可用时不得返回空名单")
		assert.Contains(t, err.Error(), "名单来源不可用")
	})

	t.Run("隔夜族已启用但 core 无挂点 ⇒ no_core_hook", func(t *testing.T) {
		t.Parallel()
		policy := gatePolicy()
		policy.Overnight = &OvernightPolicy{
			ThresholdSetVersion:   "overnight-v1",
			ExposureCapMultiplier: 0.5,
			LeverageCap:           1.2,
			ConservativeDefault:   OvernightConservativeDegrade,
		}
		readiness := src.Readiness(policy)
		assert.Equal(t, GovernanceGateNoCoreHook, readiness.OvernightDegrade,
			"盘前作业在 orchestration（I-V32.P3），core 不得声称已生效")
		assert.Equal(t, GovernanceOvernightHookGap, readiness.OvernightGap)
	})
}

// TestGovernanceSource_WiredRejectsBlacklistedBuy 钉「来源可用」那一半：
// 装配项真的把 reader 接进闸门，且拒单/放行的三条口径不变。
func TestGovernanceSource_WiredRejectsBlacklistedBuy(t *testing.T) {
	t.Parallel()

	list, hash := governanceTestList(t)
	src := GovernanceSource{Reader: &fakeBlacklistReader{list: list}, Origin: "test-stub"}
	require.True(t, src.Available())

	opts := src.RiskGateOptions()
	require.Len(t, opts, 1, "来源可用时必须注入唯一一个 reader 装配项")

	policy, err := PolicyFromSnapshot(snapshotWithBlacklist(t, governanceParamsJSON(t, list, hash)))
	require.NoError(t, err)
	engine, err := NewStandardRiskEngine(policy,
		&fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil, opts...)
	require.NoError(t, err)

	readiness := src.Readiness(policy)
	assert.Equal(t, GovernanceGateWired, readiness.OrderBlacklist)
	assert.Equal(t, GovernanceGateWired, readiness.BacktestBlacklist)
	assert.Equal(t, "test-stub", readiness.Source)

	listed := buyIntent("600000.SH", 100, 10)
	listed.Ts = time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	verdict, err := engine.CheckOrder(context.Background(), listed)
	require.NoError(t, err)
	require.False(t, verdict.Allowed, "命中名单的买单必须被拒")
	assert.Equal(t, string(GateOrderBlacklist), verdict.Gate)

	other := listed
	other.Symbol = "600001.SH"
	verdict, err = engine.CheckOrder(context.Background(), other)
	require.NoError(t, err)
	assert.True(t, verdict.Allowed, "名单外标的不得被拦")

	sell := listed
	sell.Side = cdom.DirectionClose
	verdict, err = engine.CheckOrder(context.Background(), sell)
	require.NoError(t, err)
	assert.True(t, verdict.Allowed, "卖出/减仓不得被名单挡住（否则无法退出）")
}
