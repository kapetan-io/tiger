// A count that is a length grows with the items, so it is never a ceiling,
// wherever it sits: in the loop header, in a variable, in an argument, in a
// helper's result, as a slice's range key, or as the maximum of a clamp.
package fixture

import (
	"sync"

	"ts-c09/pool"
)

func lengthInHeader(requests []string) {
	var wg sync.WaitGroup
	for range len(requests) { // want `TS-C09: this length sets how many goroutines a loop starts`
		wg.Go(work)
	}
	wg.Wait()
}

func lengthInVariable(requests []string) {
	n := len(requests) // want `TS-C09: this length sets how many goroutines`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func lengthArgument(requests []string) {
	start(len(requests)) // want `TS-C09: this length sets how many goroutines`
}

func count(requests []string) int { // want count:`\[\] length`
	return len(requests)
}

func lengthFromHelper(requests []string) {
	var wg sync.WaitGroup
	for range count(requests) { // want `TS-C09: this length sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
	start(pool.Count(requests)) // want `TS-C09: this length sets how many goroutines`
}

func rangeKey(requests []string) {
	last := 0
	for i := range requests { // want `TS-C09: this length sets how many goroutines`
		last = i
	}
	var wg sync.WaitGroup
	for range last {
		wg.Go(work)
	}
	wg.Wait()
}

// The maximum of a clamp must be a declared constant, not a length.
func clampedToLength(requests []string) {
	start(min(configured, len(requests))) // want `TS-C09: this value sets how many goroutines` `TS-C09: this length sets how many goroutines`
}

// Lowering n to a length never raises it, so n keeps the ceiling its callers
// must give it, the same as n = min(n, len(requests)).
func loweredToLength(n int, requests []string) { // want loweredToLength:`\[0\] ceiling \[0\]`
	if n > len(requests) {
		n = len(requests)
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func loweredCaller() {
	loweredToLength(workersMax, nil)
}
