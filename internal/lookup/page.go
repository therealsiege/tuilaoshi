package lookup

import (
	"regexp"
	"strings"
)

// Block is a piece of a page laid out for a screen: a heading, a
// paragraph, a list item or a table row, its Markdown taken out.
type Block struct {
	Kind  string   // "heading", "text", "item", "row" or "header" (a table's first row)
	Level int      // a heading's level, 1 for the title
	Text  string   // the text, without Markdown; a row's cells joined by " · "
	Cells []string // a table row's cells
	Links []string // the pages [[linked]] from the block, by path
}

var (
	wikiLink = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)
	mdLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	emphasis = strings.NewReplacer("**", "", "__", "", "`", "")
	numbered = regexp.MustCompile(`^\d+[.)]\s+`)
	ruleLine = regexp.MustCompile(`^\s*\|?\s*:?-{2,}`)
)

// Blocks lays out a page's Markdown body as blocks. Each [[path]] link
// reads as the title name gives it (the path when name is nil or doesn't
// know it) and is listed in the block's Links, so it can be opened.
func Blocks(body string, name func(path string) string) []Block {
	var out []Block
	var para []string
	inTable := false
	flush := func() {
		if len(para) > 0 {
			out = append(out, inline(Block{Kind: "text"}, strings.Join(para, " "), name))
			para = nil
		}
	}
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "|") {
			inTable = false
		}
		switch {
		case line == "", line == "---", line == "***", strings.HasPrefix(line, "```"):
			flush()
		case strings.HasPrefix(line, "#"):
			flush()
			level := len(line) - len(strings.TrimLeft(line, "#"))
			out = append(out, inline(Block{Kind: "heading", Level: level}, strings.TrimSpace(line[level:]), name))
		case strings.HasPrefix(line, "|"):
			flush()
			if ruleLine.MatchString(line) {
				continue
			}
			b := Block{Kind: "row"}
			if !inTable {
				b.Kind, inTable = "header", true
			}
			var cells []string
			for _, c := range strings.Split(strings.Trim(line, "|"), "|") {
				cb := inline(Block{}, strings.TrimSpace(c), name)
				b.Cells, b.Links = append(b.Cells, cb.Text), append(b.Links, cb.Links...)
				if cb.Text != "" {
					cells = append(cells, cb.Text)
				}
			}
			b.Text = strings.Join(cells, " · ")
			out = append(out, b)
		case strings.HasPrefix(line, "- "), strings.HasPrefix(line, "* "), strings.HasPrefix(line, "+ "):
			flush()
			out = append(out, inline(Block{Kind: "item"}, strings.TrimSpace(line[2:]), name))
		case numbered.MatchString(line):
			flush()
			out = append(out, inline(Block{Kind: "item"}, line, name))
		case strings.HasPrefix(line, ">"):
			flush()
			out = append(out, inline(Block{Kind: "text"}, strings.TrimSpace(strings.TrimLeft(line, ">")), name))
		default:
			para = append(para, line)
		}
	}
	flush()
	return out
}

// inline takes the Markdown out of a block's text and collects its links.
func inline(b Block, text string, name func(string) string) Block {
	text = wikiLink.ReplaceAllStringFunc(text, func(m string) string {
		sub := wikiLink.FindStringSubmatch(m)
		path := strings.TrimSpace(sub[1])
		if !strings.HasSuffix(path, ".md") {
			path += ".md"
		}
		b.Links = append(b.Links, path)
		switch {
		case sub[2] != "":
			return strings.TrimSpace(sub[2])
		case name != nil && name(path) != "":
			return name(path)
		}
		return strings.TrimSuffix(path, ".md")
	})
	text = mdLink.ReplaceAllString(text, "$1")
	b.Text = strings.TrimSpace(emphasis.Replace(text))
	return b
}
