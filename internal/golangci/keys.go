package golangci

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/rules/auto"
	"github.com/kapetan-io/tiger/internal/worklist"
)

var changeableKeys = []string{
	"linters.enable",
	"formatters.enable",
	"linters.default",
	"issues.uniq-by-line",
	"linters.exclusions.rules",
	"linters.settings.depguard.rules.baseline",
	"linters.settings.depguard.rules.reflect.files",
	"linters.settings.exhaustruct.include",
	"linters.settings.mnd.ignored-numbers",
	"linters.settings.varnamelen.ignore-decls",
	"linters.settings.varnamelen.ignore-names",
	"formatters.settings.gci.custom-order",
	"run.timeout",
	"run.concurrency",
	"output",
}

var harmlessValues = map[string][]any{
	"linters.exclusions.generated":      {"strict", "disable"},
	"linters.exclusions.presets":        {"common-false-positives"},
	"linters.exclusions.warn-unused":    {true, false},
	"formatters.exclusions.warn-unused": {true, false},
	"run.tests":                         {true},
	"issues.new":                        {false},
}

type keyTask struct {
	path    []string
	want    any
	got     any
	wanted  bool
	present bool
	twinned bool
}

type keyAudit struct {
	work           []keyTask
	owned          map[string][]*auto.AutoRule
	otherForms     []string
	enforcedBlocks []string
	disabled       []string
	findings       []Finding
}

func verifyKeys(document map[string]any, module string, disabled []string) []Finding {
	audit := &keyAudit{
		owned: ruleOwnedKeys(), otherForms: ruleOtherFormKeys(),
		enforcedBlocks: enforcedBlocks(disabled), disabled: disabled,
	}
	audit.work = []keyTask{{
		want: baselineDocument(module), got: document, wanted: true, present: true,
	}}
	i := 0
	for ; i < len(audit.work) && i < worklist.NodesMax; i++ {
		audit.expand(audit.work[i])
	}
	assert.Ok(i == len(audit.work), "verifyKeys: worklist reached worklist.NodesMax")
	return audit.findings
}

func ruleOwnedKeys() map[string][]*auto.AutoRule {
	owned := map[string][]*auto.AutoRule{}
	autoRules := auto.AutoRules()
	for i := range autoRules {
		for j := range autoRules[i].Settings {
			joined := strings.Join(autoRules[i].Settings[j].Path, ".")
			owned[joined] = append(owned[joined], &autoRules[i])
		}
	}
	return owned
}

func ruleOtherFormKeys() []string {
	otherForms := []string{}
	autoRules := auto.AutoRules()
	for i := range autoRules {
		for j := range autoRules[i].Settings {
			setting := &autoRules[i].Settings[j]
			for k := range setting.Alternatives {
				otherForms = append(otherForms, strings.Join(setting.Alternatives[k].Path, "."))
			}
			for _, disabler := range setting.Disabled {
				otherForms = append(otherForms, strings.Join(disabler.Path, "."))
			}
		}
	}
	return otherForms
}

func enforcedBlocks(disabled []string) []string {
	blocks := []string{}
	for _, rule := range enforcedRules(disabled) {
		blocks = append(blocks, rule.Section+".settings."+rule.Linter)
	}
	return blocks
}

func (a *keyAudit) judgesBlock(joined string) bool {
	return slices.Contains(a.enforcedBlocks, strings.ToLower(joined))
}

func (a *keyAudit) leftToRepo(path []string) bool {
	joined := strings.Join(path, ".")
	if slices.Contains(changeableKeys, joined) || slices.Contains(a.otherForms, joined) {
		return true
	}
	return isSettingsBlock(path) && !a.judgesBlock(joined)
}

func (a *keyAudit) twinsLeftToRepo(path []string, block map[string]any) {
	for _, names := range twinGroups(block) {
		walked := slices.ContainsFunc(names, func(name string) bool {
			return !a.leftToRepo(append(slices.Clone(path), name))
		})
		if !walked {
			a.reportTwins(path, names)
		}
	}
}

type nestedBlock struct {
	path  []string
	block map[string]any
}

func (a *keyAudit) twinsUnder(path []string, value any) {
	block, isBlock := value.(map[string]any)
	if !isBlock {
		return
	}
	work := []nestedBlock{{path: path, block: block}}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		for _, names := range twinGroups(work[i].block) {
			a.reportTwins(work[i].path, names)
		}
		for _, key := range slices.Sorted(maps.Keys(work[i].block)) {
			if child, isChild := work[i].block[key].(map[string]any); isChild {
				work = append(work, nestedBlock{
					path: append(slices.Clone(work[i].path), key), block: child,
				})
			}
		}
	}
	assert.Ok(i == len(work), "twinsUnder: worklist reached worklist.NodesMax")
}

type twinNames []string

func twinGroups(block map[string]any) []twinNames {
	groups := map[string][]string{}
	for _, key := range slices.Sorted(maps.Keys(block)) {
		lowered := strings.ToLower(key)
		groups[lowered] = append(groups[lowered], key)
	}
	twins := []twinNames{}
	for _, lowered := range slices.Sorted(maps.Keys(groups)) {
		if len(groups[lowered]) > 1 {
			twins = append(twins, groups[lowered])
		}
	}
	return twins
}

func (a *keyAudit) reportTwins(path []string, names twinNames) {
	a.report(fmt.Sprintf("%s holds %s, which golangci-lint reads as one key and may take "+
		"either — keep one", strings.Join(path, "."), strings.Join(names, " and ")))
}

func holdsNoKeys(value any) bool {
	if value == nil {
		return true
	}
	block, isBlock := value.(map[string]any)
	return isBlock && len(block) == 0
}

func isSettingsBlock(path []string) bool {
	return len(path) == 3 && inSettingsSection(path)
}

func underSettings(path []string) bool {
	return len(path) > 3 && inSettingsSection(path)
}

func inSettingsSection(path []string) bool {
	return (path[0] == auto.SectionLinters || path[0] == auto.SectionFormatters) &&
		path[1] == "settings"
}

func (a *keyAudit) expand(task keyTask) {
	joined := strings.Join(task.path, ".")
	if a.leftToRepo(task.path) {
		a.twinsUnder(task.path, task.got)
		return
	}
	if !task.wanted && task.present && task.twinned && holdsNoKeys(task.got) {
		a.compareLeaf(task, joined)
		return
	}
	task.present = task.present && task.got != nil
	if names, listed := disabledNames(task.got); joined == "linters.disable" && listed {
		a.disabledFormatters()
		a.spacedNames(names)
		return
	}
	if _, owned := a.owned[joined]; owned {
		if !underSettings(task.path) {
			a.addedElements(task, joined)
		}
		return
	}
	wantMap, wantIsMap := task.want.(map[string]any)
	gotMap, gotIsMap := task.got.(map[string]any)
	wantBranches := wantIsMap || !task.wanted
	gotBranches := gotIsMap || !task.present
	if wantBranches && gotBranches {
		gotKeys := slices.Sorted(maps.Keys(gotMap))
		a.twinsLeftToRepo(task.path, gotMap)
		for _, key := range slices.Sorted(maps.Keys(union(wantMap, gotMap))) {
			want, wanted := wantMap[key]
			got, held := gotMap[key]
			lowered := strings.ToLower(key)
			a.work = append(a.work, keyTask{
				path: append(slices.Clone(task.path), key),
				want: want, got: got, wanted: wanted, present: held,
				twinned: task.twinned || held && slices.ContainsFunc(gotKeys,
					func(other string) bool {
						return other != key && strings.ToLower(other) == lowered
					}),
			})
		}
		return
	}
	a.compareLeaf(task, joined)
}

func (a *keyAudit) compareLeaf(task keyTask, joined string) {
	_, wantIsMap := task.want.(map[string]any)
	switch {
	case !task.wanted && slices.Contains(harmlessValues[joined], task.got):
		return
	case !task.wanted:
		a.report(fmt.Sprintf("%[1]s is set, but tiger's baseline doesn't set it — remove %[1]s",
			joined))
	case !task.present:
		a.report(fmt.Sprintf("%[1]s isn't set, but tiger's baseline sets it — set %[1]s to %[2]v",
			joined, formatWant(task.want)))
	case wantIsMap && a.ownsKeyUnder(joined):
		return
	case wantIsMap:
		a.report(fmt.Sprintf("%[1]s isn't laid out as in tiger's baseline, which holds keys "+
			"under it — copy %[1]s from tiger golangci --print", joined))
	case !(baseline{want: task.want}).sameLeaf(task.got):
		a.report(fmt.Sprintf("%s is %v, but tiger's baseline is %v — set it to %v",
			joined, describe(task.got), formatWant(task.want), formatWant(task.want)))
	}
}

func (b baseline) sameLeaf(got any) bool {
	if b.matches(got) {
		return true
	}
	text, isText := b.want.(string)
	return isText && text == fmt.Sprint(got)
}

func describe(got any) string {
	rendered := formatWant(got)
	if strings.Contains(rendered, "\n") {
		return "a block of keys"
	}
	return rendered
}

func (a *keyAudit) addedElements(task keyTask, joined string) {
	listed, ok := task.got.([]any)
	if !ok {
		return
	}
	wanted, isList := task.want.([]any)
	if !isList {
		wanted = nil
	}
	for _, element := range listed {
		if slices.Contains(wanted, element) || slices.Contains(harmlessValues[joined], element) {
			continue
		}
		owners := a.owned[joined]
		rule := owners[len(owners)-1]
		a.findings = append(a.findings, Finding{
			RuleID: rule.RuleID,
			Linter: rule.Linter,
			Message: fmt.Sprintf("%[1]s: %[2]s lists %[3]s, which tiger's baseline doesn't — "+
				"remove %[3]s from %[2]s", rule.RuleID, joined, describe(element)),
		})
	}
}

func disabledNames(value any) ([]string, bool) {
	switch value := value.(type) {
	case nil:
		return nil, true
	case string:
		if value == "" {
			return nil, true
		}
		return strings.Split(value, ","), true
	case []any:
		names := []string{}
		for _, name := range value {
			text, isText := name.(string)
			if !isText {
				return nil, false
			}
			names = append(names, text)
		}
		return names, true
	default:
		return nil, false
	}
}

func (a *keyAudit) disabledFormatters() {
	autoRules := auto.AutoRules()
	for i := range autoRules {
		rule := &autoRules[i]
		if rule.Section == auto.SectionLinters || !slices.Contains(a.disabled, rule.Linter) {
			continue
		}
		a.findings = append(a.findings, Finding{
			RuleID: rule.RuleID,
			Linter: rule.Linter,
			Message: fmt.Sprintf("%[1]s: linters.disable lists %[2]s, a formatter, so "+
				"golangci-lint refuses to load the config — remove %[2]s from linters.disable",
				rule.RuleID, rule.Linter),
		})
	}
}

func (a *keyAudit) spacedNames(names []string) {
	for _, name := range names {
		if name == strings.TrimSpace(name) {
			continue
		}
		a.report(fmt.Sprintf("linters.disable lists %q, and golangci-lint keeps the space, so "+
			"it refuses to load the config — write %s with no space around it",
			name, strings.TrimSpace(name)))
	}
}

func (a *keyAudit) ownsKeyUnder(joined string) bool {
	for _, owned := range slices.Sorted(maps.Keys(a.owned)) {
		reported := slices.ContainsFunc(a.owned[owned], func(rule *auto.AutoRule) bool {
			return !slices.Contains(a.disabled, rule.Linter)
		})
		if reported && strings.HasPrefix(owned, joined+".") {
			return true
		}
	}
	return false
}

func (a *keyAudit) report(message string) {
	a.findings = append(a.findings, Finding{Message: message})
}

func union(documents ...map[string]any) map[string]any {
	keys := map[string]any{}
	for _, document := range documents {
		maps.Copy(keys, document)
	}
	return keys
}

func entryKeysNotLowercase(document map[string]any, disabled []string) []Finding {
	paths := [][]string{}
	for _, rule := range enforcedRules(disabled) {
		for i := range rule.Settings {
			setting := &rule.Settings[i]
			wanted, isList := setting.Want.([]any)
			if !isList || !containment(wanted) || slices.ContainsFunc(paths,
				func(path []string) bool { return slices.Equal(path, setting.Path) }) {
				continue
			}
			paths = append(paths, setting.Path)
		}
	}
	findings := []Finding{}
	for _, path := range paths {
		got, _ := lookup(document, path)
		entries, isList := got.([]any)
		if !isList {
			continue
		}
		for at, element := range entries {
			entry, isEntry := element.(map[string]any)
			if !isEntry {
				continue
			}
			for _, key := range slices.Sorted(maps.Keys(entry)) {
				field := fieldName(key)
				if key == field {
					continue
				}
				findings = append(findings, Finding{Message: fmt.Sprintf(
					"%s entry %d has the key %s, and golangci-lint matches an entry's keys to "+
						"its fields without regard to case — write it as %s",
					strings.Join(path, "."), at+1, key, field)})
			}
		}
	}
	return findings
}

func fieldName(key string) string {
	return strings.Map(func(letter rune) rune {
		folded := unicode.SimpleFold(letter)
		for range utf8.UTFMax * 2 {
			if folded < utf8.RuneSelf {
				return unicode.ToLower(folded)
			}
			folded = unicode.SimpleFold(folded)
		}
		return letter
	}, key)
}
