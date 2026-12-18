package drain

import (
	"github.com/kapetan-io/errors"

	"example.com/app/store"
)

func Drain(queue string) error {
	if err := store.Check(queue); err != nil {
		return errors.With("queue", queue).Wrap(err)
	}
	return nil
}

func Purge(queue string) error {
	if err := store.Check(queue); err != nil {
		return errors.Errorf("purge %s: %w", queue, err)
	}
	return nil
}
