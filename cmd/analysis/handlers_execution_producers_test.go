package main

// V-34 / V-35.P1 / V-35.P3 的**成交侧与取数侧生产入口**判据（2026-12-15）。
//
// 这组用例钉的是「零件真的通电」：
//   - ADT 取数口的读数进入闸门链请求（不是接了口却没人调用）；
//   - 真实成交记进换手账（账户/名义额/方向/幂等键都对）；
//   - 卖出成交的已实现盈亏喂给冷静期（成交前成本 + 权益，不含默认值）。
//
// 任一生产入口被摘掉，对应子用例立刻红。

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/backtest"
	"tellurion/pkg/domain"
	"tellurion/pkg/risk"
	"tellurion/pkg/trading"
)

// capturingOrderChain 记录闸门链收到的请求，并返回一份合法的「六道门全 pass」裁决。
type capturingOrderChain struct {
	req      risk.OrderChainRequest
	decision risk.OrderChainDecision
}

func newCapturingOrderChain() *capturingOrderChain {
	gates := make([]risk.GateAssessment, 0, len(risk.GateOrderSteps()))
	for _, step := range risk.GateOrderSteps() {
		gates = append(gates, risk.GateAssessment{
			Gate: step.Gate, Class: step.Class, Position: step.Position, Status: risk.GateStatusPass,
		})
	}
	return &capturingOrderChain{decision: risk.OrderChainDecision{
		Allowed:          true,
		Preset:           risk.SourceManualOrder,
		GateOrderVersion: risk.GateOrderVersion,
		GateOrderHash:    risk.GateOrderHash(),
		Gates:            gates,
	}}
}

func (c *capturingOrderChain) EvaluateContext(_ context.Context, req risk.OrderChainRequest) (risk.OrderChainDecision, error) {
	c.req = req
	return c.decision, nil
}

// fakeADTSource 返回一份与口径逐项相符的读数（AsOf 原样回传，供 ResolveADT 比对）。
type fakeADTSource struct {
	caliber risk.ADTCaliber
	volume  float64
}

func (f fakeADTSource) ADT(symbol string, asOf time.Time) (risk.ADTReading, error) {
	return risk.ADTReading{
		Symbol:         symbol,
		AsOf:           asOf,
		LastDate:       asOf.Add(-24 * time.Hour),
		Window:         f.caliber.Window,
		Observations:   f.caliber.Window,
		Volume:         f.volume,
		Basis:          f.caliber.Basis,
		CaliberVersion: f.caliber.Version,
	}, nil
}

// TestExecution_ADTSourceFeedsLiquidityGate：ADT 取数口的读数必须进入链请求。
func TestExecution_ADTSourceFeedsLiquidityGate(t *testing.T) {
	t.Parallel()

	caliber := backtest.ADTCaliber()
	chain := newCapturingOrderChain()
	h := NewExecutionHandler(newFakeExecutionTrader(), zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(chain),
		WithExecutionADT(fakeADTSource{caliber: caliber, volume: 5_000_000}, caliber))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.InDelta(t, 5_000_000, chain.req.ADT, 1e-9,
		"ADT 取数口接了却没人调用 = 流动性门只能稳定不可判")
	assert.False(t, chain.req.ADTAsOf.IsZero(),
		"ADT 读数必须带基准日（否则 pass 说不出算的是哪一天）")
}

// recordingTurnover 记录换手记账调用。
type recordingTurnover struct {
	calls     int
	equity    float64
	symbol    string
	side      string
	fillRef   string
	notional  float64
	filledAt  time.Time
	returnErr error
}

func (r *recordingTurnover) RecordManualFill(_ context.Context, equity float64, symbol, side, fillRef string, notional float64, filledAt time.Time) error {
	r.calls++
	r.equity, r.symbol, r.side, r.fillRef, r.notional, r.filledAt = equity, symbol, side, fillRef, notional, filledAt
	return r.returnErr
}

// TestExecution_TurnoverRecorderGetsRealFill：全额成交必须记进换手账。
func TestExecution_TurnoverRecorderGetsRealFill(t *testing.T) {
	t.Parallel()

	recorder := &recordingTurnover{}
	chain := newCapturingOrderChain()
	h := NewExecutionHandler(newFakeExecutionTrader(), zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(chain),
		WithExecutionTurnoverRecorder(recorder))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	require.Equal(t, 1, recorder.calls, "真实成交必须记一笔换手")
	assert.InDelta(t, 1_000_000, recorder.equity, 1e-9, "开账用成交前权益")
	assert.Equal(t, "600000.SH", recorder.symbol)
	assert.Equal(t, "buy", recorder.side)
	assert.NotEmpty(t, recorder.fillRef, "必须带幂等键（重试不得重复计一次换手）")
	assert.InDelta(t, 1000, recorder.notional, 1e-9, "名义额 = 成交量 × 成交价")
	assert.False(t, recorder.filledAt.IsZero())
}

// recordingCooldown 记录冷静期观测。
type recordingCooldown struct {
	calls       int
	symbol      string
	realizedPnL float64
	equity      float64
}

func (r *recordingCooldown) ObserveManualSell(_ context.Context, symbol string, _ time.Time, realizedPnL, equity float64) error {
	r.calls++
	r.symbol, r.realizedPnL, r.equity = symbol, realizedPnL, equity
	return nil
}

// positionTrader 在 countingTrader 之上补一份「成交前持仓」。
type positionTrader struct {
	*countingTrader
	positions []trading.PositionInfo
}

func (p *positionTrader) GetPositions(context.Context) ([]trading.PositionInfo, error) {
	return p.positions, nil
}

// TestExecution_CooldownObserverGetsRealizedLoss：卖出成交用**成交前成本**算已实现盈亏。
func TestExecution_CooldownObserverGetsRealizedLoss(t *testing.T) {
	t.Parallel()

	observer := &recordingCooldown{}
	trader := &positionTrader{
		countingTrader: &countingTrader{},
		positions:      []trading.PositionInfo{{Symbol: "600000.SH", Quantity: 1000, AvgCost: 12}},
	}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(newCapturingOrderChain()),
		WithExecutionCooldownObserver(observer))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"short","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	require.Equal(t, 1, observer.calls, "卖出成交必须喂一次冷静期观测")
	assert.Equal(t, "600000.SH", observer.symbol)
	assert.InDelta(t, -200, observer.realizedPnL, 1e-9, "（10−12）×100 = −200，必须用成交前成本")
	assert.InDelta(t, 1_000_000, observer.equity, 1e-9)
}

// TestExecution_NoRealFillNoProducers：未成交的订单不得产生换手/冷却观测。
func TestExecution_NoRealFillNoProducers(t *testing.T) {
	t.Parallel()

	recorder := &recordingTurnover{}
	observer := &recordingCooldown{}
	trader := &pendingTrader{countingTrader: &countingTrader{}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(newCapturingOrderChain()),
		WithExecutionTurnoverRecorder(recorder),
		WithExecutionCooldownObserver(observer))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"short","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Zero(t, recorder.calls, "挂单没有成交额，不得记账")
	assert.Zero(t, observer.calls, "挂单没有已实现盈亏，不得触发冷却")
}

type pendingTrader struct {
	*countingTrader
}

func (p *pendingTrader) SubmitOrder(_ context.Context, symbol string, dir cdom.Direction, orderType domain.OrderType, qty, price float64) (*trading.OrderResult, error) {
	return &trading.OrderResult{
		OrderID: "pending-1", Symbol: symbol, Direction: dir, OrderType: orderType,
		Quantity: qty, Price: price, Status: "pending",
	}, nil
}

func (p *pendingTrader) GetPositions(context.Context) ([]trading.PositionInfo, error) {
	return []trading.PositionInfo{{Symbol: "600000.SH", Quantity: 1000, AvgCost: 12}}, nil
}

// 编译期自证：假的取数口/观测口与生产接口同形。
var _ risk.ADTSource = fakeADTSource{}
var _ TurnoverFillRecorder = (*recordingTurnover)(nil)
var _ CooldownStopLossObserver = (*recordingCooldown)(nil)
