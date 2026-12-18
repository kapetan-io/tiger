package exempt_test

import (
	"testing"

	"github.com/kapetan-io/errors"

	"fixture.example/rewrap/store"
)

func TestSecondWrapInATestFile(t *testing.T) {
	if _, err := store.Read("missing"); err != nil {
		t.Log(errors.Errorf("produce: %w", err))
	}
}
