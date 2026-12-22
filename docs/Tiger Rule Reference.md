# Tiger Rule Reference

Every rule tiger enforces, one entry each. A finding line names its rule code (`TS-S02`,
`TS-C05`). Look the code up here to learn what the rule wants, why it exists, and the edit
that satisfies it. The finding line itself stays terse on purpose. The reasoning lives here,
and the normative depth lives in [the specification](Tiger%20Specification.md).

If you have never run tiger, start with [the explainer](Tiger%20Explainer.html) instead.
It teaches the concepts this reference assumes.

## How to read a finding

Every finding is one line with two halves.

```
internal/handlers.go:117:2: TS-S02: this for loop has no condition and no select on ctx.Done(), so nothing bounds it — add a cap (for tries := 0; tries < max; tries++) that fails when the cap is hit, or select on ctx.Done() inside it — see `tiger pattern --rule TS-S02`
```

The head (`path:line:col: TS-XXX:`) is a parsing contract. Tools key on it and it never
changes. The body is prose in up to three parts. What the code does, what tiger expected,
and the edit to make. The body never uses tiger jargon and spells directives out literally,
so you can act on it without this reference. This reference adds the why.

## Patterns

Some rules stop short of the whole correct shape, and a real bug lived in the gap. Those rules
name a pattern: runnable code showing the right shape next to the broken one that still passes
`tiger check`, with a checklist of the questions only a reviewer can answer. A finding from
such a rule ends with ``— see `tiger pattern <name>` ``, or ``— see `tiger pattern --rule <code>` `` when
several patterns back the rule. The pattern is embedded in the `tiger` binary, so it matches the release that
flagged the code and needs no network.

```
tiger pattern                      list every pattern
tiger pattern shutdown-loop        the card, the code and the tests
tiger pattern shutdown-loop --checklist
tiger pattern --rule TS-C02        the patterns behind a rule
```

A rule's entry below names its patterns on a `Pattern:` line. Projects on the golangci-lint plugin
get the same pointer in their findings and need the `tiger` binary to read the pattern.

## Blocking and advisory

A rule has one of two severities, and nothing in between.

**Blocking** findings fail the run. `tiger check` exits 1 and the line prints. There is no
warning tier. If tiger prints a finding, the build is red until the code changes or an
analyzer bug gets fixed. A false positive on a blocking rule is a bug in tiger. File it,
and the case lands in the rule's test corpus so it cannot regress.

**Advisory** findings are standing accounting, not lesser warnings. Two things stand on
purpose in real code (an escape directive, a skipped test), and tiger counts them instead
of pretending they are errors. The counts are checked against a per-package budget. Under
budget they print nothing. Over budget the run fails. The next section explains the file
that holds those budgets.

## Budgets and the ratchet

`tiger.budget.yaml` at the module root holds one integer per package per advisory rule.
The number is how many findings of that rule the package may carry. A package with
findings and no row has a budget of zero, so the first run after adoption fails until
`tiger budget --write` records the current counts once.

The tool only lowers numbers. `tiger budget --write` shrinks a row to the current count,
creates a missing row, or deletes a row that reaches zero. It has no operation that raises
one. Raising a budget is a hand edit that shows up in a pull request diff for a reviewer
to rule on. That is the ratchet (rule TS-D06). Debt can only shrink without a human
signing off on growth.

On an overrun, the package's counted findings print as blocking lines under a `TS-D06`
line, and the run fails. Under budget, nothing prints. Check output is a verdict either
way.

Budgets are enforced by the `tiger` CLI only. The golangci-lint plugin has no end-of-run
step to aggregate counts, so it reports every counted finding as an issue. A repo that
carries budgeted debt needs the CLI.

## Directives

A directive is a `//tiger:<verb>` comment. It binds to the code that starts on the line
after its comment group. The vocabulary is closed. An unknown verb is a blocking finding
(TS-L09), so a typo cannot silently disable anything. There are three kinds.

**Escape hatches** loosen a rule at one site, or state a claim tiger cannot check, and
always carry a reason. `batched` exists because some external systems only accept one item
at a time (a fact of the world no rewrite removes). `openenum` claims a type's set of values
is open to growth, which no analyzer can verify. Every escape is counted against its
package's budget on every run, whether it waives anything or not.

**Pins** freeze a fact tiger computed (why a loop ends) into a contract. Absence of a pin
is never a finding. `tiger pin <Name>` writes one; after that, any drift from the pinned fact blocks.

**Intent declarations** state something no analyzer can compute, and analyzers hold the
code to the statement.

| Verb | Kind | Rules it affects |
|---|---|---|
| `//tiger:batched <reason>` | escape | TS-M10 (per-item IO in a loop); counted by TS-L09 |
| `//tiger:openenum <reason>` | escape | TS-S08 (default arm instead of `assert.Unreachable`); counted by TS-L09 |
| `//tiger:variant <expr>` | pin | TS-V01 |
| `//tiger:requires <cond>` | pin | TS-V03 |
| `//tiger:ensures <cond>` | pin | TS-V03 |

## Bounds and control flow

<!-- rule: TS-S01 -->
### TS-S01 — no recursion; cycles in the static call graph are findings

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern capped-worklist` shows the correct shape for what this rule cannot check.

A recursive function's depth depends on its input data, not on anything in the code. Go
lets a single call stack grow up to one gigabyte before it gives up. So a bad input does
not fail fast. It quietly eats memory and crashes far from the real cause.

Tiger builds the call graph from calls whose target is known: direct calls, calls to a
concrete type's method, directly or through a method value, calls to a generic function,
and calls through a function literal.
It does not use class
hierarchy analysis, which treats an interface method call as a call to every type that
implements it. That would report cycles that never run, and a false finding from a blocking
rule is a bug in the analyzer.

A cycle is reported once, at the cycle's first function ordered by file name, then line. A
cycle across files therefore reports at the same file and line on every run, so a
`//nolint` or a `--new-from-rev` baseline on that line keeps matching.

Code that fires it:

```go
type Node struct {
	Children []*Node
}

func chase(n *Node, visit func(*Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, child := range n.Children {
		chase(child, visit)
	}
}
```

```
tree.go:5:6: TS-S01: chase → chase is a cycle of calls (recursion) — replace it with a capped worklist loop that returns an error when it stops at max with nodes left — see `tiger pattern capped-worklist`
```

The compliant rewrite:

```go
const nodesMax = 1 << 20

var errTooManyNodes = errors.New("walk reached nodesMax")

func chaseIterative(root *Node, visit func(*Node)) error {
	if root == nil {
		return nil
	}
	stack := []*Node{root}
	i := 0
	for ; i < len(stack) && i < nodesMax; i++ {
		visit(stack[i])
		stack = append(stack, stack[i].Children...)
	}
	if i == nodesMax && i < len(stack) {
		return errTooManyNodes
	}
	return nil
}
```

The worklist grows the slice it walks, so on a graph with a cycle it never ends.
TS-S02 and TS-V01 both block the uncapped form `for i := 0; i < len(stack); i++`, and
accept the capped one. The report is `i == nodesMax && i < len(stack)`: a graph with
exactly `nodesMax` nodes ends here too, with nothing left to visit, and must pass.

**Known misses:** Four call shapes sit outside the static call graph and are not reported:
recursion through an interface method, called directly or through a method value or method
expression such as `f := v.Visit; f()` or `f := Visitor.Visit; f(v)` (the receiver's dynamic
type decides the callee),
recursion through a method called on a type-parameter value (`func Visit[T Walker](w T) { w.Walk() }`
where `Tree.Walk` calls `Visit` again), recursion through a function value whose target is
chosen behind a branch, and a cycle that spans package boundaries.

<!-- rule: TS-S02 -->
### TS-S02 — every loop has an upper bound

**Severity:** blocking — a finding fails the run.

**Patterns:** `tiger pattern capped-worklist`, `tiger pattern filtered-page`, `tiger pattern stream-page` show the correct shapes for what this rule cannot check.

Every loop should state how many times it can run. A loop with no stated limit assumes
its input is always well-formed. State a bound, and a bad input becomes a fast, loud
failure instead of a silent hang. This rule caught five real bugs in trials on two
codebases, including a remotely triggerable denial of service in a git server (two tags
pointing at each other spun a worker goroutine at full speed forever).

A loop that fires it:

```go
func newton(estimate float64) float64 {
	for !converged(estimate) {
		estimate = refine(estimate)
	}
	return estimate
}
```

```
newton.go:2:2: TS-V01: tiger can't prove this loop ends: nothing in its condition shrinks on every pass — add a cap (for tries := 0; tries < max; tries++ { if done { break } ... }) that fails when the cap is hit, or say what shrinks with //tiger:variant <expr>
newton.go:2:6: TS-S02: tiger can't tell how many times this loop runs: its condition is not a constant, a len, or a counter — add a cap that fails when the cap is hit, or make it an event loop that selects on ctx.Done() — see `tiger pattern --rule TS-S02`
```

The compliant rewrite:

```go
const newtonItersMax = 20

func newton(estimate float64) float64 {
	for i := 0; i < newtonItersMax; i++ {
		if converged(estimate) {
			break
		}
		estimate = refine(estimate)
	}
	assert.Ok(converged(estimate), "no convergence within newtonItersMax")
	return estimate
}
```

A bound is a constant, a `len`, a sound counter, or a variant that TS-V01 verified
(whether tiger found it or a developer pinned it).

A counter is sound only when all of this holds:

- its comparison is a top-level `&&` term of the condition, not inside `||` or behind `!`
- it pairs `<` or `<=` with `++` or `+= <constant>`, or `>` or `>=` with `--` or
  `-= <constant>`, never `!=`
- nothing in the body writes the counter or its limit, whether through a helper, a method,
  a pointer, a closure, or a map insert when the limit is `len(m)`
- the counter arrives at the limit before it wraps around its type's range, so
  `for i := uint8(0); i <= 255; i++` is not sound

A limit may call only `len`, `cap`, `min`, `max`, conversions, and declared functions or
methods such as `tuple.Len()`. A function value could return something larger on every
pass.

A counter cap that stands in for a proof must report when it is hit. A counter is a
safety cap when its limit is not a `len` or `cap` and the loop has another way out: a
second `&&` term or a `break`. A `return` from the body is a result, so it does not count. The loop must then assert, or return an error, when the
counter reaches the limit:

```go
func spinCapped(done func() bool, limit int) {
	for i := 0; i < limit && !done(); i++ {
	}
}
```

```
spin.go:2:14: TS-S02: this counter cap ends the loop without saying so, so a truncated result passes as complete — declare the counter before the loop and return an error or assert when it reaches the limit — see `tiger pattern --rule TS-S02`
```

```go
func spinReported(done func() bool, limit int) error {
	i := 0
	for ; i < limit && !done(); i++ {
	}
	if i == limit {
		return errSpinCapHit
	}
	return nil
}
```

The report is an `if` after the loop that compares the counter with the limit, or reads a
variable the loop assigns, and then asserts, panics, or returns an error. A bare assert or
panic statement after the loop counts too.

A counter cap is a page size, and needs no report, when its limit is not a constant and
every other way out of the loop drains a stream whose type is declared outside the module
(`rows.Next()`, `scanner.Scan()`), where the method is named `Next` or `Scan`. A clock check
or a pattern match does not count. The drain can sit in the loop condition or in the body as an
`if !scanner.Scan() { break }` that does nothing else; any other `break` makes the cap a
safety cap. Reaching a page size means the page is full.

`for ctx.Err() == nil` on a `context.Context` parameter is a forever loop, like a
`select` on `ctx.Done()`. On a context built inside the function, such as
`context.Background()`, it is a finding. Ranging over an iterator is bounded only when it
comes from the standard library.

A loop over a database cursor states its limit in the header, restating the one its query
already declares. The counter is the proof, so the loop needs no annotation and ends after
`opts.Limit` rows even if the database ignores its `LIMIT`:

```go
for count := 0; count < opts.Limit && rows.Next(); count++ {
	names = append(names, rows.Value())
}
```

A cursor loop with no counter fires, with or without `//tiger:batched`:

```go
for rows.Next() {
	names = append(names, rows.Value())
}
```

A loop that filters rows before keeping them needs two limits. Counting every row read
against the page limit returns a short page when the filter skips rows, and counting only
kept rows reads the whole table to fill one page. The page limit counts kept rows, clamped
to a declared `pageMax`. The scan limit counts every row read, a declared `scanMax` tied to
the page limit by `const _ = uint(scanMax - pageMax)`. The scan limit is a safety cap, so
the loop returns an error when it reaches `scanMax`:

```go
const (
	pageMax = 1_000
	scanMax = 10_000
)

const _ = uint(scanMax - pageMax)

var ErrScanLimit = errors.New("list read scanMax rows before the page filled")

type Rows interface {
	Next() bool
	Value() string
	Err() error
}

func list(rows Rows, namespace string, limit int) ([]string, error) {
	if limit <= 0 {
		return nil, nil
	}
	limit = min(limit, pageMax)
	var names []string
	scanned := 0
	for ; scanned < scanMax && rows.Next(); scanned++ {
		name := rows.Value()
		if !strings.HasPrefix(name, namespace+"/") {
			continue
		}
		names = append(names, name)
		if len(names) == limit {
			return names, nil
		}
	}
	if err := rows.Err(); err != nil {
		return names, err
	}
	if scanned == scanMax {
		return names, ErrScanLimit
	}
	return names, nil
}
```

A whole-partition scan with no limit takes one of two shapes. It declares a maximum
partition size, caps the loop at it, and asserts when it is exceeded. Or it pages and checks
`ctx` on every pass so the scan can be cancelled.

**Directives:** none waive this rule. `//tiger:batched <reason>` waives only TS-M10.

**Known misses:** A cursor loop that counts every row read against the page limit passes
even when its filter skips rows, because its only other exit drains the cursor and the
counter reads as a page size. The result is a short page while matches exist. Tiger cannot
see that, and `tiger pattern filtered-page` teaches the two-limit shape.

A limit passed through a function value or an interface method is not
traced. A constant below half the type's maximum, such as `1 << 40`, passes as a limit. A
standard library stream over an endless in-program source counts as an outside stream.
Ranging over a slice while appending to it ends, so it stays a correctness bug for
tests, not a loop rule. A limit read through a declared method (`q.Len()`) is trusted, so a
body that grows `q` through another method, or a declared function that grows a global it
returns, goes unseen. A struct field changed through a global pointer or an interface method
that the loop never passes the struct to goes unseen too. A cap's report is any failing `if`
on a variable the loop assigns, so an unrelated check such as `if err != nil` counts.

<!-- rule: TS-S02-limit -->
### TS-S02 (limit) — every loop limit has an upper bound where it enters the program

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern clamped-limit` shows the correct shape for what this rule cannot check.

A loop that counts to a number is only as bounded as the number. A page size read from
a request, a spin count from a config file, or an object count from a binary header lets
the outside world pick how long the loop runs. Tiger traces each loop limit back to
where it enters the program, through parameters, struct fields, local variables and
function results, across packages. Every value written into it must be a constant, a
length, another bounded limit, or a value clamped against a declared maximum, such as
`min(config.Spins, spinsMax)` or an `if count > objectsMax` that rejects. A function that
returns a clamped value carries the bound to its callers. A clamp caps the upper end only, so
a limit becomes unbounded again when it is negated, when anything but a non-negative constant,
length or unsigned value is subtracted from it, when it is multiplied by or combined with an
exclusive or against a value that may also be negative, when a remainder has a divisor that may be
negative, or when a quotient has both a dividend and a divisor that may be negative. A quotient with
either one known to be non-negative, such as `len(items)/step`, stays bounded. Wrap-around at the
bottom of the type is not modelled. A parameter the function writes carries the written value as
well as the caller's. A constant at least half of the
type's maximum, such as `math.MaxInt`, is a finding too, because no loop reaches it. That
applies to integer types of 32 bits or wider. Standard library packages and `_test.go` files
are not traced, and a running total (`n += len(x)`, `n++`) counts as bounded.

A loop that fires it:

```go
func spin(config Config, done func() bool) error {
	return spinReported(done, config.Spins)
}
```

```
spin.go:2:28: TS-S02: this value reaches a loop limit with no upper bound where it enters — clamp it there, for example min(x, xMax), or reject it with if x > xMax — see `tiger pattern clamped-limit`
```

The compliant rewrite:

```go
const spinsMax = 10_000

func spin(config Config, done func() bool) error {
	return spinReported(done, min(config.Spins, spinsMax))
}
```

A constant no loop reaches gets its own message:

```go
func spin(done func() bool) error {
	return spinReported(done, math.MaxInt)
}
```

```
spin.go:2:28: TS-S02: this value is too large for the loop to ever reach, so it bounds nothing — pass a declared maximum instead — see `tiger pattern clamped-limit`
```

Facts from other packages are read only when those packages are part of the run: a
clamp in another package counts under `tiger check ./...` and is missed under
`tiger check ./one/package`.

**Known misses:** A limit passed through a function value or an interface method is not
followed. A constant below half the type's maximum, such as `1 << 40`, passes. A clamp
that sits in another function and rejects there, rather than in the function that
passes the value, is not seen, so the call is flagged. A clamp caps a value's top only, so
`min(x, max) * 2`, or the sum of two clamped values, wraps to a large positive count when `x`
is near the bottom of its type. Closing that needs a lower bound on every clamped value.

A clamp does not count when a function literal in the function writes the clamped variable
or field chain, because the literal can run again after the clamp. The check does not track
the order literals run in, so compliant code is flagged when a literal writes the limit
before the clamp, makes the clamp itself, or holds both the clamp and the use. A literal
that writes the same field on a different variable does not count against the clamp.

<!-- rule: TS-S03 -->
### TS-S03 — an unbounded event loop selects on a stop case

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern shutdown-loop` shows the correct shape for what this rule cannot check.

Some loops must run forever, like a server's main event loop. Give that loop a way to
stop. Then shutdown works, and a stuck loop is a bug you can reach instead of a core you
have to kill.

A loop that fires it:

```go
func runNoTermination(input <-chan int, output chan<- int) {
	for {
		select {
		case value := <-input:
			output <- value * 2
		}
	}
}
```

```
worker.go:3:3: TS-S03: this event loop's select has no case that stops the loop — add case <-ctx.Done(): return or a case on a channel the package closes — see `tiger pattern shutdown-loop`
```

The compliant rewrite:

```go
func runWithTermination(ctx context.Context, input <-chan int, output chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case value := <-input:
			output <- value * 2
		}
	}
}
```

A stop case is one of two things, and its body must leave the loop with a `return` or a
`break`. A case that fires and falls back into the loop stops nothing. The first is a receive from `ctx.Done()` on a
`context.Context` that does not trace, within the function, to `context.Background()` or
`context.TODO()`. A context made from nothing in the same function is cancelled only by
that function, so waiting on it proves nothing. The second is a receive or send on a
channel the package itself closes or sends on. For a struct field, the close or send must
sit in a method of the field's type that an exported method of that type reaches. A
channel's name and its element type never count. A method named `Done` that returns a
channel nothing fires, and a channel called `shutdown` that nothing closes, both fail.

**Known misses:** A `close` in dead code counts, because the check sees that an exported
method reaches the close and not whether it runs. A channel the package never closes but
a caller does is not recognized, so the loop is flagged. So is a channel closed by a free
function or by a method of another type, since for a field only a method of the owning
type counts. A context built by a helper function that returns `context.Background()` looks
like one the caller can cancel, because the check follows a context to `Background` within
one function. The same is true of a context held in a struct field.

<!-- rule: TS-S23 -->
### TS-S23 — an event loop's only exit is its stop case

**Severity:** advisory — findings are counted per package against `tiger.budget.yaml`
and never fail the run on their own.

**Pattern:** `tiger pattern shutdown-loop` shows the correct shape for what this rule cannot check.

An event loop that has a stop case should leave only through it. A `return` anywhere else
ends the loop without the shutdown handshake, so whatever the stop case does on the way
out, such as closing a `done` channel, never happens, and anyone waiting on `done` waits
forever. This is the shape behind a real bug in the trials, where a request case returned
once shutdown had started and the shutdown case never ran. The stop case here is a case
on a live `ctx.Done()` or a channel the package closes. A case on a channel the package
sends on but does not close counts only when the case ends in a `return`, since that channel may carry
ordinary requests as easily as a shutdown handshake.

A loop that fires it:

```go
func (l *Loop) run() {
	for {
		select {
		case work := <-l.requests:
			work()
			if l.closing {
				return
			}
		case <-l.stop:
			close(l.done)
			return
		}
	}
}
```

```
loop.go:11:5: TS-S23: this return leaves the event loop without its stop case, so cleanup after the stop never runs — make the stop case the loop's only exit, as net/http's Server.Shutdown does — see `tiger pattern shutdown-loop`
```

The compliant rewrite closes a stop channel once and returns only from its case:

```go
func (l *Loop) run() {
	for {
		select {
		case work := <-l.requests:
			work()
		case <-l.stop:
			close(l.done)
			return
		}
	}
}
```

A `return` inside a function literal, and a `break` that leaves an inner `select`,
`switch` or loop, do not leave the event loop and are not counted. A loop whose shutdown
is a request handed through a channel is flagged too, if it returns anywhere but the
handshake case. The fix is the shape above, which closes a stop channel instead.

<!-- rule: TS-S06 -->
### TS-S06 — one logical operator per condition

**Severity:** blocking — a finding fails the run.

A condition that mixes `&&` and `||` forces the reader to work out precedence in their
head. Splitting it into nested if/else makes each case explicit. It also gives you a
place for the else branch you might otherwise forget.

Code that fires it:

```go
func mixedIf(a, b, c bool) bool {
	if a && b || c {
		return true
	}
	return false
}
```

```
check.go:2:5: TS-S06: this condition mixes && and ||, so the reader has to work out precedence — split it into nested if/else with one operator per condition
```

The compliant rewrite:

```go
func mixedIf(a, b, c bool) bool {
	if a && b {
		return true
	}
	if c {
		return true
	}
	return false
}
```

<!-- rule: TS-S07 -->
### TS-S07 — split compound assertions

**Severity:** blocking — a finding fails the run.

One assertion that checks two things with `&&` only tells you the pair failed. It does
not say which half broke. Splitting it into two assertions names the exact check that
failed.

Code that fires it:

```go
func checkPairOk(a, b bool) {
	assert.Ok(a && b, "a and b")
}
```

```
check.go:2:12: TS-S07: this assert.Ok checks two things joined by && — split it into one assert.Ok per check so a failure names which one broke
```

The compliant rewrite:

```go
func checkPairOk(a, b bool) {
	assert.Ok(a, "a")
	assert.Ok(b, "b")
}
```

<!-- rule: TS-S08 -->
### TS-S08 — a switch over a closed set ends in assert.Unreachable

**Severity:** blocking — a finding fails the run.

A type can have a fixed, known set of values. Adding a new value should break every
switch that ignores it, but Go's compiler cannot enforce that, because such constants
are just integers. Ending each switch in a default arm that calls `assert.Unreachable`
turns a missed case into a loud crash. This rule caught three real bugs in trials. Two
were storage backends silently dropping an action with no default case, and one was a
pack writer emitting an invalid type code for an unexpected value.

Code that fires it:

```go
type Status int

const (
	StatusActive Status = iota
	StatusInactive
)

func classify(status Status) string {
	switch status {
	case StatusActive:
		return "active"
	case StatusInactive:
		return "inactive"
	}
	return ""
}
```

```
status.go:9:2: TS-S08: this switch over Status has no default arm — add default: assert.Unreachable("Status: unhandled value") so a new Status constant fails loudly
```

The compliant rewrite:

```go
func classify(status Status) string {
	switch status {
	case StatusActive:
		return "active"
	case StatusInactive:
		return "inactive"
	default:
		assert.Unreachable("unhandled Status")
	}
	return ""
}
```

**Directives:** `//tiger:openenum <reason>` marks a type's set of values as deliberately open to
growth. A switch over that type still needs a default arm, just not one ending in
`assert.Unreachable`. The directive needs a reason and counts against its package's budget
(TS-L09); one without a reason does not parse, so it waives nothing. Tiger recognizes the directive only when the switch is in the same
package as the marked type.

**Known miss:** A switch over an `//tiger:openenum` type in a different package from the
type does not get the waiver.

<!-- rule: TS-S09 -->
### TS-S09 — no goto, no labeled break or continue

**Severity:** blocking — a finding fails the run.

Goto and labeled jumps hide control flow. A reader must trace the label by hand to see
where execution goes next. A labeled break out of a loop usually means the inner loop
wants to be its own function. Extracting it keeps the code reading top to bottom.

Code that fires it:

```go
func firstMatch(rows [][]int, needle int) bool {
	found := false
scan:
	for _, row := range rows {
		for _, cell := range row {
			if cell == needle {
				found = true
				break scan
			}
		}
	}
	return found
}
```

```
search.go:8:5: TS-S09: this labeled break jumps out of an inner loop to an outer one — move the inner loop into its own function and return instead
```

The compliant rewrite:

```go
func firstMatch(rows [][]int, needle int) bool {
	for _, row := range rows {
		if rowContains(row, needle) {
			return true
		}
	}
	return false
}

func rowContains(row []int, needle int) bool {
	for _, cell := range row {
		if cell == needle {
			return true
		}
	}
	return false
}
```

<!-- rule: TS-S18 -->
### TS-S18 — no naked panic outside the assert package

**Severity:** blocking — a finding fails the run.

A bare panic invents its own crash path with its own message format. Tiger wants one way
a program crashes, so every crash reads the same and carries the same context. Route
hard failures through `assert.Ok`, `assert.Fail`, or `assert.Unreachable` instead.

Code that fires it:

```go
func applyEntry(size int) {
	if size < 0 {
		panic("negative size")
	}
}
```

```
entry.go:3:3: TS-S18: panic is called directly here — use assert.Ok (condition), assert.Fail (formatted failure), or assert.Unreachable (impossible arm) instead so every crash goes through one path
```

The compliant rewrite:

```go
func applyEntry(size int) {
	assert.Ok(size >= 0, "entry size is negative")
}
```

<!-- rule: TS-S21 -->
### TS-S21 — every limit constant participates in a relational assertion

**Severity:** blocking — a finding fails the run.

Nobody can check whether a limit number is correct just by reading the code. Whether
8189 is the right number depends on your hardware, not your logic. What tiger can check
is whether you related that limit to another quantity. A limit related to nothing is a
number nobody actually reasoned about.

Code that fires it:

```go
const batchMax = 8189
```

```
limits.go:1:7: TS-S21: batchMax is a limit that no assertion relates to any other quantity — add a compile-time relation such as const _ = uint(bufferSize - batchMax), or if it depends on nothing, const _ = uint(batchMax - 1)
```

The compliant rewrite:

```go
const writeBufferSize = 32768
const headerSizeBytes = 12
const entrySize = 4

const batchMax = 8189

// Stops compiling if batchMax outgrows the buffer that must hold a batch.
const _ = uint((writeBufferSize - headerSizeBytes) - batchMax*entrySize)
```

A limit that depends on no other quantity has nothing honest to relate to, and a second
constant invented for the comparison proves nothing. Guard it against the smallest value
at which the code still works, written as a literal. If a tag chain of fewer than 1 link
means the lookup refuses everything, write `const _ = uint(tagChainMax - 1)`. The guard
stops compiling if the limit drops below that value. Tiger checks that the guard exists,
not that the literal is the true minimum.

An unexported `Max` or `Min` constant that appears only inside a `const _` guard is also a
finding. It bounds nothing the program does, so use it where the limit applies or delete it.

```go
const nestedMin = 2
const _ = uint(tagChainMax - nestedMin)
```

```
tags.go:1:7: TS-S21: nestedMin is a limit that only appears inside a relational assertion, so it bounds nothing — use it where the limit applies, or delete it
```

**Known misses:** A guard that only casts the limit, such as `const _ = uint(queueMax)`,
passes while `queueMax` has a second use, because tiger collects every name inside a
`const _ = uint(...)` expression and does not judge the relation. The guard-only finding
reaches only constants whose names end in `Max` or `Min`. A companion constant with any
other name, such as `const itemFloor = 1` with `const _ = uint(itemMax - itemFloor)`, passes,
because tiger cannot tell an invented companion from a real input such as `writeBufferSize`
in the example above, which is also mentioned only in the guard. A companion with a `Max` or
`Min` name passes when something else mentions it, even a constant nothing reads. An
exported limit used only in its guard passes, because another package may use it and tiger
sees one package at a time.

Tiger matches names, not objects, so a local variable, struct field or method with a
limit's name counts as a use of the limit. A blank `var _ = x`, `const _ = x` or `_ = x`
does not count.

## Concurrency

<!-- rule: TS-C02 -->
### TS-C02 — every goroutine starts through a group that waits for it

**Severity:** blocking — a finding fails the run.

**Patterns:** `tiger pattern goroutine-owner`, `tiger pattern shutdown-loop` show the correct shapes for what this rule cannot check.

A goroutine nobody owns is a leak that keeps running after its caller moves on. Nobody
notices until a server's memory climbs for no clear reason. A goroutine starts through
`errgroup.Group.Go` or `sync.WaitGroup.Go`, and the group's `Wait` must be reached on the
success path. Starting through a group and never waiting on it is the same leak with a
different spelling. This rule caught a real bug in the trials. A daemon's WaitGroup went
unwaited, so Shutdown could return before its HTTP goroutines exited.

A bare `go` statement is always a finding, and there is no list of functions allowed to
use one. For a group held in a local variable, `Wait` must be reached in the same
function. A function literal is a function: a start inside a literal is waited when the
`Wait` follows it in that literal or in a function around it, whoever calls the literal.
A start inside a literal that runs after that outer `Wait` or alongside it is not
caught: a deferred or `t.Cleanup` literal, unless it runs in a parallel subtest as
described below, or a goroutine of another group. A literal saved in a local and
called after the `Wait` is caught when every use of the local is a call that runs it in
place, as described for `t.Fatal` paths below. It is not caught when the local is also handed to another call or copied
to another local, when the local is declared before the literal is assigned to it, or
when the start is a `TryGo`. A `t.Skip` between the start and the `Wait`
skips the `Wait`, and is not caught either. A skipped test passes, so its path is a
success path, but the check reads `t.Skip` as a call that returns and goes on to the
`Wait`. For a group held in a struct field, it must be reached in an exported method of
the owning type, or in a method such a method calls. The `Wait` must follow the start
on every success path. A start that a loop reaches again on a later pass needs a `Wait`
after that pass's start. A `Wait` on an earlier pass does not cover it, and a deferred
`Wait` does.

A start that runs in a `t.Run` or `f.Fuzz` body after the body calls `t.Parallel` runs
only after the body of the test that called `t.Run` returns. The check reads such a
start as paused only when the code shows it by its shape alone:
- Every literal from the start out to the test function is written in place as the body
  argument of a `t.Run` or `f.Fuzz` call. The call is made on the `t` parameter of the
  function or literal written directly around it, named as that parameter, and that
  parameter is never assigned and never has its address taken.
- The body calls `t.Parallel` on its own `t` before the start, as a statement of the
  body itself, not inside a branch, loop or literal, with no statement before it that
  may return. A call of a literal written in place, or of a same-package function
  handed that `t`, counts when that function calls `t.Parallel` the same way.
- The group is a local variable of the function, and every use of it is a method call
  on it, such as `wg.Go(...)` or `wg.Wait()`.
- Every literal that may call the group's `Wait`, directly or through a local holding
  such a literal, is called where it is written, is a `t.Run` or `f.Fuzz` body, holds
  the start, or is held by a local whose every use is a call.

Anything else reads the start as if the body ran before `t.Run` returned, so a `Wait`
after `t.Run` counts, as it did before parallel subtests were checked. When the start
is paused, the waiting ends at the nearest `t.Run` body around the parallel body that
does not itself call `t.Parallel` in the way above, so a `Wait` after that `t.Run`
counts, since its `t.Run` returns only once its parallel subtests finish.

A `Wait` inside the literal whose `t` started the parallel subtest, after that
`t.Run`, never counts, however that literal is run, since the parallel subtest resumes
only after the literal returns. A `Wait` anywhere else not described above, such as
right after the parallel subtest's own `t.Run` or in a `defer`, does not count. A `Wait`
in the `t.Cleanup` of the test that called `t.Run`, with no other `Wait`, is an expected
false positive: it runs after the parallel subtests finish, but a `Wait` in `t.Cleanup`
never counts (ENG-1071).

These are not caught:
- a start in any literal that is not a `t.Run` or `f.Fuzz` body written in place, such
  as a literal called in place, saved in a local, deferred or handed to a helper;
- a parallel body or group saved in a local and run or called through it;
- a `t.Run` called on an alias such as `tt := t`, on a struct embedding `t`, or on a
  `t` from outside the literal written directly around the call, such as the test's
  `t` inside a group subtest;
- a parallel body, or a body that a helper runs inside a parallel subtest, handed to a
  function, and a group handed to a function that is itself parallel;
- a literal holding the parallel subtest that is called and also handed to a call,
  assigned twice, stored in a slice or struct, returned, sent on a channel or reached
  through `&`;
- a group whose address is taken or that is handed to any call, including a
  `t.Cleanup(wg.Wait)` in a sibling subtest, which runs before the parallel subtest
  resumes;
- a subtest run through a slice element, or a `t.Parallel` called through a slice
  element, a field, a type assertion or a method value;
- a `t.Parallel` inside a branch, loop or switch, or after a statement that may return,
  including one on a branch that returns after it;
- a start written before `t.Parallel` that a later pass of a loop reaches after an
  earlier pass called it;
- a `t.Parallel` in a literal held by a local and called before the start;
- a group in a struct field, which an exported method that waits on it satisfies
  wherever it is called, a group declared at package level, and a group wrapped in a
  type with its own `Wait`;
- a local holding the parallel subtest that is called in a `defer`, or called from two
  functions;
- a saved body that calls `t.Parallel` and that an `f.Fuzz` target calls.

A `Wait` may sit in a literal that a call after the start runs before it returns. It
counts when the literal waits on every one of its own success paths. Such a call is a
literal called where it is written, a call to a local variable that holds that literal
at the call, or `t.Run` or `b.Run` with a body that does not call `t.Parallel`. A local
variable holds the literal at the call when no `&` or range clause reaches it and either
it is assigned only that literal, or it is declared and assigned in one function body
and the last assignment on the path to the call is that literal. Every assignment must
sit in that body itself or in a literal it defers where it is written, which runs as the
body returns, after every call in it. For such a variable assigned more than once, a
call inside a literal called where it is written, or inside a `t.Run` or `b.Run` body
that does not call `t.Parallel`, counts as made where that literal runs, and a call
inside any other literal, such as a deferred one, a goroutine, a parallel subtest or one
handed to `once.Do`, does not. Each path is followed on its own, including into a
literal called where it is written and such a `t.Run` or `b.Run` body, so a loop that
calls the waiting literal on its first pass and replaces it afterwards waits on every
path, whether the call sits in the loop or in a literal called inside it, while a
replacement that reaches the call on a path that has not waited yet does not. A literal
held in a variable runs with the variables it captured when it was assigned, which a
later pass or a `goto` may have declared again since, so inside it only the followed
variables declared before that variable keep the literal the path holds, and a call
through any other counts only when the waiting literal reaches it on every path. Each
path is followed only for the first four such variables, in source order,
that have a literal that may wait, with a called literal's own variables coming before
the ones it uses from the functions around it, and only while the function is small
enough to walk every path with them. For the others, the call counts only when the
waiting literal reaches it on every path, so the same loop is reported as a known gap
when four such variables come before it, or when the function is too large. A variable
assigned more than 62 times never counts. A body that calls `t.Parallel` also counts when it is
started on the `t` of a subtest whose body counts as running before its `t.Run` returns,
from inside that subtest's body, and through no variable declared outside it. The testing package runs
it after that body returns, and the `t.Run` that started the subtest waits for it. A
parallel subtest only runs after the body of the subtest above it has returned, so one
it starts on that outer `t` does not count; one it starts on its own `t` does. A `t`
kept in a variable declared outside the body may be an earlier run's, whose `t.Run` has
already returned, so it does not count either. A body calls
`t.Parallel` when it calls it on its own `t`, on a copy of that `t`, through a struct
literal that embeds it, or through a function or method of the same package that it
hands `t` to. A call through a helper in another package, a method value, an interface,
a struct field or a called literal's parameter is not seen, so that body counts as
running before `t.Run` returns. A body `t.Run` skips under `-run` or `-skip` does not run
at all, and its `Wait` still counts.

A literal that returns an error before its `Wait` hands that error to the caller, which may
go on without waiting. So the call counts only on the caller's paths where that error is
nil. The check sees the error when the caller assigns it, with `:=`, `=` or `var`, to a
local variable that can hold an error, or a slice of them, either as the call itself or
inside a larger expression such as `append(errs, run())`, or copies that variable into
another local, any number of times. A larger expression binds whatever it returns, so in
`v, err := parse(run())` the check follows `parse`'s error, not the literal's. It
reads a comparison of either variable, or of the call itself, with `nil`. The branch where
the error is nil counts as waited, also through `&&`, `||` and `!` in the condition. The
other branch must wait or end the path: it returns a non-nil error, or calls `t.Fatal`.
After that comparison, a return of `errors.New(...)` or `fmt.Errorf(...)` counts as a
non-nil error, and so does a return whose error result uses the literal's error or an
`error` variable assigned from it, or a bare return of a named error result that holds it.
A use inside a function literal or a comparison, such as `flag(err != nil)`, does not
count. Any other return of a call counts as
success, as it does elsewhere, so a branch that only logs the error and goes on to
`return save()` needs a `Wait`, and so does one that returns `nil`. Reassigning the bound
variable before the comparison drops the error, unless the new value uses it, and so does
a `defer` of the call. A caller whose error result holds the call or its bound variable, as in `return run()` or `return errors.With("job", id).Wrap(run())`, or binds it to
its named error result and returns, hands the error up and counts as waited. A caller that
drops the error gets no `Wait` from the call. A `TryGo` needs a `Wait` on only some path,
so the call counts for it whatever the caller does with the error.

A caller that checks the error any other way, such as `require.NoError(t, err)` or
`switch err`, is reported even when that check fails the test. This is a known false
positive (ENG-994). A `panic` on the error branch, or on any path before the `Wait`, is
reported the same way (ENG-993). A check that fails only on some errors, such as
`errors.Is(err, context.Canceled)`, lets every other error through, so it is reported as a
leak. So is `err != nil && !errors.Is(err, io.EOF)`, because the literal may return
`io.EOF` before its `Wait`. An error stored at an index, in a struct field or only as a
bool such as `ok := run() == nil`, or assigned to the named result inside a deferred
literal, is not followed, so the call gives no `Wait` (ENG-1004). Some ways of dropping the
error are not seen and go unreported (ENG-1002): a returned call that holds the call or
the error but returns `nil`, such as `return swallow(err)`, a call such as `parse(run())`
whose own error replaces the literal's, an error cleared through a pointer, and an error
cleared inside a closure.

A `Wait` does not count after a `return`, on one branch only, in a literal saved and never
called, in a literal passed to another function, in a parallel subtest started on any other
`t` (no `t.Run` the function holding the start calls waits for it), in a `t.Cleanup`
literal, or inside the goroutine it waits for.

A path that returns a non-nil error is not a success path, so a `Shutdown` that returns
its flush error before it waits is accepted. A return of an error variable or field,
such as `return err` or `return s.err`, counts as a non-nil error unless it is a named
result only ever set to nil, and a return of a call, such as `return flush()`, counts
as success. A path that ends in `t.Fatal`, `t.Fatalf` or
`t.FailNow` is not a success path either, since it fails the test. The goroutine can
outlive that failed test, and this is not caught. `t.Fatal` stops the test but runs its
deferred calls, so a deferred `Wait` still waits on such a path, and a start in a
deferred or `t.Cleanup` literal runs after a `t.Fatal` outside that literal, which then
excuses nothing. A `t.Fatal` after the start inside the same literal, a `t.Run` body
included, ends that literal's path and excuses the start the same way. A call to a helper that
fails the test, such as `requireReady(t)`, is a call that returns, so the path goes on
past it, and a helper that only fails the test never counts as waiting on a group. A
`t.Run` or `b.Run` body that holds the `Wait` is read like that helper. A subtest that
fails returns from `t.Run` to a parent that goes on, so the body waits only when every
path through it waits, `t.Fatal` paths included. A subtest that calls `t.Fatal` on its
parent test instead is different: `t.Run` then stops the parent as well, and each `t.Run`
up the chain stops its caller until it reaches the test that failed, or panics the test
binary when a parallel subtest is in the chain, so that path ends there and needs no
`Wait`. This holds for a local `*testing.T` or `testing.TB` variable or parameter declared
before the first `t.Run` body below the body holding the start, never assigned after its
declaration and never used by address, called in that `t.Run` body, in a literal it calls
or in a nested `t.Run` body. It does not hold for a test reached through a field or a
struct that embeds it, for a call in a goroutine or a `t.Cleanup` literal, where the
parent goes on, or for a call made under `b.Run`, which returns to its caller whatever its
body failed. The same holds when a `t.Run` body, for a group declared outside it,
reaches the start through a literal it calls where it is written or through a local, as
described below, or through a nested `t.Run` body. Every literal from the function or
`t.Run` body declaring the group down to the start must then be called where it is
written or through a local in the same way, or be a `t.Run` body. Such a `t.Run` body is
written as the `t.Run` argument, or held by a local declared in the body that makes the
`t.Run` call, holding only that literal and used only as the body of `t.Run` calls, none
of them inside a `defer` or `go` statement. The test failed must be declared before the
first such `t.Run` body below the group's declaration. A `t.Fatal` on
the subtest itself there ends only the subtest, and so does a parent's `b.Fatal` under
`b.Run`, so the path goes on and needs a `Wait`, unless the start is written directly in
a literal and the `t.Fatal` follows it inside that literal, which ends that literal's path
as described above. A start inside a `defer` or `go` statement never counts this way. A literal called where it is written,
`defer func() { ... }()` included, or through a local variable that holds it at the call,
runs on the goroutine of the function that calls it, so a `t.Fatal` in it ends that
path, and that path needs no `Wait`. This holds only for a start written in place, not
inside a literal, `defer` or `go` statement of its own, in the body that makes the call
or in a body that reaches the call through literals it calls this way. It does not hold
when a `t.Run` or `b.Run` body makes the call for a start outside that body. A start
inside a literal also counts as written in place when the body holding that literal
calls it where it is written, or through a local declared in that body that holds only
that literal and is used only in such calls, none of them inside a `defer` or `go`
statement or a literal that does not itself count this way. This holds at any depth of
such literals in the function being checked, and in a `t.Run` or `b.Run` body that
declares the group. In any other literal, such as a deferred, `t.Cleanup`, goroutine or
callback literal, or a `t.Run` body for a group its parent holds, only a start written
directly in that literal counts as written in place. The start then runs at those calls, not where the literal is written, so a `Wait`
before them does not count, in the body or inside a literal that makes one of them. A
`TryGo` needs a `Wait` on some path, and a path through `t.Fatal` still goes on to it.

A function that loops forever or returns only a non-nil error has no success path to
check, so it is judged by the paths it has. If it returns at all, it counts as a `Wait`
on a group when one of its returns is reached only after code that may wait on that
group, on every path to that return. Its other returns are failure paths, as in a
function that has a success path, so a `Close` that returns `errClosed` from a guard and
waits before its last return counts. A deferred `Wait` covers the returns after its
`defer`. Only the returns are judged, so a loop that waits before it returns its stop
error counts, even when a pass through the loop never waits. If it never returns, it
counts when some path may reach such code outside a `defer`, since a deferred call never
runs, though its arguments run at the `defer`. Code may wait on the group when it calls
`Wait` on the group, directly or through a local bound once to the group's `Wait` method,
calls a function of the same package that may wait on the group the same way, runs a
literal that does one of these (as listed above, or through `sync.Once.Do`), or hands the
group to a function of the same package that may wait on it the same way, or to any call
the check cannot follow: a function of another package, a func value, an interface method
or a variadic parameter. Handing the group to a builtin such as `append` or `panic`, or
to a type conversion, does not count. A `Wait` inside a goroutine, in a literal or method
value saved and never called, or in a literal or method value handed to a call that runs
it later, such as `time.AfterFunc`, does not count. So a `Close` that waits in `once.Do`
and returns `s.err` counts, while one that waits in `once.Do` and returns `nil` has a
success path and is judged as above, where `once.Do` is not followed. Such a function
that does none of these satisfies nothing, whether it is called after the start or
exported as a method of the owning type or a function of the package. Such a function
that returns, and reaches every one of its returns without waiting on some path, such as
one whose `Wait` sits on one branch before its only return, does not count, and neither
does one that never returns and whose only `Wait` is deferred. One with a return reached
only after waiting still counts, wherever its other returns sit and whether or not they
wait, since that is the shape of the guarded `Close` above. So `if wait { s.wg.Wait();
return errA }; return errB` counts, as does an error returned before a deferred `Wait`
(ENG-1003). So does one that never returns and waits on one branch, case or pass of its
loop only, or whose `Wait` sits in a `once.Do` that already ran, that hands the group to
a call the check cannot follow that never waits, or that calls a same-package function or
runs a literal whose `Wait` sits on one branch only or in a `defer` before a loop that
never ends. So does one with a path that ends in `panic` or `select {}`, which is read as
a success path, so a `defer` covers it though the function never returns (ENG-998). A
function that has a success path counts too when it calls a literal that defers its
`Wait` and never returns, or returns the error of a literal whose `Wait` sits on one
branch only, as in `return func() error { if wait { s.wg.Wait() }; return errClosed }()`
(ENG-1007). Those gaps are not caught. In a method the start relies on and in a function
with no success exit, a call to a local variable assigned more than once is followed path
by path, as described above for a `Wait` after a start inside a literal. So a loop
that calls the waiting literal on its first pass and replaces it afterwards counts,
whether it calls it directly or from a literal called inside the loop, and so
does `if fast { wait = func() { s.wg.Wait() } } else { s.wg.Wait() }; wait(); return
errClosed`. A call reached on some path by a replacement that does not wait, before any
`Wait`, does not count. Beyond the limits listed there (the first four such variables, a
function too large to walk), for a variable declared inside a called literal, and in a
function that never returns, the call counts only when every literal that may reach it
waits, so the same loop is reported when it never ends.

A call is treated as returning unless it is to the builtin `panic`. A start followed by a
call to a function that loops forever still needs its `Wait`, though the same loop written
in place needs none, and a `Wait` after a call to `os.Exit`, `log.Fatal` or such a
function counts though it never runs. That gap is not caught.

A `Wait` that only runs in the branch where the caller's context expired does not count.
That branch is a `Shutdown` giving up early, and the early return is exempt from the
check. The exemption needs a `Wait` on the group somewhere in the same function, that
branch included, and covers only a branch the path reaches after the start. A branch
the path passes before the start, a branch the start itself sits in, and a function
that never calls `Wait` exempt nothing.
A `Wait` after the start inside the branch that holds the start counts as usual, also
when it sits in a literal called there. Any `Wait` on the group in the function
satisfies the exemption, even one the path never reaches or reaches only before the
start, and that gap is not caught. A group handed in as a parameter is the caller's to
wait on, and this check does not follow it.

Code that fires it:

```go
func Launch() {
	go run()
}
```

```
worker.go:4:2: TS-C02: this go statement starts a goroutine nobody owns — start it with wg.Go or errgroup.Go and Wait for the group — see `tiger pattern --rule TS-C02`
```

Starting through a group nothing waits on fires too:

```go
func (d *Daemon) Start() {
	d.wg.Go(d.serve)
}
```

```
daemon.go:8:2: TS-C02: this Go call starts a goroutine, but no Wait on the group is reached on the success path — Wait before returning, or from an exported method like Shutdown — see `tiger pattern --rule TS-C02`
```

The compliant rewrite:

```go
func (d *Daemon) Start() {
	d.wg.Go(d.serve)
}

func (d *Daemon) Shutdown() {
	close(d.stop)
	d.wg.Wait()
}
```

The shutdown shape to copy is the one `net/http`'s `Server.Shutdown` uses. Set a flag, close
a stop channel once, let the loop's only exit be its stop case, have the loop close `done`,
start it with `wg.Go`, and have every waiter select on `done`.

<!-- rule: TS-C03 -->
### TS-C03 — a package that starts goroutines checks for leaks in its tests

**Severity:** blocking — a finding fails the run.

A leak is easy to see at run time and hard to see by reading, so the test suite should
look for it, and tiger checks that the look is there. A package whose non-test files start
a goroutine, with `go`, `wg.Go` or `errgroup.Go`, needs a `TestMain` that calls into
`go.uber.org/goleak` that calls `goleak.VerifyTestMain`, in the package's own tests or its
`_test` package. Naming a goleak option does not count. The check is
once per package, at the first goroutine start. `goleak` alone misses a goroutine that
exits just after `Shutdown` returns, so TS-C02 and TS-S03 stay.

Code that fires it, in a package with no `TestMain` that calls `goleak`:

```go
func (p *Pool) Start() {
	p.wg.Go(p.work)
}
```

```
pool.go:9:2: TS-C03: this package starts goroutines but its tests have no goleak check — add a TestMain that calls goleak.VerifyTestMain(m)
```

The compliant rewrite adds the harness:

```go
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
```

<!-- rule: TS-C05 -->
### TS-C05 — every blocking receive or send has a stop case

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern shutdown-loop` shows the correct shape for what this rule cannot check.

A blocking wait with no way out forces shutdown to hang until something kills the
process, losing data mid-write. This rule caught a real bug in the trials. A queue's
Produce, Complete, and Retry waits could never be cancelled, while the doc comment
claimed cancellation that only the Lease method actually implemented.

A stop case is the same thing TS-S03 accepts. It is a receive from `ctx.Done()` on a
context that does not trace to `context.Background()` or `context.TODO()` in the same
function, or a receive or send on a channel the package closes or sends on. A channel's
name and its `struct{}` element type do not count. A bare receive outside a select is
exempt when it is itself the wait, from a live `ctx.Done()` or a channel the package
closes. A bare send is never exempt.

Code that fires it:

```go
func awaitBlocking(values chan int) {
	select {
	case <-values:
	}
}
```

```
queue.go:4:2: TS-C05: this select blocks with no case that ends the wait on shutdown — add case <-ctx.Done(): return ctx.Err() or a case on a channel the package closes — see `tiger pattern shutdown-loop`
```

The compliant rewrite:

```go
func awaitWithShutdown(ctx context.Context, values chan int) (int, error) {
	select {
	case v := <-values:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
```

<!-- rule: TS-C09 -->
### TS-C09 — no spawning work in direct reaction to an external event

**Severity:** blocking — a finding fails the run.

Spawning one goroutine per incoming item, with a `go` statement or a `sync.WaitGroup.Go`,
`errgroup.Group.Go` or `TryGo` call inside a loop, lets outside events set the code's pace,
not the code itself. A burst of requests becomes a burst of goroutines, with no limit on how
many run at once. Putting items in a bounded queue and having a fixed number of workers drain
it gives you batching and back pressure. The queue's size and the number of workers become
the places that decide how fast work happens.

*(Amended 2026-12-19: a loop that counts to a ceiling is accepted, and the count is judged
where it enters the program.)*

Code that fires it, a loop over items:

```go
func Notify(entries []string) {
	for _, entry := range entries {
		go notifyOne(entry)
	}
}
```

```
dispatcher.go:5:3: TS-C09: this loop starts a goroutine per item, so a burst of items becomes a burst of goroutines — put the items on a bounded queue and start a fixed number of workers that drain it, such as for range workersMax
```

A loop with no count, such as `for {}` or `for ready() {}`, fires at the start too:

```go
func Serve(accept func() Conn) {
	var wg sync.WaitGroup
	for {
		conn := accept()
		wg.Go(func() { handle(conn) })
	}
}
```

```
server.go:5:3: TS-C09: this loop starts a goroutine every time around and nothing limits how many times it runs — start a fixed number of workers before the loop, such as for range workersMax, and have the loop hand them work on a bounded queue
```

The compliant rewrite with one worker:

```go
const queueCapacity = 64

func Notify(entries []string) {
	queue := make([]string, 0, queueCapacity)
	queue = append(queue, entries...)
	drain(queue)
}

func drain(queue []string) {
	for _, entry := range queue {
		notifyOne(entry)
	}
}
```

The compliant rewrite with a fixed number of workers, for code whose job is to run several
at once:

```go
const workersMax = 16

func Notify(entries []string) {
	var wg sync.WaitGroup
	for worker := range workersMax {
		wg.Go(func() {
			for i := worker; i < len(entries); i += workersMax {
				notifyOne(entries[i])
			}
		})
	}
	wg.Wait()
}
```

A loop that starts goroutines is accepted when it counts to a number with a ceiling: a
constant, or a value clamped against a constant maximum, by `min(n, workersMax)` or by an
`if n > workersMax` that returns, breaks or panics. The count is followed the way TS-S02
follows a loop limit, through parameters, struct fields and function results, and judged
where it enters the program. A clamp in a caller, in another package or at a struct field's
write counts, so `Start(min(cfg.Workers, workersMax))` passes when `Start(n int)` holds
`for range n { wg.Go(work) }`. A count without a ceiling is reported where it enters, under
`TS-C09-ceiling` below.

A loop is read as counted when it is a range over an integer (`for range n`) or a `for`
loop whose condition compares a counter with a limit, whose post statement steps the counter
by a constant, and whose body neither writes the counter nor lets it escape. Its count is the
limit when the counter counts up, as in `for i := 0; i < n; i++` or `for j := i + 1; j < n; j++`,
and the start in its own init when it counts down to a constant, as in
`for i := n; i > 0; i--`. A loop that counts down to a variable has no count. A package variable in the
condition is not read as a limit, because the loop could see it change; copy it to a local
first. Any other loop is a loop with no count and fires at the start.

Every loop around the start needs a count, so a capped loop inside a loop over items still
fires at the start. An outer counted loop is still judged for its ceiling, so
`for range configured { for _, item := range items { wg.Go(...) } }` prints two TS-C09
findings, and fixing the count does not clear the per-item one. A loop outside a function
declaration, such as one in a package-level function literal, always fires at the start,
even when it counts to a constant, because the count is traced only in function
declarations; move the loop into a named function.

An accepted loop is still held to the other goroutine rules: a `go` statement in it is
TS-C02's goroutine nobody owns, a group with no `Wait` is TS-C02 too, and the package needs
the leak check TS-C03 asks for.

A group with `SetLimit` in a loop over items is still reported, because the limit caps how
many goroutines run at once but not how many the loop starts. The rule does not read
`SetLimit`; use a counted loop of workers instead.

Known gaps: a `Go` method saved in a variable (`start := wg.Go`) and called in the loop is
not seen, because the rule reads the call, not where the method value came from. A loop that
calls a helper which starts the goroutine is not seen either.

**Not checked in tests:** `_test.go` files are skipped for this rule. A concurrency test
starts one goroutine per request on purpose, and a single-worker queue would defeat it.
The same loop in a non-test file still fires. A goroutine started outside a loop in a test
is still TS-C02.

<!-- rule: TS-C09-ceiling -->
### TS-C09 (ceiling) — a goroutine loop's count has a ceiling where the count enters the program

**Severity:** blocking — a finding fails the run.

The count of a loop that starts goroutines must have a ceiling: a constant, or a value
clamped against a constant maximum. The finding lands on the expression where the count
enters the program, which is the line to change: the loop header for a package variable or a
call, the argument for a parameter, the written value for a struct field.

*(Added 2026-12-19.)*

Code that fires it, a count with no upper limit:

```go
func Start(n int) {
	var wg sync.WaitGroup
	for range n {
		wg.Go(work)
	}
	wg.Wait()
}

func Run(cfg Config) {
	Start(cfg.Workers)
}
```

```
pool.go:10:8: TS-C09: this value sets how many goroutines a loop starts and has no upper limit where it enters — clamp it against a declared maximum, for example min(n, workersMax) with const workersMax = 16, or reject it with if n > workersMax
```

A count that is a length fires as well, wherever it sits: in the loop header, in a variable,
in an argument, in a helper's result, as a slice's range key, or as the maximum of a clamp.
A length grows with the items, so it is never a ceiling, though it bounds a plain loop for
TS-S02:

```go
func Fetch(requests []Request) {
	Start(len(requests))
}
```

```
fetch.go:2:8: TS-C09: this length sets how many goroutines a loop starts, so a burst of items becomes a burst of goroutines — start a fixed number of workers, such as for range workersMax, and have them drain the items from a bounded queue
```

The compliant rewrite clamps the count where it enters:

```go
const workersMax = 16

func Run(cfg Config) {
	Start(min(cfg.Workers, workersMax))
}
```

A call the trace cannot see into, such as `runtime.NumCPU()`, a function literal's
parameter, and a count grown by `n++`, a compound assignment such as `n += x` or `n *= 2`, or
a write that reads itself such as `n = n + x` have no ceiling either; clamp each the same
way. A struct field counts as written wherever a keyed or positional literal, an assignment,
`++` or a compound assignment writes it. A loop that reads a field of a struct from another
package is judged at the read, unless that package's own goroutine loops already ask for a
ceiling on the field, because its writes there were checked before this package was.

Lowering a count never raises it, so `n = min(n, len(jobs))` and
`if n > len(jobs) { n = len(jobs) }` both keep the ceiling `n` already had from its caller.
The `if` form counts only when the assignment is the first statement in the `if` body and
the compared value calls no function, so the condition still describes the value assigned.

A loop whose condition joins two limits with `&&` stops at the smaller. When one limit is a
constant or is clamped in the loop's own function, the loop has a ceiling. When both limits
are parameters, callers must give a ceiling to the one with fewer parameters behind it, the
first on a tie, and a ceiling on the other limit alone still fires.

A constant at least half its type's maximum is reported only by TS-S02, as too large, and
TS-C09 adds no finding. A value that fails both this rule and TS-S02 is reported once, with
the TS-C09 message.

Known gaps: a count that is a parameter of a function nothing calls is never judged, and a
count passed through a function value or an interface method is not followed, as for TS-S02.
A loop that counts up is judged by its limit alone, and one that counts down to a constant
by its start alone, so a very negative constant at the other end, such as
`for i := -1 << 40; i < workersMax; i++`, is not caught. A field that grows by reading the
same field of another value, as in `next.size = prev.size + 1`, is not seen as growth. A
field written through a pointer, a multi-value assignment, a range clause or a function
such as `fmt.Sscan` is not judged, as for TS-S02.
A goroutine loop in a generated file is not checked, and neither are the counts its callers
pass it, because tiger drops findings inside generated files. A loop whose count is a
parameter can produce one finding per caller. A `//nolint` or golangci exclusion at the
goroutine start does not cover these, because they sit where the count enters, often in a
caller.

<!-- rule: TS-C12 -->
### TS-C12 — channel types are declared in one file per package

**Severity:** blocking — a finding fails the run.

When every channel type used across goroutines lives in one file, a reviewer sees the
whole communication map. Capacity constants end up next to each other too, so a
mismatched pair stands out immediately. One channel sized for ten items next to another
sized for a hundred is a mismatch worth catching. Scattering the types across files
hides it until it causes a slowdown or a deadlock.

Code that fires it (`channels.go` already exists in the package and holds the package's
channel types):

```go
// worker.go
package worker

// Jobs carries units of work between the dispatcher and worker goroutines.
type Jobs chan Job
```

```
worker.go:4:6: TS-C12: this channel type is declared outside channels.go, the file that holds this package's channel types — move the declaration to channels.go
```

The compliant rewrite (moved into `channels.go`):

```go
// channels.go
package worker

// Jobs carries units of work between the dispatcher and worker goroutines.
type Jobs chan Job
```

Every named type that holds a channel counts, whether or not its values cross goroutines.
Whether a channel crosses goroutines depends on how its values are used, possibly from other
packages, which one package's code cannot show. Counting every one is stricter than the rule's
title, but it is exact, and it never misses a package with more than one channel type.

**Known miss:** A channel type spelled out only in a function signature or a `var`
declaration, never given its own named type, is not counted, so it can sit anywhere.


## Errors

<!-- rule: TS-E02 -->
### TS-E02 — an error discarded with _ is a finding, whatever comment sits next to it

**Severity:** blocking — a finding fails the run.

An error thrown away with an underscore is a failure nobody sees. A comment beside it
cannot make the discard safe, and tiger cannot tell a reason from `// x`, so no comment
clears the finding. This rule caught a latent bug in the trials. A hash function discarded
a validation error, set to return corrupted zero-value IDs the day a second hash format
shipped.

Code that fires it:

```go
func closeQuiet(f *os.File) {
	_ = f.Close() // best-effort cleanup; callers already check write errors
}
```

```
cleanup.go:6:2: TS-E02: this error is discarded with _, so a failure here goes unnoticed — tiger expected the error handled, and a comment does not change that — return it, check it, or log it where the caller can see it
```

The compliant rewrite:

```go
func closeQuiet(f *os.File) error {
	return f.Close()
}
```

**Cleanup is exempt:** a discarded error inside a `defer` statement's call, or inside a
function literal passed to `t.Cleanup`, is not a finding. Closing something on the way out
has no better answer than dropping the error. Cleanup that is not deferred, like
`_ = resp.Body.Close()`, still fires.

<!-- rule: TS-E06 -->
### TS-E06 — minimize return arity

**Severity:** blocking — a finding fails the run.

Every value a function returns is one more thing the caller has to check and branch on.
Those branches spread to every caller up the chain. Keeping return values to at most
two, with the second an error or a bool, keeps that spread manageable. A three-value
return like `(T, bool, error)` forces the caller to juggle two different kinds of
failure at once.

Code that fires it:

```go
func Divide(a, b int) (int, bool, error) {
	if b == 0 {
		return 0, false, errors.New("divide by zero")
	}
	return a / b, true, nil
}
```

```
math.go:5:23: TS-E06: this function returns 3 results — return at most two: nothing, T, (T, bool), or (T, error); never (T, bool, error)
```

The compliant rewrite:

```go
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}
```

<!-- rule: TS-E09 -->
### TS-E09 — an error from this module goes back as it is

**Severity:** blocking — a finding fails the run.

An error is captured once, where it enters the module, and the capture records that code
location. A caller that wraps the error again adds a prefix and nothing else, and after
three callers the message is a chain of prefixes with the cause at the far end. Return the
error untouched. When the caller knows a value worth logging, add it as a field, which
changes no text.

Code that fires it:

```go
func Produce(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.Errorf("produce: %w", err)
	}
	return nil
}
```

```
produce.go:14:23: TS-E09: this adds text to the error from store.Read, which our own module already captured — tiger expected it returned as it is — return err, or add only a field with errors.With("key", v).Wrap(err)
```

The compliant rewrite:

```go
func Produce(queue string) error {
	if _, err := store.Read(queue); err != nil {
		return errors.With("queue", queue).Wrap(err)
	}
	return nil
}
```

**What counts as a second wrap:** `fmt.Errorf` or the capture package's `Errorf` taking the
error as an argument, with or without `errors.With` in front, and a bare `errors.Wrap(err)`,
which adds nothing the first capture did not record. `errors.With(...).Wrap(err)`,
`errors.WithAttr(...).Wrap(err)` and `errors.Join` are not findings.

**What tiger must prove first:** every place the error can come from is a call tiger
resolves to a function of the same module or a method of one of its concrete types, or an
error made in the same function with `fmt.Errorf`, the standard `errors.New`, or the
capture package's `New`, `Error`, `Errorf` or `Wrap`, also after `errors.With`. The finding
names one of those calls. A wrap that takes several errors is reported only when every one
is proven. An argument whose type is another interface or a type that implements `error`,
such as an `any` or a `*os.PathError`, keeps the wrap silent, and so does an argument list
built apart from the call and changed before it. An error inside a struct, slice or map
argument, or passed to `errors.With`, is not an error the wrap takes. A module nested below this one counts as outside it.
Where tiger cannot prove it, it says nothing. That covers an error from a parameter, a
struct field, a package variable, a channel receive, a function value held in a struct
field or a parameter, a method of an interface however it is called, a value of the
module's own error type, and an error that comes from the module on one path and from
outside it on another. A second wrap in a `_test.go` file or a generated file is not
reported.

**More second wraps it misses:** an error held in a variable whose address is passed to a
call, a wrap inside a function literal of an error the enclosing function holds, an error
from a function literal called where it is written, a local function variable with more
than one definition, and a new error built from the old one's text, as in
`fmt.Errorf("checking: %s", err.Error())`. A wrap that takes several arguments is missed
when any of them could hold an error tiger cannot prove, so
`fmt.Errorf("checking %v: %w", extra, err)` with `extra` of type `any` is silent even when
`err` came from the module.

**Where it reports code that may be right:**

- A function of the module that only runs its caller's function and returns that error,
  such as a retry helper, counts as a call into the module. A wrap of its result is
  reported even when it is the only capture of an outside error. Capture the error inside
  the function passed in.
- A function of the module with no body, bound with `go:linkname` or written in assembly,
  counts the same way.
- Format verbs are not read, so `fmt.Errorf("unexpected type %T", err)` is reported
  though the new error holds none of the old one.
- For an error made in the same function with `errors.New` or `fmt.Errorf`, the finding
  still says "which our own module already captured". Read it as "which our own module
  made".

## Layout and directives

<!-- rule: TS-L05 -->
### TS-L05 — struct order is fields, nested types, constructor, methods

**Severity:** advisory — findings are counted against the package's row in tiger.budget.yaml: silent under budget; on overrun they print as blocking lines under a TS-D06 line. See [Budgets and the ratchet](#budgets-and-the-ratchet).

A reader moves through a file top to bottom. Fields should come before the constructor,
and the constructor before methods. A method sitting above its type makes a reader meet
behavior before they know what data it acts on. Keeping the order fixed makes every
struct's layout predictable.

Code that fires it:

```go
func (s *Server) Ping() string {
	return "pong " + s.Addr
}

type Server struct {
	Addr string
}
```

```
server.go:1:1: TS-L05: method Ping is declared before its type Server — move Server's type declaration above its methods so a reader meets the fields first
```

The compliant rewrite:

```go
type Server struct {
	Addr string
}

func (s *Server) Ping() string {
	return "pong " + s.Addr
}
```

**Known miss:** The analyzer compares declarations within one file. A method for a type
declared in a different file stays silent, even when the split is accidental.

<!-- rule: TS-L09 -->
### TS-L09 — every directive parses and every escape carries a reason

**Severity:** blocking — a finding fails the run.

A `//tiger:` comment is a promise to the checker (a pin, an intent declaration, or an
escape). If one does not parse (a made-up verb, a missing reason, garbled arguments),
whatever it was meant to do would silently not happen. So a malformed directive is
itself a blocking finding, and an escape without a reason never enters the code.

Code that fires it:

```go
func notifyAll(hooks []string) {
	//tiger:batched
	for range hooks {
		notifyOne()
	}
}
```

```
directive.go:2:2: TS-L09: //tiger:batched has no reason after it — write the outside-world constraint that forces this shape, for example //tiger:batched provider offers no bulk endpoint
```

The compliant rewrite:

```go
func notifyAll(hooks []string) {
	//tiger:batched provider offers no bulk endpoint; contract caps us at 10 rps
	for range hooks {
		notifyOne()
	}
}
```

**Directives:** This rule validates every directive in the file. A well-formed escape is
not blocking on its own; the entry below counts it instead.

**Banning `//nolint`:** tiger never honors `//nolint`, and does not ban it by default. A
team that wants every `//nolint` gone turns the ban on in `tiger.yaml`:

```yaml
version: 1
nolint:
  forbid: true
  reason: agents must fix findings, not silence them
```

With the entry on, `tiger check` reports every `//nolint` in a checked package as a blocking
TS-L09 finding at the file's `package` line, where a `//nolint` on the original line cannot
cover it. A `//nolint` in a generated file is not reported:

```
store.go:2:1: TS-L09: line 14 has a //nolint, and this repository's tiger.yaml forbids them (nolint.forbid) — fix the finding it silences instead
```

The ban holds under `tiger check` only. Under the golangci-lint plugin, a file-wide
`//nolint:tiger` above the `package` clause or an `exclusions` rule in `.golangci.yml` drops
the finding, so CI relies on `tiger check`.

<!-- rule: TS-L09-escape -->
### TS-L09 (escape accounting) — every escape directive is counted

**Severity:** advisory — findings are counted against the package's row in tiger.budget.yaml: silent under budget; on overrun they print as blocking lines under a TS-D06 line. See [Budgets and the ratchet](#budgets-and-the-ratchet).

An escape like `//tiger:batched <reason>` waives one rule at one spot, and sometimes
that is the right call. `//tiger:openenum <reason>` is counted the same way, because tiger
cannot check that an enum really is open. But every escape loosens a rule, so tiger counts each one
instead of letting it vanish once approved. The count sits in the package's budget,
where a team can see exactly how many escapes it carries and a raise needs review.

Code that fires it:

```go
func notifyAll(hooks []string) {
	//tiger:batched provider offers no bulk endpoint; contract caps us at 10 rps
	for range hooks {
		notifyOne()
	}
}
```

```
directive.go:2:2: TS-L09: //tiger:batched "provider offers no bulk endpoint; contract caps us at 10 rps" waives a rule here; tiger cannot check the claim, so this notice stands on every run — remove the directive when the constraint no longer holds
```

The compliant rewrite:

```go
func notifyAll(hooks []string) {
	for range hooks {
		notifyOne()
	}
}
```

**Directives:** TS-L09 checks that the directive parses and carries a reason. This half
counts every escape that passes that check, for as long as it stays in the code.

<!-- rule: TS-L10 -->
### TS-L10 — no defer inside a loop

**Severity:** blocking — a finding fails the run.

A `defer` schedules cleanup for when the whole function returns, not the current loop
iteration. Put one inside a loop, and every iteration queues its own cleanup instead of
releasing right away. On a long loop that is a pile of unreleased resources, all freed
at once at the end.

Code that fires it:

```go
func closeAll(names []string) error {
	for i := 0; i < len(names); i++ {
		r, err := openResource()
		if err != nil {
			return err
		}
		defer r.Close()
	}
	return nil
}
```

```
resource.go:7:3: TS-L10: this defer sits inside a loop, so its cleanup waits until the whole function returns, once per iteration — move the loop body into its own function so the defer runs at the end of each call
```

The compliant rewrite:

```go
func closeOne(name string) error {
	r, err := openResource()
	if err != nil {
		return err
	}
	defer r.Close()
	return nil
}

func closeAll(names []string) error {
	for _, name := range names {
		if err := closeOne(name); err != nil {
			return err
		}
	}
	return nil
}
```

<!-- rule: TS-L10-distance -->
### TS-L10 (defer placement) — a defer stays next to its acquisition

**Severity:** advisory — findings are counted against the package's row in tiger.budget.yaml: silent under budget; on overrun they print as blocking lines under a TS-D06 line. See [Budgets and the ratchet](#budgets-and-the-ratchet).

When a `defer` sits right after the call that acquired the resource, a reader sees both
together. Move the defer away, behind an unrelated line or inside an `if`, and that link
gets harder to see. The code still works, but a leak becomes easier to miss.

Code that fires it:

```go
func report(name string) error {
	r, err := openResource()
	if err != nil {
		return err
	}
	println("opened", name)
	defer r.Close()
	return nil
}
```

```
resource.go:7:2: TS-L10: this defer is not right after the call that acquired what it releases — move it to the line after the acquisition (or after its if err != nil check) so acquire and release read together
```

The compliant rewrite:

```go
func report(name string) error {
	r, err := openResource()
	if err != nil {
		return err
	}
	defer r.Close()
	println("opened", name)
	return nil
}
```

**Known miss:** The analyzer recognizes a defer whose call is a selector on a plain
identifier, like `r.Close()` or `tx.Rollback()`. A deferred closure or a deferred call
to a package-level function never resolves to an acquisition, so those shapes stay
silent.


<!-- rule: TS-L14 -->
### TS-L14 — no prose comments below the package line of a production file

**Severity:** blocking — a finding fails the run.

A comment in production code drifts from the code, and nothing catches it, yet readers and
agents trust it. The ban leaves the code, its tests and tiger's directives to carry meaning.
Below the `package` line of a production file, a comment must be one of these directives or
it is a finding:

| Survives | Example |
| -- | -- |
| Go directives | `//go:generate x`, `//go:embed f`, `//line a.go:10`, `/*line a.go:10*/`, `//export F`, `//extern f` |
| Tiger directives | `//tiger:batched reason` |
| `//nolint`, spelled exactly | `//nolint`, `//nolint:errcheck // reason` |

Anything above the `package` line survives (package docs, license headers, build tags). So do
the comments in `_test.go` files and in generated files (`// Code generated ... DO NOT EDIT.`).
Every other comment is prose: `//easyjson:json`, `//why:x`, `//lint:ignore SA1000 x`,
`// nolint`, `/* x */`, a bare `//`, and a trailing comment on the `package` line.

A comment group of any length is one finding, at its first prose line.

Code that fires it, in `store.go`:

```go
package store

// Open returns the store at path.
func Open(path string) {}
```

```
store.go:3:1: TS-L14: this comment is below the package line of a production file — tiger expects the code, its tests and //tiger: directives to carry meaning here, not prose — move what it says into a test, or delete it
```

The compliant rewrite moves what the comment said into a test, or deletes it:

```go
package store

func Open(path string) {}
```

`tiger check` writes no fix, because `tiger pin` is the only command that writes source
(ADR-0008).

**Exempt directories:** a team with too many comments to clear on day one lists whole
directories in `tiger.yaml`, each with a reason. An entry covers its directory's subtree, and
`.` covers the whole module:

```yaml
version: 1
comments:
  allow:
    - value: internal/legacy
      reason: imported from v1; reasons move into tests under PLAT-212
```

Loading the file fails, and `tiger check` exits 2 with a one-line error, for an entry with no
reason, an entry with `packages:`, a directory that does not exist or sits inside a nested
module, and a value written with `...`, `..`, an absolute path or a trailing slash. Passing
`-comments.allow` on the command line also exits 2. The setting is an exception to ADR-0022,
because an entry can clear a finding; review of the `tiger.yaml` diff is the guard.

**Known miss:** prose after a `//nolint` survives with it, since the reason belongs to the
directive. A team that wants none turns on `nolint.forbid`. Prose in a file that uses cgo is
not checked, because the Go toolchain hands tiger the cgo-generated file, which carries the
generated-file marker.


<!-- rule: TS-L15 -->
### TS-L15 — a package comment is one paragraph

**Severity:** blocking — a finding fails the run.

With prose banned below the `package` line (TS-L14), the package comment is the one comment
left, and it fills with how the package works. That prose drifts like any other comment. The
package comment says why the package exists, in one paragraph.

The package comment is the comment group directly above the `package` clause, read the way
`go doc` reads it. A blank comment line, a `# Heading`, a list or an indented code block starts
a second block, and a second block is a finding, reported at the comment's first line.

`go doc` joins the package comments of every file in a package, so a package comment in two
files is a finding at each, with its own message: keep the package comment in one file and
delete it from the others. A comment above `package` that holds only directives, such as
`//go:generate x`, prints nothing in `go doc` and does not count.

Code that fires it, in `queue.go`:

```go
// Package queue holds work until a worker leases it.
//
// The hash picks a partition, and the rank formula orders leases.
package queue

type Queue struct{}
```

```
queue.go:1:1: TS-L15: this package comment runs past one paragraph — tiger expects it to say only why the package exists — keep the first paragraph and move the rest into a test or a doc, or delete it
```

The compliant rewrite keeps the first paragraph:

```go
// Package queue holds work until a worker leases it.
package queue

type Queue struct{}
```

Test files, generated files and directories under `comments.allow` are exempt, as for TS-L14.
`tiger check` writes no fix (ADR-0008).

**Known miss:** a comment separated from the `package` clause by a blank line is not the package
comment, so it may run to any length. That is how a licence header stays legal. A file that uses
cgo is not checked, for the reason TS-L14 gives, and neither its package comment nor a generated
file's counts toward the package's total, though `go doc` prints both.


<!-- rule: TS-L16 -->
### TS-L16 — no production file holds only comments

**Severity:** blocking — a finding fails the run.

A file with no declarations exists only to carry prose, usually a `doc.go` with a long package
comment. A file holding only the `package` clause and comments is a finding, reported at the
`package` line, whatever the file is named. A licence header is a comment, so a file with a
licence header, a package comment and the `package` clause fires too.

Code that fires it, in `doc.go`:

```go
// Package queue holds work until a worker leases it.
package queue
```

```
doc.go:2:1: TS-L16: this file holds only comments and the package clause — tiger expects every production file to carry code — move any package comment above the package clause of a file with code, then delete this file
```

The compliant rewrite moves the package comment into a file with code, any file the author
picks, and deletes `doc.go`:

```go
// Package queue holds work until a worker leases it.
package queue

type Queue struct{}
```

A file with an import and nothing else has a declaration, so it passes. A file holding only
the `package` clause, with no comment at all, carries no prose and passes. Go directives
(`//go:build` with its old `// +build` form, `//go:generate` and the others TS-L14 lists),
tiger directives and `//nolint` lines are not prose either, so a file holding only directives and the `package` clause passes.
A licence header or package comment beside the directives still fires. In a
package that uses cgo, the Go toolchain also hands tiger an import stub from its build cache,
holding only the `package` clause and `//go:cgo_import_dynamic` lines; tiger skips it, along
with any other file whose name does not end in `.go`. Test files, generated
files and directories under `comments.allow` are exempt, as for TS-L14. `tiger check` writes no
fix (ADR-0008).

**Known miss:** tiger reads only the files that build on the platform it runs on, so a
comment-only file behind a build constraint, such as `//go:build windows` above a package
comment, fires on Windows and passes everywhere else.

## Memory and IO

<!-- rule: TS-M05 -->
### TS-M05 — Put is preceded by zeroing the value

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern pool-reuse` shows the correct shape for what this rule cannot check.

Putting a value back into a `sync.Pool` without clearing it first leaves leftover data
for the next caller. Go zeroes memory it allocates fresh, but a pooled value is reused,
not freshly allocated, so that protection does not apply. Clearing the value right
before every `Put` closes the gap, and the owner who knew what was sensitive does the
clearing, not some later caller.

Only `*b = T{}` counts as the clearing, and so does a literal that spells out zero values,
such as `*b = T{N: 0}`. A call to a `Reset` method does not, because
nothing makes a `Reset` clear anything and an empty one passes any check that trusts the
name. A value put by value, such as an `int`, cannot be cleared in place and fires too.

Code that fires it:

```go
func record(entry byte) {
	buf, ok := bufferPool.Get().(*Buffer)
	if !ok {
		return
	}
	buf.data = append(buf.data, entry)
	bufferPool.Put(buf)
}
```

```
pool.go:7:2: TS-M05: this Put is not preceded by *b = T{} on every path to it — zero the value before every Put, because a Reset method can be empty and pooled data would leak to the next user — see `tiger pattern pool-reuse`
```

The compliant rewrite:

```go
func record(entry byte) {
	buf, ok := bufferPool.Get().(*Buffer)
	if !ok {
		return
	}
	buf.data = append(buf.data, entry)
	*buf = Buffer{}
	bufferPool.Put(buf)
}
```

**Known miss:** The analyzer looks inside one function. A reset done by the caller
before handing the value to a Put-only helper is invisible, and a Put reached through an
alias of the same value is invisible too.

<!-- rule: TS-M10 -->
### TS-M10 — no IO inside a loop body

**Severity:** blocking — a finding fails the run.

Calling a network, disk, or database once per loop iteration is slow. Each call pays its
own round trip instead of sharing one. This is the classic "N+1 queries" mistake, where
one query becomes one per item. Move the call above the loop or batch it, so the round
trip happens once. When the outside system genuinely offers no bulk operation, that is
what the escape below is for.

Code that fires it:

```go
func readAll(paths []string) error {
	for i := 0; i < len(paths); i++ {
		_, err := os.ReadFile(paths[i])
		if err != nil {
			return err
		}
	}
	return nil
}
```

```
fetch.go:3:13: TS-M10: this call does IO (network, disk, or database) and runs once per loop iteration — move it above the loop, or if each item genuinely needs its own IO, mark the loop //tiger:batched <reason>
```

The declared escape, when each item genuinely needs its own IO:

```go
func readAll(paths []string) error {
	//tiger:batched files arrive as an external drop directory; there is no bulk read
	for i := 0; i < len(paths); i++ {
		_, err := os.ReadFile(paths[i])
		if err != nil {
			return err
		}
	}
	return nil
}
```

**Directives:** `//tiger:batched <reason>` waives per-item IO in a loop when the outside
system has no bulk endpoint to call instead. The directive is still counted against the
package's budget as a TS-L09 escape. It does not waive TS-S02, so a batched loop over a
cursor still states its limit in the header:

```go
//tiger:batched provider offers no bulk endpoint
for count := 0; count < opts.Limit && rows.Next(); count++ {
	fetch(rows.Value())
}
```

A loop that filters rows takes the page limit and scan limit form shown under TS-S02.

**What counts as IO:** a call is IO when tiger's list of standard library IO calls names it.
The list covers every exported function and method in `os`, `net`, `net/http` and
`database/sql`, plus a short list of raw system calls in `syscall` (`Read`, `Write`, `Open`,
`Stat`, `Rename`, `Socket`, `Connect` and similar). It names
`os.ReadFile`, `net.Dial`, `net.LookupHost`, `(*http.Client).Do`, `(*sql.DB).Query`,
`(*sql.Rows).Close`, `(*os.File).Read` and `net.Conn.Write`, among others. A call the list
marks as doing no IO is silent in a loop, such as `net.SplitHostPort`, `net.ParseIP`,
`os.Getenv`, `os.Getpid`, `sql.Named`, `rows.Scan` inside a `rows.Next()` loop,
`http.Header.Set` and `net.Conn.SetDeadline`. A finding therefore names a call that reaches
a disk, a network peer, a database or a process table; it is not a guess from the package
name.

The `ioinloop.packages` entries in `tiger.yaml` widen detection by whole package. Every call
into a listed package counts as IO, except a method on a map, slice or basic-typed value,
so a repo that calls a database client such as `github.com/jackc/pgx/v5` names it there to
get its per-item calls reported. Naming a standard library package there adds to the list for
that package. A call into it counts as IO when the list marks it IO or when it is not one of those
container methods.

**Known misses:** a call the list does not mark as IO is silent, even when it may do IO.
Interface methods other than `net.Conn.Write` are silent, such as `net.Conn.Read`,
`http.ResponseWriter.Write` and `http.RoundTripper.RoundTrip`, because an in-memory value
(`net.Pipe`, `httptest.ResponseRecorder`) can implement them. Calls whose cost depends on
the database driver are silent too, such as `sql.Open`, `(*sql.Rows).Next` and
`(*sql.Row).Scan`, and so are `sql.DB.Conn` and `sql.Conn.Close`, which reuse and release
pooled connections. Calls that skip the lookup for some arguments are silent, such as
`net.ResolveTCPAddr` on `":8080"` or an IP literal and `net.LookupPort` on a port number,
and so is every `syscall` call outside the short list. IO hidden behind a
same-package helper is invisible. The analyzer checks direct calls, not a call graph, so a loop
calling a local helper that itself calls `os.ReadFile` is missed.


## Naming

<!-- rule: TS-N07 -->
### TS-N07 — no adjacent same-type parameters, at most four parameters

**Severity:** blocking — a finding fails the run.

Go has no named arguments, so a call like `Copy(a, b, 3, 10)` gives no protection.
Nothing stops a caller from swapping two same-typed values by mistake. The compiler
cannot catch it, because both fit the type. Grouping same-typed parameters into a named
options struct forces every value to be named at the call site.

Code that fires it:

```go
func connect(retries, timeout int) {
	_, _ = retries, timeout
}
```

```
copy.go:1:29: TS-N07: adjacent parameters share type int, so a caller can swap them and nothing complains — use an options struct, or give each a distinct named type
```

The compliant rewrite:

```go
type connectOptions struct {
	Retries int
	Timeout int
}

func connect(options connectOptions) {
	_ = options
}
```

**Leading `t` and `ctx` are free:** a leading `*testing.T`, `*testing.B` or `testing.TB`
does not count toward the four-parameter limit, and neither does a `context.Context` that
comes first or right after it. A `t` or `ctx` anywhere else still counts. The
adjacent-same-type check counts every parameter.

**Known miss:** Only parameters directly next to each other are flagged. Two same-typed
parameters separated by a different type stay silent. Function literals are exempt too,
because their signatures are usually fixed by the API consuming them (`sort.Slice`'s
comparator is the classic case).

<!-- rule: TS-N08 -->
### TS-N08 — no bool parameters; use a named type

**Severity:** blocking — a finding fails the run.

A plain `true` or `false` at a call site like `Save(true)` tells the reader nothing
about what it controls. They have to jump to the function signature to find out. A named
type with named constants reads clearly right where it is called, with no lookup needed.

Code that fires it:

```go
func save(immediate bool) {
	_ = immediate
}
```

```
save.go:1:11: TS-N08: this parameter is a plain bool, so a call like Save(true) says nothing at the call site — define a named bool type (type SyncMode bool) with named constants, so the call reads Save(SyncImmediate)
```

The compliant rewrite:

```go
type SyncMode bool

const (
	SyncImmediate SyncMode = true
	SyncDeferred  SyncMode = false
)

func save(mode SyncMode) {
	_ = mode
}
```

**Known miss:** Function literals are exempt, for the same reason as TS-N07. Their
signatures are often dictated by the API that consumes them, so a finding there would be
unfixable at the literal itself.


## Tests

<!-- rule: TS-T02 -->
### TS-T02 — map iteration order never reaches an output

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern sorted-map-output` shows the correct shape for what this rule cannot check.

Go deliberately randomizes the order it visits map entries in, on every single run. If a
loop appends, builds a string, or sends those entries somewhere, that randomness leaks
into the output. The fix is to collect and sort the keys first, then range over the
sorted slice.

Code that fires it:

```go
func Names(m map[string]int) []string {
	var result []string
	for k := range m {
		result = append(result, k)
	}
	return result
}
```

```
names.go:5:2: TS-T02: this loop appends to a slice while ranging over a map, and Go visits map entries in a different order every run, so the slice's order varies — range over slices.Sorted(maps.Keys(m)) instead — see `tiger pattern sorted-map-output`
```

The compliant rewrite:

```go
func Names(m map[string]int) []string {
	var result []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		result = append(result, k)
	}
	return result
}
```

The sorted rewrite is not the only shape that passes. A map loop that appends into a local
slice passes when the slice's first use after the loop is `sort.Strings`, `sort.Ints`, or
`slices.Sort` on string or integer elements, since equal strings or integers cannot be told
apart:

```go
ids := make([]string, 0, len(m))
for id := range m {
	ids = append(ids, id)
}
sort.Strings(ids)
```

Floats do not pass, because -0 and +0 compare equal and print differently. A comparator sort
(`slices.SortFunc`, `slices.SortStableFunc`, `slices.SortedFunc`) passes only when its comparisons
together cover every field of the element, using `cmp.Compare`, `strings.Compare`, or
`bytes.Compare` on a whole array. Pointer, interface, bool, float, and `time.Time` fields never
count as covered. A key type's `Compare` method that passes the same check counts, as in
`slices.SortedFunc(maps.Keys(m), K.Compare)`. Any other comparator sort fires, and its message
names `slices.Sorted(maps.Keys(m))` followed by `slices.SortStableFunc`.

A result of `maps.Keys`, `maps.Values`, or `maps.All` fires unless it goes to `slices.Sorted`, a
full-coverage `SortedFunc` or `SortedStableFunc`, `maps.Collect`, `maps.Insert`, or a range checked like a map range, so
`slices.Collect(maps.Keys(m))` is a finding. Parentheses around the call change nothing, and neither
does a label on the loop. A map write gated by a counter, such as copying the first three entries
visited, fires too.

A collect-then-sort passes only for a slice that is a function local and that nothing else can read
before the sort. A package-level slice fires. So does a slice whose address is taken (`p := &keys`),
that a function literal captures, or that is sliced, because a read through any of those before the
sort prints the keys in map order.

A collect can also fill a preallocated local slice by position (`keys[i] = k` directly followed by
`i++`, with `i` used nowhere else in the loop), and `slices.Collect` or `slices.AppendSeq` of a map iterator can fill one.
Both pass when the slice's first use afterward is a sort that fixes its order. `sort.Slice` and
`sort.SliceStable` count as such a sort only for a comparator that compares the slice's own
elements, `s[i] < s[j]`, on strings or integers.

A loop that can stop early (`break`, `return`) fires when it also writes a map, adds to a counter or
deletes. Which entries it handled before stopping depends on visit order. It fires too when a
boolean is set to a constant on one entry and the loop stops on another without setting it. A loop
whose every exit sets the same constants, such as a search for one value, passes.

A loop that writes or deletes an entry of the map it ranges over, other than the current one,
fires, because Go may or may not visit entries added or removed during the range. A jump
(`break`, `continue`, `goto`) between a collect and its sort also fires, since it can skip the sort for
the rest of an enclosing loop.

An alias made later in an enclosing loop counts as made before the sort, because the next pass
reads it before the next sort. A slice declared inside that loop starts fresh each pass and is
exempt. A bare `return` before the sort fires when the slice is a named result, since it hands the
slice back unsorted.

A slice also counts as aliased when it is copied (`t := s`), passed or returned before the sort, or
started from anything but `make`, a literal, `nil` or `slices.Collect`.

A finding means the loop's shape is outside the allowlist, not that the output varies.

**Known false findings:** Some loops fire although their output does not depend on order, because
the proof needs a fact about the data or about who else holds the slice. A `sort.Slice` that
compares one field of a struct that is unique only because it came from a map key. Writes at an
index that is distinct by the caller's invariant (`out[v] = k`). A slice held in a struct field or
behind a pointer. A package-level slice sorted right after the loop. A delete of the current entry through a field of the value (`delete(m, e.Key)`). A collect whose sort happens in
a helper. A labeled `continue` that targets the map loop, a `break` inside a nested `switch` or
`for`, and a position counter that steps with `i += 1` or `i--`. Rewriting the loop to range over
`slices.Sorted(maps.Keys(m))` clears each.

**Known misses:** Five shapes pass although they depend on order. Last writer wins
(`inverse[v] = k` when two keys share a value). A map write whose value calls a function
(`labels[k] = fmt.Sprint(v)`). `golang.org/x/exp/maps.Keys`. `reflect.Value.MapKeys`. A range over
a type parameter constrained to a map. TS-T11, which runs the tests twice and compares the output,
can catch these on the paths the tests exercise, though two runs sometimes visit entries in the same
order.

<!-- rule: TS-T10 -->
### TS-T10 — table-driven tests have named cases

**Severity:** blocking — a finding fails the run.

A table-driven test with no name field fails as a bare index number. When a test breaks
at 2am, that index tells the reader nothing about what was being tested. Adding a name
field means the failure output names the case directly, right where the reader is
already standing.

Code that fires it:

```go
func TestSum(t *testing.T) {
	cases := []struct {
		input int
		want  int
	}{
		{input: 1, want: 1},
	}
	for _, test := range cases {
		if test.input != test.want {
			t.Fatalf("got %d, want %d", test.input, test.want)
		}
	}
}
```

```
sum_test.go:6:11: TS-T10: this table-driven test's case struct has no name field, so a failing case can't say which one it was — add a name string (or Name string) field
```

The compliant rewrite:

```go
func TestSum(t *testing.T) {
	cases := []struct {
		name  string
		input int
		want  int
	}{
		{name: "one", input: 1, want: 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if test.input != test.want {
				t.Fatalf("got %d, want %d", test.input, test.want)
			}
		})
	}
}
```

**Known miss:** A named struct type used as the case type, `[]sumCase` instead of an
inline `[]struct{...}`, is not checked even with no name field.

<!-- rule: TS-T12 -->
### TS-T12 — tests live in the external _test package

**Severity:** blocking — a finding fails the run.

A test file that declares the package under test (`package foo`) can read every
unexported function and field in it. Tests written that way pin internals instead of what
a caller sees, so they break on every refactor and prove nothing a caller would notice.
`package foo_test` can only use the exported API. Every `_test.go` file must declare it.

There is no exception for `export_test.go`. A file that re-exports internals for tests to
reach hands the external package the same internals. A directory with `package main`
needs no exception either, since `main_test` can import and test it.

Code that fires it, in `sum_test.go`:

```go
package sum

import "testing"

func TestAdd(t *testing.T) {
	_ = t
}
```

```
sum_test.go:1:9: TS-T12: this test file declares package sum, which gives it every unexported name — declare package sum_test and test through the exported API
```

The compliant rewrite:

```go
package sum_test

import "testing"

func TestAdd(t *testing.T) {
	_ = t
}
```

Files under `testdata/` are not checked, because the Go tool never loads them as packages.

A package whose own name ends in `_test` counts as the package under test when a non-test
file declares the same name. Its test files need a further `_test` suffix.

**Coverage:** `tiger check` also reads the package clause of every Go file in each package
directory the run analyzed, ignoring build constraints. A test file behind `//go:build integration`
or `windows`, or one that starts with `// Code generated ... DO NOT EDIT.`, is reported
the same as any other, except a file marked `//go:build ignore`, which no platform builds.
Under golangci-lint the rule sees only the files the build loads.

**Known miss:** A directory whose only Go files are build-constrained test files is never
loaded by the run, so its test files are not checked.


## Termination and contracts

<!-- rule: TS-V01 -->
### TS-V01 — every unbounded loop has a verified variant

**Severity:** blocking — a finding fails the run.

A loop needs proof it actually ends, not just a condition that looks like it shrinks. A
variant is a value that shrinks every pass and has a floor it cannot cross, the standard
argument that a loop terminates. Tiger finds this proof automatically for most loops.
Where it cannot, you write the shrinking expression yourself, and tiger checks that it
holds.

A loop that fires it:

```go
func drainConditional(pending []int, extra func() bool) int {
	drained := 0
	for len(pending) > 0 {
		if extra() {
			pending = pending[1:]
		}
		drained++
	}
	return drained
}
```

```
drain.go:5:2: TS-V01: tiger can't prove this loop ends: nothing in its condition shrinks on every pass — add a cap (for tries := 0; tries < max; tries++ { if done { break } ... }) that fails when the cap is hit, or say what shrinks with //tiger:variant <expr>
```

The compliant rewrite:

```go
func drain(pending []int) int {
	drained := 0
	for len(pending) > 0 {
		pending = pending[1:]
		drained++
	}
	return drained
}
```

Tiger finds a shrinking expression for these shapes:

- a fixed step, such as `i--`, `i += 2`, or `s = s[1:]`
- division by a constant greater than 1, or a shift by a constant of at least 1, under a
  strict `> 0` condition, as in `for size > 0 { size >>= 7 }`
- slicing by the length of a part tiger can show is not empty, as in
  `data = data[len(chunk):]` where `chunk` is `data` or `data[:max]` with `max` a
  constant above 0, and `chunk` is not reassigned before the slice
- a struct field in the condition, such as `len(q.Items) > 0`, when no call in the body
  receives `q` or a pointer to it
- a condition joined with `&&` where one part shrinks, as in
  `for x > 0 && y > 0 { x--; y-- }`; a negated condition does not count

A proof is sound. Variables are matched by identity, not by name, so a shadowing copy does
not count. Growth through a pointer or a closure made before the loop defeats a proof,
and so does a counter that wraps around at the end of its type (`i <= math.MaxInt`). A
`continue`, a labeled `continue`, or a `goto` that can skip the shrink defeats it too.
TS-S02 accepts a loop whose variant this rule verified.

Known miss: a `goto` back above a counted loop restarts it with the counter reset, and
neither TS-S02 nor TS-V01 fires. TS-S09 blocks every `goto`, so this matters only where
TS-S09 is waived.

A `//tiger:variant` pin that tiger cannot verify is a finding even when the loop plausibly
ends. The pin states that tiger checked the ranking, so a pin that fails the check is a
broken claim, not a weaker one than leaving the loop unpinned.

A `//tiger:variant` comment on a loop that ends on its own, a range or a counted loop,
is a finding too, because it says nothing: `TS-V01: this loop has a //tiger:variant
comment but ends on its own (a range or counted loop), so the comment says nothing —
remove it`.

**Directives:** This rule fires only where tiger cannot synthesize a shrinking
expression on its own; most loops need no pin at all. Where synthesis fails,
`//tiger:variant <expr>` pins the expression to check. The variant pin attaches to the
loop itself, wherever it lives.

<!-- rule: TS-V03 -->
### TS-V03 — preconditions are declared and discharged at call sites

**Severity:** blocking — a finding fails the run.

Checking a precondition only inside the called function means the bug surfaces at
runtime, maybe in production. Declaring the precondition lets tiger check each call
site instead, before the code ever runs. The declaration travels with the function, not
just inside its one careful caller.

Code that fires it:

```go
//tiger:requires p != nil
func needsPointer(p *int) int {
	return *p
}

func broken() int {
	return needsPointer(nil)
}
```

```
header.go:9:9: TS-V03: this call violates //tiger:requires p != nil on the callee — the argument is the literal nil — pass a value that satisfies the condition, or check it before the call
```

The compliant rewrite:

```go
//tiger:requires p != nil
func needsPointer(p *int) int {
	return *p
}

func fixed() int {
	x := 5
	return needsPointer(&x)
}
```

**Directives:** `//tiger:requires <cond>` pins a precondition the caller must establish
before the call; `//tiger:ensures <cond>` pins a postcondition the function guarantees
on return.

**Known miss:** Tiger proves a violation only from a literal value at the call site, a
bare nil or a constant out of range. When the bad value comes from earlier code, tiger
stays silent and the check falls back to the callee's own runtime assertion.


## Invariants

<!-- rule: TS-A07 -->
### TS-A07 — every invariant is asserted in a function outside _test.go files

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern ledger` shows the correct shape for what this rule cannot check.

An invariant is a property you name as a constant ID and check with `assert.Invariant`.
A declared invariant that nothing ever asserts is a claim in the code that nothing
checks. One production call site is enough. Evidence for this rule spans packages that
do not import each other, so only the `tiger` CLI reports it; the golangci-lint plugin
cannot.

Code that fires it (`inv` declares two IDs; production code asserts only one):

```go
// inv/consts.go
package inv

type ID string

const (
	HeaderSize     ID = "header-size"
	HeaderChecksum ID = "header-checksum"
)
```

```go
// wire/wire.go
func encodeHeader(target []byte, size int) {
	assert.Invariant(inv.HeaderSize, len(target) == size)
}
```

```
consts.go:7:2: TS-A07: invariant inv.HeaderChecksum is declared but no function outside _test.go files asserts it — add assert.Invariant(inv.HeaderChecksum, ...) where the property is established, or delete the declaration — see `tiger pattern ledger`
```

The compliant rewrite asserts both where the properties are established.

```go
// wire/wire.go
func encodeHeader(target []byte, size, checksum int) {
	assert.Invariant(inv.HeaderSize, len(target) == size)
	assert.Invariant(inv.HeaderChecksum, checksum != 0)
}
```

**Directives:** The invariant vocabulary is a package-level const of a named string
type, used as the ID in an `assert.Invariant` or `assert.Violates` call. Tiger
recognizes it by that shape, not by a special import.

<!-- rule: TS-A09 -->
### TS-A09 — every invariant has a test that violates it

**Severity:** blocking — a finding fails the run.

**Pattern:** `tiger pattern ledger` shows the correct shape for what this rule cannot check.

Every invariant needs a test that proves it can actually fail. If no test can trigger
the failure, one of two things is true. Either the property can never be reached, or the
check itself is broken. Evidence for this rule spans packages that do not import each
other, so only the `tiger` CLI reports it; the golangci-lint plugin cannot.

Code that fires it (the invariant is asserted in production, but no test violates it):

```go
// inv/consts.go
package inv

type ID string

const HeaderChecksum ID = "header-checksum"
```

```go
// wire/wire.go
func encodeHeader(checksum int) {
	assert.Invariant(inv.HeaderChecksum, checksum != 0)
}
```

```
consts.go:5:7: TS-A09: no test violates invariant inv.HeaderChecksum — add a _test.go function that calls assert.Violates(inv.HeaderChecksum, func() { ... }) — see `tiger pattern ledger`
```

The compliant rewrite adds the violation test.

```go
// wire/wire_test.go
func TestHeaderChecksumViolates(t *testing.T) {
	assert.Violates(inv.HeaderChecksum, func() {
		encodeHeader(0)
	})
}
```

**Directives:** The same invariant vocabulary as TS-A07.

## Budget accounting

<!-- rule: TS-D06 -->
### TS-D06 — per-package budgets may only decrease

**Severity:** blocking — a finding fails the run.

`tiger.budget.yaml` records how many advisory findings (skipped tests, escape
directives) each package may carry. `tiger budget --write` can only lower those numbers
to match the current count, create a missing row, or delete one that reaches zero. It
has no operation that raises a number. Raising one is a hand edit a reviewer sees in a
pull request, so nobody can quietly relax a budget at 2am before a release.

A budget row that is too low:

```yaml
internal/cli:
  TS-D07: 2
```

```
tiger.budget.yaml:2: TS-D06: internal/cli has 4 skipped tests but tiger.budget.yaml allows 2 — fix 2 of them, or raise the number in a reviewed edit
internal/cli/skip_test.go:9:2: TS-D07: this test is skipped, so it passes without running — remove the Skip call when the test can run again; this notice stands until then
```

The two exits are exactly what the line says. Fix enough findings to get back under the
row, or raise the row by hand and let the reviewer rule on it. A package with counted
findings and no row at all has a budget of zero, and the finding prints without a line
number.

```
tiger.budget.yaml: TS-D06: internal/driver has 1 skipped test and tiger.budget.yaml has no row for it — fix it, or run tiger budget --write to record the current count
```

<!-- rule: TS-D07 -->
### TS-D07 — skipped tests are counted against the package budget

**Severity:** advisory — findings are counted against the package's row in tiger.budget.yaml: silent under budget; on overrun they print as blocking lines under a TS-D06 line. See [Budgets and the ratchet](#budgets-and-the-ratchet).

A skipped test counts as passing even though it never ran, which can hide a real
problem. Tracking each skip against the package's budget keeps it visible on every run.
That is better than a comment pointing at a tracker issue, because the count is
recomputed from the code each time and cannot go stale.

Code that fires it:

```go
func TestReplication(t *testing.T) {
	t.Skip()
}
```

```
skip_test.go:2:2: TS-D07: this test is skipped, so it passes without running — remove the Skip call when the test can run again; this notice stands until then
```

The compliant rewrite removes the skip so the test runs again.

```go
func TestReplication(t *testing.T) {
	require.Equal(t, 3, replicaCount(cluster))
}
```

**Known miss:** The analyzer resolves a Skip call by its receiver's immediate static
type. A Skip reached through a struct that embeds `*testing.T` stays silent, because the
receiver's static type is the wrapping struct.


## Layers

<!-- rule: TS-X03 -->
### TS-X03 — the package import graph is declared and enforced

**Severity:** blocking — a finding fails the run.

A list of what each package may import keeps most IO and all randomness behind interfaces
passed in, and keeps the direction of every dependency where a reviewer can see it. The list
lives in `tiger.layers.yaml` at the module root, next to `go.mod`. Without the file, or with a
file that has no keys, nothing here applies. With it, this rule also enforces TS-D01: a
package takes the pure standard library and nothing else unless its entry names more.

```yaml
"./internal/store":
  - database
  - ./internal/types
  - github.com/jackc/pgx/v5
"./internal/types": []
"./service":
  - ./internal/store
  - ./internal/types
"./internal/domain/...": []
```

Keys are packages. `.` is the root package, `./dir` is one package, and `./dir/...` is a
directory and everything below it. Keys may not overlap. Each list names what the package
may import beyond the pure standard library, in three spellings, and tiger matches each
one exactly. Write `[]` for a package that imports nothing beyond it.

| Spelling | Allows |
|---|---|
| `./pkg` | that one package of this module (`.` for the root), not a package below it |
| `module/path` | that path and every path below it, on a `/` boundary: `example.com/a/b` allows `example.com/a/b/c` but not `example.com/a/b-c` |
| `net`, `os`, `database`, `syscall`, `plugin`, `io/ioutil`, `log/syslog`, `crypto/rand`, `math/rand` | that standard library subtree: naming `net` allows `net/http` |

The rest of the standard library, every package under the GOROOT that `go env GOROOT`
reports, is always allowed, so naming `strings` is an error, and so is naming `net/http`
(name `net`). A module path whose first element has no dot, brought in by `replace` or
`go.work`, is a module like any other and must be named. A nested module, a directory below
the root with a `go.mod` of its own (as `go.work` joins), is not part of this module: its
packages need no entry here, because they carry their own `go.mod` and layer file, and a
package here that imports one names it by its module path. Packages under a
`./dir/...` key share one list, and that list must still name each module package they import,
even one under the same key. `_test.go` files are not layered, because surface tests cross
layers.

A few pure standard library functions read the file system or the working directory without
the package importing `os`, so a call to one needs the entry to name `os` too: `path/filepath`'s
`Glob`, `Walk`, `WalkDir`, `Abs` and `EvalSymlinks`, and `ParseFiles` and `ParseGlob` from
`html/template` and `text/template`, as functions and as `Template` methods. `Abs` reads the
working directory, so process state counts like the disk. A reference that is not a call, such
as `walk := filepath.WalkDir`, is judged the same. Pure path functions (`Join`, `Clean`,
`Base`, `Ext`) and the `fs.FS` forms (`fs.Glob`, `fs.WalkDir`, `template.ParseFS`) stay allowed.
The finding names the function:

```
store/scan.go:9:9: TS-X03: the "./store" entry in tiger.layers.yaml doesn't list os, so this package can't use path/filepath.Glob — add "os" to it, or take an fs.FS or the data as an input
```

Code that fires the import check, under the file above, where `./service`'s entry names `./internal/store`
and `./internal/types` but not `database`:

```go
package service

import (
	"database/sql"

	"example.com/app/internal/store"
)
```

```
service/service.go:4:2: TS-X03: the "./service" entry in tiger.layers.yaml doesn't list database, so this package can't import database/sql — add "database" to it, or pass it in through an interface
```

The compliant rewrite takes what it needs through the store, which already names
`database`:

```go
package service

import "example.com/app/internal/store"

func Ready(handle store.Handle) bool { return handle.Open() }
```

If `./service` really should hold the database, the fix is the name instead:

```yaml
"./service":
  - database
  - ./internal/store
  - ./internal/types
```

The other findings name the edit the same way:

```
worker/worker.go:1:1: TS-X03: package ./worker has no entry in tiger.layers.yaml — add it as a key listing the module packages, modules and IO or random subtrees (os, net, ...) it imports, or [] for none
service/cache.go:5:2: TS-X03: the "./service" entry in tiger.layers.yaml doesn't list github.com/redis/go-redis/v9 — add it, or its module path, to the entry
service/handler.go:6:2: TS-X03: the "./service" entry in tiger.layers.yaml doesn't list ./web — add it, or pass what you need in through an interface
tiger.layers.yaml:10:1: TS-X03: the "./web" entry matches no package directory — remove it, or fix its path
```

For the first, add the key with what the package imports, `"./worker": [os]`, or
`"./worker": []` if it imports nothing beyond the pure standard library. The missing-entry
finding sits at the package clause when the run loaded the package, and at `<file>:1:1`, the
package's first non-test Go file by file name, when only `tiger check`'s scan of the module's
directories found it.

A layer file tiger can't use stops the run before analysis, with exit 2 and one line naming
the key's line, the entry and the fix:

```yaml
"./internal/types": []
"./store":
  - strings
```

```
tiger check: tiger.layers.yaml: line 2: "./store": "strings" is always allowed; remove it
```

A package is any directory holding a non-test Go file, whatever its GOOS or GOARCH constraints,
so a package built only on Windows still needs an entry when you run on Linux. A directory whose
only non-test Go files carry `//go:build ignore`, such as a `go run` generator, is not a package
and needs no entry. Tiger does not read the legacy `// +build ignore` form, so a file
with only that line still needs an entry. An entry for one is reported as matching no package. Only `tiger check`
reports an entry that matches no package directory, and a package with no entry that the run
did not load: one outside the patterns you passed, or built only for another platform. Both need the module's directories, which the golangci-lint plugin
never sees. Under the plugin the import findings and the missing-entry finding for loaded
packages still fire; stock golangci-lint without the tiger plugin reports none of this rule
([ADR-0029](adr/0029-the-layer-file-is-checked-by-tiger-not-depguard.md)).

**Known miss:** imports can't see interface shape, such as a `Store` with 40 methods, or
business logic in a handler that imports nothing new. A package that names `net` may use
anything under it, `net/http/httptest` included. `crypto/tls` can reach the network in a package whose
entry does not name `net`, because tiger gates no function in it. The `os` gate is a fixed list
of functions, so `time.LoadLocation` and `go/parser.ParseDir`, which also read the disk, pass. An import in
a file built for another OS or behind a build tag is checked only on a platform that builds
it. `tiger check` never judges a package in a directory whose name ends in `.test` import by
import, because its driver drops every package ID ending in `.test` as the main package `go test`
synthesizes; it still reports the package when no entry covers it. The golangci-lint plugin does
judge it, because the analyzer skips only a package named `main` whose path ends in `.test`.
Packages with cgo files are not judged import by import; the missing-entry check still applies.
The driver takes the compiled cgo variant of a hand-written file for generated code, a limit every
analyzer shares, though a `TS-X03` finding in a generated file is kept.

## Auto rules

Tiger does not reimplement what an off-the-shelf linter already enforces well. These rules
are the auto half of the rule set. Each one is delegated to a golangci-lint linter, and
`tiger golangci` audits your golangci-lint config against this exact baseline (generate it
with `tiger golangci --init`, print it with `--print`). Every auto rule whose linter is turned on
blocks, because golangci-lint findings fail its run. A linter listed under `linters.disable` is
off on purpose, and the audit skips the rules it enforces until the project turns it on.

| Rule | Requirement | Linter |
|---|---|---|
| TS-S04 | hard limit of 70 lines per function | funlen |
| TS-S05 | cyclomatic complexity at most 10 | cyclop |
| TS-S05 | cognitive complexity at most 15 | gocognit |
| TS-S05 | nesting depth at most 3 | nestif |
| TS-S08 | every switch over a fixed set of values is exhaustive | exhaustive |
| TS-S10 | no init() functions | gochecknoinits |
| TS-S11 | no package-level mutable state | gochecknoglobals |
| TS-S12 | no unsafe, no cgo, no reflection | depguard |
| TS-S13 | no dead assignments | ineffassign |
| TS-S13 | no wasted assignments | wastedassign |
| TS-S14 | no shadowing | govet |
| TS-S15 | struct literals name every field on config and wire types | exhaustruct |
| TS-S16 | no magic numbers | mnd |
| TS-S19 | integer conversions are checked | gosec |
| TS-S19 | no pointless conversions | unconvert |
| TS-S20 | type assertions are always checked | forcetypeassert |
| TS-S20 | type assertions are checked via errcheck | errcheck |
| TS-E01 | every error is handled | errcheck |
| TS-E03 | compare errors with errors.Is and errors.As | errorlint |
| TS-E03 | capture where an error enters | wrapcheck |
| TS-E03 | make new errors with the capture package | forbidigo |
| TS-E04 | sentinel errors are ErrFoo, error types are FooError | errname |
| TS-E04 | error strings are lowercase and unpunctuated | staticcheck |
| TS-E05 | never return both a nil value and a nil error | nilnil |
| TS-E06 | accept interfaces, return concrete types | ireturn |
| TS-E08 | no naked returns | nakedret |
| TS-C07 | context is never stored in a struct | containedctx |
| TS-C07 | context propagates | contextcheck |
| TS-C07 | no HTTP without context | noctx |
| TS-C08 | no time.Sleep in production code | forbidigo |
| TS-M01 | preallocate with a known capacity | prealloc |
| TS-M01 | no make-plus-append misuse | makezero |
| TS-M03 | pass structs larger than 64 bytes by pointer | gocritic |
| TS-M07 | strconv over fmt | perfsprint |
| TS-N01 | MixedCaps; acronyms keep their case | revive |
| TS-N02 | no invented abbreviations | varnamelen |
| TS-N10 | no stutter | revive |
| TS-L01 | gofmt is not negotiable; gofumpt on top | gofumpt |
| TS-L02 | lines at most 100 columns | lll |
| TS-L03 | declaration order is const, var, type, func | decorder |
| TS-L06 | comments are sentences | godot |
| TS-L09 | every suppression carries a reason | nolintlint |
| TS-L11 | imports grouped standard, external, internal | gci |
| TS-T01 | time and randomness are injected | forbidigo |

TS-T01's forbidigo half bans every direct read of the clock (`time.Now`, `time.Since`,
`time.Until`, `time.After`, `time.Tick`, `time.NewTimer`, `time.NewTicker`, `time.AfterFunc`).
`tiger golangci` audits the ban list as "at least these": a config may carry bans of its own, but
must hold every one of these. Randomness is enforced through the
layer file instead (TS-X03): a package may import `math/rand` or `crypto/rand` only when its
entry names them, so without `tiger.layers.yaml` randomness is not checked.

## Computed facts

The loop variant is a computed fact, not a rule. It carries no severity, never counts, and
prints only when you ask with `tiger check --show-facts`. It prints in pin syntax, ready to
freeze with `tiger pin`.

| Fact | What it is | Pin it freezes |
|---|---|---|
| variant | the value that shrinks every iteration and proves a loop ends | `//tiger:variant` (TS-V01) |

An unpinned variant is just the current value. Pin it and drift becomes a blocking finding.
Changes in what a function does are not pinned. `tiger changed <base>` reports the calls a
branch added and removed instead (ADR-0026, ADR-0030). It keeps the standard library's reach to
`syscall` in a reach file in Go's build cache, keyed by the tiger binary, Go version, GOOS, GOARCH,
`CGO_ENABLED`, `GOEXPERIMENT`, `GOFLAGS`, `GOFIPS140` and the CPU-level variables, and regenerated from source when it is missing or damaged.
