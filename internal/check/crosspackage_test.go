package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kapetan-io/tiger/internal/command"
)

// TestCheckLedgerExampleIsClean covers acceptance criterion 1's baseline.
//
// Goal: patterns/ledger — every invariant asserted in production and
// violated by a test — exits 0 with no output once the whole-program
// rules register.
func TestCheckLedgerExampleIsClean(t *testing.T) {
	got := run(t, "check", "-C", "../../patterns/ledger", "./...")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}

// TestCheckUnassertedInvariantFailsA07 covers TS-A07 across packages.
//
// Goal: a ledger whose header.go asserts inv.HeaderSize nowhere — the
// const is still declared, and a test still violates it — exits 1 with
// one TS-A07 finding positioned at the const in the inv package, not at
// any call site.
func TestCheckUnassertedInvariantFailsA07(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/invariants", "./unasserted/...")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, "unasserted/inv/inv.go:9:2: TS-A07: invariant inv.HeaderSize is declared "+
		"but no function outside _test.go files asserts it — add "+
		"assert.Invariant(inv.HeaderSize, ...) where the property is established, or delete "+
		"the declaration — see `tiger pattern ledger`\n"+
		"tiger: 1 blocking\n", got.stdout)
}

// TestCheckSingleProductionAssertionSatisfiesA07 covers TS-A07's
// threshold: one production function, not two.
//
// Goal: a ledger that asserts inv.HeaderSize only in DecodeHeader exits 0.
func TestCheckSingleProductionAssertionSatisfiesA07(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/invariants", "./singlesite/...")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}

// TestCheckUnviolatedInvariantFailsA09 covers TS-A09 across packages.
//
// Goal: a ledger with no test calling assert.Violates on inv.HeaderChecksum
// exits 1 with one TS-A09 finding at the const.
func TestCheckUnviolatedInvariantFailsA09(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/invariants", "./unviolated/...")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, "unviolated/inv/inv.go:8:2: TS-A09: no test violates invariant "+
		"inv.HeaderChecksum — add a _test.go function that calls "+
		"assert.Violates(inv.HeaderChecksum, func() { ... }) — see `tiger pattern ledger`\n"+
		"tiger: 1 blocking\n", got.stdout)
}

// TestCheckWholeProgramOutputIsDeterministic covers state invariant 3 on
// a fixture that exercises every whole-program rule.
//
// Goal: two runs over the plugin-smoke fixture — which fires TS-A07 and
// TS-A09 through the finish step — are byte-identical.
func TestCheckWholeProgramOutputIsDeterministic(t *testing.T) {
	first := run(t, "check", "-C", "../../testdata/plugin-smoke", "./...")
	second := run(t, "check", "-C", "../../testdata/plugin-smoke", "./...")
	assert.Equal(t, command.ExitFindings, first.code)
	assert.Equal(t, first, second)
}

// TestCheckPluginSmokeFixtureFiresWholeProgramRules covers acceptance
// criterion 7's CLI half.
//
// Goal: tiger check on the plugin-smoke fixture exits 1 and
// reports TS-A07 and TS-A09 — so the plugin run's silence on those codes in
// CI is meaningful, not vacuous — alongside the findings the plugin does
// report.
func TestCheckPluginSmokeFixtureFiresWholeProgramRules(t *testing.T) {
	got := run(t, "check", "-C", "../../testdata/plugin-smoke", "./...")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	for _, code := range []string{"TS-A07", "TS-A09", "TS-S09"} {
		assert.Contains(t, got.stdout, code+":")
	}
}

// partialSortFinding is the depfacts fixture's one TS-T02 finding in store:
// Partial.Compare skips the raw field.
const partialSortFinding = "store/store.go:16:27: TS-T02: this iterator yields map entries " +
	"in a different order every run — pass it straight to slices.Sorted, or to " +
	"slices.SortedFunc with a comparator that compares every field with cmp.Compare — see " +
	"`tiger pattern sorted-map-output`\n"

// TestCheckDependencyFactsReachPackageAlone covers a fact exported by a
// dependency the run does not name.
//
// Goal: checking store alone accepts oid.OID.Compare as a comparator, because
// tiger still learns from oid that it compares every field; oid.Partial.Compare,
// which skips a field, is still flagged; and oid's own TS-T02 finding is not
// reported, since oid is not in the run.
func TestCheckDependencyFactsReachPackageAlone(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./store")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, partialSortFinding+"tiger: 1 blocking\n", got.stdout)
}

// TestCheckDependencyFactsMatchWholeRun covers the same fixture with the
// dependency in the run.
//
// Goal: store's findings are the same as when store is checked alone, and
// oid's own TS-T02 finding is reported now that oid is in the run.
func TestCheckDependencyFactsMatchWholeRun(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./oid", "./store")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, "oid/oid.go:31:2: TS-T02: this loop appends to a slice while ranging "+
		"over a map, and Go visits map entries in a different order every run, so the slice's "+
		"order varies — range over slices.Sorted(maps.Keys(m)) instead — see "+
		"`tiger pattern sorted-map-output`\n"+
		partialSortFinding+"tiger: 2 blocking\n", got.stdout)
}

// TestCheckDependencyFactsReachSeveralImportsDeep covers a fact that needs
// a fact from a dependency of a dependency.
//
// Goal: checking chain alone accepts wide.Wide.Compare as a comparator,
// because tiger learns from raw that raw.Raw.Compare compares every field and
// from wide that wide.Wide.Compare compares every field through it.
func TestCheckDependencyFactsReachSeveralImportsDeep(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./chain")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}

// looseSortFinding is the depfacts fixture's one TS-T02 finding in lookup's
// tests: keys.Loose.Compare skips the name field.
const looseSortFinding = "lookup/lookup_test.go:17:29: TS-T02: this iterator yields map " +
	"entries in a different order every run — pass it straight to slices.Sorted, or to " +
	"slices.SortedFunc with a comparator that compares every field with cmp.Compare — see " +
	"`tiger pattern sorted-map-output`\n"

// TestCheckDependencyFactsReachTestOnlyImport covers a dependency only a
// package's test files import.
//
// Goal: checking lookup alone accepts keys.Key.Compare in lookup's tests and
// still flags keys.Loose.Compare, which skips a field.
func TestCheckDependencyFactsReachTestOnlyImport(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./lookup")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, looseSortFinding+"tiger: 1 blocking\n", got.stdout)
}

// TestCheckTestOnlyImportMatchesWholeRun covers the same fixture with the
// test-only dependency in the run.
//
// Goal: lookup's findings are the same as when lookup is checked alone.
func TestCheckTestOnlyImportMatchesWholeRun(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./lookup", "./keys")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, looseSortFinding+"tiger: 1 blocking\n", got.stdout)
}

// TestCheckDependencyTestFilesAreNotChecked covers a dependency's own test
// files, which tiger reads only when the dependency is in the run.
//
// Goal: raw's internal test file draws TS-T12 when raw is checked, and
// nothing when only wide, which imports raw, is checked.
func TestCheckDependencyTestFilesAreNotChecked(t *testing.T) {
	named := run(t, "check", "-C", "testdata/fixtures/depfacts", "./raw")
	assert.Equal(t, command.ExitFindings, named.code)
	assert.Empty(t, named.stderr)
	assert.Equal(t, "raw/raw_test.go:1:9: TS-T12: this test file declares package raw, "+
		"which gives it every unexported name — declare package raw_test and test through "+
		"the exported API\n"+
		"tiger: 1 blocking\n", named.stdout)

	imported := run(t, "check", "-C", "testdata/fixtures/depfacts", "./wide")
	assert.Equal(t, command.ExitClean, imported.code)
	assert.Empty(t, imported.stdout)
	assert.Empty(t, imported.stderr)
}

// TestCheckFinishStepIgnoresDependencyFacts covers the finish step with a
// dependency that only a package's tests import.
//
// Goal: checking inv alone reports TS-A07 on inv.HeaderSize, because the
// assertion lives in header, which is not in the run; checking both packages
// is clean.
func TestCheckFinishStepIgnoresDependencyFacts(t *testing.T) {
	alone := run(t, "check", "-C", "testdata/fixtures/invariants", "./testimported/inv")
	assert.Equal(t, command.ExitFindings, alone.code)
	assert.Empty(t, alone.stderr)
	assert.Equal(t, "testimported/inv/inv.go:7:7: TS-A07: invariant inv.HeaderSize is "+
		"declared but no function outside _test.go files asserts it — add "+
		"assert.Invariant(inv.HeaderSize, ...) where the property is established, or delete "+
		"the declaration — see `tiger pattern ledger`\n"+
		"tiger: 1 blocking\n", alone.stdout)

	whole := run(t, "check", "-C", "testdata/fixtures/invariants", "./testimported/...")
	assert.Equal(t, command.ExitClean, whole.code)
	assert.Empty(t, whole.stdout)
	assert.Empty(t, whole.stderr)
}

// internalTestFinding is the ledger package's one finding, which every run
// naming ledger reports: its internal test file declares package ledger.
const internalTestFinding = "ledger/internal_test.go:1:9: TS-T12: this test file declares " +
	"package ledger, which gives it every unexported name — declare package ledger_test and " +
	"test through the exported API\n"

// TestCheckDependencyFactsReachExternalTestThroughHelper covers a helper that
// an external test package imports and that imports the package under test.
//
// Goal: ledger has an internal test file, so go list rebuilds ledgertest for
// ledger's tests under an ID with a " [ledger.test]" suffix. The external test
// package still runs after ledgertest exports that Entry.Compare compares
// every field, so sorting by it is accepted, with or without ledgertest in
// the run, even though "ledger_test" sorts before "ledgertest".
func TestCheckDependencyFactsReachExternalTestThroughHelper(t *testing.T) {
	alone := run(t, "check", "-C", "testdata/fixtures/depfacts", "./ledger")
	assert.Equal(t, command.ExitFindings, alone.code)
	assert.Empty(t, alone.stderr)
	assert.Equal(t, internalTestFinding+"tiger: 1 blocking\n", alone.stdout)

	whole := run(t, "check", "-C", "testdata/fixtures/depfacts", "./ledger", "./ledgertest")
	assert.Equal(t, alone, whole)
}

// spanInternalTestFinding is the span package's one finding, which every run
// naming span reports: its internal test file declares package span.
const spanInternalTestFinding = "span/internal_test.go:1:9: TS-T12: this test file declares " +
	"package span, which gives it every unexported name — declare package span_test and " +
	"test through the exported API\n"

// TestCheckDependencyFactsReachExternalTestThroughLoadedHelper covers a
// helper tiger loads only for its facts, which reads a fact from the package
// under test.
//
// Goal: span has an internal test file, so go list rebuilds bound for span's
// tests and lists it only as "bound [span.test]", while tiger loads bound
// itself. The loaded bound still runs after span records that Point.Compare
// compares every field, so span's external test may sort by
// bound.Range.Compare, even though "bound" sorts before "span".
func TestCheckDependencyFactsReachExternalTestThroughLoadedHelper(t *testing.T) {
	got := run(t, "check", "-C", "testdata/fixtures/depfacts", "./span")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, spanInternalTestFinding+"tiger: 1 blocking\n", got.stdout)
}

// spinLimitFinding is tuner's TS-S02 finding: tuning.Spins reaches the loop
// limit of spin.Spin with no upper bound.
const spinLimitFinding = "tuner/tuner.go:9:25: TS-S02: this value reaches a loop limit with " +
	"no upper bound where it enters — clamp it there, for example min(x, xMax), or reject it " +
	"with if x > xMax — see `tiger pattern clamped-limit`\n"

// TestCheckDependencyLoopLimitReachesPackageAlone covers TS-S02 reading a
// fact from a dependency the run does not name.
//
// Goal: checking tuner alone reports that tuning.Spins becomes spin.Spin's
// loop limit unbounded, the same finding the run naming spin reports, since
// tiger learns from spin that Spin's limit parameter bounds a loop.
func TestCheckDependencyLoopLimitReachesPackageAlone(t *testing.T) {
	alone := run(t, "check", "-C", "testdata/fixtures/depfacts", "./tuner")
	assert.Equal(t, command.ExitFindings, alone.code)
	assert.Empty(t, alone.stderr)
	assert.Equal(t, spinLimitFinding+"tiger: 1 blocking\n", alone.stdout)

	whole := run(t, "check", "-C", "testdata/fixtures/depfacts", "./tuner", "./spin")
	assert.Equal(t, alone, whole)
}

// looseThroughModuleFinding is the othermodule fixture's TS-T02 finding in a
// package that sorts by via.L.Compare, which reaches raw2.Loose.Compare and
// skips a field.
func looseThroughModuleFinding(pkg string) string {
	return pkg + "/" + pkg + ".go:14:65: TS-T02: this iterator yields map entries in a " +
		"different order every run — pass it straight to slices.Sorted, or to " +
		"slices.SortedFunc with a comparator that compares every field with cmp.Compare — " +
		"see `tiger pattern sorted-map-output`\n"
}

// TestCheckDependencyFactsReachThroughOtherModule covers a comparator a
// package reaches only through a chain of two packages in another module,
// neither of which tiger analyzes.
//
// Goal: aaa and zzz have the same body, and sort raw2's values through via,
// whose names for them come from via/hop. Both accept via.K.Compare and flag
// via.L.Compare, alone and together. Tiger runs packages with no import
// between them in import-path order, so if it ignored the imports that pass
// through via, aaa would run before raw2 and zzz after it.
func TestCheckDependencyFactsReachThroughOtherModule(t *testing.T) {
	const fixture = "testdata/fixtures/othermodule"
	for _, pkg := range []string{"aaa", "zzz"} {
		got := run(t, "check", "-C", fixture, "./"+pkg)
		assert.Equal(t, command.ExitFindings, got.code)
		assert.Empty(t, got.stderr)
		assert.Equal(t, looseThroughModuleFinding(pkg)+"tiger: 1 blocking\n", got.stdout)
	}

	both := run(t, "check", "-C", fixture, "./aaa", "./zzz")
	assert.Equal(t, command.ExitFindings, both.code)
	assert.Empty(t, both.stderr)
	assert.Equal(t, looseThroughModuleFinding("aaa")+looseThroughModuleFinding("zzz")+
		"tiger: 2 blocking\n", both.stdout)
}

// looseThroughHopFinding is ext's external test sorting by hop.L.Compare,
// which reaches raw2.Loose.Compare and skips a field.
const looseThroughHopFinding = "ext/ext_test.go:13:24: TS-T02: this iterator yields map " +
	"entries in a different order every run — pass it straight to slices.Sorted, or to " +
	"slices.SortedFunc with a comparator that compares every field with cmp.Compare — " +
	"see `tiger pattern sorted-map-output`\n"

// TestCheckDependencyFactsReachExternalTestThroughOtherModule covers an
// external test package that reaches a comparator only through a package in
// another module.
//
// Goal: ext holds only ext_test, which sorts raw2's values through hop's
// names for them. It accepts hop.K.Compare and flags hop.L.Compare, alone and
// in the whole run, even though "ext_test" sorts before "raw2".
func TestCheckDependencyFactsReachExternalTestThroughOtherModule(t *testing.T) {
	const fixture = "testdata/fixtures/othermodule"
	alone := run(t, "check", "-C", fixture, "./ext")
	assert.Equal(t, command.ExitFindings, alone.code)
	assert.Empty(t, alone.stderr)
	assert.Equal(t, looseThroughHopFinding+"tiger: 1 blocking\n", alone.stdout)

	whole := run(t, "check", "-C", fixture, "./...")
	assert.Equal(t, command.ExitFindings, whole.code)
	assert.Empty(t, whole.stderr)
	assert.Equal(t, looseThroughModuleFinding("aaa")+looseThroughHopFinding+
		looseThroughModuleFinding("zzz")+"tiger: 3 blocking\n", whole.stdout)
}
