package limitflow_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/kapetan-io/tiger/internal/analyzers/limitflow"
)

// TestCorpus runs the TS-S02 limit corpus through the analysistest driver.
//
// Goal: a value that enters a loop limit with no bound, or a constant no loop
// reaches, fires; a constant, a length, a clamp against a declared maximum,
// and a helper that returns a clamped value stay silent; the facts the trace
// exports across packages match what the corpus expects.
//
// Rules the corpus pins, by fixture file:
//   - A clamp caps only the upper end, so subtracting, negating, multiplying,
//     dividing by a negative or bit-clearing a clamped value is unbounded
//     (failure_negative_else.go); wrap-around is a known miss
//     (knownmiss_overflow.go).
//   - A clamp is undone by a later write, a closure write to the same variable
//     or field chain, a write through a pointer or a call that receives the
//     struct, a loop that replaces the value, or an else branch that writes it
//     (failure_clamp_undone.go, failure_loop_limit_gaps*.go,
//     failure_trace_gaps.go, failure_negative_else.go). The closure check
//     ignores run order, so a closure that runs before the clamp is a
//     documented false positive (failure_closure_order.go).
//   - A check on a narrowing conversion such as int8(x) says nothing about x,
//     while int(req.Limit) matches a use spelled the same way
//     (failure_clamp_undone.go, compliant.go).
//   - A variable that feeds itself other than by v += x (doubling) never
//     settles and counts as unbounded; v += x follows x alone, so adding a
//     constant in a loop is a recorded miss (failure_accumulator.go,
//     knownmiss_accumulator.go).
//   - Values read in function literals are not judged, nor is a _test.go
//     file's table data (compliant_shapes.go,
//     compliant_tests_are_not_traced_test.go); a header read of a field of an
//     unnamed struct is trusted and exports no fact.
//   - A call through a function value or an interface method is not followed,
//     a recorded miss (knownmiss.go, knownmiss_more.go).
//   - Constants at least half the type's maximum are unreachable only on
//     types wide enough that a loop cannot count to them
//     (failure_wide_types.go, compliant_narrow_types.go).
//   - Packages from the standard library are never judged and export no facts;
//     the run includes "strings", which would report if it were judged.
func TestCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), limitflow.Analyzer,
		"lib", "types", "store", "ts-s02", "strings")
}

// TestFieldMinCorpus runs the TS-S02 case of a min over a parameter and a
// field.
//
// Goal: under TS-S02 a min whose operands are a parameter and a field clamped
// where it is written demands the bound of the operand with fewer parameters
// behind it, the field, so the argument passed for the parameter needs none
// and TS-S02 output is the same as before the goroutine ceiling was added
// (compliant.go). It is its own package because its field fact would land on
// the first line of the ts-s02 corpus.
func TestFieldMinCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), limitflow.Analyzer, "ts-s02fields")
}

// TestCeilingCorpus runs the TS-C09 count corpus.
//
// Goal: a loop that starts goroutines counts to a ceiling, a constant or a
// value clamped against a declared maximum, and a count without one is
// reported where it enters the program: the loop header for a package
// variable or a call, the argument for a parameter, the written value for a
// field (failure.go). A call the trace cannot see into, a function literal's
// parameter and a count built by n++ have no ceiling. A length is never a
// ceiling, in a header, a variable, an argument, a helper's result, a range
// key or a clamp's maximum (failure_length.go); a helper's result records
// which it is, so a helper returning a length prints the length message.
// Ceiling limits are judged before plain ones across the package, so a value
// both rules reject prints the TS-C09 line only, whichever loop comes first
// (failure_both_rules.go). A clamp in the callee, a caller, another package
// or at a field's write passes, a loop whose condition joins two limits needs
// a ceiling on one, and n = min(n, len(x)) never raises n, so n keeps its
// caller's ceiling (compliant.go, pool). A goroutine loop in a generated file
// asks its callers for nothing, because the driver drops findings in the
// file itself and a finding at a hand-written caller would be new on upgrade
// (compliant_generated_caller.go). The facts pin which parameters and fields
// carry the ceiling demand across packages.
func TestCeilingCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), limitflow.Analyzer,
		"ts-c09/pool", "ts-c09")
}

// TestCeilingShapesCorpus runs the TS-C09 count cases for each goroutine
// start the rule names and for the clamp spellings the ts-c09 corpus shows in
// one form only.
//
// Goal: a go statement, Go and TryGo on sync.WaitGroup and errgroup.Group
// each pass with a constant or clamped count and fail with a length; an if
// that rejects by return or panic in a caller clears the argument; a field
// clamped behind an if or from a dereferenced value passes; a config field
// read as an argument and a same-package call in a loop header fail where
// they sit; an uncapped outer loop around a capped inner one fails; a comment
// waives nothing; a test file's call and a hand-written write to a field only
// a generated loop reads stay silent (compliant.go, failure.go,
// compliant_caller_test.go, compliant_generated*.go).
func TestCeilingShapesCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), limitflow.Analyzer, "ts-c09shapes")
}

// TestCeilingWritesCorpus runs the TS-C09 count cases where the count's
// ceiling depends on the loop's direction, on every write to a field, on how
// a local grows, or on a helper declared after its caller.
//
// Goal: a loop that counts down is judged at its start value; a field's
// positional literal is judged like a keyed write for the ceiling only, so
// TS-S02 output is unchanged; every compound write, and a write that reads
// the field or local itself, has no ceiling unless it is min with the field
// itself as an argument; lowering n keeps its ceiling only as the first
// statement of the if that compares it, against a value that calls no
// function; a field another package wrote before this package was checked has
// no ceiling where a loop reads it; and the trace is run again from the field
// demands the last run learned until they stop changing, so a demand learned
// from a helper's unsettled result is dropped and declaration order changes no
// finding (failure.go, compliant.go, config).
func TestCeilingWritesCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), limitflow.Analyzer,
		"ts-c09writes/config", "ts-c09writes")
}
