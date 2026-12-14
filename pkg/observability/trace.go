// 业务 span 的唯一入口（ADR-054 D5）。
//
// 为什么需要这一层：server span 只回答「哪个 HTTP 请求慢」，回答不了「这次回测
// 是哪个策略、哪个区间、哪一步失败」。业务 span 用 `pkg/observability` 起，是
// 因为追踪的装配（provider / exporter / 采样）已经在 kit 的 `otel` 包里，这里
// 多包一层只是为了让业务代码**不直接依赖 otel API** —— 换实现时只改这一处。
//
// 无 provider（未设 OTEL_EXPORTER_OTLP_ENDPOINT）时 `otel.Tracer` 返回 no-op，
// 下面的函数照常返回可调用的 span（End 是空操作），不会给业务路径加分支。
package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName 是 instrumentation scope 名，与 module 同名，便于在 Tempo 里
// 区分「谁起的 span」。
const tracerName = "tellurion"

// StartSpan 起一个业务 span。attrs 只放跨服务对账要用的身份
// （策略 / 区间 / 订单四要素），不放价格序列、持仓明细这类高基数噪声。
func StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer(tracerName).Start(ctx, name, trace.WithAttributes(attrs...))
}

// EndSpan 结束 span。err 非空时记异常并把状态置 Error；为空时保持 Unset ——
// 不伪造 OK（otel 语义：Unset 表示「未判定」，由上游聚合决定）。
func EndSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
