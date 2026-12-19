// Package via lives in a module tiger never loads and renames raw2's
// comparable types, so a package in m reaches raw2 only through it.
package via

import "fixture.example/m/raw2"

type K = raw2.Good

type L = raw2.Loose
