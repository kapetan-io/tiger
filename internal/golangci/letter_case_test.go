package golangci_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kapetan-io/tiger/internal/command"
)

// entryKey adds key: value to the entry of the list at path whose field
// holds match.
type entryKey struct {
	path  string
	field string
	match string
	key   string
	value any
}

func (e entryKey) edit(t *testing.T, config map[string]any) {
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

// TestGolangciAuditRejectsASettingsBlockSpelledInOtherCase covers the
// settings blocks of the linters and formatters tiger enforces.
//
// Goal: golangci-lint reads config keys without regard to case, so a block
// such as ERRCHECK beside errcheck is read as errcheck and may replace it.
// The audit judges such a block as it judges the block it is read as, so
// tiger golangci exits 1 and names every key under it, as it does for any
// key tiger's baseline doesn't set.
func TestGolangciAuditRejectsASettingsBlockSpelledInOtherCase(t *testing.T) {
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
// the lists tiger's baseline holds, such as forbidigo's bans and revive's
// rules.
//
// Goal: golangci-lint matches an entry's keys to its fields without regard
// to case, and every field is lowercase, so Pkg scopes a ban to a package and
// Disabled switches a revive rule off, while tiger reads only pkg and
// disabled. So tiger golangci exits 1 and names the entry and the key.
func TestGolangciAuditRejectsAnEntryKeySpelledInOtherCase(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "banScopedByPkg",
			edit: entryKey{
				path: "linters.settings.forbidigo.forbid", field: "pattern",
				match: `^time\.Sleep$`, key: "Pkg", value: "^nothing$",
			}.edit,
			want: "linters.settings.forbidigo.forbid entry 3 has the key Pkg, which " +
				"golangci-lint reads as pkg — write it as pkg\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "reviveRuleDisabled",
			edit: entryKey{
				path: "linters.settings.revive.rules", field: "name", match: "var-naming",
				key: "Disabled", value: true,
			}.edit,
			want: "linters.settings.revive.rules entry 1 has the key Disabled, which " +
				"golangci-lint reads as disabled — write it as disabled\n" +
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

// TestGolangciAuditPassesABlockSpelledInOtherCaseItDoesNotJudge covers the
// settings blocks the audit leaves to the repo.
//
// Goal: a block for a linter no auto rule uses is the repo's to fill however
// it is spelled, so a capitalised one adds no finding.
func TestGolangciAuditPassesABlockSpelledInOtherCaseItDoesNotJudge(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t,
		set("linters.settings.Misspell", map[string]any{"locale": "US"})))
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditRejectsASettingsBlockOnlySpelledInOtherCase covers a
// block whose only spelling differs in case from the baseline's.
//
// Goal: golangci-lint reads Errcheck as errcheck, but the baseline spells it
// errcheck, so tiger golangci exits 1, names each key under Errcheck and
// asks for the settings under errcheck.
func TestGolangciAuditRejectsASettingsBlockOnlySpelledInOtherCase(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t, func(t *testing.T, config map[string]any) {
		at := block(t, config, "linters.settings.errcheck")
		at.parent["Errcheck"] = at.parent[at.key]
		delete(at.parent, at.key)
	}))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Contains(t, got.stdout, "linters.settings.Errcheck.check-blank is set, but tiger's "+
		"baseline doesn't set it — remove linters.settings.Errcheck.check-blank\n")
	assert.Contains(t, got.stdout, "TS-E01: linters.settings.errcheck.check-blank isn't set")
	assert.Empty(t, got.stderr)
}
