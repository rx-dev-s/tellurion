package risk

// blacklist_http_test.go —— 名单内容读取面的 HTTP 客户端判据（CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE）。
//
// 判据分两层：
//  1. 传输层：成功路径真的按 `{list_id, list_version_hash}` 发 POST、带 service token，
//     并复核响应；非 200 / 超时 / 解析失败 / list_id 不符 / hash 不符一律 fail-closed，
//     **不得**返回空名单冒充「没有黑名单」。
//  2. 装配层：同一个 HTTP 读取器装进 `GovernanceSource` 后，订单闸门对名单内买单
//     拒绝、对卖出放行（reader 接口的 list_id 参数与 hash 复核真的在路径上）。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// blacklistWireHandler 按风险仓 `resolveBlacklistBody` 的形状回名单。
func blacklistWireHandler(t *testing.T, status int, mutate func(body map[string]any)) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != BlacklistResolvePath {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer service-token" {
			t.Errorf("Authorization = %q, want the service token", got)
		}
		var req struct {
			ListID          string `json:"list_id"`
			ListVersionHash string `json:"list_version_hash"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		list, hash := governanceTestList(t)
		if req.ListID != "" {
			list.ListID = req.ListID
		}
		if req.ListVersionHash != "" {
			hash = req.ListVersionHash
		}
		body := map[string]any{
			"list_id":           list.ListID,
			"list_version_hash": hash,
			"entry_count":       len(list.Entries),
			"entries":           list.Entries,
			"resolved_at":       "2026-03-02T00:00:00Z",
		}
		if mutate != nil {
			mutate(body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusOK {
			_ = json.NewEncoder(w).Encode(body)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "nope", "code": "blacklist_list_not_found"})
	}
}

func newBlacklistHTTPReader(t *testing.T, srv *httptest.Server, timeout time.Duration) *HTTPBlacklistReader {
	t.Helper()
	reader, err := NewHTTPBlacklistReader(srv.URL, "service-token", timeout)
	require.NoError(t, err)
	require.Equal(t, srv.URL+BlacklistResolvePath, reader.Endpoint())
	return reader
}

func TestHTTPBlacklistReader_Success(t *testing.T) {
	t.Parallel()
	list, hash := governanceTestList(t)
	srv := httptest.NewServer(blacklistWireHandler(t, http.StatusOK, nil))
	defer srv.Close()

	got, err := newBlacklistHTTPReader(t, srv, 0).ResolveBlacklist(context.Background(), list.ListID, hash)
	require.NoError(t, err)
	assert.Equal(t, list.ListID, got.ListID)
	require.Len(t, got.Entries, 1)
	assert.Equal(t, "600000.SH", got.Entries[0].Symbol)
}

func TestHTTPBlacklistReader_EmptyListIsValid(t *testing.T) {
	t.Parallel()
	empty := BlacklistList{ListID: "gov-empty"}
	emptyHash, err := empty.Hash()
	require.NoError(t, err)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"list_id":           "gov-empty",
			"list_version_hash": emptyHash,
			"entry_count":       0,
			"entries":           nil, // 对端把空集编码成 null 也必须能读
			"resolved_at":       "2026-03-02T00:00:00Z",
		})
	}))
	defer srv.Close()

	got, err := newBlacklistHTTPReader(t, srv, 0).ResolveBlacklist(context.Background(), "gov-empty", emptyHash)
	require.NoError(t, err, "空名单是合法内容，不是读取失败")
	assert.Empty(t, got.Entries)
}

func TestHTTPBlacklistReader_FailClosed(t *testing.T) {
	t.Parallel()
	list, hash := governanceTestList(t)

	cases := []struct {
		name    string
		status  int
		mutate  func(map[string]any)
		timeout time.Duration
		want    string
	}{
		{name: "404 hash 不符", status: http.StatusNotFound, want: "blacklist_list_not_found"},
		{name: "403 非 service", status: http.StatusForbidden, want: "service 角色"},
		{name: "503 无 secret", status: http.StatusServiceUnavailable, want: "JWT_SECRET"},
		{name: "list_id 不符", status: http.StatusOK, mutate: func(b map[string]any) { b["list_id"] = "other" }, want: "list_id"},
		{name: "hash 字段不符", status: http.StatusOK, mutate: func(b map[string]any) {
			b["list_version_hash"] = strings.Repeat("0", 64)
		}, want: "list_version_hash"},
		{name: "内容与 hash 不符", status: http.StatusOK, mutate: func(b map[string]any) {
			b["entries"] = []BlacklistEntry{}
		}, want: "hash mismatch"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(blacklistWireHandler(t, tc.status, tc.mutate))
			defer srv.Close()
			got, err := newBlacklistHTTPReader(t, srv, tc.timeout).ResolveBlacklist(context.Background(), list.ListID, hash)
			require.Error(t, err, "任何失败都必须 fail-closed，不得返回名单")
			assert.Contains(t, err.Error(), tc.want)
			assert.Empty(t, got.Entries)
			assert.Empty(t, got.ListID)
		})
	}
}

func TestHTTPBlacklistReader_TimeoutAndMalformed(t *testing.T) {
	t.Parallel()
	_, hash := governanceTestList(t)

	t.Run("超时", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
		}))
		defer srv.Close()
		_, err := newBlacklistHTTPReader(t, srv, 30*time.Millisecond).
			ResolveBlacklist(context.Background(), "gov-w2-wired", hash)
		require.Error(t, err)
	})

	t.Run("畸形 JSON", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"list_id":`))
		}))
		defer srv.Close()
		_, err := newBlacklistHTTPReader(t, srv, 0).
			ResolveBlacklist(context.Background(), "gov-w2-wired", hash)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "decode response")
	})
}

func TestHTTPBlacklistReader_RejectsMissingIdentity(t *testing.T) {
	t.Parallel()
	reader, err := NewHTTPBlacklistReader("http://127.0.0.1:1", "", time.Second)
	require.NoError(t, err)
	_, err = reader.ResolveBlacklist(context.Background(), "  ", strings.Repeat("a", 64))
	require.Error(t, err, "缺 list_id 必须在发请求前就拒（hash 不含 list_id）")
	_, err = reader.ResolveBlacklist(context.Background(), "gov", "  ")
	require.Error(t, err)

	if _, err := NewHTTPBlacklistReader("ftp://risk", "", 0); err == nil {
		t.Fatal("非 http(s) 基址必须构造失败")
	}
	if _, err := NewHTTPBlacklistReader("http://", "", 0); err == nil {
		t.Fatal("无 host 的基址必须构造失败")
	}
}

// TestHTTPBlacklistReader_FeedsOrderGate 钉「同一个来源真的通电」：
// HTTP 读取器 → GovernanceSource → NewStandardRiskEngine；名单内买单拒、卖出放行。
func TestHTTPBlacklistReader_FeedsOrderGate(t *testing.T) {
	t.Parallel()
	list, hash := governanceTestList(t)
	srv := httptest.NewServer(blacklistWireHandler(t, http.StatusOK, nil))
	defer srv.Close()

	policy, err := PolicyFromSnapshot(snapshotWithBlacklist(t, governanceParamsJSON(t, list, hash)))
	require.NoError(t, err)

	src := ResolveGovernanceSource(newBlacklistHTTPReader(t, srv, 0), "httptest risk")
	require.True(t, src.Available())
	require.Equal(t, "httptest risk", src.Origin)

	engine, err := NewStandardRiskEngine(policy,
		&fakePortfolio{view: AccountView{Equity: 1_000_000}}, nil, src.RiskGateOptions()...)
	require.NoError(t, err, "名单内容取得到时闸门必须能装配")

	listed := buyIntent("600000.SH", 100, 10)
	listed.Ts = time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	verdict, err := engine.CheckOrder(context.Background(), listed)
	require.NoError(t, err)
	require.False(t, verdict.Allowed, "命中名单的买单必须被拒")
	assert.Equal(t, string(GateOrderBlacklist), verdict.Gate)

	sell := listed
	sell.Side = cdom.DirectionClose
	verdict, err = engine.CheckOrder(context.Background(), sell)
	require.NoError(t, err)
	assert.True(t, verdict.Allowed, "卖出不得被名单挡住")
}
