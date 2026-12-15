package trading_test

// E-V31-2（I-V31.P4）的**生产调用点**判据：治理黑名单在 ExecEngine.Submit 上生效。
//
// `pkg/risk` 的 `TestBlacklistGate` 钉的是裁决本身；本用例钉的是
// 「订单真的走到那道裁决，且被拒的单**没有**送给 broker」——两者的差别正是
// 「有规则、没生效」与「生效」的差别：只测裁决时，Submit 里漏掉 CheckOrder
// 或把裁决丢掉，pkg/risk 的用例仍然全绿。
//
// 判据：
//   - 名单里的标的买入 ⇒ 返回 risk_rejected（规则归因 blacklist），broker 未收到订单；
//   - 同一账户/同一时点，名单外的标的买入 ⇒ 送达 broker（对照，证明拒绝不是别的门造成）；
//   - 名单里的标的**卖出** ⇒ 放行（否则名单会让持仓无法退出）。

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"

	"tellurion/pkg/domain"
	"tellurion/pkg/risk"
	"tellurion/pkg/trading"
)

// blacklistFakeBroker 记录送达的订单；被风控拒掉的单不得出现在这里。
type blacklistFakeBroker struct {
	submitted []domain.Order
}

func (b *blacklistFakeBroker) Connect() error    { return nil }
func (b *blacklistFakeBroker) Disconnect() error { return nil }
func (b *blacklistFakeBroker) SubmitOrder(order domain.Order) (string, error) {
	b.submitted = append(b.submitted, order)
	return "broker-" + order.Symbol, nil
}
func (b *blacklistFakeBroker) CancelOrder(string) error                 { return nil }
func (b *blacklistFakeBroker) GetOrderStatus(string) (string, error)    { return "filled", nil }
func (b *blacklistFakeBroker) GetPositions() ([]domain.Position, error) { return nil, nil }
func (b *blacklistFakeBroker) GetAccountBalance() (float64, error)      { return 1_000_000, nil }

// blacklistPortfolio 是裁决所需的只读账户事实（权益 / 持仓 / 参考价）。
type blacklistPortfolio struct{}

func (blacklistPortfolio) AccountView(context.Context) (risk.AccountView, error) {
	return risk.AccountView{Equity: 1_000_000, PositionValue: map[string]float64{}}, nil
}

func (blacklistPortfolio) ReferencePrice(context.Context, string) (float64, error) {
	return 10, nil
}

// staticBlacklist 按内容寻址返回固定名单（`CheckOrder` 自己会比对 list_id 与 hash）。
type staticBlacklist struct{ list risk.BlacklistList }

func (s staticBlacklist) ResolveBlacklist(context.Context, string, string) (risk.BlacklistList, error) {
	return s.list, nil
}

func newBlacklistExecEngine(t *testing.T) (*trading.StandardExecEngine, *blacklistFakeBroker, time.Time) {
	t.Helper()

	asOf := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	list := risk.BlacklistList{
		ListID: "gov-submit-e2e",
		Entries: []risk.BlacklistEntry{{
			Symbol:        "600000.SH",
			Reason:        "regulator penalty",
			Source:        "csrc",
			AnnounceTime:  asOf.AddDate(0, 0, -2),
			EffectiveFrom: asOf.AddDate(0, 0, -1),
			ExpiresAt:     asOf.AddDate(0, 0, 30),
			Status:        risk.BlacklistStatusActive,
		}},
	}
	hash, err := list.Hash()
	require.NoError(t, err, "测试名单必须可内容寻址")

	policy := risk.BuiltinPolicy()
	// 只拿掉权重门的干扰（出厂 10% 会把每条腿都判超限，掩盖黑名单归因）。
	policy.Config.MaxPositionWeight = 0.5
	policy.Blacklist = &risk.BlacklistPolicy{
		ListID:          list.ListID,
		ListVersionHash: hash,
		AsOf:            asOf,
		SourcePolicy:    risk.BlacklistSourcePolicyFailClosed,
	}

	gate, err := risk.NewStandardRiskEngine(policy, blacklistPortfolio{}, nil,
		risk.WithBlacklistReader(staticBlacklist{list: list}))
	require.NoError(t, err)

	broker := &blacklistFakeBroker{}
	exec, err := trading.NewStandardExecEngine(gate, broker)
	require.NoError(t, err)
	return exec, broker, asOf
}

func submitIntent(symbol string, side cdom.Direction, ts time.Time) trading.OrderIntent {
	return risk.OrderIntent{
		OrderID:    "ord-" + symbol,
		RunID:      "run-submit-e2e",
		DecisionID: "0123456789abcdef0123456789abcdef",
		Symbol:     symbol,
		Side:       side,
		OrderType:  domain.OrderTypeMarket,
		Qty:        100,
		Price:      10,
		Ts:         ts,
	}
}

func TestExecSubmitRejectsBlacklistedBuy(t *testing.T) {
	exec, broker, asOf := newBlacklistExecEngine(t)

	_, err := exec.Submit(context.Background(), submitIntent("600000.SH", cdom.DirectionLong, asOf))
	require.Error(t, err, "名单里的买单必须被拒")
	assert.True(t, errors.Is(err, risk.ErrOrderRejected), "拒绝必须是风控拒绝语义：%v", err)

	var typed *risk.RejectionError
	require.ErrorAs(t, err, &typed)
	assert.Equal(t, string(risk.GateOrderBlacklist), typed.Rule, "拒绝必须归因到黑名单规则")
	assert.Empty(t, broker.submitted, "被风控拒绝的单**不得**送给 broker")

	// 对照组：同一时点、同一账户，名单外的标的必须送达 broker。
	_, err = exec.Submit(context.Background(), submitIntent("600001.SH", cdom.DirectionLong, asOf))
	require.NoError(t, err, "名单外的买单不应被拒：%v", err)
	require.Len(t, broker.submitted, 1)
	assert.Equal(t, "600001.SH", broker.submitted[0].Symbol)

	// 卖出/减仓不得被名单挡住（否则持仓无法退出）。
	_, err = exec.Submit(context.Background(), submitIntent("600000.SH", cdom.DirectionClose, asOf))
	require.NoError(t, err, "名单不得阻止卖出/减仓：%v", err)
	require.Len(t, broker.submitted, 2)
	assert.Equal(t, cdom.DirectionClose, broker.submitted[1].Direction)
}
