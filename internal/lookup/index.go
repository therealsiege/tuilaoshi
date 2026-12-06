// Package lookup finds and lays out the wiki's pages, shared by the Mac's
// browser and the phone's Look up: pages sorted by type and level, search
// over titles, pinyin (tones optional), meanings and tags, and a page's
// Markdown as plain blocks for a screen to draw.
package lookup

import (
	"sort"
	"strings"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Entry is one page in the list, with what search matches against.
type Entry struct {
	Page  model.Page
	Icon  string // the page type, as one character
	Title string
	Level string
	Words []Word // the page's word list, searched after its own fields

	key string // lowercased, tone-free text for search
}

// Word is one row of a page's word list.
type Word struct {
	Chinese, Pinyin, English string

	key string
}

// kinds orders page types in the list and labels each with one character.
var kinds = []struct{ typ, icon string }{
	{"reading", "读"}, {"grammar", "文"}, {"vocabulary", "词"}, {"character", "字"},
	{"reference", "参"}, {"session", "记"},
}

func kindRank(typ string) int {
	for i, k := range kinds {
		if k.typ == typ {
			return i
		}
	}
	return len(kinds)
}

// KindIcon is a page type as one character: 文 for grammar, 字 for a character.
func KindIcon(typ string) string {
	if r := kindRank(typ); r < len(kinds) {
		return kinds[r].icon
	}
	return "·"
}

// NewEntry prepares a page for the list and for search.
func NewEntry(p model.Page) Entry {
	title := p.Title
	if title == "" {
		title = p.Path
	}
	text := strings.Join(append([]string{title, p.Path, p.Character, p.Pinyin, p.Meaning, p.Level}, p.Tags...), " ")
	return Entry{Page: p, Icon: KindIcon(p.Type), Title: title, Level: p.Level, key: Fold(text)}
}

// Index sorts pages by type, then HSK level, then title, and prepares
// their search text.
func Index(pages []model.Page) []Entry {
	entries := make([]Entry, 0, len(pages))
	for _, p := range pages {
		entries = append(entries, NewEntry(p))
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if ra, rb := kindRank(a.Page.Type), kindRank(b.Page.Type); ra != rb {
			return ra < rb
		}
		if a.Level != b.Level {
			return levelRank(a.Level) < levelRank(b.Level)
		}
		return a.Title < b.Title
	})
	return entries
}

// WithWords gives each page its word list from the vocabulary cards
// ("page.md#word"), so a word inside a page's table finds the page.
func WithWords(entries []Entry, cards []model.Card) []Entry {
	at := map[string]int{}
	for i, e := range entries {
		at[e.Page.Path] = i
	}
	for _, c := range cards {
		path, _, ok := strings.Cut(c.ID, "#")
		i, found := at[path]
		if !ok || !found || c.Chinese == "" {
			continue
		}
		entries[i].Words = append(entries[i].Words, Word{c.Chinese, c.Pinyin, c.English, Fold(c.Chinese + " " + c.Pinyin + " " + c.English)})
	}
	return entries
}

// levelRank puts HSK1..HSK6 first, then anything else.
func levelRank(level string) string {
	if strings.HasPrefix(level, "HSK") {
		return level
	}
	return "~" + level
}

// Match returns the entries containing every word of the query, best
// first: those where each word is a whole word of the page (书 for "shu"),
// then where it starts one, then where it appears inside one (水 shuǐ).
// Within a rank, entries keep the list order.
func Match(entries []Entry, query string) []int {
	words := strings.Fields(Fold(query))
	var ranked [3][]int
	for i, e := range entries {
		if r := rankAll(e.key, words); r >= 0 {
			ranked[r] = append(ranked[r], i)
		}
	}
	return append(append(ranked[0], ranked[1]...), ranked[2]...)
}

// Hit is a page search found, and the row of its word list that matched
// when the page's own fields didn't.
type Hit struct {
	Entry int
	Word  *Word
}

// Search is Match, then the pages found only by a row of their word list,
// ranked the same way: the character page 书 before the word lists with 书.
func Search(entries []Entry, query string) []Hit {
	var hits []Hit
	found := map[int]bool{}
	for _, i := range Match(entries, query) {
		hits, found[i] = append(hits, Hit{Entry: i}), true
	}
	words := strings.Fields(Fold(query))
	if len(words) == 0 {
		return hits
	}
	var ranked [3][]Hit
	for i, e := range entries {
		if found[i] {
			continue
		}
		best, at := -1, -1
		for j, w := range e.Words {
			if r := rankAll(w.key, words); r >= 0 && (best < 0 || r < best) {
				best, at = r, j
			}
		}
		if best >= 0 {
			ranked[best] = append(ranked[best], Hit{Entry: i, Word: &entries[i].Words[at]})
		}
	}
	return append(hits, append(append(ranked[0], ranked[1]...), ranked[2]...)...)
}

// rankAll is the worst rank of the words in key, or -1 when one is absent.
func rankAll(key string, words []string) int {
	worst := 0
	for _, w := range words {
		r := wordRank(key, w)
		if r < 0 {
			return -1
		}
		worst = max(worst, r)
	}
	return worst
}

// wordRank is 0 when w is a whole word of key, 1 when it starts one, 2 when
// it is only inside one, and -1 when absent.
func wordRank(key, w string) int {
	if !strings.Contains(key, w) {
		return -1
	}
	best := 2
	for _, f := range strings.FieldsFunc(key, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		switch {
		case f == w:
			return 0
		case strings.HasPrefix(f, w):
			best = 1
		}
	}
	return best
}

// toneless maps pinyin vowels with tone marks to plain letters, so "shu"
// finds shū.
var toneless = strings.NewReplacer(
	"ā", "a", "á", "a", "ǎ", "a", "à", "a",
	"ē", "e", "é", "e", "ě", "e", "è", "e",
	"ī", "i", "í", "i", "ǐ", "i", "ì", "i",
	"ō", "o", "ó", "o", "ǒ", "o", "ò", "o",
	"ū", "u", "ú", "u", "ǔ", "u", "ù", "u",
	"ǖ", "v", "ǘ", "v", "ǚ", "v", "ǜ", "v", "ü", "v",
)

// Fold lowercases text and drops tone marks for searching.
func Fold(s string) string { return toneless.Replace(strings.ToLower(s)) }
