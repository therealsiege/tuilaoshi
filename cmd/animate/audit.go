package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// draft matches stills that are not finished: originals, discarded tries
// and old versions.
var draft = regexp.MustCompile(`\.(before|try[0-9]+|flared)\.png$`)

// stills lists the finished stills in dir by name, sorted.
func stills(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		if draft.MatchString(f) {
			continue
		}
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".png"))
	}
	sort.Strings(names)
	return names, nil
}

// verdicts reads AUDIT.md and says, for each still it names, whether it
// passed: true for ok, false for still off. The file is a log, so the last
// verdict on a still wins. Verdicts come from bullets ("- NAME: ok",
// "- NAME: repainted: ok" pass; any other "- NAME: ..." is still off) and
// from sections: after a "Now ok" or "Still off" line, every name on it,
// on the unindented lines after it and before the colon of its bullets
// takes that verdict, until the next heading.
//
// A heading (#) ends a section. Only names in known are counted, so prose
// in a section is harmless.
func verdicts(path string, known []string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only
	isKnown := map[string]bool{}
	for _, n := range known {
		isKnown[n] = true
	}
	out := map[string]bool{}
	mark := func(text string, ok bool) {
		for _, w := range strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == ',' || r == ':' || r == '\t' }) {
			if isKnown[w] {
				out[w] = ok
			}
		}
	}
	var section *bool // nil outside a "Now ok" / "Still off" section
	yes, no := true, false
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		switch {
		case strings.HasPrefix(line, "#"):
			section = nil
		case strings.HasPrefix(line, "Now ok"):
			section = &yes
			mark(after(line), true)
		case strings.HasPrefix(line, "Still off"):
			section = &no
			mark(after(line), false)
		case strings.HasPrefix(line, "- "):
			subject, rest, found := strings.Cut(line[2:], ":")
			if !found {
				continue
			}
			if section != nil {
				mark(subject, *section)
				continue
			}
			rest = strings.TrimSpace(rest)
			mark(subject, strings.HasPrefix(rest, "ok") || strings.HasPrefix(rest, "repainted: ok"))
		case section != nil && line != "" && line[0] != ' ':
			// A wrapped list of names after "Now ok (18):".
			if !strings.Contains(line, ". ") {
				mark(line, *section)
			}
		}
	}
	return out, s.Err()
}

// after is the text after a line's first colon.
func after(line string) string {
	_, rest, _ := strings.Cut(line, ":")
	return rest
}
