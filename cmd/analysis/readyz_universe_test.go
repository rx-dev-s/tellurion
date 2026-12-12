package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"tellurion/pkg/backtest"
)

// F5-a（ODR-078 D5）：上市窗口种子缺失必须在就绪探针里显式可见。
//
// 只有启动日志的话，运维/告警面看到的仍是 "ready"，而回测 universe 已经
// 退化为请求票池（不按日在市过滤）。判据：
//   - 未装配引擎 / 未注入种子 → "unavailable: ...unfiltered..."（不是 ok）；
//   - 注入种子后 → "ok"；
//   - 检查回调本身没接线 → "unavailable"，不静默当可用。
func TestListingUniverseCheck_F5(t *testing.T) {
	assert.Equal(t, "unavailable: not wired", degradedCheck(nil, "not wired"))

	ok, reason := listingUniverseCheck(nil)()
	assert.False(t, ok)
	assert.Contains(t, reason, "engine not assembled")

	eng := &backtest.Engine{}
	ok, reason = listingUniverseCheck(eng)()
	assert.False(t, ok, "empty listing windows must not report ok")
	assert.Contains(t, reason, "unfiltered")

	eng.SetListingWindows(map[string]backtest.ListingWindow{
		"600000.SH": {List: time.Date(1999, 11, 10, 0, 0, 0, 0, time.UTC)},
	})
	ok, reason = listingUniverseCheck(eng)()
	assert.True(t, ok, reason)
}
