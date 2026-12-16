package main

// 2026-12-17 V42 真栈阻断缺陷的 HTTP 回归腿：
//
//   `POST /api/execution/orders` 在流动性裁剪生效时曾按**原始数量**报送
//   （`riskChainReport` 没带出 `OrderChainDecision.Clip`）。本文件钉三件事：
//     1. 裁后量 > 0 ⇒ broker 收到的数量是裁后值（不是请求量）；
//     2. 裁后量 == 0 ⇒ 422 拒绝且 broker 零调用（不得静默按原量提交）；
//     3. 减仓（卖出）不被开仓侧裁剪截断（与 `CheckOrder` ④ / `Firewall.AdmitReduce` 同源）。

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"sync"
	"testing"

	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/backtest"
	"tellurion/pkg/domain"
	"tellurion/pkg/risk"
	"tellurion/pkg/trading"
)

// clipPortfolioReader 是「权益 1 亿、参考价 10」的账户事实替身。
//
// 用 1 亿而不是 100 万是为了让 350,000 股 @10（名义 350 万）只占 3.5%，
// 低于 10% 单票上限 —— 这样被裁的只能是流动性门，而不是硬边界门。
type clipPortfolioReader struct{}

func (clipPortfolioReader) AccountView(context.Context) (risk.AccountView, error) {
	return risk.AccountView{Equity: 100_000_000}, nil
}

func (clipPortfolioReader) ReferencePrice(context.Context, string) (float64, error) {
	return 10, nil
}

// quantityRecordingTrader 记录每次 SubmitOrder 的数量（判据看的是 broker 侧收到什么）。
type quantityRecordingTrader struct {
	*countingTrader
	mu   sync.Mutex
	qtys []float64
}

func (t *quantityRecordingTrader) SubmitOrder(ctx context.Context, symbol string, dir cdom.Direction,
	orderType domain.OrderType, qty, price float64) (*trading.OrderResult, error) {
	t.mu.Lock()
	t.qtys = append(t.qtys, qty)
	t.mu.Unlock()
	return t.countingTrader.SubmitOrder(ctx, symbol, dir, orderType, qty, price)
}

func (t *quantityRecordingTrader) submitted() []float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]float64(nil), t.qtys...)
}

// TestExecution_LiquidityClipDrivesSubmittedQuantity 是 V42 真栈场景的 handler 级回归：
// participation_cap=0.005、ADT≈65,743,697 ⇒ 上限 floor(ADT×cap) 股，请求 350,000 股。
func TestExecution_LiquidityClipDrivesSubmittedQuantity(t *testing.T) {
	t.Parallel()

	const (
		requested = 350_000.0
		adt       = 65_743_697.0
		cap       = 0.005
	)
	want := math.Floor(adt * cap) // 328,718

	gate, err := risk.NewStandardRiskEngine(risk.BuiltinPolicy(), clipPortfolioReader{}, nil)
	require.NoError(t, err)

	bounds := risk.Bounds{
		MaxPositionWeight: 0.10,
		MaxLeverage:       risk.ManualOrderLeverage,
		ParticipationCap:  cap,
		BoundsVersion:     "clip-consume-regression",
	}
	preset, err := risk.ManualOrderPresetWith(risk.GateLiquidity)
	require.NoError(t, err)
	chain, err := risk.NewOrderChain(risk.OrderChainConfig{
		Bounds:  bounds,
		Presets: []risk.GatePreset{preset},
	})
	require.NoError(t, err)

	caliber := backtest.ADTCaliber()
	trader := &quantityRecordingTrader{countingTrader: &countingTrader{}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(gate),
		WithExecutionOrderChain(chain),
		WithExecutionADT(fakeADTSource{caliber: caliber, volume: adt}, caliber))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":350000,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	got := trader.submitted()
	require.Len(t, got, 1, "订单必须报送一次")
	assert.Equal(t, want, got[0], "broker 必须收到裁后量（流动性门参与率上限），不是请求量")
	assert.NotEqual(t, requested, got[0], "V42 真栈缺陷：350,000 原量直报 broker")

	var resp struct {
		Quantity  float64 `json:"quantity"`
		RiskChain *struct {
			Clip *struct {
				Clipped       bool     `json:"clipped"`
				Quantity      float64  `json:"quantity"`
				Reasons       []string `json:"reasons"`
				BoundsVersion string   `json:"bounds_version"`
			} `json:"clip"`
		} `json:"risk_chain"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, want, resp.Quantity, "回执里的订单数量也必须是裁后量")
	require.NotNil(t, resp.RiskChain, "接线后响应必须带链结论")
	require.NotNil(t, resp.RiskChain.Clip, "裁剪生效时响应必须带裁剪结论（审计可回查）")
	assert.True(t, resp.RiskChain.Clip.Clipped)
	assert.Equal(t, want, resp.RiskChain.Clip.Quantity)
	assert.Contains(t, resp.RiskChain.Clip.Reasons, "participation→0.005",
		"裁剪依据（参与率）必须随结论保留")
	assert.Equal(t, bounds.BoundsVersion, resp.RiskChain.Clip.BoundsVersion)
}

// TestExecution_ClipToZeroRejectsInsteadOfSubmittingRequested：裁剪后没有可执行量时
// 必须 422 且 broker 零调用 —— 不得回退到「按原量提交」。
func TestExecution_ClipToZeroRejectsInsteadOfSubmittingRequested(t *testing.T) {
	t.Parallel()

	trader := &quantityRecordingTrader{countingTrader: &countingTrader{}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(stubOrderChain{decision: risk.OrderChainDecision{
			Allowed:          true,
			Preset:           risk.SourceManualOrder,
			GateOrderVersion: risk.GateOrderVersion,
			GateOrderHash:    risk.GateOrderHash(),
			Gates: []risk.GateAssessment{
				{Gate: risk.GateBounds, Class: risk.GateClassClip, Position: 4, Status: risk.GateStatusPass},
				{Gate: risk.GateLiquidity, Class: risk.GateClassClip, Position: 5,
					Status: risk.GateStatusNotEvaluated, Reason: "参与率上限未登记"},
			},
			Clip: risk.ClipResult{
				Symbol:        "600000.SH",
				Clipped:       true,
				Quantity:      0,
				Reasons:       []string{"position_weight→0.1"},
				BoundsVersion: "clip-consumer-test",
			},
		}}))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusUnprocessableEntity, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), errCodeOrderClipUnexecutable)
	assert.Contains(t, w.Body.String(), `"gate":"bounds"`)
	assert.Empty(t, trader.submitted(), "裁剪后无可执行量时不得触碰 broker")
}

// TestExecution_ReduceOrderIsNotTruncatedByOpenSideClip：卖出不受开仓侧裁剪影响。
//
// 闸门链的裁剪是开仓语义（`CheckOrder` ④ 对卖出跳过权重、`Firewall.AdmitReduce`
// 明确不阻断减仓）。把买入侧的权重/流动性结论套到卖出上，会把「清仓」截成
// 「卖 10%」，是新增风险而不是执行风控。
func TestExecution_ReduceOrderIsNotTruncatedByOpenSideClip(t *testing.T) {
	t.Parallel()

	trader := &quantityRecordingTrader{countingTrader: &countingTrader{}}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)),
		WithExecutionOrderChain(stubOrderChain{decision: risk.OrderChainDecision{
			Allowed:          true,
			Preset:           risk.SourceManualOrder,
			GateOrderVersion: risk.GateOrderVersion,
			GateOrderHash:    risk.GateOrderHash(),
			Gates: []risk.GateAssessment{
				{Gate: risk.GateBounds, Class: risk.GateClassClip, Position: 4, Status: risk.GateStatusPass},
			},
			Clip: risk.ClipResult{
				Symbol:        "600000.SH",
				Clipped:       true,
				Quantity:      10,
				Reasons:       []string{"position_weight→0.1"},
				BoundsVersion: "clip-consumer-test",
			},
		}}))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"short","type":"limit","quantity":350000,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, []float64{350_000}, trader.submitted(),
		"减仓不得被开仓侧裁剪截断")
}
