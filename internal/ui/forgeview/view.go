package forgeview

import (
	"fmt"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("字炉 Character Forge") + "\n")
	b.WriteString(ui.MutedStyle.Render("  Forge a character you're learning from its written parts.") + "\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if m.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent("Could not save the forge: "+m.saveErr.Error()+" (enter or esc tries again)", m.width)) + "\n\n")
	}
	switch m.state {
	case stateLoading:
		b.WriteString(ui.MutedStyle.Render("  The forge heats up… (looking up new characters' parts)") + "\n")
	case stateEmpty:
		b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Nothing to forge: no characters under review with known parts.", m.width)) + "\n")
		b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("New characters' parts come from Claude (needs ANTHROPIC_API_KEY).", m.width)) + "\n")
	case stateForging, stateResult:
		b.WriteString(m.puzzleView())
	}
	if m.note != "" {
		b.WriteString("\n" + ui.WarningStyle.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	help := "  esc back to camp"
	switch m.state {
	case stateForging:
		help = "  1-8 pick a part · backspace undo · enter forge · esc back"
	case stateResult:
		help = "  enter next character · esc back (saves what you forged)"
	}
	b.WriteString("\n" + ui.HelpStyle.Render(help))
	return b.String()
}

func (m Model) puzzleView() string {
	r := &m.round
	c := r.Card()
	var b strings.Builder
	fmt.Fprintf(&b, "  %s  %s   %s\n\n", ui.MutedStyle.Render(fmt.Sprintf("%d/%d", r.Cur+1, len(r.Queue))),
		ui.Pinyin(c.Pinyin), c.English)
	parts := r.Parts()
	var slots []string
	for i := range parts {
		if i < len(r.Picked) {
			slots = append(slots, ui.ChineseStyle.Render(r.Tray[r.Picked[i]]))
		} else {
			slots = append(slots, ui.MutedStyle.Render("□"))
		}
	}
	extra := ""
	if len(r.Picked) > len(parts) {
		extra = ui.ErrorStyle.Render(fmt.Sprintf("  (+%d too many)", len(r.Picked)-len(parts)))
	}
	b.WriteString("  Parts: " + strings.Join(slots, " + ") + extra + "\n\n")
	var tray []string
	for i, p := range r.Tray {
		tray = append(tray, fmt.Sprintf("%d %s", i+1, ui.ChineseStyle.Render(p)))
	}
	b.WriteString("  " + strings.Join(tray, "   ") + "\n")
	if m.state != stateResult {
		return b.String()
	}
	b.WriteString("\n")
	if r.Right {
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  Forged! %s = %s", c.Chinese, strings.Join(parts, " + "))) + "\n")
		if mat := journey.MaterialByID(r.Earned()); mat != nil {
			b.WriteString(ui.SuccessStyle.Render("  The forge leaves a "+mat.Name+" "+mat.English) + "\n")
		}
	} else {
		b.WriteString(ui.WarningStyle.Render(fmt.Sprintf("  It cracks. %s is %s", c.Chinese, strings.Join(parts, " + "))) + "\n")
	}
	if rad := r.Radicals[c.Chinese]; rad != "" {
		b.WriteString(ui.MutedStyle.Render("  radical "+rad) + "\n")
	}
	return b.String()
}
