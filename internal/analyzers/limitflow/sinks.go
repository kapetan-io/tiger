package limitflow

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/kapetan-io/tiger/internal/analyzers/internal/condition"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/counter"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/goroutine"
)

type sinkKind int

const (
	loopLimit sinkKind = iota
	callArg
	fieldWrite
)

type reach bool

const (
	atHeader   reach = true
	downstream reach = false
)

type sink struct {
	kind   sinkKind
	exprs  []ast.Expr
	mode   reach
	demand strength
	callee *types.Func
	index  int
	field  *types.Var
	grows  ast.Expr
}

func (s *state) active(candidate *sink) bool {
	if candidate.kind == callArg {
		return slices.Contains(s.limitParamsOf(candidate.callee, candidate.demand), candidate.index)
	}
	if candidate.kind == fieldWrite {
		key := s.fieldKey(candidate.field)
		return key != "" && s.carriers[candidate.demand].fields[key]
	}
	return true
}

func (s *state) sinksIn(fn *function) []sink {
	var found []sink
	ast.Inspect(fn.decl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ForStmt:
			found = append(found, s.limitsOf(fn, node)...)
		case *ast.RangeStmt:
			found = append(found, s.limitsOf(fn, node)...)
		case *ast.CallExpr:
			found = append(found, bothStrengths(s.argumentsOf(node))...)
		case *ast.CompositeLit:
			written := s.literalFields(node)
			found = append(found, bothStrengths(written.keyed)...)
			found = append(found, written.positional...)
		case *ast.AssignStmt:
			found = append(found, bothStrengths(s.assignedFields(node))...)
		case *ast.IncDecStmt:
			found = append(found, bothStrengths(s.incrementedField(node))...)
		}
		return true
	})
	return found
}

func (s *state) limitsOf(fn *function, loop ast.Stmt) []sink {
	var found []sink
	for _, limit := range counter.Limits(fn.scope, loop) {
		found = append(found, sink{kind: loopLimit, exprs: []ast.Expr{limit}, mode: atHeader})
	}
	if fn.generated || !goroutine.StartsWithin(s.pass.TypesInfo, loop) {
		return found
	}
	if counts := counter.Count(fn.scope, loop); len(counts) > 0 {
		found = append(found, sink{
			kind: loopLimit, exprs: counts, mode: atHeader, demand: ceiling,
		})
	}
	return found
}

func bothStrengths(bounds []sink) []sink {
	found := slices.Clone(bounds)
	for i := range bounds {
		candidate := bounds[i]
		candidate.demand = ceiling
		found = append(found, candidate)
	}
	return found
}

func (s *state) argumentsOf(call *ast.CallExpr) []sink {
	callee := s.callee(call)
	if callee == nil || call.Ellipsis.IsValid() {
		return nil
	}
	offset := s.receiverArguments(call)
	var found []sink
	for i, arg := range call.Args {
		if i < offset {
			continue
		}
		found = append(found, sink{
			kind: callArg, exprs: []ast.Expr{arg}, mode: downstream, callee: callee,
			index: i - offset,
		})
	}
	return found
}

func (s *state) receiverArguments(call *ast.CallExpr) int {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return 0
	}
	selection := s.pass.TypesInfo.Selections[selector]
	if selection != nil && selection.Kind() == types.MethodExpr {
		return 1
	}
	return 0
}

func (s *state) callee(call *ast.CallExpr) *types.Func {
	var name *ast.Ident
	switch fun := condition.Uninstantiated(call.Fun).(type) {
	case *ast.Ident:
		name = fun
	case *ast.SelectorExpr:
		name = fun.Sel
	default:
		return nil
	}
	fn, ok := s.pass.TypesInfo.Uses[name].(*types.Func)
	if !ok {
		return nil
	}
	return fn.Origin()
}

type literalWrites struct {
	keyed      []sink
	positional []sink
}

func (s *state) literalFields(literal *ast.CompositeLit) literalWrites {
	var found, positional []sink
	for i, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			positional = append(positional, s.positionalField(literal, i, element)...)
			continue
		}
		key, ok := pair.Key.(*ast.Ident)
		if !ok {
			continue
		}
		if field, isVar := s.pass.TypesInfo.Uses[key].(*types.Var); isVar && field.IsField() {
			found = append(found, sink{
				kind: fieldWrite, exprs: []ast.Expr{pair.Value}, mode: downstream, field: field,
			})
		}
	}
	return literalWrites{keyed: found, positional: positional}
}

func (s *state) positionalField(literal *ast.CompositeLit, i int, value ast.Expr) []sink {
	typ := s.pass.TypesInfo.TypeOf(literal)
	if typ == nil {
		return nil
	}
	if pointer, ok := typ.Underlying().(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	fields, ok := typ.Underlying().(*types.Struct)
	if !ok || i >= fields.NumFields() {
		return nil
	}
	return []sink{{
		kind: fieldWrite, exprs: []ast.Expr{value}, mode: downstream,
		field: fields.Field(i), demand: ceiling,
	}}
}

func (s *state) incrementedField(stmt *ast.IncDecStmt) []sink {
	field := s.selectedField(stmt.X)
	if field == nil || stmt.Tok != token.INC {
		return nil
	}
	return []sink{{kind: fieldWrite, mode: downstream, field: field, grows: stmt.X}}
}

func (s *state) selectedField(expr ast.Expr) *types.Var {
	selector, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	selection := s.pass.TypesInfo.Selections[selector]
	if selection == nil || selection.Kind() != types.FieldVal {
		return nil
	}
	if field, ok := selection.Obj().(*types.Var); ok {
		return field
	}
	return nil
}

func (s *state) assignedFields(assign *ast.AssignStmt) []sink {
	if len(assign.Lhs) != len(assign.Rhs) {
		return nil
	}
	var found []sink
	for i, lhs := range assign.Lhs {
		field := s.selectedField(lhs)
		if field == nil {
			continue
		}
		written := sink{
			kind: fieldWrite, exprs: []ast.Expr{assign.Rhs[i]}, mode: downstream, field: field,
		}
		plain := assign.Tok == token.ASSIGN || assign.Tok == token.DEFINE
		if !plain {
			written.grows = lhs
		} else if s.readsItself(assign, i) {
			written.grows = lhs
		}
		found = append(found, written)
	}
	return found
}

func (s *state) readsItself(assign *ast.AssignStmt, i int) bool {
	value := assign.Rhs[i]
	if call, ok := ast.Unparen(value).(*ast.CallExpr); ok {
		if ident, isIdent := ast.Unparen(call.Fun).(*ast.Ident); isIdent {
			if builtin, isBuiltin := s.pass.TypesInfo.Uses[ident].(*types.Builtin); isBuiltin &&
				builtin.Name() == "min" {
				return false
			}
		}
	}
	want := s.identity(assign.Lhs[i])
	found := false
	ast.Inspect(value, func(n ast.Node) bool {
		if expr, ok := n.(ast.Expr); ok && s.identity(expr) == want {
			found = true
		}
		return !found
	})
	return found
}

func (s *state) fieldKey(field *types.Var) string {
	field = field.Origin()
	if field.Pkg() == nil {
		return ""
	}
	scope := field.Pkg().Scope()
	for _, name := range scope.Names() {
		declared, ok := scope.Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		fields, ok := declared.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		for i := 0; i < fields.NumFields(); i++ {
			if fields.Field(i) == field {
				return field.Pkg().Path() + "." + name + "." + field.Name()
			}
		}
	}
	return ""
}
