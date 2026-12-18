// Package rewrapped wraps an error from another package of its own module a
// second time, in each form TS-E09 reports.
package rewrapped

import (
	"fmt"

	"github.com/kapetan-io/errors"

	"fixture.example/rewrap/store"
)

func AddsText(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}

func AddsTextWithFmt(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return fmt.Errorf("produce: %w", err)
	}
	return nil
}

func AddsTextAndField(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.With("queue", queue).Errorf("produce: %w", err)
	}
	return nil
}

func AddsNothing(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.Wrap(err)
	}
	return nil
}

func FromMethod(disk store.Disk, queue string) error {
	if _, err := disk.Read(queue); err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}
