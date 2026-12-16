//go:build integration

package storage

// A 路线真库腿：`quant.overnight_degrade_decisions` 的首写赢、只增、跨连接读回与并发收敛。
//
// 本机（无 PG）不会执行：`go test -tags=integration ./pkg/storage/...` 需要
// TEST_DATABASE_DSN / dockertest；CI 的 Integration tag tests 腿会跑。

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func overnightDecisionFixture(day, posture string) OvernightDecision {
	pre := 0.1
	post := pre
	multiplier := 1.0
	switch posture {
	case OvernightPostureDegrade:
		multiplier = 0.5
		post = pre * multiplier
	case OvernightPostureHalt:
		multiplier = 0
		post = 0
	}
	return OvernightDecision{
		JobKind:               OvernightJobKindPreopen,
		TradingDay:            day,
		Posture:               posture,
		CapMultiplier:         multiplier,
		ThresholdSetVersion:   "tsv-it-1",
		PreMaxPositionWeight:  pre,
		PostMaxPositionWeight: post,
		MissingInputs:         []string{"overnight_budget_snapshot"},
		TriggeredBy:           "preopen-job",
		RecordedAt:            time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC),
	}
}

func TestIntegration_OvernightDecisions_FirstWriteWinsAndReload(t *testing.T) {
	store, ctx := setUp(t)
	day := "2026-12-17"

	stored, created, err := store.InsertOvernightDecision(ctx, overnightDecisionFixture(day, OvernightPostureDegrade))
	require.NoError(t, err)
	assert.True(t, created, "首次写入必须 created=true")
	assert.Equal(t, OvernightPostureDegrade, stored.Posture)
	assert.InDelta(t, 0.05, stored.PostMaxPositionWeight, 1e-12)

	// 同一天第二条（不同姿态）必须被首写赢挡下，返回既有行。
	again, created, err := store.InsertOvernightDecision(ctx, overnightDecisionFixture(day, OvernightPostureHalt))
	require.NoError(t, err)
	assert.False(t, created, "同日第二次写入不得覆盖")
	assert.Equal(t, OvernightPostureDegrade, again.Posture, "返回的必须是首写那一行")
	assert.InDelta(t, 0.5, again.CapMultiplier, 1e-12)

	// 独立读回（模拟另一副本 / 重启后 LoadToday）：必须逐字段等于首写那一行，
	// 重启后的同键重放据此返回同一决策（CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE ②）。
	loaded, err := store.LoadOvernightDecision(ctx, OvernightJobKindPreopen, day)
	require.NoError(t, err)
	require.NotNil(t, loaded)
	assert.Equal(t, day, loaded.TradingDay)
	assert.Equal(t, OvernightPostureDegrade, loaded.Posture)
	assert.InDelta(t, 0.5, loaded.CapMultiplier, 1e-12)
	assert.Equal(t, "tsv-it-1", loaded.ThresholdSetVersion)
	assert.InDelta(t, 0.1, loaded.PreMaxPositionWeight, 1e-12)
	assert.InDelta(t, 0.05, loaded.PostMaxPositionWeight, 1e-12)
	assert.Equal(t, []string{"overnight_budget_snapshot"}, loaded.MissingInputs)
	assert.Equal(t, "preopen-job", loaded.TriggeredBy)
	assert.True(t, loaded.RecordedAt.Equal(overnightDecisionFixture(day, OvernightPostureDegrade).RecordedAt),
		"重启读回必须保留首次 recorded_at：%v", loaded.RecordedAt)

	// 没有决策的交易日：nil（调用方据此「不收紧」）。
	none, err := store.LoadOvernightDecision(ctx, OvernightJobKindPreopen, "2026-12-18")
	require.NoError(t, err)
	assert.Nil(t, none)

	// 只增守卫：UPDATE / DELETE 都必须被触发器拒绝。
	_, err = store.pool.Exec(ctx, `UPDATE quant.overnight_degrade_decisions SET posture = 'halt' WHERE trading_day = $1::date`, day)
	require.Error(t, err, "UPDATE 必须被只增触发器拒绝")
	assert.Contains(t, err.Error(), "只增不改")
	_, err = store.pool.Exec(ctx, `DELETE FROM quant.overnight_degrade_decisions WHERE trading_day = $1::date`, day)
	require.Error(t, err, "DELETE 必须被只增触发器拒绝")
	assert.Contains(t, err.Error(), "只增不改")
}

func TestIntegration_OvernightDecisions_ConcurrentFirstWrite(t *testing.T) {
	store, ctx := setUp(t)
	day := "2026-12-19"

	const writers = 6
	var wg sync.WaitGroup
	wg.Add(writers)
	results := make([]OvernightDecision, writers)
	createdFlags := make([]bool, writers)
	errs := make([]error, writers)
	for i := 0; i < writers; i++ {
		go func(idx int) {
			defer wg.Done()
			posture := OvernightPostureDegrade
			if idx%2 == 0 {
				posture = OvernightPostureHalt
			}
			results[idx], createdFlags[idx], errs[idx] =
				store.InsertOvernightDecision(ctx, overnightDecisionFixture(day, posture))
		}(i)
	}
	wg.Wait()

	created := 0
	for i := 0; i < writers; i++ {
		require.NoError(t, errs[i])
		if createdFlags[i] {
			created++
		}
	}
	assert.Equal(t, 1, created, "并发首写必须只有一行 created=true")
	first := results[0]
	for i := 1; i < writers; i++ {
		assert.Equal(t, first.Posture, results[i].Posture, "落败方必须回放赢家那一行")
		assert.Equal(t, first.TriggeredBy, results[i].TriggeredBy)
	}
}

func TestIntegration_OvernightDecisions_RejectsContradictoryRow(t *testing.T) {
	store, ctx := setUp(t)

	bad := overnightDecisionFixture("2026-12-20", OvernightPostureHalt)
	bad.CapMultiplier = 0.5 // halt 却带非 0 乘数
	_, _, err := store.InsertOvernightDecision(ctx, bad)
	require.Error(t, err, "语义自相矛盾的行必须在写入前被拒")
	require.ErrorIs(t, err, ErrOvernightDecisionInvalid)
}
