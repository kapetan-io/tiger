// Loops over items or with no count, for the starts failure_counted.go shows
// in one form only: a go statement and TryGo in a loop with no count, a range
// over a call that returns a slice, and a capped loop inside one with no
// count.
package fixture

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

func foreverGo(accept func() string) {
	for {
		conn := accept()
		go notifyOne(conn) // want `TS-C09: this loop starts a goroutine every time around`
	}
}

func whileReadyTryGo(ready func() bool) error {
	var group errgroup.Group
	for ready() {
		group.TryGo(func() error { return nil }) // want `TS-C09: this loop starts a goroutine every time around`
	}
	return group.Wait()
}

func pending() []string { return nil }

func overCallResult() {
	var wg sync.WaitGroup
	for range pending() {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine per item`
	}
	wg.Wait()
}

func cappedGoInsideForever(ready func() bool) {
	for ready() {
		for range workersMax {
			go work() // want `TS-C09: this loop starts a goroutine every time around`
		}
	}
}

// A comment that reads like a waiver waives nothing.
func commentWaiver(entries []string) {
	var wg sync.WaitGroup
	for _, entry := range entries {
		//tiger:pool entries are few
		wg.Go(func() { notifyOne(entry) }) // want `TS-C09: this loop starts a goroutine per item`
	}
	wg.Wait()
}
