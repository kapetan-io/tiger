// Package spin holds a loop whose limit comes from its caller.
package spin

import "errors"

var errCapHit = errors.New("cap hit")

func Spin(done func() bool, limit int) error {
	for i := 0; i < limit; i++ {
		if done() {
			return nil
		}
	}
	return errCapHit
}
