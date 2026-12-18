package fixture

import (
	"github.com/kapetan-io/errors"

	"ts-e09/inner"
)

// known-miss: this corpus is loaded with no module path, and then only the
// package under analysis counts as the module, so a wrap of an error from
// another package of the corpus is silent. Under tiger check, where go.mod
// gives the module path, the same wrap is a finding; a test of tiger check
// on a module with a go.mod covers it.
func wrapOtherPackage(name string) error {
	if _, err := inner.Read(name); err != nil {
		return errors.Errorf("read: %w", err)
	}
	return nil
}
