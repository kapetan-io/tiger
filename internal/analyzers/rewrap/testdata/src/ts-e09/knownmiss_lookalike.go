package fixture

import lookalike "lookalike/kapetan-io/errors"

// known-miss: a package whose path only ends in kapetan-io/errors is not the
// capture package, so rewrap does not read its functions as wraps.
func otherPackageWrap(key string) error {
	if err := validate(key); err != nil {
		return lookalike.Wrap(err)
	}
	return nil
}

func otherPackageErrorf(key string) error {
	if err := validate(key); err != nil {
		return lookalike.Errorf("checking: %w", err)
	}
	return nil
}
