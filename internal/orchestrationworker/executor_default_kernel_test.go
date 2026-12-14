package orchestrationworker

// K3 默认路由的 worker 腿：run_spec 未写 kernel 时按装配期默认内核解析，
// 显式 kernel 永远原样透传（绝不静默改写）。

import (
	"context"
	"testing"
	"time"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
)

func TestExecutor_DefaultKernelFollowsPhase(t *testing.T) {
	var got string
	runner := &fakeRunner{resp: &contracts.BacktestResponse{ID: "bt-default-kernel", Status: contracts.StatusCompleted}}
	exec := &Executor{
		RunnerFor: func(kernel string) (contracts.EngineRunner, error) {
			got = kernel
			return runner, nil
		},
		Sink:          &fakeSink{},
		Timeout:       2 * time.Second,
		DefaultKernel: contracts.DefaultKernel,
	}

	if _, err := exec.Execute(context.Background(), contracts.BacktestRequest{Strategy: "m", RunID: "k3-default"}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got != contracts.DefaultKernel {
		t.Fatalf("未写 kernel 时应按装配默认内核解析，got %q", got)
	}
}

func TestExecutor_ExplicitKernelWinsOverDefault(t *testing.T) {
	var got string
	runner := &fakeRunner{resp: &contracts.BacktestResponse{ID: "bt-explicit-kernel", Status: contracts.StatusCompleted}}
	exec := &Executor{
		RunnerFor: func(kernel string) (contracts.EngineRunner, error) {
			got = kernel
			return runner, nil
		},
		Sink:          &fakeSink{},
		Timeout:       2 * time.Second,
		DefaultKernel: "event_kernel",
	}

	if _, err := exec.Execute(context.Background(), contracts.BacktestRequest{Strategy: "m", RunID: "k3-explicit", Kernel: "go"}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got != "go" {
		t.Fatalf("显式 kernel 必须原样透传（K3 后由引擎权威闸拒绝），got %q", got)
	}
}
