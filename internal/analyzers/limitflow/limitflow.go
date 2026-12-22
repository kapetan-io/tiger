// Package limitflow traces a loop's limit back to where it enters the
// program, through parameters, struct fields and function results, and
// enforces two rules there. For TS-S02, every loop limit has an upper bound.
// For TS-C09, the count of a loop that starts goroutines has a ceiling: a
// constant, or a value clamped against a constant maximum.
package limitflow

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/intrange"
	"github.com/kapetan-io/tiger/internal/analyzers/internal/mutation"
)

const (
	msgUnbounded = "TS-S02: this value reaches a loop limit with no upper bound where it " +
		"enters — clamp it there, for example min(x, xMax), or reject it with if x > xMax"
	msgHuge = "TS-S02: this value is too large for the loop to ever reach, so it bounds " +
		"nothing — pass a declared maximum instead"
	msgNoCeiling = "TS-C09: this value sets how many goroutines a loop starts and has no " +
		"upper limit where it enters — clamp it against a declared maximum, for example " +
		"min(n, workersMax) with const workersMax = 16, or reject it with if n > workersMax"
	msgLength = "TS-C09: this length sets how many goroutines a loop starts, so a burst of " +
		"items becomes a burst of goroutines — start a fixed number of workers, such as for " +
		"range workersMax, and have them drain the items from a bounded queue"
)

const (
	categoryBound   = "TS-S02-limit"
	categoryCeiling = "TS-C09-ceiling"
)

const roundsMax = 64

const passesMax = 8

const _ = uint(roundsMax - passesMax)

const _ = uint(1<<10 - roundsMax)

type LimitParams struct{ Index, Ceiling []int }

func (*LimitParams) AFact() {}

func (f *LimitParams) String() string { return fmt.Sprint(f.Index) + ceilingSuffix(f.Ceiling) }

type LimitFields struct{ Keys, Ceiling []string }

func (*LimitFields) AFact() {}

func (f *LimitFields) String() string { return fmt.Sprint(f.Keys) + ceilingSuffix(f.Ceiling) }

type BoundedResult struct {
	DependsOn []int
	Ceiling   []int
	Shortfall Shortfall
}

func (*BoundedResult) AFact() {}

func (f *BoundedResult) String() string {
	if f.Shortfall == HasCeiling {
		return fmt.Sprint(f.DependsOn) + " ceiling " + fmt.Sprint(f.Ceiling)
	}
	return fmt.Sprint(f.DependsOn) + " " + f.Shortfall.String()
}

type Shortfall int

const (
	NoCeiling Shortfall = iota
	IsLength
	HasCeiling
)

func (s Shortfall) String() string {
	switch s {
	case HasCeiling:
		return "ceiling"
	case IsLength:
		return "length"
	case NoCeiling:
		return "no ceiling"
	default:
		assert.Unreachable("Shortfall: unhandled value")
	}
	return ""
}

func ceilingSuffix[T any](ceiling []T) string {
	if len(ceiling) == 0 {
		return ""
	}
	return " ceiling " + fmt.Sprint(ceiling)
}

var Analyzer = &analysis.Analyzer{
	Name: "limitflow",
	Doc: "TS-S02: every loop limit is a constant, a length, or clamped where it enters. " +
		"TS-C09: a loop that starts goroutines counts to a constant or a value clamped " +
		"against a declared maximum.",
	Run: run,
	FactTypes: []analysis.Fact{
		new(LimitParams), new(LimitFields), new(BoundedResult),
	},
}

type function struct {
	obj           *types.Func
	decl          *ast.FuncDecl
	scope         mutation.Scope
	params        map[*types.Var]int
	literalParams map[*types.Var]bool
	generated     bool
}

type strength int

const (
	bound strength = iota
	ceiling
	strengths
)

type limitCarriers struct {
	params    map[*types.Func]map[int]bool
	fields    map[string]bool
	ownFields map[string]bool
	assumed   map[string]bool
}

type ceilingResult struct {
	depends   []int
	shortfall Shortfall
}

type state struct {
	pass           *analysis.Pass
	funcs          []*function
	carriers       [strengths]limitCarriers
	sizes          types.Sizes
	results        map[*types.Func][]int
	resultCeilings map[*types.Func]ceilingResult
	sinks          map[*function][]sink
	imported       map[string]bool
}

func run(pass *analysis.Pass) (any, error) {
	if standardLibrary(pass) {
		return nil, nil
	}
	flow := &state{
		pass: pass, results: map[*types.Func][]int{},
		resultCeilings: map[*types.Func]ceilingResult{}, sinks: map[*function][]sink{},
		imported: map[string]bool{},
	}
	for i := range flow.carriers {
		flow.carriers[i] = limitCarriers{
			params: map[*types.Func]map[int]bool{},
			fields: map[string]bool{}, ownFields: map[string]bool{}, assumed: map[string]bool{},
		}
	}
	for _, fact := range pass.AllPackageFacts() {
		if fields, ok := fact.Fact.(*LimitFields); ok {
			for _, key := range fields.Keys {
				flow.carriers[bound].fields[key] = true
			}
			for _, key := range fields.Ceiling {
				flow.carriers[ceiling].fields[key] = true
				flow.imported[key] = true
			}
		}
	}
	flow.collect()
	flow.settle()
	flow.report()
	flow.export()
	return nil, nil
}

func standardLibrary(pass *analysis.Pass) bool {
	if len(pass.Files) == 0 {
		return false
	}
	name := pass.Fset.File(pass.Files[0].Pos()).Name()
	root := filepath.Join(build.Default.GOROOT, "src") + string(filepath.Separator)
	return strings.HasPrefix(name, root)
}

func (s *state) collect() {
	for _, scope := range mutation.Declarations(s.pass) {
		decl, ok := scope.Root().(*ast.FuncDecl)
		if !ok || decl.Body == nil || s.inTestFile(decl) {
			continue
		}
		obj, ok := s.pass.TypesInfo.Defs[decl.Name].(*types.Func)
		if !ok {
			continue
		}
		s.sizes = scope.Sizes()
		fn := &function{
			obj: obj, decl: decl, scope: scope, params: map[*types.Var]int{},
			literalParams: scope.Parameters(), generated: s.inGeneratedFile(decl),
		}
		signature, ok := obj.Type().(*types.Signature)
		if !ok {
			continue
		}
		for i := 0; i < signature.Params().Len(); i++ {
			fn.params[signature.Params().At(i)] = i
			delete(fn.literalParams, signature.Params().At(i))
		}
		s.funcs = append(s.funcs, fn)
		s.sinks[fn] = s.sinksIn(fn)
	}
}

func (s *state) inTestFile(decl *ast.FuncDecl) bool {
	return strings.HasSuffix(s.pass.Fset.File(decl.Pos()).Name(), "_test.go")
}

func (s *state) inGeneratedFile(decl *ast.FuncDecl) bool {
	file := s.fileOf(decl.Pos())
	return file != nil && ast.IsGenerated(file)
}

func (s *state) settle() {
	s.settlePass()
	for range passesMax {
		if !s.retrace() {
			return
		}
	}
}

func (s *state) carries(demand strength, mode reach, key string) bool {
	known := s.carriers[demand]
	if known.fields[key] {
		return true
	}
	return mode != atHeader && known.assumed[key]
}

func (s *state) retrace() bool {
	changed := false
	for i := range s.carriers {
		changed = changed || !maps.Equal(s.carriers[i].ownFields, s.carriers[i].assumed)
	}
	if !changed {
		return false
	}
	for i := range s.carriers {
		known := &s.carriers[i]
		known.assumed = known.ownFields
		for key := range known.ownFields {
			delete(known.fields, key)
		}
		known.ownFields = map[string]bool{}
		known.params = map[*types.Func]map[int]bool{}
	}
	s.results = map[*types.Func][]int{}
	s.resultCeilings = map[*types.Func]ceilingResult{}
	s.settlePass()
	return true
}

func (s *state) settlePass() {
	s.repeat(s.resultsRound, "limitflow: results did not settle within roundsMax rounds")
	s.repeat(s.round, "limitflow: trace did not settle within roundsMax rounds")
}

func (s *state) repeat(step func() bool, failure string) {
	settled := false
	for round := 0; round < roundsMax; round++ {
		if !step() {
			settled = true
			break
		}
	}
	assert.Ok(settled, failure)
}

func (s *state) resultsRound() bool {
	grew := false
	for _, fn := range s.funcs {
		grew = s.learnResult(fn) || grew
	}
	return grew
}

func (s *state) round() bool {
	grew := false
	for _, fn := range s.funcs {
		for i := range s.sinks[fn] {
			candidate := &s.sinks[fn][i]
			if !s.active(candidate) {
				continue
			}
			result := s.judge(fn, candidate)
			grew = s.learn(fn, &result, candidate.demand) || grew
		}
		grew = s.learnResult(fn) || grew
	}
	return grew
}

func (s *state) judge(fn *function, candidate *sink) traceResult {
	if candidate.grows != nil && candidate.demand == ceiling {
		return traceResult{bad: []ast.Expr{candidate.grows}}
	}
	if len(candidate.exprs) == 0 {
		return traceResult{}
	}
	return s.trace(fn, candidate.demand, candidate.mode, candidate.exprs...)
}

func (s *state) learn(fn *function, result *traceResult, demanded strength) bool {
	known := &s.carriers[demanded]
	grew := false
	for _, index := range result.params {
		if known.params[fn.obj] == nil {
			known.params[fn.obj] = map[int]bool{}
		}
		if !known.params[fn.obj][index] {
			known.params[fn.obj][index] = true
			grew = true
		}
	}
	for _, field := range result.fields {
		key := s.fieldKey(field)
		if key != "" && !known.fields[key] {
			known.fields[key] = true
			known.ownFields[key] = true
			grew = true
		}
	}
	return grew
}

func (s *state) learnResult(fn *function) bool {
	signature, ok := fn.obj.Type().(*types.Signature)
	if !ok || signature.Results().Len() != 1 ||
		!intrange.IsInteger(signature.Results().At(0).Type()) {
		return false
	}
	var returned []ast.Expr
	ast.Inspect(fn.decl.Body, func(n ast.Node) bool {
		if _, isLiteral := n.(*ast.FuncLit); isLiteral {
			return false
		}
		if stmt, ok := n.(*ast.ReturnStmt); ok {
			if value := s.returnedValue(fn, stmt); value != nil {
				returned = append(returned, value)
			}
		}
		return true
	})
	if len(returned) == 0 {
		return false
	}
	depends, bounded := s.resultDepends(fn, returned, bound)
	if !bounded {
		return false
	}
	found := s.resultCeiling(fn, returned)
	previous, known := s.results[fn.obj]
	if known && slices.Equal(previous, depends) &&
		slices.Equal(s.resultCeilings[fn.obj].depends, found.depends) &&
		s.resultCeilings[fn.obj].shortfall == found.shortfall {
		return false
	}
	s.results[fn.obj] = depends
	s.resultCeilings[fn.obj] = found
	return true
}

func (s *state) resultDepends(fn *function, returned []ast.Expr, demanded strength) ([]int, bool) {
	var depends []int
	for _, value := range returned {
		result := s.trace(fn, demanded, downstream, value)
		if !result.bounded() {
			return nil, false
		}
		depends = append(depends, result.params...)
	}
	sort.Ints(depends)
	return slices.Compact(depends), true
}

func (s *state) resultCeiling(fn *function, returned []ast.Expr) ceilingResult {
	found := ceilingResult{shortfall: HasCeiling}
	for _, value := range returned {
		result := s.trace(fn, ceiling, downstream, value)
		if len(result.bad) > 0 || len(result.huge) > 0 {
			return ceilingResult{shortfall: NoCeiling}
		}
		if len(result.lengths) > 0 {
			found.shortfall = IsLength
		}
		found.depends = append(found.depends, result.params...)
	}
	if found.shortfall != HasCeiling {
		return ceilingResult{shortfall: found.shortfall}
	}
	sort.Ints(found.depends)
	found.depends = slices.Compact(found.depends)
	return found
}

func (s *state) returnedValue(fn *function, stmt *ast.ReturnStmt) ast.Expr {
	if len(stmt.Results) == 1 {
		return stmt.Results[0]
	}
	results := fn.decl.Type.Results
	if len(stmt.Results) == 0 && results != nil && len(results.List) == 1 &&
		len(results.List[0].Names) == 1 {
		return results.List[0].Names[0]
	}
	return nil
}

func (s *state) report() {
	reported := map[token.Pos]bool{}
	for _, demanded := range []strength{ceiling, bound} {
		for _, fn := range s.funcs {
			for i := range s.sinks[fn] {
				candidate := &s.sinks[fn][i]
				if candidate.demand != demanded || !s.active(candidate) {
					continue
				}
				result := s.judge(fn, candidate)
				s.sayAll(reported, &result, demanded)
			}
		}
	}
}

func (s *state) sayAll(reported map[token.Pos]bool, result *traceResult, demanded strength) {
	missing := unbounded
	if demanded == ceiling {
		missing = noCeiling
	}
	for _, leaf := range result.bad {
		s.say(reported, leaf, missing)
	}
	for _, leaf := range result.lengths {
		s.say(reported, leaf, isLength)
	}
	for _, leaf := range result.huge {
		s.say(reported, leaf, tooLarge)
	}
}

type finding struct {
	category string
	message  string
}

var (
	unbounded = finding{category: categoryBound, message: msgUnbounded}
	tooLarge  = finding{category: categoryBound, message: msgHuge}
	noCeiling = finding{category: categoryCeiling, message: msgNoCeiling}
	isLength  = finding{category: categoryCeiling, message: msgLength}
)

func (s *state) say(reported map[token.Pos]bool, expr ast.Expr, found finding) {
	if reported[expr.Pos()] {
		return
	}
	reported[expr.Pos()] = true
	s.pass.Report(analysis.Diagnostic{
		Pos: expr.Pos(), Category: found.category, Message: found.message,
	})
}

func (s *state) export() {
	bounds, ceilings := &s.carriers[bound], &s.carriers[ceiling]
	for _, fn := range s.funcs {
		_, hasBound := bounds.params[fn.obj]
		_, hasCeiling := ceilings.params[fn.obj]
		if hasBound || hasCeiling {
			s.pass.ExportObjectFact(fn.obj, &LimitParams{
				Index:   slices.Sorted(maps.Keys(bounds.params[fn.obj])),
				Ceiling: slices.Sorted(maps.Keys(ceilings.params[fn.obj])),
			})
		}
		if depends, ok := s.results[fn.obj]; ok {
			found := s.resultCeilings[fn.obj]
			s.pass.ExportObjectFact(fn.obj, &BoundedResult{
				DependsOn: depends, Ceiling: found.depends, Shortfall: found.shortfall,
			})
		}
	}
	if len(bounds.ownFields) > 0 || len(ceilings.ownFields) > 0 {
		s.pass.ExportPackageFact(&LimitFields{
			Keys:    slices.Sorted(maps.Keys(bounds.ownFields)),
			Ceiling: slices.Sorted(maps.Keys(ceilings.ownFields)),
		})
	}
}

func (s *state) limitParamsOf(fn *types.Func, demanded strength) []int {
	if known, ok := s.carriers[demanded].params[fn]; ok {
		return slices.Sorted(maps.Keys(known))
	}
	var imported LimitParams
	if !s.pass.ImportObjectFact(fn, &imported) {
		return nil
	}
	if demanded == ceiling {
		return imported.Ceiling
	}
	return imported.Index
}

func (s *state) resultOf(fn *types.Func) ([]int, bool) {
	if depends, ok := s.results[fn]; ok {
		return depends, true
	}
	var imported BoundedResult
	if s.pass.ImportObjectFact(fn, &imported) {
		return imported.DependsOn, true
	}
	return nil, false
}

func (s *state) ceilingOf(fn *types.Func) (ceilingResult, bool) {
	if found, ok := s.resultCeilings[fn]; ok {
		return found, true
	}
	var imported BoundedResult
	if s.pass.ImportObjectFact(fn, &imported) {
		return ceilingResult{depends: imported.Ceiling, shortfall: imported.Shortfall}, true
	}
	return ceilingResult{}, false
}
