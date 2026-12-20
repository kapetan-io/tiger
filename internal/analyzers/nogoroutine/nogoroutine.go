// Package nogoroutine enforces TS-C02, TS-C03 and TS-C09: every goroutine
// starts through a group that waits for it, packages that start goroutines
// check for leaks in their tests, and a loop that starts goroutines counts to
// a limit instead of running once per item. Whether that limit has a ceiling
// is limitflow's half of TS-C09.
package nogoroutine

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "nogoroutine",
	Doc: "TS-C02, TS-C03 and TS-C09: every goroutine starts through a group that waits " +
		"for it, and a loop that starts goroutines counts to a limit.",
	Run: run,
}

const (
	msgUnowned = "TS-C02: this go statement starts a goroutine nobody owns — start it with " +
		"wg.Go or errgroup.Go and Wait for the group"
	msgNoWaitFmt = "TS-C02: this %s starts a goroutine, but no Wait on the group is reached on " +
		"the success path — Wait before returning, or from an exported method like " +
		"Shutdown"
	msgPerItem = "TS-C09: this loop starts a goroutine per item, so a burst of items becomes " +
		"a burst of goroutines — put the items on a bounded queue and start a fixed number " +
		"of workers that drain it, such as for range workersMax"
	msgUncounted = "TS-C09: this loop starts a goroutine every time around and nothing " +
		"limits how many times it runs — start a fixed number of workers before the loop, " +
		"such as for range workersMax, and have the loop hand them work on a bounded queue"
	msgNoLeakCheck = "TS-C03: this package starts goroutines but its tests have no goleak " +
		"check — add a TestMain that calls goleak.VerifyTestMain(m)"
)

func run(pass *analysis.Pass) (any, error) {
	owners := newOwners(pass)
	counted := newLoops(pass)
	starts := []ast.Node{}
	for _, file := range pass.Files {
		var ancestors []ast.Node
		ast.Inspect(file, func(node ast.Node) bool {
			if node == nil {
				ancestors = ancestors[:len(ancestors)-1]
				return false
			}
			switch stmt := node.(type) {
			case *ast.GoStmt:
				check(pass, counted, stmt, ancestors)
				starts = append(starts, stmt)
			case *ast.SelectorExpr:
				if owners.checkStart(counted, stmt, ancestors) {
					starts = append(starts, stmt)
				}
			}
			ancestors = append(ancestors, node)
			return true
		})
	}
	checkHarness(pass, starts)
	return nil, nil
}

func check(pass *analysis.Pass, counted *loops, spawn *ast.GoStmt, ancestors []ast.Node) {
	if insideLoop(ancestors) && inTestFile(pass, spawn.Pos()) {
		return
	}
	if loop := counted.uncounted(ancestors); loop != nil {
		counted.report(spawn.Pos(), loop)
		return
	}
	pass.Report(analysis.Diagnostic{Pos: spawn.Pos(), Category: "TS-C02", Message: msgUnowned})
}
