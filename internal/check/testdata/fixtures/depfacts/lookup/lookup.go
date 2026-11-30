// Package lookup counts entries; only its tests use keys.
package lookup

func Count(m map[string]int) int {
	return len(m)
}
