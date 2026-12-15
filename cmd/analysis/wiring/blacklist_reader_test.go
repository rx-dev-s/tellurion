package wiring

// blacklist_reader_test.go —— 名单内容来源的配置装配判据
// （CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE / E-V31-2 + E-V31-3）。
//
// 本文件只回答「配置怎么变成来源」：
//   - 未启用 / 缺 URL / URL 非法 ⇒ 不可用 + 可操作 Gap（不伪造来源）；
//   - 启用且 URL 合法 ⇒ 可用 + Origin 指向 risk 的名单读取端点。
//
// 「读到之后怎么裁决」在 pkg/risk 与 pkg/backtest 各自的判据里。

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestResolveGovernanceSourceFromConfig(t *testing.T) {
	t.Run("未启用 ⇒ 不可用，不伪造来源", func(t *testing.T) {
		v := viper.New()
		src := ResolveGovernanceSourceFromConfig(v)
		if src.Available() {
			t.Fatal("resolve_enabled 缺省 false 时不得返回可用来源")
		}
		if !strings.Contains(src.Gap, "resolve_enabled") {
			t.Fatalf("Gap 必须点名缺哪个键，got %q", src.Gap)
		}
	})

	t.Run("启用但缺 URL ⇒ 不可用且点名 resolve_url", func(t *testing.T) {
		v := viper.New()
		v.Set("risk_service.resolve_enabled", true)
		src := ResolveGovernanceSourceFromConfig(v)
		if src.Available() {
			t.Fatal("缺 resolve_url 时不得返回可用来源")
		}
		if !strings.Contains(src.Gap, "resolve_url") {
			t.Fatalf("Gap 必须点名 resolve_url，got %q", src.Gap)
		}
	})

	t.Run("URL 非法 ⇒ 不可用", func(t *testing.T) {
		v := viper.New()
		v.Set("risk_service.resolve_enabled", true)
		v.Set("risk_service.resolve_url", "ftp://risk.example:8089")
		if src := ResolveGovernanceSourceFromConfig(v); src.Available() {
			t.Fatal("非 http(s) 基址不得被装配成可用来源")
		}
	})

	t.Run("启用且 URL 合法 ⇒ 可用，Origin 指向读取端点", func(t *testing.T) {
		v := viper.New()
		v.Set("risk_service.resolve_enabled", true)
		v.Set("risk_service.resolve_url", "http://risk.example:8089/")
		v.Set("risk_service.resolve_token", "svc-token")
		src := ResolveGovernanceSourceFromConfig(v)
		if !src.Available() {
			t.Fatalf("合法配置必须可用，Gap=%q", src.Gap)
		}
		want := "tellurion-risk http://risk.example:8089/api/risk/blacklist/resolve"
		if src.Origin != want {
			t.Fatalf("Origin = %q, want %q", src.Origin, want)
		}
		if opts := src.RiskGateOptions(); len(opts) != 1 {
			t.Fatalf("可用来源必须注入唯一 reader 装配项，got %d", len(opts))
		}
	})

	t.Run("nil viper 不 panic", func(t *testing.T) {
		if src := ResolveGovernanceSourceFromConfig(nil); src.Available() {
			t.Fatal("nil 配置不得返回可用来源")
		}
	})
}
