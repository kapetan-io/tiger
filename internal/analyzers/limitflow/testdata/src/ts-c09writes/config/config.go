// Package config declares a worker count and fills it from a length, with no
// goroutine loop of its own, so nothing here asks the field for a ceiling.
package config

type Config struct {
	Workers int
}

func FromItems(items []string) Config {
	return Config{Workers: len(items)}
}
