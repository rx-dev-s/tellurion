//go:build integration

package storage

// ADR-055 的真库腿：只增、最新一行、old_value 由库内算出、并发写串行、期望值校验。

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_RiskParamChanges_AppendOnlyAndLatest(t *testing.T) {
	store, ctx := setUp(t)

	first, err := store.ApplyRiskParamChanges(ctx, []RiskParamWrite{{
		ParamKey: RiskParamKeyLiquidityParticipationCap,
		NewValue: 0.2, Source: "api", Actor: "admin:admin", Reason: "首次登记",
		RequestID: "req-1",
	}})
	require.NoError(t, err)
	require.Len(t, first, 1)
	assert.Nil(t, first[0].OldValue, "首次写入没有旧值")

	second, err := store.ApplyRiskParamChanges(ctx, []RiskParamWrite{{
		ParamKey: RiskParamKeyLiquidityParticipationCap,
		NewValue: 0.15, Source: "api", Actor: "admin:admin",
	}})
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.NotNil(t, second[0].OldValue)
	assert.InDelta(t, 0.2, *second[0].OldValue, 1e-12, "old_value 必须由库内最新行算出")

	latest, err := store.LatestRiskParamChanges(ctx)
	require.NoError(t, err)
	require.Contains(t, latest, RiskParamKeyLiquidityParticipationCap)
	assert.InDelta(t, 0.15, latest[RiskParamKeyLiquidityParticipationCap].NewValue, 1e-12)
	assert.NotContains(t, latest, RiskParamKeyTurnoverDailyFraction, "没有覆盖的键不得出现在读面上")

	// 只增守卫：改历史必须被触发器拒绝。
	_, err = store.pool.Exec(ctx, `UPDATE quant.risk_param_changes SET new_value = 0.5 WHERE param_key = $1`,
		RiskParamKeyLiquidityParticipationCap)
	require.Error(t, err, "UPDATE 必须被只增触发器拒绝")
	assert.Contains(t, err.Error(), "只增不改")

	// 期望值过期 ⇒ ErrRiskParamStale，且不写入。
	stale := 0.1
	_, err = store.ApplyRiskParamChanges(ctx, []RiskParamWrite{{
		ParamKey: RiskParamKeyLiquidityParticipationCap,
		NewValue: 0.3, Source: "api", Actor: "admin:admin", ExpectedValue: &stale,
	}})
	require.ErrorIs(t, err, ErrRiskParamStale)
	latest, err = store.LatestRiskParamChanges(ctx)
	require.NoError(t, err)
	assert.InDelta(t, 0.15, latest[RiskParamKeyLiquidityParticipationCap].NewValue, 1e-12)
}

func TestIntegration_RiskParamChanges_ConcurrentWritersSerialize(t *testing.T) {
	store, ctx := setUp(t)

	const writers = 6
	var wg sync.WaitGroup
	wg.Add(writers)
	errs := make([]error, writers)
	for i := 0; i < writers; i++ {
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = store.ApplyRiskParamChanges(ctx, []RiskParamWrite{{
				ParamKey: RiskParamKeyTurnoverDailyFraction,
				NewValue: 0.1 + float64(idx)*0.05,
				Source:   "api", Actor: "admin:admin",
			}})
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}

	rows, err := store.ListRiskParamChanges(ctx, 50)
	require.NoError(t, err)
	require.Len(t, rows, writers)

	// 按 id 升序还原写入顺序：每一行的 old_value 必须等于上一行的 new_value
	// （advisory lock 把「读最新 + 插入」串成临界区，审计的 old 才成立）。
	ordered := make([]RiskParamChange, 0, writers)
	for i := len(rows) - 1; i >= 0; i-- {
		ordered = append(ordered, rows[i])
	}
	for i := 1; i < len(ordered); i++ {
		require.NotNil(t, ordered[i].OldValue, "第 %d 行必须有旧值", i)
		assert.InDelta(t, ordered[i-1].NewValue, *ordered[i].OldValue, 1e-12,
			"并发写的 old_value 必须是上一行的 new_value（否则审计链断裂）")
	}
}
