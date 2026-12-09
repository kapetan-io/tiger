package cap

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kapetan-io/errors"
)

// Captured with the capture package: no finding.
func Good(name string) error {
	if _, err := os.Stat(name); err != nil {
		return errors.With("name", name).Errorf("stat: %w", err)
	}
	return nil
}

func GoodWrap(name string) error {
	if _, err := os.Stat(name); err != nil {
		return errors.Wrap(err)
	}
	return nil
}

func GoodErrorf(name string) error {
	if _, err := os.Stat(name); err != nil {
		return errors.Errorf("stat %s: %w", name, err)
	}
	return nil
}

func GoodAttrWrap(name string) error {
	if _, err := os.Stat(name); err != nil {
		return errors.WithAttr(slog.String("name", name)).Wrap(err)
	}
	return nil
}

// Captured with fmt.Errorf: a forbidigo finding.
func FmtWrap(name string) error {
	if _, err := os.Stat(name); err != nil {
		return fmt.Errorf("stat: %w", err)
	}
	return nil
}

// Made with fmt.Errorf: a forbidigo finding.
func Fresh() error {
	return fmt.Errorf("nope")
}

// Made with the capture package: no finding.
func FreshErrorf() error {
	return errors.Errorf("nope %d", 1)
}
