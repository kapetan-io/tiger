// Package nested is a module of its own whose path sits below the fixture
// module's path. Its errors come from outside the fixture module.
package nested

import "os"

func Open(queue string) error {
	_, err := os.Stat(queue)
	return err
}
