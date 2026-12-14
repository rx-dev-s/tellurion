package risk

import (
	"context"
	stdErrors "errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/rs/zerolog"
	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-kit/errors"
	"github.com/ruoxizhnya/tellurion-kit/statistics"
	"github.com/ruoxizhnya/tellurion-kit/statistics/process"
)

import "tellurion/pkg/domain"

// ── V-06.P3 / V-06.P5：OU 均值回归估计的消费与「不可用」口径 ──────────────
//
// 设计落点（v2.0 实现设计 V-06 行）：`pkg/risk/regime.go` 接 OU 做均值回归过滤，
// 且估计不可用时**显式标不可用**，不得默认 0、不得沿用上一次的值。
//
// 两条纪律：
//   - 估计器只用 kit `statistics/process`（`FitOU` + `Diagnose`），本包不写第二份
//     估计实现 —— 两份并发存在就是静默不一致的温床（V-06.P1 的归属是 kit）。
//   - 「估计出来了」与「估计可用」是两件事：`FitOU` 成功只证明参数可恢复，
//     残差自相关 / 半样本稳定性由 `Diagnose` 判定；诊断为不可用的估计一律不进过滤。
const (
	// RegimeEstimateOK 表示至少一个标的给出了通过诊断的 OU 估计。
	RegimeEstimateOK = "ok"
	// RegimeEstimateUnavailable 表示没有任何标的能给出可用估计。
	//
	// 它不是「参数为 0」的同义词：`MeanReversion` / `HalfLifeDays` 在不可用时
	// 保持零值，但消费方必须先看 `Status`（`Available()`），再决定用不用那两个数。
	RegimeEstimateUnavailable = "unavailable"

	// RegimeProcessDt 是 OU 估计的采样步长：1 个交易日。
	// kit 的 process 不做日历换算（`dt` 必须显式给），这里把「一步 = 一日」定死，
	// 半衰期因此直接以交易日计。
	RegimeProcessDt = 1.0

	// ouMinSeriesLength 是 kit `process` 的最小可估计长度：30 对相邻观测 ⇒ 31 个点。
	// 低于它的标的直接跳过并计入原因，避免每个标的都抛一次同样的 ErrInsufficientData。
	ouMinSeriesLength = 31
)

// MeanReversionEstimate 是一次 regime 判定里的 OU 均值回归估计（含可用性）。
//
// 为什么用「多标的中位数」而不是「把整段行情拼起来估一次」：regime 的输入是
// 多只票按 symbol 字典序拼接的长序列（`Engine.detectRegime`），拼接处是几百倍的
// 价格跳变。把那条序列当一条 OU 路径去估，得到的是边界跳变主导的伪参数 ——
// 宁可逐标的估、再取横截面中位数，也不要一个看起来有值、实际由拼接处决定的速度。
type MeanReversionEstimate struct {
	// Status 是 RegimeEstimateOK / RegimeEstimateUnavailable。
	Status string `json:"status"`
	// Reasons 在不可用时非空，按固定顺序说明「为什么没有可用估计」。
	Reasons []string `json:"reasons,omitempty"`
	// Window 是每个标的最多取多少个收盘价（交易日）。
	Window int `json:"window"`
	// SymbolsEvaluated / SymbolsUsable 是本次参与估计的标的数与给出可用估计的标的数。
	// 只报中位数而不报这两个数，读的人无法判断「一个标的的中位数」有多可信。
	SymbolsEvaluated int `json:"symbols_evaluated"`
	SymbolsUsable    int `json:"symbols_usable"`
	// MeanReversion 是 θ 的横截面中位数（每交易日），仅 Status=ok 时有意义。
	MeanReversion float64 `json:"mean_reversion"`
	// HalfLifeDays 是半衰期（交易日）= ln2/θ 的中位数，仅 Status=ok 时有意义。
	HalfLifeDays float64 `json:"half_life_days"`
	// Filtered 表示这次估计是否真的改写了规则判定的趋势方向（V-06.P3 的消费点）。
	Filtered bool `json:"filtered"`
}

// Available 报告这次估计是否可用于过滤。
func (e MeanReversionEstimate) Available() bool { return e.Status == RegimeEstimateOK }

// HMMRegimeEstimate 是一次 regime 判定里的 **HMM 在线推断**（V-08.P3 的输出）。
//
// 只报告不裁决：`Trend` / `Volatility` 仍是规则基线的判定（V-08.P4 写的是
// 「规则基线作为 fallback」，而升级到 HMM 驱动要先过 V-08.P5 的 OOS 增益门）。
// 这里的字段回答「HMM 认为现在是什么状态、有多确定、这个状态通常持续多久」，
// 供 run 监控与 provenance 使用；不拿它悄悄改写仓位。
//
// `Available()==false` 时 `Posterior` / `Transition` 必须为空、`State` 必须是
// -1：不可用就是没有后验，调用方拿不到任何可以「凑合用」的概率（同 V-06.P5，
// 不得用默认后验）。
type HMMRegimeEstimate struct {
	// Status 是 RegimeEstimateOK / RegimeEstimateUnavailable。
	Status string `json:"status"`
	// Reasons 在不可用时非空（含 kit 的失败类别），按固定顺序说明原因。
	Reasons []string `json:"reasons,omitempty"`
	// Window / MaxStates 是拟合窗口与 BIC 搜索上界（口径随参数走）。
	Window    int `json:"window"`
	MaxStates int `json:"max_states"`
	// States 是 BIC 选出的状态数；State 是 asOf 后验最大的状态（cap 序）。
	// 不可用时 State 为 -1（0 是合法状态号，不能拿来冒充「没有状态」）。
	States int `json:"states"`
	State  int `json:"state"`
	// Posterior[j] = P(state_asOf = j | 至 asOf 的观测)，长度 States、和为 1。
	Posterior []float64 `json:"posterior,omitempty"`
	// Entropy 是后验的归一化 Shannon 熵（0 确定 .. 1 均匀）。
	Entropy float64 `json:"entropy"`
	// Persistence 是 asOf 最可能状态的自转移概率，ExpectedDwellDays 是其隐含
	// 平均停留天数（状态转移矩阵的消费口径）。
	Persistence       float64 `json:"persistence"`
	ExpectedDwellDays float64 `json:"expected_dwell_days"`
	// Transition 是 asOf 最可能状态那一行转移概率（长度 States）。
	Transition []float64 `json:"transition,omitempty"`
	// Observations 是实际参与拟合的观测数，AsOf 是本次推断的基准时刻。
	Observations int       `json:"observations"`
	AsOf         time.Time `json:"as_of"`
	// KitVersion 是估计器所在模块版本（取自构建信息，失败时退回与 go.mod 对齐的兜底）。
	KitVersion string `json:"kit_version"`
}

// Available 报告这次推断是否给出了后验。
func (e HMMRegimeEstimate) Available() bool { return e.Status == RegimeEstimateOK }

// RegimeAssessment 把规则判定与 OU 估计一起返回。
//
// `DetectRegime` 的返回契约（`domain.RiskManager`，冻结）只有 `*MarketRegime`，
// 不带估计可用性；需要「这次到底估没估出东西」的调用方走本方法，而不是从
// `MarketRegime` 的三个字符串反推。
type RegimeAssessment struct {
	Regime        *cdom.MarketRegime
	MeanReversion MeanReversionEstimate
	// HMM 是同一批行情上的在线隐状态推断（V-08.P3）。规则判定与 HMM 互不改写：
	// 两条腿各自带可用性，读面能分清「规则怎么说」与「HMM 怎么说」。
	HMM HMMRegimeEstimate
}

// RegimeDetector detects market regime from price data.
type RegimeDetector struct {
	fastMAPeriod int // Fast MA period (e.g., 50-day)
	slowMAPeriod int // Slow MA period (e.g., 200-day)
	volLookback  int // Lookback for volatility comparison
	// hmmFilter 是 HMM 在线推断器（V-08.P3）。为零值表示装配失败，
	// 此时 `estimateRegimeHMM` 会把它记成显式不可用，而不是跳过这一段。
	hmmFilter *RegimeFilter
	logger    zerolog.Logger
}

// RegimeConfig holds configuration for the regime detector.
type RegimeConfig struct {
	FastMAPeriod int
	SlowMAPeriod int
	VolLookback  int
}

// NewRegimeDetector creates a new RegimeDetector with the given configuration.
func NewRegimeDetector(cfg RegimeConfig, logger zerolog.Logger) *RegimeDetector {
	// HMM 窗口/状态上界是固定口径（见 `regimeHMMWindow` / `regimeHMMMaxStates`），
	// 不从配置派生：它们是估计器的**口径**，不是策略旋钮。装配失败（常量配置
	// 不可用）时留 nil，由 `estimateRegimeHMM` 报显式不可用。
	filter, err := NewRegimeFilter(RegimeFilterConfig{Window: regimeHMMWindow, MaxStates: regimeHMMMaxStates})
	if err != nil {
		filter = nil
	}
	return &RegimeDetector{
		fastMAPeriod: cfg.FastMAPeriod,
		slowMAPeriod: cfg.SlowMAPeriod,
		volLookback:  cfg.VolLookback,
		hmmFilter:    filter,
		logger:       logger.With().Str("component", "regime_detector").Logger(),
	}
}

// DetectRegime detects the market regime from OHLCV data.
//
// V-06.P3：规则判定之后，用 OU 估计做**均值回归过滤** —— 半衰期短于趋势视界
// 一半的序列，其「趋势」只是均值回归过程中的一段偏移，按 sideways 报，避免
// 把回归中的价格 excursion 当成持续趋势去放大仓位。估计不可用时不做过滤
// （规则判定原样保留），并在 `AssessRegime` 的估计结果里显式标不可用。
func (rd *RegimeDetector) DetectRegime(ctx context.Context, ohlcv []domain.OHLCV) (*cdom.MarketRegime, error) {
	assessment, err := rd.AssessRegime(ctx, ohlcv)
	if err != nil {
		return nil, err
	}
	return assessment.Regime, nil
}

// AssessRegime 同时给出规则判定、OU 均值回归估计与 HMM 在线推断（各带可用性）。
//
// 单次调用（HTTP 读面 / 一次性判定）走这里：HMM 每次重新拟合并滤波。
func (rd *RegimeDetector) AssessRegime(ctx context.Context, ohlcv []domain.OHLCV) (*RegimeAssessment, error) {
	return rd.AssessRegimeWithHMM(ctx, ohlcv, nil)
}

// AssessRegimeWithHMM 是 `AssessRegime` 的会话版（回测/长驻日循环用）。
//
// `session` 非空时 HMM 走「固定参数前向滤波 + 每 step 个观测重估」；为空时
// 每次重估（与 `RegimeFilter.Estimate` 同口径）。规则判定与 OU 过滤不受影响。
func (rd *RegimeDetector) AssessRegimeWithHMM(
	ctx context.Context,
	ohlcv []domain.OHLCV,
	session *RegimeHMMSession,
) (*RegimeAssessment, error) {
	if len(ohlcv) < rd.slowMAPeriod {
		return nil, errors.DataQuality(
			fmt.Sprintf("insufficient data for regime detection: need %d, got %d", rd.slowMAPeriod, len(ohlcv)),
			"DetectRegime",
		)
	}

	trend := rd.detectTrend(ohlcv)
	estimate := rd.estimateMeanReversion(ohlcv)
	trend, estimate.Filtered = rd.applyMeanReversionFilter(trend, estimate)
	hmm := rd.estimateRegimeHMM(ohlcv, session)

	volatility := rd.detectVolatility(ohlcv)
	sentiment := rd.calculateSentiment(ohlcv, trend, volatility)

	// Determine final volatility regime based on comparison
	finalVolRegime := volatility
	if len(ohlcv) >= rd.volLookback {
		longTermVol := rd.calculateHistoricalVolatility(ohlcv, rd.volLookback)
		currentVol := rd.calculateHistoricalVolatility(ohlcv, 20)

		if currentVol > longTermVol*1.5 {
			finalVolRegime = "high"
		} else if currentVol < longTermVol*0.7 {
			finalVolRegime = "low"
		} else {
			finalVolRegime = "medium"
		}
	}

	regime := &cdom.MarketRegime{
		Trend:      trend,
		Volatility: finalVolRegime,
		// AD-9：情绪分在这里是**算出来的**（calculateSentiment 总会给值），
		// 所以这里一定是非 nil —— 0 就是「中性」，与「未计算」靠 nil 区分。
		Sentiment: &sentiment,
		Timestamp: time.Now(),
	}

	rd.logger.Info().
		Str("trend", regime.Trend).
		Str("volatility", regime.Volatility).
		Float64("sentiment", sentiment).
		Int("data_points", len(ohlcv)).
		Str("mean_reversion_status", estimate.Status).
		Float64("mean_reversion_half_life_days", estimate.HalfLifeDays).
		Bool("mean_reversion_filtered", estimate.Filtered).
		Strs("mean_reversion_reasons", estimate.Reasons).
		Str("hmm_status", hmm.Status).
		Int("hmm_states", hmm.States).
		Int("hmm_state", hmm.State).
		Float64("hmm_entropy", hmm.Entropy).
		Float64("hmm_persistence", hmm.Persistence).
		Strs("hmm_reasons", hmm.Reasons).
		Msg("detected market regime")

	return &RegimeAssessment{Regime: regime, MeanReversion: estimate, HMM: hmm}, nil
}

// estimateRegimeHMM 在 asOf 之前做一次因果 HMM 在线推断（V-08.P3 的消费点）。
//
// 与 OU 过滤的关键差别：**不改写** `Trend`。V-08.P4 把规则基线定成 HMM 的
// fallback，而 HMM 要成为主判据必须先过 V-08.P5（相对规则基线的 OOS 增益）；
// 该证据今天只有 analytics 的合成夹具（adopted/keep_rules 两态），没有真实
// 行情的 adopted 结论。所以这里做的是「把后验与转移矩阵算出来、带可用性交给
// 读面」，不是「用后验覆盖基线」—— 后者在无证据时上线等于拿仓位做实验。
//
// 失败口径同 V-06.P5：窗口不足 / 不收敛 / 不可识别 / 输入非法 ⇒ 显式
// `unavailable` + 原因，`State=-1`、后验与转移为空，**不填默认后验**。
func (rd *RegimeDetector) estimateRegimeHMM(ohlcv []domain.OHLCV, session *RegimeHMMSession) HMMRegimeEstimate {
	estimate := HMMRegimeEstimate{
		Status:    RegimeEstimateUnavailable,
		Window:    regimeHMMWindow,
		MaxStates: regimeHMMMaxStates,
		State:     -1,
	}
	observations := RegimeObservationsFromBars(ohlcv)
	if len(observations) == 0 {
		estimate.Reasons = []string{"行情不足以构造市场级观测（收益或已实现波动缺失）"}
		return estimate
	}

	asOf := observations[len(observations)-1].At
	var result RegimeEstimate
	if session != nil {
		result = session.Estimate(observations, asOf)
	} else if rd.hmmFilter == nil {
		estimate.Reasons = []string{"HMM 估计器未装配（窗口/状态上界配置非法）"}
		return estimate
	} else {
		result = rd.hmmFilter.Estimate(observations, asOf)
	}
	if !result.Available {
		reason := "估计不可用"
		if result.Unavailable != nil {
			reason = string(result.Unavailable.Code) + ": " + result.Unavailable.Reason
		}
		estimate.Reasons = []string{reason}
		return estimate
	}

	params := result.Parameters
	if params == nil {
		estimate.Reasons = []string{"估计器宣称可用但没有参数（违反估计契约）"}
		return estimate
	}
	estimate.Status = RegimeEstimateOK
	estimate.States = params.States
	estimate.State = params.State
	estimate.Posterior = append([]float64(nil), params.Posterior...)
	estimate.Entropy = params.Entropy
	estimate.Persistence = params.Persistence
	estimate.ExpectedDwellDays = params.ExpectedDwellDays
	if params.State >= 0 && params.State < len(params.Transitions) {
		estimate.Transition = append([]float64(nil), params.Transitions[params.State]...)
	}
	estimate.Observations = params.Provenance.Observations
	estimate.AsOf = params.Provenance.AsOf
	estimate.KitVersion = params.Provenance.KitVersion
	return estimate
}

// applyMeanReversionFilter 是均值回归过滤的**纯函数**（趋势 + 估计 ⇒ 趋势 + 是否改写）。
//
// 只降不升：估计可用且序列在趋势视界内就回归 ⇒ 趋势改报 sideways；估计不可用、
// 或半衰期长于视界 ⇒ 原样保留规则判定（不做「按默认参数过滤」这种半吊子降级）。
//
// 单独拆成纯函数是为了让「估计 → 趋势」这一步可被逐情形验证：regime 的整体输入
// 是多标的拼接序列，端到端用例很难稳定构造出「规则说有趋势、估计说会回归」的夹具，
// 而这一层正是 V-06.P3 的消费语义所在。
func (rd *RegimeDetector) applyMeanReversionFilter(trend string, estimate MeanReversionEstimate) (string, bool) {
	if trend == "sideways" || !estimate.Available() {
		return trend, false
	}
	if rd.slowMAPeriod < 2 || !(estimate.HalfLifeDays > 0) {
		return trend, false
	}
	if estimate.HalfLifeDays > float64(rd.slowMAPeriod)/2 {
		return trend, false
	}
	return "sideways", true
}

// estimateMeanReversion 按标的估 OU 并取横截面中位数（V-06.P3/P5）。
//
// 失败口径（V-06.P5）：任何一个标的估不出来都只是「这个标的不参与中位数」；
// 全军覆没时返回 `RegimeEstimateUnavailable` + 原因列表，**不**填默认 θ、
// **不**复用上一次的结果（本方法无状态，天然不会沿用旧值）。
func (rd *RegimeDetector) estimateMeanReversion(ohlcv []domain.OHLCV) MeanReversionEstimate {
	window := rd.volLookback
	if window <= 0 {
		window = rd.slowMAPeriod
	}
	estimate := MeanReversionEstimate{Status: RegimeEstimateUnavailable, Window: window}
	if window < ouMinSeriesLength {
		estimate.Reasons = []string{fmt.Sprintf(
			"估计窗 %d 个交易日短于 kit process 的最小样本 %d，无法估计 OU", window, ouMinSeriesLength)}
		return estimate
	}

	reversions := make([]float64, 0, 8)
	halfLives := make([]float64, 0, 8)
	failures := make(map[string]int, 4)

	for _, closes := range groupClosesBySymbol(ohlcv) {
		estimate.SymbolsEvaluated++
		if len(closes) > window {
			closes = closes[len(closes)-window:]
		}
		if len(closes) < ouMinSeriesLength {
			failures["样本不足（少于 31 个收盘价）"]++
			continue
		}
		logPrices, ok := logPricesOf(closes)
		if !ok {
			failures["收盘价非正或非有限"]++
			continue
		}
		fit, err := process.FitOU(logPrices, RegimeProcessDt)
		if err != nil {
			failures[describeProcessError(err)]++
			continue
		}
		if diagnostics := fit.Diagnose(); !diagnostics.Usable {
			// 诊断为不可用是「参数能算出来但不能用」—— 与「算不出来」分开计原因，
			// 否则读的人会把「残差还有结构」误读成「样本不够」。
			failures["拟合诊断不可用（残差自相关或半样本不稳定）"]++
			continue
		}
		reversions = append(reversions, fit.MeanReversion)
		halfLives = append(halfLives, math.Ln2/fit.MeanReversion)
	}

	estimate.SymbolsUsable = len(reversions)
	if estimate.SymbolsUsable == 0 {
		estimate.Reasons = failureReasons(failures)
		return estimate
	}
	estimate.Status = RegimeEstimateOK
	estimate.MeanReversion = statistics.Median(reversions)
	estimate.HalfLifeDays = statistics.Median(halfLives)
	return estimate
}

// groupClosesBySymbol 把行情按 symbol 分成收盘价序列，顺序按 symbol 首次出现的顺序。
//
// 顺序必须确定（P1-14）：中位数虽然对顺序不敏感，但原因统计与日志要对拍。
func groupClosesBySymbol(ohlcv []domain.OHLCV) [][]float64 {
	index := make(map[string]int, 8)
	groups := make([][]float64, 0, 8)
	for _, bar := range ohlcv {
		i, ok := index[bar.Symbol]
		if !ok {
			i = len(groups)
			index[bar.Symbol] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], bar.Close)
	}
	return groups
}

// logPricesOf 把收盘价转成对数价；含非正/非有限值时返回 false（kit 会判 ErrInvalidInput）。
func logPricesOf(closes []float64) ([]float64, bool) {
	out := make([]float64, len(closes))
	for i, c := range closes {
		if !(c > 0) || math.IsInf(c, 0) || math.IsNaN(c) {
			return nil, false
		}
		out[i] = math.Log(c)
	}
	return out, true
}

// describeProcessError 把 kit 的哨兵错误翻成可读原因（保持错误分类，不丢原因）。
func describeProcessError(err error) string {
	switch {
	case stdErrors.Is(err, process.ErrInsufficientData):
		return "样本不足（kit 判定）"
	case stdErrors.Is(err, process.ErrNotIdentified):
		return "参数不可识别（单位根 / 无离散度 / 非均值回归）"
	case stdErrors.Is(err, process.ErrInvalidInput):
		return "输入不可用（非有限值或步长非法）"
	default:
		return "估计失败：" + err.Error()
	}
}

// failureReasons 把原因计数折成稳定顺序的文本；计数为 0 的条目不会出现。
func failureReasons(counts map[string]int) []string {
	if len(counts) == 0 {
		return []string{"没有可估计的标的"}
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%s ×%d", k, counts[k]))
	}
	return out
}

// detectTrend determines the trend direction by comparing fast and slow MAs.
//
// DD-10（2026-12-01 修复）：近期斜率过去是**反序**填充（`recentPrices[i] =
// ohlcv[len-1-i]`），OLS 斜率因此整体取反 —— 上行行情交出负斜率，而 bull 分支
// 要求 `slope > 0`，两个方向分支永远进不去，Trend 实际只有 `sideways` 一个取值。
// 现在按时间正序取窗；判据见 `regime_trend_test.go`（单边上涨必 bull、单边下跌必 bear）。
func (rd *RegimeDetector) detectTrend(ohlcv []domain.OHLCV) string {
	if len(ohlcv) < rd.slowMAPeriod {
		return "sideways"
	}

	fastMA := rd.calculateMA(ohlcv, rd.fastMAPeriod)
	slowMA := rd.calculateMA(ohlcv, rd.slowMAPeriod)

	// Calculate MA slope over recent period
	// 最近 20 个收盘价，index 0 = 最早：斜率必须与时间同向，否则与 ratio 的
	// 方向判据互相抵消（DD-10 的根因）。
	window := 20
	if len(ohlcv) < window {
		window = len(ohlcv)
	}
	recentPrices := make([]float64, window)
	for i := 0; i < window; i++ {
		recentPrices[i] = ohlcv[len(ohlcv)-window+i].Close
	}
	slopeMA := rd.calculateSlope(recentPrices)

	ratio := fastMA / slowMA
	tolerance := 0.02 // 2% tolerance for sideways market

	rd.logger.Debug().
		Float64("fast_ma", fastMA).
		Float64("slow_ma", slowMA).
		Float64("ratio", ratio).
		Float64("slope", slopeMA).
		Msg("trend analysis")

	if ratio > 1+tolerance && slopeMA > 0 {
		return "bull"
	} else if ratio < 1-tolerance && slopeMA < 0 {
		return "bear"
	}
	return "sideways"
}

// detectVolatility determines volatility regime by comparing recent vol to historical.
func (rd *RegimeDetector) detectVolatility(ohlcv []domain.OHLCV) string {
	if len(ohlcv) < rd.volLookback {
		return "medium"
	}

	// Calculate 20-day volatility
	recentVol := rd.calculateHistoricalVolatility(ohlcv, 20)

	// Calculate long-term (252-day or available) volatility
	longTermVol := rd.calculateHistoricalVolatility(ohlcv, rd.volLookback)

	if longTermVol == 0 {
		return "medium"
	}

	ratio := recentVol / longTermVol

	rd.logger.Debug().
		Float64("recent_vol", recentVol).
		Float64("long_term_vol", longTermVol).
		Float64("ratio", ratio).
		Msg("volatility analysis")

	if ratio > 1.5 {
		return "high"
	} else if ratio < 0.7 {
		return "low"
	}
	return "medium"
}

// calculateSentiment calculates sentiment score from -1.0 to 1.0.
func (rd *RegimeDetector) calculateSentiment(ohlcv []domain.OHLCV, trend, volatility string) float64 {
	// Base sentiment from trend
	var sentiment float64
	switch trend {
	case "bull":
		sentiment = 0.5
	case "bear":
		sentiment = -0.5
	default:
		sentiment = 0.0
	}

	// Adjust based on momentum (rate of price change)
	momentum := rd.calculateMomentum(ohlcv, 20)
	if momentum > 0.05 { // 5% positive momentum
		sentiment += 0.2
	} else if momentum < -0.05 { // 5% negative momentum
		sentiment -= 0.2
	}

	// Adjust based on volatility
	switch volatility {
	case "high":
		sentiment -= 0.15 // High volatility is slightly bearish
	case "low":
		sentiment += 0.1 // Low volatility is slightly bullish
	}

	// Adjust based on trend strength
	trendStrength := rd.calculateTrendStrength(ohlcv)
	sentiment += trendStrength * 0.3

	// Clamp to [-1.0, 1.0]
	if sentiment > 1.0 {
		sentiment = 1.0
	}
	if sentiment < -1.0 {
		sentiment = -1.0
	}

	return sentiment
}

// calculateMA calculates moving average over the specified period.
func (rd *RegimeDetector) calculateMA(ohlcv []domain.OHLCV, period int) float64 {
	if len(ohlcv) < period {
		period = len(ohlcv)
	}

	sum := 0.0
	startIdx := len(ohlcv) - period
	for i := startIdx; i < len(ohlcv); i++ {
		sum += ohlcv[i].Close
	}
	return sum / float64(period)
}

// calculateSlope calculates the slope of price series using linear regression.
func (rd *RegimeDetector) calculateSlope(prices []float64) float64 {
	if len(prices) < 2 {
		return 0.0
	}

	// Raw OLS slope delegated to pkg/statistics (ODR-013 P1-21).
	// The downstream "normalize by average price" step is strategy-
	// specific and stays here.
	slope := statistics.Slope(prices)

	// Normalize by average price
	avgPrice := statistics.Mean(prices)
	if avgPrice > 0 {
		slope = slope / avgPrice
	}

	return slope
}

// calculateHistoricalVolatility calculates annualized volatility over specified lookback.
func (rd *RegimeDetector) calculateHistoricalVolatility(ohlcv []domain.OHLCV, lookback int) float64 {
	if len(ohlcv) < lookback+1 {
		lookback = len(ohlcv) - 1
	}
	if lookback < 2 {
		return 0.0
	}

	// Calculate returns
	returns := make([]float64, lookback)
	endIdx := len(ohlcv)
	startIdx := endIdx - lookback - 1

	for i := startIdx + 1; i < endIdx; i++ {
		idx := i - startIdx - 1
		if ohlcv[i-1].Close > 0 {
			returns[idx] = math.Log(ohlcv[i].Close / ohlcv[i-1].Close)
		}
	}

	// Calculate standard deviation
	mean := 0.0
	for _, r := range returns {
		mean += r
	}
	mean /= float64(len(returns))

	variance := 0.0
	for _, r := range returns {
		diff := r - mean
		variance += diff * diff
	}
	variance /= float64(len(returns) - 1)

	dailyVol := math.Sqrt(variance)
	annualizedVol := dailyVol * 16.0 // sqrt(252)

	return annualizedVol
}

// calculateMomentum calculates the rate of price change over the period.
func (rd *RegimeDetector) calculateMomentum(ohlcv []domain.OHLCV, period int) float64 {
	if len(ohlcv) < period+1 {
		period = len(ohlcv) - 1
	}
	if period < 1 {
		return 0.0
	}

	currentPrice := ohlcv[len(ohlcv)-1].Close
	oldPrice := ohlcv[len(ohlcv)-1-period].Close

	if oldPrice <= 0 {
		return 0.0
	}

	return (currentPrice - oldPrice) / oldPrice
}

// calculateTrendStrength returns a value from 0 to 1 indicating trend strength.
func (rd *RegimeDetector) calculateTrendStrength(ohlcv []domain.OHLCV) float64 {
	if len(ohlcv) < rd.slowMAPeriod {
		return 0.0
	}

	fastMA := rd.calculateMA(ohlcv, rd.fastMAPeriod)
	slowMA := rd.calculateMA(ohlcv, rd.slowMAPeriod)

	if slowMA <= 0 {
		return 0.0
	}

	// Distance between MAs as percentage of price
	strength := math.Abs(fastMA-slowMA) / slowMA

	// Normalize to 0-1 range (capping at 20% difference)
	if strength > 0.2 {
		strength = 0.2
	}
	strength = strength / 0.2

	return strength
}
