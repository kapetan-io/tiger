package golangci_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kapetan-io/tiger/internal/command"
)

// keyEdit changes one key of a parsed .golangci.yml. Tests name the key they
// change, so a new block in the baseline leaves them working.
type keyEdit func(t *testing.T, config map[string]any)

// set puts value at the dotted path, making any block along it.
func set(path string, value any) keyEdit {
	return func(t *testing.T, config map[string]any) {
		at := block(t, config, path)
		at.parent[at.key] = value
	}
}

// appended adds element to the end of the list at the dotted path.
func appended(path string, element any) keyEdit {
	return func(t *testing.T, config map[string]any) {
		at := block(t, config, path)
		list, isList := at.parent[at.key].([]any)
		require.True(t, isList)
		at.parent[at.key] = append(list, element)
	}
}

// dropped removes element from the list at the dotted path, which must hold it.
func dropped(path string, element any) keyEdit {
	return func(t *testing.T, config map[string]any) {
		at := block(t, config, path)
		list, isList := at.parent[at.key].([]any)
		require.True(t, isList)
		require.Contains(t, list, element)
		at.parent[at.key] = slices.DeleteFunc(slices.Clone(list), func(held any) bool {
			return held == element
		})
	}
}

// keyAt is where a dotted path ends: the block holding its last key.
type keyAt struct {
	parent map[string]any
	key    string
}

func block(t *testing.T, config map[string]any, path string) keyAt {
	t.Helper()
	keys := strings.Split(path, ".")
	parent := config
	for _, key := range keys[:len(keys)-1] {
		child, found := parent[key]
		if !found {
			child = map[string]any{}
			parent[key] = child
		}
		next, isBlock := child.(map[string]any)
		require.True(t, isBlock)
		parent = next
	}
	return keyAt{parent: parent, key: keys[len(keys)-1]}
}

// initThenChange writes the baseline with --init, applies each edit to its
// keys, and returns the module dir.
func initThenChange(t *testing.T, edits ...keyEdit) string {
	t.Helper()
	dir := t.TempDir()
	moduleFile{dir: dir, module: "keys.example/project"}.write(t)
	require.Equal(t, command.ExitClean, run(t, "golangci", "-C", dir, "--init").code)
	path := filepath.Join(dir, ".golangci.yml")
	config := map[string]any{}
	require.NoError(t, yaml.Unmarshal([]byte(readFile(t, path)), &config))
	for _, edit := range edits {
		edit(t, config)
	}
	written, err := yaml.Marshal(config)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, written, 0o644))
	return dir
}
