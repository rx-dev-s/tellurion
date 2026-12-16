package risk

// checkorder.go —— P1a④（CORE-V2-P1A-CHECKORDER-ZERO-BROKER，ODR-075 D1）：
// `CheckOrder` 的最小裁决集实现。
//
// 契约（interfaces.go:59-66）冻结的是「任何订单报送 broker 之前必须先过这里」，
// 本文件只实现裁决集，不改 `OrderIntent` 既有字段语义、不引入实盘通道：
//
//	⓿ 决策身份    —— DecisionID 空即拒（V3 M1 §5.3；Reason=decision_id_missing）
//	① 数量合法     —— 复用 lot.go 的 ValidateOrderQuantity（交易所申报规则，不是可调参数）
//	② 治理黑名单   —— 仅在快照带 governance_blacklist 时生效；命中即拒绝买入/加仓（V-31.P4）
//	③ 停牌/不可交易 —— 仅在装配层注入了 TradabilityReader 时生效（无源不断言，不新增数据面）
//	④ 单票权重上限 —— Policy.Config.MaxPositionWeight（限额真相源见 policy.go）
//
// ─── fail-closed 的落点 ────────────────────────────────────────────
// `Verdict{}` 零值即拒绝（interfaces.go 的 Verdict 注释冻结语义）。本实现的形状是：
// 先用零值 Verdict 作为**唯一**初值，走完全部规则仍无拒绝理由才把 Allowed
// 置 true；任一规则「查不到事实」（依赖报错、权益非正、参考价缺失）都落回
// 零值拒绝，而不是当作「没发现问题所以放行」。
//
// ─── 明确不做（留 K1+）─────────────────────────────────────────────
// T+1、自成交、涨跌停制度等实盘级合规规则（interfaces.go:64-66 明写留 K1+）。

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"

	"tellurion/pkg/domain"
)

// ErrCodeRiskRejected 是「订单被同步裁决拒绝」的专用错误码。
//
// 为什么不是 400：手工下单被风控拒绝与「请求体不合法」是两件事，共用模糊的
// 400 rejected 会让调用方（UI / agent）无法区分「改参数重试」与「这笔单本身
// 不该下」。HTTP 层据它映射 422 + `code=risk_rejected`。
const ErrCodeRiskRejected = "risk_rejected"

// ErrReasonDecisionIDMissing 是「订单意图没有携带决策身份」的拒绝原因。
//
// 它是 `Verdict.Reason` 的**逐字**取值（不是给人看的散文）：调用方与测试按它判定
// 「拒绝的原因是身份断链，而不是某道闸门命中」。空 `DecisionID` 时必须逐字返回它，
// 且**不执行任何后续规则**（见 CheckOrder）。
const ErrReasonDecisionIDMissing = "decision_id_missing"

// ── 订单级闸门常量（CheckOrder 的裁决集）─────────────────────────────
//
// 它们与闸门链的六道门（`gate_order.go` 的 Gate 常量）同属一个命名空间：
// `Verdict.Gate` 只允许取这两处登记过的值。取值刻意与 `RejectionError.Rule`
// 的规则名逐字一致（`quantity` / `not_tradable` / …）——同一个拒绝在两处读出
// 两个名字，审计就无法把「HTTP 422 的 rule」与「Verdict 的 gate」对上。
const (
	// GateOrderPolicy 是「引擎自身不可用」（装配缺陷），仍落在拒绝侧。
	GateOrderPolicy Gate = "policy"
	// GateOrderQuantity 是交易所申报规则（整手 / 最小量 / 空标的）。
	GateOrderQuantity Gate = "quantity"
	// GateOrderBlacklist 是治理黑名单（V-31.P4）。
	GateOrderBlacklist Gate = "blacklist"
	// GateOrderNotTradable 是停牌 / 不可交易。
	GateOrderNotTradable Gate = "not_tradable"
	// GateOrderPortfolio 是账户事实取不到 / 权益非正（权重无法裁决）。
	GateOrderPortfolio Gate = "portfolio"
	// GateOrderPositionWeight 是单票权重上限。
	GateOrderPositionWeight Gate = "position_weight"
)

// orderGates 是订单级闸门的登记表（顺序与常量声明一致，便于日志对读）。
var orderGates = []Gate{
	GateOrderPolicy,
	GateOrderQuantity,
	GateOrderBlacklist,
	GateOrderNotTradable,
	GateOrderPortfolio,
	GateOrderPositionWeight,
}

// RegisteredGates 返回**全部**合法闸门：闸门链六道 + 订单级常量，顺序是
// 「整链顺序在前、订单级在后」，均去重后稳定。
//
// 它是 `Verdict.Gate` 的唯一登记表：不在其中的字符串不合法。为什么要一个函数
// 而不是两张私有表：调用方（HTTP 层、审计、测试）需要同一份真相，各读一张表
// 迟早分叉。由 `TestGateMustBeRegisteredConstant` 把「登记集合」逐字钉住。
func RegisteredGates() []Gate {
	out := make([]Gate, 0, len(GateOrderSteps())+len(orderGates))
	for _, step := range GateOrderSteps() {
		out = append(out, step.Gate)
	}
	out = append(out, orderGates...)
	return out
}

// ErrOrderRejected 是拒绝哨兵：errors.Is(err, risk.ErrOrderRejected) 判定
// 「被风控拒绝」而不必依赖具体错误文本。
var ErrOrderRejected = errors.New("risk: order rejected by pre-trade check")

// RejectionError 携带被拒的规则与原因（Reason 里的前缀即规则名）。
type RejectionError struct {
	Rule   string // quantity / position_weight / not_tradable / portfolio / policy
	Reason string
}

// NewRejectionError 构造一条拒绝。reason 形如 "quantity: ..."，冒号前的词
// 即规则名；没有前缀时整条进 Reason。
func NewRejectionError(reason string) *RejectionError {
	rule, detail := "pre_trade", reason
	if i := strings.IndexByte(reason, ':'); i > 0 {
		rule, detail = strings.TrimSpace(reason[:i]), strings.TrimSpace(reason[i+1:])
	}
	return &RejectionError{Rule: rule, Reason: detail}
}

// Error 实现 error。
func (e *RejectionError) Error() string {
	if e.Reason == "" {
		return fmt.Sprintf("%s: %s", ErrCodeRiskRejected, e.Rule)
	}
	return fmt.Sprintf("%s: %s: %s", ErrCodeRiskRejected, e.Rule, e.Reason)
}

// Unwrap 让 errors.Is(err, ErrOrderRejected) 成立。
func (e *RejectionError) Unwrap() error { return ErrOrderRejected }

// VerdictError 把裁决折成错误：放行返回 nil，拒绝返回 *RejectionError。
//
// 消费点统一用它，避免三个地方各写一遍 `if !v.Allowed { ... }` 时漏掉
// 专用错误码（漏掉的症状是又退回模糊 400）。
func VerdictError(v Verdict) error {
	if v.Allowed {
		return nil
	}
	return NewRejectionError(v.Reason)
}

// AccountView 是权重裁决所需的一次只读账户快照。
//
// 字段口径（装配层负责填）：
//   - Equity：总资产（= 现金 + 持仓市值），单票权重上限的分母；
//   - PositionValue：单票当前市值（symbol → 市值），分子里「已持有」的那部分。
//
// 两个都是委托方给的事实，本包不自己算市值 —— 市价单没有成交价，用 intent.Price
// 折算会把「想下的单」和「已持有的仓」混成一个数。
type AccountView struct {
	Equity        float64
	PositionValue map[string]float64
}

// PortfolioReader 是 CheckOrder 的持仓读取依赖（装配期注入）。
//
// 两个方法分开而不是塞进一次调用：权重裁决必须拿到 AccountView（拿不到 ⇒ 拒绝），
// 而参考价只在市价单（intent.Price == 0）折算名义金额时才需要。
type PortfolioReader interface {
	// AccountView 返回账户权益与单票持仓市值。
	AccountView(ctx context.Context) (AccountView, error)
	// ReferencePrice 返回 symbol 的当前参考价（symbol 无报价时返回 error）。
	ReferencePrice(ctx context.Context, symbol string) (float64, error)
}

// TradabilityReader 是「停牌 / 不可交易」的事实来源（装配期注入）。
//
// 为什么是端口而不是直接读某张表：core 今天没有停牌事实的数据面（
// `pkg/marketdata/riskwarning.go` 只有 ST 名称判定与当日买入上限，不含停牌），
// ODR-075 D1 ③ 的约束是「若在场上则接，不新增数据面」。因此本包只定义
// 「问一句能不能交易」的形状：注入了就按它裁决，没注入就跳过并把
// `tradability_check=not_configured` 打进启动日志（装配层负责），不假装已检查。
type TradabilityReader interface {
	// IsTradable 判定 symbol 在 at 时刻是否可交易；不可交易时 reason 说明原因。
	IsTradable(ctx context.Context, symbol string, at time.Time) (bool, string, error)
}

// StandardRiskEngine 是 CheckOrder 的进程内实现（K1 风控挂点）。
//
// 其余三个方法（CalculatePosition / DetectRegime / CheckStopLoss）由组合的
// `domain.RiskManager` 转发：本类型不再用 panic 桩假装实现，也不以
// `domain.RiskManager` 自居。未注入时三方法返回明确错误（未接线就要说未接线）。
//
// ⚠️ 含 `atomic.Pointer`，**禁止值拷贝**（拷贝会让两个实例各自换出限额）。
type StandardRiskEngine struct {
	// policy 是当前生效的限额。**运行期可换出**（CORE-RISK-SNAPSHOT-RELOAD）。
	//
	// 为什么是原子指针而不是普通字段：`CheckOrder` 在每笔订单报送 broker 之前
	// 被调用（手工单与 ExecEngine.Submit 共用同一个实例），而快照轮询器会在
	// 运行期换限额。热路径直接读可变字段就是数据竞争；`atomic.Pointer` 让
	// 「读到的永远是一整份已通过 `Validate` 的 Policy」成为结构保证 ——
	// 换出只有全有 / 全无两种结果，不存在半份规则。
	//
	// 指针里的 Policy 视为**不可变**：写入只发生在 `ApplyPolicy`（整份替换），
	// 读侧只做只读访问（包括 `Blacklist` / `Overnight` / `ParameterBounds` 三个
	// 子结构，它们自解析后无人写）。
	policy atomic.Pointer[Policy]
	// overnight 是盘前隔夜降级的运行期覆盖层（A 路线，
	// CORE-V2-W2-GOVERNANCE-OVERNIGHT-APPLY-LIMITS）。与 policy 分开存放：
	// 快照热刷新（ApplyPolicy）与降级（ApplyOvernightLimit）各自换出，互不覆盖。
	// 只影响 ④ 买单权重闸门；不写进 Policy（0 不是合法的 MaxPositionWeight）。
	overnight atomic.Pointer[OvernightLimit]
	// now 是裁决用的时钟（nil = time.Now）；测试用它固定「当前交易日」。
	now         func() time.Time
	portfolio   PortfolioReader
	tradability TradabilityReader
	blacklist   BlacklistReader
	riskManager domain.RiskManager
}

// Option 是裁决引擎的可选装配项（新增可选事实源时不改既有构造签名）。
type Option func(*StandardRiskEngine)

// WithRiskManager 组合真实的风控实现，供 CalculatePosition / DetectRegime /
// CheckStopLoss 转发。装配层把 `*RiskManager` 传进来即可；不传时这三个方法
// 返回「未接线」错误，而不是 panic 或伪造结果。
func WithRiskManager(rm domain.RiskManager) Option {
	return func(e *StandardRiskEngine) { e.riskManager = rm }
}

// WithBlacklistReader 注入治理黑名单读取器（按 list_version_hash 内容寻址）。
//
// 只在快照带 `governance_blacklist` 时被用到；但一旦 policy 带该族而读取器缺失，
// 构造期直接失败（ADR-046 D4：名单缺失 ⇒ fail-closed，不是「当没有名单」）。
func WithBlacklistReader(r BlacklistReader) Option {
	return func(e *StandardRiskEngine) { e.blacklist = r }
}

// NewStandardRiskEngine 构造裁决引擎。
//
// portfolio 必填：没有它就算不出单票权重，而「算不出权重」不能翻译成「权重合规」。
// tradability 可空：它是可选事实源（见 TradabilityReader 注释）。
func NewStandardRiskEngine(policy Policy, portfolio PortfolioReader, tradability TradabilityReader, opts ...Option) (*StandardRiskEngine, error) {
	if err := policy.Validate(); err != nil {
		return nil, err
	}
	if portfolio == nil {
		return nil, fmt.Errorf("risk: CheckOrder 需要持仓读取依赖（装配期注入）—— 没有它无法裁决单票权重上限")
	}
	engine := &StandardRiskEngine{portfolio: portfolio, tradability: tradability}
	engine.policy.Store(&policy)
	for _, opt := range opts {
		opt(engine)
	}
	if policy.Blacklist != nil && engine.blacklist == nil {
		return nil, fmt.Errorf("risk: 快照带 governance_blacklist（list %s）但未注入 BlacklistReader —— 名单不可解析即拒绝开跑（ADR-046 D4）",
			policy.Blacklist.ListID)
	}
	return engine, nil
}

// Policy 返回本引擎**当前生效**的限额（值拷贝，调用方拿到后不会被换出影响）。
//
// 装配日志点名 Source 用它；运行期刷新之后的读面（就绪态 / 诊断）也走它 ——
// 任何地方都不许再缓存构造期的 Policy，否则「快照已换」与「判定用的还是旧值」
// 会同时为真。
func (r *StandardRiskEngine) Policy() Policy {
	if r == nil {
		return Policy{}
	}
	if p := r.policy.Load(); p != nil {
		return *p
	}
	return Policy{}
}

// ApplyPolicy 原子换出限额（CORE-RISK-SNAPSHOT-RELOAD 的唯一写入口）。
//
// 语义（失败一律**不改**当前限额）：
//   - 新 Policy 必须先过 `Validate`（构造期同一道闸）；
//   - 新 Policy 带 `governance_blacklist` 而本进程未注入 `BlacklistReader` ⇒ 拒，
//     否则名单门会在运行期悄悄消失（ADR-046 D4 的构造期裁决必须在换出路径上
//     同样成立）；
//   - 成功时整份替换，读侧只会看到旧或新，不存在中间态。
//
// 调用方（装配层的快照轮询器）负责在失败时保留旧快照并告警：本方法不降级、
// 不清空、更不退回出厂默认值。
func (r *StandardRiskEngine) ApplyPolicy(policy Policy) error {
	if r == nil {
		return errors.New("risk: ApplyPolicy 需要非 nil 的 StandardRiskEngine")
	}
	if err := policy.Validate(); err != nil {
		return err
	}
	if policy.Blacklist != nil && r.blacklist == nil {
		return fmt.Errorf("risk: 新快照带 governance_blacklist（list %s）但本进程未注入 BlacklistReader —— 名单不可解析即拒绝换出（ADR-046 D4）",
			policy.Blacklist.ListID)
	}
	r.policy.Store(&policy)
	return nil
}

// CheckOrder 订单报送前的同步裁决：身份 → 数量 → 停牌 → 单票权重。
//
// 顺序有讲究：**身份最先** —— `decision_id` 空则这笔单连「为什么下」都答不出，
// 后面的裁决结论也无处挂靠。其余顺序照旧：数量是交易所硬规则（不依赖任何外部
// 事实，最便宜），停牌是「这笔单根本不该存在」，权重是「这笔单大小不对」。先拒
// 前面几条，权重裁决的外部读取（账户快照 / 参考价）在明确的坏单上就不会被白跑。
//
// 携带的身份：每条出口（放行与全部拒绝分支）都把 `intent.DecisionID` 带进
// `Verdict.DecisionID`，拒绝时再把命中的 `Gate` 写进 `Verdict.Gate`。
func (r *StandardRiskEngine) CheckOrder(ctx context.Context, intent OrderIntent) (Verdict, error) {
	// ── 入口 0：身份（fail-closed，先于任何规则）──────────────────────
	//
	// 空 `decision_id` = 「订单 → 决策」这条边断了（V3 M1 §5.3；目标架构 §4.2
	// 不变量 1）。它不是「某道闸门的拒绝」，所以 `Gate` 留空、`DecisionID` 留空
	// （没有值可回链），`Reason` 用逐字常量供调用方判定。**不返回 error**：
	// 业务拒绝 ≠ 装配错误。
	//
	// 为什么放在最前而不是与其它规则并列：并列就可能被某条更早的放行分支跳过；
	// 放最前则「任何走到裁决的意图都先证明自己的决策身份」。
	if strings.TrimSpace(intent.DecisionID) == "" {
		return Verdict{
			Allowed:    false,
			Gate:       "",
			Reason:     ErrReasonDecisionIDMissing,
			DecisionID: "",
		}, nil
	}

	// fail-closed：零值即拒绝，只有走完全部规则才置 Allowed。
	// 身份在这里一次性带进全部出口（放行也要带 —— 审计要回答「这次放行属于
	// 哪条决策」，只记拒绝会让放行的那部分订单失去决策身份）。
	verdict := Verdict{DecisionID: intent.DecisionID}

	if r == nil {
		verdict.Gate = string(GateOrderPolicy)
		verdict.Reason = "policy: risk engine is nil"
		return verdict, nil
	}
	// 一次裁决内**只取一次**限额：整条规则链用同一份快照，中途换出不会让
	// 前半笔用旧上限、后半笔用新上限（同一笔单的裁决必须自洽）。
	policy := r.Policy()
	if strings.TrimSpace(intent.Symbol) == "" {
		verdict.Gate = string(GateOrderQuantity)
		verdict.Reason = "quantity: order symbol is empty"
		return verdict, nil
	}
	isSell := intent.Side == cdom.DirectionClose || intent.Side == cdom.DirectionShort

	// ① 数量合法（交易所申报规则）。
	if err := ValidateOrderQuantity(intent.Qty, intent.Symbol, isSell); err != nil {
		verdict.Gate = string(GateOrderQuantity)
		verdict.Reason = "quantity: " + err.Error()
		return verdict, nil
	}

	// ② 治理黑名单（仅买单；卖出/减仓放行，避免名单让持仓无法退出）。
	if !isSell && policy.Blacklist != nil {
		if reason := r.blacklistReason(ctx, intent, policy); reason != "" {
			verdict.Gate = string(GateOrderBlacklist)
			verdict.Reason = reason
			return verdict, nil
		}
	}

	// ③ 停牌 / 不可交易（仅在注入了事实源时裁决；查询失败 ⇒ 拒绝）。
	if r.tradability != nil {
		ok, reason, err := r.tradability.IsTradable(ctx, intent.Symbol, intent.Ts)
		if err != nil {
			verdict.Gate = string(GateOrderNotTradable)
			verdict.Reason = "not_tradable: " + err.Error()
			return verdict, nil
		}
		if !ok {
			if reason == "" {
				reason = "no tradable quote"
			}
			verdict.Gate = string(GateOrderNotTradable)
			verdict.Reason = "not_tradable: " + reason
			return verdict, nil
		}
	}

	// ④ 单票权重上限（买单才有增量；卖出/平仓只会降低权重）。
	if !isSell {
		notional, reason := r.orderNotional(ctx, intent)
		if reason != "" {
			verdict.Gate = string(GateOrderPortfolio)
			verdict.Reason = reason
			return verdict, nil
		}
		view, err := r.portfolio.AccountView(ctx)
		if err != nil {
			verdict.Gate = string(GateOrderPortfolio)
			verdict.Reason = "portfolio: " + err.Error()
			return verdict, nil
		}
		if view.Equity <= 0 {
			verdict.Gate = string(GateOrderPortfolio)
			verdict.Reason = fmt.Sprintf("portfolio: total assets %v is not positive — cannot evaluate weight cap", view.Equity)
			return verdict, nil
		}
		// 生效上限 = 快照 base × 隔夜覆盖层乘数（halt ⇒ 0）。覆盖层只对决策
		// 自己的交易日生效；跨日自动回快照值（见 effectiveLimitsFor）。
		limits := r.effectiveLimitsFor(policy, r.currentTime())
		held := view.PositionValue[intent.Symbol]
		weight := (held + notional) / view.Equity
		if weight > limits.EffectiveMaxPositionWeight {
			verdict.Gate = string(GateOrderPositionWeight)
			reason := fmt.Sprintf(
				"position_weight: %s projected weight %.4f%% exceeds max %.4f%% (held %.2f + order %.2f over equity %.2f)",
				intent.Symbol, weight*100, limits.EffectiveMaxPositionWeight*100, held, notional, view.Equity)
			if limits.OvernightActive && limits.OvernightPosture == OvernightConservativeHalt {
				// halt 的真实语义是「当日禁止新开仓」：上限投影为 0，拒绝文案
				// 必须点名来源，否则读者会以为快照本身把上限配成了 0。
				reason += fmt.Sprintf("; overnight_halt: trading_day=%s 当日禁止新开仓（缺数据保守降级）",
					limits.OvernightTradingDay)
			}
			verdict.Reason = reason
			return verdict, nil
		}
	}

	// 放行：Gate 留空（无命中），DecisionID 一路带回。
	verdict.Allowed = true
	return verdict, nil
}

// blacklistReason 解析名单并给出拒绝原因；空串表示放行。
//
// 全部失败腿都返回带 `blacklist:` 前缀的原因（最终落成 `*RejectionError.Rule`），
// 不允许把「查不到 / 对不上」翻译成「没名单所以放行」。
//
// `policy` 由 `CheckOrder` 传入（一次裁决一份：见那里的注释），不在这里再读一次
// 原子指针 —— 否则「查名单」与「判权重」可能用上两份不同的快照。
func (r *StandardRiskEngine) blacklistReason(ctx context.Context, intent OrderIntent, policy Policy) string {
	listPolicy := policy.Blacklist
	// 内容寻址与身份校验只有一份实现（`ResolveVerifiedBlacklist`）：回测 PIT 的
	// 生产装配用同一函数，两条路径不会在「list_id / hash 对不上」上分叉。
	list, err := ResolveVerifiedBlacklist(ctx, r.blacklist, *listPolicy)
	if err != nil {
		return "blacklist: " + err.Error()
	}
	entry, blocked := list.BlockingEntry(intent.Symbol, intent.Ts)
	if !blocked {
		return ""
	}
	return fmt.Sprintf("blacklist: %s blocked by governance list %s: %s (source %s, announced %s, effective %s)",
		intent.Symbol, listPolicy.ListID, entry.Reason, entry.Source,
		entry.AnnounceTime.Format(time.RFC3339), entry.EffectiveFrom.Format(time.RFC3339))
}

// orderNotional 返回本次下单的名义金额；第二个返回值非空表示「折算不出来」
// 的拒绝原因（fail-closed）。
//
// 市价单的 intent.Price 按契约是 0，此时必须拿参考价 —— 拿不到就拒，
// 不能用「价格未知所以跳过权重」把上限悄悄关掉。
func (r *StandardRiskEngine) orderNotional(ctx context.Context, intent OrderIntent) (float64, string) {
	price := intent.Price
	if price <= 0 {
		ref, err := r.portfolio.ReferencePrice(ctx, intent.Symbol)
		if err != nil {
			return 0, "portfolio: reference price for " + intent.Symbol + " unavailable: " + err.Error()
		}
		if ref <= 0 {
			return 0, fmt.Sprintf("portfolio: reference price for %s is %v — cannot evaluate weight cap", intent.Symbol, ref)
		}
		price = ref
	}
	return intent.Qty * price, ""
}
