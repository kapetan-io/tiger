// Package hop lives in a module tiger never loads and renames raw2's
// comparable types.
package hop

import "fixture.example/m/raw2"

type K = raw2.Good

type L = raw2.Loose
