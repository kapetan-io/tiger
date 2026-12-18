// TS-E09 compliant cases: an error from this module goes back as it is or
// with a field added, and an error from outside the module is wrapped once.
package fixture

import (
	stderrors "errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"

	"github.com/kapetan-io/errors"
)

// The capture: an outside error wrapped once where it enters.
func captureOutside(queue string) error {
	if _, err := os.Stat(queue); err != nil {
		return errors.With("queue", queue).Errorf("stat: %w", err)
	}
	return nil
}

func captureWithFmt(queue string) error {
	if _, err := os.Stat(queue); err != nil {
		return fmt.Errorf("stat %s: %w", queue, err)
	}
	return nil
}

func passAlong(queue string) error {
	if err := captureOutside(queue); err != nil {
		return err
	}
	return nil
}

// A wrap that adds only a field to a module error is allowed.
func addField(queue string) error {
	if err := captureOutside(queue); err != nil {
		return errors.With("queue", queue).Wrap(err)
	}
	return nil
}

func addAttr(queue string) error {
	if err := captureOutside(queue); err != nil {
		return errors.WithAttr(slog.String("queue", queue)).Wrap(err)
	}
	return nil
}

func addTwoFields(queue string, partition int) error {
	if err := captureOutside(queue); err != nil {
		return errors.With("queue", queue).With("partition", partition).Wrap(err)
	}
	return nil
}

// What only the handler knows goes in the log line.
func handle(log *slog.Logger, queue string) {
	if err := passAlong(queue); err != nil {
		log.Error("cannot drain the queue", "queue", queue, "error", err)
	}
}

// Printing a module error is handling it, not wrapping it.
func printFailure(w io.Writer, queue string) {
	if err := passAlong(queue); err != nil {
		fmt.Fprintf(w, "drain %s: %v\n", queue, err)
	}
}

func captureInterfaceMethod(r io.Reader) error {
	if _, err := r.Read(make([]byte, 1)); err != nil {
		return errors.Wrap(err)
	}
	return nil
}

// Joining a failure with a cleanup failure is not a wrap.
func closeAfter(f *os.File) error {
	err := passAlong(f.Name())
	return stderrors.Join(err, f.Close())
}

// A new error that wraps nothing.
func newError(n int) error {
	if n < 0 {
		return errors.Errorf("negative: %d", n)
	}
	return nil
}

// err holds the outside error on the path that reaches the wrap, and a
// module error only afterwards.
func captureThenCall(raw string) error {
	_, err := strconv.Atoi(raw)
	if err != nil {
		return errors.Errorf("count: %w", err)
	}
	err = validate(raw)
	return err
}

// The body assigns the result variable an outside error, so the wrap is its
// capture even though a deferred function literal also assigns it.
func captureNamedResult(f *os.File, raw string) (err error) {
	defer func() { err = stderrors.Join(err, f.Close()) }()
	_, err = strconv.Atoi(raw)
	if err != nil {
		return errors.Errorf("count: %w", err)
	}
	return validate(raw)
}

// The function literal runs before the wrap and assigns an outside error.
func captureAssignedByFuncLiteral(raw string) error {
	err := validate(raw)
	parse := func() { _, err = strconv.Atoi(raw) }
	parse()
	if err != nil {
		return errors.Errorf("count: %w", err)
	}
	return nil
}

// The function literal is deferred and also called, so its assignment of an
// outside error can reach the wrap.
func captureAssignedByDeferredAndCalled(raw string) (err error) {
	parse := func() { _, err = strconv.Atoi(raw) }
	defer parse()
	parse()
	if err != nil {
		return errors.Errorf("count: %w", err)
	}
	return validate(raw)
}

// Unwrap hands back whatever error is inside, which may be an outside one.
func captureUnwrapped(raw string) error {
	_, err := strconv.Atoi(raw)
	inner := errors.Unwrap(err)
	if inner != nil {
		return errors.Errorf("count: %w", inner)
	}
	return nil
}
