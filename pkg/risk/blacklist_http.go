package risk

// blacklist_http.go —— 名单内容读取面的 HTTP 客户端（`BlacklistReader` 的生产实现）。
//
// 对端：`tellurion-risk` 的 `POST /api/risk/blacklist/resolve`（2026-12-16 起，
// **service-only**，`Roles=["service"]`）。请求 `{list_id, list_version_hash}`，
// 响应 `{list_id, list_version_hash, entry_count, entries, resolved_at}`。
//
// 三条纪律：
//  1. **请求带 list_id**：`Hash()` 不含 list_id，只凭 hash 判不了「哪份名单」，
//     也对端无法拒掉「拿 A 名单的 hash 读 B 名单」。
//  2. **响应必须复核**：`list_id` / `list_version_hash` 与请求逐字相等，且用返回的
//     条目重新派生 `Hash()` 再比一次 —— 对端的自述不能替代本地的内容寻址校验。
//  3. **任何失败都 fail-closed**：非 200 / 超时 / 解析失败 / 字段不符 / hash 不符
//     一律返回 error，**绝不**返回空名单冒充「没有黑名单」（ADR-046 D4）。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// BlacklistResolvePath 是 tellurion-risk 的名单内容读取端点（service-only）。
	BlacklistResolvePath = "/api/risk/blacklist/resolve"

	defaultBlacklistResolveTimeout = 10 * time.Second
	// blacklistResolveMaxBody 是响应体上限：治理名单是低频小数据，8 MiB 足够
	// 容纳数千条目，同时避免把对端的异常响应整个读进内存。
	blacklistResolveMaxBody = 8 << 20
)

// HTTPBlacklistReader 是 `BlacklistReader` 的 HTTP 实现。
type HTTPBlacklistReader struct {
	endpoint string
	token    string
	client   *http.Client
}

// NewHTTPBlacklistReader 构造读取器。baseURL 只允许 http(s) 且必须有 host；
// timeout <= 0 取 10s。token 为空时不发 `Authorization`（回环 + 无 secret 的
// 本地开发仍免密；risk 第 2 态下写口径 503，本端点同样 fail-closed）。
func NewHTTPBlacklistReader(baseURL, token string, timeout time.Duration) (*HTTPBlacklistReader, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("risk blacklist: invalid base URL %q (want http(s)://host[:port])", baseURL)
	}
	if timeout <= 0 {
		timeout = defaultBlacklistResolveTimeout
	}
	return &HTTPBlacklistReader{
		endpoint: base + BlacklistResolvePath,
		token:    strings.TrimSpace(token),
		client:   &http.Client{Timeout: timeout},
	}, nil
}

// Endpoint 返回完整的读取端点（启动日志 / 就绪态用）。
func (r *HTTPBlacklistReader) Endpoint() string {
	if r == nil {
		return ""
	}
	return r.endpoint
}

type blacklistResolveRequest struct {
	ListID          string `json:"list_id"`
	ListVersionHash string `json:"list_version_hash"`
}

// blacklistResolveResponse 与 risk 仓 `resolveBlacklistBody` 逐字段对应。
// 解码**不**拒绝未知字段：对端加可选字段属 MINOR，消费方必须能继续工作。
type blacklistResolveResponse struct {
	ListID          string           `json:"list_id"`
	ListVersionHash string           `json:"list_version_hash"`
	EntryCount      int              `json:"entry_count"`
	Entries         []BlacklistEntry `json:"entries"`
	ResolvedAt      time.Time        `json:"resolved_at"`
}

type blacklistResolveError struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// ResolveBlacklist 实现 `BlacklistReader`。
func (r *HTTPBlacklistReader) ResolveBlacklist(ctx context.Context, listID, listVersionHash string) (BlacklistList, error) {
	listID = strings.TrimSpace(listID)
	listVersionHash = strings.TrimSpace(listVersionHash)
	if listID == "" {
		return BlacklistList{}, errors.New("risk blacklist: list_id is required（hash 不含 list_id，必须指名名单）")
	}
	if listVersionHash == "" {
		return BlacklistList{}, errors.New("risk blacklist: list_version_hash is required")
	}
	if r == nil || r.client == nil {
		return BlacklistList{}, errors.New("risk blacklist: reader is not configured — fail-closed")
	}

	payload, err := json.Marshal(blacklistResolveRequest{ListID: listID, ListVersionHash: listVersionHash})
	if err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(payload))
	if err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if r.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+r.token)
	}

	resp, err := r.client.Do(httpReq)
	if err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: POST %s: %w", r.endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, blacklistResolveMaxBody))
	if err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return BlacklistList{}, blacklistResolveStatusError(r.endpoint, resp.StatusCode, body)
	}

	var out blacklistResolveResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: decode response: %w", err)
	}
	if out.ListID != listID {
		return BlacklistList{}, fmt.Errorf("risk blacklist: response list_id %q != requested %q — fail-closed",
			out.ListID, listID)
	}
	if out.ListVersionHash != listVersionHash {
		return BlacklistList{}, fmt.Errorf("risk blacklist: response list_version_hash %q != requested %q — fail-closed",
			out.ListVersionHash, listVersionHash)
	}
	entries := out.Entries
	if entries == nil {
		entries = []BlacklistEntry{}
	}
	list := BlacklistList{ListID: out.ListID, Entries: entries}
	derived, err := list.Hash()
	if err != nil {
		return BlacklistList{}, fmt.Errorf("risk blacklist: response content for list %q is invalid: %w", listID, err)
	}
	if derived != listVersionHash {
		return BlacklistList{}, fmt.Errorf("risk blacklist: list %s content hash mismatch (requested %s, derived %s) — fail-closed",
			listID, listVersionHash, derived)
	}
	return list, nil
}

// blacklistResolveStatusError 把非 200 折成错误；401 / 403 / 503 必须点名「怎么修」，
// 否则装配期只会看到一次没有出路的启动失败。
func blacklistResolveStatusError(endpoint string, status int, body []byte) error {
	err := fmt.Errorf("risk blacklist: POST %s: status %d: %s", endpoint, status, blacklistErrorDetail(body))
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w — 名单读取端点只对 risk 的 service 角色开放："+
			"risk_service.resolve_token 必须是一张 role=service 的 access token"+
			"（trader / admin / viewer 都会被 403 拒）", err)
	case http.StatusServiceUnavailable:
		return fmt.Errorf("%w — tellurion-risk 未启用鉴权（第 2 态写口径 503）："+
			"配 JWT_SECRET 并注入 service token，或让 risk 显式声明 AUTH_INSECURE_EXPOSURE=loopback-published", err)
	}
	return err
}

// blacklistErrorDetail 把 risk 的错误体折成「code: message」，没有 code 就回原文。
func blacklistErrorDetail(body []byte) string {
	var e blacklistResolveError
	if err := json.Unmarshal(body, &e); err == nil && e.Code != "" {
		return strings.TrimSpace(e.Code + ": " + e.Error)
	}
	text := strings.TrimSpace(string(body))
	if text == "" {
		return "(empty body)"
	}
	return text
}
