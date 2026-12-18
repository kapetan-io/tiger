package golangci_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kapetan-io/tiger/internal/command"
)

const (
	exclusionRules  = "        rules:\n"
	defaultStandard = "    default: standard\n"
	wrapcheckOff    = defaultStandard + "    disable:\n        - wrapcheck\n"
)

// TestGolangciAuditRejectsABlanketExclusion covers exclusion entries a repo
// adds beside the baseline's own.
//
// Goal: an entry that names a linter an auto rule uses, or names no linter,
// and whose path, text and source hold no literal character drops that
// linter's findings in every file, so tiger golangci exits 1 and names the
// entry.
func TestGolangciAuditRejectsABlanketExclusion(t *testing.T) {
	for _, test := range []struct {
		name  string
		entry string
		want  string
	}{
		{
			name: "pathMatchesEveryFile",
			entry: "            - path: .*\n" +
				"              linters: [wrapcheck, forbidigo]\n",
			want: "linters.exclusions.rules holds {linters: [wrapcheck, forbidigo], path: .*}, " +
				"which waives wrapcheck, forbidigo with no path, text or source that holds a " +
				"literal character — narrow its path, text or source to the files or lines it " +
				"waives, or list wrapcheck, forbidigo under linters.disable\n",
		},
		{
			name:  "noPattern",
			entry: "            - linters: [gosec]\n",
			want: "linters.exclusions.rules holds {linters: [gosec]}, which waives gosec with no " +
				"path, text or source that holds a literal character — narrow its path, text " +
				"or source to the files or lines it waives, or list gosec under " +
				"linters.disable\n",
		},
		{
			name:  "noLintersList",
			entry: "            - text: ^.+$\n",
			want: "linters.exclusions.rules holds {text: ^.+$}, which names no linter, so it " +
				"waives every linter with no path, text or source that holds a literal " +
				"character — narrow its path, text or source to the files or lines it waives\n",
		},
		{
			name: "onlyPathExcept",
			entry: "            - path-except: _test\\.go\n" +
				"              linters: [mnd]\n",
			want: "linters.exclusions.rules holds {linters: [mnd], path-except: _test\\.go}, " +
				"which waives mnd with no path, text or source that holds a literal character " +
				"— narrow its path, text or source to the files or lines it waives, or list " +
				"mnd under linters.disable\n",
		},
		{
			name: "messageNamesOnlyAutoRuleLinters",
			entry: "            - path: .*\n" +
				"              linters: [misspell, ireturn]\n",
			want: "linters.exclusions.rules holds {linters: [misspell, ireturn], path: .*}, " +
				"which waives ireturn with no path, text or source that holds a literal " +
				"character — narrow its path, text or source to the files or lines it waives, " +
				"or list ireturn under linters.disable\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C",
				initThenEdit(t, [2]string{exclusionRules, exclusionRules + test.entry}))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditPassesANarrowExclusion covers exclusion entries that waive
// a linter for some files or lines.
//
// Goal: an entry with a literal character in its path, text or source passes
// (a path and a source line, text alone, a testdata/ directory, a literal only
// in source, a test-file waiver for two gocritic checks), as do entries for
// linters no auto rule uses or that linters.disable lists.
func TestGolangciAuditPassesANarrowExclusion(t *testing.T) {
	for _, test := range []struct {
		name  string
		edits [][2]string
	}{
		{
			name: "testdataPath",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: (^|/)testdata/\n" +
				"              linters: [wrapcheck]\n"}},
		},
		{
			name: "pathAndSource",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: ^platform/ui/bridge\\.go$\n" +
				"              source: SetWriteDeadline\\(time\\.Now\\(\\)\n" +
				"              linters: [forbidigo]\n"}},
		},
		{
			name: "textAlone",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - text: \"^fieldalignment:\"\n" +
				"              linters: [govet]\n"}},
		},
		{
			name: "testFileGocriticChecks",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: _test\\.go\n" +
				"              text: (hugeParam|rangeValCopy)\n" +
				"              linters: [gocritic]\n"}},
		},
		{
			name: "literalOnlyInSource",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              source: return nil, nil$\n" +
				"              linters: [nilnil]\n"}},
		},
		{
			name: "linterNoAutoRuleUses",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              linters: [misspell]\n"}},
		},
		{
			name: "disabledLinter",
			edits: [][2]string{
				{"        - wrapcheck\n", ""},
				{defaultStandard, wrapcheckOff},
				{exclusionRules, exclusionRules +
					"            - path: .*\n" +
					"              linters: [wrapcheck]\n"},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edits...))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsASettingTheRegistryDoesntName covers keys a repo adds
// under the settings block of a linter or formatter an auto rule uses.
//
// Goal: such a key can switch the check off while the linter still looks
// turned on, as extra-ignore-sigs: ["("] does to wrapcheck, so tiger golangci
// exits 1 and names the key.
func TestGolangciAuditRejectsASettingTheRegistryDoesntName(t *testing.T) {
	for _, test := range []struct {
		name string
		edit [2]string
		want string
	}{
		{
			name: "wrapcheckExtraIgnoreSigs",
			edit: [2]string{
				"        wrapcheck:\n",
				"        wrapcheck:\n            extra-ignore-sigs: [\"(\"]\n",
			},
			want: "linters.settings.wrapcheck.extra-ignore-sigs is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.wrapcheck.extra-ignore-sigs\n",
		},
		{
			name: "wrapcheckIgnoreInterfaceRegexps",
			edit: [2]string{
				"        wrapcheck:\n",
				"        wrapcheck:\n            ignore-interface-regexps: [\".*\"]\n",
			},
			want: "linters.settings.wrapcheck.ignore-interface-regexps is set, but tiger's " +
				"baseline doesn't set it — remove " +
				"linters.settings.wrapcheck.ignore-interface-regexps\n",
		},
		{
			name: "errcheckExcludeFunctions",
			edit: [2]string{
				"        errcheck:\n",
				"        errcheck:\n            exclude-functions: [fmt.Fprint]\n",
			},
			want: "linters.settings.errcheck.exclude-functions is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.errcheck.exclude-functions\n",
		},
		{
			name: "settingsBlockOfALinterWithNoSettings",
			edit: [2]string{
				"        cyclop:\n",
				"        containedctx:\n            enabled: false\n        cyclop:\n",
			},
			want: "linters.settings.containedctx.enabled is set, but tiger's baseline " +
				"doesn't set it — remove linters.settings.containedctx.enabled\n",
		},
		{
			name: "formatter",
			edit: [2]string{
				"        gofumpt:\n",
				"        gofumpt:\n            module-path: other.example/project\n",
			},
			want: "formatters.settings.gofumpt.module-path is set, but tiger's baseline " +
				"doesn't set it — remove formatters.settings.gofumpt.module-path\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditPassesSettingsItDoesNotJudge covers the settings keys the
// audit leaves to the repo, or judges only through the auto rule that names
// them.
//
// Goal: a linter no auto rule uses, a linter linters.disable lists, the
// template keys a repo tunes, a registry key's other forms (gocritic's
// enabled-tags and disabled-checks), and elements added to a registry list
// (one more forbidigo ban, one more gocritic check) all pass.
func TestGolangciAuditPassesSettingsItDoesNotJudge(t *testing.T) {
	for _, test := range []struct {
		name  string
		edits [][2]string
	}{
		{
			name: "linterNoAutoRuleUses",
			edits: [][2]string{{
				"        cyclop:\n",
				"        misspell:\n            locale: US\n        cyclop:\n",
			}},
		},
		{
			name: "disabledLinter",
			edits: [][2]string{
				{"        - wrapcheck\n", ""},
				{defaultStandard, wrapcheckOff},
				{
					"        wrapcheck:\n",
					"        wrapcheck:\n            extra-ignore-sigs: [\"(\"]\n",
				},
			},
		},
		{
			name: "templateKeys",
			edits: [][2]string{
				{"        varnamelen:\n", "        varnamelen:\n" +
					"            ignore-names: [id]\n" +
					"            ignore-decls: [t *testing.T]\n"},
				{"        mnd:\n", "        mnd:\n            ignored-numbers: [\"2\"]\n"},
				{"        gci:\n", "        gci:\n            custom-order: true\n"},
			},
		},
		{
			name: "gocriticOtherForms",
			edits: [][2]string{{
				"            enabled-checks:\n",
				"            enabled-tags: [performance]\n" +
					"            disabled-checks: [ifElseChain]\n" +
					"            enabled-checks:\n",
			}},
		},
		{
			name: "addedListElements",
			edits: [][2]string{
				{
					"                - rangeValCopy\n            settings:\n",
					"                - rangeValCopy\n" +
						"                - sloppyLen\n" +
						"            settings:\n",
				},
				{
					"            forbid:\n",
					"            forbid:\n                - pattern: ^os\\.Exit$\n",
				},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edits...))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsABlanketExclusionInOtherShapes covers exclusion
// entries whose patterns or linters list take a less common form.
//
// Goal: a pattern that doesn't compile holds no literal; a linters list that
// also names a disabled linter still finds the audited one, and names only
// that one; and a linters value written as a single name, which golangci-lint
// loads as a one-element list, is judged like the list.
func TestGolangciAuditRejectsABlanketExclusionInOtherShapes(t *testing.T) {
	for _, test := range []struct {
		name  string
		edits [][2]string
		want  string
	}{
		{
			name: "patternThatDoesNotCompile",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: (\n" +
				"              linters: [wrapcheck]\n"}},
			want: "linters.exclusions.rules holds {linters: [wrapcheck], path: (}, whose path " +
				"isn't a regular expression golangci-lint can compile — fix the pattern\n",
		},
		{
			name: "patternThatDoesNotCompileBesideANarrowOne",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: (\n" +
				"              text: unwrapped\n" +
				"              linters: [wrapcheck]\n"}},
			want: "linters.exclusions.rules holds {linters: [wrapcheck], path: (, text: " +
				"unwrapped}, whose path isn't a regular expression golangci-lint can compile — " +
				"fix the pattern\n",
		},
		{
			name: "emptyLintersList",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              text: .+\n" +
				"              linters: []\n"}},
			want: "linters.exclusions.rules holds {linters: [], path: .*, text: .+}, which names " +
				"no linter, so it waives every linter with no path, text or source that holds a " +
				"literal character — narrow its path, text or source to the files or lines it " +
				"waives\n",
		},
		{
			name: "noLintersListAndAPathWithNoLiteral",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              text: .+\n"}},
			want: "linters.exclusions.rules holds {path: .*, text: .+}, which names no linter, " +
				"so it waives every linter with no path, text or source that holds a literal " +
				"character — narrow its path, text or source to the files or lines it waives\n",
		},
		{
			name: "disabledLinterNamedBeside",
			edits: [][2]string{
				{"        - wrapcheck\n", ""},
				{defaultStandard, wrapcheckOff},
				{exclusionRules, exclusionRules +
					"            - path: .*\n" +
					"              linters: [wrapcheck, forbidigo]\n"},
			},
			want: "linters.exclusions.rules holds {linters: [wrapcheck, forbidigo], path: .*}, " +
				"which waives forbidigo with no path, text or source that holds a literal " +
				"character — narrow its path, text or source to the files or lines it waives, " +
				"or list forbidigo under linters.disable\n",
		},
		{
			name: "lintersWrittenAsOneName",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              linters: wrapcheck\n"}},
			want: "linters.exclusions.rules holds {linters: wrapcheck, path: .*}, which waives " +
				"wrapcheck with no path, text or source that holds a literal character — " +
				"narrow its path, text or source to the files or lines it waives, or list " +
				"wrapcheck under linters.disable\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edits...))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditPassesAnExclusionItDoesNotJudge covers exclusion entries
// the audit leaves alone.
//
// Goal: an entry with no linters list whose text holds a literal, an entry
// naming a formatter (formatters take no linters.exclusions entry), and an
// element that isn't a map add no finding.
func TestGolangciAuditPassesAnExclusionItDoesNotJudge(t *testing.T) {
	for _, test := range []struct {
		name  string
		edits [][2]string
	}{
		{
			name: "noLintersListWithLiteralText",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              text: \"^fieldalignment:\"\n"}},
		},
		{
			name: "formatter",
			edits: [][2]string{{exclusionRules, exclusionRules +
				"            - path: .*\n" +
				"              linters: [gofumpt]\n"}},
		},
		{
			name:  "elementThatIsNotAMap",
			edits: [][2]string{{exclusionRules, exclusionRules + "            - wrapcheck\n"}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edits...))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsAFormatterUnderLintersDisableNotItsExclusion covers
// a formatter listed under linters.disable with a blanket exclusion beside.
//
// Goal: linters.disable can't exempt a formatter, so the audit reports the
// disable entry and adds no exclusion finding for it.
func TestGolangciAuditRejectsAFormatterUnderLintersDisableNotItsExclusion(t *testing.T) {
	got := run(t, "golangci", "-C", initThenEdit(t,
		[2]string{defaultStandard, defaultStandard + "    disable:\n        - gofumpt\n"},
		[2]string{exclusionRules, exclusionRules +
			"            - path: .*\n" +
			"              linters: [gofumpt]\n"},
	))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "TS-L01: linters.disable lists gofumpt, a formatter, so golangci-lint "+
		"refuses to load the config — remove gofumpt from linters.disable\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditRejectsASettingBesideARegistryKey covers keys added under
// an ancestor of a registry path in an audited block.
//
// Goal: govet.settings holds the registry's shadow.strict, but a new analyzer
// block beside it is not a registry key, so tiger golangci exits 1 and names
// it.
func TestGolangciAuditRejectsASettingBesideARegistryKey(t *testing.T) {
	got := run(t, "golangci", "-C", initThenEdit(t, [2]string{
		"            settings:\n                shadow:\n",
		"            settings:\n" +
			"                printf:\n                    funcs: [Logf]\n" +
			"                shadow:\n",
	}))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "linters.settings.govet.settings.printf.funcs is set, but tiger's "+
		"baseline doesn't set it — remove linters.settings.govet.settings.printf.funcs\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditPassesKeysInsideARegistryValue covers keys the registry
// names through Alternatives, Disabled, or a Setting.Path whose value holds
// more keys.
//
// Goal: gocritic enable-all (an Alternatives path), disabled-tags (a Disabled
// path) and a desc beside depguard's reflect ban (inside a Setting.Path's
// value) add no finding.
func TestGolangciAuditPassesKeysInsideARegistryValue(t *testing.T) {
	for _, test := range []struct {
		name  string
		edits [][2]string
	}{
		{
			name: "gocriticEnableAll",
			edits: [][2]string{{
				"            enabled-checks:\n",
				"            enable-all: true\n            enabled-checks:\n",
			}},
		},
		{
			name: "gocriticDisabledTags",
			edits: [][2]string{{
				"            enabled-checks:\n",
				"            disabled-tags: [experimental]\n            enabled-checks:\n",
			}},
		},
		{
			name: "depguardBanDesc",
			edits: [][2]string{{
				"                        - pkg: reflect\n",
				"                        - pkg: reflect\n" +
					"                          desc: Reflection moves errors to run time.\n",
			}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edits...))
			assert.Equal(t, command.ExitClean, got.code)
			assert.Empty(t, got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditReportsASettingsKeyOutsideLintersAndFormatters covers the
// free settings blocks.
//
// Goal: only linters.settings and formatters.settings hold blocks a repo may
// fill for linters tiger doesn't enforce. A settings key under any other
// top-level key, such as Linters, which golangci-lint reads as linters, is
// still compared with the baseline.
func TestGolangciAuditReportsASettingsKeyOutsideLintersAndFormatters(t *testing.T) {
	for _, test := range []struct {
		name string
		edit [2]string
		want string
	}{
		{
			name: "capitalisedLinters",
			edit: [2]string{
				"version: \"2\"\n",
				"version: \"2\"\nLinters:\n    settings:\n        errcheck:\n" +
					"            check-blank: false\n",
			},
			want: "Linters.settings.errcheck.check-blank is set, but tiger's baseline doesn't " +
				"set it — remove Linters.settings.errcheck.check-blank\n",
		},
		{
			name: "run",
			edit: [2]string{
				"version: \"2\"\n",
				"version: \"2\"\nrun:\n    settings:\n        foo: 1\n",
			},
			want: "run.settings.foo is set, but tiger's baseline doesn't set it — remove " +
				"run.settings.foo\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, test.edit))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}

// TestGolangciAuditRejectsANullLintersList covers an exclusion whose linters
// key holds no value.
//
// Goal: golangci-lint applies an entry with linters: null to every linter, as
// it does one with no linters key, so the audit names it.
func TestGolangciAuditRejectsANullLintersList(t *testing.T) {
	got := run(t, "golangci", "-C", initThenEdit(t, [2]string{exclusionRules, exclusionRules +
		"            - path: .*\n" +
		"              text: .+\n" +
		"              linters:\n"}))
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Contains(t, got.stdout, "which names no linter, so it waives every linter")
	assert.Empty(t, got.stderr)
}

// TestGolangciAuditReadsALintersStringAsGolangciLintDoes covers an exclusion
// whose linters key holds one string.
//
// Goal: golangci-lint splits the string on commas without trimming spaces,
// and reads an empty string as an empty list, which applies the entry to
// every linter. The audit reads it the same way, so it names only the
// linters the entry waives.
func TestGolangciAuditReadsALintersStringAsGolangciLintDoes(t *testing.T) {
	for _, test := range []struct {
		name    string
		linters string
		want    string
	}{
		{
			name:    "emptyString",
			linters: `""`,
			want: "linters.exclusions.rules holds {linters: \"\", path: .*, text: .+}, which " +
				"names no linter, so it waives every linter with no path, text or source that " +
				"holds a literal character — narrow its path, text or source to the files or " +
				"lines it waives\n",
		},
		{
			name:    "spaceAfterComma",
			linters: `"forbidigo, wrapcheck"`,
			want: "linters.exclusions.rules holds {linters: forbidigo, wrapcheck, path: .*, " +
				"text: .+}, which waives forbidigo with no path, text or source that holds a " +
				"literal character — narrow its path, text or source to the files or lines it " +
				"waives, or list forbidigo under linters.disable\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, [2]string{
				exclusionRules,
				exclusionRules +
					"            - path: .*\n" +
					"              text: .+\n" +
					"              linters: " + test.linters + "\n",
			}))
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Equal(t, test.want+"tiger: 1 auto rules unenforced\n", got.stdout)
			assert.Empty(t, got.stderr)
		})
	}
}
