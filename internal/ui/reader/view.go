package reader

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(m.header())
	switch {
	case m.open && m.chapterOpen:
		b.WriteString(m.TextView("  ←→ word · ↑↓ line · enter review it · c sentence card · ctrl+r · esc"))
	case m.open:
		b.WriteString(m.TextView("  ←→ word · ↑↓ line · enter review it tomorrow · c sentence card · esc readings"))
	case m.listening != nil:
		b.WriteString(m.listeningView())
	case m.story:
		b.WriteString(m.viewShelf())
	default:
		b.WriteString(m.viewList())
	}
	return b.String()
}

// header is the title and what couldn't be read or saved, above every view.
func (m Model) header() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Reading 读"))
	b.WriteString("\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if m.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(fmt.Sprintf("  Could not save progress: %v", m.saveErr)))
		b.WriteString("\n\n")
	}
	if m.clipErr != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent("Couldn't play the line: "+m.clipErr.Error(), m.width)))
		b.WriteString("\n\n")
	}
	return b.String()
}

func (m Model) viewList() string {
	var b strings.Builder
	story := ui.UnselectedStyle.Render(m.fitLine(m.storyRow()))
	b.WriteString(story)
	b.WriteString("\n\n")
	if len(m.items) == 0 {
		b.WriteString(ui.MutedStyle.Render("  No readings or episodes yet."))
		b.WriteString("\n")
	}
	foot := m.listFooter()
	first, last := 0, len(m.items)
	// The list gets the rows the header, the wrapped story row and the
	// blank under it, the two "…" lines and the wrapped footer leave
	// (#835, #855).
	used := lipgloss.Height(m.header()) - 1 + lipgloss.Height(story) + 1 + 2 + lipgloss.Height(foot)
	if room := m.height - used; m.height > 0 && room < len(m.items) {
		room = min(max(room, 1), len(m.items)) // at least one row, never more than items
		first = min(max(m.listCursor-room/2, 0), len(m.items)-room)
		last = first + room
	}
	if first > 0 {
		b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  … %d above", first)) + "\n")
	}
	for i := first; i < last; i++ {
		it := m.items[i]
		line := fmt.Sprintf("%s  %s", it.title, ui.MutedStyle.Render(it.tag))
		if i == m.listCursor {
			b.WriteString(ui.SelectedStyle.Render("▸ " + line))
		} else {
			b.WriteString(ui.UnselectedStyle.Render("  " + line))
		}
		b.WriteString("\n")
	}
	if last < len(m.items) {
		b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  … %d below", len(m.items)-last)) + "\n")
	}
	b.WriteString(foot)
	return b.String()
}

// listFooter is the blank line, the note on adding episodes (wrapped to
// the window) and the keys, under the reading list.
func (m Model) listFooter() string {
	var b strings.Builder
	b.WriteString("\n")
	add := "Add your own episodes: .srt or .txt subtitle files in wiki/" + wiki.PrivateEpisodesDir + " (kept private)."
	width := 76
	if m.width > 0 {
		width = min(width, m.width-4)
	}
	b.WriteString(ui.MutedStyle.Render("  " + strings.Join(ui.WrapDisplay(add, width), "\n  ")))
	b.WriteString("\n\n")
	b.WriteString(ui.HelpStyle.Render(m.fitLine("↑↓ choose · enter read · s storyteller · esc back")))
	return b.String()
}

// TextView renders the open text with the selected word's gloss and the
// given help line, for embedding in other screens.
func (m Model) TextView(help string) string {
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render("  " + m.title))
	b.WriteString("\n\n")

	gloss, keys := m.viewGloss(), ui.HelpStyle.Render(help)
	if help != "" {
		keys = ui.HelpStyle.Render(m.fitLine(strings.TrimSpace(help))) // #855
	}
	rows, sel := m.textRows()
	first, last := m.window(len(rows), sel, strings.Count(gloss+keys, "\n"))
	for _, r := range rows[first:last] {
		b.WriteString(r + "\n")
	}
	b.WriteString("\n")
	b.WriteString(ui.Divider(m.dividerWidth()))
	b.WriteString("\n")
	b.WriteString(gloss)
	b.WriteString("\n")
	b.WriteString(keys)
	return b.String()
}

// textRows lays the open text out in screen rows, each text line wrapped
// to the window between words (with its pinyin under it, wrapped too),
// and says which row holds the selected word.
func (m Model) textRows() (rows []string, sel int) {
	width := m.width - 4 // the indent and a margin; 0 or less is unwrapped
	at := place{-1, -1}
	if len(m.words) > 0 {
		at = m.words[m.cursor]
	}
	for li, toks := range m.lines {
		var row strings.Builder
		cols := 0
		for ti, t := range toks {
			w := lipgloss.Width(t.Text)
			if width > 0 && cols > 0 && cols+w > width && !ui.Hangs(t.Text) {
				rows = append(rows, "  "+row.String())
				row.Reset()
				cols = 0
			}
			switch {
			case li == at.line && ti == at.tok:
				sel = len(rows)
				row.WriteString(ui.SelectedStyle.Render(t.Text))
			case t.Word && m.marked[t.Text]:
				row.WriteString(ui.WarningStyle.Render(t.Text))
			default:
				row.WriteString(ui.ChineseStyle.Render(t.Text))
			}
			cols += w
		}
		rows = append(rows, "  "+row.String())
		if m.showPinyin && li < len(m.pinyin) && m.pinyin[li] != "" {
			for _, p := range ui.WrapDisplay(m.pinyin[li], width) {
				rows = append(rows, "  "+ui.Pinyin(p))
			}
		}
	}
	return rows, sel
}

// window picks the rows of n that fit on screen around row sel, under the
// header and over the gloss and keys, whose line breaks are below.
// Embedded in another screen (no height), it shows six.
func (m Model) window(n, sel, below int) (first, last int) {
	room := 6
	if m.height > 0 {
		// the subtitle and a blank, a blank and the divider, a blank and the help
		const around = 6
		room = max(m.height-strings.Count(m.header(), "\n")-below-around, 3)
	}
	if n <= room {
		return 0, n
	}
	first = min(max(sel-room/2, 0), n-room)
	return first, first + room
}

// viewGloss shows the selected word's pinyin and meanings.
func (m Model) viewGloss() string {
	w := m.current()
	if w == "" {
		return ui.MutedStyle.Render("  This text has no words to look up.") + "\n"
	}
	var b strings.Builder
	cards := m.glosses(w)
	fmt.Fprintf(&b, "  %s", ui.ChineseStyle.Render(w))
	if len(cards) == 0 {
		b.WriteString(ui.MutedStyle.Render("  no gloss in the wiki"))
	}
	seen := map[string]bool{}
	for _, c := range cards {
		g := c.Pinyin + "  " + c.English
		if seen[g] {
			continue
		}
		seen[g] = true
		fmt.Fprintf(&b, "\n    %s  %s", ui.Pinyin(c.Pinyin), c.English)
	}
	b.WriteString("\n")
	if en := m.currentEnglish(); en != "" {
		if m.showEnglish {
			b.WriteString(ui.MutedStyle.Render(ui.WrapIndent(en, m.width)) + "\n")
		} else {
			hint := "  e: show this line in English"
			if m.chapterOpen {
				hint = "  e: the chapter in English"
			}
			b.WriteString(ui.MutedStyle.Render(hint) + "\n")
		}
	}
	if m.audio != "" {
		b.WriteString(ui.MutedStyle.Render("  p: hear this line (original audio)") + "\n")
	}
	if !m.showPinyin && m.hasPinyin() {
		b.WriteString(ui.MutedStyle.Render("  y: pinyin under every line") + "\n")
	}
	if m.status != "" {
		b.WriteString(ui.MutedStyle.Render(ui.WrapIndent(m.status, m.width)))
		b.WriteString("\n")
	}
	return b.String()
}

// hasPinyin reports whether any line of the open text has pinyin to show.
func (m Model) hasPinyin() bool {
	for _, p := range m.pinyin {
		if p != "" {
			return true
		}
	}
	return false
}

// dividerWidth is 40 columns, or less so the indented rule fits a narrow
// window (#855).
func (m Model) dividerWidth() int {
	if m.width > 0 {
		return max(1, min(40, m.width-4))
	}
	return 40
}

// fitLine indents a line by two columns, wrapping it only when it is wider
// than the window: wrapping squeezes double spaces (#855).
func (m Model) fitLine(text string) string {
	if line := "  " + text; m.width <= 0 || ansi.StringWidth(line) <= m.width {
		return line
	}
	return ui.WrapIndent(text, m.width)
}
