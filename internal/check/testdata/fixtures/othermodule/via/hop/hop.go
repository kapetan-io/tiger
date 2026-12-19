// Package hop lives in a module tiger lists but never analyzes, and aliases
// raw2's types.
package hop

import "fixture.example/m/raw2"

type K = raw2.Good

type L = raw2.Loose
