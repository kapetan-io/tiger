// Package errors stands in for github.com/kapetan-io/errors, with the
// signatures of v0.4.0, so the fixture needs no network.
package errors

import (
	stderrors "errors"
	"fmt"
	"log/slog"
)

type Attrs struct{}

func With(args ...any) *Attrs                            { return &Attrs{} }
func WithAttr(attrs ...slog.Attr) *Attrs                 { return &Attrs{} }
func Wrap(err error) error                               { return err }
func Errorf(format string, args ...any) error            { return fmt.Errorf(format, args...) }
func Error(msg string) error                             { return stderrors.New(msg) }
func (a *Attrs) Wrap(err error) error                    { return err }
func (a *Attrs) Errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }
