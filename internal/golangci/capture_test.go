package golangci_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

// TestGeneratedCaptureSettingsUnderGolangciLint covers the capture half
// against the real linters.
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
		"lookalike/lookalike.go:8 wrapcheck",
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

// TestGolangciOldTemplateNamesEachCaptureSetting covers a repo on the
// template tiger shipped before the capture settings.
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

// TestGolangciOldBaselineNamesEachCaptureSetting covers a repo whose config
// tiger golangci --init wrote before the capture settings.
//
// Goal: tiger golangci exits 1 and names each capture setting it lacks,
// both test exclusions included, one line each within the style guide.
func TestGolangciOldBaselineNamesEachCaptureSetting(t *testing.T) {
	dir := filepath.Join("testdata", "fixtures", "oldbaseline")
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Empty(t, got.stderr)
	for _, want := range []string{
		"TS-E03: linters.exclusions.rules doesn't exclude forbidigo for _test\\.go by this " +
			"rule's code",
		"TS-E03: linters.exclusions.rules doesn't exclude wrapcheck for _test\\.go, which",
		"TS-E03: linters.settings.forbidigo.forbid doesn't include ^fmt\\.Errorf$, " +
			"^errors\\.New$ limited to pkg ^errors$",
		"TS-E03: linters.settings.wrapcheck.ignore-package-globs isn't set",
		"TS-E03: linters.settings.wrapcheck.ignore-sig-regexps isn't set",
		"TS-E03: linters.settings.wrapcheck.ignore-sigs isn't set, and tiger's baseline for " +
			"the rule \"capture where an error enters\" needs it — set " +
			"linters.settings.wrapcheck.ignore-sigs to [func fmt.Errorf(, func errors.New(, " +
			"func errors.Join(]",
	} {
		assert.Contains(t, got.stdout, want)
	}
	assert.Contains(t, got.stdout, "tiger: 6 auto rules unenforced\n")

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
	dir := initThenEdit(t, [2]string{"                  pkg: ^errors$\n", ""})
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "TS-E03: linters.settings.forbidigo.forbid doesn't include ^errors\\.New$ "+
		"limited to pkg ^errors$, which tiger's baseline for the rule \"make new errors with the "+
		"capture package\" needs — add ^errors\\.New$ limited to pkg ^errors$ to "+
		"linters.settings.forbidigo.forbid\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
}

// TestGolangciAuditChecksATestExclusionByCoverage covers how the audit
// reads linters.exclusions.rules.
//
// Goal: an entry covers a wanted exclusion when it has the wanted path, the
// wanted text or none when none is wanted, and lists the linter, alone or
// with others. An entry that narrows the exclusion, or that drops the text
// the baseline keys on, does not cover it.
func TestGolangciAuditChecksATestExclusionByCoverage(t *testing.T) {
	const separate = "            - linters:\n                - wrapcheck\n" +
		"              path: _test\\.go\n"
	for _, test := range []struct {
		name string
		with string
		want string
	}{
		{
			name: "sharedWithOtherLinters",
			with: "            - linters:\n                - mnd\n                - wrapcheck\n" +
				"                - dupl\n              path: _test\\.go\n",
		},
		{
			name: "narrowedBySource",
			with: "            - linters:\n                - wrapcheck\n" +
				"              path: _test\\.go\n              source: ^func\n",
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "anotherPath",
			with: "            - linters:\n                - wrapcheck\n" +
				"              path: _internal_test\\.go\n",
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "textItDoesNotWant",
			with: "            - linters:\n                - wrapcheck\n" +
				"              path: _test\\.go\n              text: sig\n",
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
		{
			name: "removed",
			with: "",
			want: "doesn't exclude wrapcheck for _test\\.go",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := run(t, "golangci", "-C", initThenEdit(t, [2]string{separate, test.with}))
			if test.want == "" {
				assert.Equal(t, command.ExitClean, got.code)
				assert.Empty(t, got.stdout)
				return
			}
			assert.Equal(t, command.ExitFindings, got.code)
			assert.Contains(t, got.stdout, test.want)
		})
	}

	textless := initThenEdit(t, [2]string{"              text: TS-E03\\.\n", ""})
	got := run(t, "golangci", "-C", textless)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Contains(t, got.stdout, "doesn't exclude forbidigo for _test\\.go by this rule's code")
}

// TestGolangciMisshapenExclusionsWithOneCaptureLinterOff covers an
// exclusions block of the wrong shape when only one of the two linters that
// need linters.exclusions.rules is turned off.
//
// Goal: wrapcheck, still on, reports the exclusion it lacks, and the block
// gets no second line saying it isn't laid out as in the baseline.
func TestGolangciMisshapenExclusionsWithOneCaptureLinterOff(t *testing.T) {
	dir := initThenEdit(t,
		[2]string{"        - revive\n", ""},
		[2]string{"        - forbidigo\n", ""},
		[2]string{
			"    default: standard\n",
			"    default: standard\n    disable:\n        - revive\n        - forbidigo\n",
		},
		[2]string{
			"    exclusions:\n        presets:\n            - comments\n        rules:\n" +
				"            - linters:\n                - wrapcheck\n" +
				"              path: _test\\.go\n            - linters:\n" +
				"                - forbidigo\n              path: _test\\.go\n" +
				"              text: TS-E03\\.\n",
			"    exclusions: oops\n",
		},
	)
	got := run(t, "golangci", "-C", dir)
	assert.Equal(t, command.ExitFindings, got.code)
	assert.Equal(t, "TS-E03: linters.exclusions.rules doesn't exclude wrapcheck for _test\\.go, "+
		"which tiger's baseline for the rule \"capture where an error enters\" needs — copy it "+
		"from tiger golangci --print (tests return errors as they are)\n"+
		"tiger: 1 auto rules unenforced\n", got.stdout)
	assert.Empty(t, got.stderr)
}
