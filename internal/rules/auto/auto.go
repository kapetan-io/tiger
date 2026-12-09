// Package auto holds the auto rules: the half of the rule set enforced by
// off-the-shelf golangci-lint linters. Tiger never reimplements one — it
// audits the delegation. internal/golangci's verification and its --init
// generator are both derived from this table, so the generated baseline
// passes verification by construction.
package auto

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/capture"
	"github.com/kapetan-io/tiger/internal/worklist"
)

const ModuleToken = "${module}"

const (
	SectionLinters    = "linters"
	SectionFormatters = "formatters"
)

var standardLinters = []string{"errcheck", "govet", "ineffassign", "staticcheck", "unused"}

type Setting struct {
	Path         []string
	Want         any
	Contains     bool
	Reason       string
	Alternatives []Setting
	Disabled     []Disabler
}

type Disabler struct {
	Path  []string
	Names []string
}

type AutoRule struct {
	RuleID   string
	Linter   string
	Section  string
	Title    string
	Settings []Setting
}

var autoRules = []AutoRule{
	{
		RuleID: "TS-S04", Linter: "funlen", Section: SectionLinters,
		Title: "hard limit of 70 lines per function",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "funlen", "lines"}, Want: 70},
			{Path: []string{"linters", "settings", "funlen", "statements"}, Want: 45},
			{Path: []string{"linters", "settings", "funlen", "ignore-comments"}, Want: true},
		},
	},
	{
		RuleID: "TS-S05", Linter: "cyclop", Section: SectionLinters,
		Title: "cyclomatic complexity at most 10",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "cyclop", "max-complexity"}, Want: 10},
			{Path: []string{"linters", "settings", "cyclop", "package-average"}, Want: 5.0},
		},
	},
	{
		RuleID: "TS-S05", Linter: "gocognit", Section: SectionLinters,
		Title: "cognitive complexity at most 15",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "gocognit", "min-complexity"}, Want: 15},
		},
	},
	{
		RuleID: "TS-S05", Linter: "nestif", Section: SectionLinters,
		Title: "nesting depth at most 3",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "nestif", "min-complexity"}, Want: 3},
		},
	},
	{
		RuleID: "TS-S08", Linter: "exhaustive", Section: SectionLinters,
		Title: "every switch over a closed set is exhaustive",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "exhaustive", "default-signifies-exhaustive"},
				Want: false,
			},
			{
				Path: []string{"linters", "settings", "exhaustive", "check"},
				Want: []any{"switch", "map"},
			},
		},
	},
	{
		RuleID: "TS-S10", Linter: "gochecknoinits", Section: SectionLinters,
		Title: "no init() functions",
	},
	{
		RuleID: "TS-S11", Linter: "gochecknoglobals", Section: SectionLinters,
		Title: "no package-level mutable state",
	},
	{
		RuleID: "TS-S12", Linter: "depguard", Section: SectionLinters,
		Title: "no unsafe, no cgo, no reflection",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "depguard", "rules", "reflect", "deny"},
				Want: []any{map[string]any{"pkg": "reflect"}},
			},
		},
	},
	{
		RuleID: "TS-S13", Linter: "ineffassign", Section: SectionLinters,
		Title: "no dead assignments",
	},
	{
		RuleID: "TS-S13", Linter: "wastedassign", Section: SectionLinters,
		Title: "no wasted assignments",
	},
	{
		RuleID: "TS-S14", Linter: "govet", Section: SectionLinters,
		Title: "no shadowing",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "govet", "enable-all"}, Want: true},
			{
				Path:   []string{"linters", "settings", "govet", "disable"},
				Want:   []any{"fieldalignment"},
				Reason: "no Tiger rule orders fields by size",
			},
			{
				Path: []string{"linters", "settings", "govet", "settings", "shadow", "strict"},
				Want: true,
			},
		},
	},
	{
		RuleID: "TS-S15", Linter: "exhaustruct", Section: SectionLinters,
		Title: "struct literals name every field on config and wire types",
	},
	{
		RuleID: "TS-S16", Linter: "mnd", Section: SectionLinters,
		Title: "no magic numbers",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "mnd", "checks"},
				Want: []any{"argument", "case", "condition", "operation", "return", "assign"},
			},
		},
	},
	{
		RuleID: "TS-S19", Linter: "gosec", Section: SectionLinters,
		Title: "integer conversions are checked",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "gosec", "includes"}, Want: []any{"G115"}},
		},
	},
	{
		RuleID: "TS-S19", Linter: "unconvert", Section: SectionLinters,
		Title: "no pointless conversions",
	},
	{
		RuleID: "TS-S20", Linter: "forcetypeassert", Section: SectionLinters,
		Title: "type assertions are always checked",
	},
	{
		RuleID: "TS-S20", Linter: "errcheck", Section: SectionLinters,
		Title: "type assertions are checked via errcheck",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "errcheck", "check-type-assertions"},
				Want: true,
			},
		},
	},
	{
		RuleID: "TS-E01", Linter: "errcheck", Section: SectionLinters,
		Title: "every error is handled",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "errcheck", "check-blank"}, Want: true},
		},
	},
	{
		RuleID: "TS-E03", Linter: "errorlint", Section: SectionLinters,
		Title: "compare errors with errors.Is and errors.As",
	},
	{
		RuleID: "TS-E03", Linter: "wrapcheck", Section: SectionLinters,
		Title: "capture where an error enters",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "wrapcheck", "ignore-sigs"},
				Want: []any{"func fmt.Errorf(", "func errors.New(", "func errors.Join("},
			},
			{
				Path: []string{"linters", "settings", "wrapcheck", "ignore-sig-regexps"},
				Want: []any{
					regexp.QuoteMeta(capture.Package) + `(\.Attrs\))?\.(Wrap|Errorf?)\(`,
				},
			},
			{
				Path: []string{"linters", "settings", "wrapcheck", "ignore-package-globs"},
				Want: []any{ModuleToken + "{,/*}"},
			},
			{
				Path:     ExclusionRulesPath(),
				Want:     []any{exclusion{linter: "wrapcheck", path: `_test\.go`}.entry()},
				Contains: true,
				Reason:   "tests return errors as they are",
			},
		},
	},
	{
		RuleID: "TS-E03", Linter: "forbidigo", Section: SectionLinters,
		Title: "make new errors with the capture package",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "forbidigo", "analyze-types"}, Want: true},
			{
				Path: []string{"linters", "settings", "forbidigo", "forbid"},
				Want: []any{
					ban(`^fmt\.Errorf$`,
						"TS-E03. Make the error with errors.Errorf from "+capture.Package+
							", which records where it was made. An error from this module "+
							"goes back as it is."),
					banIn(`^errors\.New$`, banPackage(`^errors$`),
						"TS-E03. Import "+capture.Package+" in place of errors. A sentinel "+
							"keeps errors.New; an error made at a return takes errors.Error, "+
							"which records where."),
				},
				Contains: true,
			},
			{
				Path: ExclusionRulesPath(),
				Want: []any{
					exclusion{linter: "forbidigo", path: `_test\.go`, text: `TS-E03\.`}.entry(),
				},
				Contains: true,
				Reason:   "tests make errors any way",
			},
		},
	},
	{
		RuleID: "TS-E04", Linter: "errname", Section: SectionLinters,
		Title: "sentinel errors are ErrFoo, error types are FooError",
	},
	{
		RuleID: "TS-E04", Linter: "staticcheck", Section: SectionLinters,
		Title: "error strings are lowercase and unpunctuated",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "staticcheck", "checks"}, Want: []any{"all"}},
		},
	},
	{
		RuleID: "TS-E05", Linter: "nilnil", Section: SectionLinters,
		Title: "never return both a nil value and a nil error",
	},
	{
		RuleID: "TS-E06", Linter: "ireturn", Section: SectionLinters,
		Title: "accept interfaces, return concrete types",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "ireturn", "allow"},
				Want: []any{"error", "stdlib"},
			},
		},
	},
	{
		RuleID: "TS-E08", Linter: "nakedret", Section: SectionLinters,
		Title: "no naked returns",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "nakedret", "max-func-lines"}, Want: 0},
		},
	},
	{
		RuleID: "TS-C07", Linter: "containedctx", Section: SectionLinters,
		Title: "context is never stored in a struct",
	},
	{
		RuleID: "TS-C07", Linter: "contextcheck", Section: SectionLinters,
		Title: "context propagates",
	},
	{
		RuleID: "TS-C07", Linter: "noctx", Section: SectionLinters,
		Title: "no HTTP without context",
	},
	{
		RuleID: "TS-C08", Linter: "forbidigo", Section: SectionLinters,
		Title: "no time.Sleep in production code",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "forbidigo", "analyze-types"}, Want: true},
			{
				Path: []string{"linters", "settings", "forbidigo", "forbid"},
				Want: []any{
					ban(`^time\.Sleep$`,
						"TS-C08. Sleep is a guess about someone else timing. Use a channel or "+
							"a timer you own."),
					ban(`^time\.Now$`,
						"TS-T01. Take the time from an injected clock so the code can be "+
							"replayed deterministically."),
					ban(`^time\.Since$`,
						"TS-T01. Take the time from an injected clock, then subtract. Since "+
							"reads the real clock."),
					ban(`^time\.Until$`,
						"TS-T01. Take the time from an injected clock, then subtract. Until "+
							"reads the real clock."),
					ban(`^time\.After$`,
						"TS-C05. Leaks a timer until it fires, and a test clock can't fire "+
							"it. Take the timer from an injected clock."),
					ban(`^time\.Tick$`,
						"TS-T01. Leaks a ticker that can't be stopped, and a test clock can't "+
							"drive it. Take the ticker from an injected clock."),
					ban(`^time\.NewTimer$`,
						"TS-T01. A test clock can't fire this timer. Take the timer from an "+
							"injected clock."),
					ban(`^time\.NewTicker$`,
						"TS-T01. A test clock can't drive this ticker. Take the ticker from "+
							"an injected clock."),
					ban(`^time\.AfterFunc$`,
						"TS-T01. A test clock can't fire this callback. Take the timer from "+
							"an injected clock."),
					ban(`^panic$`,
						"TS-S18. Use the assert package so there is one crash path."),
				},
				Contains: true,
			},
		},
	},
	{
		RuleID: "TS-M01", Linter: "prealloc", Section: SectionLinters,
		Title: "preallocate with a known capacity",
	},
	{
		RuleID: "TS-M01", Linter: "makezero", Section: SectionLinters,
		Title: "no make-plus-append misuse",
	},
	{
		RuleID: "TS-M03", Linter: "gocritic", Section: SectionLinters,
		Title: "pass structs larger than 64 bytes by pointer",
		Settings: []Setting{
			{
				Path:     []string{"linters", "settings", "gocritic", "enabled-checks"},
				Want:     []any{"hugeParam", "rangeValCopy"},
				Contains: true,
				Alternatives: []Setting{
					{Path: []string{"linters", "settings", "gocritic", "enable-all"}, Want: true},
					{
						Path:     []string{"linters", "settings", "gocritic", "enabled-tags"},
						Want:     []any{"performance"},
						Contains: true,
					},
				},
				Disabled: []Disabler{
					{
						Path:  []string{"linters", "settings", "gocritic", "disabled-checks"},
						Names: []string{"hugeParam", "rangeValCopy"},
					},
					{
						Path:  []string{"linters", "settings", "gocritic", "disabled-tags"},
						Names: []string{"performance"},
					},
				},
			},
			{
				Path: []string{
					"linters",
					"settings",
					"gocritic",
					"settings",
					"hugeParam",
					"sizeThreshold",
				},
				Want: 65,
			},
			{
				Path: []string{
					"linters",
					"settings",
					"gocritic",
					"settings",
					"rangeValCopy",
					"sizeThreshold",
				},
				Want: 65,
			},
		},
	},
	{
		RuleID: "TS-M07", Linter: "perfsprint", Section: SectionLinters,
		Title: "strconv over fmt",
	},
	{
		RuleID: "TS-N01", Linter: "revive", Section: SectionLinters,
		Title: "MixedCaps; acronyms keep their case",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "revive", "rules"}, Want: []any{
				map[string]any{"name": "var-naming"},
			}},
		},
	},
	{
		RuleID: "TS-N02", Linter: "varnamelen", Section: SectionLinters,
		Title: "no invented abbreviations",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "varnamelen", "min-name-length"}, Want: 3},
		},
	},
	{
		RuleID: "TS-N10", Linter: "revive", Section: SectionLinters,
		Title: "no stutter",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "revive", "rules"}, Want: []any{
				map[string]any{"name": "exported"},
			}},
			{
				Path:     []string{"linters", "exclusions", "presets"},
				Want:     []any{"comments"},
				Contains: true,
				Reason:   "revive's exported rule demands doc comments without it",
			},
		},
	},
	{
		RuleID: "TS-L01", Linter: "gofumpt", Section: SectionFormatters,
		Title: "gofmt is not negotiable; gofumpt on top",
		Settings: []Setting{
			{Path: []string{"formatters", "settings", "gofumpt", "extra-rules"}, Want: true},
		},
	},
	{
		RuleID: "TS-L02", Linter: "lll", Section: SectionLinters,
		Title: "lines at most 100 columns",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "lll", "line-length"}, Want: 100},
			{Path: []string{"linters", "settings", "lll", "tab-width"}, Want: 4},
		},
	},
	{
		RuleID: "TS-L03", Linter: "decorder", Section: SectionLinters,
		Title: "declaration order is const, var, type, func",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "decorder", "dec-order"},
				Want: []any{"const", "var", "type", "func"},
			},
			{
				Path: []string{"linters", "settings", "decorder", "disable-dec-order-check"},
				Want: false,
			},
			{
				Path: []string{"linters", "settings", "decorder", "disable-init-func-first-check"},
				Want: false,
			},
		},
	},
	{
		RuleID: "TS-L06", Linter: "godot", Section: SectionLinters,
		Title: "comments are sentences",
		Settings: []Setting{
			{Path: []string{"linters", "settings", "godot", "scope"}, Want: "declarations"},
			{Path: []string{"linters", "settings", "godot", "capital"}, Want: true},
		},
	},
	{
		RuleID: "TS-L09", Linter: "nolintlint", Section: SectionLinters,
		Title: "every suppression carries a reason",
		Settings: []Setting{
			{
				Path: []string{"linters", "settings", "nolintlint", "require-explanation"},
				Want: true,
			},
			{Path: []string{"linters", "settings", "nolintlint", "require-specific"}, Want: true},
			{Path: []string{"linters", "settings", "nolintlint", "allow-unused"}, Want: false},
		},
	},
	{
		RuleID: "TS-L11", Linter: "gci", Section: SectionFormatters,
		Title: "imports grouped standard, external, internal",
		Settings: []Setting{
			{
				Path: []string{"formatters", "settings", "gci", "sections"},
				Want: []any{"standard", "default", "prefix(" + ModuleToken + ")"},
			},
		},
	},
	{
		RuleID: "TS-T01", Linter: "forbidigo", Section: SectionLinters,
		Title: "time and randomness are injected",
	},
}

type banMessage string

func ban(pattern string, msg banMessage) map[string]any {
	return map[string]any{"pattern": pattern, "msg": string(msg)}
}

type banPackage string

func banIn(pattern string, pkg banPackage, msg banMessage) map[string]any {
	return map[string]any{"pattern": pattern, "pkg": string(pkg), "msg": string(msg)}
}

func ExclusionRulesPath() []string {
	return []string{SectionLinters, "exclusions", "rules"}
}

type exclusion struct {
	linter string
	path   string
	text   string
}

func (e exclusion) entry() map[string]any {
	entry := map[string]any{"path": e.path, "linters": []any{e.linter}}
	if e.text != "" {
		entry["text"] = e.text
	}
	return entry
}

func AutoRules() []AutoRule {
	listed := make([]AutoRule, len(autoRules))
	copy(listed, autoRules)
	return listed
}

func StandardLinter(name string) bool {
	return slices.Contains(standardLinters, name)
}

type substituteTask struct {
	want any
	slot func(any)
}

func SubstituteModule(want any, module string) any {
	var substituted any
	work := []substituteTask{{want: want, slot: func(v any) { substituted = v }}}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		work = substituteOne(work, i, module)
	}
	assert.Ok(i == len(work), "SubstituteModule: worklist reached worklist.NodesMax")
	return substituted
}

func substituteOne(work []substituteTask, i int, module string) []substituteTask {
	task := work[i]
	switch typed := task.want.(type) {
	case string:
		task.slot(strings.ReplaceAll(typed, ModuleToken, module))
	case []any:
		replaced := make([]any, len(typed))
		task.slot(replaced)
		for at, element := range typed {
			work = append(work, substituteTask{
				want: element,
				slot: func(v any) { replaced[at] = v },
			})
		}
	case map[string]any:
		replaced := make(map[string]any, len(typed))
		task.slot(replaced)
		for _, key := range slices.Sorted(maps.Keys(typed)) {
			work = append(work, substituteTask{
				want: typed[key],
				slot: func(v any) { replaced[key] = v },
			})
		}
	default:
		task.slot(task.want)
	}
	return work
}
