// Package aaa's import path sorts before raw2's, and it sorts raw2's values
// through via's aliases for them.
package aaa

import (
	"maps"
	"slices"

	"example.com/via"
)

func Good(m map[via.K]bool) []via.K { return slices.SortedFunc(maps.Keys(m), via.K.Compare) }

func Loose(m map[via.L]bool) []via.L { return slices.SortedFunc(maps.Keys(m), via.L.Compare) }
