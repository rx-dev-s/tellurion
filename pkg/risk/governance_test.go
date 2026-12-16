package risk

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 的**装配接缝**判据。
//
// `blacklist_gate_test.go` 钉的是裁决本身（名单判得对不对）；本文件钉的是
// 「生产装配拿到的来源可用/不可用时，裁决闸门分别处于什么状态」：
//   - 来源不可用 ⇒ 不注入 reader，快照带该族时**构造期**就失败（fail-closed，
//     服务不启动），就绪态是 `not_configured`；
//   - 来源可用 ⇒ 装配项非空，命中名单的买单被拒、卖出与名单外标的放行；
//   - 快照没有该族 ⇒ `not_enabled`（与「判不了」分开），不凭空拦截；
//   - 隔夜降级 ⇒ 四态按事实分开：入口未绑定 `hook_unwired` / 已接线但开关关闭
//     `not_enabled` / 已接线且开启但快照没有 `overnight_budget` 族 `not_configured` /
//     已接线且可用 `wired`。core 有盘前入口（2026-12-16），不再把已接线的门报成
//     `no_core_hook`。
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

	src := ResolveGovernanceSource(nil, "").
		BindOvernightHook("POST /api/risk/overnight_degrade", true)
	require.False(t, src.Available(), "reader 为 nil 时来源必须解析为不可用（不伪造来源）")
	assert.NotEmpty(t, src.Gap, "不可用必须带缺口说明 —— 空原因会被读成「配个开关就好」")
	assert.Empty(t, src.RiskGateOptions(), "来源不可用时不得注入任何 reader 装配项")

	t.Run("快照未下发该族 ⇒ not_enabled，不凭空拦截", func(t *testing.T) {
		t.Parallel()
		readiness := src.Readiness(gatePolicy())
		assert.Equal(t, GovernanceGateNotEnabled, readiness.OrderBlacklist)
		assert.Equal(t, GovernanceGateNotEnabled, readiness.BacktestBlacklist)
		assert.Equal(t, GovernanceBlacklistNotEnabledGap, readiness.BlacklistGap,
			"未启用不是「判不了」：缺口文案必须点名快照没有该可选族")
		assert.Equal(t, GovernanceGateNotConfigured, readiness.OvernightDegrade,
			"隔夜入口已接线且开启，但快照没有 overnight_budget 族 ⇒ 判不了（不是「未启用」）")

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

}

// TestGovernanceSource_OvernightReadiness 钉隔夜降级就绪态的四种事实，防止再
// 把「已接线的入口」报成未接线，也防止一律报 `wired` 盖掉真实配置问题：
//
//   - 本进程装配没绑定入口 ⇒ `hook_unwired`（装配缺口，不是 core 缺实现）；
//   - 入口已接线但 `governance.overnight_degrade.enabled=false` ⇒ `not_enabled`；
//   - 入口已接线且启用，但 risk 快照没有 `overnight_budget` 族 ⇒ `not_configured`
//     （端点 409 `overnight_not_configured`，缺数据不得当无规则放行）；
//   - 入口已接线、启用且族在 ⇒ `wired`，且不留缺口文本。
func TestGovernanceSource_OvernightReadiness(t *testing.T) {
	t.Parallel()

	base := ResolveGovernanceSource(nil, "")
	overnightPolicy := func() *OvernightPolicy {
		return &OvernightPolicy{
			ThresholdSetVersion:   "overnight-v1",
			ExposureCapMultiplier: 0.5,
			LeverageCap:           1.2,
			ConservativeDefault:   OvernightConservativeDegrade,
		}
	}

	t.Run("入口未绑定 ⇒ hook_unwired", func(t *testing.T) {
		t.Parallel()
		policy := gatePolicy()
		policy.Overnight = overnightPolicy()

		readiness := base.Readiness(policy)
		assert.Equal(t, GovernanceGateHookUnwired, readiness.OvernightDegrade,
			"装配没绑入口时必须如实说未接线，不能因为族在就报 wired")
		assert.Equal(t, GovernanceOvernightHookGap, readiness.OvernightGap)
	})

	t.Run("已接线但开关关闭 ⇒ not_enabled", func(t *testing.T) {
		t.Parallel()
		policy := gatePolicy()
		policy.Overnight = overnightPolicy()

		readiness := base.BindOvernightHook("POST /api/risk/overnight_degrade", false).Readiness(policy)
		assert.Equal(t, GovernanceGateNotEnabled, readiness.OvernightDegrade,
			"入口默认关闭时必须报未启用，不能报 wired")
		assert.Equal(t, GovernanceOvernightDisabledGap, readiness.OvernightGap)
	})

	t.Run("已接线且开启但快照无 overnight_budget 族 ⇒ not_configured", func(t *testing.T) {
		t.Parallel()
		policy := gatePolicy() // 没有 Overnight 族

		readiness := base.BindOvernightHook("POST /api/risk/overnight_degrade", true).Readiness(policy)
		assert.Equal(t, GovernanceGateNotConfigured, readiness.OvernightDegrade,
			"启用但族缺失是「判不了」，不能与「未启用」或「已生效」混为一谈")
		assert.Equal(t, GovernanceOvernightPolicyGap, readiness.OvernightGap)
	})

	t.Run("已接线、开启且族在 ⇒ wired", func(t *testing.T) {
		t.Parallel()
		policy := gatePolicy()
		policy.Overnight = overnightPolicy()

		readiness := base.BindOvernightHook("POST /api/risk/overnight_degrade", true).Readiness(policy)
		assert.Equal(t, GovernanceGateWired, readiness.OvernightDegrade)
		assert.Empty(t, readiness.OvernightGap, "可用时不得留缺口文本（否则会被读成仍有问题）")
	})
}

// TestGovernanceSource_ReadinessGapMatchesState 钉「缺口文本与状态一致」：四态里
// 只有 wired 的缺口为空，其余三态各带与状态对应的文案。
//
// 来源（QA 真栈验收报告 2026-12-16，leg1/leg2/leg4/leg5）：启动日志
// `governance_blacklist_order_gate:"wired"` 时 `blacklist_gap` 仍输出
// 「本部署未配置或不可用的名单内容读取面…」，与真实状态矛盾。旧实现
// `Readiness` 无条件写 `g.gap()`，wired 也会落缺口文本。
func TestGovernanceSource_ReadinessGapMatchesState(t *testing.T) {
	t.Parallel()

	list, hash := governanceTestList(t)
	blacklistPolicy, err := PolicyFromSnapshot(snapshotWithBlacklist(t, governanceParamsJSON(t, list, hash)))
	require.NoError(t, err, "快照必须可解析出 governance_blacklist 族")
	overnightPolicy := func(p Policy) Policy {
		p.Overnight = &OvernightPolicy{
			ThresholdSetVersion:   "overnight-v1",
			ExposureCapMultiplier: 0.5,
			LeverageCap:           1.2,
			ConservativeDefault:   OvernightConservativeDegrade,
		}
		return p
	}
	reader := &fakeBlacklistReader{list: list}
	route := "POST /api/risk/overnight_degrade"

	cases := []struct {
		name            string
		source          GovernanceSource
		policy          Policy
		wantOrder       string
		wantBlacklist   string
		wantOvernight   string
		wantOvernightGp string
	}{
		{
			name:          "wired 双门 ⇒ 两个缺口都为空",
			source:        GovernanceSource{Reader: reader, Origin: "test-stub"}.BindOvernightHook(route, true),
			policy:        overnightPolicy(blacklistPolicy),
			wantOrder:     GovernanceGateWired,
			wantBlacklist: "",
			wantOvernight: GovernanceGateWired,
		},
		{
			name:            "not_enabled（快照无该族 / 入口开关关闭）⇒ 各带未启用文案",
			source:          GovernanceSource{Reader: reader, Origin: "test-stub"}.BindOvernightHook(route, false),
			policy:          gatePolicy(),
			wantOrder:       GovernanceGateNotEnabled,
			wantBlacklist:   GovernanceBlacklistNotEnabledGap,
			wantOvernight:   GovernanceGateNotEnabled,
			wantOvernightGp: GovernanceOvernightDisabledGap,
		},
		{
			name:            "not_configured（来源不可用 / 快照无隔夜族）⇒ 各带判不了文案",
			source:          ResolveGovernanceSource(nil, "").BindOvernightHook(route, true),
			policy:          blacklistPolicy,
			wantOrder:       GovernanceGateNotConfigured,
			wantBlacklist:   GovernanceBlacklistSourceGap,
			wantOvernight:   GovernanceGateNotConfigured,
			wantOvernightGp: GovernanceOvernightPolicyGap,
		},
		{
			name:            "hook_unwired（本进程未绑定入口）⇒ 隔夜带装配缺口，黑名单仍 wired 无缺口",
			source:          GovernanceSource{Reader: reader, Origin: "test-stub"},
			policy:          overnightPolicy(blacklistPolicy),
			wantOrder:       GovernanceGateWired,
			wantBlacklist:   "",
			wantOvernight:   GovernanceGateHookUnwired,
			wantOvernightGp: GovernanceOvernightHookGap,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			readiness := tc.source.Readiness(tc.policy)
			assert.Equal(t, tc.wantOrder, readiness.OrderBlacklist)
			assert.Equal(t, tc.wantOrder, readiness.BacktestBlacklist)
			assert.Equal(t, tc.wantBlacklist, readiness.BlacklistGap)
			assert.Equal(t, tc.wantOvernight, readiness.OvernightDegrade)
			assert.Equal(t, tc.wantOvernightGp, readiness.OvernightGap)

			// 不变量：wired ⇔ 缺口为空。缺口非空而状态为 wired 就是假值。
			if readiness.OrderBlacklist == GovernanceGateWired {
				assert.Empty(t, readiness.BlacklistGap, "wired 不得残留黑名单缺口文本")
			} else {
				assert.NotEmpty(t, readiness.BlacklistGap, "非 wired 必须带缺口文本")
			}
			if readiness.OvernightDegrade == GovernanceGateWired {
				assert.Empty(t, readiness.OvernightGap, "wired 不得残留隔夜缺口文本")
			} else {
				assert.NotEmpty(t, readiness.OvernightGap, "非 wired 必须带缺口文本")
			}
		})
	}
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
	assert.Empty(t, readiness.BlacklistGap,
		"wired 时缺口文本必须为空 —— 旧实现在 wired 下仍输出「未配置或不可用…」是假值")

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
