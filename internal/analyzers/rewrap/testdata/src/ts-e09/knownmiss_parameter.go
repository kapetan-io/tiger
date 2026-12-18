package fixture

import "fmt"

// known-miss: a parameter holds whatever the caller passed, and rewrap does
// not follow callers, so a wrap of it is silent even when every caller
// passes a module error.
func wrapParameter(err error) error {
	return fmt.Errorf("job: %w", err)
}

func callWrapParameter(key string) error {
	return wrapParameter(validate(key))
}
