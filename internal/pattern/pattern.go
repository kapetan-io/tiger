// Package pattern holds the pattern collection and the tiger pattern command
// that prints it. A pattern is a directory with a PATTERN.md card (the rules
// it backs, the gap, the bug behind it, the reviewer checklist) and the Go
// files that show the right shape and prove both shapes. The registry
// meta-tests check the cards against the rules.
package pattern

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

const CardFile = "PATTERN.md"

const (
	rulesHeading     = "Rules"
	gapHeading       = "Gap"
	bugHeading       = "Bug"
	checklistHeading = "Checklist"
)

var ruleCode = regexp.MustCompile(`^TS-[A-Z]+[0-9]+$`)

type File struct {
	Path   string
	Source string
	Test   bool
}

type Pattern struct {
	Name      string
	Summary   string
	Rules     []string
	Gap       string
	Bug       string
	Checklist []string
	Files     []File
}

func Load(fsys fs.FS) ([]Pattern, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	loaded := []Pattern{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		each, err := read(fsys, entry.Name())
		if err != nil {
			return nil, err
		}
		loaded = append(loaded, each)
	}
	return loaded, nil
}

func Find(all []Pattern, name string) (Pattern, bool) {
	for i := range all {
		if all[i].Name == name {
			return all[i], true
		}
	}
	return Pattern{}, false
}

func Behind(all []Pattern, code string) []Pattern {
	found := []Pattern{}
	for i := range all {
		for _, backed := range all[i].Rules {
			if backed == code {
				found = append(found, all[i])
			}
		}
	}
	return found
}

func read(fsys fs.FS, name string) (Pattern, error) {
	raw, err := fs.ReadFile(fsys, path.Join(name, CardFile))
	if err != nil {
		return Pattern{}, fmt.Errorf("pattern %s: %w", name, err)
	}
	parsed, err := card{pattern: name, text: string(raw)}.parse()
	if err != nil {
		return Pattern{}, err
	}
	parsed.Name = name
	files, err := goFiles(fsys, name)
	if err != nil {
		return Pattern{}, err
	}
	if len(files) == 0 {
		return Pattern{}, fmt.Errorf("pattern %s: no Go files", name)
	}
	parsed.Files = files
	return parsed, nil
}

func goFiles(fsys fs.FS, name string) ([]File, error) {
	files := []File{}
	err := fs.WalkDir(fsys, name, func(each string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(each, ".go") {
			return err
		}
		source, err := fs.ReadFile(fsys, each)
		if err != nil {
			return err
		}
		files = append(files, File{
			Path:   strings.TrimPrefix(each, name+"/"),
			Source: string(source),
			Test:   strings.HasSuffix(each, "_test.go"),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("pattern %s: %w", name, err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

type card struct {
	pattern string
	text    string
}

func (c card) wrong(format string, args ...any) error {
	return fmt.Errorf("pattern %s: %s: %s", c.pattern, CardFile, fmt.Sprintf(format, args...))
}

func (c card) parse() (Pattern, error) {
	sections := map[string][]string{}
	current := ""
	summary := []string{}
	for _, line := range strings.Split(c.text, "\n") {
		heading, isHeading := strings.CutPrefix(line, "## ")
		switch {
		case isHeading:
			current = strings.TrimSpace(heading)
			sections[current] = []string{}
		case strings.HasPrefix(line, "# "):
		case current == "":
			summary = append(summary, line)
		default:
			sections[current] = append(sections[current], line)
		}
	}
	parsed := Pattern{Summary: strings.TrimSpace(strings.Join(summary, "\n"))}
	if parsed.Summary == "" {
		return Pattern{}, c.wrong("no summary paragraph under the title")
	}
	for _, heading := range []string{rulesHeading, gapHeading, bugHeading, checklistHeading} {
		if strings.TrimSpace(strings.Join(sections[heading], "")) == "" {
			return Pattern{}, c.wrong("section %q is missing or empty", heading)
		}
	}
	parsed.Gap = strings.TrimSpace(strings.Join(sections[gapHeading], "\n"))
	parsed.Bug = strings.TrimSpace(strings.Join(sections[bugHeading], "\n"))
	rulesText := strings.Join(sections[rulesHeading], " ")
	for _, field := range strings.FieldsFunc(rulesText, isSeparator) {
		if !ruleCode.MatchString(field) {
			return Pattern{}, c.wrong("%q in the Rules section is not a rule code", field)
		}
		if slices.Contains(parsed.Rules, field) {
			return Pattern{}, c.wrong("%q is listed twice in the Rules section", field)
		}
		parsed.Rules = append(parsed.Rules, field)
	}
	for _, line := range sections[checklistHeading] {
		trimmed := strings.TrimSpace(line)
		if item, isItem := strings.CutPrefix(trimmed, "- "); isItem {
			parsed.Checklist = append(parsed.Checklist, item)
		} else if trimmed != "" && len(parsed.Checklist) > 0 {
			last := len(parsed.Checklist) - 1
			parsed.Checklist[last] += " " + trimmed
		}
	}
	for _, item := range parsed.Checklist {
		if !strings.HasSuffix(item, "?") {
			return Pattern{}, c.wrong("checklist item %q is not a question", item)
		}
	}
	if len(parsed.Checklist) == 0 {
		return Pattern{}, c.wrong("the Checklist section has no \"- \" items")
	}
	return parsed, nil
}

func isSeparator(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }
