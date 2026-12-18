package fixture

import "github.com/kapetan-io/errors"

type keyError struct{ key string }

func (e *keyError) Error() string { return "bad key " + e.key }

func checkKey(key string) *keyError {
	if key == "" {
		return &keyError{key: key}
	}
	return nil
}

// known-miss: a value of this module's own error type is not a call that
// returned an error, so rewrap does not trace it.
func wrapOwnErrorType(key string) error {
	return errors.Errorf("checking: %w", &keyError{key: key})
}

// known-miss: the call returns the module's own error type, not error, and
// rewrap reads only arguments of type error.
func wrapOwnErrorTypeFromCall(key string) error {
	if failed := checkKey(key); failed != nil {
		return errors.Errorf("checking: %w", failed)
	}
	return nil
}
