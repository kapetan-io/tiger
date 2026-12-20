// A value that fails both TS-S02 and TS-C09 prints one line, the TS-C09 one,
// whichever loop comes first in the source: the clamp that clears TS-C09
// clears TS-S02 too.
package fixture

import "sync"

var requested = 4

type limits struct {
	workers int
}

// limits.workers reaches a plain loop and a goroutine loop.
func (l limits) plain() {
	for i := 0; i < l.workers; i++ {
		_ = i
	}
}

func (l limits) pool() {
	var wg sync.WaitGroup
	for range l.workers {
		wg.Go(work)
	}
	wg.Wait()
}

func sharedField() {
	l := limits{workers: requested} // want `TS-C09: this value sets how many goroutines`
	l.plain()
	l.pool()
}

func plainLoop(n int) { // want plainLoop:`\[0\]$`
	for i := 0; i < n; i++ {
		_ = i
	}
}

func goroutineLoop(n int) { // want goroutineLoop:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

// Two arguments are two values, each judged by the loop it feeds.
func separateArguments() {
	plainLoop(requested)     // want `TS-S02: this value reaches a loop limit with no upper bound`
	goroutineLoop(requested) // want `TS-C09: this value sets how many goroutines`
}

// The same value in one loop header that both rules judge.
func plainThenPool() {
	for range requested { // want `TS-S02: this value reaches a loop limit with no upper bound`
	}
	var wg sync.WaitGroup
	for range requested { // want `TS-C09: this value sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
}

func poolThenPlain() {
	var wg sync.WaitGroup
	for range requested { // want `TS-C09: this value sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
	for range requested { // want `TS-S02: this value reaches a loop limit with no upper bound`
	}
}

func both(n int) { // want both:`\[0\] ceiling \[0\]`
	for i := 0; i < n; i++ {
		_ = i
	}
	goroutineLoop(n)
}

func bothReversed(n int) { // want bothReversed:`\[0\] ceiling \[0\]`
	goroutineLoop(n)
	for i := 0; i < n; i++ {
		_ = i
	}
}

// One argument feeding a plain loop and a goroutine loop, in both orders.
func bothCaller() {
	both(requested)         // want `TS-C09: this value sets how many goroutines`
	bothReversed(requested) // want `TS-C09: this value sets how many goroutines`
}
