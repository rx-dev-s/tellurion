package v2

// K3 权威切换的默认路由判据（CORE-V3-K3-AUTHORITY-SWITCH）。
//
// 判据入口：`go test ./e2e/v2 -run TestK3Authority -v`（与前一条
// TestK3Authority 同一过滤前缀，一起构成 K3 的验收面）。
//
// 这里钉的是**切换后的路由归属**：默认内核必须跟着阶段走，且两个阶段互斥
// 地只有一个权威引擎 —— 任何一侧回退都说明「并行两套权威」（ADR-044 D6）。

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"tellurion/pkg/backtest"
	"tellurion/pkg/event"
)

func TestK3AuthoritySwitch(t *testing.T) {
	t.Run("默认内核随阶段切换，且事件内核名与权威标识逐字一致", func(t *testing.T) {
		assert.Equal(t, "go", backtest.DefaultKernelForPhase(backtest.PhaseBeforeK3),
			"K3 前默认内核仍是日频引擎")
		assert.Equal(t, event.KernelName, backtest.DefaultKernelForPhase(backtest.PhaseAfterK3),
			"K3 后默认内核必须是事件内核")
		assert.Equal(t, string(backtest.EngineEventKernel), event.KernelName,
			"注册名与权威引擎标识不一致会让默认路由指到一个不存在的权威")
	})

	t.Run("两个阶段各自恰有一个权威引擎，不允许并行", func(t *testing.T) {
		for _, phase := range []backtest.AuthorityPhase{backtest.PhaseBeforeK3, backtest.PhaseAfterK3} {
			authoritative := 0
			for _, engine := range []backtest.EngineStamp{
				backtest.EngineLegacyDailyBar,
				backtest.EngineEventKernel,
			} {
				if phase.IsAuthoritative(engine) {
					authoritative++
				}
			}
			assert.Equal(t, 1, authoritative, "阶段 %q 必须恰有一个权威引擎", phase)
		}
	})

	t.Run("K3 后事件内核单跑即权威，日频引擎无声明即拒", func(t *testing.T) {
		phase := backtest.PhaseAfterK3

		eventClass, err := backtest.NewMetricAuthority(backtest.EngineEventKernel, false).Class(phase)
		assert.NoError(t, err)
		assert.Equal(t, backtest.ArtifactAuthoritative, eventClass)

		_, err = backtest.NewMetricAuthority(backtest.EngineLegacyDailyBar, false).Class(phase)
		assert.Error(t, err, "K3 后日频引擎未声明双跑 ⇒ 拒绝，禁止回退权威字段")

		legacyClass, err := backtest.NewMetricAuthority(backtest.EngineLegacyDailyBar, true).Class(phase)
		assert.NoError(t, err)
		assert.Equal(t, backtest.ArtifactReference, legacyClass,
			"K3 后旧引擎即使双跑也只能出 reference")
	})
}
