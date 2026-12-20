package fixture

import "testing"

// A test file's call with an uncapped count stays silent for TS-C09
// (ADR-0019), as a goroutine loop written in a test file does.
func TestStartUncapped(t *testing.T) {
	start(configured)
	start(len(t.Name()))
}
