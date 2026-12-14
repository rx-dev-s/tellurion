package v2

// K3 收尾（fix/k3-authority-followups）的端到端判据：
//   - 权威 runner 选择是**互斥**的：k3_after 只可能选事件内核，缺事件内核返回 nil，
//     绝不回退日频（ADR-044 D6）；
//   - /batch/backtest 的执行内核用同一选择器后，任务真的落在事件内核上。

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"

	"tellurion/pkg/backtest"
)

type k3StubRunner struct {
	calls int
}

func (r *k3StubRunner) RunBacktest(_ context.Context, _ contracts.BacktestRequest) (*contracts.BacktestResponse, error) {
	r.calls++
	return &contracts.BacktestResponse{ID: "k3-followup-run", Status: contracts.StatusCompleted}, nil
}

func TestK3Followups_AuthoritativeRunnerExclusive(t *testing.T) {
	legacy := &k3StubRunner{}
	eventKernel := &k3StubRunner{}

	assert.Equal(t, eventKernel, backtest.AuthoritativeRunner(backtest.PhaseAfterK3, legacy, eventKernel),
		"k3_after 必须选事件内核")
	assert.Equal(t, legacy, backtest.AuthoritativeRunner(backtest.PhaseBeforeK3, legacy, eventKernel),
		"k3_before 必须选日频引擎")
	assert.Nil(t, backtest.AuthoritativeRunner(backtest.PhaseAfterK3, legacy, nil),
		"k3_after 缺事件内核时必须返回 nil（装配期 fail-fast），绝不回退日频")
}

func TestK3Followups_BatchRunsOnSelectedEventKernel(t *testing.T) {
	legacy := &k3StubRunner{}
	eventKernel := &k3StubRunner{}
	selected := backtest.AuthoritativeRunner(backtest.PhaseAfterK3, legacy, eventKernel)

	be := backtest.NewBatchEngine(selected, nil, backtest.DefaultBatchConfig(), zerolog.Nop())
	report, err := be.Run(context.Background(), []backtest.BatchTask{{
		ID:        "t0",
		Strategy:  "momentum",
		StockPool: []string{"600000.SH"},
		StartDate: "2024-01-02",
		EndDate:   "2024-02-02",
		Capital:   1_000_000,
	}}, backtest.DefaultBatchConfig())

	require.NoError(t, err)
	require.NotNil(t, report)
	assert.Equal(t, 1, eventKernel.calls, "batch 任务必须落在事件内核")
	assert.Equal(t, 0, legacy.calls, "日频内核不得被调用（无并行权威）")
}
