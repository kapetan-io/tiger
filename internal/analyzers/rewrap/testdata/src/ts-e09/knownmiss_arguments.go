package fixture

import (
	stderrors "errors"
	"fmt"
	"os"
)

// known-miss: the second argument is an outside error held in its concrete
// type, so the wrap is that error's capture. rewrap reads only arguments of
// type error, and stays silent when another argument may hold an error.
func wrapConcreteOutsideError(key, path string) error {
	err := validate(key)
	_, statErr := os.Stat(path)
	var pathErr *os.PathError
	if err != nil && stderrors.As(statErr, &pathErr) {
		return fmt.Errorf("checking: %w: %w", err, pathErr)
	}
	return nil
}

// known-miss: a value of type any may hold an outside error.
func wrapAnyArgument(key string, extra any) error {
	if err := validate(key); err != nil {
		return fmt.Errorf("checking %v: %w", extra, err)
	}
	return nil
}

// known-miss: an argument list built apart from the call can be changed
// before the call, here to hold an outside error, so rewrap does not read it.
func wrapSpreadArguments(key, path string) error {
	err := validate(key)
	_, statErr := os.Stat(path)
	args := []any{err, nil}
	args[1] = statErr
	if err != nil {
		return fmt.Errorf("checking: %w: %w", args...)
	}
	return nil
}
