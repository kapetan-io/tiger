// Package store sorts the keys of maps keyed by oid's identifiers.
package store

import (
	"maps"
	"slices"

	"fixture.example/depfacts/oid"
)

func SortedOIDs(m map[oid.OID]bool) []oid.OID {
	return slices.SortedFunc(maps.Keys(m), oid.OID.Compare)
}

func SortedPartials(m map[oid.Partial]bool) []oid.Partial {
	return slices.SortedFunc(maps.Keys(m), oid.Partial.Compare)
}
