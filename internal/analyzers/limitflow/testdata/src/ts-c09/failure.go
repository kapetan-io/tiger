// Counts that set how many goroutines a loop starts with no ceiling where they
// enter: a package variable or a call in the loop header, an argument, a
// field write. Each finding lands on the expression the developer changes.
package fixture

import (
	"runtime"
	"sync"

	"golang.org/x/sync/errgroup"

	"ts-c09/pool"
)

var configured = 8

func work() {}

func packageVariable() {
	var wg sync.WaitGroup
	for range configured { // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
		wg.Go(work)
	}
	wg.Wait()
}

func cpuCount() {
	var wg sync.WaitGroup
	for range runtime.NumCPU() { // want `TS-C09: this value sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
}

// start's count is a parameter, so the loop prints nothing itself and every
// caller is judged at its argument.
func start(n int) { // want start:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func argument() {
	start(configured) // want `TS-C09: this value sets how many goroutines`
}

// The two counted loops the nogoroutine corpus accepts at the start, given
// callers here so the count is still judged.
func notifyGroupCounted(count int) { // want notifyGroupCounted:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func notifyRangeInt(count int) { // want notifyRangeInt:`\[0\] ceiling \[0\]`
	var group errgroup.Group
	for range count {
		group.Go(func() error { return nil })
	}
	_ = group.Wait()
}

func countedCallers() {
	notifyGroupCounted(configured) // want `TS-C09: this value sets how many goroutines`
	notifyRangeInt(configured)     // want `TS-C09: this value sets how many goroutines`
}

type cell struct {
	producers int
}

func (c *cell) run() {
	var wg sync.WaitGroup
	for range c.producers {
		wg.Go(work)
	}
	wg.Wait()
}

func fieldWrite(c *cell) {
	c.producers = configured // want `TS-C09: this value sets how many goroutines`
	c.run()
}

func fieldLiteral() {
	c := &cell{producers: configured} // want `TS-C09: this value sets how many goroutines`
	c.run()
}

// Across a package: the parameter and the field carry the demand.
func otherPackage() {
	pool.Start(configured, work)                       // want `TS-C09: this value sets how many goroutines`
	pool.Run(pool.Settings{Workers: configured}, work) // want `TS-C09: this value sets how many goroutines`
}

// A go statement counts as a start as well as a Go or TryGo call.
func goStatement(n int) { // want goStatement:`\[0\] ceiling \[0\]`
	for i := 0; i < n; i++ {
		go work()
	}
}

func goStatementCaller() {
	goStatement(configured) // want `TS-C09: this value sets how many goroutines`
}

func tryGo() {
	var group errgroup.Group
	for range configured { // want `TS-C09: this value sets how many goroutines`
		group.TryGo(func() error { return nil })
	}
	_ = group.Wait()
}

// A start inside a function literal is still the loop's work.
func startInLiteral() {
	var wg sync.WaitGroup
	for range configured { // want `TS-C09: this value sets how many goroutines`
		func() { wg.Go(work) }()
	}
	wg.Wait()
}

// A function literal's parameter bounds a plain loop but is no ceiling.
func literalParameter() {
	var wg sync.WaitGroup
	run := func(k int) {
		for range k { // want `TS-C09: this value sets how many goroutines`
			wg.Go(work)
		}
	}
	run(workersMax)
	wg.Wait()
}

// A count built by n++ is as large as whatever it counted.
func incremented(items []string) {
	n := 0
	for range items {
		n++ // want `TS-C09: this value sets how many goroutines`
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

// Neither limit of the loop has a ceiling. The ceiling is asked of the first
// limit, TS-S02's bound of both.
func twoTermsNeither(a, b int) { // want twoTermsNeither:`\[0 1\] ceiling \[0\]`
	var wg sync.WaitGroup
	for i := 0; i < a && i < b; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func twoTermsCaller() {
	twoTermsNeither(configured, configured) // want `TS-C09: this value sets how many goroutines` `TS-S02: this value reaches a loop limit`
}

// A constant too large for any loop to reach keeps TS-S02's finding and gets
// no TS-C09 line.
func huge() {
	var wg sync.WaitGroup
	for i := 0; i < 1<<62; i++ { // want `TS-S02: this value is too large for the loop to ever reach`
		wg.Go(work)
	}
	wg.Wait()
}
