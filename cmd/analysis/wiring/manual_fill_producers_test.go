package wiring

// V-35.P1 / V-35.P3 的成交侧生产入口判据：
//   - 冷静期触发侧在**真实亏损越线**时写 store；未越线不写（判据不是「每次止损都冷却」）。
//   - 换手记账缺权益/账户/比例时拒绝装配或拒绝记账，不拿默认值顶上。

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/risk"
	"tellurion/pkg/turnover"
)

type recordingCooldownStore struct {
	mu       sync.Mutex
	triggers []risk.CooldownTriggerEvent
}

func (s *recordingCooldownStore) LoadCooldowns(context.Context, string) ([]risk.CooldownRecord, error) {
	return nil, nil
}

func (s *recordingCooldownStore) RecordCooldownTrigger(_ context.Context, ev risk.CooldownTriggerEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.triggers = append(s.triggers, ev)
	return nil
}

func (s *recordingCooldownStore) RecordCooldownRelease(context.Context, risk.CooldownReleaseEvent) error {
	return nil
}

func (s *recordingCooldownStore) triggerCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.triggers)
}

func newCooldownProducerForTest(t *testing.T, store risk.CooldownStore) *CooldownStopLossProducer {
	t.Helper()

	state, err := risk.NewCooldownState(risk.CooldownConfig{
		Scope: risk.CooldownScopeSymbol, Window: 3,
	})
	require.NoError(t, err)
	pc, err := risk.NewPersistentCooldown(state, store, risk.CooldownScopeDefault, risk.CooldownTriggerPolicy{
		Version:          "test-cooldown-v1",
		WindowDays:       3,
		LossWindowDays:   3,
		LossThresholdBps: 300,
		EquityBasis:      risk.CooldownEquityBasisMarkToMarket,
	})
	require.NoError(t, err)
	ctrl, err := risk.NewPersistentCooldownController(pc)
	require.NoError(t, err)
	producer, err := NewCooldownStopLossProducer(ctrl)
	require.NoError(t, err)
	return producer
}

func TestCooldownProducerWritesOnlyWhenLossCrossesThreshold(t *testing.T) {
	t.Parallel()

	store := &recordingCooldownStore{}
	producer := newCooldownProducerForTest(t, store)
	day := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	equity := 1_000_000.0

	require.NoError(t, producer.ObserveManualSell(context.Background(), "600000.SH", day, -100, equity),
		"未越线的亏损是正常结论，不是错误")
	assert.Zero(t, store.triggerCount(), "1bps 亏损不得触发 300bps 阈值的冷却")

	require.NoError(t, producer.ObserveManualSell(context.Background(), "600000.SH", day, -100_000, equity),
		"越线触发应成功落库")
	assert.Equal(t, 1, store.triggerCount(), "10% 亏损必须写一条触发事件（库不为空的前提）")
}

func TestCooldownProducerRequiresController(t *testing.T) {
	t.Parallel()

	_, err := NewCooldownStopLossProducer(nil)
	require.Error(t, err)
}

func TestTurnoverFillProducerRefusesMissingFacts(t *testing.T) {
	t.Parallel()

	_, err := NewTurnoverFillProducer(nil, "default", 0.2)
	require.Error(t, err, "缺账本必须装配失败")

	source := mustTurnoverSource(t)
	_, err = NewTurnoverFillProducer(source, "", 0.2)
	require.Error(t, err, "空账户不得当默认账户")

	_, err = NewTurnoverFillProducer(source, "default", 0)
	require.Error(t, err, "日度比例必须落在 (0,1]")

	producer, err := NewTurnoverFillProducer(source, "default", 0.2)
	require.NoError(t, err)
	err = producer.RecordManualFill(context.Background(), 0, "600000.SH", "buy", "f1", 1000, time.Now())
	require.Error(t, err, "缺正权益不得记账（不编造额度）")
}

// fakeTurnoverLedger 是「只用于装配校验」的记账面：真的接收一次开账/记账，
// 不落库。
type fakeTurnoverLedger struct {
	mu   sync.Mutex
	day  turnover.DayState
	used float64
}

func (f *fakeTurnoverLedger) OpenDay(_ context.Context, req turnover.OpenRequest) (turnover.DayState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.day = turnover.DayState{
		Day: req.Day, Equity: req.Equity, DailyFraction: req.DailyFraction,
		OpenedAt: time.Now(), Used: f.used,
	}
	return f.day, nil
}

func (f *fakeTurnoverLedger) RecordFill(_ context.Context, req turnover.FillRequest) (turnover.DayState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.used += req.Notional
	f.day.Used = f.used
	return f.day, nil
}

func (f *fakeTurnoverLedger) LoadDay(context.Context, turnover.DayKey) (turnover.DayState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.day.Equity == 0 {
		return turnover.DayState{}, turnover.ErrDayNotOpened
	}
	return f.day, nil
}

type fakeTurnoverCalendar struct{}

func (fakeTurnoverCalendar) GetTradingDays(context.Context, time.Time, time.Time) ([]time.Time, error) {
	return []time.Time{time.Now()}, nil
}

func mustTurnoverSource(t *testing.T) *turnover.Source {
	t.Helper()
	source, err := turnover.NewSource(&fakeTurnoverLedger{}, fakeTurnoverCalendar{})
	require.NoError(t, err)
	return source
}

// TestTurnoverFillProducerRecordsRealNotional：真实成交按账户记账，名义额进当日已用。
func TestTurnoverFillProducerRecordsRealNotional(t *testing.T) {
	t.Parallel()

	ledger := &fakeTurnoverLedger{}
	source, err := turnover.NewSource(ledger, fakeTurnoverCalendar{})
	require.NoError(t, err)
	producer, err := NewTurnoverFillProducer(source, "default", 0.2)
	require.NoError(t, err)

	now := time.Now()
	require.NoError(t, producer.RecordManualFill(context.Background(), 1_000_000, "600000.SH", "buy", "f1", 12_345, now))
	assert.InDelta(t, 12_345, ledger.used, 1e-9, "当日已用必须来自真实成交名义额")
	assert.Equal(t, "default", ledger.day.Day.AccountID)
}
