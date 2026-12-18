// Package rewrap enforces TS-E09: an error from this module goes back as it
// is. A wrap is a call to fmt.Errorf with an error argument, or to Wrap or
// Errorf of the capture package. Wrap on the value With or WithAttr returns
// adds only a field and is allowed. A wrap is reported only when every
// definition of the wrapped error that reaches it is a call tiger can
// resolve to a function, or a method of a concrete type, the module declares,
// or an error made in the same function; any other origin is silent, because
// a wrap of an error from outside the module is its capture. A method of an
// interface is never resolved, however it is called, because a type from
// outside the module may implement it. A wrap that takes several errors is
// reported only when every one of them is proven, so an argument of another
// interface type or of a type that implements error, or an argument list
// that is stored to anywhere but where it is built, keeps the wrap silent. A
// variable that a deferred function literal also assigns is still traced
// through its other assignments, because the literal runs after the body.
package rewrap

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/membership"
	"github.com/kapetan-io/tiger/internal/capture"
	"github.com/kapetan-io/tiger/internal/worklist"
)

const msgFmt = "TS-E09: this adds text to the error from %s, which our own module already " +
	"captured — tiger expected it returned as it is — return err, or add only a field with " +
	`errors.With("key", v).Wrap(err)`

var Analyzer = &analysis.Analyzer{
	Name:      "rewrap",
	Doc:       "TS-E09: an error from this module goes back as it is.",
	Requires:  []*analysis.Analyzer{buildssa.Analyzer},
	FactTypes: []analysis.Fact{new(membership.Member)},
	Run:       run,
}

type checker struct {
	pass    *analysis.Pass
	module  membership.Module
	skipped map[*token.File]bool
}

type definition struct {
	known  bool
	callee *types.Func
	made   *types.Func
	next   []ssa.Value
}

func run(pass *analysis.Pass) (any, error) {
	built, ok := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
	assert.Ok(ok, "buildssa result missing")
	c := checker{pass: pass, module: membership.Of(pass), skipped: skippedFiles(pass)}
	c.module.Declare()
	for _, fn := range built.SrcFuncs {
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				if site, isCall := instr.(ssa.CallInstruction); isCall {
					c.judge(site)
				}
			}
		}
	}
	return nil, nil
}

func skippedFiles(pass *analysis.Pass) map[*token.File]bool {
	skipped := map[*token.File]bool{}
	for _, file := range pass.Files {
		in := pass.Fset.File(file.Pos())
		if ast.IsGenerated(file) || strings.HasSuffix(in.Name(), "_test.go") {
			skipped[in] = true
		}
	}
	return skipped
}

func (c *checker) judge(site ssa.CallInstruction) {
	if !site.Pos().IsValid() || c.skipped[c.pass.Fset.File(site.Pos())] {
		return
	}
	wrapped, readable := wrappedErrors(site.Common())
	if !readable {
		return
	}
	var first *types.Func
	for _, value := range wrapped {
		from, proven := c.moduleOrigin(value)
		if !proven {
			return
		}
		if first == nil {
			first = from
		}
	}
	if first == nil {
		return
	}
	c.pass.Report(analysis.Diagnostic{
		Pos:      site.Pos(),
		Category: "TS-E09",
		Message:  fmt.Sprintf(msgFmt, displayName(first)),
	})
}

func wrappedErrors(call *ssa.CallCommon) ([]ssa.Value, bool) {
	object := calledFunc(call)
	if object == nil || len(call.Args) == 0 {
		return nil, true
	}
	last := call.Args[len(call.Args)-1]
	candidates, readable := []ssa.Value{}, true
	switch {
	case object.FullName() == "fmt.Errorf", object.Name() == "Errorf" && inCapture(object):
		candidates, readable = variadic(last)
	case object.FullName() == capture.Package+".Wrap":
		candidates = []ssa.Value{last}
	}
	wrapped := []ssa.Value{}
	for _, candidate := range candidates {
		switch {
		case isError(candidate.Type()):
			wrapped = append(wrapped, candidate)
		case mayHoldError(candidate.Type()):
			readable = false
		}
	}
	return wrapped, readable
}

func calledFunc(call *ssa.CallCommon) *types.Func {
	callee := call.StaticCallee()
	if callee == nil {
		return nil
	}
	object, ok := callee.Object().(*types.Func)
	if !ok || object.Pkg() == nil {
		return nil
	}
	if recv := object.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
		return nil
	}
	return object
}

func inCapture(object *types.Func) bool {
	return object.Pkg().Path() == capture.Package
}

func variadic(packed ssa.Value) ([]ssa.Value, bool) {
	if constant, isConst := packed.(*ssa.Const); isConst {
		return nil, constant.IsNil()
	}
	slice, ok := packed.(*ssa.Slice)
	if !ok || !usedOnce(slice.Referrers()) {
		return nil, false
	}
	backing, ok := slice.X.(*ssa.Alloc)
	if !ok {
		return nil, false
	}
	values := []ssa.Value{}
	for _, ref := range *backing.Referrers() {
		if ref == ssa.Instruction(slice) {
			continue
		}
		element, isElement := ref.(*ssa.IndexAddr)
		if !isElement {
			return nil, false
		}
		store, stored := onlyStore(element)
		if !stored {
			return nil, false
		}
		values = append(values, unboxed(store.Val))
	}
	return values, true
}

func usedOnce(refs *[]ssa.Instruction) bool {
	uses := 0
	for _, ref := range *refs {
		if _, debug := ref.(*ssa.DebugRef); !debug {
			uses++
		}
	}
	return uses == 1
}

func onlyStore(element *ssa.IndexAddr) (*ssa.Store, bool) {
	if !usedOnce(element.Referrers()) {
		return nil, false
	}
	for _, ref := range *element.Referrers() {
		if store, isStore := ref.(*ssa.Store); isStore {
			return store, store.Addr == ssa.Value(element)
		}
	}
	return nil, false
}

func unboxed(v ssa.Value) ssa.Value {
	switch boxed := v.(type) {
	case *ssa.MakeInterface:
		return boxed.X
	case *ssa.ChangeInterface:
		return boxed.X
	}
	return v
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

func mayHoldError(t types.Type) bool {
	if types.IsInterface(t) {
		return true
	}
	contract, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	assert.Ok(ok, "error is an interface")
	return types.Implements(t, contract) || types.Implements(types.NewPointer(t), contract)
}

func (c *checker) moduleOrigin(wrapped ssa.Value) (*types.Func, bool) {
	var callee, made *types.Func
	seen := map[ssa.Value]bool{}
	work := []ssa.Value{wrapped}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		if seen[work[i]] {
			continue
		}
		seen[work[i]] = true
		found := c.define(work[i])
		if !found.known {
			return nil, false
		}
		if callee == nil {
			callee = found.callee
		}
		if made == nil {
			made = found.made
		}
		work = append(work, found.next...)
	}
	assert.Ok(i == len(work), "moduleOrigin: worklist reached worklist.NodesMax")
	if callee != nil {
		return callee, true
	}
	return made, made != nil
}

func (c *checker) define(v ssa.Value) definition {
	switch value := v.(type) {
	case *ssa.Const:
		return definition{known: value.IsNil()}
	case *ssa.Phi:
		return definition{known: true, next: value.Edges}
	case *ssa.Call:
		return c.defineCall(value)
	case *ssa.Extract:
		if call, isCall := value.Tuple.(*ssa.Call); isCall {
			return c.defineCall(call)
		}
	case *ssa.UnOp:
		if local, isLocal := value.X.(*ssa.Alloc); isLocal && value.Op == token.MUL {
			return stored(local)
		}
	}
	return definition{}
}

func (c *checker) defineCall(call *ssa.Call) definition {
	if call.Common().IsInvoke() {
		return definition{}
	}
	object := calledFunc(call.Common())
	switch {
	case object == nil:
		return definition{}
	case makesError(object):
		return definition{known: true, made: object}
	case c.module.Declared(object.Pkg()):
		return definition{known: true, callee: object}
	}
	return definition{}
}

func makesError(object *types.Func) bool {
	if object.FullName() == "fmt.Errorf" || object.FullName() == "errors.New" {
		return true
	}
	if !inCapture(object) {
		return false
	}
	switch object.Name() {
	case "Wrap", "Errorf", "Error", "New":
		return true
	}
	return false
}

func stored(local *ssa.Alloc) definition {
	values := []ssa.Value{}
	for _, ref := range *local.Referrers() {
		switch use := ref.(type) {
		case *ssa.Store:
			if use.Addr != ssa.Value(local) {
				return definition{}
			}
			values = append(values, use.Val)
		case *ssa.UnOp, *ssa.DebugRef:
		case *ssa.MakeClosure:
			if !onlyDeferred(use) {
				return definition{}
			}
		default:
			return definition{}
		}
	}
	return definition{known: true, next: values}
}

func onlyDeferred(closure *ssa.MakeClosure) bool {
	uses := *closure.Referrers()
	if len(uses) != 1 {
		return false
	}
	deferred, ok := uses[0].(*ssa.Defer)
	return ok && deferred.Call.Value == ssa.Value(closure)
}

func displayName(object *types.Func) string {
	name := object.Name()
	if recv := object.Signature().Recv(); recv != nil {
		if named := receiverName(recv.Type()); named != "" {
			name = named + "." + name
		}
	}
	return object.Pkg().Name() + "." + name
}

func receiverName(t types.Type) string {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}
