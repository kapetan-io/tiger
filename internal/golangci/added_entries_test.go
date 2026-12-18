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
				"which drops the findings of wrapcheck, forbidigo in every file — narrow its " +
				"path, text or source to the files or lines it waives, or list wrapcheck, " +
				"forbidigo under linters.disable\n",
		},
		{
			name:  "noPattern",
			entry: "            - linters: [gosec]\n",
			want: "linters.exclusions.rules holds {linters: [gosec]}, which drops the findings " +
				"of gosec in every file — narrow its path, text or source to the files or lines " +
				"it waives, or list gosec under linters.disable\n",
		},
		{
			name:  "noLintersList",
			entry: "            - text: ^.+$\n",
			want: "linters.exclusions.rules holds {text: ^.+$}, which has no linters list and " +
				"so drops every linter's findings in every file — narrow its path, text or " +
				"source to the files or lines it waives\n",
		},
		{
			name: "onlyPathExcept",
			entry: "            - path-except: _test\\.go\n" +
				"              linters: [mnd]\n",
			want: "linters.exclusions.rules holds {linters: [mnd], path-except: _test\\.go}, " +
				"which drops the findings of mnd in every file — narrow its path, text or " +
				"source to the files or lines it waives, or list mnd under linters.disable\n",
		},
		{
			name: "otherLinterNamedBeside",
			entry: "            - path: .*\n" +
				"              linters: [misspell, ireturn]\n",
			want: "linters.exclusions.rules holds {linters: [misspell, ireturn], path: .*}, " +
				"which drops the findings of ireturn in every file — narrow its path, text or " +
				"source to the files or lines it waives, or list ireturn under linters.disable\n",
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

// TestGolangciAuditPassesANarrowExclusion covers the waivers repos add today.
//
// Goal: an entry with a literal character in its path, text or source passes,
// as do entries for linters no auto rule uses or that linters.disable lists.
// The waivers are the shapes in use in an adopter's config: a path and a
// source line, text alone with no path, and a directory under testdata/.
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
