package main

// K3 收尾（fix/k3-authority-followups）的入口判据：
//   - /batch/backtest 与 /walkforward 在 k3_after 下用事件内核执行（不回退日频）；
//   - 带 definition_hash 的 V3 run 能进事件内核并保留身份。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"

	"tellurion/pkg/backtest"
	"tellurion/pkg/backtest/walkforward"
	"tellurion/pkg/event"
)

// identityAwareFakeRunner 同时实现 EngineRunner 与 RunIdentityAware。
// 用它证明：默认路由到事件内核后，definition_hash 不会被入口吞掉或 400。
type identityAwareFakeRunner struct {
	mu    sync.Mutex
	aware int
	id    backtest.RunIdentity
	plain int
}

func (f *identityAwareFakeRunner) RunBacktest(_ context.Context, _ contracts.BacktestRequest) (*contracts.BacktestResponse, error) {
	f.mu.Lock()
	f.plain++
	f.mu.Unlock()
	return &contracts.BacktestResponse{ID: "bt-event-plain", Status: contracts.StatusCompleted, Strategy: "from-event"}, nil
}

func (f *identityAwareFakeRunner) RunBacktestWithIdentity(_ context.Context, _ contracts.BacktestRequest, id backtest.RunIdentity) (*contracts.BacktestResponse, error) {
	f.mu.Lock()
	f.aware++
	f.id = id
	f.mu.Unlock()
	return &contracts.BacktestResponse{ID: "bt-event-bound", Status: contracts.StatusCompleted, Strategy: "from-event"}, nil
}

func (f *identityAwareFakeRunner) snapshot() (int, backtest.RunIdentity) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.aware, f.id
}

// TestK3Followup_DefinitionHashReachesEventKernel 覆盖第三类入口：
// 默认配置（k3_after + 未写 kernel）下带 definition_hash 的请求走进事件内核，
// 且身份原样到达 runner（不被丢、不 400）。
func TestK3Followup_DefinitionHashReachesEventKernel(t *testing.T) {
	eng := newReadPathEngine(t)
	require.NoError(t, eng.SetAuthorityPhase(backtest.PhaseAfterK3))

	store := newMemJobStore()
	fake := &identityAwareFakeRunner{}
	reg := contracts.NewEngineRegistry()
	reg.Register(contracts.DefaultKernel, eng)
	reg.Register(event.KernelName, fake)
	jobSvc := backtest.NewJobService(store, zerolog.Nop(),
		backtest.WithResultFace(memResultFace{store: store}))

	r := gin.New()
	registerBacktestRoutes(r, eng, reg, jobSvc, nil, nil, nil, zerolog.Nop(), nil)

	definition := strings.Repeat("c", 64)
	protocol := strings.Repeat("d", 64)
	body := `{"strategy":"momentum","stock_pool":["600000.SH"],"start_date":"2024-01-02","end_date":"2024-02-02",` +
		`"initial_capital":1000000,"definition_hash":"` + definition + `","protocol_hash":"` + protocol + `",` + lockReadPath + `}`

	w := postBacktestKernel(t, r, body)
	require.Equal(t, http.StatusOK, w.Code, "带身份的默认请求必须被执行, body=%s", w.Body.String())
	assert.Contains(t, w.Body.String(), "from-event", "默认内核必须是 event_kernel")

	awareCalls, got := fake.snapshot()
	assert.Equal(t, 1, awareCalls, "必须走带身份执行，而不是普通 RunBacktest")
	assert.Equal(t, definition, got.DefinitionHash)
	assert.Equal(t, protocol, got.ProtocolHash)
}

// TestK3Followup_BatchUsesEventKernelAfterK3 覆盖第一类入口：
// batch 的执行内核由 AuthoritativeRunner 选出 —— k3_after 下是事件内核，
// 且日频 runner 零调用（不存在并行权威）。
func TestK3Followup_BatchUsesEventKernelAfterK3(t *testing.T) {
	legacy := &rev11Runner{}
	eventRunner := &rev11Runner{}
	selected := backtest.AuthoritativeRunner(backtest.PhaseAfterK3, legacy, eventRunner)

	be := backtest.NewBatchEngine(selected, nil, backtest.DefaultBatchConfig(), zerolog.Nop())
	r := gin.New()
	registerBatchRoutes(r, be, zerolog.Nop())

	w := rev11Post(r, rev11Body(t, 1, 1))
	require.Equal(t, http.StatusOK, w.Code, "batch 必须正常执行, body=%s", w.Body.String())
	assert.Equal(t, 1, eventRunner.callCount(), "k3_after 下 batch 必须走事件内核")
	assert.Equal(t, 0, legacy.callCount(), "日频内核不得被调用（无并行权威）")
}

// TestK3Followup_WalkForwardUsesEventKernelAfterK3 覆盖第二类入口：
// walk-forward 的每折都用事件内核；日频 runner 零调用。
func TestK3Followup_WalkForwardUsesEventKernelAfterK3(t *testing.T) {
	days := leakageTestDays(1000)
	legacy := &wfStubRunner{}
	eventRunner := &wfStubRunner{}
	selected := backtest.AuthoritativeRunner(backtest.PhaseAfterK3, legacy, eventRunner)

	calendar := func(_ context.Context, _, _ time.Time) ([]time.Time, error) { return days, nil }
	wfEng := walkforward.NewWalkForwardEngine(
		func() (contracts.EngineRunner, error) { return selected, nil }, zerolog.Nop())
	wfEng.SetTradingDaysSource(calendar)

	r := gin.New()
	registerWalkForwardRoutes(r, wfEng, calendar, nil, zerolog.Nop())

	req := httptest.NewRequest(http.MethodPost, "/api/walkforward", strings.NewReader(leakageBody(t, nil)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, "walk-forward 必须正常出报告, body=%s", w.Body.String())
	assert.Greater(t, eventRunner.callCount(), 0, "k3_after 下 walk-forward 的折必须走事件内核")
	assert.Equal(t, 0, legacy.callCount(), "日频内核不得被调用（无并行权威）")
}
