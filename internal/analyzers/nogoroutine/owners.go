package nogoroutine

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/cfg"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/ownership"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/stopcase"
	"github.com/kapetan-io/tiger/internal/worklist"
)

var groupTypes = map[string]bool{
	"sync.WaitGroup":                   true,
	"golang.org/x/sync/errgroup.Group": true,
}

var startMethods = map[string]bool{"Go": true, "TryGo": true}

type owners struct {
	pass      *analysis.Pass
	index     *ownership.Index
	stops     *stopcase.Finder
	expired   []span
	graphs    map[*ast.BlockStmt]*cfg.CFG
	summaries map[*types.Var]waiters
	outside   map[*types.Var]bool
	walking   map[*ast.FuncLit]bool

	startCalls map[*ast.SelectorExpr]map[*ast.BlockStmt][]span
}

type span struct {
	from, to token.Pos
}

func (s span) holds(pos token.Pos) bool { return s.from <= pos && pos < s.to }

func (s span) inside(node ast.Node) bool { return node.Pos() <= s.from && s.to <= node.End() }

func spanOf(node ast.Node) span { return span{from: node.Pos(), to: node.End()} }

func newOwners(pass *analysis.Pass) *owners {
	stops := stopcase.New(pass)
	o := &owners{
		pass: pass, index: stops.Index(), stops: stops,
		graphs:    map[*ast.BlockStmt]*cfg.CFG{},
		summaries: map[*types.Var]waiters{},
		outside:   map[*types.Var]bool{},
		walking:   map[*ast.FuncLit]bool{},

		startCalls: map[*ast.SelectorExpr]map[*ast.BlockStmt][]span{},
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch found := node.(type) {
			case *ast.CommClause:
				o.noteExpired(found)
			case *ast.SelectorExpr:
				o.noteOutside(found)
			}
			return true
		})
	}
	return o
}

func (o *owners) noteExpired(clause *ast.CommClause) {
	if clause.Comm == nil || len(clause.Body) == 0 || !o.stops.ContextCase(clause.Comm) {
		return
	}
	o.expired = append(o.expired, span{from: clause.Body[0].Pos(), to: clause.End()})
}

func (o *owners) noteOutside(sel *ast.SelectorExpr) {
	if o.index.DeclOf(sel) != nil {
		return
	}
	if group, ok := o.groupMethod(sel, "Wait"); ok && group != nil {
		o.outside[group] = true
	}
}

func (o *owners) groupMethod(sel *ast.SelectorExpr, want string) (*types.Var, bool) {
	fn, ok := o.pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok {
		return nil, false
	}
	if want == "" && !startMethods[fn.Name()] {
		return nil, false
	}
	if want != "" && fn.Name() != want {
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
	if !groupTypes[named.Obj().Pkg().Path()+"."+named.Obj().Name()] {
		return nil, false
	}
	if embedded := o.embeddedField(sel); embedded != nil {
		return embedded, true
	}
	return o.unalias(o.index.Object(sel.X), sel), true
}

const aliasHopsMax = 8

const _ = uint(worklist.NodesMax - aliasHopsMax)

func (o *owners) unalias(group *types.Var, at ast.Node) *types.Var {
	decl := o.index.DeclOf(at)
	for range aliasHopsMax {
		if group == nil || group.IsField() || o.index.IsParameter(group) {
			return group
		}
		if group.Parent() == group.Pkg().Scope() {
			return group
		}
		defs := o.index.Definitions(group, decl)
		if len(defs) != 1 {
			return group
		}
		source := ast.Unparen(defs[0])
		if address, ok := source.(*ast.UnaryExpr); ok && address.Op == token.AND {
			source = address.X
		}
		next := o.index.Object(source)
		if next == nil {
			return group
		}
		group = next
	}
	return group
}

func (o *owners) embeddedField(sel *ast.SelectorExpr) *types.Var {
	selection := o.pass.TypesInfo.Selections[sel]
	if selection == nil || len(selection.Index()) < 2 {
		return nil
	}
	typ := selection.Recv()
	var field *types.Var
	path := selection.Index()
	for i := 0; i < len(path)-1; i++ {
		if ptr, isPtr := types.Unalias(typ).Underlying().(*types.Pointer); isPtr {
			typ = ptr.Elem()
		}
		fields, ok := types.Unalias(typ).Underlying().(*types.Struct)
		if !ok {
			return nil
		}
		field = fields.Field(path[i])
		typ = field.Type()
	}
	if field == nil {
		return nil
	}
	return field.Origin()
}

func (o *owners) checkStart(sel *ast.SelectorExpr, ancestors []ast.Node) bool {
	group, ok := o.groupMethod(sel, "")
	if !ok {
		return false
	}
	if called(sel, ancestors) && insideLoop(ancestors) {
		reportReactive(o.pass, sel.Pos())
	}
	if !o.waited(group, sel) {
		o.pass.Report(analysis.Diagnostic{
			Pos:      sel.Pos(),
			Category: "TS-C02",
			Message:  fmt.Sprintf(msgNoWaitFmt, sel.Sel.Name+" call"),
		})
	}
	return true
}

func (o *owners) waited(group *types.Var, sel *ast.SelectorExpr) bool {
	if group == nil {
		return false
	}
	if o.index.IsParameter(group) {
		return true
	}
	decl := o.index.DeclOf(sel)
	if decl == nil {
		return o.outside[group]
	}
	always := o.summary(group)
	tryGo := sel.Sel.Name == "TryGo"
	query := flowQuery{group: group, start: sel, anyPath: tryGo}
	defer delete(o.startCalls, sel)
	around, parallel := o.literalsAround(decl, group, sel)
	for _, literal := range around {
		inPlace := o.startsInPlace(sel, literal.body)
		query.failNowEnds = inPlace &&
			(o.startWrittenIn(literal.body, sel) || o.subtestHolds(decl, literal.body, group))
		query.outermostRun = nil
		switch {
		case inPlace && !query.failNowEnds:
			query.outermostRun = o.chainBelowHolder(decl, group, sel).outermostRun
		case !inPlace && !tryGo && !spanOf(literal.body).holds(group.Pos()):
			query.outermostRun = o.outermostRunReaching(decl, group, sel, literal.body)
		}
		if unwaited, exits := o.uncovered(literal, query, always); exits && !unwaited {
			return true
		}
	}
	query.outermostRun = nil
	query.failNowEnds = o.startsInPlace(sel, decl.Body)
	if unwaited, _ := o.uncovered(functionOf(decl), query, always); !parallel && !unwaited {
		return true
	}
	if !group.IsField() && group.Parent() != group.Pkg().Scope() {
		return false
	}
	for _, actor := range o.index.Decls() {
		if always[actor] && o.index.Reaches(group, ownership.Link{Actor: actor, Reader: decl}) {
			return true
		}
	}
	return false
}

func (o *owners) startsInPlace(sel *ast.SelectorExpr, body *ast.BlockStmt) bool {
	calls := o.startCallsIn(body, sel)
	delete(o.startCalls, sel)
	if calls == nil || sel.Sel.Name == "TryGo" {
		return false
	}
	o.startCalls[sel] = calls
	return true
}

func (o *owners) startCallsIn(
	body *ast.BlockStmt, sel *ast.SelectorExpr,
) map[*ast.BlockStmt][]span {
	return o.followStart(body, sel, stopAtSubtests).runs
}

type subtestCrossing bool

const (
	stopAtSubtests subtestCrossing = false
	crossSubtests  subtestCrossing = true
)

type startChain struct {
	runs         map[*ast.BlockStmt][]span
	outermostRun *ast.FuncLit
}

func (o *owners) followStart(
	body *ast.BlockStmt, sel *ast.SelectorExpr, crossing subtestCrossing,
) startChain {
	assert.Ok(spanOf(sel).inside(body), "followStart: the start is outside the body")
	calls := map[ast.Expr]*ast.CallExpr{}
	subtests := map[ast.Expr]*ast.CallExpr{}
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			calls[ast.Unparen(call.Fun)] = call
			if subtest := o.testRunBody(call); subtest != nil {
				subtests[subtest] = call
			}
		}
		return true
	})
	runs := map[*ast.BlockStmt][]span{}
	followed := map[*ast.FuncLit]bool{}
	var outermost *ast.FuncLit
	work := []ast.Node{sel}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		around, inPlace := innermostLiteral(body, work[i])
		if !inPlace {
			return startChain{}
		}
		runs[around.body()] = append(runs[around.body()], spanOf(work[i]))
		if around.literal == nil || followed[around.literal] {
			continue
		}
		followed[around.literal] = true
		called := o.inPlaceCalls(around, calls)
		if crossing == crossSubtests && len(called) == 0 {
			called = o.inPlaceCalls(around, subtests)
			if len(called) > 0 {
				if outermost == nil || around.literal.Pos() < outermost.Pos() {
					outermost = around.literal
				}
			}
		}
		if len(called) == 0 {
			return startChain{}
		}
		for _, call := range called {
			work = append(work, call)
		}
	}
	assert.Ok(i == len(work), "followStart: worklist reached worklist.NodesMax")
	return startChain{runs: runs, outermostRun: outermost}
}

func (o *owners) testRunBody(call *ast.CallExpr) ast.Expr {
	run, isRun := o.testRunOf(call)
	if !isRun {
		return nil
	}
	return run.body
}

type testRun struct {
	selector *ast.SelectorExpr
	body     ast.Expr
}

func (o *owners) testRunOf(call *ast.CallExpr) (testRun, bool) {
	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !isSelector || len(call.Args) != 2 || o.calleeName(selector) != "(*testing.T).Run" {
		return testRun{}, false
	}
	return testRun{selector: selector, body: ast.Unparen(call.Args[1])}, true
}

func (o *owners) fuzzOf(call *ast.CallExpr) (testRun, bool) {
	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !isSelector || len(call.Args) != 1 || o.calleeName(selector) != "(*testing.F).Fuzz" {
		return testRun{}, false
	}
	return testRun{selector: selector, body: ast.Unparen(call.Args[0])}, true
}

func (o *owners) mayHold(body ast.Expr, literal *ast.FuncLit) bool {
	if body == literal {
		return true
	}
	return slices.Contains(o.valuesAt(body).literals, literal)
}

func (o *owners) startWrittenIn(body *ast.BlockStmt, sel *ast.SelectorExpr) bool {
	around, _ := innermostLiteral(body, sel)
	return around.literal == nil
}

func (o *owners) subtestHolds(decl *ast.FuncDecl, body *ast.BlockStmt, group *types.Var) bool {
	if !spanOf(body).holds(group.Pos()) {
		return false
	}
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || found || len(call.Args) != 2 {
			return !found
		}
		selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		literal, isLiteral := ast.Unparen(call.Args[1]).(*ast.FuncLit)
		found = isSelector && isLiteral && literal.Body == body &&
			subtestRuns[o.calleeName(selector)]
		return !found
	})
	return found
}

func (o *owners) outermostRunReaching(
	decl *ast.FuncDecl, group *types.Var, sel *ast.SelectorExpr, body *ast.BlockStmt,
) *ast.FuncLit {
	chain := o.chainBelowHolder(decl, group, sel)
	if chain.outermostRun == nil || len(chain.runs[body]) == 0 {
		return nil
	}
	if !spanOf(body).inside(chain.outermostRun) {
		return nil
	}
	o.startCalls[sel] = chain.runs
	return chain.outermostRun
}

func (o *owners) chainBelowHolder(
	decl *ast.FuncDecl, group *types.Var, sel *ast.SelectorExpr,
) startChain {
	holder := decl.Body
	for _, node := range enclosingNodes(decl.Body, sel.Pos()) {
		if literal, ok := node.(*ast.FuncLit); ok && spanOf(literal).holds(group.Pos()) {
			holder = literal.Body
		}
	}
	return o.followStart(holder, sel, crossSubtests)
}

type literalAround struct {
	holder  *ast.BlockStmt
	literal *ast.FuncLit
}

func (h literalAround) body() *ast.BlockStmt {
	if h.literal == nil {
		return h.holder
	}
	return h.literal.Body
}

func innermostLiteral(body *ast.BlockStmt, target ast.Node) (literalAround, bool) {
	around := literalAround{holder: body}
	inPlace := true
	ast.Inspect(body, func(node ast.Node) bool {
		if node == nil || node == target || !spanOf(target).inside(node) {
			return false
		}
		switch found := node.(type) {
		case *ast.DeferStmt, *ast.GoStmt:
			inPlace = false
		case *ast.FuncLit:
			if around.literal != nil {
				around.holder = around.literal.Body
			}
			around.literal = found
		}
		return inPlace
	})
	return around, inPlace
}

func (o *owners) inPlaceCalls(
	around literalAround, calls map[ast.Expr]*ast.CallExpr,
) []*ast.CallExpr {
	if call := calls[around.literal]; call != nil {
		return []*ast.CallExpr{call}
	}
	var called []*ast.CallExpr
	direct := true
	ast.Inspect(around.holder, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok || !direct || o.soleDefinition(ident) != around.literal {
			return direct
		}
		used := o.pass.TypesInfo.Uses[ident]
		if used == nil {
			return true
		}
		call := calls[ident]
		direct = call != nil && spanOf(around.holder).holds(used.Pos())
		called = append(called, call)
		return direct
	})
	if !direct {
		return nil
	}
	return called
}

func (o *owners) literalsAround(
	decl *ast.FuncDecl, group *types.Var, sel *ast.SelectorExpr,
) (around []function, parallel bool) {
	var path []ast.Node
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if node == nil || node.Pos() > sel.Pos() || sel.End() > node.End() {
			return false
		}
		path = append(path, node)
		return true
	})
	var paused pause
	for i, node := range slices.Backward(path) {
		literal, ok := node.(*ast.FuncLit)
		if !ok {
			continue
		}
		var parent ast.Node
		for _, outer := range slices.Backward(path[:i]) {
			if !o.wraps(outer) {
				parent = outer
				break
			}
		}
		if o.isStartOn(parent, group, decl) {
			around = nil
			continue
		}
		if paused.parallel {
			next, skip := o.pauseAt(paused, decl, literal, parent)
			paused = next
			if skip {
				continue
			}
		}
		around = append(around, function{decl: decl, typ: literal.Type, body: literal.Body})
		paused = o.pauseOf(decl, literal, group, sel)
	}
	return around, paused.parallel
}

type pause struct {
	parallel bool
	runs     []*ast.SelectorExpr
	on       *types.Var
}

func (o *owners) pauseAt(
	paused pause, decl *ast.FuncDecl, literal *ast.FuncLit, parent ast.Node,
) (pause, bool) {
	sites, known := o.callSites(decl, literal, parent)
	if !o.startedOn(paused, literal) {
		if !o.runnersOutside(paused, decl, literal) {
			return pause{}, false
		}
		if known || o.runBody(parent, literal) {
			return paused, true
		}
		return pause{}, false
	}
	if o.runBody(parent, literal) {
		return o.pauseOfRunner(decl, literal), true
	}
	if !known {
		return pause{}, true
	}
	var on *types.Var
	for _, site := range sites {
		if len(site.Args) == 0 {
			return pause{}, true
		}
		arg := o.unalias(o.index.Object(site.Args[0]), site)
		if !o.testingParam(arg, decl) {
			return pause{}, true
		}
		if on != nil && arg != on {
			return pause{}, true
		}
		on = arg
	}
	if on == nil {
		return pause{}, true
	}
	return pause{parallel: true, on: on}, true
}

func (o *owners) runnersOutside(paused pause, decl *ast.FuncDecl, literal *ast.FuncLit) bool {
	runners := []*types.Var{paused.on}
	if paused.on == nil {
		runners = nil
		for _, run := range paused.runs {
			runners = append(runners, o.unalias(o.index.Object(run.X), run))
		}
	}
	return len(runners) > 0 && !slices.ContainsFunc(runners, func(runner *types.Var) bool {
		return !o.testingParam(runner, decl) || spanOf(literal).holds(runner.Pos())
	})
}

func (o *owners) testingParam(runner *types.Var, decl *ast.FuncDecl) bool {
	if runner == nil || !o.index.IsParameter(runner) || !testingT(runner) {
		return false
	}
	return len(o.index.Definitions(runner, decl)) == 0
}

func testingT(runner *types.Var) bool {
	switch types.TypeString(runner.Type(), nil) {
	case "*testing.T", "*testing.B", "*testing.F":
		return true
	}
	return false
}

func (o *owners) startedOn(paused pause, literal *ast.FuncLit) bool {
	subtest := o.subtestOf(literal)
	if subtest == nil || !testingT(subtest) {
		return false
	}
	if paused.on != nil {
		return paused.on == subtest
	}
	elsewhere := func(run *ast.SelectorExpr) bool { return !o.onSubtest(run, subtest) }
	return len(paused.runs) > 0 && !slices.ContainsFunc(paused.runs, elsewhere)
}

func (o *owners) runBody(parent ast.Node, literal *ast.FuncLit) bool {
	call, ok := parent.(*ast.CallExpr)
	if !ok {
		return false
	}
	run, isRun := o.testRunOf(call)
	if !isRun {
		run, isRun = o.fuzzOf(call)
	}
	return isRun && run.body == literal
}

func (o *owners) callSites(
	decl *ast.FuncDecl, literal *ast.FuncLit, parent ast.Node,
) ([]*ast.CallExpr, bool) {
	if call, ok := parent.(*ast.CallExpr); ok {
		return []*ast.CallExpr{call}, ast.Unparen(call.Fun) == literal
	}
	local := o.heldBy(parent, literal)
	if local == nil {
		return nil, false
	}
	sites, only := o.onlyCalled(decl, local)
	home := functionAround(decl, literal)
	for _, site := range sites {
		if functionAround(decl, site) != home || o.deferredOrGo(decl, site) {
			return nil, false
		}
	}
	return sites, only && len(sites) > 0
}

func (o *owners) deferredOrGo(decl *ast.FuncDecl, call *ast.CallExpr) bool {
	found := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.DeferStmt:
			found = found || stmt.Call == call
		case *ast.GoStmt:
			found = found || stmt.Call == call
		}
		return !found
	})
	return found
}

func (o *owners) onlyCalled(decl *ast.FuncDecl, local *types.Var) ([]*ast.CallExpr, bool) {
	var sites []*ast.CallExpr
	callees := map[*ast.Ident]bool{}
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if ident, isIdent := ast.Unparen(call.Fun).(*ast.Ident); isIdent {
				callees[ident] = true
				if o.index.Object(ident) == local {
					sites = append(sites, call)
				}
			}
		}
		return true
	})
	plain := true
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if ok && o.index.Object(ident) == local && !callees[ident] &&
			o.pass.TypesInfo.Defs[ident] == nil {
			plain = false
		}
		return plain
	})
	return sites, plain
}

func (o *owners) pauseOf(
	decl *ast.FuncDecl, literal *ast.FuncLit, group *types.Var, sel *ast.SelectorExpr,
) pause {
	if !o.callsParallel(literal) || !o.callsParallelBefore(literal, sel) {
		return pause{}
	}
	if !o.waitsAccounted(decl, group, sel) {
		return pause{}
	}
	return o.provenPause(decl, literal)
}

func (o *owners) pauseOfRunner(decl *ast.FuncDecl, literal *ast.FuncLit) pause {
	if !o.callsParallel(literal) || !o.surelyParallel(literal.Body, o.subtestOf(literal)) {
		return pause{}
	}
	return o.provenPause(decl, literal)
}

func (o *owners) provenPause(decl *ast.FuncDecl, literal *ast.FuncLit) pause {
	runs := o.testRunsOf(decl, literal)
	home := functionAround(decl, literal)
	proven := len(runs) > 0 && !slices.ContainsFunc(runs, func(run *ast.SelectorExpr) bool {
		resolved := o.promoted(run) || o.unalias(o.index.Object(run.X), run) != nil
		return !resolved || functionAround(decl, run) != home
	})
	if !proven {
		return pause{}
	}
	return pause{parallel: true, runs: runs}
}

func functionAround(decl *ast.FuncDecl, node ast.Node) ast.Node {
	var around ast.Node = decl
	ast.Inspect(decl.Body, func(inner ast.Node) bool {
		if inner == nil || inner == node || inner.Pos() > node.Pos() || node.End() > inner.End() {
			return false
		}
		if literal, ok := inner.(*ast.FuncLit); ok {
			around = literal
		}
		return true
	})
	return around
}

func (o *owners) waitsAccounted(decl *ast.FuncDecl, group *types.Var, sel *ast.SelectorExpr) bool {
	if group.IsField() || !spanOf(decl.Body).holds(group.Pos()) || o.escapes(decl, group) {
		return false
	}
	waiting := map[*types.Var]bool{}
	var literals []*ast.FuncLit
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if literal, ok := node.(*ast.FuncLit); ok {
			literals = append(literals, literal)
		}
		return true
	})
	parents := parentsOf(decl.Body)
	for range len(literals) + 1 {
		grew := false
		for _, literal := range literals {
			if !o.mayWait(literal, group, waiting) {
				continue
			}
			if spanOf(sel).inside(literal) {
				continue
			}
			parent := parents[literal]
			for range len(parents) {
				if !o.wraps(parent) {
					break
				}
				parent = parents[parent]
			}
			if call, ok := parent.(*ast.CallExpr); ok && ast.Unparen(call.Fun) == literal {
				continue
			}
			if o.runBody(parent, literal) {
				continue
			}
			local := o.heldBy(parent, literal)
			if local == nil {
				return false
			}
			if _, only := o.onlyCalled(decl, local); !only {
				return false
			}
			if !waiting[local] {
				waiting[local] = true
				grew = true
			}
		}
		if !grew {
			return true
		}
	}
	return false
}

func parentsOf(root ast.Node) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if len(stack) > 0 {
			parents[node] = stack[len(stack)-1]
		}
		stack = append(stack, node)
		return true
	})
	return parents
}

func (o *owners) heldBy(parent ast.Node, literal *ast.FuncLit) *types.Var {
	var name *ast.Ident
	switch outer := parent.(type) {
	case *ast.AssignStmt:
		if i := slices.IndexFunc(outer.Rhs, func(value ast.Expr) bool {
			return ast.Unparen(value) == literal
		}); i >= 0 && len(outer.Lhs) == len(outer.Rhs) {
			if ident, isIdent := outer.Lhs[i].(*ast.Ident); isIdent {
				name = ident
			}
		}
	case *ast.ValueSpec:
		if i := slices.IndexFunc(outer.Values, func(value ast.Expr) bool {
			return ast.Unparen(value) == literal
		}); i >= 0 && len(outer.Names) == len(outer.Values) {
			name = outer.Names[i]
		}
	}
	if name == nil {
		return nil
	}
	return o.index.Object(name)
}

func (o *owners) escapes(decl *ast.FuncDecl, group *types.Var) bool {
	receivers := map[*ast.Ident]bool{}
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSelector {
				if ident, isIdent := selector.X.(*ast.Ident); isIdent {
					receivers[ident] = true
				}
			}
		}
		return true
	})
	escaped := false
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if ok && o.pass.TypesInfo.Uses[ident] == group && !receivers[ident] {
			escaped = true
		}
		return !escaped
	})
	return escaped
}

func (o *owners) mayWait(literal *ast.FuncLit, group *types.Var, waiting map[*types.Var]bool) bool {
	found := false
	ast.Inspect(literal.Body, func(node ast.Node) bool {
		switch inner := node.(type) {
		case *ast.SelectorExpr:
			waited, isWait := o.groupMethod(inner, "Wait")
			found = isWait && waited == group
		case *ast.Ident:
			local, isVar := o.pass.TypesInfo.Uses[inner].(*types.Var)
			found = isVar && waiting[local]
		}
		return !found
	})
	return found
}

func (o *owners) callsParallelBefore(literal *ast.FuncLit, sel *ast.SelectorExpr) bool {
	runs := o.followStart(literal.Body, sel, crossSubtests).runs
	if len(runs) == 0 {
		end := literal.Body.End()
		runs = map[*ast.BlockStmt][]span{literal.Body: {{from: end, to: end}}}
	}
	subtest := o.subtestOf(literal)
	if subtest == nil {
		return false
	}
	found := o.callsParallelIn(literal.Body, runs[literal.Body], subtest)
	ast.Inspect(literal.Body, func(node ast.Node) bool {
		if inner, ok := node.(*ast.FuncLit); ok && !found {
			found = o.callsParallelIn(inner.Body, runs[inner.Body], subtest)
		}
		return !found
	})
	return found
}

func (o *owners) callsParallelIn(body *ast.BlockStmt, sites []span, subtest *types.Var) bool {
	for _, stmt := range body.List {
		if !slices.ContainsFunc(sites, func(site span) bool { return stmt.End() <= site.from }) {
			return false
		}
		if o.surelyParallel(&ast.BlockStmt{List: []ast.Stmt{stmt}}, subtest) {
			return true
		}
		if returnsIn(stmt) {
			return false
		}
	}
	return false
}

type parallelSearch struct {
	body    *ast.BlockStmt
	subtest *types.Var
}

func (o *owners) surelyParallel(body *ast.BlockStmt, subtest *types.Var) bool {
	work := []parallelSearch{{body: body, subtest: subtest}}
	seen := map[parallelSearch]bool{}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		item := work[i]
		if item.subtest == nil || seen[item] {
			continue
		}
		seen[item] = true
		for _, stmt := range item.body.List {
			if expr, isExpr := stmt.(*ast.ExprStmt); isExpr {
				if call, isCall := ast.Unparen(expr.X).(*ast.CallExpr); isCall {
					if o.marksOwnParallel(call, item.subtest) {
						return true
					}
					work = append(work, o.parallelCallees(call, item.subtest)...)
				}
			}
			if returnsIn(stmt) {
				break
			}
		}
	}
	assert.Ok(i == len(work), "surelyParallel: worklist reached worklist.NodesMax")
	return false
}

func (o *owners) marksOwnParallel(call *ast.CallExpr, subtest *types.Var) bool {
	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return isSelector && o.calleeName(selector) == "(*testing.T).Parallel" &&
		o.onSubtest(selector, subtest)
}

func (o *owners) parallelCallees(call *ast.CallExpr, subtest *types.Var) []parallelSearch {
	if literal, isLiteral := ast.Unparen(call.Fun).(*ast.FuncLit); isLiteral {
		return []parallelSearch{{body: literal.Body, subtest: subtest}}
	}
	decl := o.calledDecl(call)
	if decl == nil {
		return nil
	}
	args := call.Args
	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if isSelector && o.pass.TypesInfo.Types[selector.X].IsType() && len(args) > 0 {
		args = args[1:]
	}
	params := paramNames(decl)
	var next []parallelSearch
	for i, arg := range args {
		if i < len(params) && params[i] != nil && o.index.Object(arg) == subtest {
			next = append(next, parallelSearch{body: decl.Body, subtest: o.index.Object(params[i])})
		}
	}
	return next
}

func returnsIn(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		}
		return !found
	})
	return found
}

func (o *owners) testRunsOf(decl *ast.FuncDecl, literal *ast.FuncLit) []*ast.SelectorExpr {
	var runs []*ast.SelectorExpr
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if run, isRun := o.testRunOf(call); isRun && o.mayHold(run.body, literal) {
			runs = append(runs, run.selector)
		}
		if fuzz, isFuzz := o.fuzzOf(call); isFuzz && o.mayHold(fuzz.body, literal) {
			runs = append(runs, fuzz.selector)
		}
		return true
	})
	return runs
}

func (o *owners) wraps(node ast.Node) bool {
	switch outer := node.(type) {
	case *ast.ParenExpr:
		return true
	case *ast.CallExpr:
		return o.pass.TypesInfo.Types[outer.Fun].IsType()
	}
	return false
}

func (o *owners) isStartOn(node ast.Node, group *types.Var, decl *ast.FuncDecl) bool {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return false
	}
	start, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	started, ok := o.groupMethod(start, "")
	if !ok {
		return false
	}
	if started == nil {
		started = o.index.Object(addressed(start.X))
	}
	if started == nil && len(call.Args) > 0 {
		started = o.index.Object(addressed(call.Args[0]))
	}
	if started == nil || started == group {
		return started != nil
	}
	for _, source := range o.index.Definitions(started, decl) {
		if o.index.Object(addressed(source)) == group {
			return true
		}
	}
	return false
}

func addressed(expr ast.Expr) ast.Expr {
	expr = ast.Unparen(expr)
	if address, ok := expr.(*ast.UnaryExpr); ok && address.Op == token.AND {
		return address.X
	}
	return expr
}

func called(sel *ast.SelectorExpr, ancestors []ast.Node) bool {
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch parent := ancestors[i].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			return ast.Unparen(parent.Fun) == sel
		}
		return false
	}
	return false
}
