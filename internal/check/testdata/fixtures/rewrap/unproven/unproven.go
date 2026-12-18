// Package unproven wraps errors whose origin TS-E09 cannot prove is a call
// into the module, one function per origin, so each wrap is silent.
package unproven

import (
	"context"
	"strconv"

	"github.com/kapetan-io/errors"

	"fixture.example/rewrap/store"
)

type job struct {
	err  error
	read func(queue string) ([]byte, error)
}

var lastFailure error

func Parameter(err error) error {
	return errors.Errorf("produce: %w", err)
}

func StructField(queue string) error {
	work := job{}
	_, work.err = store.Read(queue)
	return errors.Errorf("produce: %w", work.err)
}

func PackageVariable(queue string) error {
	_, lastFailure = store.Read(queue)
	return errors.Errorf("produce: %w", lastFailure)
}

func ChannelReceive(ctx context.Context, results <-chan error) error {
	select {
	case err := <-results:
		return errors.Errorf("produce: %w", err)
	case <-ctx.Done():
		return nil
	}
}

func FunctionValue(queue string) error {
	work := job{read: store.Read}
	if _, err := work.read(queue); err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}

func ModuleInterfaceMethod(reader store.Reader, queue string) error {
	if _, err := reader.Read(queue); err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}

func OriginsDisagree(queue string) error {
	var err error
	if queue != "" {
		_, err = strconv.Atoi(queue)
	} else {
		_, err = store.Read(queue)
	}
	if err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}
