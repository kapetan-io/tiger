// A start in a loop TS-C09 accepts is still a goroutine start for TS-C03, so
// a package whose only starts sit in a capped pool still needs a leak check.
package fixture

import "sync"

const workersMax = 16

func work() {}

func pool() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work) // want `TS-C03: this package starts goroutines but its tests have no goleak check`
	}
	wg.Wait()
}
