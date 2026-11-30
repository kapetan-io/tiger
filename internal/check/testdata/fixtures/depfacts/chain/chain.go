// Package chain sorts the keys of maps keyed by wide's identifiers, two
// imports above raw.
package chain

import (
	"maps"
	"slices"

	"fixture.example/depfacts/wide"
)

func SortedWides(m map[wide.Wide]bool) []wide.Wide {
	return slices.SortedFunc(maps.Keys(m), wide.Wide.Compare)
}
