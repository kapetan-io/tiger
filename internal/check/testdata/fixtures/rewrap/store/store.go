// Package store is where an error enters the fixture module from outside it.
package store

import (
	"os"

	"github.com/kapetan-io/errors"
)

type Reader interface {
	Read(queue string) ([]byte, error)
}

type Disk struct {
	Dir string
}

func (d Disk) Read(queue string) ([]byte, error) {
	return Read(d.Dir + "/" + queue)
}

func Read(queue string) ([]byte, error) {
	raw, err := os.ReadFile(queue)
	if err != nil {
		return nil, errors.With("queue", queue).Errorf("read queue: %w", err)
	}
	return raw, nil
}
