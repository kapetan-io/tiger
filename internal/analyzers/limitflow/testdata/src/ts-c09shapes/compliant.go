package fixture // want package:`\[ts-c09shapes.cell.producers ts-c09shapes.generatedCell.producers\] ceiling \[ts-c09shapes.cell.producers\]`

// Ceilings for every goroutine start the rule names (a go statement, Go and
// TryGo on sync.WaitGroup and errgroup.Group), and clamps the ts-c09 corpus
// shows only in the callee or with min: an if that rejects in the caller by
// return or panic, an if that rejects before a field write, a clamp of a
// dereferenced flag value, and a constant as the first of two limits.

import (
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"
)

const workersMax = 16

var configured = 8

var errTooMany = errors.New("too many workers")

func work() {}

// start's count is a parameter, so each caller is judged at its argument.
func start(n int) { // want start:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func goStatementConstant() {
	for range workersMax {
		go work()
	}
	for range min(configured, workersMax) {
		go work()
	}
}

func errgroupConstant() error {
	var group errgroup.Group
	for range workersMax {
		group.Go(func() error { return nil })
	}
	for range min(configured, workersMax) {
		group.TryGo(func() error { return nil })
	}
	return group.Wait()
}

func rejectedInCallerByReturn() error {
	n := configured
	if n > workersMax {
		return errTooMany
	}
	start(n)
	return nil
}

func rejectedInCallerByPanic() {
	n := configured
	if n > workersMax {
		panic("too many workers")
	}
	start(n)
}

type cell struct {
	producers int
}

func (c *cell) run() {
	var wg sync.WaitGroup
	for range c.producers {
		wg.Go(work)
	}
	wg.Wait()
}

func fieldRejected() error {
	n := configured
	if n > workersMax {
		return errTooMany
	}
	c := &cell{producers: n}
	c.run()
	return nil
}

var producersFlag = new(int)

const producersMax = 8

func fieldFromFlag(c *cell) {
	c.producers = min(*producersFlag, producersMax)
	c.run()
}

func constantFirstOfTwo() {
	var wg sync.WaitGroup
	for i := 0; i < workersMax && i < configured; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

// Two capped loops around one start: each limit is a ceiling.
func nestedCapped() {
	var wg sync.WaitGroup
	for range workersMax {
		for range min(configured, workersMax) {
			wg.Go(work)
		}
	}
	wg.Wait()
}
