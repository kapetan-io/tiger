package fixture

import "sync"

// A loop that counts down to a constant counts from its start, which
// limitflow judges, so it passes here.
func countDownToConstant(n int) {
	var wg sync.WaitGroup
	for i := n; i > 0; i-- {
		wg.Go(work)
	}
	wg.Wait()
}

// Counting up from a variable, or down to one, leaves the count to a value
// below the limit that nothing bounds, so the loop has no count.
func countUpFromVariable(n int) {
	var wg sync.WaitGroup
	for i := n; i < workersMax; i++ {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
	}
	wg.Wait()
}

func countDownToVariable(n, floor int) {
	var wg sync.WaitGroup
	for i := n; i > floor; i-- {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
	}
	wg.Wait()
}
