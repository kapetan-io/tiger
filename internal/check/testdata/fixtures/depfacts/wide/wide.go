// Package wide holds identifiers that wrap raw's bytes, so comparing one
// completely depends on raw's comparator comparing every field.
package wide

import (
	"cmp"

	"fixture.example/depfacts/raw"
)

type Wide struct {
	format int
	bytes  raw.Raw
}

func (w Wide) Compare(other Wide) int {
	return cmp.Or(cmp.Compare(w.format, other.format), w.bytes.Compare(other.bytes))
}
