package main

// I-V43.P5 / E-V43-1 · B3：core 的 walk-forward 端点把「样本外结论」写进证据账本。
//
// 分工（ADR 0007）：证据账本归 orchestration，core 不建第二份账本。core 的
// `POST /api/walkforward` 是纯计算端点（不落库，见 SVC-CORE-RUN-RETIRE），因此
// 「这份 WFA 报告过没过样本外」此前只存在于响应里，账本永远读不到 —— 闸门读
// `oos_conclusion` 只能读到 absent。本文件补上生产者的这一半：
//
//	报告算完 → 按请求里的锚点（candidate_run_id / candidate_version_hash）
//	→ 构造 contracts `evidence.OOSPayload`
//	→ POST 编排 `POST /api/runs/jobs/{id}/oos-evidence`
//	→ 把「写没写进去」作为 `oos_evidence` 状态块随 200 响应回给调用方。
//
// 三条纪律（与 B2 的三态逐字对齐）：
//
//  1. **写不进去不得把有效报告变成 500**：报告本身已经算出来了，账本写失败是
//     平台故障；如实标 `unavailable` + 原因，响应仍是 200。把报告丢掉等于用
//     一次网络抖动换掉一次真实计算。
//  2. **判不了就标 `not_evaluated`**：没有锚点 / 缺版本 / 零折，构造不出合格
//     载荷。此时**不构造半成品**，不写账本，状态写 `not_evaluated` 并点名缺什么。
//  3. **不猜身份**：candidate_version_hash 由调用方给。core 没有「策略 → 当前
//     版本」的权威映射（登记面按因子名存版本，WFA 用的是内置/表达式策略），
//     替调用方填一个版本等于替账本断言「这份报告属于那一版」。
//
// 已知边界（如实声明）：core 不持久化 WFA 报告，`report_ref` 是 core 侧身份坐标
// （`core://walkforward/<run_id>`），内容由 `report_hash` 钉住。`report_hash` 覆盖
// 「报告 + leakage_control」这份**去掉 oos_evidence 之后**的规范 JSON：持有响应的
// 一方删掉 `oos_evidence` 键后重编码即可复算，不必依赖任何 core 内部状态。

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/evidence"
)

const (
	// oosEvidenceField 是响应的证据写入状态块键名（openapi 同名）。
	oosEvidenceField = "oos_evidence"
	// oosEvidencePublishPath 是编排的报告类证据写入口（B1）。
	oosEvidencePublishPath = "/api/runs/jobs/%s/oos-evidence"
	// oosEvidencePublishTimeout 是单次写入的上限。超时是「这次没写进去」，不是「没算」。
	oosEvidencePublishTimeout = 5 * time.Second
)

// oosEvidenceStatus 是本次「写证据账本」的结论（**不是**账本里的三态）。
type oosEvidenceStatus string

const (
	// oosEvidencePresent：已写入账本（201 新建 / 200 幂等）。
	oosEvidencePresent oosEvidenceStatus = "present"
	// oosEvidenceNotEvaluated：构造不出合格载荷，未写账本（无锚点 / 缺版本 / 零折）。
	oosEvidenceNotEvaluated oosEvidenceStatus = "not_evaluated"
	// oosEvidenceUnavailable：构造得出但这次写不进去（未接线 / 网络 / 非 2xx）。
	oosEvidenceUnavailable oosEvidenceStatus = "unavailable"
)

// oosEvidenceStatusBlock 是 `POST /api/walkforward` 响应里的证据写入状态块。
//
// 它回答「这份报告的样本外结论有没有进账本」：`present` 已入账，
// `not_evaluated` 判不了（附原因），`unavailable` 这次读/写不到（附原因）。
// 三态之外没有第四种「差不多写进去了」。
type oosEvidenceStatusBlock struct {
	Status     oosEvidenceStatus `json:"status"`
	RunID      string            `json:"run_id,omitempty"`
	ReportRef  string            `json:"report_ref,omitempty"`
	ReportHash string            `json:"report_hash,omitempty"`
	Reason     string            `json:"reason,omitempty"`
}

// walkForwardEvidenceAnchor 是请求里可选的证据锚点。
//
// 它回答两个 core 自己答不了的问题：这份报告属于哪条候选 run（账本按 run 存），
// 以及它对应哪一版策略（闸门要拿版本与登记身份比对）。两者都由调用方给，core
// 不猜；缺它就只表示「跑了一次 WFA」，不产证据。
type walkForwardEvidenceAnchor struct {
	CandidateRunID       string `json:"candidate_run_id"`
	CandidateVersionHash string `json:"candidate_version_hash"`
}

// oosEvidencePublisher 是证据账本写入口的窄接口（生产实现走 HTTP）。
type oosEvidencePublisher interface {
	Publish(ctx context.Context, payload evidence.OOSPayload) error
}

// orchestrationOOSEvidenceWriter 是 `oosEvidencePublisher` 的 HTTP 实现。
type orchestrationOOSEvidenceWriter struct {
	baseURL string
	token   string
	client  *http.Client
}

// newOOSEvidencePublisher 按环境变量构造写入口（与证据包读面 / 异步任务面同源
// 同义：`ORCHESTRATION_URL` 未配置 ⇒ 返回 nil，报告照常返回、状态块如实
// `unavailable`，不把「没接线」伪装成「写失败」）。
func newOOSEvidencePublisher(logger zerolog.Logger) oosEvidencePublisher {
	baseURL := strings.TrimSpace(os.Getenv("ORCHESTRATION_URL"))
	if baseURL == "" {
		logger.Warn().Msg("ORCHESTRATION_URL not set — walk-forward OOS evidence cannot be published (oos_evidence=unavailable); reports are still returned")
		return nil
	}
	writer := &orchestrationOOSEvidenceWriter{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   strings.TrimSpace(os.Getenv("ORCHESTRATION_SERVICE_TOKEN")),
		client:  http.DefaultClient,
	}
	logger.Info().
		Str("url", writer.baseURL).
		Bool("authenticated", writer.token != "").
		Msg("walk-forward OOS evidence publisher configured (POST /api/runs/jobs/{id}/oos-evidence)")
	return writer
}

// Publish 把一份样本外结论写进账本。
//
// 状态码：201 新建 / 200 幂等都算成功；400 是载荷不合格（半成品 / 与主体 run
// 不一致），其余状态码与传输失败都是「这次写不进去」。成功与否只表达在返回值，
// 不改报告的 200 语义。
func (w *orchestrationOOSEvidenceWriter) Publish(ctx context.Context, payload evidence.OOSPayload) error {
	if w == nil || w.baseURL == "" {
		return fmt.Errorf("证据账本写入口未接线")
	}
	runID := strings.TrimSpace(payload.CandidateRunID)
	if runID == "" {
		return fmt.Errorf("candidate_run_id 为空，无从定位账本行")
	}
	// 契约自检前置：半成品不出仓（与编排侧同一份 Validate）。
	if err := payload.Validate(runID); err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("载荷不可序列化：%w", err)
	}

	endpoint := w.baseURL + fmt.Sprintf(oosEvidencePublishPath, url.PathEscape(runID))
	pubCtx, cancel := context.WithTimeout(ctx, oosEvidencePublishTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(pubCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("构造请求失败：%w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if w.token != "" {
		req.Header.Set("Authorization", "Bearer "+w.token)
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("写入 %s 失败（超时或连接失败）：%w", endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK:
		return nil
	default:
		reason := strings.TrimSpace(string(respBody))
		if reason == "" {
			reason = "端点无响应体"
		}
		return fmt.Errorf("端点返回 %d：%s", resp.StatusCode, reason)
	}
}

// newOOSEvidencePayload 把报告 + 锚点 + 锁口径拼成账本载荷。
//
// 任何一项构造不出来都返回错误（调用方据此标 not_evaluated），不补默认值：
//   - run / 版本由锚点给，缺就是缺；
//   - 折数取报告真实窗口数（零折 = 没有样本外结论可入账）；
//   - gap / train / test / step 取**服务端签发的锁**里的解析值（与本次运行同源），
//     不读请求里的原始参数 —— 请求里省略的字段在锁里已经折进默认值。
func newOOSEvidencePayload(
	anchor walkForwardEvidenceAnchor,
	report *cdom.WalkForwardReport,
	issued *issuedWalkForwardLock,
	reportBody []byte,
) (evidence.OOSPayload, error) {
	runID := strings.TrimSpace(anchor.CandidateRunID)
	payload := evidence.OOSPayload{
		CandidateRunID:       runID,
		CandidateVersionHash: strings.TrimSpace(anchor.CandidateVersionHash),
		Basis:                evidence.BasisOutOfSample,
		ReportRef:            oosEvidenceReportRef(runID),
		ReportHash:           reportHashOf(reportBody),
		Completed:            true,
	}
	if report != nil {
		payload.Passed = report.OverallPass
		payload.Windows = len(report.Windows)
	}
	if issued != nil && issued.lock != nil {
		payload.IsolationGapDays = issued.lock.Gap.Gap()
		payload.TrainDays = issued.lock.Params.TrainDays
		payload.TestDays = issued.lock.Params.TestDays
		payload.StepDays = issued.lock.Params.StepDays
	}
	if err := payload.Validate(runID); err != nil {
		return payload, err
	}
	return payload, nil
}

// oosEvidenceReportRef 是 core 侧的报告身份坐标。
//
// 本仓不持久化 WFA 报告（SVC-CORE-RUN-RETIRE），所以它不是一条能 GET 回来的
// URL，而是「这份报告由哪条 run 产生」的可对账坐标；内容由 report_hash 钉住。
func oosEvidenceReportRef(runID string) string {
	return "core://walkforward/" + url.PathEscape(strings.TrimSpace(runID))
}

// reportHashOf 是报告规范 JSON 的 sha256（十六进制）。
func reportHashOf(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// publishWalkForwardOOSEvidence 写账本并折成响应状态块。
//
// 只有「构造失败」与「写入失败」两种非成功，分别折 not_evaluated / unavailable，
// 都**不返回 error** —— 报告已经算出来了，证据写入的成败由状态块表达，不改报告
// 本身的 200 语义。
func publishWalkForwardOOSEvidence(
	ctx context.Context,
	publisher oosEvidencePublisher,
	anchor walkForwardEvidenceAnchor,
	report *cdom.WalkForwardReport,
	issued *issuedWalkForwardLock,
	reportBody []byte,
	logger zerolog.Logger,
) *oosEvidenceStatusBlock {
	status := &oosEvidenceStatusBlock{RunID: strings.TrimSpace(anchor.CandidateRunID)}
	payload, err := newOOSEvidencePayload(anchor, report, issued, reportBody)
	if status.RunID != "" {
		status.ReportRef = payload.ReportRef
		status.ReportHash = payload.ReportHash
	}
	if err != nil {
		status.Status = oosEvidenceNotEvaluated
		status.Reason = "构造不出合格的样本外证据：" + err.Error()
		logger.Warn().Err(err).Str("run_id", status.RunID).
			Msg("walk-forward OOS evidence not produced; report returned as-is")
		return status
	}
	if publisher == nil {
		status.Status = oosEvidenceUnavailable
		status.Reason = "证据账本写入口未接线（ORCHESTRATION_URL 未配置）；报告本身有效，仍返回 200"
		return status
	}
	if err := publisher.Publish(ctx, payload); err != nil {
		status.Status = oosEvidenceUnavailable
		status.Reason = "写入证据账本失败：" + err.Error()
		logger.Warn().Err(err).Str("run_id", status.RunID).
			Msg("walk-forward OOS evidence publish failed; report still returned (200)")
		return status
	}
	status.Status = oosEvidencePresent
	return status
}
