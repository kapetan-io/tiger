// Package raw holds the bytes under an identifier, comparable only through
// their own method.
package raw

import "cmp"

type Raw struct {
	high int
	low  int
}

func (r Raw) Compare(other Raw) int {
	return cmp.Or(cmp.Compare(r.high, other.high), cmp.Compare(r.low, other.low))
}
