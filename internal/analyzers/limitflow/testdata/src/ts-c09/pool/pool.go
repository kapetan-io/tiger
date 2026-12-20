package pool // want package:`\[ts-c09/pool.Settings.Workers\] ceiling \[ts-c09/pool.Settings.Workers\]`

// pool starts a fixed number of workers whose count comes from its callers in
// another package, so the ceiling demand crosses a package.

import "sync"

// WorkersMax is the most workers a pool runs.
const WorkersMax = 16

// Start runs n workers. Its count is judged at each caller.
func Start(n int, work func()) { // want Start:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

// Clamp caps a requested count at WorkersMax.
func Clamp(n int) int { // want Clamp:`\[\] ceiling \[\]`
	return min(n, WorkersMax)
}

// Count returns how many items there are, which is a length.
func Count(items []string) int { // want Count:`\[\] length`
	return len(items)
}

// Settings carries a worker count to Run.
type Settings struct {
	Workers int
}

// Run starts the workers its settings name. The field is judged at each
// write.
func Run(settings Settings, work func()) {
	var wg sync.WaitGroup
	for range settings.Workers {
		wg.Go(work)
	}
	wg.Wait()
}

// Idle is a known miss: its count is a parameter and nothing calls it, so the
// count is never judged.
func Idle(n int, work func()) { // want Idle:`\[0\] ceiling \[0\]`
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}
