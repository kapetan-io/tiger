package ext_test

import (
	"maps"
	"slices"
	"testing"

	"example.com/via/hop"
)

func TestSort(t *testing.T) {
	_ = slices.SortedFunc(maps.Keys(map[hop.K]bool{}), hop.K.Compare)
	_ = slices.SortedFunc(maps.Keys(map[hop.L]bool{}), hop.L.Compare)
}
