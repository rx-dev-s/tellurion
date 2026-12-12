package backtest

import "time"

// ListingWindow 是一只股票的「在市区间」：上市之后、摘牌之前。
//
// SVC-CORE-DATA-RETIRE（2026-11-08）：本类型原在 pkg/storage/stocks.go。
// stocks 表随数据面退役后，core 不再从库里读取这段元数据；引擎仍需要
// 「某日是否在市」的判定能力，因此类型留在它真正的使用者这里，数据由
// 调用方注入（SetListingWindows），或在 run 上下文里由 Provider 侧提供。
//
// Delist == nil 表示还没退市（右端开放）。
// List 为零值表示上市日未知 —— 此时不做左端过滤（宁可放宽也不凭空剔除）。
type ListingWindow struct {
	List   time.Time
	Delist *time.Time
}

// IsListed 报告这只票在 date 当天是否还在市。
func (w ListingWindow) IsListed(date time.Time) bool {
	if !w.List.IsZero() && date.Before(w.List) {
		return false // 还没上市
	}
	if w.Delist != nil && date.After(*w.Delist) {
		return false // 已经摘牌
	}
	return true
}

// 票池来源的两个取值（ODR-078 D5），必须与 cmd/analysis 侧
// internal/listingseed.PoolSource* 逐字一致 —— 两处是同一个词表的两个读者，
// 由 listingseed 的护栏用例钉住相等，改词要一起改。
const (
	// PoolSourcePointInTime：每个回放日按真实在市名单过滤（日历接入成功）。
	PoolSourcePointInTime = "point_in_time"
	// PoolSourceCurrent：没拿到日历，票池原样使用 —— 按今天的名单回测历史，
	// 幸存者偏差仍在。
	PoolSourceCurrent = "current"
)

// universeProvenanceFor 把「本 run 实际冻结的票池 + 上市日历种子」折成结果级
// 标注（ODR-078 D5）。
//
// 为什么在这里算而不是在结果收尾处：票池与日历在 run 起点就定死了
// （RunUniverse 冻结之后不再变），标注必须描述**当时那份**输入，不能到收尾时
// 再去读一遍引擎级种子（那可能与 run 期间发生的事脱节）。
//
// 无日历（len(listing)==0）时：pool_source=current + degraded，且 uncovered
// 恒为 0 —— 那不是「全覆盖」，是「未按日历判定」，读方要靠 degraded 区分。
func universeProvenanceFor(listing map[string]ListingWindow, pool []string) *UniverseProvenance {
	prov := &UniverseProvenance{
		PoolSource:   PoolSourcePointInTime,
		UniverseSize: len(pool),
		Windows:      len(listing),
	}
	if len(listing) == 0 {
		prov.PoolSource = PoolSourceCurrent
		prov.Degraded = true
		prov.Reason = "listing windows seed missing; backtest universe stays unfiltered (pool_source=current)"
		return prov
	}
	for _, w := range listing {
		if w.Delist != nil {
			prov.Delisted++
		}
	}
	for _, sym := range pool {
		if _, known := listing[sym]; !known {
			prov.Uncovered++
		}
	}
	return prov
}
