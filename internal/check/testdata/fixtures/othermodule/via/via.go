// Package via renames hop's names for raw2's types, so a package in m that
// imports via reaches raw2 only through two packages tiger never loads.
package via

import "example.com/via/hop"

type K = hop.K

type L = hop.L
