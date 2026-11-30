// Package tuner passes a caller's value to spin as its loop limit.
package tuner

import "fixture.example/depfacts/spin"

type Tuning struct{ Spins int }

func Run(tuning Tuning, done func() bool) error {
	return spin.Spin(done, tuning.Spins)
}
