// Package via aliases hop's names for raw2's types, so a package in
// fixture.example/m that imports via reaches raw2 only through two packages
// tiger lists but never analyzes.
package via

import "example.com/via/hop"

type K = hop.K

type L = hop.L
