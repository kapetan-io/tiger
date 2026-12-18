package golangci_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kapetan-io/tiger/internal/capture"
	"github.com/kapetan-io/tiger/internal/command"
	"github.com/kapetan-io/tiger/internal/golangci"
)

// lintIssue is one issue from golangci-lint's JSON output, cut to what the
// capture test reads.
type lintIssue struct {
	FromLinter string
	Text       string
	Pos        struct {
		Filename string
		Line     int
	}
}

// lintCapture writes the generated baseline into a copy of the capture
// fixture module, runs the real golangci-lint over it and returns the
// wrapcheck and forbidigo issues. The settings are a regexp and a glob whose
// meaning only a run shows, so no fake stands in for the linter.
func lintCapture(t *testing.T) []lintIssue {
	t.Helper()
	// CI installs golangci-lint for this test. It fails rather than skips
	// without it, since a skipped test passes without running (TS-D07).
	binary, err := exec.LookPath("golangci-lint")
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "capture"))))
	require.Equal(t, command.ExitClean, run(t, "golangci", "-C", dir, "--init").code)
	generated := readFile(t, filepath.Join(dir, ".golangci.yml"))
	require.Contains(t, generated, "- example.com/app{,/*}\n")
	require.Contains(t, generated, regexp.QuoteMeta(capture.Package))

	report := filepath.Join(t.TempDir(), "report.json")
	lint := exec.Command(binary, "run", "--output.json.path", report,
		"--output.text.path", os.DevNull, "./...")
	lint.Dir = dir
	// golangci-lint exits 1 when it reports issues, and 1 is all it may exit.
	var exit *exec.ExitError
	_, err = lint.Output()
	require.ErrorAs(t, err, &exit)
	require.Equal(t, 1, exit.ExitCode(), string(exit.Stderr))

	var parsed struct{ Issues []lintIssue }
	require.NoError(t, json.Unmarshal([]byte(readFile(t, report)), &parsed))
	issues := []lintIssue{}
	for _, issue := range parsed.Issues {
		if issue.FromLinter == "wrapcheck" || issue.FromLinter == "forbidigo" {
			issues = append(issues, issue)
		}
	}
	return issues
}

// TestGeneratedCaptureSettingsUnderGolangciLint covers the generated
// wrapcheck and forbidigo settings under the real golangci-lint, run over the
// example.com/app fixture module.
//
// Goal: under the baseline tiger golangci --init writes, an outside error
// returned with no capture, or captured with fmt.Errorf or another package's
// wrap, is a finding, and so is a new error from fmt.Errorf or the standard
// errors.New. A capture with github.com/kapetan-io/errors, and an error from
// the module's own code returned as it is, are not. A _test.go file and a
// generated file get no wrapcheck or TS-E03 forbidigo finding, the test file
// keeps the other bans, and no line is reported by both linters.
func TestGeneratedCaptureSettingsUnderGolangciLint(t *testing.T) {
	issues := lintCapture(t)

	got := make([]string, 0, len(issues))
	for _, issue := range issues {
		got = append(got, fmt.Sprintf("%s:%d %s", issue.Pos.Filename, issue.Pos.Line,
			issue.FromLinter))
	}
	assert.ElementsMatch(t, []string{
		// An outside error returned bare.
		"store/store.go:15 wrapcheck",
		"store/store.go:23 wrapcheck",
		"lookalike/lookalike.go:11 wrapcheck",
		// A wrap from a package whose path only ends in the capture package's.
		"lookalike/lookalike.go:18 wrapcheck",
		// A method of an interface declared outside the module, returned bare.
		"svc/svc.go:39 wrapcheck",
		// Another package's wrap and another package's new error.
		"newerr/newerr.go:34 wrapcheck",
		"newerr/newerr.go:39 wrapcheck",
		// The capture package's errors.New records no location.
		"newerr/newerr.go:19 wrapcheck",
		// fmt.Errorf, at a return or not.
		"cap/cap.go:43 forbidigo",
		"cap/cap.go:50 forbidigo",
		"newerr/newerr.go:23 forbidigo",
		"newerr/newerr.go:27 forbidigo",
		"newerr/newerr.go:57 forbidigo",
		"svc/svc.go:21 forbidigo",
		// The standard errors.New, a sentinel included.
		"newerr/newerr.go:13 forbidigo",
		"newerr/newerr.go:17 forbidigo",
		// The test exclusion keys on TS-E03, so time.Sleep stays banned.
		"newerr/newerr_test.go:20 forbidigo",
	}, got)

	lines := map[string]string{}
	for _, issue := range issues {
		line := fmt.Sprintf("%s:%d", issue.Pos.Filename, issue.Pos.Line)
		assert.NotContains(t, lines, line)
		lines[line] = issue.FromLinter
		if issue.FromLinter == "forbidigo" && strings.Contains(issue.Text, "TS-E03.") {
			assert.Contains(t, issue.Text, capture.Package)
		}
	}
}

// TestGolangciOldTemplateNamesEachCaptureSetting covers a repo on a template
// with no capture settings: wrapcheck's ignore-sigs as golangci-lint's
// default, no ignore-sig-regexps or ignore-package-globs, and no TS-E03 bans.
//
// Goal: tiger golangci exits 1 and names each capture setting that differs,
// one line each within the style guide. The old template excludes wrapcheck
// for _test\.go in an entry shared with other linters, which covers that
// exclusion, so it gets no line.
func TestGolangciOldTemplateNamesEachCaptureSetting(t *testing.T) {
	dir := filepath.Join("testdata", "fixtures", "oldtemplate")
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, "TS-E03: linters.exclusions.rules doesn't exclude forbidigo for _test\\.go "+
		"by this rule's code, which tiger's baseline for the rule \"make new errors with the "+
		"capture package\" needs — copy it from tiger golangci --print "+
		"(tests make errors any way)\n"+
		"TS-E03: linters.settings.forbidigo.forbid doesn't include ^fmt\\.Errorf$, ^errors\\.New$ "+
		"limited to pkg ^errors$, which tiger's baseline needs — add each\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-package-globs isn't set, and tiger's baseline "+
		"for the rule \"capture where an error enters\" needs it — set "+
		"linters.settings.wrapcheck.ignore-package-globs to [fixture.example/oldtemplate{,/*}]\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-sig-regexps isn't set, and tiger's baseline "+
		"for the rule \"capture where an error enters\" needs it — copy it from tiger golangci "+
		"--print\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-sigs differs from tiger's baseline for the "+
		"rule \"capture where an error enters\" — set it to [func fmt.Errorf(, func errors.New(, "+
		"func errors.Join(] (tiger compares exactly, so a stricter value also fails)\n"+
		"tiger: 5 auto rules unenforced\n", got.stdout)

	findings, err := golangci.Verify(dir)
	require.NoError(t, err)
	for _, finding := range findings {
		checkStyle(t, finding)
	}
}

// TestGolangciAuditRejectsAnErrorsNewBanWithoutPkg covers a ban's identity.
//
// Goal: a ban on ^errors\.New$ with no pkg also bans the capture package's
// errors.New, so it is not the baseline's ban and the audit names the ban
// it wants.
func TestGolangciAuditRejectsAnErrorsNewBanWithoutPkg(t *testing.T) {
	dir := initThenChange(t, func(t *testing.T, config map[string]any) {
		at := block(t, config, "linters.settings.forbidigo.forbid")
		forbid, isList := at.parent[at.key].([]any)
		require.True(t, isList)
		for _, element := range forbid {
			ban, isBan := element.(map[string]any)
			if isBan && ban["pattern"] == `^errors\.New$` {
				delete(ban, "pkg")
				return
			}
		}
		require.Fail(t, "no errors.New ban")
	})
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "TS-E03: linters.settings.forbidigo.forbid doesn't include ^errors\\.New$ "+
		"limited to pkg ^errors$, which tiger's baseline for the rule \"make new errors with the "+
		"capture package\" needs — add ^errors\\.New$ limited to pkg ^errors$ to "+
		"linters.settings.forbidigo.forbid\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
}

// testExclusion replaces the baseline's _test\.go exclusion for linter with
// each of entries; with none, it removes the exclusion.
func testExclusion(linter string, entries ...map[string]any) keyEdit {
	return func(t *testing.T, config map[string]any) {
		at := block(t, config, "linters.exclusions.rules")
		rules, isList := at.parent[at.key].([]any)
		require.True(t, isList)
		for i, element := range rules {
			rule, isRule := element.(map[string]any)
			if !isRule || rule["path"] != `_test\.go` {
				continue
			}
			linters, isList := rule["linters"].([]any)
			if isList && slices.Equal(linters, []any{linter}) {
				kept := slices.Delete(slices.Clone(rules), i, i+1)
				for _, entry := range entries {
					kept = append(kept, entry)
				}
				at.parent[at.key] = kept
				return
			}
		}
		require.Fail(t, "no _test.go exclusion for "+linter)
	}
}

// TestGolangciAuditChecksATestExclusionByCoverage covers how the audit
// reads linters.exclusions.rules.
//
// Goal: an entry covers a wanted exclusion when it has the wanted path, the
// wanted text or none when none is wanted, and lists the linter, alone or
// with others. An entry that narrows the exclusion, or that drops the text
// the baseline keys on, does not cover it.
func TestGolangciAuditChecksATestExclusionByCoverage(t *testing.T) {
	for _, test := range []struct {
		name string
		edit keyEdit
		want string
	}{
		{
			name: "sharedWithOtherLinters",
			edit: testExclusion("wrapcheck", map[string]any{
				"linters": []any{"mnd", "wrapcheck", "dupl"}, "path": `_test\.go`,
			}),
		},
		{
			name: "narrowedBySource",
			edit: testExclusion("wrapcheck", map[string]any{
				"linters": []any{"wrapcheck"}, "path": `_test\.go`, "source": "^func",
			}),
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "anotherPath",
			edit: testExclusion("wrapcheck", map[string]any{
				"linters": []any{"wrapcheck"}, "path": `_internal_test\.go`,
			}),
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "textItDoesNotWant",
			edit: testExclusion("wrapcheck", map[string]any{
				"linters": []any{"wrapcheck"}, "path": `_test\.go`, "text": "sig",
			}),
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "removed",
			edit: testExclusion("wrapcheck"),
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "forbidigoWithoutText",
			edit: testExclusion("forbidigo", map[string]any{
				"linters": []any{"forbidigo"}, "path": `_test\.go`,
			}),
			want: "doesn't exclude forbidigo for _test\\.go by this rule's code",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenChange(t, test.edit))
			if test.want == "" {
				assert.Equal(t, command.ExitClean, got.code)
				assert.Empty(t, got.stdout)
				return
			}
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Contains(t, got.stdout, test.want)
		})
	}
}

// TestGolangciInitWritesTheCaptureSettings covers the capture settings
// tiger golangci --init writes.
//
// Goal: wrapcheck skips only the module's own packages, root included, read
// from go.mod, and the capture package's wraps; forbidigo bans fmt.Errorf and
// the standard errors.New alone, by type, each with a message naming the
// capture package.
func TestGolangciInitWritesTheCaptureSettings(t *testing.T) {
	dir := t.TempDir()
	moduleFile{dir: dir, module: "capture.example/project"}.write(t)
	require.Equal(t, command.ExitClean, run(t, "golangci", "-C", dir, "--init").code)

	var config struct {
		Linters struct {
			Settings struct {
				Wrapcheck map[string][]string
				Forbidigo struct {
					AnalyzeTypes bool `yaml:"analyze-types"`
					Forbid       []map[string]string
				}
			}
		}
	}
	require.NoError(t, yaml.Unmarshal([]byte(readFile(t, filepath.Join(dir, ".golangci.yml"))),
		&config))

	assert.Equal(t, map[string][]string{
		"ignore-package-globs": {"capture.example/project{,/*}"},
		"ignore-sig-regexps": {
			`^func (\(\*)?` + regexp.QuoteMeta(capture.Package) + `(\.Attrs\))?\.(Wrap|Errorf?)\(`,
		},
		"ignore-sigs": {"func fmt.Errorf(", "func errors.New(", "func errors.Join("},
	}, config.Linters.Settings.Wrapcheck)

	forbidigo := config.Linters.Settings.Forbidigo
	assert.True(t, forbidigo.AnalyzeTypes)
	bans := map[string]map[string]string{}
	for _, ban := range forbidigo.Forbid {
		bans[ban["pattern"]] = ban
	}
	require.Contains(t, bans, `^fmt\.Errorf$`)
	assert.NotContains(t, bans[`^fmt\.Errorf$`], "pkg")
	assert.Contains(t, bans[`^fmt\.Errorf$`]["msg"], capture.Package)
	require.Contains(t, bans, `^errors\.New$`)
	assert.Equal(t, "^errors$", bans[`^errors\.New$`]["pkg"])
	assert.Contains(t, bans[`^errors\.New$`]["msg"], capture.Package)
}

// TestGolangciOldBaselineReportsOnlyTheCaptureSettings covers a repo whose
// config tiger golangci --init wrote with no capture settings and no test
// exclusions.
//
// Goal: the audit's whole output is the six TS-E03 lines, each naming the
// setting and the value tiger's baseline wants for this module, one line each
// within the style guide, and nothing else in the old baseline is reported.
func TestGolangciOldBaselineReportsOnlyTheCaptureSettings(t *testing.T) {
	dir := filepath.Join("testdata", "fixtures", "oldbaseline")
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	assert.Equal(t, "TS-E03: linters.exclusions.rules doesn't exclude forbidigo for _test\\.go "+
		"by this rule's code, which tiger's baseline for the rule \"make new errors with the "+
		"capture package\" needs — copy it from tiger golangci --print "+
		"(tests make errors any way)\n"+
		"TS-E03: linters.settings.forbidigo.forbid doesn't include ^fmt\\.Errorf$, ^errors\\.New$ "+
		"limited to pkg ^errors$, which tiger's baseline needs — add each\n"+
		"TS-E03: linters.exclusions.rules doesn't exclude wrapcheck for _test\\.go, which "+
		"tiger's baseline for the rule \"capture where an error enters\" needs — copy it from "+
		"tiger golangci --print (tests return errors as they are)\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-package-globs isn't set, and tiger's baseline "+
		"for the rule \"capture where an error enters\" needs it — set "+
		"linters.settings.wrapcheck.ignore-package-globs to [fixture.example/oldbaseline{,/*}]\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-sig-regexps isn't set, and tiger's baseline "+
		"for the rule \"capture where an error enters\" needs it — copy it from tiger golangci "+
		"--print\n"+
		"TS-E03: linters.settings.wrapcheck.ignore-sigs isn't set, and tiger's baseline for the "+
		"rule \"capture where an error enters\" needs it — set "+
		"linters.settings.wrapcheck.ignore-sigs to [func fmt.Errorf(, func errors.New(, "+
		"func errors.Join(]\n"+
		"tiger: 6 auto rules unenforced\n", got.stdout)

	findings, err := golangci.Verify(dir)
	require.NoError(t, err)
	for _, finding := range findings {
		checkStyle(t, finding)
	}
}

// TestGolangciAuditNamesABanHeldOnlyWithAPkg covers a baseline ban with no
// pkg that the config holds with a pkg, which applies to fewer calls.
//
// Goal: held only with a pkg, the line names the ban as needing no pkg, so the
// reader doesn't take the entry they hold for the one tiger wants. Held also
// with no pkg, or with a pkg that is null or empty, the ban is in force and
// passes.
func TestGolangciAuditNamesABanHeldOnlyWithAPkg(t *testing.T) {
	sleepBan := func(change func(ban map[string]any, forbid []any) []any) keyEdit {
		return func(t *testing.T, config map[string]any) {
			at := block(t, config, "linters.settings.forbidigo.forbid")
			forbid, isList := at.parent[at.key].([]any)
			require.True(t, isList)
			for _, element := range forbid {
				ban, isBan := element.(map[string]any)
				if isBan && ban["pattern"] == `^time\.Sleep$` {
					at.parent[at.key] = change(ban, forbid)
					return
				}
			}
			require.Fail(t, "no time.Sleep ban")
		}
	}
	onlyWithPkg := sleepBan(func(ban map[string]any, forbid []any) []any {
		ban["pkg"] = "^time$"
		return forbid
	})
	alsoWithoutPkg := sleepBan(func(ban map[string]any, forbid []any) []any {
		return append(forbid, map[string]any{"pattern": ban["pattern"], "pkg": "^time$"})
	})
	nullPkg := sleepBan(func(ban map[string]any, forbid []any) []any {
		ban["pkg"] = nil
		return forbid
	})
	// forbidigo reads pkg: "" as no limit, the same as no pkg.
	emptyPkg := sleepBan(func(ban map[string]any, forbid []any) []any {
		ban["pkg"] = ""
		return forbid
	})

	dir := initThenChange(t, onlyWithPkg)
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "TS-C08: linters.settings.forbidigo.forbid doesn't include ^time\\.Sleep$ "+
		"with no pkg, which tiger's baseline for the rule \"no time.Sleep in production code\" "+
		"needs — add ^time\\.Sleep$ with no pkg to linters.settings.forbidigo.forbid\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
	findings, err := golangci.Verify(dir)
	require.NoError(t, err)
	for _, finding := range findings {
		checkStyle(t, finding)
	}

	for _, edit := range []keyEdit{alsoWithoutPkg, nullPkg, emptyPkg} {
		got = run(t, "golangci", "-C", initThenChange(t, edit))
		assert.Equal(t, command.ExitClean, got.code)
		assert.Empty(t, got.stdout)
	}
}
