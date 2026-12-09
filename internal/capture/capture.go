// Package capture names the one package a repo following tiger captures
// errors with. A capture is the one call to Wrap, Errorf or Error of this
// package, directly or after With or WithAttr, that records the code
// location where an error entered the module or was made. The golangci-lint
// baseline and the analyzers read the path from here, so both spell the
// package the same way.
package capture

const Package = "github.com/kapetan-io/errors"
