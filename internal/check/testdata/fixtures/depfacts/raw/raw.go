// Package raw holds a value comparable only through its own method, and its
// internal test file draws a finding only when raw is in the run.
package raw

import "cmp"

type Raw struct {
	high int
	low  int
}

func (r Raw) Compare(other Raw) int {
	return cmp.Or(cmp.Compare(r.high, other.high), cmp.Compare(r.low, other.low))
}
