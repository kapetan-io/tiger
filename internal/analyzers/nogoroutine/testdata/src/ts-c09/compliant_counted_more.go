// Counted loops silent at the start whose count limitflow rejects where it
// enters: a length, a call, and an uncapped count around a capped one. The
// start fails only through limitflow, so nogoroutine prints nothing here.
package fixture

import (
	"runtime"
	"sync"
)

func lengthPool(requests []string) {
	var wg sync.WaitGroup
	for range len(requests) {
		wg.Go(work)
	}
	wg.Wait()
}

func cpuPool() {
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(work)
	}
	wg.Wait()
}

func uncappedAroundCapped(requested int) {
	var wg sync.WaitGroup
	for i := 0; i < requested; i++ {
		for range workersMax {
			wg.Go(work)
		}
	}
	wg.Wait()
}
