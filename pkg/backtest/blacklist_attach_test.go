package backtest

// CORE-V2-W2-GOVERNANCE-OVERNIGHT-CORE 的**回测装配接缝**判据（E-V31-3）。
//
// `blacklist_pit_wiring_test.go` 钉的是「视图接上以后开仓真的被拦」；本文件钉的是
// 「装配函数在两种来源状态下分别做了什么」：
//   - 来源不可用 ⇒ 返回 wired=false、视图保持 nil（该门 not_evaluated），行为与
//     接线前逐位一致 —— 不填默认名单，也不把不可判当放行；
//   - 来源可用且内容一致 ⇒ 视图接上，生效窗口内开仓被拦、公告前不拦；
//   - 来源可用但内容 hash 对不上 ⇒ 装配报错且视图仍为 nil（不带着坏名单起跑）。
//
// 破坏验证（独立 worktree，见 reports/v2/E-V31-3/mutation.log 的装配腿）：
// 把 `AttachBlacklistPIT` 的 `source.Available()` 判断去掉改成直接建视图 ⇒
// 不可用腿红；把解析错误吞成 `nil, nil` ⇒ hash 不符腿红（run 会放行被篡改的名单）。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/risk"
)

// attachStubBlacklist 是按内容寻址的名单替身（不访问网络）。
type attachStubBlacklist struct {
	list risk.BlacklistList
	err  error
}

func (s attachStubBlacklist) ResolveBlacklist(context.Context, string, string) (risk.BlacklistList, error) {
	if s.err != nil {
		return risk.BlacklistList{}, s.err
	}
	return s.list, nil
}

// attachPolicy 造一份带 governance_blacklist 的快照参数视图。
func attachPolicy(t *testing.T, list risk.BlacklistList, hash string, asOf time.Time) risk.Policy {
	t.Helper()
	p := risk.BuiltinPolicy()
	p.Blacklist = &risk.BlacklistPolicy{
		ListID:          list.ListID,
		ListVersionHash: hash,
		AsOf:            asOf,
		SourcePolicy:    risk.BlacklistSourcePolicyFailClosed,
	}
	return p
}

// attachList 造一份只拦 600000.SH 的名单：公告与生效都在快照时点**之后**
// （快照先行、条目后来公告是合法数据 —— 用来同时验「公告前不可见」）。
func attachList(t *testing.T, asOf time.Time) (risk.BlacklistList, string) {
	t.Helper()
	list := risk.BlacklistList{ListID: "gov-pit-attach", Entries: []risk.BlacklistEntry{{
		Symbol:        "600000.SH",
		Reason:        "attach governance block",
		Source:        "csrc",
		AnnounceTime:  asOf.AddDate(0, 0, 2),
		EffectiveFrom: asOf.AddDate(0, 0, 3),
		ExpiresAt:     asOf.AddDate(0, 0, 30),
		Status:        risk.BlacklistStatusActive,
	}}}
	hash, err := list.Hash()
	require.NoError(t, err)
	return list, hash
}

func TestAttachBlacklistPIT(t *testing.T) {
	asOf := mustDate("2026-03-02")
	day := mustDate("2026-03-06") // 公告（03-04）+ 生效（03-05）之后
	logger := zerolog.Nop()

	t.Run("来源不可用 ⇒ 不接线（not_evaluated，不填默认名单）", func(t *testing.T) {
		list, hash := attachList(t, asOf)
		eng := &Engine{}
		wired, err := eng.AttachBlacklistPIT(context.Background(), risk.ResolveGovernanceSource(nil, ""),
			attachPolicy(t, list, hash, asOf))
		require.NoError(t, err, "来源不可用是**登记的缺口**，不是装配错误（快照带了该族也一样）")
		assert.False(t, wired, "来源不可用时必须如实返回未接线")
		assert.Nil(t, eng.BlacklistPIT(), "不得填默认名单，也不得建空视图")
		assert.True(t, eng.blacklistAdmitOpen("600000.SH", day, logger), "未接线时行为与接线前一致")
	})

	t.Run("快照未下发该族 ⇒ 不接线", func(t *testing.T) {
		list, _ := attachList(t, asOf)
		src := risk.GovernanceSource{Reader: attachStubBlacklist{list: list}, Origin: "stub"}
		eng := &Engine{}
		wired, err := eng.AttachBlacklistPIT(context.Background(), src, risk.BuiltinPolicy())
		require.NoError(t, err)
		assert.False(t, wired, "未启用黑名单族不是缺口，也不该装视图")
		assert.Nil(t, eng.BlacklistPIT())
	})

	t.Run("来源可用且内容一致 ⇒ 视图接上，生效窗口内拒绝开仓", func(t *testing.T) {
		list, hash := attachList(t, asOf)
		src := risk.GovernanceSource{Reader: attachStubBlacklist{list: list}, Origin: "stub"}
		eng := &Engine{}
		wired, err := eng.AttachBlacklistPIT(context.Background(), src, attachPolicy(t, list, hash, asOf))
		require.NoError(t, err)
		require.True(t, wired, "来源可用时必须真的接上")
		view := eng.BlacklistPIT()
		require.NotNil(t, view)
		assert.Equal(t, list.ListID, view.ListID())
		assert.Equal(t, asOf, view.AsOf())

		assert.False(t, eng.blacklistAdmitOpen("600000.SH", day, logger), "生效窗口内必须拒绝开仓")
		assert.True(t, eng.blacklistAdmitOpen("600001.SH", day, logger), "名单外标的不得被拦")
		// 公告未发生的时点：条目对决策不可见（禁止入库即生效）。
		assert.True(t, eng.blacklistAdmitOpen("600000.SH", asOf.AddDate(0, 0, 1), logger),
			"公告之前不予拦截（同一把 PIT 尺子）")
		// 决策时点早于名单 as_of：判不了 ⇒ 拒绝（哪怕标的不在名单里）。
		assert.False(t, eng.blacklistAdmitOpen("600001.SH", asOf.AddDate(0, 0, -3), logger),
			"事后名单不得回灌：决策早于 as_of 时不可判 ⇒ fail-closed")
	})

	t.Run("来源可用但内容 hash 不符 ⇒ 装配报错且不建视图", func(t *testing.T) {
		list, _ := attachList(t, asOf)
		// 快照里的 hash 与读取器返回的内容对不上（内容被换掉 / 名单版本漂移）。
		src := risk.GovernanceSource{Reader: attachStubBlacklist{list: list}, Origin: "stub"}
		const otherHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		eng := &Engine{}
		wired, err := eng.AttachBlacklistPIT(context.Background(), src, attachPolicy(t, list, otherHash, asOf))
		require.Error(t, err, "内容对不上必须让装配失败")
		assert.Contains(t, err.Error(), "hash mismatch")
		assert.False(t, wired)
		assert.Nil(t, eng.BlacklistPIT(), "失败时不得留下半接线的视图")
	})

	// HTTP 读取器（生产实现）也走同一条装配：这里用 httptest 冒充 risk 的
	// `POST /api/risk/blacklist/resolve`，证明「生产读取器 + 装配 + PIT 判定」
	// 是一条真的路径，而不是只有照接口写的替身能跑。
	t.Run("来源是 HTTP 读取器 ⇒ 装配成功；首日早于 as_of ⇒ 判不了即拒", func(t *testing.T) {
		list, hash := attachList(t, asOf)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != risk.BlacklistResolvePath {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"list_id":           list.ListID,
				"list_version_hash": hash,
				"entry_count":       len(list.Entries),
				"entries":           list.Entries,
				"resolved_at":       asOf.Format(time.RFC3339),
			})
		}))
		defer srv.Close()

		reader, err := risk.NewHTTPBlacklistReader(srv.URL, "", time.Second)
		require.NoError(t, err)
		src := risk.ResolveGovernanceSource(reader, "httptest risk")

		eng := &Engine{}
		wired, err := eng.AttachBlacklistPIT(context.Background(), src, attachPolicy(t, list, hash, asOf))
		require.NoError(t, err)
		require.True(t, wired)
		require.NotNil(t, eng.BlacklistPIT())
		assert.Equal(t, list.ListID, eng.BlacklistPIT().ListID())

		// 首个回放日早于名单 as_of：事后名单不得回灌 ⇒ 判不了即拒（fail-closed）。
		assert.False(t, eng.blacklistAdmitOpen("600001.SH", asOf.AddDate(0, 0, -3), logger),
			"决策早于 as_of 时（哪怕标的不在名单里）必须拒绝开仓")
	})
}
