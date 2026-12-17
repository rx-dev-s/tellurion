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
// participation_cap=0.005、ADT≈65,743,697 ⇒ 上限 floor(ADT×cap)=328,718 股，请求
// 350,000 股；裁后量再按 A 股整手向下取整为 328,700 股后报送（2026-12-18 B-2）。
func TestExecution_LiquidityClipDrivesSubmittedQuantity(t *testing.T) {
	t.Parallel()

	const (
		requested = 350_000.0
		adt       = 65_743_697.0
		cap       = 0.005
	)
	clipped := math.Floor(adt * cap) // 328,718（风控口径原始裁剪值）
	wantSubmitted := 328_700.0       // 整手（100 股）向下取整后的报送量
	require.Equal(t, 328_718.0, clipped)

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
	assert.Equal(t, wantSubmitted, got[0], "broker 必须收到整手取整后的裁后量（328,700），不是非整手裁后量（328,718）或请求量")
	assert.Equal(t, 0.0, math.Mod(got[0], float64(risk.LotSize)), "报送量必须是 A 股整手整数倍")
	assert.NotEqual(t, requested, got[0], "V42 真栈缺陷：350,000 原量直报 broker")

	var resp struct {
		Quantity          float64 `json:"quantity"`
		RequestedQuantity float64 `json:"requested_quantity"`
		ClippedQuantity   float64 `json:"clipped_quantity"`
		SubmittedQuantity float64 `json:"submitted_quantity"`
		RiskChain         *struct {
			Clip *struct {
				Clipped       bool     `json:"clipped"`
				Quantity      float64  `json:"quantity"`
				Reasons       []string `json:"reasons"`
				BoundsVersion string   `json:"bounds_version"`
			} `json:"clip"`
		} `json:"risk_chain"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, wantSubmitted, resp.Quantity, "回执里的订单数量必须是整手后报送量")
	assert.Equal(t, requested, resp.RequestedQuantity, "响应保留请求量")
	assert.Equal(t, clipped, resp.ClippedQuantity, "响应保留原始裁剪量（风控口径 328,718）")
	assert.Equal(t, wantSubmitted, resp.SubmittedQuantity, "响应保留整手后报送量（328,700）")
	require.NotNil(t, resp.RiskChain, "接线后响应必须带链结论")
	require.NotNil(t, resp.RiskChain.Clip, "裁剪生效时响应必须带裁剪结论（审计可回查）")
	assert.True(t, resp.RiskChain.Clip.Clipped)
	assert.Equal(t, clipped, resp.RiskChain.Clip.Quantity, "risk_chain.clip.quantity 仍是原始裁剪值（不改风控口径）")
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

// TestExecution_ClipBelowOneLotRejectsInsteadOfSubmittingRequested：裁后量不足一手（<100 股）
// 时向下取整为 0，必须 422 拒绝且 broker 零调用 —— 不得按非整手量提交，也不得抬升到 100 股。
func TestExecution_ClipBelowOneLotRejectsInsteadOfSubmittingRequested(t *testing.T) {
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
				Quantity:      99,
				Reasons:       []string{"participation→0.005"},
				BoundsVersion: "clip-lot-regression",
			},
		}}))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":100,"price":10}`)
	require.Equal(t, http.StatusUnprocessableEntity, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), errCodeOrderClipUnexecutable)
	var resp struct {
		Code              string  `json:"code"`
		Gate              string  `json:"gate"`
		RequestedQuantity float64 `json:"requested_quantity"`
		ClippedQuantity   float64 `json:"clipped_quantity"`
		SubmittedQuantity float64 `json:"submitted_quantity"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, errCodeOrderClipUnexecutable, resp.Code)
	assert.Equal(t, string(risk.GateLiquidity), resp.Gate)
	assert.Equal(t, 100.0, resp.RequestedQuantity)
	assert.Equal(t, 99.0, resp.ClippedQuantity, "保留原始裁剪值供风控口径核对")
	assert.Equal(t, 0.0, resp.SubmittedQuantity)
	assert.Empty(t, trader.submitted(), "裁后不足一手时不得触碰 broker（既不报 99，也不抬成 100）")
}

// TestExecution_UnclippedOrderKeepsRequestedQuantity：未裁剪订单保持原量，不套整手取整。
func TestExecution_UnclippedOrderKeepsRequestedQuantity(t *testing.T) {
	t.Parallel()

	const requested = 10_000.0 // 权益 100 万 @10 的 10% 单票上限内，且已是整手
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
			Clip: risk.ClipResult{Symbol: "600000.SH", Clipped: false, Quantity: 99},
		}}))

	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"long","type":"limit","quantity":10000,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, []float64{requested}, trader.submitted(), "未裁剪订单必须保持原量")

	var resp struct {
		Quantity          float64 `json:"quantity"`
		RequestedQuantity float64 `json:"requested_quantity"`
		ClippedQuantity   float64 `json:"clipped_quantity"`
		SubmittedQuantity float64 `json:"submitted_quantity"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, requested, resp.RequestedQuantity)
	assert.Equal(t, requested, resp.SubmittedQuantity)
	assert.Equal(t, 0.0, resp.ClippedQuantity, "未裁剪没有 clipped_quantity（omitempty 不出现或为 0）")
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

	// 350,050 故意不是整手：卖出允许零股申报（ValidateOrderQuantity 对卖出只校验
	// 正数整数），若执行层把开仓侧整手取整套到减仓上会被截成 350,000。
	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"600000.SH","side":"short","type":"limit","quantity":350050,"price":10}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Equal(t, []float64{350_050}, trader.submitted(),
		"减仓不得被开仓侧裁剪截断，也不套整手取整")
}

// TestClipSubmissionRoundsDownToLot 单测钉住执行提交层的整手口径：
// 裁后量向下取整到 risk.LotSize 倍数，原始裁后量保留在 ClippedQuantity；
// 不足一手（或非正）必须报错（不可执行），未裁剪保持请求量。
func TestClipSubmissionRoundsDownToLot(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		report    *riskChainReport
		requested float64
		want      clipSubmissionResult
		wantErr   bool
	}{
		{
			name:      "nil 报告 ⇒ 原量",
			report:    nil,
			requested: 350_000,
			want:      clipSubmissionResult{RequestedQuantity: 350_000, SubmittedQuantity: 350_000},
		},
		{
			name: "未裁剪 ⇒ 原量",
			report: &riskChainReport{Clip: &risk.ClipResult{
				Clipped: false, Quantity: 99,
			}},
			requested: 10_000,
			want:      clipSubmissionResult{RequestedQuantity: 10_000, SubmittedQuantity: 10_000},
		},
		{
			name: "350k/cap 0.005 ⇒ 328,718 裁到 328,700",
			report: &riskChainReport{Clip: &risk.ClipResult{
				Clipped: true, Quantity: 328_718, Reasons: []string{"participation→0.005"},
			}},
			requested: 350_000,
			want: clipSubmissionResult{
				RequestedQuantity: 350_000,
				ClippedQuantity:   328_718,
				SubmittedQuantity: 328_700,
			},
		},
		{
			name: "恰好整手 ⇒ 不变",
			report: &riskChainReport{Clip: &risk.ClipResult{
				Clipped: true, Quantity: 100,
			}},
			requested: 10_000,
			want: clipSubmissionResult{
				RequestedQuantity: 10_000,
				ClippedQuantity:   100,
				SubmittedQuantity: 100,
			},
		},
		{
			name: "裁后不足一手 ⇒ 拒绝（不抬升）",
			report: &riskChainReport{Clip: &risk.ClipResult{
				Clipped: true, Quantity: 99, Reasons: []string{"participation→0.005"},
			}},
			requested: 1_000,
			wantErr:   true,
			want: clipSubmissionResult{
				RequestedQuantity: 1_000,
				ClippedQuantity:   99,
				SubmittedQuantity: 0,
			},
		},
		{
			name: "裁后为 0 ⇒ 拒绝",
			report: &riskChainReport{Clip: &risk.ClipResult{
				Clipped: true, Quantity: 0, Reasons: []string{"position_weight→0.1"},
			}},
			requested: 1_000,
			wantErr:   true,
			want: clipSubmissionResult{
				RequestedQuantity: 1_000,
				SubmittedQuantity: 0,
			},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := clipSubmission(tc.report, tc.requested, "600000.SH")
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// TestNormalizeClippedOrderQuantity_BoardRules 钉住「复用 pkg/risk/lot.go 板块规则」：
// 主板/创业板向下取整到 100 股整手；科创板（>=200）/北交所（>=100）门槛之上保留
// 整股；不足门槛不得抬升（抬升会突破裁剪上限）而判 0（不可执行）。
func TestNormalizeClippedOrderQuantity_BoardRules(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		symbol string
		qty    float64
		want   float64
	}{
		{"主板 328,718 → 328,700", "600000.SH", 328_718, 328_700},
		{"主板 100 → 100", "600000.SH", 100, 100},
		{"主板 150 → 100", "600000.SH", 150, 100},
		{"主板 99 不足一手 ⇒ 不抬升", "600000.SH", 99, 0},
		{"创业板 328,718 → 328,700", "300750.SZ", 328_718, 328_700},
		{"科创板 328,718 门槛之上保留整股", "688981.SH", 328_718, 328_718},
		{"科创板 150 不足 200 ⇒ 不抬升", "688981.SH", 150, 0},
		{"北交所 150 门槛之上保留整股", "830799.BJ", 150, 150},
		{"北交所 99 不足 100 ⇒ 不抬升", "830799.BJ", 99, 0},
		{"非正数 ⇒ 0", "600000.SH", 0, 0},
		{"负数 ⇒ 0", "600000.SH", -100, 0},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, normalizeClippedOrderQuantity(tc.qty, tc.symbol))
		})
	}
}
