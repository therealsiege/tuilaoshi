package mobile

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/lookup"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/radical"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Look up on the phone: the Mac browser's search over the wiki's pages
// (lookup.Search, which also finds a word inside a page's word list), and
// a page laid out in blocks, its Chinese split into words with pinyin.

// lookupLimit is how many pages a search lists.
const lookupLimit = 60

type lookupHit struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	Icon    string `json:"icon"`
	Level   string `json:"level"`
	Pinyin  string `json:"pinyin,omitempty"`
	Meaning string `json:"meaning,omitempty"`
	Word    string `json:"word,omitempty"` // the row of the page's word list that matched
}

// entries is the wiki's pages, indexed with their word lists once.
func (c *Core) entries() ([]lookup.Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lookup != nil {
		return c.lookup, nil
	}
	pages, err := c.store.ListPages()
	if err != nil {
		return nil, err
	}
	cards, err := c.store.DrillableCards()
	if err != nil {
		return nil, err
	}
	c.lookup = lookup.WithWords(lookup.Index(pages), cards)
	return c.lookup, nil
}

// LookUp searches the wiki's pages by Chinese, pinyin with or without
// tones, or English, as the Mac's browser does, and returns JSON (total,
// pages): the best first, up to 60.
func (c *Core) LookUp(query string) (string, error) {
	entries, err := c.entries()
	if err != nil {
		return "", err
	}
	out := struct {
		Total int         `json:"total"`
		Pages []lookupHit `json:"pages"`
	}{Pages: []lookupHit{}}
	if strings.TrimSpace(query) != "" {
		hits := lookup.Search(entries, query)
		out.Total = len(hits)
		for _, h := range hits[:min(len(hits), lookupLimit)] {
			e := entries[h.Entry]
			hit := lookupHit{Path: e.Page.Path, Title: e.Title, Icon: e.Icon, Level: e.Level, Pinyin: e.Page.Pinyin, Meaning: e.Page.Meaning}
			if h.Word != nil {
				hit.Word = strings.TrimSpace(h.Word.Chinese + " " + h.Word.Pinyin + " " + h.Word.English)
			}
			out.Pages = append(out.Pages, hit)
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

type pageLink struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

type pageBlock struct {
	Kind   string     `json:"kind"`
	Level  int        `json:"level,omitempty"`
	Tokens []token    `json:"tokens"`
	Links  []pageLink `json:"links,omitempty"`
}

// WikiPage opens a page for reading as JSON (path, title, type, level,
// blocks): headings, paragraphs, list items and table rows, each split
// into tokens with pinyin over its Chinese words and English left as it
// is, and the pages it links to.
func (c *Core) WikiPage(path string) (string, error) {
	p, err := c.store.ReadPage(path)
	if err != nil {
		return "", err
	}
	entries, err := c.entries()
	if err != nil {
		return "", err
	}
	titles := map[string]string{}
	for _, e := range entries {
		titles[e.Page.Path] = e.Title
	}
	gloss, err := c.glosser(wiki.ReadingVocab(p), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	blocks := []pageBlock{}
	for _, b := range lookup.Blocks(p.Body, func(path string) string { return titles[path] }) {
		pb := pageBlock{Kind: b.Kind, Level: b.Level, Tokens: flow(gloss(b.Text, ""))}
		for _, l := range b.Links {
			if t, ok := titles[l]; ok {
				pb.Links = append(pb.Links, pageLink{l, t})
			}
		}
		blocks = append(blocks, pb)
	}
	title := p.Title
	if title == "" {
		title = p.Path
	}
	data, err := json.Marshal(map[string]any{"path": p.Path, "title": title, "type": p.Type, "level": p.Level, "blocks": blocks})
	return string(data), err
}

// flow splits the text between words at its spaces, so a line of English
// wraps a word at a time beside the Chinese.
func flow(toks []token) []token {
	out := []token{}
	for _, t := range toks {
		if t.Word {
			out = append(out, t)
			continue
		}
		start := 0
		rs := []rune(t.Text)
		for i, r := range rs {
			if unicode.IsSpace(r) && (i+1 == len(rs) || !unicode.IsSpace(rs[i+1])) {
				out = append(out, token{Text: string(rs[start : i+1])})
				start = i + 1
			}
		}
		if start < len(rs) {
			out = append(out, token{Text: string(rs[start:])})
		}
	}
	return out
}

type radicalChar struct {
	Char    string         `json:"char"`
	Pinyin  string         `json:"pinyin,omitempty"`
	English string         `json:"english,omitempty"`
	Story   string         `json:"story,omitempty"` // the mnemonic, where the game has one
	Parts   []radical.Part `json:"parts,omitempty"`
	Page    string         `json:"page,omitempty"` // its character page, for Look up
}

type radicalFamily struct {
	Radical  string        `json:"radical"`
	Name     string        `json:"name"`
	Chinese  string        `json:"chinese"`
	Strokes  int           `json:"strokes"`
	Examples []radicalChar `json:"examples"`
}

// Radicals is the Mac's radical families as JSON: each radical, its
// meaning, name and strokes, and the characters built from it with their
// pinyin, meaning, mnemonic story and character page where there is one.
func (c *Core) Radicals() (string, error) {
	entries, err := c.entries()
	if err != nil {
		return "", err
	}
	pages := map[string]string{}
	for _, e := range entries {
		if e.Page.Type == "character" && e.Page.Character != "" && pages[e.Page.Character] == "" {
			pages[e.Page.Character] = e.Page.Path
		}
	}
	gloss, err := c.glosser(nil, pinyin.NewDict())
	if err != nil {
		return "", err
	}
	out := []radicalFamily{}
	for _, g := range radical.Groups() {
		f := radicalFamily{Radical: g.Radical, Name: g.Name, Chinese: g.Chinese, Strokes: g.Strokes}
		for _, ch := range g.Examples {
			rc := radicalChar{Char: ch, Page: pages[ch]}
			if toks := gloss(ch, ""); len(toks) == 1 {
				rc.Pinyin, rc.English = toks[0].Pinyin, toks[0].English
			}
			rc.Story, rc.Parts = radical.Mnemonic(ch)
			f.Examples = append(f.Examples, rc)
		}
		out = append(out, f)
	}
	data, err := json.Marshal(out)
	return string(data), err
}
