package span_test

import (
	"maps"
	"slices"
	"testing"

	"fixture.example/depfacts/bound"
	"fixture.example/depfacts/span"
)

func TestSortedRanges(t *testing.T) {
	m := map[bound.Range]bool{bound.Of(span.At(1)): true}
	if got := slices.SortedFunc(maps.Keys(m), bound.Range.Compare); len(got) != 1 {
		t.Fatal("one key sorts to one range")
	}
}
