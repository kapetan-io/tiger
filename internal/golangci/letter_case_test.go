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

// TestGolangciAuditRejectsASettingsBlockSpelledInOtherCase covers the
// settings blocks of the linters and formatters tiger enforces.
//
// Goal: golangci-lint reads config keys without regard to case, so a block
// such as ERRCHECK beside errcheck is read as errcheck and may replace it.
// The audit doesn't leave such a block to the repo, as it does the block of a
// linter no auto rule uses, so tiger golangci exits 1 and names every key
// under it, as it does for any key tiger's baseline doesn't set.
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
			edit: entryKeySet{
				path: "linters.settings.forbidigo.forbid", field: "pattern",
				match: `^time\.Sleep$`, key: "Pkg", value: "^nothing$",
			}.edit,
			want: "linters.settings.forbidigo.forbid entry 3 has the key Pkg" +
				", and golangci-lint matches an entry's keys to its fields " +
				"without regard to case — write it as pkg\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "reviveRuleDisabled",
			edit: entryKeySet{
				path: "linters.settings.revive.rules", field: "name", match: "var-naming",
				key: "Disabled", value: true,
			}.edit,
			want: "linters.settings.revive.rules entry 1 has the key Disabled" +
				", and golangci-lint matches an entry's keys to its fields " +
				"without regard to case — write it as disabled\n" +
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

// TestGolangciAuditRejectsAKeySpelledInOtherCaseUnderAJudgedBlock covers
// keys one level or more below the settings block of a linter tiger enforces.
//
// Goal: golangci-lint reads Check-blank as check-blank and Forbid as forbid,
// so a key spelled in other case beside the baseline's may replace its value.
// The audit names such a key as one tiger's baseline doesn't set, so tiger
// golangci exits 1.
func TestGolangciAuditRejectsAKeySpelledInOtherCaseUnderAJudgedBlock(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "leafBesideItsKey",
			edit: set("linters.settings.errcheck.Check-blank", false),
			want: "linters.settings.errcheck.Check-blank is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.errcheck.Check-blank\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "listBesideItsKey",
			edit: set("linters.settings.forbidigo.Forbid", []any{}),
			want: "linters.settings.forbidigo.Forbid is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.forbidigo.Forbid\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "depguardRuleBesideItsKey",
			edit: set("linters.settings.depguard.rules.Reflect", map[string]any{
				"deny": []any{},
			}),
			want: "linters.settings.depguard.rules.Reflect.deny is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.depguard.rules.Reflect.deny\n" +
				"tiger: 1 auto rules unenforced\n",
		},
		{
			name: "formatterBesideItsBlock",
			edit: set("formatters.settings.GCI", map[string]any{"sections": []any{"standard"}}),
			want: "formatters.settings.GCI.sections is set, but tiger's baseline doesn't " +
				"set it — remove formatters.settings.GCI.sections\n" +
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

// TestGolangciAuditRejectsAnEntryKeyBesideItsLowercaseSpelling covers an
// entry holding one key twice, once lowercase and once in other case, in the
// lists tiger's baseline holds entries in.
//
// Goal: golangci-lint reads Path and path in one exclusion entry as the same
// field and keeps one of them, and likewise Pkg and pkg in a depguard deny
// entry, so tiger golangci exits 1 and names the entry and the key.
func TestGolangciAuditRejectsAnEntryKeyBesideItsLowercaseSpelling(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "exclusionPath",
			edit: entryKeySet{
				path: "linters.exclusions.rules", field: "path", match: `_test\.go`,
				key: "Path", value: ".*",
			}.edit,
			want: "TS-E03: linters.exclusions.rules doesn't exclude wrapcheck for _test\\.go, " +
				"which tiger's baseline for the rule \"capture where an error enters\" " +
				"needs — copy it from tiger golangci --print (tests return errors as they are)\n" +
				"linters.exclusions.rules entry 1 has the key Path" +
				", and golangci-lint matches an entry's keys to its fields " +
				"without regard to case — write it as path\n" +
				"tiger: 2 auto rules unenforced\n",
		},
		{
			name: "depguardDenyPkg",
			edit: entryKeySet{
				path: "linters.settings.depguard.rules.reflect.deny", field: "pkg",
				match: "reflect", key: "Pkg", value: "nothing",
			}.edit,
			want: "linters.settings.depguard.rules.reflect.deny entry 1 has the key Pkg" +
				", and golangci-lint matches an entry's keys to its fields " +
				"without regard to case — write it as pkg\n" +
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

// TestGolangciAuditPassesKeysSpelledInOtherCaseForADisabledLinter covers a
// linter linters.disable lists.
//
// Goal: the settings of a linter linters.disable lists are the repo's to fill
// however they are spelled, so a capitalised block or entry key for it adds
// no finding.
func TestGolangciAuditPassesKeysSpelledInOtherCaseForADisabledLinter(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
	}{
		{
			name: "block",
			edit: set("linters.settings.Forbidigo", map[string]any{"analyze-types": false}),
		},
		{
			name: "entryKey",
			edit: entryKeySet{
				path: "linters.settings.forbidigo.forbid", field: "pattern",
				match: `^time\.Sleep$`, key: "Pkg", value: "^nothing$",
			}.edit,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t,
				dropped("linters.enable", "forbidigo"),
				set("linters.disable", []any{"forbidigo"}), test.edit))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsAnEmptyKeySpelledInOtherCase covers a key spelled
// in other case that holds no keys of its own.
//
// Goal: golangci-lint reads ERRCHECK: {} as errcheck: {} and may apply it in
// place of the baseline's block, so a key the baseline doesn't set that holds
// an empty block or null is named like any other, and tiger golangci exits 1.
func TestGolangciAuditRejectsAnEmptyKeySpelledInOtherCase(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "emptyBlockBesideItsBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{}),
			want: "linters.settings.ERRCHECK is set, but tiger's baseline doesn't set it — " +
				"remove linters.settings.ERRCHECK\n",
		},
		{
			name: "nullBlockBesideItsBlock",
			edit: set("linters.settings.ERRCHECK", nil),
			want: "linters.settings.ERRCHECK is set, but tiger's baseline doesn't set it — " +
				"remove linters.settings.ERRCHECK\n",
		},
		{
			name: "nullKeyBesideItsKey",
			edit: set("linters.settings.errcheck.CHECK-BLANK", nil),
			want: "linters.settings.errcheck.CHECK-BLANK is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.errcheck.CHECK-BLANK\n",
		},
		{
			name: "emptySettingsBesideSettings",
			edit: set("linters.Settings", map[string]any{}),
			want: "linters.Settings is set, but tiger's baseline doesn't set it — " +
				"remove linters.Settings\n",
		},
		{
			name: "emptyLintersBesideLinters",
			edit: set("Linters", map[string]any{}),
			want: "Linters is set, but tiger's baseline doesn't set it — remove Linters\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsAnEntryKeyThatFoldsToLowercase covers an entry key
// with a letter that is lowercase but folds to an ASCII letter.
//
// Goal: golangci-lint matches entry keys to fields under Unicode case
// folding, so it reads diſabled, with a long s, as disabled and switches the
// revive rule off. So tiger golangci exits 1 and names the key.
func TestGolangciAuditRejectsAnEntryKeyThatFoldsToLowercase(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t, entryKeySet{
		path: "linters.settings.revive.rules", field: "name", match: "var-naming",
		key: "diſabled", value: true,
	}.edit))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "linters.settings.revive.rules entry 1 has the key diſabled"+
		", and golangci-lint matches an entry's keys to its fields "+
		"without regard to case — write it as disabled\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditPassesAnEmptyKeyGolangciLintReadsAlone covers a key that
// holds nothing and shares its spelling with no other key.
//
// Goal: a key the baseline doesn't set that holds null or an empty block,
// such as linters.disable with every name commented out, replaces nothing,
// so tiger golangci exits 0 as it does without it.
func TestGolangciAuditPassesAnEmptyKeyGolangciLintReadsAlone(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
	}{
		{name: "nullDisable", edit: set("linters.disable", nil)},
		{name: "emptyRun", edit: set("run", map[string]any{})},
		{name: "nullRun", edit: set("run", nil)},
		{name: "nullIssuesNew", edit: set("issues.new", nil)},
		{name: "emptyFormatterExclusions", edit: set("formatters.exclusions", map[string]any{})},
		{name: "emptyDepguardRule", edit: set("linters.settings.depguard.rules.other",
			map[string]any{})},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsABlockGolangciLintLowercasesToAnEnforcedOne covers
// a block name with a letter whose lowercase is ASCII but that case folding
// keeps apart from it.
//
// Goal: golangci-lint lowercases forbİdigo, with a dotted capital I, to
// forbidigo, so the block may replace the baseline's. So tiger golangci
// exits 1 and names its keys.
func TestGolangciAuditRejectsABlockGolangciLintLowercasesToAnEnforcedOne(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t,
		set("linters.settings.forbİdigo", map[string]any{"analyze-types": true})))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "linters.settings.forbİdigo.analyze-types is set, but tiger's baseline "+
		"doesn't set it — remove linters.settings.forbİdigo.analyze-types\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditPassesAnEntryKeyGolangciLintDoesNotMatch covers an entry
// key with a letter whose lowercase is ASCII but that case folding keeps
// apart from it.
//
// Goal: golangci-lint matches dİsabled, with a dotted capital I, to no field
// and leaves the revive rule on, so tiger golangci exits 0.
func TestGolangciAuditPassesAnEntryKeyGolangciLintDoesNotMatch(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t, entryKeySet{
		path: "linters.settings.revive.rules", field: "name", match: "var-naming",
		key: "dİsabled", value: true,
	}.edit))
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditRejectsAKeyBesideItsTwinThatHoldsOnlyNull covers a key
// spelled in other case whose own keys hold nothing.
//
// Goal: golangci-lint reads ERRCHECK: {check-blank: null} beside errcheck as
// errcheck and may drop check-blank, and Linters: {enable: null} may replace
// the whole linters block. So tiger golangci exits 1 and names the key that
// holds nothing.
func TestGolangciAuditRejectsAKeyBesideItsTwinThatHoldsOnlyNull(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "nullLeafInBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{"check-blank": nil}),
			want: "linters.settings.ERRCHECK.check-blank is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.ERRCHECK.check-blank\n",
		},
		{
			name: "emptyBlockInBlock",
			edit: set("linters.settings.ERRCHECK", map[string]any{"anything": map[string]any{}}),
			want: "linters.settings.ERRCHECK.anything is set, but tiger's baseline doesn't " +
				"set it — remove linters.settings.ERRCHECK.anything\n",
		},
		{
			name: "nullEnableInLinters",
			edit: set("Linters", map[string]any{"enable": nil}),
			want: "Linters.enable is set, but tiger's baseline doesn't set it — " +
				"remove Linters.enable\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditPassesAnEmptyKeyBesideABaselineKeyTheConfigLeavesOut
// covers a key whose twin is only in tiger's baseline.
//
// Goal: with gocritic's enable-all in place of enabled-checks, golangci-lint
// reads Enabled-Checks: null as an empty enabled-checks and replaces nothing,
// so tiger golangci exits 0.
func TestGolangciAuditPassesAnEmptyKeyBesideABaselineKeyTheConfigLeavesOut(t *testing.T) {
	got := run(t, "golangci", "-C", initThenChange(t,
		set("linters.settings.gocritic.enable-all", true),
		func(t *testing.T, config map[string]any) {
			at := block(t, config, "linters.settings.gocritic.enabled-checks")
			delete(at.parent, at.key)
		},
		set("linters.settings.gocritic.Enabled-Checks", nil)))
	assert.Equal(t, command.ExitClean, got.code)
	assert.Empty(t, got.stdout)
	assert.Empty(t, got.stderr)
}
