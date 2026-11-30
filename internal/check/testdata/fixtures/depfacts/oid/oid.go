// Package oid holds identifiers whose fields only their own methods can read,
// so another package can sort them completely only through those methods, and
// Formats draws a finding of its own when oid is in the run.
package oid

import (
	"bytes"
	"cmp"
)

type OID struct {
	format int
	raw    [4]byte
}

func (o OID) Compare(other OID) int {
	return cmp.Or(cmp.Compare(o.format, other.format), bytes.Compare(o.raw[:], other.raw[:]))
}

type Partial struct {
	format int
	raw    [4]byte
}

func (p Partial) Compare(other Partial) int {
	return cmp.Compare(p.format, other.format)
}

func Formats(m map[int]bool) []int {
	formats := make([]int, 0, len(m))
	for format := range m {
		formats = append(formats, format)
	}
	return formats
}
