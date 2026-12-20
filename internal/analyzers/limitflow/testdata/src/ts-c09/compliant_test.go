package fixture

import (
	"sync"
	"testing"
)

func TestFanOut(t *testing.T) {
	var wg sync.WaitGroup
	for range configured {
		wg.Go(work)
	}
	wg.Wait()
}
