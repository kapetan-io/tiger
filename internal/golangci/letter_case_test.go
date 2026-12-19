package golangci_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kapetan-io/tiger/internal/command"
)

// entryKeySet adds key: value to the entry of the list at path whose field
// holds match.
type entryKeySet struct {
	path  string
	field string
	match string
	key   string
	value any
}

func (e entryKeySet) edit(t *testing.T, config map[string]any) {
	at := block(t, config, e.path)
	list, isList := at.parent[at.key].([]any)
	require.True(t, isList)
	for _, element := range list {
		entry, isEntry := element.(map[string]any)
		if isEntry && entry[e.field] == e.match {
			entry[e.key] = e.value
			return
		}
	}
	require.Fail(t, "no entry with "+e.field+" "+e.match+" in "+e.path)
}

// keyRename moves the key at the dotted path to the name to.
type keyRename struct {
	path string
	to   string
}

func (r keyRename) edit(t *testing.T, config map[string]any) {
	at := block(t, config, r.path)
	at.parent[r.to] = at.parent[at.key]
	delete(at.parent, at.key)
}

// removed deletes the key at the dotted path.
func removed(path string) keyEdit {
	return func(t *testing.T, config map[string]any) {
		at := block(t, config, path)
		delete(at.parent, at.key)
	}
}

const errcheckSpelledInOtherCase = "TS-E01: linters.settings.errcheck.check-blank isn't set, " +
	"and tiger's baseline for the rule \"every error is handled\" needs it — set " +
	"linters.settings.errcheck.check-blank to true\n" +
	"TS-S20: linters.settings.errcheck.check-type-assertions isn't set, and tiger's baseline " +
	"for the rule \"type assertions are checked via errcheck\" needs it — set " +
	"linters.settings.errcheck.check-type-assertions to true\n" +
	"linters.settings.Errcheck.check-blank is set, but tiger's baseline doesn't set it — " +
	"remove linters.settings.Errcheck.check-blank\n" +
	"linters.settings.Errcheck.check-type-assertions is set, but tiger's baseline doesn't " +
	"set it — remove linters.settings.Errcheck.check-type-assertions\n" +
	"tiger: 4 auto rules unenforced\n"

// TestGolangciAuditRejectsAKeySpelledInOtherCase covers config keys
// golangci-lint reads without regard to letter case.
//
// Goal: golangci-lint lowercases every key outside a list, so a block such as
// ERRCHECK or forbİdigo is read as the enforced block and may replace it, even
// when it holds nothing. Two keys that lowercase alike are read as one, with
// either taken, even in a block the audit leaves to the repo. So tiger
// golangci exits 1 and names the key.
func TestGolangciAuditRejectsAKeySpelledInOtherCase(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "linterBesideItsBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{
				"check-blank":       false,
				"exclude-functions": []any{"os.Remove"},
			}),
			want: "linters.settings.ERRCHECK.check-blank is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.ERRCHECK.check-blank\n" +
				"linters.settings.ERRCHECK.exclude-functions is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.ERRCHECK.exclude-functions\n" +
				"tiger: 2 auto rules unenforced\n",
		},
		{
			name: "formatterBesideItsBlock",
			edit: set("formatters.settings.Gofumpt", map[string]any{"extra-rules": false}),
			want: "formatters.settings.Gofumpt.extra-rules is set, but tiger's baseline " +
				"doesn't set it — remove formatters.settings.Gofumpt.extra-rules\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "blockInPlaceOfItsBlock",
			edit: keyRename{path: "linters.settings.errcheck", to: "Errcheck"}.edit,
			want: errcheckSpelledInOtherCase,
		},
		{
			name: "blockThatOnlyLowercasesToItsBlock",
			edit: set("linters.settings.forbİdigo", map[string]any{"analyze-types": true}),
			want: "linters.settings.forbİdigo.analyze-types is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.forbİdigo.analyze-types\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "emptyBlockBesideItsBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{}),
			want: "linters.settings.ERRCHECK is set, but tiger's baseline doesn't set it — " +
				"remove linters.settings.ERRCHECK\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "nullKeyInBlockBesideItsBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{"check-blank": nil}),
			want: "linters.settings.ERRCHECK.check-blank is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.ERRCHECK.check-blank\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "emptyLintersBesideLinters",
			edit: set("Linters", map[string]any{}),
			want: "Linters is set, but tiger's baseline doesn't set it — remove Linters\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "blockTheRepoFillsBesideItsTwin",
			edit: func(t *testing.T, config map[string]any) {
				set("linters.settings.misspell", map[string]any{"locale": "US"})(t, config)
				set("linters.settings.Misspell", map[string]any{"locale": "UK"})(t, config)
			},
			want: "linters.settings holds Misspell and misspell, which golangci-lint reads as " +
				"one key and may take either — keep one\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "keyInABlockTheRepoFills",
			edit: set("linters.settings.misspell", map[string]any{"Locale": "UK", "locale": "US"}),
			want: "linters.settings.misspell holds Locale and locale, which golangci-lint " +
				"reads as one key and may take either — keep one\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "keyUnderAChangeableKey",
			edit: set("output", map[string]any{
				"Sort-Order": []any{"file"},
				"sort-order": []any{"linter"},
			}),
			want: "output holds Sort-Order and sort-order, which golangci-lint reads as one " +
				"key and may take either — keep one\n" +
				"tiger: 1 auto rules unenforced\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsAnEntryKeySpelledInOtherCase covers the entries of
// the lists an enforced rule holds entries in, such as forbidigo's bans and
// revive's rules.
//
// Goal: golangci-lint matches an entry's keys to its lowercase fields under
// case folding, so Pkg scopes a ban to a package, and Disabled or diſabled,
// with a long s, switches a revive rule off, while tiger reads only pkg and
// disabled. So tiger golangci exits 1 and names the entry and the key.
func TestGolangciAuditRejectsAnEntryKeySpelledInOtherCase(t *testing.T) {
	const matches = ", and golangci-lint matches an entry's keys to its fields without " +
		"regard to case — write it as "
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "banScopedByPkg",
			edit: entryKeySet{
				path: "linters.settings.forbidigo.forbid", field: "pattern",
				match: `^time\.Sleep$`, key: "Pkg", value: "^nothing$",
			}.edit,
			want: "linters.settings.forbidigo.forbid entry 3 has the key Pkg" + matches + "pkg\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "reviveRuleDisabled",
			edit: entryKeySet{
				path: "linters.settings.revive.rules", field: "name", match: "var-naming",
				key: "Disabled", value: true,
			}.edit,
			want: "linters.settings.revive.rules entry 1 has the key Disabled" + matches +
				"disabled\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "reviveRuleDisabledWithALongS",
			edit: entryKeySet{
				path: "linters.settings.revive.rules", field: "name", match: "var-naming",
				key: "diſabled", value: true,
			}.edit,
			want: "linters.settings.revive.rules entry 1 has the key diſabled" + matches +
				"disabled\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "exclusionPathBesidePath",
			edit: entryKeySet{
				path: "linters.exclusions.rules", field: "path", match: `_test\.go`,
				key: "Path", value: ".*",
			}.edit,
			want: "TS-E03: linters.exclusions.rules doesn't exclude wrapcheck for _test\\.go, " +
				"which tiger's baseline for the rule \"capture where an error enters\" " +
				"needs — copy it from tiger golangci --print (tests return errors as they are)\n" +
				"linters.exclusions.rules entry 1 has the key Path" + matches + "path\n" +
				"tiger: 2 auto rules unenforced\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditPassesAKeyGolangciLintReadsAsTigerDoes covers keys in
// other case, or holding nothing, that golangci-lint reads the same way tiger
// does.
//
// Goal: a lone block in other case for a linter no auto rule uses or one
// linters.disable lists is the repo's, an empty key that shares its lowercase
// with no other key in the config replaces nothing, and an entry key that
// folds to no field, such as dİsabled with a dotted capital I, is ignored by
// golangci-lint. So tiger golangci exits 0 for each.
func TestGolangciAuditPassesAKeyGolangciLintReadsAsTigerDoes(t *testing.T) {
	disableForbidigo := []keyEdit{
		dropped("linters.enable", "forbidigo"),
		set("linters.disable", []any{"forbidigo"}),
	}
	for _, test := range []struct {
		name  string
		edits []keyEdit
	}{
		{
			name:  "loneBlockTheRepoFills",
			edits: []keyEdit{set("linters.settings.Misspell", map[string]any{"locale": "US"})},
		},
		{
			name: "blockOfADisabledLinter",
			edits: append(disableForbidigo,
				keyRename{path: "linters.settings.forbidigo", to: "Forbidigo"}.edit),
		},
		{
			name: "entryKeyOfADisabledLinter",
			edits: append(disableForbidigo, entryKeySet{
				path: "linters.settings.forbidigo.forbid", field: "pattern",
				match: `^time\.Sleep$`, key: "Pkg", value: "^nothing$",
			}.edit),
		},
		{name: "nullDisable", edits: []keyEdit{set("linters.disable", nil)}},
		{name: "emptyRun", edits: []keyEdit{set("run", map[string]any{})}},
		{
			name: "nullBesideABaselineKeyTheConfigLeavesOut",
			edits: []keyEdit{
				set("linters.settings.gocritic.enable-all", true),
				removed("linters.settings.gocritic.enabled-checks"),
				set("linters.settings.gocritic.Enabled-Checks", nil),
			},
		},
		{
			name: "entryKeyThatFoldsToNoField",
			edits: []keyEdit{entryKeySet{
				path: "linters.settings.revive.rules", field: "name", match: "var-naming",
				key: "dİsabled", value: true,
			}.edit},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edits...))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}
