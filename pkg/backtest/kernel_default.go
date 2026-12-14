package backtest

// K3 权威切换的默认内核路由（ADR-044 D6，任务 CORE-V3-K3-AUTHORITY-SWITCH）。
//
// 为什么需要本文件：`contracts.EffectiveKernel()` 把空 kernel 固定解析成
// `go`（日频引擎）。K3 前那是唯一权威，正确；K3 后它会让**所有不写 kernel
// 的请求**落到 `validateRunAuthority` 明确拒绝的日频路径上 —— 要么默认请求
// 全线失败，要么有人为了让请求通过而把权威字段回退成 `legacy_daily`。
// 两者都违反 D6「同一阶段只有一个权威引擎」。
//
// 因此默认内核由权威阶段决定，且只有一个实现：
//   - k3_before → `go`（日频引擎，既有生产行为逐字节一致）；
//   - k3_after  → `event_kernel`（事件内核，唯一权威）。
//
// 显式 kernel 不走这里：调用方写了 `go` 就按 `go` 路由，K3 后由引擎的权威闸
// 当场拒绝（fail-closed），绝不静默改写成一个「能跑」的内核。

import contracts "github.com/ruoxizhnya/tellurion-contracts/engine"

// DefaultKernelForPhase 返回**未显式指定 kernel** 的 run 应路由到的内核名。
//
// `event_kernel` 直接取 `EngineEventKernel` 的字符串值：`pkg/event.KernelName`
// 的注释要求两处逐字一致，这里不另写一个字面量。
func DefaultKernelForPhase(phase AuthorityPhase) string {
	if phase == PhaseAfterK3 {
		return string(EngineEventKernel)
	}
	return contracts.DefaultKernel
}

// AuthoritativeRunner 按权威阶段选出**唯一**的执行内核。
//
// k3_before → legacy（日频引擎）；k3_after → eventKernel。
// k3_after 下 eventKernel 为 nil 时返回 nil，**绝不回退 legacy**：装配层必须
// 在启动期 fail-fast（有一个能跑的第二套权威，比启动失败危险得多）。
func AuthoritativeRunner(phase AuthorityPhase, legacy, eventKernel contracts.EngineRunner) contracts.EngineRunner {
	if phase == PhaseAfterK3 {
		return eventKernel
	}
	return legacy
}
