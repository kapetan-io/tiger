// Package ledgertest builds ledger entries for tests, and its import path sorts
// after ledger's external test package.
package ledgertest

import (
	"bytes"
	"cmp"

	"fixture.example/depfacts/ledger"
)

type Entry struct {
	size int
	raw  [4]byte
}

func (e Entry) Compare(other Entry) int {
	return cmp.Or(cmp.Compare(e.size, other.size), bytes.Compare(e.raw[:], other.raw[:]))
}

func Of(name ledger.Name) Entry { return Entry{size: len(name)} }
