package strategy

// QT-11 · 注册工厂与 per-run 实例。
//
// 缺陷原貌（p0-remediation-design.md A2 / BE-21）：注册表存的是注册期那一个
// 实例，执行路径拿它算信号 —— `SignalStrategy.cursor` 这类 per-instance 状态
// 因此跨 run 存活，第二笔回测继承第一笔的残留。
//
// 本文件钉住修法的两半：
//   - RegisterFactory + NewInstance 是执行路径唯一能拿到实例的通道，
//     且每次拿到的都是**新的一份**；
//   - Register（共享实例）在 NewInstance 上 fail-closed —— 不是降级成
//     「那就用共享的」，因为串状态的回测曲线看起来完全正常。
//
// 破坏验证：
//   - 把 NewInstance 里 `entry.factory == nil` 那支改成回落共享实例 →
//     TestNewInstanceRejectsSharedRegistration 变红；
//   - 把 NewInstance 改成返回 entry.meta（同一个实例） →
//     TestNewInstanceReturnsADistinctInstancePerCall 变红。

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewInstanceReturnsADistinctInstancePerCall(t *testing.T) {
	var built int
	r := NewRegistry()
	require.NoError(t, r.RegisterFactory(func() Strategy {
		built++
		return &mockStrategy{name: "per_run"}
	}))
	require.Equal(t, 1, built, "注册期构造一次（取名字与元数据的原型）")

	first, err := r.NewInstance("per_run")
	require.NoError(t, err)
	second, err := r.NewInstance("per_run")
	require.NoError(t, err)

	require.NotSame(t, first, second,
		"两次 NewInstance 拿到同一个实例 = per-run 隔离不存在（QT-11 要修的正是这个）")
	require.Equal(t, 3, built, "每次 NewInstance 必须真调用工厂，不能把注册期那份递出去")
}

func TestNewInstanceRejectsSharedRegistration(t *testing.T) {
	r := NewRegistry()
	shared := &mockStrategy{name: "legacy_shared"}
	require.NoError(t, r.Register(shared))

	got, err := r.NewInstance("legacy_shared")
	require.ErrorIs(t, err, ErrSharedStrategy,
		"共享实例必须 fail-closed；悄悄把它递出去就是 A2 原缺陷本身")
	require.Nil(t, got, "报错时不得返回可用实例（否则调用方会忽略 error 继续跑）")
	require.Contains(t, err.Error(), "RegisterFactory",
		"错误必须点名补救办法，否则现场只会看到一句「不行」")

	// 元数据面不受影响：Get 仍返回注册期那一份（Parameters/Info 查询是它的用途）。
	meta, err := r.Get("legacy_shared")
	require.NoError(t, err)
	require.Same(t, shared, meta, "Get 的元数据用途不得被本单改掉")
}

func TestNewInstanceUnknownStrategyKeepsNotFoundMessage(t *testing.T) {
	r := NewRegistry()
	_, err := r.NewInstance("ghost")
	require.Error(t, err)
	// LocalSignalProvider 的 OBS-11 错误消息逐字节依赖这句（signal_provider_test.go）。
	require.EqualError(t, err, "strategy not found: ghost")
}

func TestRegisterFactoryTakesNameFromPrototype(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.RegisterFactory(func() Strategy {
		return &mockStrategy{name: "named_by_factory", description: "D", params: []Parameter{{Name: "lookback_days"}}}
	}))

	require.Equal(t, []string{"named_by_factory"}, r.List())
	info, err := r.Describe("named_by_factory")
	require.NoError(t, err)
	require.Equal(t, StrategyInfo{Name: "named_by_factory", Description: "D",
		Parameters: []Parameter{{Name: "lookback_days"}}}, info)

	// 重名（无论以哪种方式注册第二次）必须红 —— 静默覆盖会让「跑的是哪份定义」不可知。
	require.ErrorContains(t, r.RegisterFactory(func() Strategy { return &mockStrategy{name: "named_by_factory"} }),
		"already registered")
	require.ErrorContains(t, r.Register(&mockStrategy{name: "named_by_factory"}), "already registered")
}

func TestRegisterFactoryRejectsUnusableFactories(t *testing.T) {
	r := NewRegistry()

	require.Error(t, r.RegisterFactory(nil), "nil 工厂必须在注册期就拒")
	require.Error(t, r.RegisterFactory(func() Strategy { return nil }),
		"工厂造不出实例 = 注册了一个永远取不到的名字，当场拒比运行时报错准")
	require.Error(t, r.RegisterFactory(func() Strategy { return &mockStrategy{} }),
		"空名字注册必须拒（与 Register 同口径）")
	require.Error(t, r.Register(nil), "nil 实例同样当场拒")

	require.Empty(t, r.List(), "被拒的注册不得在注册表里留下条目")
}

func TestIsSharedTellsTheTwoRegistrationModesApart(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Register(&mockStrategy{name: "inst"}))
	require.NoError(t, r.RegisterFactory(func() Strategy { return &mockStrategy{name: "fact"} }))

	shared, err := r.IsShared("inst")
	require.NoError(t, err)
	require.True(t, shared)

	shared, err = r.IsShared("fact")
	require.NoError(t, err)
	require.False(t, shared)

	_, err = r.IsShared("ghost")
	require.Error(t, err)
}

func TestNewInstanceErrorsAreDistinguishable(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Register(&mockStrategy{name: "shared_one"}))

	// 「未注册」与「注册方式不对」必须是两种可判定的错误：
	// provider 侧按它们分别包成 NOT_FOUND / INTERNAL。
	_, err := r.NewInstance("nope")
	require.False(t, errors.Is(err, ErrSharedStrategy))

	_, err = r.NewInstance("shared_one")
	require.True(t, errors.Is(err, ErrSharedStrategy))
}
