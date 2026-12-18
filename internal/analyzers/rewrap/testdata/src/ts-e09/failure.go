// TS-E09 failure cases: each function wraps, with added text or with nothing
// added, an error that a function or method of this module returned.
package fixture

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kapetan-io/errors"
)

type store struct{ dir string }

func (s *store) get(key string) ([]byte, error) {
	raw, err := os.ReadFile(s.dir + "/" + key)
	if err != nil {
		return nil, errors.With("key", key).Wrap(err)
	}
	return raw, nil
}

func load(name string) ([]byte, error) {
	raw, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.Wrap(err)
	}
	return raw, nil
}

func validate(key string) error {
	if key == "" {
		return errors.Error("empty key")
	}
	return nil
}

func first[T any](items []T) (T, error) {
	if len(items) == 0 {
		var zero T
		return zero, errors.Error("no items")
	}
	return items[0], nil
}

func rewrapFmt(name string) error {
	if _, err := load(name); err != nil {
		return fmt.Errorf("loading %s: %w", name, err) // want `TS-E09: this adds text to the error from fixture.load, which our own module already captured — tiger expected it returned as it is — return err, or add only a field with errors.With\("key", v\).Wrap\(err\)`
	}
	return nil
}

// A %v verb puts the error's text inside a new one just as %w does.
func rewrapFmtValueVerb(name string) error {
	if _, err := load(name); err != nil {
		return fmt.Errorf("loading %s: %v", name, err) // want `TS-E09: this adds text to the error from fixture.load,`
	}
	return nil
}

func rewrapCaptureErrorf(name string) error {
	if _, err := load(name); err != nil {
		return errors.Errorf("loading %s: %w", name, err) // want `TS-E09: this adds text to the error from fixture.load,`
	}
	return nil
}

// A bare Wrap of a module error adds neither text nor a field.
func rewrapBare(key string) error {
	err := validate(key)
	if err != nil {
		return errors.Wrap(err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return nil
}

// Errorf after With adds text as well as the field.
func rewrapFieldAndText(key string) error {
	if err := validate(key); err != nil {
		return errors.With("key", key).Errorf("checking: %w", err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return nil
}

func rewrapAttrAndText(key string) error {
	if err := validate(key); err != nil {
		return errors.WithAttr(slog.String("key", key)).Errorf("checking: %w", err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return nil
}

func rewrapInline(key string) error {
	return errors.Errorf("checking: %w", validate(key)) // want `TS-E09: this adds text to the error from fixture.validate,`
}

// The message names a method with its type.
func rewrapMethod(s *store, key string) error {
	if _, err := s.get(key); err != nil {
		return fmt.Errorf("get %s: %w", key, err) // want `TS-E09: this adds text to the error from fixture.store.get,`
	}
	return nil
}

func rewrapGeneric(names []string) error {
	if _, err := first(names); err != nil {
		return fmt.Errorf("names: %w", err) // want `TS-E09: this adds text to the error from fixture.first,`
	}
	return nil
}

// err is assigned by two module calls in turn, and the message names the
// call whose error reaches the wrap.
func rewrapNamesTheReachingCall(key string) error {
	_, err := load(key)
	if err != nil {
		return err
	}
	err = validate(key)
	if err != nil {
		return fmt.Errorf("status: %w", err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return nil
}

// err first holds an outside error, whose wrap is the capture, and then a
// module error, whose wrap is a second one.
func rewrapAfterCapture(name string) ([]byte, error) {
	raw, err := os.ReadFile(name)
	if err != nil {
		return nil, errors.Wrap(err)
	}
	err = validate(string(raw))
	if err != nil {
		return nil, errors.Errorf("%s: %w", name, err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return raw, nil
}

// Both definitions that reach the wrap are module calls.
func rewrapEitherBranch(key string, strict bool) error {
	var err error
	if strict {
		err = validate(key)
	} else {
		_, err = load(key)
	}
	if err != nil {
		return fmt.Errorf("checking: %w", err) // want `TS-E09: this adds text to the error from fixture.validate,`
	}
	return nil
}

func rewrapAlias(key string) error {
	err := validate(key)
	cause := err
	return errors.Errorf("checking: %w", cause) // want `TS-E09: this adds text to the error from fixture.validate,`
}

func rewrapInFuncLiteral(keys []string) func() error {
	return func() error {
		if err := validate(keys[0]); err != nil {
			return fmt.Errorf("first key: %w", err) // want `TS-E09: this adds text to the error from fixture.validate,`
		}
		return nil
	}
}
