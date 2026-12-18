package fixture

import (
	"fmt"
	"testing"
)

// A second wrap in a _test.go file is not reported.
func TestSecondWrapInTestFile(t *testing.T) {
	if err := validate(""); err != nil {
		t.Log(fmt.Errorf("checking: %w", err))
	}
}
