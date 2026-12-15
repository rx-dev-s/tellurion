package wiring

// blacklist_reader.go —— 名单内容读取面的生产装配（CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE）。
//
// 与 `risk_rules.go` 共用同一组配置键（`risk_service.resolve_*`）：
//   - `resolve_enabled`：false ⇒ 本部署未接入 risk，来源不可用（Gap 写明）；
//   - `resolve_url`：risk 服务基址（必填）；
//   - `resolve_token`：**必须是 role=service 的 access token** —— 名单读取端点
//     只对 service 开放（trader / admin / viewer 一律 403）；
//   - `resolve_timeout`：单次读取超时，缺省 10s。
//
// 装配失败（URL 不合法）⇒ 来源不可用 + 具体 Gap，而不是让进程起不来：名单是
// **可选族**（ADR-046 D1），未启用该族的部署不该因为没配名单而拒绝启动。
// 但一旦快照带 `governance_blacklist`，消费点会 fail-closed（闸门构造失败 /
// PIT 装配报错），不会退回「没有名单」。

import (
	"strings"
	"time"

	"github.com/spf13/viper"

	"tellurion/pkg/risk"
)

// ResolveGovernanceSourceFromConfig 把 `risk_service.resolve_*` 解析成治理名单来源。
//
// 返回值只在可用时带 Reader + Origin；不可用时 Gap 必须是**可操作**的原因
// （缺哪个键 / 为什么），不得退回一句 `not_configured`。
func ResolveGovernanceSourceFromConfig(v *viper.Viper) risk.GovernanceSource {
	if v == nil || !v.GetBool("risk_service.resolve_enabled") {
		return risk.ResolveGovernanceSource(nil, "")
	}
	base := strings.TrimSpace(v.GetString("risk_service.resolve_url"))
	if base == "" {
		return risk.GovernanceSource{
			Gap: risk.GovernanceBlacklistSourceGap +
				"：risk_service.resolve_enabled=true 但 risk_service.resolve_url 为空" +
				"（tellurion-risk 默认地址 http://localhost:8089）",
		}
	}
	timeout := v.GetDuration("risk_service.resolve_timeout")
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	reader, err := risk.NewHTTPBlacklistReader(base, v.GetString("risk_service.resolve_token"), timeout)
	if err != nil {
		return risk.GovernanceSource{
			Gap: risk.GovernanceBlacklistSourceGap + "：" + err.Error(),
		}
	}
	return risk.ResolveGovernanceSource(reader, "tellurion-risk "+reader.Endpoint())
}
