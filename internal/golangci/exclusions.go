package golangci

import (
	"fmt"
	"maps"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/rules/auto"
	"github.com/kapetan-io/tiger/internal/worklist"
)

var coveringEntryKeys = []string{"linters", "path", "text"}

func isExclusionRules(setting *auto.Setting) bool {
	return slices.Equal(setting.Path, auto.ExclusionRulesPath())
}

func missingExclusions(
	document map[string]any,
	rule *auto.AutoRule,
	setting *auto.Setting,
) []Finding {
	wanted, isList := setting.Want.([]any)
	assert.Ok(isList, "uncovered: an exclusion setting wants a list of entries")
	got, found := lookup(document, setting.Path)
	entries, isEntries := got.([]any)
	if !found || !isEntries {
		entries = nil
	}
	joined := strings.Join(setting.Path, ".")
	findings := []Finding{}
	for _, element := range wanted {
		exclusion, isEntry := element.(map[string]any)
		assert.Ok(isEntry, "uncovered: an exclusion setting wants entries of keys")
		if slices.ContainsFunc(entries, func(entry any) bool { return covers(entry, exclusion) }) {
			continue
		}
		findings = append(findings, Finding{
			RuleID: rule.RuleID,
			Linter: rule.Linter,
			Message: fmt.Sprintf(
				"%[1]s: %[2]s doesn't exclude %[3]s, which tiger's baseline for the rule %[4]q "+
					"needs — copy it from tiger golangci --print%[5]s",
				rule.RuleID, joined, describeExclusion(rule, exclusion), rule.Title,
				reasonSuffix(setting)),
		})
	}
	return findings
}

func covers(entry any, exclusion map[string]any) bool {
	held, isEntry := entry.(map[string]any)
	if !isEntry {
		return false
	}
	for _, key := range slices.Sorted(maps.Keys(held)) {
		if !slices.Contains(coveringEntryKeys, key) {
			return false
		}
	}
	text, wantsText := exclusion["text"]
	heldText, holdsText := held["text"]
	if wantsText != holdsText || heldText != text || held["path"] != exclusion["path"] {
		return false
	}
	linters, isList := held["linters"].([]any)
	if !isList {
		return false
	}
	for _, linter := range lintersOf(exclusion) {
		if !slices.Contains(linters, any(linter)) {
			return false
		}
	}
	return true
}

func lintersOf(exclusion map[string]any) []string {
	listed, isList := exclusion["linters"].([]any)
	assert.Ok(isList, "lintersOf: an exclusion entry lists its linters")
	names := make([]string, len(listed))
	for i, linter := range listed {
		names[i] = fmt.Sprint(linter)
	}
	return names
}

func describeExclusion(rule *auto.AutoRule, exclusion map[string]any) string {
	described := fmt.Sprintf("%s for %v", strings.Join(lintersOf(exclusion), ", "),
		exclusion["path"])
	text, found := exclusion["text"]
	switch {
	case !found:
		return described
	case text == regexp.QuoteMeta(rule.RuleID+"."):
		return described + " by this rule's code"
	default:
		return described + fmt.Sprintf(" with text %v", text)
	}
}

var narrowingKeys = []string{"path", "text", "source"}

func blanketExclusions(document map[string]any, disabled []string) []Finding {
	got, found := lookup(document, auto.ExclusionRulesPath())
	entries, isList := got.([]any)
	if !found || !isList {
		return nil
	}
	enforced := enforcedLinters(disabled)
	findings := []Finding{}
	for _, element := range entries {
		entry, isEntry := element.(map[string]any)
		if !isEntry || narrowed(entry) {
			continue
		}
		names, _ := disabledNames(entry["linters"])
		hasLinters := len(names) > 0
		named := []string{}
		for _, name := range names {
			if slices.Contains(enforced, strings.TrimSpace(name)) {
				named = append(named, strings.TrimSpace(name))
			}
		}
		if hasLinters && len(named) == 0 {
			continue
		}
		message := lintersMessage(entry, named)
		if !hasLinters {
			message = everyLinterMessage(entry)
		}
		if key := brokenPattern(entry); key != "" {
			message = brokenPatternMessage(entry, key)
		}
		findings = append(findings, Finding{Message: message})
	}
	return findings
}

func enforcedLinters(disabled []string) []string {
	linters := []string{}
	for _, rule := range enforcedRules(disabled) {
		if rule.Section == auto.SectionLinters && !slices.Contains(linters, rule.Linter) {
			linters = append(linters, rule.Linter)
		}
	}
	return linters
}

func narrowed(entry map[string]any) bool {
	if brokenPattern(entry) != "" {
		return false
	}
	for _, key := range narrowingKeys {
		pattern, isText := entry[key].(string)
		if isText && holdsLiteral(pattern) {
			return true
		}
	}
	return false
}

func brokenPattern(entry map[string]any) string {
	for _, key := range narrowingKeys {
		pattern, isText := entry[key].(string)
		if _, err := syntax.Parse(pattern, syntax.Perl); isText && err != nil {
			return key
		}
	}
	return ""
}

func brokenPatternMessage(entry map[string]any, key string) string {
	return fmt.Sprintf("%s holds %s, whose %s isn't a regular expression golangci-lint can "+
		"compile — fix the pattern", strings.Join(auto.ExclusionRulesPath(), "."), inline(entry),
		key)
}

func holdsLiteral(pattern string) bool {
	parsed, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return false
	}
	work := []*syntax.Regexp{parsed}
	i := 0
	for ; i < len(work) && i < worklist.NodesMax; i++ {
		if work[i].Op == syntax.OpLiteral {
			return true
		}
		work = append(work, work[i].Sub...)
	}
	assert.Ok(i == len(work), "holdsLiteral: worklist reached worklist.NodesMax")
	return false
}

func everyLinterMessage(entry map[string]any) string {
	return fmt.Sprintf("%s holds %s, which names no linter, so it waives every linter "+
		"with no path, text or source that holds a literal character — narrow its path, text "+
		"or source to the files or lines it waives", strings.Join(auto.ExclusionRulesPath(), "."),
		inline(entry))
}

func lintersMessage(entry map[string]any, named []string) string {
	linters := strings.Join(named, ", ")
	return fmt.Sprintf("%s holds %s, which waives %s with no path, text or source that holds "+
		"a literal character — narrow its path, text or source to the files or lines it "+
		"waives, or list %s under linters.disable", strings.Join(auto.ExclusionRulesPath(), "."),
		inline(entry), linters, linters)
}

func inline(entry map[string]any) string {
	fields := []string{}
	for _, key := range slices.Sorted(maps.Keys(entry)) {
		fields = append(fields, key+": "+strings.ReplaceAll(formatWant(entry[key]), "\n", " "))
	}
	return "{" + strings.Join(fields, ", ") + "}"
}
