package ledger_test

import (
	"maps"
	"slices"
	"testing"

	"fixture.example/depfacts/ledger"
	"fixture.example/depfacts/ledgertest"
)

func TestSortedEntries(t *testing.T) {
	m := map[ledgertest.Entry]bool{ledgertest.Of(ledger.Name("x")): true}
	if got := slices.SortedFunc(maps.Keys(m), ledgertest.Entry.Compare); len(got) != 1 {
		t.Fatal("one key sorts to one entry")
	}
}
