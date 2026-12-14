package wiring

// I-V34.P5 的**ADT 取数口装配**：把行情面的日线读取接成 `risk.ADTSource`。
//
// 为什么要这一层：ADT 的口径与算法唯一真相在 `pkg/backtest`（20 日中位 /
// 停牌剔除 / as-of 过滤），`pkg/risk` 只声明端口与判定。装配层的职责仅是把
// `marketdata.Provider.GetOHLCV` 翻成 `backtest.DailyBarReader`，并守住一条
// PIT 纪律：**截至 as-of 不可见的 bar 不得进入样本**。
//
// 为什么要在这里再挡一次可见性：`ComputeADT` 只比较 `bar.Date <= asOf`，
// 而日线的 `Date` 是交易日零点。若 as-of 是当日 10:00，当日那根日线（15:00
// 才可见）的 `Date` 仍然小于 as-of，会被当成已发生的成交纳入中位 —— 这是
// 前视泄漏。原始 HTTP provider 又不填 `VisibleAt`，所以由本适配器按
// `barVisibleAt`（与新鲜度取数口同一口径）把未来可见的 bar 剔除。

import (
	"context"
	"errors"
	"time"

	"tellurion/pkg/backtest"
	"tellurion/pkg/domain"
	"tellurion/pkg/marketdata"
	"tellurion/pkg/risk"
)

// adtReadTimeout 是单次 ADT 取数的上限。取不到就返回错误（流动性门据此记
// not_evaluated / reject），不返回零值读数。
const adtReadTimeout = 15 * time.Second

// providerBarReader 把 `marketdata.Provider` 适配成 `backtest.DailyBarReader`。
type providerBarReader struct {
	provider marketdata.Provider
	timeout  time.Duration
}

// DailyBars 取 [from, to] 的日线，并剔除截至 to 尚不可见的 bar（PIT 闸门）。
func (r providerBarReader) DailyBars(symbol string, from, to time.Time) ([]domain.OHLCV, error) {
	if r.provider == nil {
		return nil, errors.New("wiring: ADT 取数口未接行情 provider")
	}
	timeout := r.timeout
	if timeout <= 0 {
		timeout = adtReadTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	bars, err := r.provider.GetOHLCV(ctx, symbol, from, to)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.OHLCV, 0, len(bars))
	for _, bar := range bars {
		if !bar.Date.IsZero() && bar.Date.After(to) {
			continue
		}
		at := barVisibleAt(bar)
		if !at.IsZero() && at.After(to) {
			continue
		}
		visible = append(visible, bar)
	}
	return visible, nil
}

// NewADTSource 装配流动性门的 ADT 取数口（口径与算法都取自 `pkg/backtest`）。
//
// 缺 provider 在装配期失败，不等到第一笔单：没有取数口就没有读数，流动性门
// 只能稳定不可判 —— 那是「看起来接了」，不是接线。
func NewADTSource(provider marketdata.Provider) (risk.ADTSource, risk.ADTCaliber, error) {
	if provider == nil {
		return nil, risk.ADTCaliber{}, errors.New(
			"wiring: ADT 取数口需要行情 provider —— 没有取数口，流动性门只能稳定不可判")
	}
	caliber := backtest.ADTCaliber()
	if err := caliber.Validate(); err != nil {
		return nil, risk.ADTCaliber{}, err
	}
	source := backtest.ADTProvider{Bars: providerBarReader{provider: provider, timeout: adtReadTimeout}}
	return source, caliber, nil
}
