package newerr

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// A test file gets no wrapcheck and no TS-E03 forbidigo finding.
func testHelper() error {
	if _, err := os.Stat("x"); err != nil {
		return fmt.Errorf("stat: %w", err)
	}
	return errors.New("made in a test")
}

// The test exclusion is keyed on TS-E03, so the other bans still hold here.
func testSleep() {
	time.Sleep(time.Millisecond)
}
