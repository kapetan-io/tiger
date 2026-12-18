// Package produce wraps an error from another package of its own module a
// second time, which TS-E09 reports only when the runner says which module
// the package belongs to.
package produce

import (
	"fmt"

	"fixture.example/pluginrewrap/store"
)

func Produce(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return fmt.Errorf("produce: %w", err)
	}
	return nil
}
