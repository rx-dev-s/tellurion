package wiring

// V-34 / I-V34.P5 的取数口装配判据：ADT 读数必须**截至 as-of 可见**，不得把
// 当日尚未收盘的日线当成已发生的成交量（前视泄漏）。

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/domain"
	"tellurion/pkg/marketdata"
)

func TestADTSourceExcludesBarsNotVisibleAtAsOf(t *testing.T) {
	t.Parallel()

	mem := marketdata.NewInMemoryProvider()
	start := utcDate(2026, 12, 1)
	bars := make([]domain.OHLCV, 0, 30)
	for i := 0; i < 30; i++ {
		day := start.AddDate(0, 0, i)
		bars = append(bars, domain.OHLCV{
			Symbol: "600000.SH", Date: day, Close: 10, Volume: float64(1_000_000 + i),
			Frequency: "1d",
		})
	}
	mem.LoadOHLCV("600000.SH", bars)

	source, caliber, err := NewADTSource(mem)
	require.NoError(t, err)

	asOf := time.Date(2026, 12, 30, 10, 0, 0, 0, time.FixedZone("CST", 8*3600)) // 当日 15:00 才可见
	reading, err := source.ADT("600000.SH", asOf)
	require.NoError(t, err)

	assert.True(t, reading.AsOf.Equal(asOf), "读数基准日必须原样回传")
	assert.Equal(t, caliber.Window, reading.Window)
	assert.True(t, reading.LastDate.Before(utcDate(2026, 12, 30)),
		"as-of 当日 10:00 看不到当日收盘 bar：最后一根必须是前一交易日，得到 %s", reading.LastDate)
	assert.Equal(t, utcDate(2026, 12, 29), reading.LastDate)
}

func TestNewADTSourceRequiresProvider(t *testing.T) {
	t.Parallel()

	_, _, err := NewADTSource(nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "provider")
}
