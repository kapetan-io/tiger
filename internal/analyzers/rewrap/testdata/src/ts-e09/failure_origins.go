// TS-E09 failure cases for the two origins rewrap proves beyond a plain
// module call: an error made in the same function, and a result variable a
// deferred function literal also assigns.
package fixture

import (
	stderrors "errors"
	"fmt"
	"os"

	"github.com/kapetan-io/errors"
)

func readTests(dir string) ([]string, error) {
	if dir == "" {
		return nil, errors.Error("no directory")
	}
	return []string{dir}, nil
}

// One definition is a module call and the other is made here. Both are this
// module's, and the message names the call.
func rewrapCallOrMadeHere(dir string) error {
	tests, err := readTests(dir)
	if err == nil && len(tests) == 0 {
		err = fmt.Errorf("no go.mod in %s", dir)
	}
	if err != nil {
		return fmt.Errorf("cannot read the tests: %w", err) // want `TS-E09: this adds text to the error from fixture.readTests,`
	}
	return nil
}

// The first wrap is the capture of the outside error, so the second wrap is
// of an error this function made.
func rewrapOwnCapture(name string) error {
	_, err := os.Stat(name)
	if err != nil {
		captured := errors.Wrap(err)
		return errors.Errorf("stat %s: %w", name, captured) // want `TS-E09: this adds text to the error from errors.Wrap,`
	}
	return nil
}

func rewrapNewError(name string) error {
	err := stderrors.New("no name")
	if name == "" {
		return fmt.Errorf("checking: %w", err) // want `TS-E09: this adds text to the error from errors.New,`
	}
	return nil
}

// The deferred function literal assigns err after the body has finished, so
// only the body's assignment reaches the wrap.
func rewrapNamedResult(f *os.File, name string) (err error) {
	defer func() { err = stderrors.Join(err, f.Close()) }()
	_, err = load(name)
	if err != nil {
		return fmt.Errorf("again: %w", err) // want `TS-E09: this adds text to the error from fixture.load,`
	}
	return nil
}

// A local variable that only ever holds one function of this module is a
// call tiger resolves.
func rewrapLocalFuncValue(key string) error {
	check := validate
	if err := check(key); err != nil {
		return errors.Errorf("checking: %w", err) // want `TS-E09: this adds text to the error from fixture\.validate,`
	}
	return nil
}

// A field-only wrap captures the outside error, so text added after it is a
// second wrap.
func rewrapAfterFieldOnlyCapture(path string) error {
	_, err := os.Stat(path)
	if err != nil {
		err = errors.With("path", path).Wrap(err)
		return errors.Errorf("stat: %w", err) // want `TS-E09: this adds text to the error from errors\.Attrs\.Wrap,`
	}
	return nil
}
