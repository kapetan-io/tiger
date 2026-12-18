// Package allowed handles an error from its own module in each way TS-E09
// accepts, and wraps an outside error once.
package allowed

import (
	stderrors "errors"
	"log/slog"
	"os"

	"github.com/kapetan-io/errors"

	"fixture.example/rewrap/nested"
	"fixture.example/rewrap/store"
)

func Untouched(queue string) error {
	_, err := store.Read(queue)
	return err
}

func AddsOnlyAField(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.With("queue", queue).Wrap(err)
	}
	return nil
}

func AddsOnlyAnAttr(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.WithAttr(slog.String("queue", queue)).Wrap(err)
	}
	return nil
}

func FirstWrapOfOutsideError(queue string) error {
	if _, err := os.Stat(queue); err != nil {
		return errors.Errorf("stat: %w", err)
	}
	return nil
}

func Joined(queue string, lock *os.File) error {
	_, err := store.Read(queue)
	return stderrors.Join(err, lock.Close())
}

func FirstWrapOfNestedModuleError(queue string) error {
	if err := nested.Open(queue); err != nil {
		return errors.Errorf("open: %w", err)
	}
	return nil
}
