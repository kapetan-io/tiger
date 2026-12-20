// A loop that counts to a limit clears TS-C09 at the goroutine start: a fixed
// number of workers is the shape the rule asks for. Whether the count has a
// ceiling is judged where the count enters, by limitflow, so a count that is
// a parameter passes here whatever its callers pass.
package fixture

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

const workersMax = 16

type pool struct{ workers int }

func work() {}

func constantPool() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work)
	}
	wg.Wait()
}

func clampedPool(requested int) {
	var wg sync.WaitGroup
	for range min(requested, workersMax) {
		wg.Go(work)
	}
	wg.Wait()
}

func rejectingPool(requested int) error {
	if requested > workersMax {
		return errTooMany
	}
	var wg sync.WaitGroup
	for i := 0; i < requested; i++ {
		wg.Go(work)
	}
	wg.Wait()
	return nil
}

func fieldPool(p *pool) {
	var wg sync.WaitGroup
	for range p.workers {
		wg.Go(work)
	}
	wg.Wait()
}

// notifyGroupCounted and notifyRangeInt count to a parameter nothing calls,
// so nothing judges the count; limitflow's ts-c09 corpus gives the same shape
// a caller and judges the argument.
func notifyGroupCounted(count int) {
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Go(func() { notifyOne("tick") })
	}
	wg.Wait()
}

func notifyRangeInt(count int) {
	var wg sync.WaitGroup
	for range count {
		wg.Go(func() { notifyOne("tick") })
	}
	wg.Wait()
}

func tryPool() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work)
	}
	wg.Wait()
	var group errgroup.Group
	for range workersMax {
		group.TryGo(func() error { return nil })
	}
	_ = group.Wait()
}

func errgroupPool(requested int) error {
	var group errgroup.Group
	for i := 0; i < min(requested, workersMax); i++ {
		group.Go(func() error { work(); return nil })
	}
	return group.Wait()
}

// Two counted loops around one start: each has a limit.
func nestedPools() {
	var wg sync.WaitGroup
	for range workersMax {
		for i := 0; i < 2; i++ {
			wg.Go(work)
		}
	}
	wg.Wait()
}
