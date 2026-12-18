// Package errors has an import path that ends in kapetan-io/errors and is
// not the capture package, so its Wrap and Errorf are not wraps to TS-E09.
package errors

import "fmt"

func Wrap(err error) error                    { return err }
func Errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }
