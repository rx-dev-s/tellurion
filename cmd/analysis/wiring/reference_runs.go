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
	"strings"
	"time"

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

// 身份视图的显式状态词表（TE-J2-01）。
//
// 每个身份项统一用 `{key, status: bound|unbound, value?, reason?}` 表达：
// 宁可写 `unbound` + 原因，也不留空或省略键。`{}` 不再代表「未绑定」——
// 读侧无法从空对象区分「没给」与「给了但被吞」。
const (
	identityStatusBound   = "bound"
	identityStatusUnbound = "unbound"

	identityReasonNotProvided            = "not_provided"
	identityReasonStrategyRefNotProvided = "strategy_ref_not_provided"
	identityReasonNotConsumedByEngine    = "not_consumed_by_engine"

	// 与 pkg/backtest/provenance.go 同口径的数据集身份分量（1d 日线 / qfq 复权）。
	referenceFrequency  = "1d"
	referenceAdjustment = "qfq"
)

// identityEntry 是身份视图里的一项（五身份与 binding 四字段共用同一形状）。
type identityEntry struct {
	Key    string `json:"key"`
	Status string `json:"status"`
	Value  string `json:"value,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// referenceIdentities 是 TE-J2-01 要求的五个身份。
type referenceIdentities struct {
	DatasetSnapshotHash identityEntry `json:"dataset_snapshot_hash"`
	ParamsHash          identityEntry `json:"params_hash"`
	VersionHash         identityEntry `json:"version_hash"`
	RiskRulesHash       identityEntry `json:"risk_rules_hash"`
	FillTiming          identityEntry `json:"fill_timing"`
}

// referenceBinding 是调用方声明的 V3 身份绑定（原四个可选字段）。
//
// 与 definition_hash 列的区别：后者是内容寻址的输入坐标，本块是调用方
// **声明**的「这次 run 属于哪个策略版本 / 研究协议」。未绑定也必须显式
// 写 `status=unbound` + `reason`，不再用省略键或 `{}` 表达。
type referenceBinding struct {
	Status         string        `json:"status"`
	Reason         string        `json:"reason,omitempty"`
	DefinitionHash identityEntry `json:"definition_hash"`
	ProtocolHash   identityEntry `json:"protocol_hash"`
	UniverseRef    identityEntry `json:"universe_ref"`
	LabelRef       identityEntry `json:"label_ref"`
}

// referenceIdentity 是 reference_runs.identity_json 的完整形状。
type referenceIdentity struct {
	Identities referenceIdentities `json:"identities"`
	Binding    referenceBinding    `json:"binding"`
}

func boundEntry(key, value string) identityEntry {
	return identityEntry{Key: key, Status: identityStatusBound, Value: value}
}

func unboundEntry(key, reason string) identityEntry {
	return identityEntry{Key: key, Status: identityStatusUnbound, Reason: reason}
}

func bindingEntry(key, value string) identityEntry {
	if strings.TrimSpace(value) != "" {
		return boundEntry(key, strings.TrimSpace(value))
	}
	return unboundEntry(key, identityReasonNotProvided)
}

// buildReferenceIdentity 产出一次事件内核 run 的完整身份视图。
//
// 五个身份逐项落定（TE-J2-01）：
//   - dataset_snapshot_hash：复用 data_version 派生口径（DatasetSnapshotInput），
//     data 侧版本号经同一个 DatasetVersionResolver 取得；
//   - params_hash：生效策略参数（默认 ⊕ 覆写）与入口 locked_params 的稳定哈希；
//   - version_hash：请求带策略资产引用时取资产服务签发的版本 hash，未带显式 unbound；
//   - risk_rules_hash：事件内核当前不消费规则快照 ⇒ unbound + not_consumed_by_engine；
//   - fill_timing：事件内核实际成交时点口径（same_close），纳入身份视图。
func buildReferenceIdentity(
	ctx context.Context,
	req cengine.BacktestRequest,
	resp *cengine.BacktestResponse,
	identity *backtest.RunIdentity,
	datasetResolver backtest.DatasetVersionResolver,
	riskRulesHash string,
) (referenceIdentity, error) {
	datasetHash, err := referenceDatasetSnapshotHash(ctx, req, resp, datasetResolver)
	if err != nil {
		return referenceIdentity{}, err
	}
	paramsHash, err := referenceParamsHash(ctx, req)
	if err != nil {
		return referenceIdentity{}, err
	}

	versionEntry := unboundEntry("version_hash", identityReasonStrategyRefNotProvided)
	if asset, ok := backtest.StrategyAssetIdentityFrom(ctx); ok {
		if v := strings.TrimSpace(asset.VersionHash); v != "" {
			versionEntry = boundEntry("version_hash", v)
		} else {
			versionEntry = unboundEntry("version_hash", "version_hash_unavailable")
		}
	}

	riskEntry := unboundEntry("risk_rules_hash", identityReasonNotConsumedByEngine)
	if v := strings.TrimSpace(riskRulesHash); v != "" {
		riskEntry = boundEntry("risk_rules_hash", v)
	}

	fillEntry := unboundEntry("fill_timing", "fill_timing_unavailable")
	if v := strings.TrimSpace(resp.FillTiming); v != "" {
		fillEntry = boundEntry("fill_timing", v)
	}

	binding := referenceBinding{
		Status:         identityStatusUnbound,
		Reason:         identityReasonNotProvided,
		DefinitionHash: unboundEntry("definition_hash", identityReasonNotProvided),
		ProtocolHash:   unboundEntry("protocol_hash", identityReasonNotProvided),
		UniverseRef:    unboundEntry("universe_ref", identityReasonNotProvided),
		LabelRef:       unboundEntry("label_ref", identityReasonNotProvided),
	}
	if identity != nil {
		binding.DefinitionHash = bindingEntry("definition_hash", identity.DefinitionHash)
		binding.ProtocolHash = bindingEntry("protocol_hash", identity.ProtocolHash)
		binding.UniverseRef = bindingEntry("universe_ref", identity.UniverseRef)
		binding.LabelRef = bindingEntry("label_ref", identity.LabelRef)
		if identity.HasIdentity() {
			binding.Status = identityStatusBound
			binding.Reason = ""
		}
	}

	return referenceIdentity{
		Identities: referenceIdentities{
			DatasetSnapshotHash: boundEntry("dataset_snapshot_hash", datasetHash),
			ParamsHash:          boundEntry("params_hash", paramsHash),
			VersionHash:         versionEntry,
			RiskRulesHash:       riskEntry,
			FillTiming:          fillEntry,
		},
		Binding: binding,
	}, nil
}

// referenceDatasetSnapshotHash 用与日频引擎相同的 DatasetSnapshotInput 口径
// 计算 dataset_snapshot_hash；data_version 来自同一个 DatasetVersionResolver。
func referenceDatasetSnapshotHash(
	ctx context.Context,
	req cengine.BacktestRequest,
	resp *cengine.BacktestResponse,
	resolver backtest.DatasetVersionResolver,
) (string, error) {
	start, err := time.Parse(routeDateLayout, req.StartDate)
	if err != nil {
		return "", fmt.Errorf("event_kernel: start_date=%q 不是 %s: %w", req.StartDate, routeDateLayout, err)
	}
	end, err := time.Parse(routeDateLayout, req.EndDate)
	if err != nil {
		return "", fmt.Errorf("event_kernel: end_date=%q 不是 %s: %w", req.EndDate, routeDateLayout, err)
	}
	universe, err := barSymbols(req)
	if err != nil {
		return "", err
	}

	calendar := make([]time.Time, 0, len(resp.PortfolioValues))
	seen := make(map[string]struct{}, len(resp.PortfolioValues))
	for _, pv := range resp.PortfolioValues {
		d := pv.Date.UTC()
		d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		key := d.Format(routeDateLayout)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		calendar = append(calendar, d)
	}

	dataVersion := ""
	adjustmentBasis := "qfq+unpinned"
	if resolver != nil {
		id, err := resolver.ResolveDatasetIdentity(ctx, backtest.DatasetVersionRequest{
			Symbols:    universe,
			Start:      start,
			End:        end,
			Frequency:  referenceFrequency,
			Adjustment: referenceAdjustment,
			AsOf:       time.Now().UTC(),
		})
		if err != nil {
			return "", fmt.Errorf("event_kernel: 数据版本解析失败: %w", err)
		}
		dataVersion = strings.TrimSpace(id.DataVersion)
		if v := strings.TrimSpace(id.AdjustmentBasis); v != "" {
			adjustmentBasis = v
		}
		if echoed := strings.TrimSpace(id.CalendarHash); echoed != "" && len(calendar) > 0 {
			if got := cengine.CalendarHash(calendar); got != echoed {
				return "", fmt.Errorf("%w: core=%s data=%s", backtest.ErrDatasetCalendarMismatch, got, echoed)
			}
		}
	}

	return cengine.DatasetSnapshotInput{
		Universe:        universe,
		Window:          cengine.DateRange{Start: start, End: end},
		Frequency:       referenceFrequency,
		DataVersion:     dataVersion,
		Calendar:        calendar,
		AdjustmentBasis: adjustmentBasis,
	}.Hash(), nil
}

// referenceParamsHash 对生效策略参数（默认 ⊕ 覆写）与入口 locked_params
// 做稳定哈希。locked_params 来自 ctx（入口校验后注入）。
func referenceParamsHash(ctx context.Context, req cengine.BacktestRequest) (string, error) {
	eff, err := backtest.ResolveStrategyParams(req.Strategy, req.StrategyParams)
	if err != nil {
		return "", fmt.Errorf("event_kernel: 解析生效参数失败: %w", err)
	}
	payload := map[string]any{"strategy_params": eff}
	if raw, ok := backtest.LockedParamsFrom(ctx); ok && len(raw) > 0 {
		var locked any
		if err := json.Unmarshal(raw, &locked); err != nil {
			return "", fmt.Errorf("event_kernel: locked_params 不是合法 JSON: %w", err)
		}
		payload["locked_params"] = locked
	}
	hash, err := cengine.ParamsHash(payload)
	if err != nil {
		return "", fmt.Errorf("event_kernel: 计算 params_hash 失败: %w", err)
	}
	return hash, nil
}

// referenceIdentityJSON 把身份视图序列化进 identity_json。
func referenceIdentityJSON(doc referenceIdentity) ([]byte, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("identity 序列化失败: %w", err)
	}
	return b, nil
}

// referenceIdentityDerivedKey 给出参与派生坐标的身份片段。
//
// 身份视图（五身份 + binding）整体参与坐标派生：参数 / 数据版本 / 策略版本 /
// 成交口径任一变化都得到新坐标，不会撞上旧坐标的冲突闸；而名单公告时间等
// **不在身份视图里**的环境因素仍不改坐标，继续由 metrics 冲突闸拦下（E-V31-3）。
func referenceIdentityDerivedKey(doc referenceIdentity) (string, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return "", fmt.Errorf("identity 序列化失败: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// recordReferenceRun 把一次事件内核 run 的坐标与摘要写进 quant.reference_runs。
//
// 写失败即 run 失败：reference 产物没有坐标就等于没算过（对拍读不到），
// 不能返回一份「看起来完成」但没有账的响应。
//
// E-V31-3 真栈复验（2026-12-18）：派生坐标含 definition / signals 与身份视图
// （五身份 + binding，TE-J2-01），但不含名单公告时间 / 引擎二进制版本等环境
// 身份；这些环境因素变化不会改坐标，却会改 metrics。账本侧把 metrics 纳入
// 冲突条件（`storage.SaveReferenceRun`），这里把冲突翻译成 409/CONFLICT ——
// 不允许「同坐标、新 metrics」的响应悄悄成功，而库里保留旧 metrics。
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
	doc, err := buildReferenceIdentity(ctx, req, resp, identity, r.datasetResolver, r.riskRulesHash)
	if err != nil {
		return fmt.Errorf("event_kernel: 计算身份视图失败: %w", err)
	}
	if resp.ID == "" {
		// 身份视图（五身份 + binding）并进派生坐标：改参数 / 数据版本 / 策略版本 /
		// 成交口径都得到新坐标，不会与旧坐标的 identity_json 冲突；名单公告时间
		// 等不在身份视图里的环境因素仍同坐标，由 metrics 冲突闸拦下（E-V31-3）。
		idKey, keyErr := referenceIdentityDerivedKey(doc)
		if keyErr != nil {
			return fmt.Errorf("event_kernel: 计算身份派生键失败: %w", keyErr)
		}
		derivedSignals := sigHash + "|" + idKey
		resp.ID = referenceRunID(event.KernelName, string(phase), defHash, derivedSignals)
	}
	identityJSON, err := referenceIdentityJSON(doc)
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
