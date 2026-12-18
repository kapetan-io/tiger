package golangci

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/kapetan-io/tiger/assert"
	"github.com/kapetan-io/tiger/internal/rules/auto"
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
