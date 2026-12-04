package reader

import (
	"fmt"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Reading 读"))
	b.WriteString("\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if m.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(fmt.Sprintf("  Could not save progress: %v", m.saveErr)))
		b.WriteString("\n\n")
	}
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

func (m Model) viewList() string {
	var b strings.Builder
	b.WriteString(ui.UnselectedStyle.Render("  " + m.storyRow()))
	b.WriteString("\n\n")
	if len(m.items) == 0 {
		b.WriteString(ui.MutedStyle.Render("  No readings or episodes yet."))
		b.WriteString("\n")
	}
	first, last := 0, len(m.items)
	if room := m.height - 13; m.height > 0 && room < len(m.items) {
		room = min(max(room, 3), len(m.items)) // never more rows than items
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
	b.WriteString("\n")
	add := "Add your own episodes: .srt or .txt subtitle files in wiki/" + wiki.PrivateEpisodesDir + " (kept private)."
	width := 76
	if m.width > 0 {
		width = min(width, m.width-4)
	}
	b.WriteString(ui.MutedStyle.Render("  " + strings.Join(ui.WrapDisplay(add, width), "\n  ")))
	b.WriteString("\n\n")
	b.WriteString(ui.HelpStyle.Render("  ↑↓ choose · enter read · s storyteller · esc back"))
	return b.String()
}

// TextView renders the open text with the selected word's gloss and the
// given help line, for embedding in other screens.
func (m Model) TextView(help string) string {
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render("  " + m.title))
	b.WriteString("\n\n")

	first, last := m.window()
	sel := place{-1, -1}
	if len(m.words) > 0 {
		sel = m.words[m.cursor]
	}
	for li := first; li < last; li++ {
		b.WriteString("  ")
		for ti, t := range m.lines[li] {
			switch {
			case li == sel.line && ti == sel.tok:
				b.WriteString(ui.SelectedStyle.Render(t.Text))
			case t.Word && m.marked[t.Text]:
				b.WriteString(ui.WarningStyle.Render(t.Text))
			default:
				b.WriteString(ui.ChineseStyle.Render(t.Text))
			}
		}
		b.WriteString("\n")
		if m.showPinyin && li < len(m.pinyin) && m.pinyin[li] != "" {
			b.WriteString("  " + ui.Pinyin(m.pinyin[li]) + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(ui.Divider(40))
	b.WriteString("\n")
	b.WriteString(m.viewGloss())
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render(help))
	return b.String()
}

// window picks the text lines that fit on screen around the selected word.
func (m Model) window() (first, last int) {
	rows := m.height - 16
	if rows < 6 {
		rows = 6
	}
	if len(m.lines) <= rows {
		return 0, len(m.lines)
	}
	line := 0
	if len(m.words) > 0 {
		line = m.words[m.cursor].line
	}
	first = line - rows/2
	if first < 0 {
		first = 0
	}
	if first+rows > len(m.lines) {
		first = len(m.lines) - rows
	}
	return first, first + rows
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
			b.WriteString(ui.MutedStyle.Render("  "+en) + "\n")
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
		b.WriteString(ui.MutedStyle.Render("  " + m.status))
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
