package newerr

import (
	stderrors "errors"
	"fmt"
	"os"

	"github.com/kapetan-io/errors"

	"example.org/xerr"
)

var ErrStdSentinel = stderrors.New("std sentinel")

var ErrOneSentinel = errors.New("one-package sentinel")

func StdNew() error { return stderrors.New("std new") }

func OneNew() error { return errors.New("one-package new") }

func OneError() error { return errors.Error("one-package error") }

func FmtNew() error { return fmt.Errorf("fmt new %d", 1) }

func FmtWrap() error {
	if _, err := os.Stat("x"); err != nil {
		return fmt.Errorf("stat: %w", err)
	}
	return nil
}

func ThirdWrap() error {
	if _, err := os.Stat("x"); err != nil {
		return xerr.Wrap(err, "stat")
	}
	return nil
}

func ThirdNew() error { return xerr.New("third new") }

func Join() error {
	_, a := os.Stat("a")
	_, b := os.Stat("b")
	return stderrors.Join(a, b)
}

func AttrsWrap() error {
	if _, err := os.Stat("x"); err != nil {
		return errors.With("k", 1).Wrap(err)
	}
	return nil
}

func AttrsError() error { return errors.With("k", 1).Error("made") }

func FmtNotReturned() {
	fmt.Println(fmt.Errorf("logged"))
}
