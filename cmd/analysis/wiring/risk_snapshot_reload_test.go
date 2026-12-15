package wiring

// CORE-RISK-SNAPSHOT-RELOAD（方案 B）的行为腿：轮询 risk 的 `resolve latest`，
// 内容寻址地换出订单裁决限额。四条判据缺一不可：
//  1. 新快照**真的生效**（不是「读到了但没用」）—— 同一笔单换前放行、换后被拒；
//  2. 失败一律**保留旧快照**（500 / 畸形体 / hash 不符 / 没有 snapshot），
//     不清空、不退回出厂默认值；
//  3. hash 未变时**什么都不做**（内容寻址的意义）；
//  4. 读侧（CheckOrder / Policy）与换出并发时无数据竞争（`-race` 腿）。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	contractsrisk "github.com/ruoxizhnya/tellurion-contracts/risk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"

	"tellurion/pkg/domain"
	"tellurion/pkg/risk"
)

// ─── 夹具：快照 / 桩服务 / 真实裁决闸门 ───────────────────────────────

// reloadSizingParams 生成一份只有 max_position_weight 不同的仓位规则参数。
func reloadSizingParams(maxWeight float64) string {
	return fmt.Sprintf(`{"target_volatility":0.18,"max_position_weight":%v,`+
		`"min_position_weight":0.01,"lookback_days":25,"annualization_factor":16.0}`, maxWeight)
}

// reloadSnapshot 生成自洽（hash 由内容派生）的快照 JSON。
func reloadSnapshot(t *testing.T, maxWeight float64) (string, []byte) {
	t.Helper()
	snap := contractsrisk.Snapshot{
		Rules: []contractsrisk.SnapshotRule{
			policyRule("p-sizing", contractsrisk.RuleTypePositionSizing, reloadSizingParams(maxWeight)),
			policyRule("p-stop", contractsrisk.RuleTypeStopLoss, policyStopParams),
			policyRule("p-take", contractsrisk.RuleTypeTakeProfit, policyTakeParams),
			policyRule("p-regime", contractsrisk.RuleTypeRegime, policyRegimeParams),
		},
		CreatedAt: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC),
	}
	hash, err := snap.Hash()
	require.NoError(t, err)
	snap.RiskRulesHash = hash
	raw, err := json.Marshal(snap)
	require.NoError(t, err)
	return hash, raw
}

// resolveStub 是 risk `POST /api/risk/resolve` 的可切换替身。
//
// 两种形态：`set` 组装正常的 200 响应；`setRaw` 原样写（用于 500 / 畸形体 /
// hash 不符这些失败腿 —— 让被测代码看到的就是「服务端真的这么回」）。
type resolveStub struct {
	mu       sync.RWMutex
	status   int
	hash     string
	snapshot []byte
	raw      []byte
	calls    atomic.Int64
}

func (s *resolveStub) set(hash string, snapshot []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = http.StatusOK
	s.hash, s.snapshot, s.raw = hash, snapshot, nil
}

func (s *resolveStub) setRaw(status int, payload []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.raw = status, payload
}

func (s *resolveStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.calls.Add(1)
	s.mu.RLock()
	status, hash, snapshot, raw := s.status, s.hash, s.snapshot, s.raw
	s.mu.RUnlock()

	if raw != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(raw)
		return
	}
	body, err := json.Marshal(riskResolveResponse{RiskRulesHash: hash, Snapshot: snapshot})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// reloadPortfolio 是 CheckOrder 的账户事实替身：权益 100 万、参考价 10 元。
type reloadPortfolio struct{}

func (reloadPortfolio) AccountView(context.Context) (risk.AccountView, error) {
	return risk.AccountView{Equity: 1_000_000, PositionValue: map[string]float64{}}, nil
}

func (reloadPortfolio) ReferencePrice(context.Context, string) (float64, error) { return 10, nil }

// reloadOrder 是「50 万元名义 / 100 万权益 = 5% 权重」的一笔买单：
// 8% 上限放行、2% 上限拒绝，用它证明换出的限额**真的进了裁决**。
func reloadOrder() risk.OrderIntent {
	return risk.OrderIntent{
		OrderID:    "ord-reload",
		RunID:      "run-reload",
		DecisionID: "6f1b0c2d3e4f5a6b7c8d9e0f1a2b3c4d",
		Symbol:     "000001.SZ",
		Side:       cdom.DirectionLong,
		OrderType:  domain.OrderTypeLimit,
		Qty:        5_000,
		Price:      10,
		Ts:         time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC),
	}
}

func newReloadGate(t *testing.T) *risk.StandardRiskEngine {
	t.Helper()
	gate, err := risk.NewStandardRiskEngine(risk.BuiltinPolicy(), reloadPortfolio{}, nil)
	require.NoError(t, err)
	return gate
}

// newTestReloader 用真实 HTTP provider 装配轮询器（间隔只用于 New 校验，
// 用例直接调 ReloadOnce，不等 tick）。
func newTestReloader(t *testing.T, url string, gate RiskPolicyGate) *RiskSnapshotReloader {
	t.Helper()
	v := policyViper(true, url)
	v.Set("risk_service.snapshot_reload_interval", "30s")
	r, err := NewRiskSnapshotReloader(v, gate, zerolog.Nop())
	require.NoError(t, err)
	require.NotNil(t, r)
	return r
}

// ─── 判据 1：新快照真的生效 ─────────────────────────────────────────

func TestRiskSnapshotReloader_AppliesNewSnapshotToCheckOrder(t *testing.T) {
	hashA, snapA := reloadSnapshot(t, 0.08)
	hashB, snapB := reloadSnapshot(t, 0.02)
	require.NotEqual(t, hashA, hashB, "两份快照的 max_position_weight 不同 ⇒ hash 必须不同")

	stub := &resolveStub{}
	stub.set(hashA, snapA)
	srv := httptest.NewServer(stub)
	defer srv.Close()

	gate := newReloadGate(t)
	reloader := newTestReloader(t, srv.URL, gate)

	// A：8% 上限 ⇒ 5% 权重的订单放行。
	changed, err := reloader.ReloadOnce(context.Background())
	require.NoError(t, err)
	require.True(t, changed, "启动期是 builtin_default（空 hash），第一次轮询必须换出")
	assert.Equal(t, hashA, gate.Policy().RiskRulesHash)
	verdict, err := gate.CheckOrder(context.Background(), reloadOrder())
	require.NoError(t, err)
	assert.True(t, verdict.Allowed, "8%% 上限下 5%% 权重的订单必须放行：%s", verdict.Reason)

	// B：2% 上限 ⇒ 同一笔订单被权重门拒绝（证明新限额进了热路径）。
	stub.set(hashB, snapB)
	changed, err = reloader.ReloadOnce(context.Background())
	require.NoError(t, err)
	require.True(t, changed, "内容变化必须换出")
	assert.Equal(t, hashB, gate.Policy().RiskRulesHash)
	verdict, err = gate.CheckOrder(context.Background(), reloadOrder())
	require.NoError(t, err)
	assert.False(t, verdict.Allowed, "2%% 上限下同一笔订单必须被拒")
	assert.Equal(t, string(risk.GateOrderPositionWeight), verdict.Gate)
	assert.Contains(t, verdict.Reason, "position_weight")

	attempts, swaps, failures := reloader.Stats()
	assert.Equal(t, uint64(2), attempts)
	assert.Equal(t, uint64(2), swaps)
	assert.Equal(t, uint64(0), failures)
}

// ─── 判据 2：失败保留旧快照（不清空、不退回默认）────────────────────

func TestRiskSnapshotReloader_KeepsOldPolicyOnFailure(t *testing.T) {
	hashA, snapA := reloadSnapshot(t, 0.08)
	hashB, snapB := reloadSnapshot(t, 0.02)

	tests := []struct {
		name string
		// prepare 把桩服务切成「坏形态」。
		prepare func(s *resolveStub)
		wantMsg string
	}{
		{
			name: "5xx",
			prepare: func(s *resolveStub) {
				s.setRaw(http.StatusInternalServerError, []byte(`{"code":"internal","error":"boom"}`))
			},
			wantMsg: "500",
		},
		{
			name:    "非 JSON 体",
			prepare: func(s *resolveStub) { s.setRaw(http.StatusOK, []byte("not-json")) },
			wantMsg: "decode response",
		},
		{
			name: "hash 与快照内容不符",
			prepare: func(s *resolveStub) {
				payload, _ := json.Marshal(riskResolveResponse{RiskRulesHash: strings.Repeat("f", 64), Snapshot: snapB})
				s.setRaw(http.StatusOK, payload)
			},
			wantMsg: "!=",
		},
		{
			name:    "响应只有 hash 没有 snapshot",
			prepare: func(s *resolveStub) { s.setRaw(http.StatusOK, []byte(`{"risk_rules_hash":"`+hashB+`"}`)) },
			wantMsg: "no snapshot",
		},
		{
			name: "快照自洽校验失败（内容被改过）",
			prepare: func(s *resolveStub) {
				tampered := strings.Replace(string(snapB), `"max_position_weight":0.02`, `"max_position_weight":0.5`, 1)
				require.NotEqual(t, string(snapB), tampered, "篡改点必须真的改到了内容")
				payload, _ := json.Marshal(riskResolveResponse{RiskRulesHash: hashB, Snapshot: json.RawMessage(tampered)})
				s.setRaw(http.StatusOK, payload)
			},
			wantMsg: "risk policy",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stub := &resolveStub{}
			stub.set(hashA, snapA)
			srv := httptest.NewServer(stub)
			defer srv.Close()

			gate := newReloadGate(t)
			reloader := newTestReloader(t, srv.URL, gate)
			_, err := reloader.ReloadOnce(context.Background())
			require.NoError(t, err)
			require.Equal(t, hashA, gate.Policy().RiskRulesHash)
			// 记下失败前的成功换出次数：失败腿**不得**再增加它。
			_, swapsBefore, _ := reloader.Stats()

			tc.prepare(stub)
			changed, err := reloader.ReloadOnce(context.Background())
			require.Error(t, err, "失败必须响亮")
			assert.False(t, changed)
			assert.Contains(t, err.Error(), tc.wantMsg)

			// 旧快照原样在位：hash 不变、限额不变（8% 仍放行 5% 权重的单）。
			assert.Equal(t, hashA, gate.Policy().RiskRulesHash, "失败不得清空 / 替换冻结中的快照")
			assert.InDelta(t, 0.08, gate.Policy().Config.MaxPositionWeight, 1e-12)
			verdict, verr := gate.CheckOrder(context.Background(), reloadOrder())
			require.NoError(t, verr)
			assert.True(t, verdict.Allowed, "旧限额必须继续生效：%s", verdict.Reason)

			_, swaps, failures := reloader.Stats()
			assert.Equal(t, swapsBefore, swaps, "失败不得计为一次成功换出")
			assert.GreaterOrEqual(t, failures, uint64(1))
		})
	}
}

// ─── 判据 3：hash 未变即 no-op ──────────────────────────────────────

func TestRiskSnapshotReloader_UnchangedHashIsNoop(t *testing.T) {
	hashA, snapA := reloadSnapshot(t, 0.08)
	stub := &resolveStub{}
	stub.set(hashA, snapA)
	srv := httptest.NewServer(stub)
	defer srv.Close()

	gate := newReloadGate(t)
	reloader := newTestReloader(t, srv.URL, gate)

	changed, err := reloader.ReloadOnce(context.Background())
	require.NoError(t, err)
	require.True(t, changed)

	changed, err = reloader.ReloadOnce(context.Background())
	require.NoError(t, err)
	assert.False(t, changed, "内容寻址：active 集没变 ⇒ 同一个 hash ⇒ 不换出")

	_, swaps, _ := reloader.Stats()
	assert.Equal(t, uint64(1), swaps)
	assert.Equal(t, int64(2), stub.calls.Load(), "两次轮询都真的问过 risk（不是缓存）")
}

// ─── 判据 4：并发读写（-race 腿）─────────────────────────────────────

func TestRiskSnapshotReloader_ConcurrentReadAndReload(t *testing.T) {
	hashA, snapA := reloadSnapshot(t, 0.08)
	hashB, snapB := reloadSnapshot(t, 0.02)
	stub := &resolveStub{}
	stub.set(hashA, snapA)
	srv := httptest.NewServer(stub)
	defer srv.Close()

	gate := newReloadGate(t)
	reloader := newTestReloader(t, srv.URL, gate)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				// 读侧只做只读访问：Policy 与 CheckOrder 都在热路径上。
				_ = gate.Policy()
				_, _ = gate.CheckOrder(ctx, reloadOrder())
			}
		}()
	}

	for i := 0; i < 20; i++ {
		if i%2 == 0 {
			stub.set(hashB, snapB)
		} else {
			stub.set(hashA, snapA)
		}
		_, err := reloader.ReloadOnce(ctx)
		require.NoError(t, err)
	}
	cancel()
	wg.Wait()

	// 收敛到最后一个快照（A）：这笔单必须重新被放行。
	assert.Equal(t, hashA, gate.Policy().RiskRulesHash)
	verdict, err := gate.CheckOrder(context.Background(), reloadOrder())
	require.NoError(t, err)
	assert.True(t, verdict.Allowed)
}

// ─── 配置门：默认关闭 / 配置错误拒起 ────────────────────────────────

func TestNewRiskSnapshotReloader_ConfigGating(t *testing.T) {
	gate := newReloadGate(t)

	t.Run("默认 0 = 关闭", func(t *testing.T) {
		v := policyViper(true, "http://127.0.0.1:8089")
		r, err := NewRiskSnapshotReloader(v, gate, zerolog.Nop())
		require.NoError(t, err)
		assert.Nil(t, r, "缺省不得开启轮询（行为必须与接线前一致）")
	})

	t.Run("未接 risk 时关闭", func(t *testing.T) {
		v := policyViper(false, "http://127.0.0.1:8089")
		v.Set("risk_service.snapshot_reload_interval", "30s")
		r, err := NewRiskSnapshotReloader(v, gate, zerolog.Nop())
		require.NoError(t, err)
		assert.Nil(t, r, "resolve_enabled=false ⇒ 没有取数口，不得假装在轮询")
	})

	t.Run("间隔过小拒起", func(t *testing.T) {
		v := policyViper(true, "http://127.0.0.1:8089")
		v.Set("risk_service.snapshot_reload_interval", "500ms")
		_, err := NewRiskSnapshotReloader(v, gate, zerolog.Nop())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "snapshot_reload_interval")
	})

	t.Run("开启但缺 resolve_url 拒起", func(t *testing.T) {
		v := policyViper(true, "")
		v.Set("risk_service.snapshot_reload_interval", "30s")
		_, err := NewRiskSnapshotReloader(v, gate, zerolog.Nop())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "resolve_url")
	})

	t.Run("开了但没有闸门 ⇒ 关闭并告警", func(t *testing.T) {
		var buf strings.Builder
		v := policyViper(true, "http://127.0.0.1:8089")
		v.Set("risk_service.snapshot_reload_interval", "30s")
		r, err := NewRiskSnapshotReloader(v, nil, zerolog.New(&buf))
		require.NoError(t, err)
		assert.Nil(t, r)
		assert.Contains(t, buf.String(), "hot reload stays OFF")
	})
}

// ─── 生命周期：ctx 取消即退出（关停路径可达）─────────────────────────

func TestRiskSnapshotReloader_StartStopsOnCancel(t *testing.T) {
	hashA, snapA := reloadSnapshot(t, 0.08)
	stub := &resolveStub{}
	stub.set(hashA, snapA)
	srv := httptest.NewServer(stub)
	defer srv.Close()

	gate := newReloadGate(t)
	reloader := newTestReloader(t, srv.URL, gate)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 进循环即应退出

	done := make(chan struct{})
	go func() {
		reloader.Start(ctx)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Start 未响应 ctx 取消（关停路径不可达）")
	}
	assert.Equal(t, int64(0), stub.calls.Load(), "取消后不得再发请求")
}
