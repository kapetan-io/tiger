package fixture // want package:`\[ts-c09writes.pool.size ts-c09writes/config.Config.Workers\] ceiling \[ts-c09writes.pool.size\]`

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
