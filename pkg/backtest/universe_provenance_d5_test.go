package backtest

// ODR-078 D5：票池来源的**结果级**标注。
//
// 背景：上市日历没接上时引擎不按日在市过滤（票池退化为「按今天名单回测历史」，
// 幸存者偏差仍在），而结果里的指标与这个退化长得一样 —— 此前只有 /readyz 与
// 启动日志能说明，读结果的人看不见。本文件的用例钉住三件事：
//  1. 无日历 ⇒ pool_source=current + degraded + reason，uncovered 恒 0；
//  2. 有日历 ⇒ point_in_time，并按本 run 的票池实数出 windows / delisted / uncovered；
//  3. 真 run 的写路径响应与内存读路径（ResponseFromState）带同一份标注。
//
// 破坏验证：
//   - 把 universeProvenanceFor 的「无日历」分支改成 pool_source=point_in_time
//     ⇒ 第一条红；
//   - 删掉 RunBacktest 里的 SetUniverseProvenance 调用 ⇒ 第三条在 NotNil 处红；
//   - 让 ResponseFromState 改按当前引擎种子重推（而不是读 state）⇒ 第三条的
//     读路径断言在「注入日历后重推」场景下红。

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUniverseProvenanceFor_NoCalendarIsDegradedCurrent(t *testing.T) {
	prov := universeProvenanceFor(nil, []string{"600000.SH", "600001.SH"})

	require.NotNil(t, prov)
	assert.Equal(t, PoolSourceCurrent, prov.PoolSource, "没日历就是按今天名单回测历史")
	assert.True(t, prov.Degraded, "退化必须显式可见，不能打成 ok")
	assert.NotEmpty(t, prov.Reason, "degraded 必须带原因")
	assert.Equal(t, 2, prov.UniverseSize)
	assert.Equal(t, 0, prov.Windows)
	assert.Equal(t, 0, prov.Delisted)
	assert.Equal(t, 0, prov.Uncovered, "无日历时 uncovered 恒 0：不是全覆盖，是未按日历判定")
}

func TestUniverseProvenanceFor_PointInTimeCountsRunInputs(t *testing.T) {
	delist := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)
	listing := map[string]ListingWindow{
		"600000.SH": {List: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
		"600001.SH": {List: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC), Delist: &delist},
		"999999.SH": {List: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	// 票池里有一只日历查不到的票：每个回放日都会被剔除，必须如实计数。
	prov := universeProvenanceFor(listing, []string{"600000.SH", "600001.SH", "MISSING.SH"})

	require.NotNil(t, prov)
	assert.Equal(t, PoolSourcePointInTime, prov.PoolSource)
	assert.False(t, prov.Degraded)
	assert.Empty(t, prov.Reason, "没退化就不该编原因")
	assert.Equal(t, 3, prov.UniverseSize)
	assert.Equal(t, 3, prov.Windows)
	assert.Equal(t, 1, prov.Delisted)
	assert.Equal(t, 1, prov.Uncovered, "查不到窗口的票要被点出来，否则池子悄悄缩水")
}

// 真 run 的写路径：结果体自带标注；无日历场景下就是 current + degraded。
func TestRunBacktest_ResultCarriesUniverseProvenance(t *testing.T) {
	const runID = "d5-universe-prov-current"

	_, resp := runP2AMonitorScenario(t, runID, nil)
	require.Equal(t, StatusCompleted, resp.Status)

	require.NotNil(t, resp.UniverseProvenance, "结果必须自带票池来源标注（否则读方无从判断 survivorship）")
	assert.Equal(t, PoolSourceCurrent, resp.UniverseProvenance.PoolSource)
	assert.True(t, resp.UniverseProvenance.Degraded)
	assert.Equal(t, 2, resp.UniverseProvenance.UniverseSize, "基线票池是两只票")
	assert.Equal(t, 0, resp.UniverseProvenance.Windows)
}

// 真 run 的读路径（内存态）：与写路径同源，且**不**按事后注入的种子重推。
func TestResponseFromState_CarriesRunStartProvenance(t *testing.T) {
	const runID = "d5-universe-prov-pit"

	sc := provenanceBaseline()
	delist := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)
	listing := map[string]ListingWindow{
		sc.pool[0]: {List: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
		sc.pool[1]: {List: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC), Delist: &delist},
		// 票池外的窗口：只撑高 windows，不得虚增 uncovered。
		"999999.SH": {List: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)},
	}

	eng, resp := runP2AMonitorScenario(t, runID, func(e *Engine) { e.SetListingWindows(listing) })
	require.Equal(t, StatusCompleted, resp.Status)

	require.NotNil(t, resp.UniverseProvenance)
	assert.Equal(t, PoolSourcePointInTime, resp.UniverseProvenance.PoolSource)
	assert.False(t, resp.UniverseProvenance.Degraded)
	assert.Equal(t, 3, resp.UniverseProvenance.Windows)
	assert.Equal(t, 1, resp.UniverseProvenance.Delisted)
	assert.Equal(t, 0, resp.UniverseProvenance.Uncovered)

	// run 结束后把引擎种子换成空日历：读路径仍必须报 run 起点那份标注 ——
	// 按当前种子重推会说「这段历史没过滤」，而它其实过滤了。
	eng.SetListingWindows(nil)
	read, ok := eng.ResponseFromState(runID)
	require.True(t, ok, "刚跑完的 run 必须在内存态里")
	require.NotNil(t, read.UniverseProvenance, "读路径不许丢标注")
	assert.Equal(t, PoolSourcePointInTime, read.UniverseProvenance.PoolSource,
		"读路径必须取 run 起点落定的标注，不能按当前种子重推")
	assert.Equal(t, 3, read.UniverseProvenance.Windows)
}

// 编排路径（worker → run.backtest_results.result）落的是响应的 JSON：
// 标注必须随序列化一起过去，否则「结果级标注」在库里又缺一块。
func TestUniverseProvenance_SurvivesJSONRoundTrip(t *testing.T) {
	prov := universeProvenanceFor(map[string]ListingWindow{
		"A": {List: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
	}, []string{"A"})
	resp := &BacktestResponse{ID: "r", Status: StatusCompleted, UniverseProvenance: prov}

	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	var back BacktestResponse
	require.NoError(t, json.Unmarshal(raw, &back))
	require.NotNil(t, back.UniverseProvenance)
	assert.Equal(t, PoolSourcePointInTime, back.UniverseProvenance.PoolSource)
	assert.Equal(t, 1, back.UniverseProvenance.Windows)
}
