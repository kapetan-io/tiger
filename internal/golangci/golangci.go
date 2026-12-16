// Package golangci is tiger golangci. It audits the other half of the rule
// set: the auto rules delegated to golangci-lint. Verify checks a project's
// configuration against the auto-rule baseline; Generate and Init derive that
// baseline config from internal/rules/auto, so a rule cannot be registered
// without being both generated and audited. Run is the command over them.
package golangci

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/rules/auto"
	"github.com/kapetan-io/tiger/internal/worklist"
)

var ErrConfigExists = errors.New(
	"a golangci-lint config already exists; run tiger golangci to audit it",
)

var configNames = []string{".golangci.yml", ".golangci.yaml"}

type Finding struct {
	RuleID  string
	Linter  string
	Message string
}

type baseline struct {
	want any
}

func Verify(dir string) ([]Finding, error) {
	document, err := readConfig(dir)
	if err != nil {
		return nil, err
	}
	module, err := modulePath(dir)
	if err != nil {
		return nil, err
	}
	disabled := disabledLinters(document)
	findings := []Finding{}
	autoRules := auto.AutoRules()
	for i := range autoRules {
		rule := &autoRules[i]
		if rule.Section == auto.SectionLinters && slices.Contains(disabled, rule.Linter) {
			continue
		}
		findings = append(findings, verifyRule(document, rule, module)...)
	}
	findings = append(findings, verifyKeys(document, module, disabled)...)
	sort.Slice(findings, func(i, j int) bool {
		coded := findings[i].RuleID != ""
		if coded != (findings[j].RuleID != "") {
			return coded
		}
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		if findings[i].Linter != findings[j].Linter {
			return findings[i].Linter < findings[j].Linter
		}
		return findings[i].Message < findings[j].Message
	})
	return findings, nil
}

func verifyRule(document map[string]any, rule *auto.AutoRule, module string) []Finding {
	if !enabled(document, rule) {
		return []Finding{{
			RuleID: rule.RuleID,
			Linter: rule.Linter,
			Message: fmt.Sprintf(
				"%s: %s is missing from %s.enable, so nothing enforces the rule %q — "+
					"add %s to %s.enable",
				rule.RuleID,
				rule.Linter,
				rule.Section,
				rule.Title,
				rule.Linter,
				rule.Section,
			),
		}}
	}
	findings := []Finding{}
	for i := range rule.Settings {
		findings = append(findings, verifyDisabled(document, rule, &rule.Settings[i])...)
	}
	for i := range rule.Settings {
		setting := &rule.Settings[i]
		joined := strings.Join(setting.Path, ".")
		want := auto.SubstituteModule(setting.Want, module)
		if slices.ContainsFunc(setting.Alternatives, func(alternative auto.Setting) bool {
			return holds(document, &alternative, module)
		}) {
			continue
		}
		if isExclusionRules(setting) {
			findings = append(findings, missingExclusions(document, rule, setting)...)
			continue
		}
		got, found := lookup(document, setting.Path)
		if !found {
			findings = append(findings, Finding{
				RuleID: rule.RuleID,
				Linter: rule.Linter,
				Message: firstThatFits(rule.RuleID,
					fmt.Sprintf(
						"%s: %s isn't set, and tiger's baseline for the rule %q needs it — "+
							"set %s to %v%s",
						rule.RuleID, joined, rule.Title, joined, formatWant(want),
						reasonSuffix(setting)),
					fmt.Sprintf(
						"%s: %s isn't set, and tiger's baseline for the rule %q needs it — "+
							"copy it from tiger golangci --print%s",
						rule.RuleID, joined, rule.Title, reasonSuffix(setting))),
			})
			continue
		}
		if setting.Contains {
			for _, ban := range (baseline{want: want}).narrowedIn(got) {
				findings = append(findings, Finding{
					RuleID: rule.RuleID,
					Linter: rule.Linter,
					Message: fmt.Sprintf("%s: %s limits %v to pkg %v, but tiger's baseline "+
						"for the rule %q bans it in every package — remove pkg from that entry",
						rule.RuleID, joined, ban["pattern"], ban["pkg"], rule.Title),
				})
			}
			if absent := (baseline{want: want}).missingFrom(got); len(absent) > 0 {
				findings = append(findings, Finding{
					RuleID:  rule.RuleID,
					Linter:  rule.Linter,
					Message: missingMessage(rule, setting, joined, absent),
				})
			}
			continue
		}
		if !(baseline{want: want}).matches(got) {
			findings = append(findings, Finding{
				RuleID: rule.RuleID,
				Linter: rule.Linter,
				Message: firstThatFits(rule.RuleID,
					fmt.Sprintf(
						"%s: %s is %v, but tiger's baseline for the rule %q is %v — set it to %v "+
							"(tiger compares exactly, so a stricter value also fails)",
						rule.RuleID, joined, formatWant(got), rule.Title, formatWant(want),
						formatWant(want)),
					fmt.Sprintf(
						"%s: %s differs from tiger's baseline for the rule %q — set it to %v "+
							"(tiger compares exactly, so a stricter value also fails)",
						rule.RuleID, joined, rule.Title, formatWant(want)),
					fmt.Sprintf(
						"%s: %s differs from tiger's baseline for the rule %q — copy it from "+
							"tiger golangci --print (tiger compares exactly, so a stricter value "+
							"also fails)",
						rule.RuleID, joined, rule.Title)),
			})
		}
	}
	return findings
}

const maxBodyRunes = 240

func firstThatFits(ruleID string, messages ...string) string {
	for _, message := range messages {
		body := strings.TrimPrefix(message, ruleID+": ")
		if utf8.RuneCountInString(body) <= maxBodyRunes {
			return message
		}
	}
	return messages[len(messages)-1]
}

func verifyDisabled(document map[string]any, rule *auto.AutoRule, setting *auto.Setting) []Finding {
	findings := []Finding{}
	for _, disabler := range setting.Disabled {
		listed, found := lookup(document, disabler.Path)
		names, isList := listed.([]any)
		if !found || !isList {
			continue
		}
		joined := strings.Join(disabler.Path, ".")
		for _, name := range disabler.Names {
			if !slices.Contains(names, any(name)) {
				continue
			}
			findings = append(findings, Finding{
				RuleID: rule.RuleID,
				Linter: rule.Linter,
				Message: fmt.Sprintf(
					"%s: %s lists %s, which switches off a check tiger's baseline for the "+
						"rule %q needs — remove %s from %s",
					rule.RuleID, joined, name, rule.Title, name, joined),
			})
		}
	}
	return findings
}

func holds(document map[string]any, setting *auto.Setting, module string) bool {
	want := auto.SubstituteModule(setting.Want, module)
	got, found := lookup(document, setting.Path)
	if !found {
		return false
	}
	if setting.Contains {
		return len((baseline{want: want}).missingFrom(got)) == 0
	}
	return (baseline{want: want}).matches(got)
}

func missingMessage(
	rule *auto.AutoRule,
	setting *auto.Setting,
	joined string,
	absent []string,
) string {
	if len(absent) == 1 {
		return fmt.Sprintf(
			"%[1]s: %[2]s doesn't include %[3]s, which tiger's baseline for the "+
				"rule %[4]q needs — add %[3]s to %[2]s%[5]s",
			rule.RuleID, joined, absent[0], rule.Title, reasonSuffix(setting))
	}
	return fmt.Sprintf("%s: %s doesn't include %s, which tiger's baseline needs — add each%s",
		rule.RuleID, joined, strings.Join(absent, ", "), reasonSuffix(setting))
}

func reasonSuffix(setting *auto.Setting) string {
	if setting.Reason == "" {
		return ""
	}
	return " (" + setting.Reason + ")"
}

func (b baseline) missingFrom(got any) []string {
	held := map[string]bool{}
	if listed, ok := got.([]any); ok {
		for _, element := range listed {
			held[identity(element)] = true
		}
	}
	narrowed := map[any]bool{}
	for _, ban := range b.narrowedIn(got) {
		narrowed[ban["pattern"]] = true
	}
	required, ok := b.want.([]any)
	if !ok {
		return nil
	}
	absent := []string{}
	for _, element := range required {
		if held[identity(element)] {
			continue
		}
		if mapped, isBan := element.(map[string]any); isBan && narrowed[mapped["pattern"]] {
			continue
		}
		absent = append(absent, named(element))
	}
	return absent
}

func (b baseline) narrowedIn(got any) []map[string]any {
	required, isWanted := b.want.([]any)
	listed, isListed := got.([]any)
	if !isWanted || !isListed {
		return nil
	}
	everywhere := map[any]bool{}
	for _, element := range required {
		mapped, isBan := element.(map[string]any)
		if _, limited := mapped["pkg"]; isBan && !limited {
			everywhere[mapped["pattern"]] = true
		}
	}
	narrowed := []map[string]any{}
	for _, element := range listed {
		mapped, isBan := element.(map[string]any)
		if _, limited := mapped["pkg"]; isBan && limited && everywhere[mapped["pattern"]] {
			narrowed = append(narrowed, mapped)
		}
	}
	return narrowed
}

func identity(element any) string {
	if mapped, ok := element.(map[string]any); ok {
		if pattern, found := mapped["pattern"]; found {
			return fmt.Sprintf("pattern %v pkg %v", pattern, mapped["pkg"])
		}
	}
	return fmt.Sprint(element)
}

func named(element any) string {
	if mapped, ok := element.(map[string]any); ok {
		if pattern, found := mapped["pattern"]; found {
			if pkg, limited := mapped["pkg"]; limited {
				return fmt.Sprintf("%v limited to pkg %v", pattern, pkg)
			}
			return fmt.Sprint(pattern)
		}
	}
	return fmt.Sprint(element)
}

func disabledLinters(document map[string]any) []string {
	value, _ := lookup(document, []string{auto.SectionLinters, "disable"})
	names, _ := disabledNames(value)
	return names
}

func enabled(document map[string]any, rule *auto.AutoRule) bool {
	names, found := lookup(document, []string{rule.Section, "enable"})
	if found {
		if listed, ok := names.([]any); ok {
			for _, name := range listed {
				if name == rule.Linter {
					return true
				}
			}
		}
	}
	if rule.Section != auto.SectionLinters || !auto.StandardLinter(rule.Linter) {
		return false
	}
	group, found := lookup(document, []string{auto.SectionLinters, "default"})
	return found && group == "standard"
}

func lookup(document map[string]any, path []string) (any, bool) {
	var current any = document
	for _, key := range path {
		mapped, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = mapped[key]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

type matchOp int

const (
	matchLeaf matchOp = iota
	matchAll
	matchAny
)

type matchNode struct {
	op       matchOp
	verdict  bool
	children []*matchNode
}

type matchTask struct {
	want any
	got  any
	node *matchNode
}

type matchState struct {
	work  []matchTask
	nodes []*matchNode
}

func (b baseline) matches(got any) bool {
	root := &matchNode{}
	tree := &matchState{nodes: []*matchNode{root}}
	tree.work = []matchTask{{want: b.want, got: got, node: root}}
	i := 0
	for ; i < len(tree.work) && i < worklist.NodesMax; i++ {
		tree.expand(i)
	}
	assert.Ok(i == len(tree.work), "matches: worklist reached worklist.NodesMax")
	for i := len(tree.nodes) - 1; i >= 0; i-- {
		evalNode(tree.nodes[i])
	}
	return root.verdict
}

func (s *matchState) expand(i int) {
	task := s.work[i]
	switch want := task.want.(type) {
	case []any:
		listed, ok := task.got.([]any)
		if !ok {
			task.node.op = matchLeaf
			return
		}
		if containment(want) {
			s.expandContainment(task, listed)
			return
		}
		if len(want) != len(listed) {
			task.node.op = matchLeaf
			return
		}
		task.node.op = matchAll
		for at, element := range want {
			s.push(matchTask{want: element, got: listed[at], node: s.child(task.node)})
		}
	case map[string]any:
		mapped, ok := task.got.(map[string]any)
		if !ok {
			task.node.op = matchLeaf
			return
		}
		task.node.op = matchAll
		for _, key := range slices.Sorted(maps.Keys(want)) {
			held, found := mapped[key]
			if !found {
				s.child(task.node).op = matchLeaf
				continue
			}
			s.push(matchTask{want: want[key], got: held, node: s.child(task.node)})
		}
	default:
		task.node.op = matchLeaf
		task.node.verdict = (baseline{want: task.want}).scalarEqual(task.got)
	}
}

func (s *matchState) expandContainment(task matchTask, listed []any) {
	want, ok := task.want.([]any)
	if !ok {
		task.node.op = matchLeaf
		return
	}
	task.node.op = matchAll
	for _, element := range want {
		anyOf := s.child(task.node)
		anyOf.op = matchAny
		for _, candidate := range listed {
			s.push(matchTask{want: element, got: candidate, node: s.child(anyOf)})
		}
	}
}

func containment(want []any) bool {
	if len(want) == 0 {
		return false
	}
	_, mapped := want[0].(map[string]any)
	return mapped
}

func (s *matchState) child(parent *matchNode) *matchNode {
	created := &matchNode{}
	parent.children = append(parent.children, created)
	s.nodes = append(s.nodes, created)
	return created
}

func (s *matchState) push(task matchTask) {
	s.work = append(s.work, task)
}

func evalNode(node *matchNode) {
	switch node.op {
	case matchLeaf:
		return
	case matchAll:
		node.verdict = true
		for _, held := range node.children {
			if !held.verdict {
				node.verdict = false
			}
		}
	case matchAny:
		node.verdict = false
		for _, held := range node.children {
			if held.verdict {
				node.verdict = true
			}
		}
	default:
		assert.Unreachable("matchOp: unhandled value")
	}
}

func (b baseline) scalarEqual(got any) bool {
	if wantNumber, ok := asNumber(b.want); ok {
		gotNumber, ok := asNumber(got)
		return ok && wantNumber == gotNumber
	}
	return b.want == got
}

func asNumber(number any) (float64, bool) {
	switch typed := number.(type) {
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case float64:
		return typed, true
	default:
		return 0, false
	}
}

func formatWant(fragment any) string {
	if listed, ok := fragment.([]any); ok && allScalars(listed) {
		names := make([]string, len(listed))
		for i, element := range listed {
			names[i] = fmt.Sprint(element)
		}
		return "[" + strings.Join(names, ", ") + "]"
	}
	rendered, err := yaml.Marshal(fragment)
	if err != nil {
		return fmt.Sprintf("%v", fragment)
	}
	return strings.TrimSpace(string(rendered))
}

func readConfig(dir string) (map[string]any, error) {
	path, found := configPath(dir)
	if !found {
		return nil, fmt.Errorf("no golangci-lint config found in %s (looked for %s)",
			dir, strings.Join(configNames, ", "))
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	document := map[string]any{}
	if err := yaml.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filepath.Base(path), err)
	}
	return document, nil
}

func configPath(dir string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	present := map[string]bool{}
	for _, entry := range entries {
		present[entry.Name()] = true
	}
	for _, name := range configNames {
		if present[name] {
			return filepath.Join(dir, name), true
		}
	}
	return "", false
}

func modulePath(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("reading module path: %w", err)
	}
	for line := range strings.SplitSeq(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if module, found := strings.CutPrefix(trimmed, "module "); found {
			return strings.TrimSpace(module), nil
		}
	}
	return "", errors.New("go.mod has no module line")
}

func allScalars(listed []any) bool {
	for _, element := range listed {
		switch element.(type) {
		case map[string]any, []any:
			return false
		}
	}
	return true
}
