package wiring

// K3 切片 D：reference run 的坐标与摘要计算（装配层）。
//
// 事件内核在 `k3_before` 阶段的产物是 reference（ADR-044 D6）：它们不进
// `run_provenance`（权威输入身份）也不进 `run.backtest_results`（权威结论面）。
// 但 `batch_event_diff` 的 `event_run_id` 需要一个**真实落库**的坐标，否则
// 「对拍过」只是一张内存截图。
//
// 2026-12-15 切 `k3_after` 后事件内核是唯一权威引擎：结论仍写
// `run.backtest_results`，身份仍只记本表（`authority_phase=k3_after`）。
// `quant.run_provenance` 只由日频 go 引擎写，而该引擎在 `k3_after` 下被
// `validateRunAuthority` 拒绝 ⇒ 事件内核 run 的 `run_provenance` 恒 0 行，
// `GET /api/backtest/{id}/provenance` 因驱动表无行返回 404 `job_not_found`
// （不是回测不存在）。本文件负责：
//
//   - 定义身份的规范化哈希（策略 + 参数 + 窗口 + 本金 + 票池 + 无风险利率）；
//   - 信号流的顺序无关哈希（同一组信号换调用顺序仍是同一份输入）；
//   - 调用方没给 run_id 时的确定性坐标（同输入 → 同坐标，重跑幂等）；
//   - 指标摘要（只存对拍需要的数，不复制权益曲线 / 成交明细）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	cengine "github.com/ruoxizhnya/tellurion-contracts/engine"
	apperrors "github.com/ruoxizhnya/tellurion-kit/errors"

	"tellurion/pkg/backtest"
	"tellurion/pkg/event"
	"tellurion/pkg/storage"
)

// ReferenceRunRecorder 写 quant.reference_runs（生产实现 = *storage.PostgresStore）。
type ReferenceRunRecorder interface {
	SaveReferenceRun(ctx context.Context, rec *storage.ReferenceRunRecord) error
}

// referenceRunID 在调用方没给 run_id 时派生确定性坐标：
// sha256(engine|phase|definition_hash|signals_hash)。同输入重跑得到同一坐标，
// 账本写入天然幂等；换输入即换坐标，不会把两份输入挤进同一个 run_id。
func referenceRunID(engine, phase, definitionHash, signalsHash string) string {
	sum := sha256.Sum256([]byte(engine + "|" + phase + "|" + definitionHash + "|" + signalsHash))
	return hex.EncodeToString(sum[:])
}

// referenceDefinitionHash 计算一次 reference run 的定义身份。
//
// 只含**决定结果形状**的输入：策略名、生效参数、窗口、本金、票池、指数码、
// 无风险利率。与执行无关的字段（run_id、kernel 名）不进哈希 —— 同一个定义
// 用不同 kernel 跑出来的是两份产物，但定义身份相同，对拍才有意义。
func referenceDefinitionHash(req cengine.BacktestRequest) (string, error) {
	pool := append([]string(nil), req.StockPool...)
	sort.Strings(pool)

	payload := struct {
		Strategy       string         `json:"strategy"`
		StrategyParams map[string]any `json:"strategy_params,omitempty"`
		StartDate      string         `json:"start_date"`
		EndDate        string         `json:"end_date"`
		InitialCapital float64        `json:"initial_capital"`
		StockPool      []string       `json:"stock_pool,omitempty"`
		IndexCode      string         `json:"index_code,omitempty"`
		RiskFreeRate   *float64       `json:"risk_free_rate,omitempty"`
	}{
		Strategy:       req.Strategy,
		StrategyParams: req.StrategyParams,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		InitialCapital: req.InitialCapital,
		StockPool:      pool,
		IndexCode:      req.IndexCode,
		RiskFreeRate:   req.RiskFreeRate,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("definition payload 序列化失败: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// referenceSignalsHash 计算信号流的顺序无关哈希；无信号（策略路径）返回空串。
func referenceSignalsHash(signals []cengine.SignalWeight) (string, error) {
	if len(signals) == 0 {
		return "", nil
	}
	cp := append([]cengine.SignalWeight(nil), signals...)
	sort.SliceStable(cp, func(i, j int) bool {
		if cp[i].Symbol != cp[j].Symbol {
			return cp[i].Symbol < cp[j].Symbol
		}
		return cp[i].AsOf < cp[j].AsOf
	})
	b, err := json.Marshal(cp)
	if err != nil {
		return "", fmt.Errorf("signals 序列化失败: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// referenceMetrics 是 reference_runs.metrics_json 的形状（对拍读的摘要）。
type referenceMetrics struct {
	Status          string  `json:"status"`
	TotalReturn     float64 `json:"total_return"`
	AnnualReturn    float64 `json:"annual_return"`
	SharpeRatio     float64 `json:"sharpe_ratio"`
	SortinoRatio    float64 `json:"sortino_ratio"`
	MaxDrawdown     float64 `json:"max_drawdown"`
	MaxDrawdownDate string  `json:"max_drawdown_date,omitempty"`
	WinRate         float64 `json:"win_rate"`
	TotalTrades     int     `json:"total_trades"`
	WinTrades       int     `json:"win_trades"`
	LoseTrades      int     `json:"lose_trades"`
	AvgHoldingDays  float64 `json:"avg_holding_days"`
	CalmarRatio     float64 `json:"calmar_ratio"`
	FillTiming      string  `json:"fill_timing"`
}

// referenceMetricsJSON 把响应里的指标摘要序列化（不复制权益曲线与成交明细）。
func referenceMetricsJSON(resp *cengine.BacktestResponse) ([]byte, error) {
	return json.Marshal(referenceMetrics{
		Status:          resp.Status,
		TotalReturn:     resp.TotalReturn,
		AnnualReturn:    resp.AnnualReturn,
		SharpeRatio:     resp.SharpeRatio,
		SortinoRatio:    resp.SortinoRatio,
		MaxDrawdown:     resp.MaxDrawdown,
		MaxDrawdownDate: resp.MaxDrawdownDate,
		WinRate:         resp.WinRate,
		TotalTrades:     resp.TotalTrades,
		WinTrades:       resp.WinTrades,
		LoseTrades:      resp.LoseTrades,
		AvgHoldingDays:  resp.AvgHoldingDays,
		CalmarRatio:     resp.CalmarRatio,
		FillTiming:      resp.FillTiming,
	})
}

// referenceIdentity 是 reference_runs.identity_json 的形状（V3 身份绑定）。
//
// 与 definition_hash 列的区别：后者是内容寻址的输入坐标，本结构是调用方
// **声明**的「这次 run 属于哪个策略版本 / 研究协议」。空结构 = 未绑定。
// 用 omitempty 让未提供的字段不出现，读侧据此区分「空串」与「没给」。
type referenceIdentity struct {
	DefinitionHash string `json:"definition_hash,omitempty"`
	ProtocolHash   string `json:"protocol_hash,omitempty"`
	UniverseRef    string `json:"universe_ref,omitempty"`
	LabelRef       string `json:"label_ref,omitempty"`
}

// referenceIdentityJSON 把 V3 身份序列化进 identity_json；nil / 全空 = `{}`。
func referenceIdentityJSON(id *backtest.RunIdentity) ([]byte, error) {
	if id == nil || !id.HasIdentity() {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(referenceIdentity{
		DefinitionHash: id.DefinitionHash,
		ProtocolHash:   id.ProtocolHash,
		UniverseRef:    id.UniverseRef,
		LabelRef:       id.LabelRef,
	})
	if err != nil {
		return nil, fmt.Errorf("identity 序列化失败: %w", err)
	}
	return b, nil
}

// referenceIdentityKey 给出参与派生坐标的身份片段；未绑定返回空串。
//
// 未绑定时返回空串而不是 "|||"：派生坐标必须与 K3 收尾前的公式逐字节一致，
// 否则存量 identity-less reference run 的坐标会整体漂移。
func referenceIdentityKey(id *backtest.RunIdentity) string {
	if id == nil || !id.HasIdentity() {
		return ""
	}
	return id.DefinitionHash + "|" + id.ProtocolHash + "|" + id.UniverseRef + "|" + id.LabelRef
}

// recordReferenceRun 把一次事件内核 run 的坐标与摘要写进 quant.reference_runs。
//
// 写失败即 run 失败：reference 产物没有坐标就等于没算过（对拍读不到），
// 不能返回一份「看起来完成」但没有账的响应。
//
// E-V31-3 真栈复验（2026-12-18）：派生坐标只含 definition / signals，环境身份
// （名单公告时间 / 规则 hash / 数据版本 / 引擎版本）变化不会改坐标，却会改
// metrics。账本侧把 metrics 纳入冲突条件（`storage.SaveReferenceRun`），这里
// 把冲突翻译成 409/CONFLICT —— 不允许「同坐标、新 metrics」的响应悄悄成功，
// 而库里保留旧 metrics。
func (r *eventMetricsRunner) recordReferenceRun(ctx context.Context, req cengine.BacktestRequest, resp *cengine.BacktestResponse, identity *backtest.RunIdentity) error {
	if r.recorder == nil {
		return fmt.Errorf("event_kernel: reference run 记账未装配（recorder=nil）—— reference 产物必须有坐标")
	}
	phase := r.phase
	if phase == "" {
		phase = backtest.PhaseBeforeK3
	}
	defHash, err := referenceDefinitionHash(req)
	if err != nil {
		return fmt.Errorf("event_kernel: 计算 definition_hash 失败: %w", err)
	}
	sigHash, err := referenceSignalsHash(req.Signals)
	if err != nil {
		return fmt.Errorf("event_kernel: 计算 signals_hash 失败: %w", err)
	}
	if resp.ID == "" {
		// 带 V3 身份的 run 把身份并进派生坐标：同一份输入、不同策略版本身份
		// 必须是两个坐标，否则第二次写入会撞 identity_json 幂等冲突。
		idKey := referenceIdentityKey(identity)
		derivedSignals := sigHash
		if idKey != "" {
			derivedSignals = sigHash + "|" + idKey
		}
		resp.ID = referenceRunID(event.KernelName, string(phase), defHash, derivedSignals)
	}
	identityJSON, err := referenceIdentityJSON(identity)
	if err != nil {
		return fmt.Errorf("event_kernel: 计算 identity_json 失败: %w", err)
	}
	metricsJSON, err := referenceMetricsJSON(resp)
	if err != nil {
		return fmt.Errorf("event_kernel: 计算 metrics_json 失败: %w", err)
	}
	rec := &storage.ReferenceRunRecord{
		RunID:          resp.ID,
		Engine:         event.KernelName,
		AuthorityPhase: string(phase),
		DefinitionHash: defHash,
		SignalsHash:    sigHash,
		IdentityJSON:   identityJSON,
		MetricsJSON:    metricsJSON,
	}
	if err := r.recorder.SaveReferenceRun(ctx, rec); err != nil {
		if errors.Is(err, storage.ErrReferenceRunConflict) {
			// 409 而不是 500：这不是服务器故障，而是「同一个内容寻址坐标被
			// 要求承载第二份执行身份 / 第二组 metrics」。调用方需要改定义身份
			// （或显式给新 run_id）才能重跑，不能把新结论冒充旧坐标。
			return apperrors.Wrap(err, apperrors.ErrCodeConflict,
				fmt.Sprintf("reference run %s already recorded with a different execution identity or metrics", resp.ID),
				"SaveReferenceRun")
		}
		return fmt.Errorf("event_kernel: reference run %s 记账失败: %w", resp.ID, err)
	}
	return nil
}
