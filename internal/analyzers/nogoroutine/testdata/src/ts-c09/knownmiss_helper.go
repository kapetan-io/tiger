// known-miss: a loop that calls a helper which starts the goroutine starts
// one per item, but TS-C09 looks only at starts written inside the loop, so
// it stays silent.
package fixture

import "sync"

func startOne(wg *sync.WaitGroup, entry string) {
	wg.Go(func() { notifyOne(entry) })
}

func notifyThroughHelper(entries []string) {
	var wg sync.WaitGroup
	for _, entry := range entries {
		startOne(&wg, entry)
	}
	wg.Wait()
}
