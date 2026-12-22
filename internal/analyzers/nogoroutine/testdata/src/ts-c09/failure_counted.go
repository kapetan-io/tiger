// Loops a start still fails in: a loop over items or a loop with no count
// fails at the start, every enclosing loop needs a count, and a start in a
// counted loop is still held to TS-C02.
package fixture

import (
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"
)

var errTooMany = errors.New("too many workers")

// A capped loop nested inside a loop over items still starts a goroutine for
// every item.
func cappedInsideItems(batches [][]string) {
	var wg sync.WaitGroup
	for _, batch := range batches {
		for range workersMax {
			wg.Go(func() { notifyOne(batch[0]) }) // want `TS-C09: this loop starts a goroutine per item`
		}
	}
	wg.Wait()
}

// A counted loop inside a loop with no count runs without end.
func cappedInsideForever(ready func() bool) {
	var wg sync.WaitGroup
	for ready() {
		for range workersMax {
			wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
		}
		wg.Wait()
	}
}

func forever(accept func() string) {
	var wg sync.WaitGroup
	for {
		conn := accept()
		wg.Go(func() { notifyOne(conn) }) // want `TS-C09: this loop starts a goroutine every time around`
		if conn == "" {
			break
		}
	}
	wg.Wait()
}

func whileReady(ready func() bool) {
	var wg sync.WaitGroup
	for ready() {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
	}
	wg.Wait()
}

// A loop whose body writes the counter is not read as counted.
func counterWritten() {
	var wg sync.WaitGroup
	for i := 0; i < workersMax; i++ {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
		i++
	}
	wg.Wait()
}

func overChannel(jobs chan func()) {
	var wg sync.WaitGroup
	for job := range jobs {
		wg.Go(job) // want `TS-C09: this loop starts a goroutine per item`
	}
	wg.Wait()
}

func overMap(jobs map[string]func()) {
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Go(job) // want `TS-C09: this loop starts a goroutine per item`
	}
	wg.Wait()
}

func overString(text string) {
	var wg sync.WaitGroup
	for range text {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine per item`
	}
	wg.Wait()
}

// SetLimit is not read: the loop still runs once per item.
func limitedOverItems(entries []string) error {
	var group errgroup.Group
	group.SetLimit(workersMax)
	for _, entry := range entries {
		group.TryGo(func() error { notifyOne(entry); return nil }) // want `TS-C09: this loop starts a goroutine per item`
	}
	return group.Wait()
}

// A go statement in a counted loop starts a goroutine nobody owns.
func cappedGo() {
	for range workersMax {
		go work() // want `TS-C02: this go statement starts a goroutine nobody owns`
	}
}

// A capped pool nothing waits on.
func cappedUnwaited() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work) // want `TS-C02: this Go call starts a goroutine`
	}
}

// A counted loop outside a function declaration is never traced, so its
// count is not judged and the start fails.
var packageLiteral = func() {
	var wg sync.WaitGroup
	for range workersMax {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine per item`
	}
	for i := 0; i < workersMax; i++ {
		wg.Go(work) // want `TS-C09: this loop starts a goroutine every time around`
	}
	wg.Wait()
}
