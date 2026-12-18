package fixture

import "github.com/kapetan-io/errors"

var lastFailure error

// known-miss: a package variable may be assigned anywhere, so the error it
// holds has no provable origin.
func wrapPackageVariable(key string) error {
	lastFailure = validate(key)
	return errors.Errorf("last failure: %w", lastFailure)
}
