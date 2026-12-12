package metrics

// 结果口径版本（ODR-078 D2 / F2）。
//
// F2 之前，总收益以「首个组合权益点」为分母 —— 首日盈亏会被系统性吃掉；
// F2 起改为以初始资金为基准，只有初始资金缺省（<=0）时才回退首日权益。
// 两种口径产出的数字不可直接比较，因此每次回测必须把「用的是哪一种」显式
// 记为证据，而不是让读者凭 run 时间猜。
const (
	// BasisInitCapital 是 F2 起的默认口径：分母 = 请求里的初始资金。
	BasisInitCapital = "init_capital_v2"
	// BasisFirstEquity 是回退口径：请求没给初始资金（<=0）时，分母 = 首个权益点。
	BasisFirstEquity = "first_equity_fallback_v1"
)

// BasisForInitialCapital 返回本次结果应标注的口径版本。
//
// 判据与 performance.go 里选分母的判据同源（initialCapital <= 0 才回退），
// 不允许在这里另立一套阈值。
func BasisForInitialCapital(initialCapital float64) string {
	if initialCapital <= 0 {
		return BasisFirstEquity
	}
	return BasisInitCapital
}
