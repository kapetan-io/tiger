// Package capture names the one package a repo following tiger captures
// errors with. A capture is the one call to Wrap, Errorf or Error of this
// package, directly or after With or WithAttr, that records the code
// location where an error entered the module or was made. The auto rule
// registry builds the wrapcheck and forbidigo baseline from this path.
package capture

const Package = "github.com/kapetan-io/errors"
