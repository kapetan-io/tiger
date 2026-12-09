package store

import "os"

type Reader interface {
	Read(name string) ([]byte, error)
}

type Disk struct{}

// An outside error returned bare: a wrapcheck finding.
func (Disk) Read(name string) ([]byte, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func Check(name string) error {
	_, err := os.Stat(name)
	if err != nil {
		return err
	}
	return nil
}
