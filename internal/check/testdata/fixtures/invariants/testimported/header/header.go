// Package header decodes a fixed-size header and asserts its size.
package header

import (
	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/testimported/inv"
)

const SizeBytes = 12

func Decode(target []byte) []byte {
	assert.Invariant(inv.HeaderSize, len(target) == SizeBytes)
	return target
}
