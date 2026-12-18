package app

import "example.com/app/internal/deep"

// The root package returns a nested package's error as it is: no finding.
func Root() error {
	if err := deep.Load(); err != nil {
		return err
	}
	return nil
}
