package domain

// 冷静期（cooldown）的持久化形状与端口。
//
// 为什么住在 domain：`pkg/storage` 是适配器，实现的是域层定义的端口；让
// 适配器反向 import `pkg/risk` 才能拿到端口与行形状，会把「存储 → 裁决」的
// 依赖方向拧反。把端口与行形状放在 core-only 形状宿主（`pkg/domain`）后，
// `pkg/risk` 只在其上实现状态机与触发策略，`pkg/storage` 只依赖 domain。

import (
	"context"
	"time"
)

// CooldownReleaseKind 是解除类别（到期 / 人工放行必须分得开）。
type CooldownReleaseKind string

const (
	// CooldownReleaseManual 是人工复核后提前放行（必须带操作人与理由）。
	CooldownReleaseManual CooldownReleaseKind = "release"
	// CooldownReleaseExpired 是窗口自然到期（不是放行，不改变「曾经冷过」这一事实）。
	CooldownReleaseExpired CooldownReleaseKind = "expired"
)

// CooldownRecord 是持久化的一行冷静期状态（读面与恢复的输入）。
type CooldownRecord struct {
	Scope string
	Key   string
	// Active 表示该键此刻仍在冷却。
	Active bool
	// TriggeredAt 是触发时刻（墙钟，留痕用，不参与到期判定）。
	TriggeredAt time.Time
	// TriggerReason 是触发理由（含判据版本与亏损 bps，人读）。
	TriggerReason string
	// UntilTradingDay 是解冻日（**日期锚**，见 pkg/risk/cooldown_persist.go 文件头）。
	UntilTradingDay time.Time
	// LossBps / ThresholdBps / Samples / PolicyVersion 是触发判据的取证。
	LossBps       float64
	ThresholdBps  float64
	Samples       int
	PolicyVersion string
	// LastReleasedAt / By / Reason / Kind 是最近一次解除的留痕（active 时为空）。
	LastReleasedAt    time.Time
	LastReleasedBy    string
	LastReleaseReason string
	LastReleaseKind   CooldownReleaseKind
}

// CooldownTriggerEvent 是一条触发事件（只增）。
type CooldownTriggerEvent struct {
	Scope           string
	Key             string
	Actor           string
	Reason          string
	ObservedAt      time.Time
	TradingDay      time.Time
	UntilTradingDay time.Time
	LossBps         float64
	ThresholdBps    float64
	Samples         int
	PolicyVersion   string
}

// CooldownReleaseEvent 是一条解除事件（只增；kind 区分 release / expired）。
type CooldownReleaseEvent struct {
	Scope  string
	Key    string
	Actor  string
	Reason string
	Kind   CooldownReleaseKind
	At     time.Time
}

// CooldownStore 是冷静期的持久化端口（PG 实现见 `pkg/storage/cooldown.go`）。
//
// 三个方法都必须在**失败时返回错误**：不提供「落库失败就当成功」的后路，
// 否则「重启后冷却丢了」会变成静默行为。
type CooldownStore interface {
	LoadCooldowns(ctx context.Context, scope string) ([]CooldownRecord, error)
	RecordCooldownTrigger(ctx context.Context, event CooldownTriggerEvent) error
	RecordCooldownRelease(ctx context.Context, event CooldownReleaseEvent) error
}
