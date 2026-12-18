package fixture

import "github.com/kapetan-io/errors"

type job struct {
	err  error
	load func() error
}

// known-miss: a struct field may be assigned anywhere, so the error it holds
// has no provable origin.
func wrapField(j *job, key string) error {
	j.err = validate(key)
	return errors.Errorf("job: %w", j.err)
}
