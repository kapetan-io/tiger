package fixture

import "github.com/kapetan-io/errors"

// known-miss: a call through a function value held in a struct field has no
// callee tiger can resolve, even when the value is a function of this module.
func wrapFuncValue(key string) error {
	check := validate
	j := job{load: func() error { return check(key) }}
	if err := j.load(); err != nil {
		return errors.Errorf("job: %w", err)
	}
	return nil
}

// known-miss: a function literal called where it is written is a call
// through a function value too.
func wrapFuncLiteralCall(key string) error {
	err := func() error { return validate(key) }()
	if err != nil {
		return errors.Errorf("job: %w", err)
	}
	return nil
}
