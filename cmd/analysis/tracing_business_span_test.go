package main

// ADR-054 D5 的业务 span 判据：光有 server span 只能回答「哪个 HTTP 请求慢」，
// 回答不了「这次回测是哪个策略、卡在哪一步」。这里钉住两条业务 span：
//   - `backtest.run`：策略 / 区间 / 标的数是属性，失败时状态为 Error；
//   - `execution.order.submit`：订单四要素 + decision_id 是属性，风控拒绝时状态为 Error。
//
// 断言用真 provider + 内存 exporter（不是 no-op），否则「有 span」是永真。

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/rs/zerolog"
)

// installRecordingProvider 把全局 tracer provider 换成内存记录版。
// 不并行：全局 provider 是进程级状态（本文件三条用例都串行跑）。
func installRecordingProvider(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(context.Background())
	})
	return rec
}

// spanByName 从已结束的 span 里找第一条指定名字的；找不到即测试失败（不是跳过）。
func spanByName(t *testing.T, rec *tracetest.SpanRecorder, name string) sdktrace.ReadOnlySpan {
	t.Helper()
	for _, s := range rec.Ended() {
		if s.Name() == name {
			return s
		}
	}
	t.Fatalf("没有采集到 %q span（实际 %d 条）", name, len(rec.Ended()))
	return nil
}

func attrsOf(s sdktrace.ReadOnlySpan) map[string]string {
	out := map[string]string{}
	for _, kv := range s.Attributes() {
		out[string(kv.Key)] = kv.Value.Emit()
	}
	return out
}

func TestBacktestRunSpan_CarriesIdentityAndErrorStatus(t *testing.T) {
	rec := installRecordingProvider(t)

	// 日期不可解析 ⇒ 引擎在访问任何 store 之前返回 AppError（AUD-60 的既有腿），
	// span 因此一定能结束并带 Error 状态。
	const body = `{"strategy":"momentum","stock_pool":["600000.SH"],"start_date":"2024-13-99","end_date":"2024-01-31","initial_capital":1000000,` +
		lockZeroEngine + `}`
	w := postBacktest(t, body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	span := spanByName(t, rec, "backtest.run")
	attrs := attrsOf(span)
	assert.Equal(t, "momentum", attrs["backtest.strategy"])
	assert.Equal(t, "go", attrs["backtest.kernel"])
	assert.Equal(t, "1", attrs["backtest.stock_pool_size"])
	assert.Equal(t, codes.Error, span.Status().Code,
		"引擎失败必须把 span 状态置 Error，否则「哪次回测失败」在 Tempo 里筛不出来")
}

func TestOrderSubmitSpan_CarriesOrderIdentityAndRejection(t *testing.T) {
	rec := installRecordingProvider(t)

	trader := &countingTrader{}
	h := NewExecutionHandler(trader, zerolog.Nop(), "",
		WithExecutionRiskGate(newTestRiskGate(t)))

	// 150 股非整手 ⇒ 数量规则拒绝（422 + risk_rejected），broker 零调用。
	w := postOrderBody(t, h, `{"decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9","symbol":"000001.SZ","side":"long","type":"limit","quantity":150,"price":10}`)
	require.Equal(t, http.StatusUnprocessableEntity, w.Code, w.Body.String())
	require.Equal(t, 0, trader.calls())

	span := spanByName(t, rec, "execution.order.submit")
	attrs := attrsOf(span)
	assert.Equal(t, "000001.SZ", attrs["order.symbol"])
	assert.Equal(t, "long", attrs["order.side"])
	assert.Equal(t, "limit", attrs["order.type"])
	assert.Equal(t, "150", attrs["order.quantity"])
	assert.Equal(t, "0a1b2c3d4e5f60718293a4b5c6d7e8f9", attrs["order.decision_id"])
	assert.Equal(t, codes.Error, span.Status().Code,
		"风控拒绝必须把 span 状态置 Error，否则「被哪道门拒了」在 Tempo 里看不出来")
}
