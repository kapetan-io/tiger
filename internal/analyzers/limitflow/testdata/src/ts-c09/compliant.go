package fixture // want package:`\[ts-c09.cell.producers ts-c09.limits.workers\] ceiling \[ts-c09.cell.producers ts-c09.limits.workers\]`

// Goroutine loops whose count has a ceiling: a constant, or a value clamped
// against a declared maximum by min or by an if that rejects, wherever the
// clamp sits: in the loop's function, in a caller, in another package, or at
// a struct field's write. An if in the callee that rejects a large count
// clears the parameter, so rejectedInCallee asks nothing of its callers.

import (
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"

	"ts-c09/pool"
)

const workersMax = 16

var errTooMany = errors.New("too many workers")

func constant() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work)
	}
	for i := 0; i < workersMax; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func clampedInHeader() {
	var wg sync.WaitGroup
	for range min(configured, workersMax) {
		wg.Go(work)
	}
	wg.Wait()
}

func clampedInCaller() {
	start(min(configured, workersMax))
	notifyGroupCounted(min(configured, workersMax))
	notifyRangeInt(min(configured, workersMax))
}

func rejectedInCallee(n int) error {
	if n > workersMax {
		return errTooMany
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
	return nil
}

func rejectedCallers() {
	_ = rejectedInCallee(configured)
}

func clampedVariable() {
	n := configured
	n = min(n, workersMax)
	var group errgroup.Group
	for range n {
		group.Go(func() error { return nil })
	}
	_ = group.Wait()
}

func clampedField(c *cell) {
	c.producers = min(configured, workersMax)
	c.run()
	_ = &cell{producers: workersMax}
}

func otherPackageClamped() {
	pool.Start(min(configured, pool.WorkersMax), work)
	pool.Start(pool.Clamp(configured), work)
	pool.Run(pool.Settings{Workers: pool.Clamp(configured)}, work)
}

// A self-clamp against a length never raises the count, so the count keeps
// the ceiling its caller gave it.
func atMostOnePerJob(n int, jobs []string) { // want atMostOnePerJob:`\[\] ceiling \[0\]`
	n = min(n, len(jobs))
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func atMostOneCaller(jobs []string) {
	atMostOnePerJob(workersMax, jobs)
}

// A loop with two limits stops at the smaller, so one ceiling is enough.
func twoTerms() {
	var wg sync.WaitGroup
	for i := 0; i < configured && i < workersMax; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

// A helper that returns a clamped value carries its ceiling to the loop.
func capped(n int) int { // want capped:`\[\] ceiling \[\]`
	return min(n, workersMax)
}

func throughHelper() {
	var wg sync.WaitGroup
	for range capped(configured) {
		wg.Go(work)
	}
	wg.Wait()
}

// A plain loop still accepts a length: only a goroutine loop asks for a
// ceiling.
func plainLength(requests []string) {
	for i := 0; i < len(requests); i++ {
		_ = requests[i]
	}
}

// A goroutine loop in a test file is not judged (ADR-0019); see
// compliant_test.go.
