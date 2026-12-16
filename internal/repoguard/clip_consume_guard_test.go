package repoguard

// 2026-12-17 V42 真栈阻断缺陷的结构守卫：订单链的裁剪结论必须被执行入口消费。
//
// 缺陷形状（真栈复现）：`OrderChain.Evaluate` 在 `applyLiquidity` 里把 350,000 股
// 裁到 ~328,718 股，但 `riskChainReport` 只搬了逐门明细，`createOrder` 仍用
// `req.Quantity` 调 `trader.SubmitOrder` —— 裁剪结果止步于链内，broker 收到原量。
//
// 本守卫钉三件事（任一被改回去即红）：
//  1. `clipSubmission` 真的读 `Clip.Clipped` 与 `Clip.Quantity`（不是空壳）；
//  2. `createOrder` 调用 `clipSubmission`，而不是直接用请求量；
//  3. `SubmitOrder` 的报送量实参是局部变量 `submitQuantity`，不是 `req.Quantity`。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecutionOrderSubmitConsumesChainClip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(repoRoot(t), "cmd", "analysis", "handlers_execution.go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	require.NoError(t, err)

	var createOrder, clipSubmission *ast.FuncDecl
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}
		switch fn.Name.Name {
		case "createOrder":
			if fn.Recv != nil {
				createOrder = fn
			}
		case "clipSubmission":
			clipSubmission = fn
		}
		return true
	})
	require.NotNil(t, createOrder, "createOrder 不存在 —— 扫描口径失效")
	require.NotNil(t, clipSubmission, "clipSubmission 不存在 —— 裁剪结论没有被落成报送量")

	// ① 裁剪函数真的读 Clipped / Quantity。
	assert.True(t, hasNestedSelector(clipSubmission.Body, "Clip", "Clipped"),
		"clipSubmission 没有读 Clip.Clipped —— 无裁剪/有裁剪将无法区分")
	assert.True(t, hasNestedSelector(clipSubmission.Body, "Clip", "Quantity"),
		"clipSubmission 没有读 Clip.Quantity —— 裁后量没有进入报送量")

	// ② createOrder 必须调用 clipSubmission。
	assert.True(t, callsIdent(createOrder.Body, "clipSubmission"),
		"createOrder 没有调用 clipSubmission —— 报送量可能又回到原始请求量")

	// ③ SubmitOrder 的第 5 个实参必须是 submitQuantity（不是 req.Quantity）。
	var submitQty ast.Expr
	ast.Inspect(createOrder.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "SubmitOrder" {
			return true
		}
		if len(call.Args) >= 5 {
			submitQty = call.Args[4]
		}
		return true
	})
	require.NotNil(t, submitQty, "createOrder 里没有 SubmitOrder 调用 —— 扫描口径失效")
	ident, ok := submitQty.(*ast.Ident)
	require.True(t, ok, "SubmitOrder 的报送量必须是局部变量（当前形状 %T）—— 传表达式会绕过裁剪结论", submitQty)
	assert.Equal(t, "submitQuantity", ident.Name,
		"SubmitOrder 的报送量必须来自 clipSubmission（V42 真栈缺陷回归）")
}

// hasNestedSelector 报告 body 里是否出现 `x.<inner>.<outer>`（如 `report.Clip.Clipped`）。
func hasNestedSelector(body *ast.BlockStmt, inner, outer string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != outer {
			return true
		}
		innerSel, ok := sel.X.(*ast.SelectorExpr)
		if ok && innerSel.Sel.Name == inner {
			found = true
		}
		return true
	})
	return found
}

// callsIdent 报告 body 里是否直接调用名为 name 的函数。
func callsIdent(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == name {
			found = true
		}
		return true
	})
	return found
}
