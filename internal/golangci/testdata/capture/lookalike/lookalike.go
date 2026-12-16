package lookalike

import (
	"example.com/application"
	"example.org/github.com/kapetan-io/errors"
)

// A module whose path merely starts with this one's is outside it: a wrapcheck finding.
func Use() error {
	if err := application.Open(); err != nil {
		return err
	}
	return nil
}

// A package whose path merely ends in the capture package's path doesn't capture.
func Rewrap() error {
	return errors.Wrap(application.Open())
}
