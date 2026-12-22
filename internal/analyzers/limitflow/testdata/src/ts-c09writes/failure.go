package fixture

// Counts with no ceiling that only a loop's direction, a field's other
// writes, a growing local or another package's write reveal.

import (
	"sync"

	"ts-c09writes/config"
)

const workersMax = 16

var configured = 8

func work() {}

// Counting down, the count is where the counter starts.
func countDown(items []string) {
	var wg sync.WaitGroup
	for i := len(items); i > 0; i-- { // want `TS-C09: this length sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
}

func countDownFrom(n int) { // want countDownFrom:`\[\] ceiling \[0\]`
	var wg sync.WaitGroup
	for i := n; i > 0; i-- {
		wg.Go(work)
	}
	wg.Wait()
}

func countDownCaller() {
	countDownFrom(configured) // want `TS-C09: this value sets how many goroutines`
}

type pool struct {
	size int
}

func (p *pool) run() {
	var wg sync.WaitGroup
	for range p.size {
		wg.Go(work)
	}
	wg.Wait()
}

// A positional literal writes the field as a keyed one does.
func positional(items []string) *pool {
	return &pool{len(items)} // want `TS-C09: this length sets how many goroutines`
}

// Growing the field once per item has no ceiling, whatever it adds.
func incremented(p *pool, items []string) {
	for range items {
		p.size++ // want `TS-C09: this value sets how many goroutines`
	}
}

func added(p *pool, items []string) {
	for range items {
		p.size += 1 // want `TS-C09: this value sets how many goroutines`
	}
}

// A local grown once per item has no ceiling either.
func grownLocal(items []string) {
	n := 0
	for range items {
		n += 1 // want `TS-C09: this value sets how many goroutines`
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

// The config package wrote this field from a length before this package was
// checked, so the read is where the count has no ceiling.
func fromConfig(items []string) {
	c := config.FromItems(items)
	var wg sync.WaitGroup
	for range c.Workers { // want `TS-C09: this value sets how many goroutines`
		wg.Go(work)
	}
	wg.Wait()
}

// Every compound write grows or may grow the field, and so does a write that
// reads the field itself.
func multiplied(p *pool) {
	p.size *= 2 // want `TS-C09: this value sets how many goroutines`
}

func subtracted(p *pool, step int) { // want subtracted:`\[1\]$`
	p.size -= step // want `TS-C09: this value sets how many goroutines`
}

func readsItself(p *pool) {
	p.size = p.size + 1 // want `TS-C09: this value sets how many goroutines`
}

func parenthesized(p *pool, items []string) {
	for range items {
		(p.size)++ // want `TS-C09: this value sets how many goroutines`
	}
}

// An element of a slice of pointers elides &pool.
func elided() []*pool {
	return []*pool{{configured}} // want `TS-C09: this value sets how many goroutines`
}

// Lowering keeps n's ceiling only when it is the first thing the if body
// does, so the condition still describes the value assigned.
func reassignedFirst(items []string) {
	n := workersMax
	x := 1
	if n > x {
		x = len(items) // want `TS-C09: this length sets how many goroutines`
		n = x
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

// A min that does not take the field itself can still raise it.
func minGrows(p *pool, items []string) {
	p.size = min(p.size+1, len(items)) // want `TS-C09: this value sets how many goroutines`
}

// A guard that calls a function may compare one value and assign another.
func guardCalls(n int) { // want guardCalls:`\[0\] ceiling \[0\]`
	if n > next() {
		n = next() // want `TS-C09: this value sets how many goroutines`
	}
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func callGuard() {
	guardCalls(workersMax)
}

func next() int {
	return configured
}
