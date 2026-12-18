package xerr

import "errors"

func Wrap(err error, msg string) error { return errors.Join(errors.New(msg), err) }
func New(msg string) error             { return errors.New(msg) }
