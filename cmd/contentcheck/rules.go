package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// checker walks one file's YAML, gathering findings, and the mappings at
// each path (with list indices dropped, so all the items of a list are
// one group) for the checks that compare an item with its siblings.
type checker struct {
	file     string
	out      []finding
	groups   map[string][]*yaml.Node
	patterns []string           // groups' keys in the order first seen
	parent   map[*yaml.Node]int // each list item's list, by the list's line
}

func (c *checker) add(n *yaml.Node, kind, format string, args ...any) {
	c.out = append(c.out, finding{c.file, n.Line, kind, fmt.Sprintf(format, args...)})
}

// scoped are the lists whose ids need only be unique within the list they
// are in, not across the file: an errand's points are looked up in their
// errand. Every other id is unique across its file (QuestByID searches
// all the towns).
var scoped = map[string]bool{"errands.yaml [].points[]": true}

// bare are the keys that give a whole item's English or pinyin.
var bare = map[string]bool{"english": true, "translation": true, "pinyin": true, "en": true, "meaning": true}

// companion reports whether key holds the English or pinyin of another.
func companion(key string) bool {
	return bare[key] || strings.HasSuffix(key, "_english") || strings.HasSuffix(key, "_pinyin") ||
		strings.HasPrefix(key, "english_")
}

// isChinese reports whether s is a Chinese line rather than English that
// quotes a few characters: it starts with a character, or characters
// outnumber a third of its Latin letters.
func isChinese(s string) bool {
	han, latin, first := 0, 0, rune(0)
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r):
			han++
		case r < unicode.MaxASCII && unicode.IsLetter(r):
			latin++
		default:
			continue
		}
		if first == 0 {
			first = r
		}
	}
	return han > 0 && (han*3 >= latin || unicode.Is(unicode.Han, first))
}

func (c *checker) walk(n *yaml.Node, pattern string) {
	switch n.Kind {
	case yaml.DocumentNode:
		for _, ch := range n.Content {
			c.walk(ch, pattern)
		}
	case yaml.SequenceNode:
		for _, ch := range n.Content {
			c.parent[ch] = n.Line
			c.walk(ch, pattern+"[]")
		}
	case yaml.ScalarNode:
		c.traditional(n)
	case yaml.MappingNode:
		if _, seen := c.groups[pattern]; !seen {
			c.patterns = append(c.patterns, pattern)
		}
		c.groups[pattern] = append(c.groups[pattern], n)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i].Value, n.Content[i+1]
			if v.Kind == yaml.ScalarNode && (k == "pinyin" || strings.HasSuffix(k, "_pinyin")) {
				c.pinyin(v, chineseFor(n, k))
			}
			c.parallel(n, k, v)
			c.walk(v, pattern+"."+k)
		}
	}
}

// field gives a mapping's value for key, or nil.
func field(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func filled(n *yaml.Node) bool {
	return n != nil && (n.Kind != yaml.ScalarNode || strings.TrimSpace(n.Value) != "")
}

// chineseLines gives the keys of a mapping's Chinese lines.
func chineseLines(m *yaml.Node) []string {
	var keys []string
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i].Value, m.Content[i+1]
		if !companion(k) && v.Kind == yaml.ScalarNode && isChinese(v.Value) {
			keys = append(keys, k)
		}
	}
	return keys
}

// chineseFor gives the Chinese a pinyin field may spell: K for K_pinyin,
// else every Chinese line of the mapping.
func chineseFor(m *yaml.Node, key string) []string {
	if base, ok := strings.CutSuffix(key, "_pinyin"); ok {
		if v := field(m, base); v != nil && v.Kind == yaml.ScalarNode {
			return []string{v.Value}
		}
		return nil
	}
	var out []string
	for _, k := range chineseLines(m) {
		out = append(out, field(m, k).Value)
	}
	return out
}

// parallel checks that a list of Chinese and its English list (choices
// and english_choices, facts and facts_english) are the same length.
func (c *checker) parallel(m *yaml.Node, k string, v *yaml.Node) {
	if v.Kind != yaml.SequenceNode || companion(k) {
		return
	}
	en := field(m, k+"_english")
	if en == nil {
		en = field(m, "english_"+k)
	}
	if en == nil || en.Kind != yaml.SequenceNode {
		return
	}
	if len(en.Content) != len(v.Content) {
		c.add(v, "english", "%s has %d items but its English list %d", k, len(v.Content), len(en.Content))
	}
}

// checkGroups compares each item of a list with its siblings: a Chinese
// line K needs K_english when another item gives one, an item with
// Chinese needs the english, pinyin or translation the others have, and
// ids are unique among the items.
func (c *checker) checkGroups() {
	for _, p := range c.patterns {
		items := c.groups[p]
		has := map[string]bool{}
		for _, m := range items {
			for i := 0; i+1 < len(m.Content); i += 2 {
				if filled(m.Content[i+1]) {
					has[m.Content[i].Value] = true
				}
			}
		}
		ids := map[string]int{}
		for _, m := range items {
			lines := chineseLines(m)
			for _, k := range lines {
				for _, suffix := range []string{"_english", "_pinyin"} {
					if has[k+suffix] && !filled(field(m, k+suffix)) {
						c.add(m, kindOf(suffix), "%s has no %s%s", k, k, suffix)
					}
				}
			}
			if len(lines) > 0 {
				for _, b := range sortedKeys(bare) {
					if has[b] && !filled(field(m, b)) {
						c.add(m, kindOf(b), "%s has no %s, which the other items of %s give", strings.Join(lines, ", "), b, label(p))
					}
				}
			}
			if id := field(m, "id"); id != nil && id.Kind == yaml.ScalarNode {
				key := id.Value
				if scoped[c.file+" "+p] {
					key = fmt.Sprint(c.parent[m], " ", key)
				}
				if line, dup := ids[key]; dup {
					c.add(id, "id", "id %q is used twice in %s (first at line %d)", id.Value, label(p), line)
				} else {
					ids[key] = id.Line
				}
			}
		}
	}
}

func kindOf(key string) string {
	if strings.Contains(key, "pinyin") {
		return "pinyin"
	}
	return "english"
}

func label(pattern string) string {
	if pattern == "" {
		return "the file"
	}
	return strings.TrimPrefix(pattern, ".")
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// traditionalOf maps each traditional character to its simplified form.
var traditionalOf = func() map[rune]rune {
	rs := []rune(traditionalPairs)
	m := make(map[rune]rune, len(rs)/2)
	for i := 0; i+1 < len(rs); i += 2 {
		m[rs[i]] = rs[i+1]
	}
	return m
}()

// traditional reports the traditional characters in a scalar.
func (c *checker) traditional(n *yaml.Node) {
	var found []string
	for _, r := range n.Value {
		if s, ok := traditionalOf[r]; ok {
			found = append(found, string(r)+"→"+string(s))
		}
	}
	if len(found) > 0 {
		c.add(n, "traditional", "%s in %q", strings.Join(found, " "), n.Value)
	}
}
