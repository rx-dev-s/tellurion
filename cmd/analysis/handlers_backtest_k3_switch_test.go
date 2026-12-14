package main

// K3 默认路由（CORE-V3-K3-AUTHORITY-SWITCH）的入口腿：
// 未显式写 kernel 的同步请求必须按权威阶段选默认内核，而不是永远落到 go。

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"

	"tellurion/pkg/backtest"
	"tellurion/pkg/event"
)

func TestBacktestPost_DefaultKernelFollowsAuthorityPhase(t *testing.T) {
	eng := newReadPathEngine(t)
	require.NoError(t, eng.SetAuthorityPhase(backtest.PhaseAfterK3), "本腿要的是 K3 后的默认路由")

	store := newMemJobStore()
	eventFake := &kernelFakeRunner{}
	reg := contracts.NewEngineRegistry()
	reg.Register(contracts.DefaultKernel, eng)
	reg.Register(event.KernelName, eventFake)
	jobSvc := backtest.NewJobService(store, zerolog.Nop(), backtest.WithResultFace(memResultFace{store: store}))

	r := gin.New()
	registerBacktestRoutes(r, eng, reg, jobSvc, nil, nil, nil, zerolog.Nop(), nil)

	w := postBacktestKernel(t, r,
		`{"strategy":"momentum","stock_pool":["600000.SH"],"start_date":"2024-01-02","end_date":"2024-02-02","initial_capital":1000000,`+lockReadPath+`}`)

	require.Equal(t, http.StatusOK, w.Code, "K3 后默认请求必须被事件内核接住, body=%s", w.Body.String())
	assert.Contains(t, w.Body.String(), "from-fake", "默认内核必须是 event_kernel，而不是 go")
	assert.Equal(t, 1, eventFake.callCount(), "k3_after 下未写 kernel 的请求必须路由到事件内核")
}
