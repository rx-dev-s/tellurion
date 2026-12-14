package main

// ADR-054 D5 的 core 接线判据：追踪不是「装了包」，而是
//   - buildRouter 真的把中间件挂在最前面（被 403 的请求也要有 span）；
//   - 入站 traceparent 优先（跨服务链路不断）；
//   - 出站调用带 traceparent（否则下游看不到上游）。
//
// 用「响应头 X-Trace-ID == 入站 traceparent 的 trace_id」这条断言，
// 是因为它同时证明了三件事：中间件在链上、提取生效、回写生效。
// 只断言「有个 32 位十六进制」会放过「自己新起一条 trace」这种断链形态。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"tellurion/pkg/auth"
	"tellurion/pkg/bootstrap"
)

const tracingParent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

func TestBuildRouter_WiresTracingMiddleware(t *testing.T) {
	shutdown, err := initTracing()
	require.NoError(t, err, "无 OTEL endpoint 时 initTracing 必须返回 no-op 而不是错误")
	require.NotNil(t, shutdown)
	defer func() { _ = shutdown(context.Background()) }()

	r := routerWithProbe(t, auth.NewService(nil, auth.Config{OpenAccess: true}), `
logging:
  level: info
`)

	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	req.Header.Set("traceparent", tracingParent)
	req.Header.Set("X-Request-ID", "rid-trace-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	traceID := w.Header().Get("X-Trace-ID")
	require.Regexp(t, regexp.MustCompile(`^[0-9a-f]{32}$`), traceID)
	require.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", traceID,
		"入站 traceparent 必须成为本请求的 trace_id（否则链路在这一跳断掉）")
}

func TestWithTracingInjectsTraceparentOnOutbound(t *testing.T) {
	shutdown, err := initTracing()
	require.NoError(t, err)
	defer func() { _ = shutdown(context.Background()) }()

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("traceparent")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := withTracing(bootstrap.HTTPClient)
	require.NotNil(t, client)
	resp, err := client.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Regexp(t, regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-0[01]$`), got,
		"出站必须注入合法 traceparent")
}

func TestWithTracingKeepsInnerTransport(t *testing.T) {
	base := &http.Client{Timeout: 3}
	wrapped := withTracing(base)
	require.Equal(t, base.Timeout, wrapped.Timeout)
	require.NotNil(t, wrapped.Transport, "外层 transport 不能丢")
}
