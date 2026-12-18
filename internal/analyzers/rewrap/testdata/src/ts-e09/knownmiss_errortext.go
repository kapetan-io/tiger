package fixture

import "fmt"

// known-miss: a new error built from a module error's text passes no error
// argument, so it is not a wrap rewrap reads.
func wrapErrorText(key string) error {
	if err := validate(key); err != nil {
		return fmt.Errorf("checking: %s", err.Error())
	}
	return nil
}
