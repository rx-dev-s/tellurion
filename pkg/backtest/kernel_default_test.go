package backtest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDefaultKernelForPhase 钉住「默认内核由阶段决定」：
// K3 前 go、K3 后 event_kernel，未知阶段不得悄悄回落到任一侧。
func TestDefaultKernelForPhase(t *testing.T) {
	assert.Equal(t, "go", DefaultKernelForPhase(PhaseBeforeK3))
	assert.Equal(t, "go", DefaultKernelForPhase(""), "零值阶段按 K3 前处理（与 AuthorityPhase() 的默认一致）")
	assert.Equal(t, "event_kernel", DefaultKernelForPhase(PhaseAfterK3))
}

// TestAuthoritativeRunnerIsExclusive 钉住 K3 收尾的核心不变量：
// 同一阶段只有一条执行内核，k3_after 缺事件内核时返回 nil（装配期 fail-fast），
// 绝不回退日频引擎。
func TestAuthoritativeRunnerIsExclusive(t *testing.T) {
	legacy := &Engine{}
	eventKernel := &Engine{}

	assert.Same(t, eventKernel, AuthoritativeRunner(PhaseAfterK3, legacy, eventKernel))
	assert.Same(t, legacy, AuthoritativeRunner(PhaseBeforeK3, legacy, eventKernel))
	assert.Nil(t, AuthoritativeRunner(PhaseAfterK3, legacy, nil))
}

// TestK3AuthorityRefusesLegacyRunBeforeExecution 是「legacy 产物进权威字段 ⇒ 校验红」
// 的入口腿：k3_after 下显式 kernel=go 的 run 在**任何执行之前**被拒绝。
//
// 判据取 `RunBacktestWithIdentity` 的第一道闸（早于日期解析 / 取数 / 撮合），
// 所以零值 Engine + 空 provider 就足以证明「它连一次撮合都不会发生」。
func TestK3AuthorityRefusesLegacyRunBeforeExecution(t *testing.T) {
	e := &Engine{}
	require.NoError(t, e.SetAuthorityPhase(PhaseAfterK3))

	_, err := e.RunBacktestWithIdentity(context.Background(), BacktestRequest{
		Kernel:         "go",
		Strategy:       "momentum",
		InitialCapital: 1_000_000,
	}, RunIdentity{})
	require.Error(t, err, "k3_after 下日频引擎的 run 必须在入口被拒")
	assert.Contains(t, err.Error(), "非权威", "错误必须说明产物在本阶段不是权威，而不是一个笼统的坏请求")
}
