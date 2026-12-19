// Package bound builds span ranges for span's tests. Its import path sorts
// before span's, and comparing a Range completely depends on span's comparator
// comparing every field.
package bound

import (
	"cmp"

	"fixture.example/depfacts/span"
)

type Range struct {
	start span.Point
	size  int
}

func (r Range) Compare(other Range) int {
	return cmp.Or(r.start.Compare(other.start), cmp.Compare(r.size, other.size))
}

func Of(start span.Point) Range { return Range{start: start} }
