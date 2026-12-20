package nogoroutine

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/kapetan-io/tiger/internal/analyzers/internal/counter"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/mutation"
)

type loops struct {
	pass   *analysis.Pass
	scopes map[ast.Node]mutation.Scope
}

func newLoops(pass *analysis.Pass) *loops {
	scopes := map[ast.Node]mutation.Scope{}
	for _, scope := range mutation.Declarations(pass) {
		if decl, ok := scope.Root().(*ast.FuncDecl); ok && decl.Body != nil {
			scopes[decl] = scope
		}
	}
	return &loops{pass: pass, scopes: scopes}
}

func (l *loops) uncounted(ancestors []ast.Node) ast.Stmt {
	var scope mutation.Scope
	inDecl := false
	if len(ancestors) > 1 {
		scope, inDecl = l.scopes[ancestors[1]]
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		loop, isLoop := ancestors[i].(ast.Stmt)
		if !isLoop || !loopStmt(loop) {
			continue
		}
		if !inDecl || len(counter.Limits(scope, loop)) == 0 {
			return loop
		}
	}
	return nil
}

func (l *loops) report(pos token.Pos, loop ast.Stmt) {
	if inTestFile(l.pass, pos) {
		return
	}
	message := msgPerItem
	if _, isFor := loop.(*ast.ForStmt); isFor {
		message = msgUncounted
	}
	l.pass.Report(analysis.Diagnostic{Pos: pos, Category: "TS-C09", Message: message})
}

func inTestFile(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.PositionFor(pos, false).Filename, "_test.go")
}

func loopStmt(node ast.Node) bool {
	switch node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return true
	}
	return false
}

func insideLoop(ancestors []ast.Node) bool {
	for _, node := range ancestors {
		if loopStmt(node) {
			return true
		}
	}
	return false
}
