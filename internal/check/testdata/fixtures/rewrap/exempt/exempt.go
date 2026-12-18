// Package exempt holds a second wrap in a generated file and one in a
// _test.go file, where TS-E09 reports nothing.
package exempt

import "fixture.example/rewrap/store"

func Read(queue string) error {
	_, err := store.Read(queue)
	return err
}
