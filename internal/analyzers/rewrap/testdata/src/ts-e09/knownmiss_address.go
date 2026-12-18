package fixture

import "github.com/kapetan-io/errors"

func fill(key string, into *error) { *into = validate(key) }

// known-miss: a variable whose address is passed to a call may be assigned
// by that call, so the error it holds has no provable origin.
func wrapAddressTaken(key string) error {
	var err error
	fill(key, &err)
	if err != nil {
		return errors.Errorf("checking: %w", err)
	}
	return nil
}
