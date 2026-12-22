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

// A loop that counts up counts to its limit, whatever it starts from, as in a
// loop over pairs. A very negative start is a known gap.
func countUpFromVariable(n int) {
	var wg sync.WaitGroup
	for i := n; i < workersMax; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func pairs() {
	var wg sync.WaitGroup
	for i := 0; i < workersMax; i++ {
		for j := i + 1; j < workersMax; j++ {
			wg.Go(work)
		}
	}
	wg.Wait()
}

// Counting down to a variable leaves the count to a value nothing bounds, so
// the loop has no count.

func countDownToVariable(n, floor int) {
	var wg sync.WaitGroup
	for i := n; i > floor; i-- {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
	}
	wg.Wait()
}
