package main

// GET /api/backtest/cost-caliber —— 成本口径只读读面（单一真相源）。
//
// 引擎实际生效的滑点/佣金由 `Engine.EffectiveCostCaliber()` 给出（= config 或
// contracts fees 默认 0.001 / 0.0003）。此前 UI 侧镜像了这两个常量，一旦部署改过
// `backtest.slippage_rate/commission_rate`，镜像值就会与真实口径漂移。本端点让
// 前端直接读引擎口径，避免第二份常量。
//
// 读面语义：只读、无副作用；`fill_timing` 返回异步腿的默认口径 next_open（同步腿
// 的成交口径由请求显式给出，不在本读面）。`source` 标注口径出处，便于排障。

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"tellurion/pkg/backtest"
)

const (
	costCaliberFillTiming = "next_open"
	costCaliberSource     = "engine_effective_caliber"
)

// buildCostCaliber 返回口径视图；engine 为 nil（某些测试装配）时回落契约默认值。
func buildCostCaliber(engine *backtest.Engine) gin.H {
	slip, comm := backtest.DefaultSlippageRate, backtest.DefaultCommissionRate
	if engine != nil {
		slip, comm = engine.EffectiveCostCaliber()
	}
	return gin.H{
		"slippage_rate":   slip,
		"commission_rate": comm,
		"fill_timing":     costCaliberFillTiming,
		"source":          costCaliberSource,
	}
}

// registerCostCaliberRoute 单独注册，便于用例只起这一条路由自证。
func registerCostCaliberRoute(api *gin.RouterGroup, engine *backtest.Engine) {
	api.GET("/cost-caliber", func(c *gin.Context) {
		c.JSON(http.StatusOK, buildCostCaliber(engine))
	})
}
