// Package goroutine says which types are goroutine groups and what counts as
// a goroutine start, so every rule that judges goroutines agrees on both.
package goroutine

import (
	"go/ast"
	"go/types"
)

var groupTypes = map[string]bool{
	"sync.WaitGroup":                   true,
	"golang.org/x/sync/errgroup.Group": true,
}

var startMethods = map[string]bool{"Go": true, "TryGo": true}

func GroupMethod(info *types.Info, sel *ast.SelectorExpr) (*types.Func, bool) {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return nil, false
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return nil, false
	}
	typ := types.Unalias(recv.Type())
	if ptr, isPtr := typ.(*types.Pointer); isPtr {
		typ = types.Unalias(ptr.Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil, false
	}
	return fn, groupTypes[named.Obj().Pkg().Path()+"."+named.Obj().Name()]
}

func StartMethod(fn *types.Func) bool {
	return startMethods[fn.Name()]
}

func StartsWithin(info *types.Info, root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.GoStmt:
			found = true
		case *ast.CallExpr:
			sel, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr)
			if !ok {
				break
			}
			if fn, isGroup := GroupMethod(info, sel); isGroup && StartMethod(fn) {
				found = true
			}
		}
		return !found
	})
	return found
}
