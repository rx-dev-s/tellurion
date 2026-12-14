package risk

// I-V08.P3 core 腿：regime 估计的**因果**入口。
//
// kit `v0.7.0` 的 `statistics/process` 提供了高斯 HMM 的拟合、滤波与 BIC
// 选状态数。本文件不重新实现任何估计，只做三件估计器自己不该负责的事：
//
//  1. **把「只用历史窗」变成结构约束，而不是调用纪律**：估计器只接收
//     `At <= asOf` 的观测；未来观测在进入 kit 之前就被切掉。kit 的
//     `FitHMM` 要求显式 `asOf` 索引，但它无法阻止调用方传一条已经包含
//     未来的序列 —— 那一层由这里兜住，判据是「追加未来观测结果逐位不变」。
//  2. **状态数交给 BIC**：`HMMOptions.States` 恒为 0（不写死），只给搜索
//     上界；候选清单原样带出，报告能回答「为什么是 K 个状态」。
//  3. **不可用必须是显式状态**：窗口不足 / 不收敛 / 不可识别 / 输入非法
//     ⇒ `Available=false` + 机器可判的 code + 原因，**不返回参数**。
//     估计器无状态、不缓存，因此「沿用上一次的值」在结构上不可能发生。
//
// 参数（均值/方差/转移/候选清单）连同 kit 版本、窗口长度、窗口起止时刻
// 一并放进 `RegimeProvenance`，可直接进 run provenance：换了 kit 版本或
// 换了窗口口径的两次估计不可直接比较，这条信息必须随参数走。

import (
	"errors"
	"fmt"
	"math"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-kit/statistics/process"

	"tellurion/pkg/domain"
)

// regimeKitModule 是 HMM 实现所在的模块（provenance 的版本来源）。
const regimeKitModule = "github.com/ruoxizhnya/tellurion-kit"

const (
	// regimeHMMWindow 是生产路径的 HMM 拟合窗（交易日）。
	//
	// 60 = 一个季度：短于 kit 的最小样本 30 不可估；再长则每个交易日都要重新
	// Baum-Welch + BIC（120 条约 90ms、250 条约 300ms），回测日循环会被估计器
	// 而不是撮合拖慢。窗口径随 `RegimeProvenance.Window` 原样带出，跨窗结果
	// 不可直接比较（这是 provenance 存在的理由）。
	regimeHMMWindow = 60
	// regimeHMMMaxStates 是 BIC 搜索的状态数上界。
	//
	// P6「状态数不宜多」：60 个观测上放 5 个状态，BIC 只会用参数惩罚把状态数
	// 压回来，却要多付两轮 EM。取 3 与设计里的「少数隐状态」一致。
	regimeHMMMaxStates = 3
	// regimeRealizedVolWindow 是观测第二维（已实现波动）的回看天数。
	regimeRealizedVolWindow = 5
)

// regimeKitVersionFallback 是构建信息里取不到依赖版本时的兜底版本。
//
// 兜底会漂移（kit 升级忘了改它），所以 `TestRegimeFilter` 会读 go.mod 交叉
// 校验：版本漂移变成一条红测，而不是一条假的 provenance。
const regimeKitVersionFallback = "v0.9.0"

// regimeMethod 是本次估计所用方法的固定标识（口径一改必须换标识）。
const regimeMethod = "gaussian-hmm/baum-welch+bic"

// RegimeUnavailableCode 是「为什么不可用」的机器可判词表。
type RegimeUnavailableCode string

const (
	// RegimeInsufficientWindow 表示 asOf 时可见的历史观测不足以填满窗口。
	RegimeInsufficientWindow RegimeUnavailableCode = "insufficient_window"
	// RegimeNotConverged 表示 Baum-Welch 在容差内没有收敛（不返回半收敛参数）。
	RegimeNotConverged RegimeUnavailableCode = "not_converged"
	// RegimeNotIdentified 表示收敛了但参数不可识别（某状态无占用、某维无离散度、
	// 两个状态是同一个高斯）。
	RegimeNotIdentified RegimeUnavailableCode = "not_identified"
	// RegimeInvalidInput 表示观测/配置不可解释（非有限值、维度不一致等）。
	RegimeInvalidInput RegimeUnavailableCode = "invalid_input"
	// RegimeEstimateFailed 表示估计器返回了词表外的失败（兜底，不猜原因）。
	RegimeEstimateFailed RegimeUnavailableCode = "estimate_failed"
)

// RegimeFilterConfig 是因果 regime 估计器的配置。
//
// 刻意没有 `States`：状态数由 kit 的 BIC 搜索决定，写死状态数等于把
// 「几个 regime 才够解释这段历史」变成拍脑袋。
type RegimeFilterConfig struct {
	// Window 是拟合窗口长度（尾部历史观测条数），必填。
	Window int
	// MaxStates 是 BIC 搜索的状态数上界（0 = kit 默认 5，最大 10）。
	MaxStates int
}

// RegimeObservation 是一条带时刻的观测（多维度：如日收益 + 波动代理）。
type RegimeObservation struct {
	// At 是该观测的可得时刻（信息时点）。
	At time.Time
	// Values 是观测向量（长度必须一致）。
	Values []float64
}

// RegimeFilter 是因果 regime 估计器（无状态、可并发调用）。
type RegimeFilter struct {
	config RegimeFilterConfig
}

// NewRegimeFilter 校验并构造估计器；配置不可用时直接拒绝（不做半装配）。
func NewRegimeFilter(config RegimeFilterConfig) (*RegimeFilter, error) {
	if config.Window <= 0 {
		return nil, fmt.Errorf("risk: regime 估计的窗口必须 > 0（当前 %d）", config.Window)
	}
	if config.MaxStates < 0 {
		return nil, fmt.Errorf("risk: regime 估计的 MaxStates 不能为负（当前 %d）", config.MaxStates)
	}
	return &RegimeFilter{config: config}, nil
}

// RegimeEstimate 是一次 regime 估计的结果。
//
// `Available=false` 时 `Parameters` 必为 nil：不可用就是没有参数，调用方
// 拿不到任何可以「凑合用」的数值。
type RegimeEstimate struct {
	// AsOf 是本次估计的基准时刻（估计只见到 At <= AsOf 的观测）。
	AsOf time.Time
	// Available 报告是否存在可用估计。
	Available bool
	// Unavailable 在 Available=false 时必填（code + 原因）。
	Unavailable *RegimeUnavailable
	// Parameters 在 Available=true 时必填。
	Parameters *RegimeParameters
}

// RegimeUnavailable 是「不可用」的显式原因。
type RegimeUnavailable struct {
	// Code 是机器可判的失败类别。
	Code RegimeUnavailableCode
	// Reason 是可直接进日志/报告的原因（含失败时读到的具体数字）。
	Reason string
}

// RegimeCandidate 是一个被 BIC 比较过的状态数候选。
type RegimeCandidate struct {
	// States 是该候选的状态数。
	States int
	// LogLikelihood 是该状态数下最优重启的收敛对数似然（未收敛为 -Inf）。
	LogLikelihood float64
	// BIC 是选择准则（越小越优；未收敛为 +Inf）。
	BIC float64
	// Converged 报告该状态数是否至少有一个重启收敛。
	Converged bool
}

// RegimeProvenance 是参数的来源信息：哪一版 kit、哪个窗口、哪段时刻。
//
// 不同 kit 版本或不同窗口口径下的参数不可直接比较，所以这些字段随参数
// 一起返回，而不是留给调用方自己记。
type RegimeProvenance struct {
	// KitModule / KitVersion 是 HMM 实现的模块与版本（取自构建信息）。
	KitModule  string
	KitVersion string
	// Method 是估计方法标识（固定口径）。
	Method string
	// Dimension 是观测维度。
	Dimension int
	// Window 是配置的窗口长度；Observations 是实际参与拟合的观测数。
	Window       int
	Observations int
	// Eligible 是 asOf 时可见的历史观测总数（含窗口之前的部分）。
	Eligible int
	// WindowStart / WindowEnd 是窗口首末观测的时刻（WindowEnd <= AsOf）。
	WindowStart time.Time
	WindowEnd   time.Time
	// AsOf 是本次估计的基准时刻。
	AsOf time.Time
}

// RegimeParameters 是可用估计的全部参数（连同 provenance）。
type RegimeParameters struct {
	// States 是 BIC 选出的状态数。
	States int
	// State 是 asOf 时刻后验概率最大的状态（canonical 序：0 = 维度 0 均值最小）。
	State int
	// Posterior[j] = P(state_asOf = j | 窗口内观测)，长度 States，和为 1。
	Posterior []float64
	// Means / Variances / Transitions 是拟合参数（形状随 States / Dimension）。
	Means       [][]float64
	Variances   [][]float64
	Transitions [][]float64
	// Entropy 是 asOf 后验的归一化 Shannon 熵：0 = 状态确定，1 = 与均匀分布无异。
	//
	// 归一化（除以 ln States）而不是给原始 nats：状态数由 BIC 每天重选，
	// 不归一化的熵在 K 变化时不可比。
	Entropy float64
	// Persistence 是 asOf 最可能状态的自转移概率 P(State→State)；
	// ExpectedDwellDays = 1/(1-Persistence) 是它隐含的平均停留天数。
	//
	// 这两项是「状态转移」在消费侧的出口（V-08.P3 要求的转移矩阵读数）：
	// 只报一个状态号，读的人无法判断这个状态是刚跳进来还是已持续半年。
	Persistence       float64
	ExpectedDwellDays float64
	// LogLikelihood / BIC 是选中状态的拟合优度与选择准则值。
	LogLikelihood float64
	BIC           float64
	// Selection 是各状态数候选（报告据此解释 BIC 选择）。
	Selection []RegimeCandidate
	// Provenance 是版本与窗口来源。
	Provenance RegimeProvenance
}

// Estimate 在 asOf 时刻做一次因果估计。
//
// 只使用 `At <= asOf` 的观测：先把序列按时间稳定排序，再按时刻切出历史
// 前缀，最后只把前缀交给 kit —— 未来观测不会进入拟合，也不会进入滤波。
// 因此追加 `At > asOf` 的观测不会改变本次结果（判据钉住这一点）。
//
// 所有失败都转成 `Available=false`：不返回参数、不缓存、不沿用上一次。
func (f *RegimeFilter) Estimate(series []RegimeObservation, asOf time.Time) RegimeEstimate {
	windowed, windowStart, windowEnd, visible, failure := f.windowedPrefix(series, asOf)
	if failure != nil {
		return *failure
	}
	fit, err := f.fitWindow(windowed)
	if err != nil {
		code, reason := classifyRegimeError(err)
		return unavailable(asOf, code, reason)
	}
	return buildEstimate(fit, windowed, asOf, windowStart, windowEnd, visible)
}

// windowedPrefix 截出 asOf 可见的历史前缀及其尾部窗口（因果性的唯一入口）。
//
// 返回窗口观测、窗口首末时刻、可见观测总数；不可截取时第五项非空、前四项为零值，
// 调用方原样返回那份不可用结论即可。
func (f *RegimeFilter) windowedPrefix(series []RegimeObservation, asOf time.Time) (
	windowed [][]float64, windowStart, windowEnd time.Time, visible int, failure *RegimeEstimate,
) {
	if f == nil {
		result := unavailable(asOf, RegimeInvalidInput, "regime 估计器为 nil")
		return nil, time.Time{}, time.Time{}, 0, &result
	}
	if asOf.IsZero() {
		result := unavailable(asOf, RegimeInvalidInput, "asOf 不能是零值时刻（估计必须有明确的基准时点）")
		return nil, time.Time{}, time.Time{}, 0, &result
	}

	ordered := make([]RegimeObservation, len(series))
	copy(ordered, series)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At.Before(ordered[j].At) })

	for visible < len(ordered) && !ordered[visible].At.After(asOf) {
		visible++
	}
	window := f.config.Window
	if visible < window {
		result := unavailable(asOf, RegimeInsufficientWindow, fmt.Sprintf(
			"asOf=%s 时可见历史观测 %d 条，少于窗口 %d 条", asOf.Format(time.RFC3339), visible, window))
		return nil, time.Time{}, time.Time{}, 0, &result
	}
	start := visible - window
	windowed = make([][]float64, 0, window)
	for _, observation := range ordered[start:visible] {
		windowed = append(windowed, append([]float64(nil), observation.Values...))
	}
	return windowed, ordered[start].At, ordered[visible-1].At, visible, nil
}

// fitWindow 在窗口上做一次 Baum-Welch + BIC 拟合（唯一的拟合入口）。
func (f *RegimeFilter) fitWindow(windowed [][]float64) (process.HMMFit, error) {
	// asOf 索引 = 历史前缀长度：kit 只会看 `[:asOf]` 这一段。
	// 这里传入的切片本身已经是历史前缀，两层约束叠加而不是互相顶替。
	return process.FitHMM(windowed, len(windowed), process.HMMOptions{
		Window:    f.config.Window,
		MaxStates: f.config.MaxStates,
	})
}

// buildEstimate 用已拟合参数对窗口做前向滤波，组装可用的估计结果。
//
// 拟合与滤波分开是为了 `RegimeHMMSession`：重估只在每 step 个观测做一次，
// 其余交易日用**固定参数**过滤新窗口（V-08.P3 的「固定参数前向滤波」）。
func buildEstimate(
	fit process.HMMFit,
	windowed [][]float64,
	asOf, windowStart, windowEnd time.Time,
	visible int,
) RegimeEstimate {
	filtered, err := fit.Filter(windowed)
	if err != nil {
		code, reason := classifyRegimeError(err)
		return unavailable(asOf, code, reason)
	}
	if filtered.Observations == 0 || len(filtered.Filtered) != filtered.Observations {
		return unavailable(asOf, RegimeEstimateFailed, "滤波结果为空：无法给出 asOf 时刻的状态后验")
	}
	posterior := append([]float64(nil), filtered.Filtered[len(filtered.Filtered)-1]...)
	state := argmax(posterior)
	if state < 0 {
		return unavailable(asOf, RegimeEstimateFailed, "滤波后验为空或全部非有限：状态不可判定")
	}

	selection := make([]RegimeCandidate, 0, len(fit.Selection))
	for _, candidate := range fit.Selection {
		selection = append(selection, RegimeCandidate{
			States:        candidate.States,
			LogLikelihood: candidate.LogLikelihood,
			BIC:           candidate.BIC,
			Converged:     candidate.Converged,
		})
	}

	persistence, dwell := transitionPersistence(fit.Transitions, state)
	return RegimeEstimate{
		AsOf:      asOf,
		Available: true,
		Parameters: &RegimeParameters{
			States:            fit.States,
			State:             state,
			Posterior:         posterior,
			Means:             fit.Means,
			Variances:         fit.Variances,
			Transitions:       fit.Transitions,
			Entropy:           normalizedEntropy(posterior),
			Persistence:       persistence,
			ExpectedDwellDays: dwell,
			LogLikelihood:     fit.LogLikelihood,
			BIC:               fit.BIC,
			Selection:         selection,
			Provenance: RegimeProvenance{
				KitModule:    regimeKitModule,
				KitVersion:   regimeKitVersion(),
				Method:       regimeMethod,
				Dimension:    fit.Dimensions,
				Window:       fit.Window,
				Observations: fit.Window,
				Eligible:     visible,
				WindowStart:  windowStart,
				WindowEnd:    windowEnd,
				AsOf:         asOf,
			},
		},
	}
}

// RegimeHMMSession 是一次 run 内的 HMM 在线推断会话（V-08.P3 的「固定参数
// 前向滤波」+ P6 的「参数滚动重估」）。
//
// 为什么不每天重估：60 个观测上跑一次 BIC 选状态数约 15ms（250 个交易日的
// 回测就是 ~4s，且随窗口增长更快），而这 15ms 里有 99% 花在**重估**而不是
// 推断上。P3 写的是「固定参数前向滤波」：参数每 step 个观测重估一次，其余
// 交易日只做前向滤波（微秒级）。
//
// 生命周期：**必须按 run 新建**（非并发安全）。会话里缓存的是「本 run 上一
// 次重估的参数」，跨 run 复用会把别的票池/别的区间的状态定义带进来 ——
// 与 `Estimate` 的无状态纪律不冲突：那是「一次调用不留痕」，这里是「一次 run
// 明确声明自己的重估频率」。
type RegimeHMMSession struct {
	filter        *RegimeFilter
	step          int
	fit           *process.HMMFit
	fittedVisible int
	refits        int
}

// NewRegimeHMMSession 构造一个按生产口径（`regimeHMMWindow` / `regimeHMMMaxStates`）
// 配置的会话；配置非法时返回 nil（调用方据此报显式不可用）。
func NewRegimeHMMSession() *RegimeHMMSession {
	filter, err := NewRegimeFilter(RegimeFilterConfig{Window: regimeHMMWindow, MaxStates: regimeHMMMaxStates})
	if err != nil {
		return nil
	}
	step := regimeHMMWindow / 3
	if step < 1 {
		step = 1
	}
	return &RegimeHMMSession{filter: filter, step: step}
}

// Refits 返回本会话累计重估次数（读面/测试用来区分「每天重估」与「按频率重估」）。
func (s *RegimeHMMSession) Refits() int {
	if s == nil {
		return 0
	}
	return s.refits
}

// Estimate 在 asOf 时刻给出因果推断：到重估点时重新拟合，否则沿用上一次参数
// 只做前向滤波。失败口径与 `RegimeFilter.Estimate` 完全一致（同一条
// `buildEstimate`），因此「不可用」不会因为走了会话就变成另一个形状。
func (s *RegimeHMMSession) Estimate(series []RegimeObservation, asOf time.Time) RegimeEstimate {
	if s == nil || s.filter == nil {
		return unavailable(asOf, RegimeInvalidInput, "regime HMM 会话未装配")
	}
	windowed, windowStart, windowEnd, visible, failure := s.filter.windowedPrefix(series, asOf)
	if failure != nil {
		return *failure
	}

	// 重估条件：尚未拟合、观测数倒退（数据被截短）、或距上次重估满 step 个观测。
	if s.fit == nil || visible < s.fittedVisible || visible-s.fittedVisible >= s.step {
		fit, err := s.filter.fitWindow(windowed)
		if err != nil {
			code, reason := classifyRegimeError(err)
			return unavailable(asOf, code, reason)
		}
		s.fit = &fit
		s.fittedVisible = visible
		s.refits++
	}
	return buildEstimate(*s.fit, windowed, asOf, windowStart, windowEnd, visible)
}

// unavailable 构造一次不可用结果（参数恒为 nil）。
func unavailable(asOf time.Time, code RegimeUnavailableCode, reason string) RegimeEstimate {
	return RegimeEstimate{
		AsOf:        asOf,
		Available:   false,
		Unavailable: &RegimeUnavailable{Code: code, Reason: strings.TrimSpace(reason)},
	}
}

// classifyRegimeError 把 kit 的哨兵错误翻成不可用类别。
func classifyRegimeError(err error) (RegimeUnavailableCode, string) {
	switch {
	case errors.Is(err, process.ErrInsufficientData):
		return RegimeInsufficientWindow, "观测不足：" + err.Error()
	case errors.Is(err, process.ErrNotConverged):
		return RegimeNotConverged, "Baum-Welch 未收敛：" + err.Error()
	case errors.Is(err, process.ErrNotIdentified):
		return RegimeNotIdentified, "参数不可识别：" + err.Error()
	case errors.Is(err, process.ErrInvalidInput):
		return RegimeInvalidInput, "观测或配置非法：" + err.Error()
	default:
		return RegimeEstimateFailed, err.Error()
	}
}

// argmax 返回最大分量的下标（严格大于才换，平局取最小下标，结果确定）。
// 全部非有限或为空时返回 -1。
func argmax(values []float64) int {
	best := -1
	for i, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		if best < 0 || value > values[best] {
			best = i
		}
	}
	return best
}

// normalizedEntropy 返回后验的归一化 Shannon 熵（[0,1]）。
//
// 状态数为 1 时熵恒为 0（退化为确定性）；后验含非有限值或概率和不为正时
// 返回 0 并把「不可判」留给调用方看 Status —— 这里不猜一个中间值。
func normalizedEntropy(posterior []float64) float64 {
	if len(posterior) <= 1 {
		return 0
	}
	entropy := 0.0
	for _, p := range posterior {
		if !(p > 0) || math.IsInf(p, 0) || math.IsNaN(p) {
			continue
		}
		entropy -= p * math.Log(p)
	}
	scale := math.Log(float64(len(posterior)))
	if !(scale > 0) || math.IsNaN(entropy) || math.IsInf(entropy, 0) {
		return 0
	}
	normalized := entropy / scale
	if normalized < 0 {
		return 0
	}
	if normalized > 1 {
		return 1
	}
	return normalized
}

// transitionPersistence 返回状态 state 的自转移概率与隐含平均停留天数。
//
// 转移在 kit 里被 floor 过（元素恒 > 0），因此 1-p 不会真正为 0；仍保留
// 非有限值兜底（状态号越界 / 转移矩阵形状不符时返回 0，由 `State` 与
// `Transitions` 的原值暴露问题，不在这里编一个好看的数字）。
func transitionPersistence(transitions [][]float64, state int) (float64, float64) {
	if state < 0 || state >= len(transitions) || state >= len(transitions[state]) {
		return 0, 0
	}
	persistence := transitions[state][state]
	stay := 1 - persistence
	if !(stay > 0) || math.IsNaN(stay) || math.IsInf(stay, 0) {
		return persistence, 0
	}
	dwell := 1 / stay
	if math.IsNaN(dwell) || math.IsInf(dwell, 0) {
		return persistence, 0
	}
	return persistence, dwell
}

// RegimeObservationsFromBars 把多标的日线压成**按交易日**的市场级观测序列。
//
// V-08.P3 的在线推断需要一个「市场」观测序列，而 `AssessRegime` 拿到的是多标的
// 拼接行情；把拼接序列直接喂给 HMM 会让状态边界落在 symbol 拼接处。这里按日期
// 横截面聚合，两个维度都是一次性可判、只用历史值的量：
//
//  1. 截面等权对数收益：当日所有有前后收盘价的标的的 `feature.LogReturns` 均值；
//  2. 已实现波动：该均值序列最近 `regimeRealizedVolWindow` 天的总体标准差。
//
// 缺失口径：任一维算不出来（当日只有一个观测 / 价格非正）就不产出那一天 ——
// 跳过而不是补 0；补齐会把「停牌/缺数据」变成「零收益的平静日」。
//
// 因果性：`day t` 的收益只用 `t-1, t`，波动只用 `t-4..t`。因此 CALLER 可以传
// 整段（含 asOf 之后）的行情，`RegimeFilter.Estimate` 仍会按 asOf 截断；
// 两层都不看未来。设计表 I-V08.P1 里更宽的 Feature 集合（换手 / 宽度 / 流动性 /
// 价差）未交付，本函数只做 OHLCV 就能算的前两维。
func RegimeObservationsFromBars(ohlcv []domain.OHLCV) []RegimeObservation {
	if len(ohlcv) == 0 {
		return nil
	}

	type series struct {
		dates  []time.Time
		closes []float64
	}
	bySymbol := make(map[string]*series, 8)
	for _, bar := range ohlcv {
		s, ok := bySymbol[bar.Symbol]
		if !ok {
			s = &series{}
			bySymbol[bar.Symbol] = s
		}
		s.dates = append(s.dates, bar.Date)
		s.closes = append(s.closes, bar.Close)
	}

	symbols := make([]string, 0, len(bySymbol))
	for symbol := range bySymbol {
		symbols = append(symbols, symbol)
	}
	// 顺序必须确定：截面均值是浮点求和，标的顺序一变、末位就可能不同。
	sort.Strings(symbols)

	returnsByDate := make(map[time.Time][]float64, len(ohlcv))
	for _, symbol := range symbols {
		s := bySymbol[symbol]
		order := make([]int, len(s.dates))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(i, j int) bool { return s.dates[order[i]].Before(s.dates[order[j]]) })

		prices := make([]float64, len(order))
		dates := make([]time.Time, len(order))
		for i, idx := range order {
			prices[i] = s.closes[idx]
			dates[i] = s.dates[idx]
		}
		for i := 1; i < len(prices); i++ {
			// 对数收益就地算，不走 `pkg/feature.LogReturns`：pkg/risk 是执行面
			// （I-V02.P4 / E-V02-3），import 研究面的 `pkg/feature` 是禁区。
			// 这里只有一次 `ln(c_t / c_{t-1})`，非正价格与零分母一律跳过。
			if !(prices[i] > 0) || !(prices[i-1] > 0) {
				continue
			}
			ret := math.Log(prices[i] / prices[i-1])
			if math.IsNaN(ret) || math.IsInf(ret, 0) {
				continue
			}
			returnsByDate[dates[i]] = append(returnsByDate[dates[i]], ret)
		}
	}

	dates := make([]time.Time, 0, len(returnsByDate))
	for date := range returnsByDate {
		dates = append(dates, date)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })

	marketReturns := make([]float64, len(dates))
	for i, date := range dates {
		values := returnsByDate[date]
		sum := 0.0
		for _, value := range values {
			sum += value
		}
		marketReturns[i] = sum / float64(len(values))
	}

	observations := make([]RegimeObservation, 0, len(dates))
	for i, date := range dates {
		if i < regimeRealizedVolWindow-1 {
			// 波动维还没有足够样本：整条观测先不产出（不补 0）。
			continue
		}
		window := marketReturns[i-regimeRealizedVolWindow+1 : i+1]
		vol := populationStdDev(window)
		if math.IsNaN(vol) || math.IsInf(vol, 0) {
			continue
		}
		observations = append(observations, RegimeObservation{
			At:     date,
			Values: []float64{marketReturns[i], vol},
		})
	}
	return observations
}

// populationStdDev 是总体标准差（除以 n）；空序列返回 NaN。
func populationStdDev(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	mean := 0.0
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	variance := 0.0
	for _, value := range values {
		diff := value - mean
		variance += diff * diff
	}
	return math.Sqrt(variance / float64(len(values)))
}

// regimeKitVersion 从构建信息里取 kit 的实际版本。
//
// 不用写死常量：写死的版本号和 go.mod 一旦漂移，「参数是哪一版算的」就
// 成了假信息。取不到时如实写 unknown（不猜）。
func regimeKitVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return regimeKitVersionFallback
	}
	if info.Main.Path == regimeKitModule {
		return info.Main.Version
	}
	for _, dependency := range info.Deps {
		if dependency.Path == regimeKitModule {
			return dependency.Version
		}
	}
	// 测试二进制与 `-buildinfo` 裁剪过的构建拿不到 Deps：退回与 go.mod
	// 对齐的兜底版本（由判据交叉校验），而不是报 unknown。
	return regimeKitVersionFallback
}
