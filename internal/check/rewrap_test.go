package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kapetan-io/tiger/internal/command"
)

// rewrapFixture is a module with a go.mod, so tiger check knows the module
// path and a call into another package of the module counts as the module's.
const rewrapFixture = "testdata/fixtures/rewrap"

// rewrapTail is the part of every TS-E09 line after the name of the call
// whose error is wrapped.
const rewrapTail = ", which our own module already captured — tiger expected it returned as it " +
	"is — return err, or add only a field with errors.With(\"key\", v).Wrap(err)\n"

// TestCheckReportsSecondWrapOfModuleError covers the TS-E09 finding.
//
// Goal: a function that wraps an error it got from a call into another
// package of its own module gets one TS-E09 line per wrap and the run exits
// 1: a wrap that adds text with errors.Errorf, with fmt.Errorf, or with
// errors.With(...).Errorf, a bare errors.Wrap that adds nothing, and a wrap
// of an error from a method of a module type. Each line says to return the
// error as it is or to add only a field.
func TestCheckReportsSecondWrapOfModuleError(t *testing.T) {
	got := run(t, "check", "-C", rewrapFixture, "./rewrapped/...")
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	const adds = ": TS-E09: this adds text to the error from "
	assert.Equal(t, "rewrapped/rewrapped.go:15:23"+adds+"store.Read"+rewrapTail+
		"rewrapped/rewrapped.go:22:20"+adds+"store.Read"+rewrapTail+
		"rewrapped/rewrapped.go:29:44"+adds+"store.Read"+rewrapTail+
		"rewrapped/rewrapped.go:36:21"+adds+"store.Read"+rewrapTail+
		"rewrapped/rewrapped.go:43:23"+adds+"store.Disk.Read"+rewrapTail+
		"tiger: 5 blocking\n", got.stdout)
}

// TestCheckAllowsHandlingAModuleErrorWithoutAddingText covers what TS-E09
// accepts.
//
// Goal: returning a module error untouched, wrapping it with only a field
// through errors.With(...).Wrap or errors.WithAttr(...).Wrap, joining it
// with errors.Join, and the first wrap of an error from outside the module
// all pass with exit 0. A module nested below this one, whose import path
// starts with this module's path, is outside it too.
func TestCheckAllowsHandlingAModuleErrorWithoutAddingText(t *testing.T) {
	got := run(t, "check", "-C", rewrapFixture, "./allowed/...")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stderr)
	assert.Empty(t, got.stdout)
}

// TestCheckIsSilentWhereAnErrorsOriginIsUnproven covers the rule's promise
// never to guess.
//
// Goal: a wrap of an error from a parameter, a struct field, a package
// variable, a channel receive, a call through a function value, a method of
// an interface the module declares, or two origins that disagree passes with
// exit 0, because tiger cannot prove the error came from the module.
func TestCheckIsSilentWhereAnErrorsOriginIsUnproven(t *testing.T) {
	got := run(t, "check", "-C", rewrapFixture, "./unproven/...")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stderr)
	assert.Empty(t, got.stdout)
}

// TestCheckIgnoresSecondWrapInTestAndGeneratedFiles covers the files TS-E09
// leaves alone.
//
// Goal: a second wrap in a _test.go file and one in a generated file, each
// the same wrap that fires in ./rewrapped, pass with exit 0.
func TestCheckIgnoresSecondWrapInTestAndGeneratedFiles(t *testing.T) {
	got := run(t, "check", "-C", rewrapFixture, "./exempt/...")
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stderr)
	assert.Empty(t, got.stdout)
}
