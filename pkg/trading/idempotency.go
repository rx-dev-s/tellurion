package trading

import "context"

// clientOrderIDKey 是「订单意图幂等键」的上下文传递键。
//
// 为什么用 context 而不是改 Trader 接口：`SubmitOrder(ctx, symbol, direction,
// orderType, quantity, price)` 是既有公共接口（pkg/trading/trader.go 与多个
// 适配器/测试实现），加参数会波及所有实现；而幂等键在语义上属于「这次调用
// 的身份」，随 context 走最贴近 HTTP 请求生命周期，也不会被误当成业务字段。
//
// F9：上游（手工单 handler / 执行算法）必须调 WithClientOrderID；下游
// （brokerhttp）读到就逐字用于 `client_order_id`，读到空才生成（legacy）。
type clientOrderIDContextKey struct{}

// WithClientOrderID 把订单意图幂等键放进 ctx。
func WithClientOrderID(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, clientOrderIDContextKey{}, id)
}

// ClientOrderIDFromContext 读出订单意图幂等键（没有则空串）。
func ClientOrderIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(clientOrderIDContextKey{}).(string)
	return id
}
