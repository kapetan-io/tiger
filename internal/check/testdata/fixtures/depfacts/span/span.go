// Package span has both an internal and an external test package, and its
// external tests sort by bound.Range, whose comparator reaches back into span.
package span

import "cmp"

type Point struct {
	line int
	col  int
}

func (p Point) Compare(other Point) int {
	return cmp.Or(cmp.Compare(p.line, other.line), cmp.Compare(p.col, other.col))
}

func At(line int) Point { return Point{line: line} }
