package inv_test

import (
	"testing"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/testimported/header"
	"github.com/kapetan-io/tiger/testimported/inv"
)

// TestShortBufferViolatesSize decodes an undersized buffer.
//
// Goal: a short buffer fails exactly the header-size invariant.
func TestShortBufferViolatesSize(t *testing.T) {
	assert.Violates(inv.HeaderSize, func() {
		header.Decode(make([]byte, header.SizeBytes-1))
	})
}
