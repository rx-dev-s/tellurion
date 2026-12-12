package auth

// F8（ODR-079）：core 签出的服务身份令牌，agent 侧（tellurion-kit 的
// TokenService / gin Middleware）必须能验过。
//
// 这就是 /api/review/pending 注入 Authorization 之后能拿到数字、而不是
// 「401 missing Authorization header ⇒ 恒 unavailable」的机械前提：两边用
// 同一份 JWT_SECRET，subject=service:analysis、role=service，kit 对非数字
// 服务 subject 免掉 int64 用户 id 检查（裁-17）。

import (
	"testing"
	"time"

	kitauth "github.com/ruoxizhnya/tellurion-kit/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueServiceToken_F8_ParsedByKitAgentSide(t *testing.T) {
	secret := []byte("f8-shared-secret")
	svc := NewService(nil, Config{JWTSecret: secret})

	tok, err := svc.IssueServiceToken("service:analysis", string(RoleService), time.Hour)
	require.NoError(t, err)
	require.NotEmpty(t, tok)

	// agent 侧用同一份 secret 构造 kit TokenService —— 与 cmd/ai 同构。
	agent := kitauth.NewTokenService(kitauth.Config{JWTSecret: secret})
	claims, err := agent.Parse(tok)
	require.NoError(t, err, "F8：agent 侧必须能验过 core 签的服务令牌")
	assert.Equal(t, "service:analysis", claims.Username)
	assert.Equal(t, kitauth.ServiceRole, claims.Role)
	assert.Equal(t, kitauth.KindAccess, claims.Kind)
}

func TestIssueServiceToken_F8_RequiresSecret(t *testing.T) {
	svc := NewService(nil, Config{}) // 无 secret = open access
	if _, err := svc.IssueServiceToken("service:analysis", string(RoleService), time.Hour); err == nil {
		t.Fatal("F8：无 secret 时不得签出令牌（不得伪造鉴权）")
	}
}
