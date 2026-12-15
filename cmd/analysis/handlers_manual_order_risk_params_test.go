package main

// handlers_manual_order_risk_params_test.go —— 可编辑配置面的 HTTP 判据（ADR-055）。
//
// 判据分三组：
//   - 读面：四层来源（governance / runtime_override / config_seed / not_registered）
//     与治理面优先必须同屏，缺键写 nil 而不是 0；
//   - 写面：admin 双闸、非法值 400、未知键 400、门未接线 409、期望值过期 409；
//   - 生效：写入后热换出到 OrderChain；治理面已登记时运行时值保存但不生效。

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tellurion/pkg/auth"
	"tellurion/pkg/risk"
	"tellurion/pkg/storage"
)

// fakeRiskParamStore 是存储端口的进程内替身（行为与 PG 实现同口径：latest 一行、只增）。
type fakeRiskParamStore struct {
	rows      []storage.RiskParamChange
	applyErr  error
	nextID    int64
	lastActor string
}

func (f *fakeRiskParamStore) LatestRiskParamChanges(context.Context) (map[string]storage.RiskParamChange, error) {
	out := map[string]storage.RiskParamChange{}
	for _, row := range f.rows {
		out[row.ParamKey] = row
	}
	return out, nil
}

func (f *fakeRiskParamStore) ListRiskParamChanges(_ context.Context, limit int) ([]storage.RiskParamChange, error) {
	if limit > len(f.rows) {
		limit = len(f.rows)
	}
	out := make([]storage.RiskParamChange, 0, limit)
	for i := len(f.rows) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, f.rows[i])
	}
	return out, nil
}

func (f *fakeRiskParamStore) ApplyRiskParamChanges(_ context.Context, writes []storage.RiskParamWrite) ([]storage.RiskParamChange, error) {
	if f.applyErr != nil {
		return nil, f.applyErr
	}
	latest, _ := f.LatestRiskParamChanges(context.Background())
	var written []storage.RiskParamChange
	for _, w := range writes {
		var old *float64
		if prev, ok := latest[w.ParamKey]; ok {
			value := prev.NewValue
			old = &value
		}
		if w.ExpectedValue != nil && (old == nil || *old != *w.ExpectedValue) {
			return nil, storage.ErrRiskParamStale
		}
		f.nextID++
		row := storage.RiskParamChange{
			ID: f.nextID, ParamKey: w.ParamKey, OldValue: old, NewValue: w.NewValue,
			Source: w.Source, Actor: w.Actor, Reason: w.Reason, RequestID: w.RequestID,
			CreatedAt: time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
		}
		f.rows = append(f.rows, row)
		latest[w.ParamKey] = row
		f.lastActor = w.Actor
		written = append(written, row)
	}
	return written, nil
}

// fakeTurnoverLedger 是换手账读面的最小替身（按入参回读，等价于「当日未开账 ⇒ 按入参开账」）。
type fakeTurnoverLedger struct{}

func (fakeTurnoverLedger) EnsureDay(_ context.Context, req risk.TurnoverDayRequest) (risk.TurnoverDayReading, error) {
	return risk.TurnoverDayReading{
		Day: req.TradeDate, Equity: req.Equity, DailyFraction: req.DailyFraction,
	}, nil
}

// riskParamsChain 装配一条手工单链；withTurnover=false 时换手门不接线（用于 409 判据）。
func riskParamsChain(t *testing.T, withTurnover bool) *risk.OrderChain {
	t.Helper()
	gates := []risk.Gate{risk.GateLiquidity}
	if withTurnover {
		gates = append(gates, risk.GateTurnover)
	}
	preset, err := risk.ManualOrderPresetWith(gates...)
	require.NoError(t, err)
	cfg := risk.OrderChainConfig{
		Bounds: risk.Bounds{
			MaxPositionWeight: 0.1, MaxLeverage: 1, ParticipationCap: 0.1,
			BoundsVersion: "pb-risk-params-test",
		},
		Presets: []risk.GatePreset{preset},
	}
	if withTurnover {
		cfg.TurnoverDailyFraction = 0.2
		cfg.TurnoverAccountID = "acct-risk-params-test"
		cfg.TurnoverLedger = fakeTurnoverLedger{}
	}
	chain, err := risk.NewOrderChain(cfg)
	require.NoError(t, err)
	return chain
}

func riskParamsRouter(h *manualOrderRiskParamsHandler, svc *auth.Service) *gin.Engine {
	r := gin.New()
	if svc != nil {
		r.Use(svc.Middleware())
	}
	h.RegisterRoutes(r)
	return r
}

func doRiskParamsRequest(t *testing.T, r *gin.Engine, method, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, manualOrderRiskParamsPath, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeSnapshot(t *testing.T, w *httptest.ResponseRecorder) manualOrderRiskParamsSnapshot {
	t.Helper()
	var snapshot manualOrderRiskParamsSnapshot
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &snapshot), w.Body.String())
	return snapshot
}

func snapshotParam(t *testing.T, snapshot manualOrderRiskParamsSnapshot, key string) riskParamView {
	t.Helper()
	for _, view := range snapshot.Params {
		if view.Key == key {
			return view
		}
	}
	require.FailNow(t, "读面缺少参数", key)
	return riskParamView{}
}

func TestManualOrderRiskParamsAPI_GetSources(t *testing.T) {
	t.Parallel()

	t.Run("无覆盖、无治理：两参数都来自配置种子", func(t *testing.T) {
		t.Parallel()
		store := &fakeRiskParamStore{}
		h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
			manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0, nil, zerolog.Nop())

		w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodGet, "", "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		snapshot := decodeSnapshot(t, w)

		fraction := snapshotParam(t, snapshot, storage.RiskParamKeyTurnoverDailyFraction)
		assert.Equal(t, "config_seed", fraction.EffectiveSource)
		require.NotNil(t, fraction.EffectiveValue)
		assert.InDelta(t, 0.2, *fraction.EffectiveValue, 1e-12)
		assert.Nil(t, fraction.StoredValue, "没有运行时覆盖时 stored_value 必须是 null，而不是 0")
		assert.True(t, fraction.Applicable)

		cap := snapshotParam(t, snapshot, storage.RiskParamKeyLiquidityParticipationCap)
		assert.Equal(t, "config_seed", cap.EffectiveSource)
		assert.Nil(t, cap.GovernanceValue)

		assert.Contains(t, fraction.EffectiveHint, "下一交易日",
			"换手比例必须写明「已开账则下一交易日生效」")
		assert.Contains(t, cap.EffectiveHint, "即时")
	})

	t.Run("治理面优先：有效值取治理值，覆盖值单独上屏", func(t *testing.T) {
		t.Parallel()
		store := &fakeRiskParamStore{rows: []storage.RiskParamChange{{
			ID: 1, ParamKey: storage.RiskParamKeyLiquidityParticipationCap,
			NewValue: 0.25, Source: "api", Actor: "admin:admin",
		}}}
		h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
			manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0.15, nil, zerolog.Nop())

		snapshot := decodeSnapshot(t, doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodGet, "", ""))
		cap := snapshotParam(t, snapshot, storage.RiskParamKeyLiquidityParticipationCap)

		assert.Equal(t, "governance", cap.EffectiveSource)
		require.NotNil(t, cap.EffectiveValue)
		assert.InDelta(t, 0.15, *cap.EffectiveValue, 1e-12, "生效值必须是治理面登记值")
		require.NotNil(t, cap.StoredValue)
		assert.InDelta(t, 0.25, *cap.StoredValue, 1e-12, "运行时覆盖必须单独上屏（已保存、当前不生效）")
		require.NotNil(t, cap.GovernanceValue)
		assert.InDelta(t, 0.15, *cap.GovernanceValue, 1e-12)
	})

	t.Run("未登记：值必须是 null，不得渲染成 0", func(t *testing.T) {
		t.Parallel()
		store := &fakeRiskParamStore{}
		// 没有参与率上限、也没有换手账本 ⇒ 两道门都不在适用集。
		preset, err := risk.ManualOrderPresetWith()
		require.NoError(t, err)
		chain, err := risk.NewOrderChain(risk.OrderChainConfig{
			Bounds: risk.Bounds{
				MaxPositionWeight: 0.1, MaxLeverage: 1, BoundsVersion: "pb-risk-params-test",
			},
			Presets: []risk.GatePreset{preset},
		})
		require.NoError(t, err)
		h := newManualOrderRiskParamsHandler(store, chain,
			manualOrderRiskParams{}, 0, nil, zerolog.Nop())

		snapshot := decodeSnapshot(t, doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodGet, "", ""))
		cap := snapshotParam(t, snapshot, storage.RiskParamKeyLiquidityParticipationCap)
		assert.Equal(t, "not_registered", cap.EffectiveSource)
		assert.Nil(t, cap.EffectiveValue)
		assert.False(t, cap.Applicable, "未接线/未登记的门必须明确报不适用")
		assert.NotEmpty(t, cap.ApplicableReason)
	})

	t.Run("存储未装配 ⇒ 503，不回落种子值", func(t *testing.T) {
		t.Parallel()
		h := newManualOrderRiskParamsHandler(nil, riskParamsChain(t, true),
			manualOrderRiskParams{DailyFraction: 0.2}, 0, nil, zerolog.Nop())

		w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodGet, "", "")
		assert.Equal(t, http.StatusServiceUnavailable, w.Code, w.Body.String())
		assert.Contains(t, w.Body.String(), "unwired")
	})
}

func TestManualOrderRiskParamsAPI_PutRequiresAdmin(t *testing.T) {
	t.Parallel()

	svc := auth.NewService(nil, auth.Config{JWTSecret: []byte("risk-params-admin")})
	require.True(t, svc.Enabled())
	store := &fakeRiskParamStore{}
	h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
		manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0, svc, zerolog.Nop())
	r := riskParamsRouter(h, svc)

	body := `{"changes":[{"key":"risk.liquidity.participation_cap","value":0.2}]}`

	t.Run("viewer 403", func(t *testing.T) {
		w := doRiskParamsRequest(t, r, http.MethodPut, body, tokenFor(t, svc, auth.RoleViewer))
		assert.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
		assert.Empty(t, store.rows)
	})

	t.Run("trader 403（风控上限属管理面）", func(t *testing.T) {
		w := doRiskParamsRequest(t, r, http.MethodPut, body, tokenFor(t, svc, auth.RoleTrader))
		assert.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
		assert.Empty(t, store.rows)
	})

	t.Run("无 token 401", func(t *testing.T) {
		w := doRiskParamsRequest(t, r, http.MethodPut, body, "")
		assert.Equal(t, http.StatusUnauthorized, w.Code, w.Body.String())
	})

	t.Run("admin 200 且写入成功", func(t *testing.T) {
		w := doRiskParamsRequest(t, r, http.MethodPut, body, tokenFor(t, svc, auth.RoleAdmin))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Len(t, store.rows, 1)
		assert.Equal(t, "admin:admin", store.lastActor)
	})
}

func TestManualOrderRiskParamsAPI_RejectsIllegalValue(t *testing.T) {
	t.Parallel()

	store := &fakeRiskParamStore{}
	h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
		manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0, nil, zerolog.Nop())
	r := riskParamsRouter(h, nil)

	for _, body := range []string{
		`{"changes":[{"key":"risk.turnover.daily_fraction","value":0}]}`,
		`{"changes":[{"key":"risk.turnover.daily_fraction","value":-0.3}]}`,
		`{"changes":[{"key":"risk.turnover.daily_fraction","value":1.0001}]}`,
		`{"changes":[{"key":"risk.turnover.daily_fraction"}]}`,
	} {
		w := doRiskParamsRequest(t, r, http.MethodPut, body, "")
		assert.Equal(t, http.StatusBadRequest, w.Code, "%s ⇒ %s", body, w.Body.String())
		assert.Contains(t, w.Body.String(), "invalid_value")
	}
	assert.Empty(t, store.rows, "非法值不得落库")
}

func TestManualOrderRiskParamsAPI_RejectsUnknownKey(t *testing.T) {
	t.Parallel()

	store := &fakeRiskParamStore{}
	h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
		manualOrderRiskParams{DailyFraction: 0.2}, 0, nil, zerolog.Nop())

	w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodPut,
		`{"changes":[{"key":"risk.unknown.key","value":0.2}]}`, "")
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "unknown_param")
	assert.Empty(t, store.rows)
}

func TestManualOrderRiskParamsAPI_RejectsInapplicableGate(t *testing.T) {
	t.Parallel()

	store := &fakeRiskParamStore{}
	// 链没有换手账本 ⇒ 换手门不接线 ⇒ 写它必须 409（不存死旋钮）。
	h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, false),
		manualOrderRiskParams{DailyFraction: 0.2}, 0, nil, zerolog.Nop())

	w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodPut,
		`{"changes":[{"key":"risk.turnover.daily_fraction","value":0.3}]}`, "")
	assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "gate_not_applicable")
	assert.Empty(t, store.rows, "门未接线时不得落库")
}

func TestManualOrderRiskParamsAPI_StaleExpectedValue(t *testing.T) {
	t.Parallel()

	store := &fakeRiskParamStore{rows: []storage.RiskParamChange{{
		ID: 1, ParamKey: storage.RiskParamKeyLiquidityParticipationCap,
		NewValue: 0.2, Source: "api", Actor: "admin:admin",
	}}}
	h := newManualOrderRiskParamsHandler(store, riskParamsChain(t, true),
		manualOrderRiskParams{ParticipationCap: 0.1}, 0, nil, zerolog.Nop())

	w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodPut,
		`{"changes":[{"key":"risk.liquidity.participation_cap","value":0.3,"expected_value":0.1}]}`, "")
	assert.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "stale_value")
	assert.Len(t, store.rows, 1, "并发写不得覆盖别人的行")
}

func TestManualOrderRiskParamsAPI_AuditAndHotSwap(t *testing.T) {
	t.Parallel()

	store := &fakeRiskParamStore{}
	chain := riskParamsChain(t, true)
	h := newManualOrderRiskParamsHandler(store, chain,
		manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0, nil, zerolog.Nop())
	r := riskParamsRouter(h, nil)

	req := httptest.NewRequest(http.MethodPut, manualOrderRiskParamsPath,
		bytes.NewReader([]byte(`{"changes":[{"key":"risk.liquidity.participation_cap","value":0.2}],"reason":"降低单笔冲击"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "req-risk-params-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	require.Len(t, store.rows, 1)
	row := store.rows[0]
	assert.Equal(t, "api", row.Source)
	assert.Equal(t, "降低单笔冲击", row.Reason)
	assert.Equal(t, "req-risk-params-1", row.RequestID)
	assert.Equal(t, "anonymous-open-access", row.Actor, "open-access 形态下不得编造用户名")
	assert.Nil(t, row.OldValue)

	// 热换出：链上的参与率必须已是新值（下一次裁决即用）。
	assert.InDelta(t, 0.2, chain.ManualOrderRiskParams().ParticipationCap, 1e-12)

	snapshot := decodeSnapshot(t, w)
	cap := snapshotParam(t, snapshot, storage.RiskParamKeyLiquidityParticipationCap)
	assert.Equal(t, "runtime_override", cap.EffectiveSource)
	require.NotNil(t, cap.EffectiveValue)
	assert.InDelta(t, 0.2, *cap.EffectiveValue, 1e-12)
	require.Len(t, snapshot.History, 1, "响应必须带审计历史")
	assert.Equal(t, "req-risk-params-1", snapshot.History[0].RequestID)

	// 治理面已登记时：写入照常保存，但链上生效值仍是治理值（ADR-055 D2）。
	governed := riskParamsChain(t, true)
	hGoverned := newManualOrderRiskParamsHandler(&fakeRiskParamStore{}, governed,
		manualOrderRiskParams{DailyFraction: 0.2, ParticipationCap: 0.1}, 0.15, nil, zerolog.Nop())
	w = doRiskParamsRequest(t, riskParamsRouter(hGoverned, nil), http.MethodPut,
		`{"changes":[{"key":"risk.liquidity.participation_cap","value":0.3}]}`, "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.InDelta(t, 0.15, governed.ManualOrderRiskParams().ParticipationCap, 1e-12,
		"治理面已登记时，运行期值不得越过治理值")
	snapshot = decodeSnapshot(t, w)
	cap = snapshotParam(t, snapshot, storage.RiskParamKeyLiquidityParticipationCap)
	assert.Equal(t, "governance", cap.EffectiveSource)
	assert.InDelta(t, 0.3, *cap.StoredValue, 1e-12)
}

func TestManualOrderRiskParamsAPI_PutUnwired503(t *testing.T) {
	t.Parallel()

	h := newManualOrderRiskParamsHandler(&fakeRiskParamStore{}, nil,
		manualOrderRiskParams{}, 0, nil, zerolog.Nop())

	w := doRiskParamsRequest(t, riskParamsRouter(h, nil), http.MethodPut,
		`{"changes":[{"key":"risk.turnover.daily_fraction","value":0.3}]}`, "")
	assert.Equal(t, http.StatusServiceUnavailable, w.Code, w.Body.String())
}
