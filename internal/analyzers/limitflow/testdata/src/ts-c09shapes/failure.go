// Counts without a ceiling for the starts and spellings the ts-c09 corpus
// shows with one start only: a length with a go statement, TryGo and
// errgroup's Go; a config field read as an argument; a call to a
// same-package function in the loop header; an uncapped outer loop around a
// capped inner one; and a comment that reads like a waiver.
package fixture

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

func lengthGoStatement(requests []string) {
	for range len(requests) { // want `TS-C09: this length sets how many goroutines a loop starts`
		go work()
	}
}

func lengthErrgroup(requests []string) error {
	var group errgroup.Group
	for range len(requests) { // want `TS-C09: this length sets how many goroutines a loop starts`
		group.Go(func() error { return nil })
	}
	for i := 0; i < len(requests); i++ { // want `TS-C09: this length sets how many goroutines a loop starts`
		group.TryGo(func() error { return nil })
	}
	return group.Wait()
}

type config struct {
	workers int
}

var settings config

// The functional example Start(cfg.Workers): the finding lands on the field
// read the argument holds.
func fromConfig() {
	start(settings.workers) // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
}

func defaultWorkers() int {
	return configured
}

// The loop header is where a call enters.
func callInHeader() {
	var wg sync.WaitGroup
	for range defaultWorkers() { // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
		wg.Go(work)
	}
	wg.Wait()
}

// Every enclosing loop needs a ceiling, so an uncapped outer count fails
// even when the inner loop is capped.
func uncappedOuter() {
	var wg sync.WaitGroup
	for range configured { // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
		for range workersMax {
			wg.Go(work)
		}
	}
	wg.Wait()
}

// No directive or comment waives the rule.
func commentWaiver() {
	//tiger:pool the count is a fixed worker setting
	start(configured) // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
	//nolint:limitflow
	start(configured) // want `TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters`
}
