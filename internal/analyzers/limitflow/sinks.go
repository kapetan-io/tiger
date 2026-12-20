package limitflow

import (
	"go/ast"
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
}

func (s *state) active(candidate *sink) bool {
	if candidate.kind == callArg {
		return slices.Contains(s.limitParamsOf(candidate.callee, candidate.demand), candidate.index)
	}
	if candidate.kind == fieldWrite {
		key := s.fieldKey(candidate.field)
		return key != "" && s.demands[candidate.demand].fields[key]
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
			found = append(found, bothStrengths(s.literalFields(node))...)
		case *ast.AssignStmt:
			found = append(found, bothStrengths(s.assignedFields(node))...)
		}
		return true
	})
	return found
}

func (s *state) limitsOf(fn *function, loop ast.Stmt) []sink {
	limits := counter.Limits(fn.scope, loop)
	var found []sink
	for _, limit := range limits {
		found = append(found, sink{kind: loopLimit, exprs: []ast.Expr{limit}, mode: atHeader})
	}
	if len(limits) > 0 && !fn.generated && goroutine.Holds(s.pass.TypesInfo, loop) {
		found = append(found, sink{
			kind: loopLimit, exprs: limits, mode: atHeader, demand: ceiling,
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

func (s *state) literalFields(literal *ast.CompositeLit) []sink {
	var found []sink
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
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
	return found
}

func (s *state) assignedFields(assign *ast.AssignStmt) []sink {
	if len(assign.Lhs) != len(assign.Rhs) {
		return nil
	}
	var found []sink
	for i, lhs := range assign.Lhs {
		selector, ok := lhs.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		selection := s.pass.TypesInfo.Selections[selector]
		if selection == nil || selection.Kind() != types.FieldVal {
			continue
		}
		if field, isVar := selection.Obj().(*types.Var); isVar {
			found = append(found, sink{
				kind: fieldWrite, exprs: []ast.Expr{assign.Rhs[i]}, mode: downstream, field: field,
			})
		}
	}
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
