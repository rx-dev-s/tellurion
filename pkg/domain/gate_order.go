package domain

// 闸门链的**唯一顺序来源**与顺序版本化（V-42.P4 / I-V42.P4）。
//
// 为什么住在 domain 而不是 risk：闸门顺序是 core 多条链路共用的身份形状——
// `pkg/risk` 用它裁决、`pkg/persistence` 与 `pkg/storage` 用它判定结果行是否
// 可比。把身份留在 `pkg/risk` 会让存储层（叶子）反向 import 裁决层；放在
// `pkg/domain`（core-only 形状宿主）后，risk 只在其上叠加策略与预设。
//
// 顺序不是代码里的调用次序，而是**带版本的身份**：`GateOrderVersion` 是人写的
// 标签，`GateOrderHash` 是对「类别/名称/位置」规范化渲染后的内容摘要。只有标签时，
// 调换两道门没人发现；只有摘要时，说不清是哪一版。两者一起进 provenance
// （`pkg/backtest.ClipProvenance`），一次 run 用哪一版顺序才可回查。
//
// 旧版本处置：**拒绝、不兼容**。记录版本与当前实现不一致时，重算一律拒并报
// 「不可比」——不许静默按新顺序重跑出数（那会让两份不同顺序的数字看起来可比）。

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// GateClass 是闸门语义类别（否决 / 裁剪）。
type GateClass string

const (
	// GateClassVeto 是否决类：命中即拒，不产出权重。
	GateClassVeto GateClass = "veto"
	// GateClassClip 是裁剪类：只能收紧，单调只减。
	GateClassClip GateClass = "clip"
)

// Gate 是闸门标识（拒绝时必须点名是哪一道）。
type Gate string

const (
	// GateFreshness 是输入新鲜度闸门（预测/行情过期即拒）。
	GateFreshness Gate = "freshness"
	// GateBreaker 是熔断接管闸门。
	GateBreaker Gate = "breaker"
	// GateCooldown 是冷静期闸门。
	GateCooldown Gate = "cooldown"
	// GateTurnover 是日度换手预算闸门。
	GateTurnover Gate = "turnover"
	// GateBounds 是参数硬边界闸门（权重上限 / 杠杆上限 / 版本缺失）。
	GateBounds Gate = "bounds"
	// GateLiquidity 是流动性闸门（ADT 未知 / 参与率截断到 0）。
	GateLiquidity Gate = "liquidity"
)

// GateStep 是闸门在**整链**里的位置（Position 为 0 基全局序号）。
type GateStep struct {
	Class    GateClass
	Gate     Gate
	Position int
}

// gateOrderSteps 是**唯一**的顺序定义：别处不许再排一遍。
//
// 改它的代价：`GateOrderHash` 变 ⇒ golden 用例红；`GateOrderVersion` 必须同时升，
// 否则「同版本不同顺序」无法审计。
var gateOrderSteps = []GateStep{
	{Class: GateClassVeto, Gate: GateFreshness, Position: 0},
	{Class: GateClassVeto, Gate: GateBreaker, Position: 1},
	{Class: GateClassVeto, Gate: GateCooldown, Position: 2},
	{Class: GateClassClip, Gate: GateTurnover, Position: 3},
	{Class: GateClassClip, Gate: GateBounds, Position: 4},
	{Class: GateClassClip, Gate: GateLiquidity, Position: 5},
}

// GateOrderSteps 返回整链的副本（调用方不得通过它改顺序）。
func GateOrderSteps() []GateStep {
	out := make([]GateStep, len(gateOrderSteps))
	copy(out, gateOrderSteps)
	return out
}

// GateStepsInClass 返回某一类闸门，顺序仍是整链的相对顺序。
func GateStepsInClass(class GateClass) []GateStep {
	var out []GateStep
	for _, step := range gateOrderSteps {
		if step.Class == class {
			out = append(out, step)
		}
	}
	return out
}

// GateOrderVersion 是本实现的闸门顺序版本。
//
// 什么时候必须升：任何「会让同一份输入走过不同顺序」的改动 —— 调换两道、增删一道、
// 把某道门在两类之间搬动。升版本之后旧 run 与新 run **不可直接比较**。
const GateOrderVersion = "gate-order-v1"

// RenderGateOrder 返回顺序的规范化渲染：每行 `<class>/<gate>@<position>`，`\n` 连接，
// 无空格、无尾随换行。规则写死，改渲染规则等于改 hash 口径，必须升版本。
func RenderGateOrder() string {
	var b strings.Builder
	for i, step := range gateOrderSteps {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s/%s@%d", step.Class, step.Gate, step.Position)
	}
	return b.String()
}

// GateOrderHash 返回顺序身份的内容摘要：sha256(version + "\n" + render)，hex。
func GateOrderHash() string {
	sum := sha256.Sum256([]byte(GateOrderVersion + "\n" + RenderGateOrder()))
	return hex.EncodeToString(sum[:])
}

// ErrGateOrderIncomparable 是「顺序版本不可比」的哨兵错误。
//
// 为什么不是普通 error：调用方（重算入口 / provenance 校验）必须能判定「这不是
// 数据坏了，是口径变了」，从而拒绝出数而不是重试。
var ErrGateOrderIncomparable = errors.New(
	"risk: 闸门顺序不可比 —— 记录的 gate_order_version 与当前实现不一致，禁止按新顺序重算")

// RequireGateOrder 校验记录的顺序身份与当前实现一致；不一致即「不可比」。
func RequireGateOrder(version, hash string) error {
	if version == "" || hash == "" {
		return fmt.Errorf("%w（记录缺少 gate_order_version/gate_order_hash：%q/%q）",
			ErrGateOrderIncomparable, version, hash)
	}
	if version != GateOrderVersion {
		return fmt.Errorf("%w（记录 %q，当前 %q）", ErrGateOrderIncomparable, version, GateOrderVersion)
	}
	if hash != GateOrderHash() {
		return fmt.Errorf("%w（记录 hash %s，当前 %s —— 版本号没换但顺序被改过）",
			ErrGateOrderIncomparable, hash, GateOrderHash())
	}
	return nil
}
