// Package inner is a second package of the corpus.
package inner

import "os"

func Read(name string) ([]byte, error) { return os.ReadFile(name) }
