package backtest

// V-08.P3：HMM 在线推断的 run 级读面与估计身份。
//
// 钉三件事：
//  1. 身份串随估计器/窗口/状态上界/状态数/熵/自转移变化 —— 跨版本或换窗口的
//     两次 run 不能被当成同一口径；
//  2. 汇总把「可用 / 不可用 / 没接」分成三个状态，`Last*` 取最后一次可用，
//     全不可用时报 unavailable 且带原因；
//  3. 身份非法（status=ok 却没有状态数、unavailable 却带着后验）会把 run 的
//     监控态升成 unavailable —— 缺身份的估计不得晋级为结论。

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	st "tellurion/pkg/backtest/state"
	"tellurion/pkg/risk"
)

func TestHMMEstimateProvenance(t *testing.T) {
	base := HMMEstimateInput{
		KitVersion:  "v0.9.0",
		Window:      60,
		MaxStates:   3,
		Status:      risk.RegimeEstimateOK,
		States:      2,
		Entropy:     0.42,
		Persistence: 0.91,
	}

	t.Run("可用路径_身份串带齐口径", func(t *testing.T) {
		p, err := NewHMMEstimateProvenance(base)
		require.NoError(t, err)
		assert.Equal(t, ProcessEstimatorHMM, p.Estimator)
		assert.Equal(t, ProcessEstimatorVersionHMM, p.EstimatorVersion)
		fingerprint := p.Fingerprint()
		assert.Contains(t, fingerprint, "kit=v0.9.0")
		assert.Contains(t, fingerprint, "w=60")
		assert.Contains(t, fingerprint, "kmax=3")
		assert.Contains(t, fingerprint, "k=2")
		assert.Contains(t, fingerprint, "entropy=0.42")
		assert.Contains(t, fingerprint, "p=0.91")
		assert.NoError(t, p.Validate())
	})

	t.Run("换窗口_换状态数_换版本都改变身份", func(t *testing.T) {
		base, err := NewHMMEstimateProvenance(base)
		require.NoError(t, err)

		otherWindow := HMMEstimateInput{KitVersion: "v0.9.0", Window: 120, MaxStates: 3,
			Status: risk.RegimeEstimateOK, States: 2, Entropy: 0.42, Persistence: 0.91}
		w, err := NewHMMEstimateProvenance(otherWindow)
		require.NoError(t, err)
		assert.NotEqual(t, base.Fingerprint(), w.Fingerprint(), "窗口变了就不是同一口径")

		otherStates := HMMEstimateInput{KitVersion: "v0.9.0", Window: 60, MaxStates: 3,
			Status: risk.RegimeEstimateOK, States: 3, Entropy: 0.42, Persistence: 0.91}
		s, err := NewHMMEstimateProvenance(otherStates)
		require.NoError(t, err)
		assert.NotEqual(t, base.Fingerprint(), s.Fingerprint(), "状态数变了就不是同一口径")

		otherKit := HMMEstimateInput{KitVersion: "v0.10.0", Window: 60, MaxStates: 3,
			Status: risk.RegimeEstimateOK, States: 2, Entropy: 0.42, Persistence: 0.91}
		k, err := NewHMMEstimateProvenance(otherKit)
		require.NoError(t, err)
		assert.NotEqual(t, base.Fingerprint(), k.Fingerprint(), "kit 版本变了就不是同一口径")
	})

	t.Run("不可用不得携带后验", func(t *testing.T) {
		broken := HMMEstimateInput{KitVersion: "v0.9.0", Window: 60, MaxStates: 3,
			Status: risk.RegimeEstimateUnavailable, States: 2}
		_, err := NewHMMEstimateProvenance(broken)
		require.Error(t, err, "不可用却带状态数 = 默认后验")
		assert.Contains(t, err.Error(), "不得携带状态")

		ok := HMMEstimateInput{KitVersion: "v0.9.0", Window: 60, MaxStates: 3,
			Status: risk.RegimeEstimateUnavailable}
		p, err := NewHMMEstimateProvenance(ok)
		require.NoError(t, err)
		assert.Contains(t, p.Fingerprint(), "status=unavailable")
	})

	t.Run("身份不完整一律拒绝", func(t *testing.T) {
		zeroWindow := base
		zeroWindow.Window = 0
		_, err := NewHMMEstimateProvenance(zeroWindow)
		require.Error(t, err)

		zeroMax := base
		zeroMax.MaxStates = 0
		_, err = NewHMMEstimateProvenance(zeroMax)
		require.Error(t, err)

		toolarge := base
		toolarge.States = 4
		_, err = NewHMMEstimateProvenance(toolarge)
		require.Error(t, err, "状态数不得超过 BIC 搜索上界")

		badEntropy := base
		badEntropy.Entropy = 1.5
		_, err = NewHMMEstimateProvenance(badEntropy)
		require.Error(t, err)

		badPersistence := base
		badPersistence.Persistence = 0
		_, err = NewHMMEstimateProvenance(badPersistence)
		require.Error(t, err)
	})

	t.Run("零值表示未接线", func(t *testing.T) {
		var p HMMEstimateProvenance
		assert.True(t, p.Empty())
		assert.Empty(t, p.Fingerprint())
		assert.NoError(t, p.Validate())
	})
}

// 读面夹具用的口径值：只作为输入快照，不参与被测逻辑（生产值由 risk 包的
// 常量决定，读面只负责原样汇总）。
const (
	testHMMWindow    = 60
	testHMMMaxStates = 3
)

func hmmObservation(status string, states, state int, entropy, persistence float64) st.HMMObservation {
	return st.HMMObservation{
		Status:            status,
		Window:            testHMMWindow,
		MaxStates:         testHMMMaxStates,
		States:            states,
		State:             state,
		Posterior:         []float64{0.2, 0.8},
		Entropy:           entropy,
		Persistence:       persistence,
		ExpectedDwellDays: 11.0,
		Observations:      testHMMWindow,
		KitVersion:        "v0.9.0",
	}
}

func TestHMMEstimateSummary(t *testing.T) {
	day := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)

	t.Run("可用与不可用分天计数_Last_取最后一次可用", func(t *testing.T) {
		obs := []st.RegimeObservation{
			{Date: day, Trend: "sideways", Volatility: "medium",
				HMM: hmmObservation(risk.RegimeEstimateOK, 2, 1, 0.31, 0.90)},
			{Date: day.AddDate(0, 0, 1), Trend: "sideways", Volatility: "medium",
				HMM: hmmObservation(risk.RegimeEstimateOK, 2, 0, 0.55, 0.80)},
			{Date: day.AddDate(0, 0, 2), Trend: "sideways", Volatility: "medium",
				HMM: st.HMMObservation{
					Status:     risk.RegimeEstimateUnavailable,
					Window:     testHMMWindow,
					MaxStates:  testHMMMaxStates,
					State:      -1,
					Reasons:    []string{"insufficient_window: 观测不足"},
					KitVersion: "v0.9.0",
				}},
		}

		report := buildRunMonitorReport("run-hmm-test", obs, flatEquity(4), newStubDetector(nil, nil), day)
		require.Equal(t, st.ProcessStatusOK, report.HMM.Status, "provenance=%v", report.HMM.ProvenanceError)
		assert.Equal(t, 2, report.HMM.DaysAvailable)
		assert.Equal(t, 1, report.HMM.DaysUnavailable)
		assert.Equal(t, 2, report.HMM.LastStates)
		assert.Equal(t, 0, report.HMM.LastState, "Last 取最后一次可用的状态（0，不是第一次的 1）")
		assert.Equal(t, 0.55, report.HMM.LastEntropy)
		assert.Equal(t, 0.80, report.HMM.LastPersistence)
		assert.Equal(t, testHMMWindow, report.HMM.Window)
		assert.Equal(t, testHMMMaxStates, report.HMM.MaxStates)
		assert.Contains(t, report.HMM.Provenance, "status=ok")
		assert.Empty(t, report.HMM.ProvenanceError)
		assert.NotContains(t, report.Unavailable, "hmm_provenance_invalid")
		// 估计不可用不改写监控总状态（与 OU 同口径）。
		assert.NotContains(t, report.Unavailable, "hmm_estimate_unavailable")
	})

	t.Run("全不可用_报_unavailable_并带原因", func(t *testing.T) {
		obs := []st.RegimeObservation{
			{Date: day, Trend: "sideways", Volatility: "medium",
				HMM: st.HMMObservation{
					Status:     risk.RegimeEstimateUnavailable,
					Window:     testHMMWindow,
					MaxStates:  testHMMMaxStates,
					State:      -1,
					Reasons:    []string{"insufficient_window: 观测不足"},
					KitVersion: "v0.9.0",
				}},
		}
		report := buildRunMonitorReport("run-hmm-test", obs, nil, nil, day)
		assert.Equal(t, st.ProcessStatusUnavailable, report.HMM.Status)
		assert.Equal(t, 0, report.HMM.DaysAvailable)
		assert.Equal(t, 1, report.HMM.DaysUnavailable)
		require.NotEmpty(t, report.HMM.LastReasons)
		assert.Contains(t, report.HMM.Provenance, "status=unavailable")
	})

	t.Run("没有观测_报_not_recorded_而不是不可用", func(t *testing.T) {
		report := buildRunMonitorReport("run-hmm-test", regimeDays(5), nil, nil, day)
		assert.Equal(t, st.ProcessStatusNotRecorded, report.HMM.Status)
		assert.Empty(t, report.HMM.Provenance)
		assert.Empty(t, report.HMM.ProvenanceError)
	})

	t.Run("身份非法_升级成_run_级缺口", func(t *testing.T) {
		bad := hmmObservation(risk.RegimeEstimateOK, 0, 0, 0, 0)
		obs := []st.RegimeObservation{{Date: day, Trend: "sideways", Volatility: "medium", HMM: bad}}
		report := buildRunMonitorReport("run-hmm-test", obs, nil, nil, day)
		require.NotEmpty(t, report.HMM.ProvenanceError, "status=ok 却没有状态数必须被拒")
		found := false
		for _, reason := range report.Unavailable {
			if len(reason) > len("hmm_provenance_invalid: ") &&
				reason[:len("hmm_provenance_invalid: ")] == "hmm_provenance_invalid: " {
				found = true
			}
		}
		assert.True(t, found, "unavailable=%v", report.Unavailable)
	})
}
