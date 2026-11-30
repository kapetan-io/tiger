package lookup_test

import (
	"maps"
	"slices"
	"testing"

	"fixture.example/depfacts/keys"
	"fixture.example/depfacts/lookup"
)

// TestCountSortsKeys sorts keys before counting.
//
// Goal: Count matches the number of sorted keys.
func TestCountSortsKeys(t *testing.T) {
	sorted := slices.SortedFunc(maps.Keys(map[keys.Key]bool{}), keys.Key.Compare)
	loose := slices.SortedFunc(maps.Keys(map[keys.Loose]bool{}), keys.Loose.Compare)
	if lookup.Count(map[string]int{}) != len(sorted)+len(loose) {
		t.Fatal("count mismatch")
	}
}
