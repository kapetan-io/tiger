// Package raw2 holds values comparable only through their own methods: Good
// compares every field and Loose skips one.
package raw2

import "cmp"

type Good struct {
	high int
	low  int
}

func (g Good) Compare(other Good) int {
	return cmp.Or(cmp.Compare(g.high, other.high), cmp.Compare(g.low, other.low))
}

type Loose struct {
	high int
	low  int
}

func (l Loose) Compare(other Loose) int {
	return cmp.Compare(l.high, other.high)
}
