# Tiger User Guide

This page is the reference for running tiger: each command, the files a repository commits for
it, the pull request workflow for `tiger changed`, and the settings the golangci-lint plugin
needs. The [Explainer](Tiger%20Explainer.md) says what tiger is for and why, and defines the
concepts this page uses. The [Rule Reference](Tiger%20Rule%20Reference.md) covers each rule.

## Install

```
go install github.com/kapetan-io/tiger/cmd/tiger@latest
```

Tiger has no released tags yet, so `@latest` installs the newest commit on `main`. Pin a commit
(`@<commit sha>`) when a CI job must not change under you.

To call Tiger's `assert` package, require it on its own. It is a separate module that needs nothing
else, so it adds no dependency on `golang.org/x/tools` to your `go.mod`:

```
go get github.com/kapetan-io/tiger/assert@<commit sha>
```

A project that already requires `github.com/kapetan-io/tiger` from before `assert` was split out gets
`ambiguous import` from that command. If it uses only `assert`, it drops the root module instead:

```
go get github.com/kapetan-io/tiger@none github.com/kapetan-io/tiger/assert@<commit sha>
go mod tidy
```

Tiger reads the export data that the `go` command writes, so install a current Tiger when you upgrade Go.
A Tiger that predates this note fails every package load under Go 1.27.2 and later with `export data version 5 is
greater than maximum supported version 4`.

## Commands

`tiger -h` lists every command, and `tiger <command> -h` lists a command's flags, except
`tiger changed -h` and `tiger changed-tests -h`, which print only their usage line.

```
tiger check ./...               # run the registered custom-rule analyzers
tiger check --show-facts ./...  # also print computed facts in pin syntax
tiger budget ./...              # report packages over their budget rows
tiger budget --write ./...      # lower tiger.budget.yaml to the current counts
tiger golangci                  # audit .golangci.yml against the auto-rule baseline
tiger golangci --init           # generate the baseline config for a new project
tiger golangci --print          # write the baseline to stdout for hand merging
tiger pattern                   # list every pattern
tiger pattern shutdown-loop     # print one pattern: its code, tests and reviewer checklist
tiger pattern --rule TS-C02     # list the patterns behind a rule code
tiger pin Drain ./...           # freeze a function's computed facts into //tiger: pins
tiger pin --dry-run Drain ./... # print what tiger pin would write, write nothing
tiger changed main              # calls each function started or stopped making since main
tiger changed --format markdown main   # the same report as a pull request comment
tiger changed-tests main        # existing tests this branch modifies or deletes
tiger changed-tests --format json main # the same list for a script, such as a PR labeler
```

Every command but `tiger pattern` takes `-C dir` to run as if started in `dir`.

The generated baseline turns on gocritic's `hugeParam` and `rangeValCopy` for TS-M03, so a project
that adopts it, or fixes its config to match, gets findings for every struct larger than 64 bytes
passed or ranged by value. `tiger golangci` compares the thresholds exactly (65) and reports a
config that names `hugeParam` or `rangeValCopy` in `disabled-checks`, or `performance` in
`disabled-tags`, since either switches the check off. To silence one finding, use
`//nolint:gocritic` at its site.

The baseline sets govet's `enable-all` for the shadow check TS-S14 needs and disables
`fieldalignment`, which orders struct fields by size, a thing no Tiger rule asks for.
`tiger golangci` reports a `govet.disable` list that is missing or names any other analyzer.

Outside the settings blocks of linters tiger doesn't enforce, the audit compares every key with
the baseline and names the one that differs. A config may change only the two `enable` lists,
`linters.default`, `issues.uniq-by-line`, `linters.exclusions.rules`, `run.timeout`,
`run.concurrency`, the `output` block, and the baseline's per-project keys: depguard's
`rules.baseline` and `rules.reflect.files`, exhaustruct's `include`, mnd's `ignored-numbers`,
varnamelen's `ignore-names` and `ignore-decls`, and gci's `custom-order`. It may also add keys
that hide nothing the baseline reports: `linters.exclusions.generated: strict` or `disable`, the
`common-false-positives` preset, `warn-unused` under either `exclusions` block, and
golangci-lint's own defaults `run.tests: true` and `issues.new: false`. Any other key that differs
is a finding. Some of those keys, such as `linters.exclusions.paths` or `run.tests: false`, hide
findings while every linter still looks turned on.

Under `linters.settings` and `formatters.settings`, the settings block of a linter or formatter an
auto rule uses, and that `linters.disable` doesn't list, holds only the keys tiger's rules name,
their other forms (such as gocritic's `enabled-tags` and `disabled-checks`), and the per-project
keys above. A key such as wrapcheck's `extra-ignore-sigs: ["("]` switches the check off, so any
other key is a finding. A rule's list may still gain elements, such as one more `forbidigo` ban.
The block of a linter no auto rule uses, or one listed under `linters.disable`, is yours.

golangci-lint reads config keys without regard to letter case, so it reads `ERRCHECK:` as
`errcheck:`, and beside `errcheck:` it may apply the `ERRCHECK:` block in its place. Tiger's
baseline spells each key one way, so outside the blocks that are yours, a key spelled in other
case, such as `ERRCHECK:` beside `errcheck:` or in its place, is a key the baseline doesn't set,
and the audit names each key under it. Beside the key golangci-lint reads it as, the audit also
names it, or a key under it, when it holds nothing, as in `ERRCHECK: {}` or
`ERRCHECK: {check-blank: null}`. In the entries of a list an enforced rule holds entries in, such
as forbidigo's bans, depguard's denies and revive's rules, golangci-lint reads `Pkg:` as `pkg:` and
`Disabled:` as `disabled:`, while the audit compares only the lowercase key. So the audit names
any key in such an entry that isn't spelled in lowercase.

An entry you add to `linters.exclusions.rules` needs a literal character in its `path`, `text` or
`source` when it names a linter an auto rule uses and `linters.disable` doesn't list, or when it
names no linter (golangci-lint then applies it to every linter). An entry such as
`{path: .*, linters: [wrapcheck]}` waives that linter in every file, so the audit names it. A
waiver such as `{path: ^internal/client/, linters: [mnd]}` or
`{text: "^fieldalignment:", linters: [govet]}` passes. `path-except` doesn't count, because it
names what stays reported. A pattern that doesn't compile is a finding too. The audit can't tell a broad pattern that holds a literal, such as
`\.go$`, from a narrow one.

The baseline needs some entries in `linters.exclusions.rules`, such as the `_test\.go`
exclusion for `wrapcheck`. Your config has such an entry when one of its entries:

- has the same `path`,
- has the same `text`, or none when the baseline's has none,
- lists the linter, alone or with others,
- and has no other key. A key such as `source` makes it apply to fewer findings.

These are the entries golangci-lint applies everywhere the baseline's would. When the
baseline's `text` is the rule's own code, such as `TS-E03\.`, the audit line says "by this
rule's code". A `forbidigo` ban is the same ban only when both its `pattern` and its `pkg` match, so a
ban on `^errors\.New$` with no `pkg` doesn't stand in for the baseline's, which leaves the capture
package's `errors.New` allowed.

A project that turns linters on one at a time lists the ones still off under `linters.disable`.
The audit skips the rules those linters enforce, settings included, so every line it prints is
something to fix. A linter missing from `linters.enable` with no `linters.disable` entry is still
reported, so a line deleted by mistake doesn't pass. A formatter can't be listed there, since
golangci-lint refuses to load such a config, and the audit reports one that is.

The analysis is deterministic static analysis and never a language model (ADR-0015). Tiger
itself calls no outside service. It loads packages through the `go` command, which fetches a
missing module the way `go build` would.

### `tiger check` and `tiger budget`

Exit codes are 0 clean, 1 findings, and 2 operational failure. A package that fails to load is
never reported as clean.

A rule either blocks or it is not a rule (ADR-0012). Blocking findings fail the run. The other
findings are advisory: every escape directive, every skipped test, and the few rules the
registry marks advisory, which the Rule Reference lists by severity. They are counted per
package against `tiger.budget.yaml`. Under budget they print nothing. A package over one of its
rows, or with counted findings for a rule it has no row for, fails the run with a `TS-D06` line
followed by the counted findings.

A synthesized loop variant is a computed fact, not a rule. It prints only under `--show-facts`,
in exact, freeze-ready pin syntax, and is what `tiger pin` freezes.

Output is deterministic and sorted by position. Tiger's own CI runs the check twice and diffs
the bytes, with and without `--show-facts`.

### `tiger changed`

`tiger changed <base>` compares the merge base of `<base>` and HEAD with the working tree and
prints, for each function, the calls it added and removed in other packages (or in functions of
its own package that call another package), then what the report could not see. It exits 0 for
any report and 2 when no report can be produced. Flags go before `<base>`.
`tiger changed --format json <base>` prints the same report as one JSON object
(`tiger.changed/v1`) that also gives every call site as a file and line, tagged `base` or
`head`, for an agent reviewer. ADR-0030 records the decision.

`tiger changed` answers whether a standard library function reaches package `syscall` from a
reach file it keeps in Go's build cache (`go env GOCACHE`), never in the project. The file is
keyed by the tiger binary, the Go version, GOOS, GOARCH, `CGO_ENABLED`, `GOEXPERIMENT`,
`GOFLAGS`, `GOFIPS140` and the CPU-level variables such as `GOAMD64`, so settings that change
the standard library never share an answer.

- When the file is missing, damaged or was removed by `go clean -cache`, tiger regenerates it
  from source, which takes a few seconds.
- Go's own cache trim deletes it after five days without a run, except under `GOCACHEPROG`,
  where Go never trims and nothing removes it.
- A CI job that already caches `GOCACHE`, as `actions/setup-go` does, keeps it with no extra
  step. A cache restored from a run that used a different tiger build misses, because the key
  names the binary, and tiger regenerates the file.
- When the base and head `go.mod` files select different Go toolchains (a `toolchain` line or
  `GOTOOLCHAIN`), each tree reads the reach file for its own toolchain, and the first run with
  such a pair makes two.
- No CI runner covers Windows, so whether tiger can replace the reach file while another run
  holds it open is untested there.
- When tiger cannot write the reach file but Go can still build, for example because something
  else sits at its path, the report still prints and stderr says the file could not be saved.
- With `GOCACHE=off` or a read-only cache Go cannot build the standard library either, and
  `tiger changed` exits 2.

### `tiger changed-tests`

`tiger changed-tests <base>` compares the merge base of `<base>` and HEAD with the working tree
and lists each test function that existed at the merge base and that the working tree modifies or
deletes, with its package and file. A pull request that changes an existing test has probably changed the
behavior that test guarded, so those are the tests a reviewer reads first. It exits 0 for any
report and 2 when no report can be produced, and flags go before `<base>`.

It reads every module at and below the run directory: the module the run directory sits in, each
nested module (a directory below it with its own `go.mod`), and modules nested inside those. One
run at the repository root covers them all, even when the root has no `go.mod` of its own. A
test's `file` is relative to the run directory and its `package` is the import path in its own
module, so `tools/lint/lint_test.go` in module `example.com/tools` reports package
`example.com/tools/lint`. A branch that removes a nested module reports its tests deleted.
Directories that `go test ./...` skips (`testdata`, `vendor`, and names starting with `.` or `_`)
are not searched for modules, and a module inside one is neither read nor named. A `go.work` file
is ignored: modules are found from the `go.mod` files in the tree alone.

A nested module that cannot be read is named in the report with the reason and the revision, and
its tests are not compared at either revision, so an empty list never means "nothing changed" in a
module that was not read. That covers a `go.mod` with no `module` line or one the run cannot open,
a directory inside the module that cannot be listed, and a test file that cannot be opened or does
not parse. A module unread at both revisions for different reasons is listed once per revision, each row
naming its revision. A module nested inside an unread one is still read. When any of these happen in the
module the run directory sits in, no report is produced.

- Only top-level `Test`, `Benchmark`, `Fuzz` and `Example` functions in `_test.go` files count.
  Test methods on suite types, helpers and testdata are not reported.
- A test counts as modified when its signature or body differs in its Go tokens. An edit to
  comments or spacing alone is not a change, except an Example's `// Output:` comment, which
  `go test` checks. Moving a test to another file in the same directory with the same body is not
  a change, even into or out of the external test package (`package cart_test`), because
  `go test` runs both together. A test is matched by its directory, so a branch that renames the
  module reports a modified test under the new path and a deleted one under the path it had.
- Tests added since the merge base are never listed, so a branch that only adds tests reports
  nothing.
- It reads the test files without type-checking them. A test file in the run directory's module
  that does not parse at either revision exits 2 rather than reporting the tests inside it as
  deleted, and one in a nested module names that module as unread.

What it does not report:

- A change to a file's `//go:build` line alone, which changes where its tests run.
- Two build-tagged copies of one test whose bodies are swapped, say `TestOS` in `a_test.go`
  (`linux`) and `b_test.go` (`!linux`). Each body still matches a copy on the other side.
- A test the branch moves into a gitignored `_test.go` file reads as unchanged in a local run,
  because the working tree still has it; CI's checkout does not, so CI reports it deleted.
- Any test when the merge base has no `go.mod` at, above or below the run directory. Only the
  repository's files count at the merge base, so a `go.mod` above the repository is read at head
  only.

`tiger changed-tests --format json <base>` prints one JSON object (`tiger.changed-tests/v1`).
Its `changes_existing_tests` field is true when the list is not empty, so a script can decide from
one field. `unread_modules` lists each nested module left unread, as above, and is `[]` when every
module was read:

```json
{
  "schema": "tiger.changed-tests/v1",
  "base": {"ref": "main", "commit": "<merge base sha>", "merge_base": true},
  "head": {"commit": "<head sha>", "dirty": false},
  "changes_existing_tests": true,
  "tests": [
    {"package": "example.com/shop/cart", "file": "cart/cart_test.go",
     "function": "TestTotal", "change": "modified"}
  ],
  "unread_modules": [
    {"dir": "tools", "reason": "go.mod has no module line at head"}
  ]
}
```

`change` is `modified` or `deleted`. `file` is relative to the directory tiger ran in. It names
the file at head for a modified test and the file at the merge base for a deleted one. When one name
has more than one definition in a directory, through build constraints or in both the package and
its external test package, each definition is matched to an identical one on the other side, and
`file` names the definition that changed or was deleted. `package` is
the import path of the test's directory, also for a test in the external test package.

## Posting the report on a pull request

`--format markdown` prints the report as a pull request comment. Its first line is
`<!-- tiger-changed -->`, the marker the workflow below uses to find its one comment and update
it on every push, so a pull request never collects a stack of them. The comment stays under
GitHub's 65,536-character limit. Past 60,000 characters it drops each new package's call list,
then cuts the main list after its last whole function and says how many calls it left out.
Tiger never talks to GitHub. The workflow posts.

```yaml
name: tiger-changed
on: pull_request

permissions:
  contents: read
  pull-requests: write

# One run per pull request at a time. Without this, two quick pushes can both find
# no comment and post two, or an older run can finish last and overwrite the newer report.
concurrency:
  group: tiger-changed-${{ github.event.number }}
  cancel-in-progress: true

jobs:
  changed:
    runs-on: ubuntu-latest
    steps:
      # Check out the pull request's own head commit, not the default merge commit
      # (refs/pull/N/merge). The comment's heading names this commit, and the merge base must
      # be the fork point that "Files changed" compares against. fetch-depth 0
      # keeps the history tiger needs to find it; without it tiger exits 2.
      - uses: actions/checkout@v4
        with:
          ref: ${{ github.event.pull_request.head.sha }}
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go install github.com/kapetan-io/tiger/cmd/tiger@latest   # or a pinned commit, see Install
      - name: post the report as one sticky comment
        env:
          GH_TOKEN: ${{ github.token }}
          BASE_REF: ${{ github.base_ref }}
        # The report goes outside the checkout: a new file in it would make tiger
        # label the head "+ uncommitted changes".
        run: |
          tiger changed --format markdown "origin/$BASE_REF" > "$RUNNER_TEMP/changed.md"
          tiger changed "origin/$BASE_REF" >> "$GITHUB_STEP_SUMMARY"
          id=$(gh api repos/${{ github.repository }}/issues/${{ github.event.number }}/comments --paginate \
            --jq '.[] | select(.body | startswith("<!-- tiger-changed -->")) | .id' | head -1)
          if [ -n "$id" ]; then
            gh api -X PATCH repos/${{ github.repository }}/issues/comments/$id -F body=@"$RUNNER_TEMP/changed.md"
          else
            gh api repos/${{ github.repository }}/issues/${{ github.event.number }}/comments -F body=@"$RUNNER_TEMP/changed.md"
          fi
```

Every run posts, an empty report included, because a comment that says what tiger compared and
what it cannot see is the evidence that it ran on this head. If tiger exits 2 the step fails
before anything is posted. Pull requests from forks get a read-only token, so this job cannot
comment on them.

## The committed files

### `tiger.yaml`

`tiger.yaml` holds the facts a repository tells the analyzers. Every analyzer entry is a value,
a reason, and an optional package scope, reviewed like code. An entry widens what an analyzer
detects or corrects a dictionary. No entry names a function, file, or site to exempt
(ADR-0003, ADR-0005), with one exception, `comments.allow`, below. When the file exists, setting the same analyzer flag on the command line
is an error, because the committed file is the reviewed source.

```yaml
version: 1
ioinloop:
  packages:
    - value: github.com/jackc/pgx/v5
      reason: every call is a network round trip
      packages: [internal/store/...]
comments:
  allow:
    - value: internal/legacy
      reason: imported from v1; reasons move into tests under PLAT-212
```

The `comments.allow` entries are directories rather than package scopes. TS-L14 blocks prose
comments in production code, TS-L15 holds a package comment to one paragraph, TS-L16 fails a file
that holds only comments, and an entry exempts a directory's whole subtree from all three (`.` is
the whole module). It is the one entry that names a place to exempt, a brownfield adoption path that
review of `tiger.yaml` guards (ADR-0031).

A `nolint` block with `forbid: true` and a reason turns on the ban on `//nolint`, so
`tiger check` reports every one in a checked package. The
[Rule Reference's TS-L09 entry](Tiger%20Rule%20Reference.md) shows the block and the finding.

### `tiger.budget.yaml`

`tiger.budget.yaml` holds what the repository admits it owes, one number per package per
counted rule. The [Explainer's section on the budget](Tiger%20Explainer.md#the-budget-and-the-ratchet)
says how `tiger budget --write` lowers it and why nothing raises it (ADR-0011). The first run
after adoption fails on every package carrying an escape or a skipped test until
`tiger budget --write` records the counts once.

```yaml
internal/pin:
  TS-L09: 1
internal/store:
  TS-D07: 3
```

### `tiger.layers.yaml`

`tiger.layers.yaml` is optional and declares the import graph (TS-X03). The
[Explainer's section on the layer file](Tiger%20Explainer.md#the-layer-file-says-what-each-package-may-import)
shows its format and what fails. `config/tiger.layers.yaml` in this repository is a template to
copy next to `go.mod`.

## Capturing errors

TS-E03 asks for every error to be **captured** once, at the return where it enters the module
from outside or is made new. A capture is the one call to `Wrap`, `Errorf` or `Error` of
`github.com/kapetan-io/errors`, directly or after `With` or `WithAttr`, and it records the
function, file and line where it was made. Every other function in the module returns the error
as it is. The module is the one `go.mod` names.

The baseline turns on two linters for this:

- `wrapcheck` reports an error from outside the module returned with no capture. Its
  `ignore-package-globs` entry, `<module>{,/*}`, lets an error from the module's own code go
  back as it is; `<module>/*` alone would miss the module's root package. Its
  `ignore-sig-regexps` entry accepts a capture, and `ignore-sigs` leaves `fmt.Errorf`, the
  standard `errors.New` and `errors.Join` to the next linter, so no line is reported twice.
- `forbidigo` reports `fmt.Errorf` and the standard library's `errors.New`, returned or not.
  The ban carries `pkg: ^errors$`, so the capture package's own `errors.New` is allowed.

Neither linter reports in a `_test.go` file, through two `linters.exclusions.rules` entries,
or in a generated file, which golangci-lint skips by default. The `forbidigo` exclusion matches
the text `TS-E03\.`, so a test still gets the other bans, such as `time.Sleep`.

| The line | The edit |
| --- | --- |
| `error returned from external package is unwrapped: sig: func os.ReadFile(name string) ([]byte, error) (wrapcheck)` | `return nil, errors.Wrap(err)` from `github.com/kapetan-io/errors`, or `errors.With("name", name).Wrap(err)` to add a field |
| `error returned from interface method should be wrapped: sig: func (io.Reader).Read(p []byte) (n int, err error) (wrapcheck)` | the same |
| `error returned from external package is unwrapped: sig: func example.org/xerr.Wrap(err error, msg string) error (wrapcheck)` | replace the other package's wrap with `errors.Errorf("stat: %w", err)` |
| `error returned from external package is unwrapped: sig: func example.org/xerr.New(msg string) error (wrapcheck)` | `return errors.Error("...")` in place of the other package's constructor |
| `error returned from external package is unwrapped: sig: func github.com/kapetan-io/errors.New(text string) error (wrapcheck)` | `return errors.Error("...")`, which records where it was made. `errors.New` from the capture package records nothing, so it stays for a package-level sentinel only |
| ``use of `fmt.Errorf` forbidden because "TS-E03. Make the error with errors.Errorf from github.com/kapetan-io/errors, ..." (forbidigo)`` | change `fmt.Errorf` to `errors.Errorf` and keep the arguments. If the wrapped error came from the module, return it as it is |
| ``use of `errors.New` forbidden because "TS-E03. Import github.com/kapetan-io/errors in place of errors. ..." (forbidigo)`` | change the import. A package-level sentinel keeps `errors.New`. At a return use `errors.Error` |

The `wrapcheck` lines name the call but not the edit, which is why this table exists. A
`forbidigo` line names the call as written, so an aliased import such as `stderrors.New` is
reported under its alias. The interface line names the interface's declaring package. An
interface the module declares is never reported, because its package matches
`ignore-package-globs`. When an outside type implements it, an error from that type goes
uncaptured and neither linter sees it.

A field such as a queue name goes where the error is captured, or into the log line where the
error is handled:

```go
// store: the error enters the module here and the queue name is in hand.
func (s *Store) Produce(ctx context.Context, queue string, item Item) error {
	if _, err := s.db.ExecContext(ctx, insertItem, queue, item.ID); err != nil {
		return errors.With("queue", queue).Errorf("insert item: %w", err)
	}
	return nil
}

// service: the module's own error. Return it as it is.
func (s *Service) Produce(ctx context.Context, req ProduceRequest) error {
	return s.store.Produce(ctx, req.Queue, req.Item)
}

// handler: what only the handler knows goes in the log line.
func (h *Handler) produce(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Produce(r.Context(), req); err != nil {
		h.log.ErrorContext(r.Context(), "produce failed", "request.id", requestID(r), "err", err)
	}
}
```

When the capturing function lacks the value, the caller passes it down as a parameter, or the
handler logs it.

To turn this on in a repository that already follows tiger:

1. Upgrade `tiger`.
2. `go get github.com/kapetan-io/errors`.
3. Run `tiger golangci` and make each edit it names, or merge from `tiger golangci --print`.
   `--init` refuses to overwrite an existing file. On a template with no capture settings, the
   audit names `ignore-sigs`, `ignore-sig-regexps`, `ignore-package-globs`, the two bans and
   the `forbidigo` test exclusion.
4. Run `golangci-lint run ./...` and clear the `wrapcheck` and `forbidigo` findings using the
   table above.

## Directives

The [Explainer's section on directives](Tiger%20Explainer.md#directives) lists every verb.
There is deliberately no `//tiger:bounded` and no dismissal directive. Tiger has no
package-level declarations (ADR-0024), and the `hot`, `wire`, and `owner` verbs do not exist
(ADR-0028).

## Running under golangci-lint

The plugin in `plugin/` registers every analyzer as the custom linter `tiger`.
`golangci-lint custom`, run next to a `.custom-gcl.yml`, builds a golangci-lint binary with the
plugin inside. Tiger's own `.custom-gcl.yml` is the example. It names the module
`github.com/kapetan-io/tiger` and the import `github.com/kapetan-io/tiger/plugin`, and its
`path: .` line points at a tiger checkout, so an adopter's copy replaces that line with a
`version:` naming the tiger commit to build. The
project's `.golangci.yml` enables `tiger` under `linters.enable` with
`linters.settings.custom.tiger.type: module`, plus these settings and one habit:

- `issues.uniq-by-line: false` is required. golangci-lint keeps one issue per line by default,
  so a second finding on the same line, such as a `TS-N07` and a `TS-N08` on one signature, is
  dropped silently. Tiger's findings are all actionable, and none may be hidden by another.
- `linters.settings.custom.tiger.settings.config` is optional and names the directory holding
  `tiger.yaml` and `tiger.layers.yaml`. By default the plugin reads them from the working
  directory, which is the module root under golangci-lint. A load error fails the plugin's
  construction with the same one-line message `tiger check` prints.
- Run `golangci-lint cache clean` after rebuilding the plugin. The issue cache key is the sorted
  analyzer names, salted with the golangci-lint version string, the `linters.settings` block
  and `go.mod`. It does not include the plugin binary, so a rebuilt plugin keeps serving the
  previous build's results until the cache is cleared. It does not include `tiger.layers.yaml`
  either, which is why the plugin adds an analyzer named `layerfile_<digest>`, so an edited
  layer file changes the key. `tiger.yaml` has the same gap and nothing closes it yet, so clear
  the cache after editing it.

The plugin differs from `tiger check` where a check needs the whole module at once, and where
golangci-lint's own behavior applies:

- **`//nolint` works.** golangci-lint honors `//nolint:tiger` and its `exclusions` for tiger's
  findings as for any linter's, so CI still gates on `tiger check`, where `//nolint` changes
  nothing.
- **Computed facts never print.** golangci-lint has no `--show-facts` and treats every
  diagnostic as an issue, so facts would bury real findings, and under its default of one
  issue per line they would push findings off their lines. The plugin drops them, as `tiger check`
  does without `--show-facts`.
- **Budgets are CLI-only.** The plugin API has no end-of-run hook to aggregate counts across
  packages and no warning tier, so it reports every counted finding (escape directive, skipped
  test) as an issue. A repository that carries any budgeted debt needs `tiger check` for the
  verdict.
- **TS-A07 and TS-A09 are CLI-only.** Their findings are decided in a finish step the tiger
  driver runs once after every package has been visited (ADR-0010). Under the plugin their
  per-package halves still run and export facts, and those codes are absent.
- **TS-X03's directory checks are CLI-only.** An entry in `tiger.layers.yaml` that matches no
  package directory, and a package with no entry that the run did not load, need the module's
  directories, which the plugin never sees. Its import and missing-entry findings for the
  packages it loads still fire.
- **TS-E09 behaves the same.** It trusts only calls into the package's own module. golangci-lint
  tells the plugin which module each package belongs to and carries facts between packages, so a
  second wrap of an error from another package of the module is reported under the plugin as
  under `tiger check`, and a wrap of an error from a module nested below it is not.
- **TS-T12's sweep of test files is CLI-only.** `tiger check` also reads each checked package's
  `_test.go` files from disk and reports internal test files the analyzer did not. The plugin
  does not.

Findings from a rule that a pattern backs end with ``— see `tiger pattern <name>` ``, or
``— see `tiger pattern --rule <code>` `` when more than one pattern backs the rule, under the
plugin as under `tiger check`. The pattern text lives in the `tiger` binary, so a project that
runs only the plugin still installs `tiger`, built from the same commit as the plugin, for its
agents to run `tiger pattern`. Tiger's CI publishes both binaries together as the
`tiger-and-plugin` artifact.
