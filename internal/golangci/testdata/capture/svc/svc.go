package svc

import (
	"fmt"
	"io"

	"example.com/app/store"
)

// An error from the module returned as it is: no finding.
func Bare(name string) error {
	if err := store.Check(name); err != nil {
		return err
	}
	return nil
}

// A second wrap with fmt.Errorf: a forbidigo finding. TS-E09 owns the second wrap.
func Rewrap(name string) error {
	if err := store.Check(name); err != nil {
		return fmt.Errorf("checking %s: %w", name, err)
	}
	return nil
}

// A method of an interface the module declares, returned as it is: no finding.
func ViaOwnInterface(r store.Reader, name string) ([]byte, error) {
	b, err := r.Read(name)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// A method of an interface declared outside the module, returned bare: a wrapcheck finding.
func ViaOutsideInterface(r io.Reader) error {
	_, err := r.Read(make([]byte, 1))
	if err != nil {
		return err
	}
	return nil
}

// A call through a function value, returned bare: wrapcheck cannot see where it came from.
func ViaFuncValue(f func() error) error {
	if err := f(); err != nil {
		return err
	}
	return nil
}
