package wiring

// V-35.P3 / V-35.P1 的**成交侧生产入口**：手工单被券商回执确认成交后，
// 把同一笔事实同时喂给换手日账与冷静期判据。
//
// 为什么生产入口在这里：`pkg/risk` 与 `pkg/turnover` 都不该认识 HTTP 执行链；
// 装配层负责把「订单结果」翻成两个域需要的形状。两个生产者的共同纪律：
//
//   - 只在**真实成交**（`filled_qty > 0`）时被调用，不使用合成成交凑数；
//   - 失败必须原样上抛给调用方记录（不得 `_ =`）：内存里触发了、库里没写，
//     重启后冷却/额度会凭空恢复；
//   - 缺关键事实（权益 / 成交前成本 / 交易日）时**不猜**：宁可让该笔观测不产生，
//     也不拿一个默认值触发冷却或记账。

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tellurion/pkg/risk"
	"tellurion/pkg/turnover"
)

// manualFillOpenedBy 是手工单成交路径开立日账时留痕的操作人。
const manualFillOpenedBy = "analysis-service:manual-order-fill"

// TurnoverFillProducer 把手工单成交记进**账户级**换手日账。
type TurnoverFillProducer struct {
	source        *turnover.Source
	accountID     string
	dailyFraction float64
}

// NewTurnoverFillProducer 装配成交记账生产者。
//
// 三个输入都是部署事实，缺一即装配失败（不写代码默认值）：
// 账本源、账户作用域、日度比例。
func NewTurnoverFillProducer(source *turnover.Source, accountID string, dailyFraction float64) (*TurnoverFillProducer, error) {
	if source == nil {
		return nil, errors.New("wiring: 换手成交记账需要 turnover.Source —— 没有账本就没有记账面")
	}
	if accountID == "" {
		return nil, errors.New("wiring: 换手成交记账需要账户（risk.turnover.account_id）—— 空账户不得当默认账户")
	}
	if !(dailyFraction > 0 && dailyFraction <= 1) {
		return nil, fmt.Errorf("wiring: 换手日度比例必须落在 (0,1]，得到 %v", dailyFraction)
	}
	return &TurnoverFillProducer{source: source, accountID: accountID, dailyFraction: dailyFraction}, nil
}

// RecordManualFill 先按交易日开账（幂等），再记一笔成交。
//
// 开账用**成交前的权益**：当日额度是「当日权益 × 日度比例」，必须在第一笔
// 成交前冻结；用成交后权益会让额度随成交本身漂移。
func (p *TurnoverFillProducer) RecordManualFill(
	ctx context.Context,
	equity float64,
	symbol, side, fillRef string,
	notional float64,
	filledAt time.Time,
) error {
	if p == nil || p.source == nil {
		return errors.New("wiring: 换手成交记账未装配")
	}
	if !(equity > 0) {
		return fmt.Errorf("wiring: 换手记账缺少正权益（得到 %v）—— 额度算不出来不等于没有额度", equity)
	}
	if filledAt.IsZero() {
		return errors.New("wiring: 换手记账缺少成交时刻（零值会被读成 0001-01-01）")
	}

	day := turnover.DayKey{AccountID: p.accountID, TradeDate: filledAt}
	if _, err := p.source.EnsureOpen(ctx, turnover.OpenRequest{
		Day:           day,
		Equity:        equity,
		DailyFraction: p.dailyFraction,
		OpenedBy:      manualFillOpenedBy,
	}); err != nil {
		return fmt.Errorf("wiring: 换手日账开账失败: %w", err)
	}
	if _, err := p.source.RecordFill(ctx, turnover.FillRequest{
		Day:      day,
		FillRef:  fillRef,
		Symbol:   symbol,
		Side:     side,
		Notional: notional,
		FilledAt: filledAt,
	}); err != nil {
		return fmt.Errorf("wiring: 换手成交记账失败: %w", err)
	}
	return nil
}

// CooldownStopLossProducer 把一笔**已实现亏损的卖出成交**喂给冷静期判据。
//
// 它是 `PersistentCooldown.TriggerIfWarranted` 在真实链上的唯一触发入口：
// 判据、状态机与落库都在 `risk.CooldownController` 里，本类型只负责把手工单
// 路径的键（标的级）与事实（已实现盈亏、权益、交易日）搬运过去。
type CooldownStopLossProducer struct {
	ctrl *risk.CooldownController
}

// NewCooldownStopLossProducer 装配冷静期触发侧。
func NewCooldownStopLossProducer(ctrl *risk.CooldownController) (*CooldownStopLossProducer, error) {
	if ctrl == nil {
		return nil, errors.New("wiring: 冷静期触发侧需要 CooldownController（持久化落库由它内部完成）")
	}
	return &CooldownStopLossProducer{ctrl: ctrl}, nil
}

// ObserveManualSell 记一笔卖出成交的已实现盈亏并跑触发判据。
//
// `day` 必须是该笔成交所属交易日；`equity` 必须是成交时刻的账户权益。
// 任一缺失由控制器返回错误（判据不可执行），本层不补默认值。
func (p *CooldownStopLossProducer) ObserveManualSell(
	ctx context.Context,
	symbol string,
	day time.Time,
	realizedPnL, equity float64,
) error {
	if p == nil || p.ctrl == nil {
		return errors.New("wiring: 冷静期触发侧未装配")
	}
	// 手工单没有策略名：键口径与读面一致（`CooldownScopeSymbol` ⇒ 标的）。
	key, err := p.ctrl.State().Key(symbol, "")
	if err != nil {
		return err
	}
	_, err = p.ctrl.ObserveStopLoss(ctx, risk.StopLossObservation{
		Key:         key,
		Day:         day,
		RealizedPnL: realizedPnL,
		Equity:      equity,
	})
	return err
}
