package nogoroutine_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/kapetan-io/tiger/internal/analyzers/nogoroutine"
)

// TestCorpus runs the TS-C02, TS-C03 and TS-C09 corpus through the
// analysistest driver.
//
// Goal: bare goroutine spawns and groups nothing waits on fire as TS-C02,
// a package that starts goroutines with no goleak check fires as TS-C03, and
// a started goroutine whose group is waited on stays silent.
//
// Goal, TS-C09: a goroutine start inside a loop over items fires at the start
// with the per-item message, and inside a loop with no count with the
// every-time-around message; when several loops lack a count the innermost
// decides. A loop with a count by counter.Count (a range over an integer, a
// counted for loop that counts up to its limit from any start, or one that
// counts down from the start in its own init to a constant) is silent here
// because limitflow judges its count where it enters, so a go statement in it
// fires TS-C02 as outside any loop; counting down to a variable has no count
// (direction.go). Every loop
// around the start needs a count, and a loop outside a function declaration
// never has one, because limitflow traces only declarations
// (compliant_counted.go, failure_counted.go). This analyzer and limitflow
// must agree on three things for every start to be judged once: what has a
// count (counter.Count), that only function declarations are traced, and that
// _test.go files are skipped. Neither requires the other, because the
// golangci plugin runs a copy of each and analysis.Validate rejects two
// analyzers that reach the same Fact types through a Requires edge. In a test
// file a start inside a loop is silent for TS-C09, and a go statement there
// for TS-C02 too (ADR-0019). A loop that calls a helper which starts the
// goroutine is a known miss (knownmiss_helper.go).
//
// Goal, TS-C03: only a TestMain calling goleak.VerifyTestMain counts; naming
// another goleak function or calling it inside an `if false` body checks
// nothing (ts-c03verify, ts-c03dead).
//
// Goal, TS-C02: a Wait inside a select case on ctx.Done() is the early return
// of a caller that gave up, so it does not count unless the case also holds
// the start (fanOutOnExpiry). A path through that case
// needs no Wait, but only after the start, only when the start is outside the
// case, and only in a function that waits on the group elsewhere
// (expiredBeforeGo, expiredBeforeTryGo, startInExpired, expiredNoWaitAnywhere,
// and the expiredOnlyIdle type, whose Idle method never waits); a goroutine waiting on its
// own group never finishes (waitsOnItself); TryGo needs a Wait on only some
// path after it, since the path where it returned false started nothing
// (tryGoWaited); a return of a non-nil error is the failure path, so it
// needs no Wait (startThenOnlyError), and neither does a path ending in
// t.Fatal, t.Fatalf or t.FailNow, which fails the test, including one in a
// literal the test calls or one a t.Run body calls on a parent test, which
// t.Run then stops too (compliant_fatal_test.go), but not under b.Run or
// through a field, an embedding struct, a parameter of a literal the subtest
// calls, or a variable reassigned or used by address (failure_fatal_test.go),
// but a function that loops
// forever or returns only a non-nil error counts as a Wait only when one of
// its returns is reached only after code that may wait on the group, or, when
// it never returns, when some path may reach such code outside a defer, since
// a deferred call never runs (failure_nosuccess.go, compliant_nosuccess.go).
// Code may wait on the group through a Wait called directly or through a local
// bound to the Wait method value, a same-package function that may wait on
// it, a literal it runs (including through sync.Once.Do), a same-package
// function it hands the group that may wait on it, or a call it cannot follow
// that it hands the group, but not a builtin or a conversion
// (failure_nowait.go, failure_nowait_more.go, compliant_nowait.go,
// compliant_handoff.go); a function with one return reached only after a
// Wait and another that skips it, wherever the two sit (ENG-1003), a
// function that never returns and waits on one branch, case or pass of its
// loop only, a same-package function or literal called with its Wait on one
// branch only or deferred before a loop that never ends, a Wait after a call
// that never returns, a Wait in a sync.Once that already fired, and a group
// handed to a call it cannot follow that never waits are documented gaps
// (knownmiss.go); a path ending in panic never returns and should need none
// either, but it and select {} are read as success paths
// (falsepositive_panic.go, knownmiss.go, ENG-998); and a called literal
// that never returns, or whose one-branch error a function with a success
// path returns, counts as waiting (knownmiss.go, ENG-1007); and a method the
// start relies on, or a function with no success exit, follows the literal a
// local variable holds on each path, as described for literals below, so one
// called on a loop's first pass and replaced after it waits, while one
// replaced on a branch before the call does not, and a function that never
// returns counts the call only when every literal that may reach it waits
// (compliant_nowait.go, failure_nowait_more.go).
//
// Goal, TS-C02: a function literal is a function. A start inside a literal is
// waited when a Wait follows it on every success path of that literal, or of
// any literal or declaration around it, whoever calls the literal
// (compliant_literal_test.go). A Wait after the start also counts inside a
// literal that runs before the call holding it returns (a literal called
// where it is written, a call to a local variable that is never reached
// through & or rebound by a range clause and whose only definition is a
// literal, or that is declared in one function body, assigned only there or
// in a literal it defers, and whose last assignment on the path to that call
// is a literal, with the call in that body, in a literal called where it is
// written, or in a subtest body that counts; or a t.Run or b.Run body that
// does not call t.Parallel or is started on the t of a subtest whose body
// counts, from inside that subtest's body and through no variable declared
// outside it) when that literal waits on every success path. A literal that
// returns an error before its Wait counts only on the caller's branch where
// that error is nil, or when the caller returns the call's result; a caller
// that drops the error or goes on after it is reported
// (compliant_literal_test.go, failure_literal_test.go). A Wait in a literal
// saved and never called, in a literal passed to another function, in a saved
// literal that another assignment may replace on a path to the call that has
// not waited yet, in a parallel subtest started on any other t or in
// t.Cleanup does not count (failure_literal_test.go). A Wait on an earlier
// pass of a loop does not cover a Go that a later pass starts, and a literal
// saved on an earlier pass calls the variables it captured then
// (failure_literal_test.go). A loop that calls a saved literal on its first
// pass and replaces it afterwards is an expected false positive when four
// other followed variables come before it (failure_literal_test.go). The
// goroutine literal of the same group, and any literal inside it, is not a place to
// Wait, because a Wait there waits on itself (failure_literal_test.go). A Go
// that runs in a t.Run or f.Fuzz body after the body calls t.Parallel starts
// after the body of the test that called t.Run returns. The check reads it so
// only when every literal from the Go out to the test function is a t.Run or
// f.Fuzz body written in place and run on the t parameter of the function
// directly around it, never assigned or address-taken, the group is a local
// used only through method calls, and every literal that may Wait on it is
// called in place, run by t.Run or held by a local only ever called. Then only
// a Wait in that body, in a literal it runs, or after the t.Run of a subtest
// that never calls t.Parallel and on
// whose t the parallel subtest was started counts. A t.Parallel counts only as
// a statement of the body, not inside a branch, loop or literal, after no
// statement that may return. Any other step, such as a
// literal handed to a function, the group's address or a t.Cleanup that may
// Wait, keeps the reading of a body run before t.Run returns
// (compliant_literal_test.go, failure_literal_test.go). A Wait in that test's
// t.Cleanup alone is an expected false positive (failure_literal_test.go,
// ENG-1071). A Go
// inside a literal that runs after the outer Wait or alongside it (a saved
// literal called later that is also handed to another call or holds a TryGo,
// a deferred or t.Cleanup literal, another group's goroutine), a loop pass
// that reaches a Go written before t.Parallel after an earlier pass called it,
// a t.Parallel the check does not see, such as one in another package's
// helper or in a literal held by a local, a parallel body handed to a function
// that runs it with t.Run, a parallel literal handed to a function that calls it
// with a subtest's t, a Go in a literal that is not an in-place t.Run body, a
// t.Run on an alias, an embedding struct or an outer t, a t.Parallel inside a
// branch, a group
// whose address is taken or that is handed to a call, a literal holding a
// parallel subtest that escapes the locals the check follows,
// a group in a struct field waited by an exported method before a parallel
// subtest resumes, a package-level or wrapped group, a
// t.Fatal that skips the Wait, and a literal
// inside a function that returns only a non-nil error are documented gaps
// (knownmiss_literal_test.go), and so
// are a t.Fatal or t.Skip that skips the Wait outside any subtest and a helper
// that fails the test on some of its paths (knownmiss_fatal_test.go).
func TestCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nogoroutine.Analyzer,
		"ts-c02", "ts-c03", "ts-c03eg", "ts-c03go", "ts-c03ignore", "ts-c03ok",
		"ts-c03param", "ts-c03tests", "ts-c03verify", "ts-c03dead", "ts-c09")
}

// TestCountedLoopCorpus runs the TS-C09 start cases for the starts and loop
// shapes the ts-c09 corpus shows in one form only, and a package whose only
// starts sit in a capped pool.
//
// Goal: a counted loop whose count is a length, a call, or uncapped around a
// capped loop is silent at the start, since limitflow judges the count; a go
// statement or TryGo in a loop with no count, a range over a call's slice and
// a capped loop inside a loop with no count fail at the start; a comment
// waives nothing (ts-c09); a start in a capped pool still needs a goleak
// check (ts-c03counted).
func TestCountedLoopCorpus(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nogoroutine.Analyzer, "ts-c03counted")
}
