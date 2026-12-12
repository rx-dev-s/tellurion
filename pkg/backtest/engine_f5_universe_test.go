package backtest

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/domain"
)

// F5-a（ODR-078 D5）：历史 universe 不可判时**不得静默当全集**。
//
// 判据：
//   - 请求带 index_code 且生产侧没有区间成分读面 ⇒ DATA_QUALITY 拒绝，
//     并在错误里明确告诉调用方改用 stock_pool；
//   - 反证腿：不带 index_code 时照常返回 StockPool，不误伤正常路径。
//
// 破坏验证：把 resolveRunUniverse 改回「传 nil reader 只告警」→ 第一条必须红。
func TestF5_IndexCodeUniverseFailsLoud(t *testing.T) {
	eng := &Engine{}
	days := []time.Time{time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}

	_, err := eng.resolveRunUniverse(context.Background(), domain.BacktestParams{
		StockPool: []string{"600000.SH"},
		IndexCode: "000300.SH",
	}, days, zerolog.Nop())
	require.Error(t, err, "index_code without a constituents reader must not silently run stock_pool only")
	assert.Contains(t, err.Error(), "stock_pool", "the error must tell the caller what to pass instead")
	assert.Contains(t, err.Error(), "unavailable")

	got, err := eng.resolveRunUniverse(context.Background(), domain.BacktestParams{
		StockPool: []string{"600000.SH", "600000.SH", "000001.SZ"},
	}, days, zerolog.Nop())
	require.NoError(t, err)
	assert.Equal(t, []string{"000001.SZ", "600000.SH"}, got, "plain stock_pool path must keep working (sorted, deduped)")
}
