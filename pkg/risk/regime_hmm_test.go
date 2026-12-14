package risk

// I-V08.P3 core 腿判据：HMM 在线推断进入生产判定路径。
//
// 本文件钉住三件事：
//  1. `AssessRegime` 真的会算 HMM（不是「能力存在、没有调用方」）：后验、熵、
//     最可能状态与转移读数一齐带出，provenance 的 kit 版本与 go.mod 一致；
//  2. HMM **不改写**规则基线：V-08.P4 把规则定成 fallback，HMM 上位要过
//     V-08.P5 的 OOS 增益门（今天只有合成夹具），所以趋势必须等于「规则 + OU 过滤」；
//  3. 不可用时显式 `unavailable` + 原因，`State=-1`、后验/转移为空，且不沿用
//     上一次的成功后验（同 V-06.P5 的口径）。
//
// 夹具全部确定性构造（正弦 + 分段漂移/波动），不依赖随机数与网络。

import (
	"context"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"tellurion/pkg/domain"
)

// hmmRegimeBars 生成一条「低波动上行 → 高波动下行」的两段式价格路径。
func hmmRegimeBars(symbol string, days int, phase float64) []domain.OHLCV {
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	price := 100.0
	bars := make([]domain.OHLCV, 0, days)
	for i := 0; i < days; i++ {
		drift, vol := 0.0012, 0.0020
		if i >= days/2 {
			drift, vol = -0.0015, 0.0110
		}
		shock := vol * math.Sin(float64(i)*0.9+phase)
		price *= math.Exp(drift + shock)
		bars = append(bars, domain.OHLCV{
			Symbol: symbol,
			Date:   start.AddDate(0, 0, i),
			Open:   price, High: price, Low: price, Close: price, Volume: 1_000_000,
		})
	}
	return bars
}

func hmmRegimeFixture(days int) []domain.OHLCV {
	out := make([]domain.OHLCV, 0, 3*days)
	out = append(out, hmmRegimeBars("600000.SH", days, 0)...)
	out = append(out, hmmRegimeBars("000001.SZ", days, 0.7)...)
	out = append(out, hmmRegimeBars("600519.SH", days, 1.3)...)
	return out
}

func newHMMDetector() *RegimeDetector {
	return NewRegimeDetector(RegimeConfig{FastMAPeriod: 20, SlowMAPeriod: 40, VolLookback: 60}, zerolog.Nop())
}

// TestHMMConsumption：后验 / 熵 / 状态转移进入生产判定结果。
func TestHMMConsumption(t *testing.T) {
	rd := newHMMDetector()
	bars := hmmRegimeFixture(200)

	assessment, err := rd.AssessRegime(context.Background(), bars)
	if err != nil {
		t.Fatalf("AssessRegime: %v", err)
	}
	hmm := assessment.HMM
	if !hmm.Available() {
		t.Fatalf("构造出来的两段式行情必须能给出可用 HMM，实际原因：%v", hmm.Reasons)
	}
	if hmm.States < 1 || hmm.States > regimeHMMMaxStates {
		t.Fatalf("BIC 选出的状态数应在 [1,%d]，实际 %d", regimeHMMMaxStates, hmm.States)
	}
	if len(hmm.Posterior) != hmm.States {
		t.Fatalf("后验长度 %d 与状态数 %d 不一致", len(hmm.Posterior), hmm.States)
	}
	mass := 0.0
	for _, p := range hmm.Posterior {
		mass += p
	}
	if math.Abs(mass-1) > 1e-6 {
		t.Fatalf("后验概率和应为 1，实际 %v", mass)
	}
	if hmm.State < 0 || hmm.State >= hmm.States {
		t.Fatalf("状态下标越界：%d（状态数 %d）", hmm.State, hmm.States)
	}
	for i, p := range hmm.Posterior {
		if p > hmm.Posterior[hmm.State] {
			t.Fatalf("状态 %d 的后验 %v 大于被选中的 %v", i, p, hmm.Posterior[hmm.State])
		}
	}
	if hmm.Entropy < 0 || hmm.Entropy > 1 || math.IsNaN(hmm.Entropy) {
		t.Fatalf("归一化熵必须在 [0,1]，实际 %v", hmm.Entropy)
	}
	if len(hmm.Transition) != hmm.States {
		t.Fatalf("转移行长度 %d 与状态数 %d 不一致", len(hmm.Transition), hmm.States)
	}
	if !(hmm.Persistence > 0 && hmm.Persistence < 1) {
		t.Fatalf("自转移概率应在 (0,1)，实际 %v", hmm.Persistence)
	}
	if math.Abs(hmm.Persistence-hmm.Transition[hmm.State]) > 1e-12 {
		t.Fatalf("Persistence=%v 与转移行对角 %v 不一致", hmm.Persistence, hmm.Transition[hmm.State])
	}
	if !(hmm.ExpectedDwellDays >= 1) || math.IsInf(hmm.ExpectedDwellDays, 0) {
		t.Fatalf("隐含停留天数应 >= 1，实际 %v", hmm.ExpectedDwellDays)
	}
	if hmm.Window != regimeHMMWindow || hmm.Observations != regimeHMMWindow {
		t.Fatalf("窗口口径不符：window=%d observations=%d", hmm.Window, hmm.Observations)
	}
	if hmm.AsOf.IsZero() {
		t.Fatal("HMM 必须带 asOf（推断的基准时点）")
	}
	if pinned := kitVersionFromGoMod(t); hmm.KitVersion != pinned {
		t.Fatalf("HMM provenance 的 kit 版本 %q 与 go.mod 的 %q 不一致", hmm.KitVersion, pinned)
	}

	// 规则基线不得被 HMM 改写：期望趋势 = 「规则判定 + OU 过滤」。
	wantTrend := rd.detectTrend(bars)
	ou := rd.estimateMeanReversion(bars)
	wantTrend, _ = rd.applyMeanReversionFilter(wantTrend, ou)
	if assessment.Regime.Trend != wantTrend {
		t.Fatalf("趋势被 HMM 改写了：got %q, want %q（V-08.P4：HMM 未过 P5 前规则基线不动）",
			assessment.Regime.Trend, wantTrend)
	}

	// 估计器无状态：同一输入两次结果逐位一致。
	again, err := rd.AssessRegime(context.Background(), bars)
	if err != nil {
		t.Fatalf("AssessRegime 第二次: %v", err)
	}
	if !reflect.DeepEqual(hmm, again.HMM) {
		t.Fatal("同一输入两次 HMM 推断必须逐位一致（估计器不得缓存/漂移）")
	}
}

// TestHMMUnavailable：估不出来时必须显式不可用，且不用默认后验、不沿用上一次。
func TestHMMUnavailable(t *testing.T) {
	ctx := context.Background()
	rd := newHMMDetector()

	t.Run("观测不足一个拟合窗", func(t *testing.T) {
		bars := hmmRegimeFixture(40) // 40 天 < 60 天窗口（且前 4 天没有波动维）
		assessment, err := rd.AssessRegime(ctx, bars)
		if err != nil {
			t.Fatalf("HMM 不可用不是错误：规则判定仍然要给，%v", err)
		}
		hmm := assessment.HMM
		if hmm.Available() {
			t.Fatalf("观测不足时不得宣称可用：%+v", hmm)
		}
		if hmm.State != -1 {
			t.Fatalf("不可用时 State 必须是 -1（0 是合法状态号），实际 %d", hmm.State)
		}
		if len(hmm.Posterior) != 0 || len(hmm.Transition) != 0 {
			t.Fatalf("不可用不得携带后验/转移（默认后验），实际 posterior=%v transition=%v",
				hmm.Posterior, hmm.Transition)
		}
		if len(hmm.Reasons) == 0 {
			t.Fatal("不可用必须写原因")
		}
		if assessment.Regime == nil || assessment.Regime.Trend == "" {
			t.Fatal("HMM 不可用时规则基线仍必须给出")
		}
	})

	t.Run("价格非正导致观测为空", func(t *testing.T) {
		bars := hmmRegimeFixture(120)
		for i := range bars {
			bars[i].Close = 0
		}
		assessment, err := rd.AssessRegime(ctx, bars)
		if err != nil {
			t.Fatalf("AssessRegime: %v", err)
		}
		if assessment.HMM.Available() || len(assessment.HMM.Reasons) == 0 {
			t.Fatalf("非正价格必须显式不可用并写原因：%+v", assessment.HMM)
		}
	})

	t.Run("不得沿用上一次的成功后验", func(t *testing.T) {
		good := hmmRegimeFixture(200)
		first, err := rd.AssessRegime(ctx, good)
		if err != nil {
			t.Fatalf("AssessRegime: %v", err)
		}
		if !first.HMM.Available() {
			t.Fatalf("第一次必须可用：%v", first.HMM.Reasons)
		}
		second, err := rd.AssessRegime(ctx, hmmRegimeFixture(40))
		if err != nil {
			t.Fatalf("AssessRegime: %v", err)
		}
		if second.HMM.Available() || len(second.HMM.Posterior) != 0 || second.HMM.State != -1 {
			t.Fatalf("第二次不可用时不得沿用第一次的后验：%+v", second.HMM)
		}
	})
}

// TestHMMSession：生产日循环走的会话按「周期重估 + 固定参数滤波」运行。
func TestHMMSession(t *testing.T) {
	observations := RegimeObservationsFromBars(hmmRegimeFixture(220))
	if len(observations) < regimeHMMWindow+40 {
		t.Fatalf("夹具观测不足：%d", len(observations))
	}

	session := NewRegimeHMMSession()
	if session == nil {
		t.Fatal("NewRegimeHMMSession 不应为 nil（生产常量配置必须可装）")
	}
	availableDays := 0
	var last RegimeEstimate
	for i := regimeHMMWindow - 1; i < len(observations); i++ {
		asOf := observations[i].At
		estimate := session.Estimate(observations[:i+1], asOf)
		if !estimate.Available {
			t.Fatalf("asOf=%s 应可用：%+v", asOf, estimate.Unavailable)
		}
		availableDays++
		last = estimate
	}
	if availableDays == 0 {
		t.Fatal("会话没有产出任何可用推断")
	}
	// 重估频率：每 `step` 个观测一次，必须远少于逐日重估。
	step := regimeHMMWindow / 3
	wantMax := availableDays/step + 1
	if session.Refits() > wantMax {
		t.Fatalf("重估 %d 次超过上限 %d（step=%d，逐日重估会让回测被估计器拖慢）",
			session.Refits(), wantMax, step)
	}
	if session.Refits() == 0 {
		t.Fatal("会话一次都没重估")
	}

	// 同样的输入序列换一个新会话必须逐位一致（确定性，不含随机起点）。
	replay := NewRegimeHMMSession()
	var replayLast RegimeEstimate
	for i := regimeHMMWindow - 1; i < len(observations); i++ {
		replayLast = replay.Estimate(observations[:i+1], observations[i].At)
	}
	if !reflect.DeepEqual(last, replayLast) {
		t.Fatal("同一输入序列两个会话的推断必须逐位一致")
	}

	// 观测不足时仍走同一条不可用口径（不拟合、不给默认后验）。
	short := NewRegimeHMMSession()
	estimate := short.Estimate(observations[:regimeHMMWindow-1], observations[regimeHMMWindow-2].At)
	if estimate.Available || estimate.Parameters != nil {
		t.Fatalf("观测不足必须不可用且无参数：%+v", estimate)
	}
	if short.Refits() != 0 {
		t.Fatalf("不可用时不得产生重估，实际 %d 次", short.Refits())
	}
}

// TestHMMObservationsCausal：市场级观测只依赖当日及以前（追加未来不改历史）。
func TestHMMObservationsCausal(t *testing.T) {
	bars := hmmRegimeFixture(120)
	full := RegimeObservationsFromBars(bars)
	if len(full) == 0 {
		t.Fatal("夹具必须能构造出观测")
	}

	cutoff := bars[len(bars)/2].Date
	prefixBars := make([]domain.OHLCV, 0, len(bars))
	for _, bar := range bars {
		if bar.Date.After(cutoff) {
			continue
		}
		prefixBars = append(prefixBars, bar)
	}
	prefix := RegimeObservationsFromBars(prefixBars)
	if len(prefix) == 0 {
		t.Fatal("截断后的行情也必须能构造出观测")
	}

	want := make([]RegimeObservation, 0, len(prefix))
	for _, observation := range full {
		if observation.At.After(cutoff) {
			break
		}
		want = append(want, observation)
	}
	if !reflect.DeepEqual(prefix, want) {
		t.Fatalf("截断行情的观测与全量观测的历史前缀不一致（用了未来数据）\nprefix=%+v\nwant=%+v",
			prefix, want)
	}

	// 同一 asOf 上，追加未来观测不改变 HMM 推断。
	filter, err := NewRegimeFilter(RegimeFilterConfig{Window: 40, MaxStates: 2})
	if err != nil {
		t.Fatalf("NewRegimeFilter: %v", err)
	}
	asOf := full[len(full)-20].At
	before := filter.Estimate(full[:len(full)-19], asOf)
	after := filter.Estimate(full, asOf)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("追加未来观测改变了 asOf 的 HMM 推断（滤波不是因果的）")
	}
}
