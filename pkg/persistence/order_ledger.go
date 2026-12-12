package persistence

// F9（ODR-078 D8）：订单账本端口与事件形状。
//
// 在此之前订单只有进程内 FIFO 缓存（ExecutionHandler.orders），重启即丢、
// 也无法与 broker 侧状态做独立对账。本文件定义**只追加**的账本端口：
//
//   - 每次下单 / unknown 后查单恢复 / 紧急清仓 / 对账观测都追加一条事件，
//     不更新、不删除（审计要的是「当时看到什么」，不是「最后覆盖成什么」）；
//   - 主键是数据库自增 id，业务键 `ClientOrderID` 建普通索引；
//   - 对账按 `ClientOrderID` 逐条 `GetOrder` 拉 broker 侧现状，与账本最新
//     状态比较，不一致才追加一条 `reconciled` 事件 —— 对账本身不假冒成交。
//
// 为什么住在 pkg/persistence 而不是 pkg/trading：pkg/storage 要实现这个端口，
// 而 pkg/trading → pkg/strategy → pkg/storage 已构成依赖链（paper session 用了
// strategy）；把端口放在 pkg/trading 会形成 import cycle。pkg/persistence 是
// 行形状叶子包（只依赖 pkg/risk），storage 与 cmd/analysis 都能引用。

import (
	"context"
	"time"
)

// OrderLedger 是订单账本端口（生产实现：pkg/storage.PostgresOrderLedger）。
type OrderLedger interface {
	// AppendOrderEvent 追加一条订单账本事件。
	AppendOrderEvent(ctx context.Context, ev OrderLedgerEvent) error
	// ListLatestOrders 返回每个 client_order_id 的最新事件（按 as_of 倒序）。
	ListLatestOrders(ctx context.Context, limit int) ([]OrderLedgerEvent, error)
}

// 账本事件类型。写成常量而不是自由文本，读面与测试共用同一词表。
const (
	// OrderLedgerEventSubmitted：订单已报送 broker（成功或已受理）。
	OrderLedgerEventSubmitted = "submitted"
	// OrderLedgerEventRecovered：提交结果 unknown 后按幂等键查到的旧单。
	OrderLedgerEventRecovered = "unknown_recovered"
	// OrderLedgerEventEmergencyFlatten：紧急清仓成功卖出的单。
	OrderLedgerEventEmergencyFlatten = "emergency_flatten"
	// OrderLedgerEventReconciled：对账发现账本与 broker 状态不一致时的观测。
	OrderLedgerEventReconciled = "reconciled"
)

// 账本事件来源。与事件类型分开：同一个来源可以产出多种事件。
const (
	OrderLedgerSourceManual           = "manual"
	OrderLedgerSourceEmergencyFlatten = "emergency_flatten"
	OrderLedgerSourceReconcile        = "reconcile"
)

// OrderLedgerEvent 是订单账本的一条追加事件。
//
// 字段只装「订单意图 + 观测结果」，不装策略/研究语义——那些属于
// quant.decision_ledger（pkg/decision），两张表不互相顶替。
type OrderLedgerEvent struct {
	// ClientOrderID 是订单意图幂等键，也是 broker 的查单键。
	ClientOrderID string `json:"client_order_id"`
	// EventType 取 OrderLedgerEvent* 常量。
	EventType string `json:"event_type"`
	// DecisionID 是该订单引用的决策（手工单必填，见 createOrder）。
	DecisionID string  `json:"decision_id,omitempty"`
	Symbol     string  `json:"symbol"`
	Direction  string  `json:"direction"`
	OrderType  string  `json:"order_type,omitempty"`
	Quantity   float64 `json:"quantity"`
	Price      float64 `json:"price"`
	// BrokerOrderID 留作真实柜台回带的券商单号；HTTP 通道下与 ClientOrderID
	// 同值（broker 回执回显 client_order_id），但语义上它们是两个身份。
	BrokerOrderID string    `json:"broker_order_id,omitempty"`
	Status        string    `json:"status,omitempty"`
	Message       string    `json:"message,omitempty"`
	Source        string    `json:"source,omitempty"`
	AsOf          time.Time `json:"as_of"`
	// Seq 是数据库自增 id，仅读面使用（写入时忽略）。
	Seq int64 `json:"seq,omitempty"`
}
