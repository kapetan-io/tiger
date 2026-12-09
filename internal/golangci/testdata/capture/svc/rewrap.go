package svc

import (
	"github.com/kapetan-io/errors"

	"example.com/app/store"
)

// A second wrap with the capture package: no wrapcheck finding. TS-E09 owns it.
func RewrapOnePackage(name string) error {
	if err := store.Check(name); err != nil {
		return errors.With("name", name).Errorf("checking: %w", err)
	}
	return nil
}

type holder struct{ err error }

// An outside error carried in a field, returned bare: wrapcheck cannot see where it came from.
func ViaField(h holder) error {
	return h.err
}
