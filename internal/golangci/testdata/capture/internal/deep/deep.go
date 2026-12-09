package deep

import (
	"example.com/app/store"
)

// A nested package returns another package's error as it is: no finding.
func Load() error {
	if err := store.Check("x"); err != nil {
		return err
	}
	return nil
}
