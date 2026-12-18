// Package errors stands in for github.com/kapetan-io/errors in the corpus,
// with the signatures of v0.4.0.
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
func New(text string) error                              { return stderrors.New(text) }
func Unwrap(err error) error                             { return stderrors.Unwrap(err) }
func (a *Attrs) With(args ...any) *Attrs                 { return a }
func (a *Attrs) WithAttr(attrs ...slog.Attr) *Attrs      { return a }
func (a *Attrs) Wrap(err error) error                    { return err }
func (a *Attrs) Error(msg string) error                  { return stderrors.New(msg) }
func (a *Attrs) Errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }
