// Package keys holds lookup keys whose fields only their own method reads; only
// lookup's tests import it, and Loose's method skips a field.
package keys

import "cmp"

type Key struct {
	id   int
	name string
}

func (k Key) Compare(other Key) int {
	return cmp.Or(cmp.Compare(k.id, other.id), cmp.Compare(k.name, other.name))
}

type Loose struct {
	id   int
	name string
}

func (l Loose) Compare(other Loose) int {
	return cmp.Compare(l.id, other.id)
}
