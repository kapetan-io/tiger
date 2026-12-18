// Package store is where an error enters the fixture module from outside it.
package store

import (
	"fmt"
	"os"
)

func Read(queue string) ([]byte, error) {
	raw, err := os.ReadFile(queue)
	if err != nil {
		return nil, fmt.Errorf("read queue %s: %w", queue, err)
	}
	return raw, nil
}
