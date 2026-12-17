package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"github.com/ruoxizhnya/tellurion-kit/httpserver"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	apperrors "github.com/ruoxizhnya/tellurion-kit/errors"
	"go.opentelemetry.io/otel/attribute"
	"tellurion/pkg/auth"
	"tellurion/pkg/observability"
	"tellurion/pkg/persistence"
	"tellurion/pkg/risk"
	"tellurion/pkg/trading"
)

import "tellurion/pkg/domain"

// P1-15 (Sprint 6, ODR-021): execution service merged into analysis
// service. The endpoints below mirror the original
// cmd/execution/main.go routes (HTTP method, path, request body,
// response shape) so existing clients only need to retarget at
// `analysis-service:8085/api/execution/*` instead of
// `execution-service:8084/*`. Path prefix `/api` is added; the
// rest of the surface is byte-compatible.
//
// The handler wraps a trading.LiveTrader (生产 = pkg/brokerhttp 的 broker
// HTTP 通道；测试注入替身) so the HTTP layer stays a thin shim — the
// same instance the backtest engine bridges to via `SetLiveTrader` is
// also exposed over HTTP for operator-driven paper trading.

type ExecutionHandler struct {
	trader trading.LiveTrader
	logger zerolog.Logger

	// emergencyToken is the bearer token required to invoke
	// EmergencyFlatten via the HTTP endpoint. Empty token means
	// the endpoint is disabled. P2-3 (ODR-026): the token is
	// configured via `trading.emergency_token` in the analysis
	// service config; see config/analysis-service.yaml.
	emergencyToken string

	// authSvc, when non-nil and enabled, gates the order-mutating
	// endpoints behind RequireRole(trader, admin). AUD-02 (ODR-065 H5).
	//
	// Note this is NOT applied to /emergency-flatten — see
	// RegisterRoutes for why that endpoint keeps its token-only gate.
	authSvc *auth.Service

	// riskGate 是订单报送前的同步裁决闸门（P1a④，ODR-075 D1）：
	// `risk.RiskEngine.CheckOrder`。nil = 未装配 ⇒ createOrder **拒绝**
	// （503），不做「没闸门就直接发」的静默旁路。
	riskGate risk.RiskEngine

	// orderChain 是 V-42.P4 的闸门链（顺序单点在 pkg/risk）。
	//
	// 手工单按 `risk.SourceManualOrder` 声明适用集：只有装配层真的接上输入的
	// 门才进适用集；其余落第三态（not_evaluated）并逐条写原因 —— 未评估**不得**
	// 显示成通过，也不因缺输入把整单拒掉（2026-12-01 裁决）。输入腿接线见
	// CORE-V2-W5-V42-MANUAL-ORDER-SOURCES 与 main.go 的装配判据。
	//
	// 类型是接口而非 `*risk.OrderChain`：入口必须能被证明「未知状态映射成 503」，
	// 而真实链不会产出词表外状态（它自己就守着），所以留一个可在测试里注入的缝。
	orderChain OrderChainEvaluator

	// quoteReader 是「带 as-of 的参考价」取数口（V-42.P4 输入新鲜度，E-V42-7）。
	//
	// nil = 未接线：新鲜度门在装配层就不会被声明成适用（见 main.go 的装配判据），
	// 而不是在请求期悄悄跳过。接线后取数失败/零 as-of 一律交给门判 not_evaluated。
	quoteReader risk.ReferenceQuoteReader

	// ledger 是订单账本（F9 / ODR-078 D8）。nil = 未接线：账本读面与对账端点
	// 返回 503，但**不阻塞下单**——账本是旁路留痕，不是订单前置条件。
	ledger persistence.OrderLedger

	// adtSource 是流动性门的 ADT 取数口（V-34 / I-V34.P5）。
	//
	// 只在**治理面已登记参与率上限**时装配（见 main.go 的适用性判据）：
	// 未登记时流动性门不在适用集，取一次数也没有消费者。取不到 ADT 时留零值，
	// 由门判 not_evaluated —— 零不是「没有流动性」，是「没有结论」。
	adtSource  risk.ADTSource
	adtCaliber risk.ADTCaliber

	// turnoverRecorder 是换手日账的成交侧生产入口（V-35.P3）。
	//
	// nil = 未配置账户/日度比例：本进程不记手工单成交（不编造账户归属）。
	// 非 nil 时**只对真实成交**记账；写失败只记日志，不阻塞订单（订单已在
	// 券商侧生效，把记账失败翻译成下单失败会诱导重复下单）。
	turnoverRecorder TurnoverFillRecorder

	// cooldownObserver 是冷静期触发侧的唯一生产入口（V-35.P1 / PersistentCooldown）。
	//
	// nil = 未装配持久化控制器：本进程不产生冷却观测。非 nil 时只在「卖出成交 +
	// 成交前成本已知 + 权益已知」时喂观测 —— 缺任一事实不猜，避免用默认值触发冷却。
	cooldownObserver CooldownStopLossObserver

	mu     sync.RWMutex
	orders map[string]*trading.OrderResult
	// orderQueue 维护 orders 的插入顺序（REV-23(2)）：封顶驱逐时按它
	// 弹最旧。与 orders 同一把 mu 保护。
	orderQueue []string
}

// maxCachedOrders 是 handler 内存缓存的订单上限（REV-23(2)）。与同仓
// 既有先例对齐（backtest jobs cap 100 / alerts cap 1000）——这里缓存
// 的是慢查询旁路结果而非权威账本，1000 单足够 listOrders 的展示窗口。
const maxCachedOrders = 1000

// ExecutionHandlerOption configures an ExecutionHandler.
type ExecutionHandlerOption func(*ExecutionHandler)

// WithExecutionAuth enables RBAC on the order-mutating execution
// endpoints (POST /orders, POST /orders/:id/cancel).
//
// Requires trader or admin; viewer tokens get 403. Read endpoints
// (GET orders/positions/account) stay open to any authenticated role.
//
// When svc is nil or disabled this is a no-op (open-access mode).
func WithExecutionAuth(svc *auth.Service) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.authSvc = svc }
}

// WithExecutionRiskGate 注入订单报送前的同步裁决闸门（P1a④，ODR-075 D1）。
//
// 这是**必填**装配项：生产由 `assembleKernel` 构造（限额来自 risk 快照或
// 出厂默认，持仓事实来自 broker 通道）。未注入时 createOrder 一律 503 ——
// 宁可拒绝，也不让订单绕过 `risk.CheckOrder` 直达 broker（那正是 P1a④
// 要钉住的边界）。handler 单测可用真实的 `*risk.StandardRiskEngine` 注入。
func WithExecutionRiskGate(gate risk.RiskEngine) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.riskGate = gate }
}

// OrderChainEvaluator 是闸门链的执行面（生产实现是 `*risk.OrderChain`）。
//
// 抽成接口只为一件事：让「入口把未知闸门状态映射成 503」这条路径可以从 HTTP 入口
// 验到（真实链不会产出词表外状态，它自己就守着）。
type OrderChainEvaluator interface {
	// EvaluateContext 是链的唯一执行入口：ctx 供需要外部取数的门（交易时钟新鲜度）
	// 使用，取不到就判「不可判」，不因超时/取消记 pass。
	EvaluateContext(context.Context, risk.OrderChainRequest) (risk.OrderChainDecision, error)
}

// WithExecutionOrderChain 注入 V-42.P4 闸门链（顺序单点在 `pkg/risk`）。
//
// 与 `WithExecutionRiskGate` 是两个层次：`CheckOrder` 裁**订单**（数量/停牌/单票
// 权重），闸门链裁**参数包意图的整链顺序**（新鲜度/熔断/冷静期/换手/边界/流动性）。
// 二者不得互相替代（ADR-046 §5.4）。
//
// nil = 未接线：行为与接线前一致，但启动日志必须点名（不静默）。
func WithExecutionOrderChain(chain OrderChainEvaluator) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.orderChain = chain }
}

// WithExecutionLedger 注入订单账本（F9 / ODR-078 D8）。
//
// 这是**可选**装配项：未注入时下单照旧、账本读面与对账端点显式 503。
// 生产由 main.go 用 storage.NewPostgresOrderLedger(deps.Store) 注入。
func WithExecutionLedger(l persistence.OrderLedger) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.ledger = l }
}

// WithExecutionReferenceQuote 注入带 as-of 的参考价取数口（V-42.P4 输入新鲜度）。
//
// 它只服务新鲜度门，不替换 `CheckOrder` 的 `PortfolioReader`：权重折算仍走
// `ReferencePrice`，这里只补「这个价对应哪一刻」。
func WithExecutionReferenceQuote(reader risk.ReferenceQuoteReader) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.quoteReader = reader }
}

// TurnoverFillRecorder 是换手日账的成交侧写入口（生产实现见 wiring）。
//
// 参数只带一次成交的**事实**：成交前权益（开账冻结用）、标的、方向、幂等键、
// 名义额、成交时刻。账户作用域与日度比例由实现方持有（部署事实，不在请求里）。
type TurnoverFillRecorder interface {
	RecordManualFill(ctx context.Context, equity float64, symbol, side, fillRef string, notional float64, filledAt time.Time) error
}

// WithExecutionTurnoverRecorder 注入换手日账的成交侧生产入口（V-35.P3）。
//
// 未配置账户/日度比例时不注入：那意味着本进程不能给成交归属一个账户，
// 而不是「用默认账户凑一个」。
func WithExecutionTurnoverRecorder(recorder TurnoverFillRecorder) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.turnoverRecorder = recorder }
}

// CooldownStopLossObserver 是冷静期触发侧的写入口（生产实现见 wiring）。
type CooldownStopLossObserver interface {
	ObserveManualSell(ctx context.Context, symbol string, day time.Time, realizedPnL, equity float64) error
}

// WithExecutionCooldownObserver 注入冷静期触发侧（V-35.P1，落库由实现方完成）。
func WithExecutionCooldownObserver(observer CooldownStopLossObserver) ExecutionHandlerOption {
	return func(h *ExecutionHandler) { h.cooldownObserver = observer }
}

// WithExecutionADT 注入流动性门的 ADT 取数口与口径（V-34 / I-V34.P5）。
//
// 只在治理面已登记参与率上限时注入；取数失败由门判 not_evaluated，不阻塞下单。
func WithExecutionADT(source risk.ADTSource, caliber risk.ADTCaliber) ExecutionHandlerOption {
	return func(h *ExecutionHandler) {
		h.adtSource = source
		h.adtCaliber = caliber
	}
}

// riskChainReport 是闸门链在本次订单上的结论：**总体结论 + 逐门明细**。
//
// 为什么必须两样都有：六道门全 `not_evaluated` 时，只给明细读起来仍然像「过了」。
// 总体结论由 `risk.OrderChainDecision.Verdict/Summary` 派生（唯一口径），
// 空集必须显式标成「本次订单未经任何风控闸门裁决」，不许让调用方自己从六个字段推。
type riskChainReport struct {
	Preset           risk.OrderSource      `json:"preset"`
	Verdict          risk.ChainVerdict     `json:"verdict"`
	Summary          string                `json:"summary"`
	GateOrderVersion string                `json:"gate_order_version"`
	GateOrderHash    string                `json:"gate_order_hash"`
	Evaluated        int                   `json:"evaluated"`
	NotEvaluated     int                   `json:"not_evaluated"`
	Gates            []risk.GateAssessment `json:"gates"`
	// Clip 是裁剪类门的结论（V-33/V-34）：裁剪后的数量/权重、被裁维度原因与
	// 边界身份（版本 + 内容摘要）。
	//
	// 它**不是展示字段**：执行入口按 `Clipped` + `Quantity` 决定实际报送量
	// （2026-12-17 V42 真栈缺陷：裁剪在 `applyLiquidity` 内生效，但结论没有
	// 传出链，入口仍按请求量报单）。nil = 本次没有可消费的裁剪结论（无裁剪，
	// 或该方向不适用裁剪语义——见 `evaluateOrderChain` 的方向判定）。
	Clip *risk.ClipResult `json:"clip,omitempty"`
}

// createOrderResponse 保持与 `trading.OrderResult` 的既有字段一致（嵌入展平），
// 只多一个 `risk_chain`：老客户端解到同名 struct 时忽略未知字段，不破坏兼容。
type createOrderResponse struct {
	*trading.OrderResult
	RiskChain *riskChainReport `json:"risk_chain,omitempty"`
	// Recovered 表示这笔单**没有**在本次调用里正常受理：提交超时/通道不可用后，
	// 按同一 client_order_id 查单确认订单已在柜台存在（F9）。调用方据此知道
	// 「不是新成交、是之前那笔被找回来了」，不得重复下单。
	Recovered bool `json:"recovered,omitempty"`
	// 三个数量让「风控口径」与「订单有效性」可区分（2026-12-18 B-2 整手取整）：
	// requested_quantity = 请求量；clipped_quantity = 裁剪门给出的原始裁后量
	// （与 risk_chain.clip.quantity 同值，风控口径不做整手取整）；submitted_quantity
	// = 按 A 股整手向下取整后真正报送 broker 的量。未裁剪时 clipped 省略。
	RequestedQuantity float64 `json:"requested_quantity,omitempty"`
	ClippedQuantity   float64 `json:"clipped_quantity,omitempty"`
	SubmittedQuantity float64 `json:"submitted_quantity,omitempty"`
}

// accountFacts 暴露 CheckOrder 的账户事实读取面（权重与参考价的**单一来源**）。
//
// 生产实现是 `*risk.StandardRiskEngine`；拿不到就返回 nil，由调用方按
// 「硬边界门无法裁决」拒绝（503），绝不退化成「权重 0 合法」。
func (h *ExecutionHandler) accountFacts() risk.AccountFacts {
	provider, ok := h.riskGate.(interface{ AccountFacts() risk.AccountFacts })
	if !ok {
		return nil
	}
	return provider.AccountFacts()
}

// evaluateOrderChain 用**当前来源的适用集**跑一次闸门链。
//
// 返回 (report, verdict, err)：`verdict.Allowed=false` = 业务拒绝（`Gate` 点名
// 哪道门、`DecisionID` 回链请求的决策身份——转换时**不许把 Gate 丢掉**）；
// err 非 nil = 装配错误（503）。
//
// 未接线闸门链时返回 Allowed=true 的 verdict：本层次没有拒绝，但仍携带身份 ——
// 「没装链」不等于「没身份」，两件事不能互相掩盖。
func (h *ExecutionHandler) evaluateOrderChain(ctx context.Context, req createOrderRequest) (*riskChainReport, risk.Verdict, orderChainFacts, error) {
	if h.orderChain == nil {
		return nil, risk.Verdict{Allowed: true, DecisionID: req.DecisionID}, orderChainFacts{}, nil
	}
	// 手工单只提供它能证明的事实：标的、价格，以及**硬边界门**需要的目标权重。
	// 权重用 `quantity × 参考价 / 权益`，权益与参考价来自 `CheckOrder` 同一个
	// `PortfolioReader`（单一来源，不在 handler 里另算市值）。ADT 留零：本链没有
	// ADT 取数口 —— 流动性门若适用（`participation_cap` 已登记）会按「不可判」记
	// `not_evaluated` 并点名缺读数，不拿零去算容量；一旦有人把某道门改成适用而链上
	// 没有配置，`OrderChain.Evaluate` 会以装配错误拒绝（503），而不是拿零去算。
	chainReq := risk.OrderChainRequest{
		Source:   risk.SourceManualOrder,
		Symbol:   req.Symbol,
		Leverage: risk.ManualOrderLeverage,
		Price:    req.Price,
	}
	// 手工单的适用集里有硬边界门：没有账户事实就判不了，不许拿零权重通过。
	facts := h.accountFacts()
	if facts == nil {
		return nil, risk.Verdict{}, orderChainFacts{}, errors.New(
			"风险: 账户事实读取面不可用（riskGate 不提供 AccountFacts）—— 硬边界门无法裁决，拒绝上报（不把未知当成权重 0）")
	}
	weight, refPrice, equity, err := risk.OrderTargetWeight(ctx, facts, req.Symbol, req.Quantity, req.Price)
	if err != nil {
		// 折不出权重 ⇒ 硬边界门无法裁决。这不是「权重 0 合法」，按依赖不可用
		// 拒绝（503），不回 201。
		return nil, risk.Verdict{}, orderChainFacts{}, err
	}
	chainReq.TargetWeight = weight
	chainReq.Price = refPrice
	chainReq.Equity = equity

	// 决策时刻只在这里取一次（链内不读钟，ADR-044 D3）：它既是新鲜度的右端点，
	// 也是「as-of 不得在未来」的上界。
	decisionTime := time.Now()
	chainReq.Freshness = risk.FreshnessObservation{DecisionTime: decisionTime}
	if h.quoteReader != nil {
		quote, quoteErr := h.quoteReader.ReferenceQuote(ctx, req.Symbol, decisionTime)
		if quoteErr != nil {
			// 取不到带 as-of 的价不是「新鲜」也不是「过期」：留零值交给门判不可判，
			// 并把取数失败如实记进日志（响应里的 reason 只点名「取数口没有给出」）。
			h.logger.Warn().Err(quoteErr).Str("symbol", req.Symbol).
				Msg("reference quote with as-of unavailable — freshness gate will report not_evaluated, never pass")
		} else {
			chainReq.Quote = quote
		}
	}

	// 流动性门（V-34 / I-V34.P5）：ADT 取数口只在治理面登记了参与率上限时装配。
	// 取不到就留零值 —— 门会把「没有结论」记成 not_evaluated，不会把 0 当容量。
	if h.adtSource != nil {
		input, adtErr := risk.ResolveADT(h.adtCaliber, h.adtSource, req.Symbol, decisionTime)
		if adtErr != nil {
			h.logger.Warn().Err(adtErr).Str("symbol", req.Symbol).
				Msg("ADT unavailable — liquidity gate will report not_evaluated, never treat 0 as capacity")
		} else {
			chainReq.ADT = input.ADT
			chainReq.ADTAsOf = input.AsOf
		}
	}

	decision, err := h.orderChain.EvaluateContext(ctx, chainReq)
	if err != nil {
		return nil, risk.Verdict{}, orderChainFacts{}, err
	}
	report := &riskChainReport{
		Preset:           decision.Preset,
		Verdict:          decision.Verdict(),
		Summary:          decision.Summary(),
		GateOrderVersion: decision.GateOrderVersion,
		GateOrderHash:    decision.GateOrderHash,
		Gates:            decision.Gates,
	}
	evaluated, notEvaluated, err := countGateAssessments(decision.Gates)
	if err != nil {
		return nil, risk.Verdict{}, orderChainFacts{}, err
	}
	report.Evaluated = evaluated
	report.NotEvaluated = notEvaluated
	// 裁剪结论必须随报告带出（V42 真栈缺陷根因）：`Evaluate` 已经在
	// `decision.Clip` 里给出裁剪后的数量/权重，但此前 `riskChainReport` 只
	// 搬了逐门明细，入口拿不到「裁后量」就只能按请求量报单。
	//
	// 只搬**已发生裁剪**且**方向适用**的结论：
	//   - 未裁剪时留 nil —— 入口按请求量报单，行为逐字节不变；
	//   - 卖出/平仓不搬 —— 闸门链的裁剪是开仓侧语义（与 `CheckOrder` ④ 跳过
	//     卖出权重、`Firewall.AdmitReduce` 不阻断减仓同源）；把买入侧的权重/
	//     流动性上限套到减仓上会把「全部卖出」截成「卖 10%」，那是新增风险
	//     而不是执行风控结论。
	if decision.Clip.Clipped && !isSellDirection(req.Direction) {
		clip := decision.Clip
		report.Clip = &clip
	}
	// 转换点：Gate 与 DecisionID 一并带出（`ToOrderVerdict` 是唯一转换实现，
	// 拒绝时 Gate 非空；放行时留空）。丢掉 Gate 等于让调用方去猜。
	verdict := decision.ToOrderVerdict(req.DecisionID)
	// 成交侧生产者要用**本次裁决的同一份权益**，不在成交后再取一次账户快照 ——
	// 两份权益会拼出「闸门用 A、记账用 B」的两套口径。
	return report, verdict, orderChainFacts{Equity: equity}, nil
}

// orderChainFacts 是本次闸门裁决使用的账户事实，供成交侧生产者复用。
type orderChainFacts struct {
	Equity float64
}

// countGateAssessments 按**穷举三态**统计逐门结论。
//
// 为什么不能写成 `if not_evaluated {…} else {…}`：空字符串/未来新增的状态会掉进
// else 被算成「已评估」，产出「evaluated=6 且 verdict=not_adjudicated」这种自相
// 矛盾的响应 —— 恰恰是把「未评估」洗成「评估过」。未知状态一律报错（调用方 503），
// 既不算已评估也不算未评估。
func countGateAssessments(gates []risk.GateAssessment) (evaluated, notEvaluated int, err error) {
	for _, gate := range gates {
		switch gate.Status {
		case risk.GateStatusPass, risk.GateStatusReject:
			evaluated++
		case risk.GateStatusNotEvaluated:
			notEvaluated++
		default:
			return 0, 0, fmt.Errorf(
				"闸门 %s 的状态 %q 不在三态词表内 —— 未知状态既不算已评估也不算未评估，拒绝产出可能被读成「已裁决」的响应",
				gate.Gate, gate.Status)
		}
	}
	return evaluated, notEvaluated, nil
}

// NewExecutionHandler constructs an ExecutionHandler. The trader is
// the process's execution channel (生产 = broker HTTP); the same
// instance should also be passed to the backtest engine via
// SetLiveTrader so HTTP-driven paper orders are visible to backtest
// bridge (and vice versa).
//
// emergencyToken is the bearer token required for the
// emergency-flatten endpoint. Pass "" to disable the endpoint
// entirely (returns 404). Tokens are compared using
// crypto/subtle.ConstantTimeCompare to prevent timing attacks.
func NewExecutionHandler(trader trading.LiveTrader, logger zerolog.Logger, emergencyToken string, opts ...ExecutionHandlerOption) *ExecutionHandler {
	h := &ExecutionHandler{
		trader:         trader,
		logger:         logger.With().Str("component", "execution_handler").Logger(),
		emergencyToken: emergencyToken,
		orders:         make(map[string]*trading.OrderResult),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// RegisterRoutes wires the execution endpoints under /api/execution
// on the supplied router. Legacy root-level paths
// (/orders, /orders/:id, /orders/:id/cancel, /positions, /account)
// are also registered for backward compat.
//
// RBAC (AUD-02, ODR-065 H5): the order-mutating endpoints are gated
// behind RequireRole(trader, admin) — on BOTH the /api/execution
// group and the legacy root paths. Guarding only the prefixed group
// would leave /orders as an unauthenticated side door to the same
// handler, which is exactly the kind of half-covered surface this
// audit was about.
//
// The legacy paths are gated identically rather than more loosely:
// same handler, same resource, same authority required. There is no
// caller for which the legacy path should be a privilege escalation.
//
// /emergency-flatten is deliberately NOT gated by role. It already
// requires a server-configured bearer token (constant-time compared)
// plus a matching confirmation_token. Adding a JWT dependency would
// make the kill switch unusable precisely when the auth service is
// the thing that is broken — which is when an operator most needs to
// flatten. Two independent gates, but the surviving one is the one
// that does not depend on a working auth path.
func (h *ExecutionHandler) RegisterRoutes(router *gin.Engine) {
	execGroup := router.Group("/api/execution")
	{
		// Mutating: trader or admin.
		execGroup.POST("/orders", h.requireTrader(), h.createOrder)
		execGroup.POST("/orders/:id/cancel", h.requireTrader(), h.cancelOrder)

		// Read-only: any authenticated role (viewer included).
		execGroup.GET("/orders", h.listOrders)
		execGroup.GET("/orders/:id", h.getOrder)
		execGroup.GET("/positions", h.getPositions)
		execGroup.GET("/account", h.getAccount)

		// P2-3 (ODR-026): kill-switch endpoint. The token is
		// checked inline (see emergencyFlattenHandler); the route
		// is registered even when the token is empty so a
		// misconfigured token returns 503 instead of 404.
		execGroup.POST("/emergency-flatten", h.emergencyFlattenHandler)

		// F9（ODR-078 D8）：订单账本读面与对账。路径用 /ledger 而不是
		// /orders/ledger —— 避免与 /orders/:id 的静态/参数路由混排。
		execGroup.GET("/ledger", h.listLedgerOrders)
		execGroup.POST("/ledger/reconcile", h.requireTrader(), h.reconcileLedgerOrders)
	}

	// Legacy compatibility routes (no /api/execution prefix).
	// Same authority as their /api/execution counterparts.
	router.POST("/orders", h.requireTrader(), h.createOrder)
	router.POST("/orders/:id/cancel", h.requireTrader(), h.cancelOrder)
	router.GET("/orders", h.listOrders)
	router.GET("/orders/:id", h.getOrder)
	router.GET("/positions", h.getPositions)
	router.GET("/account", h.getAccount)
}

// requireTrader returns the RBAC middleware for order-mutating
// endpoints, or a no-op middleware when auth is not wired/enabled.
//
// Returning a handler (rather than passing nil) keeps the gin handler
// chain shape identical across configurations, so a route registered
// in dev mode has the same arity as one in prod mode.
func (h *ExecutionHandler) requireTrader() gin.HandlerFunc {
	if h.authSvc == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return h.authSvc.RequireRole(auth.RoleTrader, auth.RoleAdmin)
}

// createOrderRequest mirrors the original cmd/execution request body.
//
// 2026-12-07（V3 M1 §5.3）：新增**必填** `decision_id` —— 手工单必须引用一条
// 已存在的决策（`risk.OrderIntent.DecisionID` 空即拒是 fail-closed 不变量）。
// 这里是**有意的 API 收紧**：服务端不生成、不派生、不放行空串（uuid / 时间 /
// 订单号顶替都不许），缺字段 ⇒ 400 `decision_id_required`。
type createOrderRequest struct {
	Symbol    string           `json:"symbol" binding:"required"`
	Direction cdom.Direction   `json:"side" binding:"required"`
	OrderType domain.OrderType `json:"type"`
	Quantity  float64          `json:"quantity" binding:"required,gt=0"`
	Price     float64          `json:"price"`
	// DecisionID 是生成本单的决策身份（32 位小写 hex，由产出 RebalanceDecision 的
	// 那一处生成一次）。字段无 binding tag：缺失/空白要回**专用错误码**，
	// 而不是 gin 的通用 binding 文案。
	DecisionID string `json:"decision_id"`
	// ClientOrderID 是订单意图幂等键（F9）。调用方生成、重试复用同一值；
	// 缺省 = 由 broker 通道生成（legacy），生产 UI 必须带上。
	ClientOrderID string `json:"client_order_id"`
}

// errCodeDecisionIDRequired 是「手工单请求缺 decision_id」的错误码。
//
// 与 `risk.ErrCodeRiskRejected`（422，订单被风控拒绝）区分开：这是**请求不合法**
// （400），调用方应当补上决策引用后重试，而不是改参数。
const errCodeDecisionIDRequired = "decision_id_required"

// errCodeOrderClipUnexecutable 是「裁剪类闸门产出 0 股」的错误码。
//
// 与 `risk.ErrCodeRiskRejected` 区分：那不是某道门命中拒绝，而是链给出的裁后量
// 无法成为一笔可申报订单（例如只裁了权重、流动性门本链未参与，链说不出可执行
// 股数）。调用方应按响应里的 `gate`（裁剪来源）与 `risk_chain.clip.reasons`
// 调整请求或补输入后重试 —— **不得**按原量重下（那正是本条要治的缺陷）。
const errCodeOrderClipUnexecutable = "order_clip_unexecutable"

// clipSubmissionResult 是裁剪结论落成报送量的三量记录：
// requested = 请求量；Clipped = 链给出的原始裁后量（风控口径）；
// submitted = 实际报送 broker 的量（裁后开仓量按 A 股整手向下取整后）。
type clipSubmissionResult struct {
	RequestedQuantity float64
	ClippedQuantity   float64
	SubmittedQuantity float64
}

// normalizeClippedOrderQuantity 把裁后的开仓量按**对应板块**的申报规则归一。
//
// 直接复用 `pkg/risk/lot.go` 的唯一规则实现 `risk.NormalizeOrderQuantity`：
// 主板/创业板整手（100 股）、科创板最小 200 股、北交所最小 100 股（后两者在
// 门槛之上允许 1 股递增）—— 不在执行层另写一份 100 的硬编码。
//
// 与普通下单归一的关键差异：归一结果**超过**原始裁剪量时返回 0（不可执行）。
// `NormalizeOrderQuantity` 会把不足门槛的量抬升到最小申报量（如主板 99 → 100），
// 但裁剪是风控上限，抬升就是突破上限；宁可 422「不可执行」，也不放大到上限之上。
// 只用于**已被裁剪**的开仓量：未裁剪订单按原量提交（请求量已由 CheckOrder 的
// 数量规则校验），减仓/卖出不套用（零股卖不截断）。
func normalizeClippedOrderQuantity(quantity float64, symbol string) float64 {
	if !(quantity > 0) {
		return 0
	}
	normalized := risk.NormalizeOrderQuantity(quantity, symbol)
	if normalized > quantity {
		return 0
	}
	return normalized
}

// clipSubmission 把链的裁剪结论落成**实际报送量**（2026-12-17 V42 真栈缺陷；
// 2026-12-18 B-2 补板块申报规则归一）。
//
// 语义只取 `risk.ClipResult` 既有定义：`Clipped=false` ⇒ 没有裁剪，原样返回；
// `Clipped=true` ⇒ 只能按 `Quantity` 提交：先把裁后量按对应板块的申报规则归一
// （执行提交层负责整手/门槛，风控上限口径不改——链给出的 `Quantity` 仍是原始裁剪值，
// 保留在 `ClippedQuantity` 与 `risk_chain.clip.quantity` 里，不静默改单）；
// 原始裁后量非正、或归一后不可执行（为 0 / 会突破裁剪上限）⇒ 返回错误。
func clipSubmission(report *riskChainReport, requested float64, symbol string) (clipSubmissionResult, error) {
	out := clipSubmissionResult{
		RequestedQuantity: requested,
		SubmittedQuantity: requested,
	}
	if report == nil || report.Clip == nil || !report.Clip.Clipped {
		return out, nil
	}
	out.ClippedQuantity = report.Clip.Quantity
	// 裁剪生效后，只有归一成功才产生报送量；失败路径 submitted_quantity = 0（未上报）。
	out.SubmittedQuantity = 0
	if !(report.Clip.Quantity > 0) {
		return out, fmt.Errorf(
			"risk: 裁剪后数量 %v 不是可申报的正数（原因：%s）—— 拒绝上报，不按原量 %v 提交",
			report.Clip.Quantity, strings.Join(report.Clip.Reasons, ", "), requested)
	}
	normalized := normalizeClippedOrderQuantity(report.Clip.Quantity, symbol)
	if normalized <= 0 {
		return out, fmt.Errorf(
			"risk: 裁剪后数量 %v 按板块（%s）申报规则归一后没有可执行量（原因：%s）—— 不足最小申报单位或会突破裁剪上限，拒绝上报，不按原量 %v 提交",
			report.Clip.Quantity, symbol, strings.Join(report.Clip.Reasons, ", "), requested)
	}
	out.SubmittedQuantity = normalized
	return out, nil
}

// assessmentReason 取某道门在本次裁决里的 reason（不存在返回空串）。
//
// 裁剪依据（participation / ADT / as-of）由流动性门自己写进 reason，执行入口
// 原样搬进审计日志，不在 handler 里重算第二套口径。
func assessmentReason(gates []risk.GateAssessment, target risk.Gate) string {
	for _, gate := range gates {
		if gate.Gate == target {
			return gate.Reason
		}
	}
	return ""
}

func (h *ExecutionHandler) createOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.Error(c, http.StatusBadRequest, err)
		return
	}
	if req.OrderType == "" {
		req.OrderType = domain.OrderTypeMarket
	}
	if req.Direction == "" {
		req.Direction = cdom.DirectionLong
	}
	// V3 M1 §5.3：决策身份必填，且**只能由调用方给真值**。
	//
	// 为什么不能留空放过：`risk.CheckOrder` 对空 `decision_id` 一律拒绝（fail-closed
	// 不变量），留空等于让那张单在闸门处 422、且错误信息指向「决策缺失」而不是
	// 「你漏填了字段」；为什么不能生成：生成点唯一在产出 `RebalanceDecision` 时，
	// 服务端在这里造一个 uuid 会得到一个**指向不存在决策**的订单号，比空串更坏
	// （它能骗过所有非空校验）。
	if strings.TrimSpace(req.DecisionID) == "" {
		h.logger.Warn().Str("symbol", req.Symbol).
			Msg("manual order rejected: decision_id missing — 手工单必须引用一条已存在的决策")
		// F2（ODR-079）：无决策的手工单回**结构化**结论，UI 可原样渲染——
		// `error`/`message` 是同一句人读文案（前端 apiMessage 读 `error`，其余
		// 客户端读 `message`），`code`+`field` 供前端定位到具体输入框并给出
		// 修复提示，而不是只弹一句「请求失败」。语义仍为「必填」：本入口不生成、
		// 不派生决策身份（见上方 createOrder 注释），故这里**不**放行。
		const decisionIDRequiredMsg = "decision_id is required: 手工单必须引用一条已存在的决策（空串会让订单→决策的身份链断裂，fail-closed 失效）"
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   decisionIDRequiredMsg,
			"message": decisionIDRequiredMsg,
			"status":  "invalid_request",
			"code":    errCodeDecisionIDRequired,
			"field":   "decision_id",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	// ADR-054 D5：下单链路业务 span。身份四要素 + 决策号是审计对账的最小集；
	// 风险闸拒绝与报送失败都记成 Error，Tempo 里能直接看出「卡在哪一道」。
	ctx, span := observability.StartSpan(ctx, "execution.order.submit",
		attribute.String("order.symbol", req.Symbol),
		attribute.String("order.side", string(req.Direction)),
		attribute.String("order.type", string(req.OrderType)),
		attribute.Float64("order.quantity", req.Quantity),
		attribute.String("order.decision_id", req.DecisionID),
	)
	var spanErr error
	defer func() { observability.EndSpan(span, spanErr) }()
	if id := strings.TrimSpace(req.ClientOrderID); id != "" {
		// F9：幂等键随 context 一路传到 brokerhttp 的 client_order_id；
		// 重试同一键 ⇒ 网关幂等重放，不产生第二笔。
		ctx = trading.WithClientOrderID(ctx, id)
	}

	// P1a④（ODR-075 D1）：报送前必须先过 core 进程内的同步裁决。
	// 三条出口都要分清：未装配（503，不静默放行）、裁决失败（503，闸门故障）、
	// 裁决拒绝（422 + code=risk_rejected，专用错误码而不是模糊 400）。
	if h.riskGate == nil {
		spanErr = fmt.Errorf("pre-trade risk gate not configured")
		httpserver.Fail(c, http.StatusServiceUnavailable,
			"pre-trade risk gate not configured — refusing to submit an unchecked order")
		return
	}
	intent := risk.OrderIntent{
		Symbol:     req.Symbol,
		DecisionID: req.DecisionID,
		Side:       req.Direction,
		OrderType:  req.OrderType,
		Qty:        req.Quantity,
		Price:      req.Price,
		Ts:         time.Now().UTC(),
	}
	verdict, riskErr := h.riskGate.CheckOrder(ctx, intent)
	if riskErr != nil {
		spanErr = riskErr
		h.logger.Error().Err(riskErr).Str("symbol", req.Symbol).
			Msg("pre-trade risk check failed — order NOT submitted")
		httpserver.FailCause(c, http.StatusServiceUnavailable, "pre-trade risk check failed", riskErr)
		return
	}
	if !verdict.Allowed {
		rejection := risk.NewRejectionError(verdict.Reason)
		spanErr = rejection
		h.logger.Warn().
			Str("symbol", req.Symbol).
			Str("rule", rejection.Rule).
			Str("reason", rejection.Reason).
			Str("gate", verdict.Gate).
			Str("decision_id", verdict.DecisionID).
			Msg("order rejected by pre-trade risk gate — NOT submitted to broker")
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":       rejection.Reason,
			"status":      "rejected",
			"code":        risk.ErrCodeRiskRejected,
			"rule":        rejection.Rule,
			"gate":        verdict.Gate,
			"decision_id": verdict.DecisionID,
		})
		return
	}

	// V-42.P4：整链裁决（手工单按自己的适用集：未评估的门如实报告，不冒充通过）。
	// 位置在 CheckOrder 之后：订单级硬规则（数量/停牌/单票权重）最便宜，先拒掉
	// 明确的坏单；整链结论随响应返回，供审计与前端展示「哪几道评估了」。
	chainReport, chainVerdict, chainFacts, chainErr := h.evaluateOrderChain(ctx, req)
	if chainErr != nil {
		spanErr = chainErr
		h.logger.Error().Err(chainErr).Str("symbol", req.Symbol).
			Msg("order gate chain failed to evaluate — order NOT submitted")
		httpserver.FailCause(c, http.StatusServiceUnavailable, "order gate chain unavailable", chainErr)
		return
	}
	if !chainVerdict.Allowed {
		rejection := risk.NewRejectionError(chainVerdict.Reason)
		spanErr = rejection
		h.logger.Warn().Str("symbol", req.Symbol).
			Str("gate", chainVerdict.Gate).
			Str("decision_id", chainVerdict.DecisionID).
			Msg("order rejected by gate chain — NOT submitted to broker")
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":       rejection.Reason,
			"status":      "rejected",
			"code":        risk.ErrCodeRiskRejected,
			"rule":        rejection.Rule,
			"gate":        chainVerdict.Gate,
			"decision_id": chainVerdict.DecisionID,
			"risk_chain":  chainReport,
		})
		return
	}

	// 裁剪结论在执行前落成实际报送量（V42 真栈缺陷：裁后量此前停在链里；
	// 2026-12-18 B-2：裁后开仓量按 A 股整手向下取整后再报送）。
	// 无裁剪 ⇒ 原量；裁剪后为 0 或不足一手 ⇒ 拒绝（不得静默按原量提交）。
	clipResult, clipErr := clipSubmission(chainReport, req.Quantity, req.Symbol)
	submitQuantity := clipResult.SubmittedQuantity
	if clipErr != nil {
		spanErr = clipErr
		gate := chainReport.Clip.ClippingGate()
		h.logger.Error().Err(clipErr).Str("symbol", req.Symbol).
			Str("gate", string(gate)).
			Str("decision_id", req.DecisionID).
			Float64("requested_quantity", clipResult.RequestedQuantity).
			Float64("clipped_quantity", clipResult.ClippedQuantity).
			Float64("submitted_quantity", clipResult.SubmittedQuantity).
			Strs("clip_reasons", chainReport.Clip.Reasons).
			Msg("order clipped to a non-executable quantity — order NOT submitted")
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":              clipErr.Error(),
			"status":             "rejected",
			"code":               errCodeOrderClipUnexecutable,
			"rule":               "clip",
			"gate":               string(gate),
			"decision_id":        req.DecisionID,
			"requested_quantity": clipResult.RequestedQuantity,
			"clipped_quantity":   clipResult.ClippedQuantity,
			"submitted_quantity": clipResult.SubmittedQuantity,
			"risk_chain":         chainReport,
		})
		return
	}
	if chainReport != nil && chainReport.Clip != nil {
		// 审计留痕：原量 / 原始裁后量 / 实际报送量 / 裁剪维度 / 边界身份 / 流动性门依据
		// （participation、ADT、as-of 由门的 reason 原样带出，不重算）。
		h.logger.Info().
			Str("symbol", req.Symbol).
			Str("decision_id", req.DecisionID).
			Float64("requested_quantity", clipResult.RequestedQuantity).
			Float64("clipped_quantity", clipResult.ClippedQuantity).
			Float64("submitted_quantity", submitQuantity).
			Strs("clip_reasons", chainReport.Clip.Reasons).
			Str("bounds_version", chainReport.Clip.BoundsVersion).
			Str("bounds_hash", chainReport.Clip.BoundsHash).
			Str("liquidity_gate", assessmentReason(chainReport.Gates, risk.GateLiquidity)).
			Msg("order clipped by gate chain — submitting lot-rounded clipped quantity instead of requested")
		span.SetAttributes(
			attribute.Float64("order.quantity_requested", clipResult.RequestedQuantity),
			attribute.Float64("order.quantity_clipped", clipResult.ClippedQuantity),
			attribute.Float64("order.quantity_submitted", submitQuantity),
		)
	}

	// 冷静期触发侧需要**成交前**的持仓成本：成交后均价已并入本次成交，再算
	// 已实现盈亏会得到 0。只在卖出且装配了触发侧时才取；取不到（通道失败 /
	// 无该持仓）留 0，成交后不产生观测（不拿默认成本编一笔盈亏）。
	var preTradeAvgCost float64
	if h.cooldownObserver != nil && isSellDirection(req.Direction) {
		preTradeAvgCost = h.positionAvgCost(ctx, req.Symbol)
	}

	result, err := h.trader.SubmitOrder(ctx, req.Symbol, req.Direction, req.OrderType, submitQuantity, req.Price)
	if err != nil {
		spanErr = err
		// 错误分类（AUD-58 口径的延伸）：broker 不可达 / 超时 / 5xx 是
		// **上游不可用**，必须回 503/504；把它拍成 400「rejected」等于
		// 告诉调用方"你的参数不对"，而真正的问题是通道挂了。
		// 分类标签由 brokerhttp 在边界打（apperrors.Unavailable/Timeout）；
		// 这里只做 HTTP 映射，且 5xx 不回传上游原文（只进日志）。
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) &&
			(appErr.Code == apperrors.ErrCodeUnavailable || appErr.Code == apperrors.ErrCodeTimeout) {
			// F9：超时/不可用时结果可能是 unknown（订单也许已到柜台）。只要有
			// client_order_id，就先按同一键查单——查到就把真实状态返回给调用方，
			// 而不是回一个「失败」让用户重下一笔（重复下单）。
			if id := trading.ClientOrderIDFromContext(ctx); id != "" {
				if recovered, lookupErr := h.trader.GetOrder(ctx, id); lookupErr == nil && recovered != nil {
					h.rememberOrder(recovered)
					h.appendOrderEvent(ctx, persistence.OrderLedgerEvent{
						ClientOrderID: recovered.OrderID,
						EventType:     persistence.OrderLedgerEventRecovered,
						DecisionID:    req.DecisionID,
						Symbol:        req.Symbol,
						Direction:     string(req.Direction),
						OrderType:     string(req.OrderType),
						Quantity:      submitQuantity,
						Price:         req.Price,
						Status:        recovered.Status,
						Message:       "submit timed out/unknown; recovered by client_order_id",
						Source:        persistence.OrderLedgerSourceManual,
					})
					h.logger.Warn().Str("client_order_id", id).Str("symbol", req.Symbol).
						Msg("submit timed out/unknown; recovered existing order by client_order_id")
					c.JSON(http.StatusOK, createOrderResponse{
						OrderResult:       recovered,
						RiskChain:         chainReport,
						Recovered:         true,
						RequestedQuantity: clipResult.RequestedQuantity,
						ClippedQuantity:   clipResult.ClippedQuantity,
						SubmittedQuantity: submitQuantity,
					})
					return
				}
			}
			h.logger.Warn().Err(err).Str("symbol", req.Symbol).Msg("submit order failed: broker unavailable")
			httpserver.FailCause(c, httpserver.StatusForAppError(err), "broker unavailable", err)
			return
		}
		h.logger.Warn().Err(err).Str("symbol", req.Symbol).Msg("submit order rejected")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  err.Error(),
			"status": "rejected",
		})
		return
	}

	h.rememberOrder(result)
	h.appendOrderEvent(ctx, persistence.OrderLedgerEvent{
		ClientOrderID: result.OrderID,
		EventType:     persistence.OrderLedgerEventSubmitted,
		DecisionID:    req.DecisionID,
		Symbol:        req.Symbol,
		Direction:     string(req.Direction),
		OrderType:     string(req.OrderType),
		Quantity:      submitQuantity,
		Price:         req.Price,
		Status:        result.Status,
		Message:       result.Message,
		Source:        persistence.OrderLedgerSourceManual,
	})

	// 成交侧生产：真实成交才记账 / 喂冷静期判据；失败只上报，不阻塞下单。
	h.recordExecutionFacts(ctx, req, result, chainFacts, preTradeAvgCost)

	span.SetAttributes(attribute.String("order.id", result.OrderID), attribute.String("order.status", result.Status))
	c.JSON(http.StatusCreated, createOrderResponse{
		OrderResult:       result,
		RiskChain:         chainReport,
		RequestedQuantity: clipResult.RequestedQuantity,
		ClippedQuantity:   clipResult.ClippedQuantity,
		SubmittedQuantity: submitQuantity,
	})
}

// rememberOrder 把订单放进 listOrders/getOrder 的进程内缓存（FIFO 上限）。
//
// REV-23(2)：orders 缓存此前只增不消——服务进程存活期内的每一笔订单
// 永久滞留（每单一个 *trading.OrderResult），是慢速内存泄漏。容量封顶：
// 超限按插入顺序逐出最旧的一单（FIFO）。这里的缓存只服务 listOrders /
// getOrder 的只读查询，被逐出的单仍在 trader 侧可查（getOrder 未命中
// 会回落到 h.trader.GetOrder），丢缓存不丢账。
func (h *ExecutionHandler) rememberOrder(order *trading.OrderResult) {
	if order == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.orders[order.OrderID]; !exists {
		for len(h.orders) >= maxCachedOrders && len(h.orderQueue) > 0 {
			oldest := h.orderQueue[0]
			h.orderQueue = h.orderQueue[1:]
			delete(h.orders, oldest)
		}
		h.orderQueue = append(h.orderQueue, order.OrderID)
	}
	h.orders[order.OrderID] = order
}

// appendOrderEvent 向订单账本追加一条事件。
//
// 账本是**旁路留痕**：写入失败只记日志，不改订单响应——订单已经在 broker
// 侧生效，把「账本写失败」翻译成下单失败会诱导调用方重下，产生重复单。
func (h *ExecutionHandler) appendOrderEvent(ctx context.Context, ev persistence.OrderLedgerEvent) {
	if h.ledger == nil || ev.ClientOrderID == "" {
		return
	}
	if ev.AsOf.IsZero() {
		ev.AsOf = time.Now().UTC()
	}
	if err := h.ledger.AppendOrderEvent(ctx, ev); err != nil {
		h.logger.Warn().Err(err).
			Str("client_order_id", ev.ClientOrderID).
			Str("event_type", ev.EventType).
			Msg("order ledger append failed — order flow unaffected")
	}
}

// recordExecutionFacts 把一笔**真实成交**同时喂给换手日账与冷静期触发判据。
//
// 两个生产者的共同前提是「券商回执确认有成交量」：`filled_qty <= 0` 时直接
// 返回（挂单/撤单/拒绝都不产生换手与已实现盈亏）。任何一侧写失败都只记日志
// ——订单已在券商侧生效，把旁路记账失败翻译成下单失败会诱导重复下单。
func (h *ExecutionHandler) recordExecutionFacts(
	ctx context.Context,
	req createOrderRequest,
	result *trading.OrderResult,
	facts orderChainFacts,
	preTradeAvgCost float64,
) {
	if result == nil {
		return
	}
	filledQty := result.FilledQty
	if filledQty <= 0 && result.Status == "filled" {
		// 部分通道只回状态不回成交量；「filled」即请求量全额成交。
		filledQty = result.Quantity
	}
	if !(filledQty > 0) {
		return
	}
	side, ok := turnoverSide(req.Direction)
	if !ok {
		return
	}
	fillPrice := result.FillPrice
	if !(fillPrice > 0) {
		fillPrice = result.Price
	}
	if !(fillPrice > 0) {
		fillPrice = req.Price
	}
	if !(fillPrice > 0) {
		return
	}
	filledAt := time.Now()
	notional := filledQty * fillPrice

	if h.turnoverRecorder != nil {
		if !(facts.Equity > 0) {
			h.logger.Error().Str("symbol", result.Symbol).
				Msg("turnover fill not recorded: 成交前权益缺失 —— 日账额度算不出来，拒绝编造开账")
		} else if err := h.turnoverRecorder.RecordManualFill(
			ctx, facts.Equity, result.Symbol, side, result.OrderID, notional, filledAt,
		); err != nil {
			h.logger.Error().Err(err).Str("symbol", result.Symbol).Str("fill_ref", result.OrderID).
				Msg("turnover fill recording failed — 当日已用可能与真实成交不符（不阻塞下单，但必须修）")
		}
	}

	if h.cooldownObserver != nil && side == "sell" {
		if preTradeAvgCost > 0 && facts.Equity > 0 {
			// 已实现盈亏 =（成交价 − 成交前成本）× 成交数量 − 费用。
			realized := (fillPrice-preTradeAvgCost)*filledQty - result.Fee
			if err := h.cooldownObserver.ObserveManualSell(
				ctx, result.Symbol, filledAt, realized, facts.Equity,
			); err != nil {
				h.logger.Error().Err(err).Str("symbol", result.Symbol).
					Msg("cooldown trigger write failed — 内存与库可能不同步（不阻塞下单，但必须修）")
			}
		} else {
			h.logger.Warn().Str("symbol", result.Symbol).
				Msg("cooldown observation skipped: 缺成交前持仓成本或权益 —— 已实现盈亏不可计算，不用默认值触发冷却")
		}
	}
}

// positionAvgCost 取某标的的**成交前**持仓均价；取不到返回 0（调用方据此跳过观测）。
func (h *ExecutionHandler) positionAvgCost(ctx context.Context, symbol string) float64 {
	if h.trader == nil {
		return 0
	}
	positions, err := h.trader.GetPositions(ctx)
	if err != nil {
		h.logger.Warn().Err(err).Str("symbol", symbol).
			Msg("pre-trade positions unavailable — cooldown observation will be skipped, not guessed")
		return 0
	}
	for _, p := range positions {
		if p.Symbol == symbol {
			return p.AvgCost
		}
	}
	return 0
}

// isSellDirection 报告该方向是否减仓（卖出）。
func isSellDirection(dir cdom.Direction) bool {
	return dir == cdom.DirectionShort || dir == cdom.DirectionClose
}

// turnoverSide 把交易方向翻成换手账的方向词表（buy/sell）；其余方向不记账。
func turnoverSide(dir cdom.Direction) (string, bool) {
	switch dir {
	case cdom.DirectionLong:
		return "buy", true
	case cdom.DirectionShort, cdom.DirectionClose:
		return "sell", true
	default:
		return "", false
	}
}

// listLedgerOrders 是订单账本读面（每个 client_order_id 的最新事件）。
func (h *ExecutionHandler) listLedgerOrders(c *gin.Context) {
	if h.ledger == nil {
		httpserver.Fail(c, http.StatusServiceUnavailable, "order ledger not configured")
		return
	}
	limit := 100
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	events, err := h.ledger.ListLatestOrders(c.Request.Context(), limit)
	if err != nil {
		httpserver.FailCause(c, http.StatusInternalServerError, "read order ledger failed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": events, "count": len(events)})
}

// reconcileLedgerRequest 是对账请求体；空 body 等价于全量（默认 limit）。
type reconcileLedgerRequest struct {
	Limit         int    `json:"limit"`
	ClientOrderID string `json:"client_order_id"`
}

// reconcileLedgerResult 是对账结论：逐条按 client_order_id 查 broker，
// 状态不一致才追加 reconciled 事件（matched 不写库，避免对账本身刷屏账本）。
type reconcileLedgerResult struct {
	Checked    int      `json:"checked"`
	Matched    int      `json:"matched"`
	Mismatched int      `json:"mismatched"`
	Errors     int      `json:"errors"`
	Details    []string `json:"details,omitempty"`
}

// reconcileLedgerOrders 把账本最新状态与 broker 侧现状做独立对账（F9）。
func (h *ExecutionHandler) reconcileLedgerOrders(c *gin.Context) {
	if h.ledger == nil {
		httpserver.Fail(c, http.StatusServiceUnavailable, "order ledger not configured")
		return
	}
	if h.trader == nil {
		httpserver.Fail(c, http.StatusServiceUnavailable, "trader not configured")
		return
	}
	var req reconcileLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		httpserver.Error(c, http.StatusBadRequest, err)
		return
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	events, err := h.ledger.ListLatestOrders(ctx, limit)
	if err != nil {
		httpserver.FailCause(c, http.StatusInternalServerError, "read order ledger failed", err)
		return
	}

	result := reconcileLedgerResult{}
	for _, ev := range events {
		if req.ClientOrderID != "" && ev.ClientOrderID != req.ClientOrderID {
			continue
		}
		current, lookupErr := h.trader.GetOrder(ctx, ev.ClientOrderID)
		if lookupErr != nil || current == nil {
			result.Errors++
			result.Details = append(result.Details,
				fmt.Sprintf("%s: broker lookup failed", ev.ClientOrderID))
			continue
		}
		result.Checked++
		if current.Status == ev.Status {
			result.Matched++
			continue
		}
		result.Mismatched++
		result.Details = append(result.Details,
			fmt.Sprintf("%s: ledger=%s broker=%s", ev.ClientOrderID, ev.Status, current.Status))
		h.appendOrderEvent(ctx, persistence.OrderLedgerEvent{
			ClientOrderID: ev.ClientOrderID,
			EventType:     persistence.OrderLedgerEventReconciled,
			DecisionID:    ev.DecisionID,
			Symbol:        ev.Symbol,
			Direction:     ev.Direction,
			OrderType:     ev.OrderType,
			Quantity:      ev.Quantity,
			Price:         ev.Price,
			Status:        current.Status,
			Message:       fmt.Sprintf("ledger=%s broker=%s", ev.Status, current.Status),
			Source:        persistence.OrderLedgerSourceReconcile,
		})
	}
	c.JSON(http.StatusOK, result)
}

func (h *ExecutionHandler) listOrders(c *gin.Context) {
	h.mu.RLock()
	orders := make([]*trading.OrderResult, 0, len(h.orders))
	for _, o := range h.orders {
		orders = append(orders, o)
	}
	h.mu.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"count":  len(orders),
	})
}

func (h *ExecutionHandler) getOrder(c *gin.Context) {
	id := c.Param("id")

	h.mu.RLock()
	cached, ok := h.orders[id]
	h.mu.RUnlock()

	if ok {
		c.JSON(http.StatusOK, cached)
		return
	}

	// Fallback: ask the trader directly. Useful for orders
	// that arrived through another path (e.g. engine bridge) and
	// weren't cached by the handler.
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	result, err := h.trader.GetOrder(ctx, id)
	if err != nil {
		httpserver.Fail(c, http.StatusNotFound, "order not found")
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ExecutionHandler) cancelOrder(c *gin.Context) {
	id := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.trader.CancelOrder(ctx, id); err != nil {
		httpserver.Error(c, http.StatusBadRequest, err)
		return
	}

	h.mu.Lock()
	if o, ok := h.orders[id]; ok {
		o.Status = "cancelled"
	}
	h.mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"order_id": id,
		"status":   "cancelled",
	})
}

func (h *ExecutionHandler) getPositions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	positions, err := h.trader.GetPositions(ctx)
	if err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"positions": positions,
		"count":     len(positions),
	})
}

func (h *ExecutionHandler) getAccount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	account, err := h.trader.GetAccount(ctx)
	if err != nil {
		httpserver.Error(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, account)
}

// emergencyFlattenRequest is the body of POST /api/execution/emergency-flatten.
// Reason is mandatory for audit (the operator must type a justification).
// ConfirmationToken must match the server-side configured token — the
// second factor is to prevent accidental button-presses from killing
// the portfolio.
type emergencyFlattenRequest struct {
	Reason            string `json:"reason" binding:"required"`
	ConfirmationToken string `json:"confirmation_token" binding:"required"`
}

// emergencyFlattenResponse mirrors trading.EmergencyFlattenResult with
// the audit fields added.
type emergencyFlattenResponse struct {
	Sold        []trading.EmergencyFlattenOrder `json:"sold"`
	Skipped     []trading.EmergencyFlattenSkip  `json:"skipped"`
	SoldTotal   float64                         `json:"sold_total"`
	StartedAt   time.Time                       `json:"started_at"`
	CompletedAt time.Time                       `json:"completed_at"`
	Reason      string                          `json:"reason"`
	LatencyMS   int64                           `json:"latency_ms"`
	// PartialFailure 为 true 表示 skipped 非空：响应 HTTP 状态也不是 200（F9）。
	PartialFailure bool `json:"partial_failure"`
}

// emergencyFlattenHandler implements the kill-switch endpoint
// (P2-3, ODR-026). It requires:
//
//  1. A non-empty server-side `emergencyToken` (configured via
//     `trading.emergency_token`); otherwise the endpoint is
//     disabled and returns 503.
//  2. A bearer token in the `Authorization: Bearer <token>` header
//     that matches the server-side token (constant-time compare
//     via crypto/subtle).
//  3. A JSON body with `reason` (audit) and `confirmation_token`
//     (the operator must type the same token again — defence in
//     depth against accidental button presses).
//
// On success, returns 200 with the result. On auth failure,
// returns 401/403. On trader failure, returns 500.
//
// The handler is intentionally permissive about the trader's
// per-symbol failures: the trader returns a structured
// EmergencyFlattenResult that already separates Sold from Skipped;
// the handler just relays it.
func (h *ExecutionHandler) emergencyFlattenHandler(c *gin.Context) {
	if h.emergencyToken == "" {
		// Endpoint disabled by configuration. Return 503 (not
		// 404) so the operator knows the server is up but the
		// kill switch is intentionally not wired.
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":  "emergency flatten endpoint disabled (trading.emergency_token not configured)",
			"detail": "set trading.emergency_token in config/analysis-service.yaml to enable",
		})
		return
	}

	// Header bearer check.
	authHeader := c.GetHeader("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		c.Header("WWW-Authenticate", `Bearer realm="emergency-flatten"`)
		httpserver.Fail(c, http.StatusUnauthorized, "missing or malformed Authorization header")
		return
	}
	gotToken := strings.TrimPrefix(authHeader, prefix)
	if subtle.ConstantTimeCompare([]byte(gotToken), []byte(h.emergencyToken)) != 1 {
		httpserver.Fail(c, http.StatusForbidden, "invalid bearer token")
		return
	}

	// Body parse.
	var req emergencyFlattenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.Error(c, http.StatusBadRequest, err)
		return
	}

	// Confirmation token check (defence in depth — operator must
	// re-type the token to prevent accidental triggers).
	if subtle.ConstantTimeCompare([]byte(req.ConfirmationToken), []byte(h.emergencyToken)) != 1 {
		httpserver.Fail(c, http.StatusForbidden, "confirmation_token mismatch")
		return
	}

	if req.Reason == "" {
		httpserver.Fail(c, http.StatusBadRequest, "reason is required for audit")
		return
	}

	// Hard cap on the call duration. Emergency flatten itself
	// should complete in < 1s for a typical portfolio; 30s is a
	// safety net for pathological cases (large portfolio, slow
	// broker).
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	result, err := h.trader.EmergencyFlatten(ctx, req.Reason)
	if err != nil {
		// REV-23(1)：5xx 一律走统一出口——客户端拿到静态文案，trader 的
		// 内部错误原文（可能带 broker 连接串/订单细节）只进日志。
		httpserver.FailCause(c, http.StatusInternalServerError, "trader failed to flatten", err)
		return
	}

	resp := emergencyFlattenResponse{
		Sold:        result.Sold,
		Skipped:     result.Skipped,
		SoldTotal:   result.SoldTotal,
		StartedAt:   result.StartedAt,
		CompletedAt: result.CompletedAt,
		Reason:      result.Reason,
		LatencyMS:   result.CompletedAt.Sub(result.StartedAt).Milliseconds(),
	}
	// F9：清仓卖出的每一单同样进账本——否则「紧急清仓」是唯一绕开账本的
	// 下单路径，对账时这些持仓变动查不到来源。
	for _, sold := range result.Sold {
		h.appendOrderEvent(ctx, persistence.OrderLedgerEvent{
			ClientOrderID: sold.OrderID,
			EventType:     persistence.OrderLedgerEventEmergencyFlatten,
			Symbol:        sold.Symbol,
			Direction:     "sell",
			Quantity:      sold.Quantity,
			Price:         sold.FillPrice,
			Status:        "filled",
			Message:       result.Reason,
			Source:        persistence.OrderLedgerSourceEmergencyFlatten,
			AsOf:          sold.SubmittedAt,
		})
	}
	// F9：紧急清仓「部分未成交」不是成功。用 409 明确告诉调用方（与 200 的
	// 「全部清掉」可区分），响应体仍带完整已卖/未卖清单与原因。
	status := http.StatusOK
	if len(result.Skipped) > 0 {
		status = http.StatusConflict
		resp.PartialFailure = true
		h.logger.Warn().
			Int("sold", len(result.Sold)).
			Int("skipped", len(result.Skipped)).
			Str("reason", result.Reason).
			Msg("emergency flatten COMPLETED WITH SKIPS — response is 409, not 200")
	}
	c.JSON(status, resp)
}
