package storage

// market.index_daily 的库侧腿：core 侧只剩**只读**面（`GetIndexDailyRange` /
// `LatestIndexBars`）。表的 DDL 与写者已迁 `tellurion-data`（撤销裁决 ⑰），
// 所以探针行由测试自己 INSERT 造（生产写路径已不在本仓），cleanup 里删掉。
// 两张表同一张物理表：断言读回的列形状（含可空 turnover/pre_close 用指针、
// 缺失≠0）与「最近一根 bar + 前一期收盘」的窗口语义。

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// insertIndexDailyProbe 直连 INSERT 一行探针，返回 code；cleanup 由调用方登记。
func insertIndexDailyProbe(t *testing.T, store *PostgresStore, code string, day time.Time,
	close, volume float64, turnover *float64, preClose *float64) {
	t.Helper()
	_, err := store.DB().Exec(context.Background(),
		`INSERT INTO market.index_daily
			(code, trade_date, open, high, low, close, pre_close, change, pct_chg, volume, turnover, source, as_of)
			VALUES ($1, $2, NULL, NULL, NULL, $3, $4, NULL, NULL, $5, $6, 'test', NOW())`,
		code, dateOnly(day), close, preClose, volume, turnover)
	require.NoError(t, err, "探针行插入失败（market.index_daily 由 tellurion-data 拥有，测试库夹具见 pkg/testenv）")
}

// TestGetIndexDailyRange_ReadsProbeRows 钉「区间读回列形状」：close/volume 必填，
// turnover / pre_close 缺失读回 nil 指针（缺失≠0），有值则原样读回。
func TestGetIndexDailyRange_ReadsProbeRows(t *testing.T) {
	store := testStore(t)
	t.Cleanup(store.Close)
	ctx := context.Background()

	// 本次运行独有的假指数代码（D38… 形状撞不上真指数，也撞不上别的探针）。
	code := fmt.Sprintf("D38%08d.SH", time.Now().UnixNano()%100000000)
	t.Cleanup(func() {
		if _, err := store.DB().Exec(context.Background(),
			`DELETE FROM market.index_daily WHERE code=$1`, code); err != nil {
			t.Errorf("cleanup probe %s failed: %v", code, err)
		}
	})

	day1 := time.Date(2026, 9, 24, 0, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)
	vol := 15196578700.0 // 规范层口径：**股**
	amt := 375461676142.8
	pre := 4502.5
	insertIndexDailyProbe(t, store, code, day1, 4530.0, vol, &amt, &pre)
	insertIndexDailyProbe(t, store, code, day2, 4540.0, vol, nil, nil) // turnover/pre_close 缺失

	got, err := store.GetIndexDailyRange(ctx, code, day1, day2)
	require.NoError(t, err)
	require.Len(t, got, 2, "闭区间两日各一行，按 trade_date 升序")

	assert.Equal(t, code, got[0].Code)
	assert.Equal(t, 4530.0, got[0].Close)
	assert.Equal(t, vol, got[0].Volume)
	assert.Equal(t, "test", got[0].Source)
	require.NotNil(t, got[0].Turnover)
	assert.InDelta(t, amt, *got[0].Turnover, 1e-6)
	require.NotNil(t, got[0].PreClose)
	assert.InDelta(t, pre, *got[0].PreClose, 1e-6)

	assert.Equal(t, 4540.0, got[1].Close)
	assert.Nil(t, got[1].Turnover, "缺失必须读回 nil 指针，不得折 0")
	assert.Nil(t, got[1].PreClose, "缺失必须读回 nil 指针，不得折 0")

	// end 早于 start 是调用方错误：确定性地拒绝（不是空结果）。
	_, err = store.GetIndexDailyRange(ctx, code, day2, day1)
	require.Error(t, err)
}

// TestLatestIndexBars_LatestAndPrevClose 钉「最近一根 bar + 那一根的前一期收盘」：
// 按 asOf 截断，prev_close 取自倒数第二根；asOf 之前无行的 code 不产条目。
func TestLatestIndexBars_LatestAndPrevClose(t *testing.T) {
	store := testStore(t)
	t.Cleanup(store.Close)
	ctx := context.Background()

	code := fmt.Sprintf("D39%08d.SH", time.Now().UnixNano()%100000000)
	t.Cleanup(func() {
		if _, err := store.DB().Exec(context.Background(),
			`DELETE FROM market.index_daily WHERE code=$1`, code); err != nil {
			t.Errorf("cleanup probe %s failed: %v", code, err)
		}
	})

	day1 := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)
	day3 := day2.AddDate(0, 0, 1)
	insertIndexDailyProbe(t, store, code, day1, 4500.0, 1e9, nil, nil)
	insertIndexDailyProbe(t, store, code, day2, 4510.0, 1e9, nil, nil)
	insertIndexDailyProbe(t, store, code, day3, 4520.0, 2e9, nil, nil)

	bars, err := store.LatestIndexBars(ctx, []string{code}, &day2)
	require.NoError(t, err)
	require.Len(t, bars, 1, "asOf 截断后只剩 day2 及之前")
	assert.Equal(t, code, bars[0].Code)
	assert.Equal(t, 4510.0, bars[0].Close, "最近一根必须是 day2 的 bar")
	assert.Equal(t, 1e9, bars[0].Volume)
	require.NotNil(t, bars[0].PrevClose, "前一期收盘必须同趟读回")
	assert.Equal(t, 4500.0, *bars[0].PrevClose)

	// asOf 早于全部行：不产条目（不编零值）。
	before := day1.AddDate(0, 0, -1)
	none, err := store.LatestIndexBars(ctx, []string{code}, &before)
	require.NoError(t, err)
	assert.Empty(t, none)
}
