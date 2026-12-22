package fixture // want package:`\[ts-c09writes.cell.f ts-c09writes.other.f ts-c09writes.plain.n ts-c09writes.pool.size ts-c09writes/config.Config.Workers\] ceiling \[ts-c09writes.cell.f ts-c09writes.pool.size\]`

import "sync"

// Counting down from a constant, or from a clamped value, has a ceiling.
func countDownConstant() {
	var wg sync.WaitGroup
	for i := workersMax; i > 0; i-- {
		wg.Go(work)
	}
	wg.Wait()
}

func countDownClamped() {
	countDownFrom(min(configured, workersMax))
}

// The helper's result is known before the loop is judged, wherever the
// helper is declared, so min(n, limit()) has a ceiling and asks nothing of n.
func belowLimit(n int) {
	var wg sync.WaitGroup
	for range min(n, limit()) {
		wg.Go(work)
	}
	wg.Wait()
}

func belowLimitCaller(items []string) {
	belowLimit(len(items))
}

func limit() int { // want limit:`\[\] ceiling \[\]`
	return 8
}

// A helper's result reads a field that only a later loop makes a ceiling
// carrier. The loop that calls the helper comes first, so the first pass
// learns a demand on m from a result that has not settled, and the second
// pass drops it.
type cell struct {
	f int
}

func outer(p *cell, m int) {
	var wg sync.WaitGroup
	for i := 0; i < pick(p, m); i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func pick(p *cell, n int) int { // want pick:`\[\] ceiling \[\]`
	return min(p.f, n)
}

func reader(q *cell) {
	var wg sync.WaitGroup
	for i := 0; i < q.f; i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func useCell(items []string) {
	p := &cell{f: workersMax}
	outer(p, len(items))
	reader(p)
}

// A positional literal asks only for a ceiling, so a field only plain loops
// read keeps TS-S02's reading of its writes.
type plain struct {
	n int
}

func plainLoop(p plain) {
	for i := 0; i < p.n; i++ {
		_ = i
	}
}

func plainPositional() {
	plainLoop(plain{configured})
}

// A min that takes the field itself never raises it.
func minLowers(p *pool, items []string) {
	p.size = min(p.size, p.size+len(items))
}

// The count is at most first(c), so other.f needs no ceiling, whichever
// operand comes first and wherever the loop that makes cell.f a carrier is
// declared.
type other struct {
	f int
}

func loopFirst(c *cell, p *other) {
	var wg sync.WaitGroup
	for i := 0; i < min(p.f, first(c)); i++ {
		wg.Go(work)
	}
	wg.Wait()
}

func first(c *cell) int { // want first:`\[\] ceiling \[\]`
	return c.f
}

func setupOther(items []string) {
	c := &cell{f: workersMax}
	p := &other{}
	p.f = len(items)
	loopFirst(c, p)
	reader(c)
}
