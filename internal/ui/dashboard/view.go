package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// menuColumnWidth is the width of one menu group; groups sit side by side
// when the terminal fits all three.
const menuColumnWidth = 28

// View shows, top to bottom: today's numbers, one suggested next step, the
// menu grouped by purpose, and where the journey stands.
func (m Model) View() string {
	if m.gazetteOpen && m.gazette != nil {
		return m.gazetteView()
	}
	if m.reading && m.letter != nil {
		return m.letterView()
	}
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("  营地 Camp"))
	b.WriteString(ui.MutedStyle.Render("  study by the fire, then back on the road (esc)"))
	b.WriteString("\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if m.unsaved != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent("Could not save progress: "+m.unsaved.Error(), m.width)) + "\n\n")
	}

	if m.compact() {
		b.WriteString(m.renderCompact())
	} else {
		b.WriteString(m.renderToday())
		b.WriteString("\n\n")
		b.WriteString(m.renderStartHere())
		b.WriteString("\n\n")
		b.WriteString(m.renderMenu())
		b.WriteString("\n\n")
		b.WriteString(m.renderJourney())
		b.WriteString("\n")
	}

	if m.note != "" {
		b.WriteString(ui.WarningStyle.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	footer := []string{"? help", "esc back on the road", "T journeys", "q quit"}
	if m.tts != nil && m.tts.Available() && !m.compact() {
		footer = append(footer, "audio on ("+m.tts.ChineseVoice().Name+" / "+m.tts.EnglishVoice().Name+")")
	}
	b.WriteString(ui.MutedStyle.Render(pack(footer, m.width)))
	return b.String()
}

// compactRows is the terminal height below which camp folds into its
// short layout; the full one needs about 32 rows.
const compactRows = 32

// compact reports whether camp should use its short layout.
func (m Model) compact() bool { return m.height > 0 && m.height < compactRows }

// renderCompact is camp in about fifteen lines: today and the purse, one
// line each for bounties and the week's events, the next step, the menu as
// wrapped keys, and the journey.
func (m Model) renderCompact() string {
	var b strings.Builder
	b.WriteString(strings.SplitN(m.renderToday(), "\n", 2)[0] + "\n")
	purse := fmt.Sprintf("%s 铜钱 · %s 元宝", thousands(m.wallet.Tongqian), thousands(m.wallet.Yuanbao))
	done := 0
	for _, bt := range m.bounties {
		if bt.Done {
			done++
		}
	}
	b.WriteString("  " + ui.SubtitleStyle.Render("Purse") + "  " + ui.WarningStyle.Render(purse) +
		ui.MutedStyle.Render(fmt.Sprintf(" · bounties %d/%d", done, len(m.bounties))) + "\n")
	week := []string{}
	if o, on, ok := journey.FestivalNow(m.now()); ok {
		if on {
			week = append(week, ui.WarningStyle.Render(o.Name+"快乐！")+" (y)")
		} else {
			week = append(week, fmt.Sprintf("%s in %d days", o.Name, o.DaysUntil(m.now())))
		}
	}
	if t, _ := journey.TermOn(m.now()); t.Name != "" {
		week = append(week, "节气 "+t.Name)
	}
	if m.letter != nil && !m.letter.Read {
		week = append(week, ui.WarningStyle.Render("来信 a letter (n)"))
	}
	if m.missed >= journey.InnerDemonWakes {
		week = append(week, ui.ErrorStyle.Render("心魔 wakes (m)"))
	} else {
		week = append(week, fmt.Sprintf("心魔 %d/%d", m.missed, journey.InnerDemonWakes))
	}
	b.WriteString("  " + ui.MutedStyle.Render(strings.Join(week, " · ")) + "\n\n")
	b.WriteString(m.renderStartHere() + "\n\n")
	var keys []string
	for _, g := range ui.DashboardMenu {
		for _, it := range g.Items {
			keys = append(keys, ui.ChineseStyle.Render(it.Key)+" "+it.Label)
		}
	}
	width := m.width - 4
	if width <= 0 {
		width = 76
	}
	line := ""
	for _, k := range keys {
		if line != "" && lipgloss.Width(line)+3+lipgloss.Width(k) > width {
			b.WriteString("  " + line + "\n")
			line = ""
		}
		if line != "" {
			line += ui.MutedStyle.Render(" · ")
		}
		line += k
	}
	b.WriteString("  " + line + "\n\n")
	st := m.journeyState
	fmt.Fprintf(&b, "  %s  Level %d · %s · Tribulation %d %s\n", ui.SubtitleStyle.Render("Journey"),
		st.Level.N, ui.ChineseStyle.Render(st.Rank.Name), st.Progress.Tribulation, st.Progress.Location)
	return b.String()
}

// renderToday is one line: what was done today and what is waiting.
func (m Model) renderToday() string {
	parts := []string{fmt.Sprintf("%d reviewed", m.daily.CardsReviewed)}
	if m.daily.CardsReviewed > 0 {
		parts = append(parts, fmt.Sprintf("%.0f%% right", float64(m.daily.Correct)/float64(m.daily.CardsReviewed)*100))
	}
	if m.streak > 0 {
		parts = append(parts, fmt.Sprintf("%d-day streak", m.streak))
	}
	due := ui.SuccessStyle.Render("nothing due")
	if m.due > 0 {
		due = ui.WarningStyle.Render(thousands(m.due) + " due")
		if n := m.newToday.Left; n > 0 {
			due += ui.WarningStyle.Render(fmt.Sprintf(" (%d new)", n))
		}
	}
	today := "  " + ui.SubtitleStyle.Render("Today") + "  " + strings.Join(parts, " · ") + " · " + due + "\n"
	if m.newToday.Left == 0 && m.newToday.Waiting > 0 && m.newToday.Learned > 0 {
		today += ui.MutedStyle.Render(fmt.Sprintf("         Today's %d new words are learned. + studies %d more ahead.", m.newToday.Learned, wiki.StudyAheadStep)) + "\n"
	}
	if m.newWords > 0 {
		today += ui.SuccessStyle.Render(fmt.Sprintf("         +%d new words from your frequency list joined your reviews", m.newWords)) + "\n"
	} else if m.paused != "" {
		today += ui.MutedStyle.Render("         New words wait: "+m.paused+". Review to bring them back.") + "\n"
	}
	return today + m.renderPurse()
}

// renderPurse shows the coins saved, and how far today is from the daily bonus.
func (m Model) renderPurse() string {
	purse := "  " + ui.SubtitleStyle.Render("Purse") + "  " +
		ui.WarningStyle.Render(fmt.Sprintf("%s 铜钱 · %s 元宝", thousands(m.wallet.Tongqian), thousands(m.wallet.Yuanbao)))
	if left := wiki.DailyGoal - m.daily.CardsReviewed; left > 0 {
		bonus := fmt.Sprintf("%d more %s today for the daily bonus", left, plural(left, "answer", "answers"))
		if m.width > 0 && lipgloss.Width(purse)+3+lipgloss.Width(bonus) > m.width {
			purse += "\n" + ui.MutedStyle.Render(hang(bonus, 9, m.width)) // under the coins
		} else {
			purse += ui.MutedStyle.Render("   " + bonus)
		}
	}
	return purse + "\n" + m.renderBounties()
}

// renderBounties lists today's bounties with progress, one per line.
func (m Model) renderBounties() string {
	var b strings.Builder
	for i, bt := range m.bounties {
		label := "        "
		if i == 0 {
			label = ui.SubtitleStyle.Render("Bounties")
		}
		status := ui.MutedStyle.Render(fmt.Sprintf("%d/%d", bt.Have, bt.Target))
		if bt.Done {
			status = ui.SuccessStyle.Render("✓")
		}
		// The text hangs under itself, the pay kept whole at its end.
		indent := 12 + lipgloss.Width(status) + 1
		pay := fmt.Sprintf("+%d 铜钱", bt.Pay)
		lines := []string{bt.Text}
		room := m.width - indent - 1
		if m.width > 0 {
			lines = ui.WrapDisplay(bt.Text, max(room, 16))
		}
		if last := lines[len(lines)-1]; m.width <= 0 || lipgloss.Width(last)+1+lipgloss.Width(pay) <= room {
			lines[len(lines)-1] = last + " " + ui.MutedStyle.Render(pay)
		} else {
			lines = append(lines, ui.MutedStyle.Render(pay))
		}
		fmt.Fprintf(&b, "  %s  %s %s\n", label, status, strings.Join(lines, "\n"+strings.Repeat(" ", indent)))
	}
	parts := []string{"all three earn a streak shield"}
	if m.shields > 0 {
		parts = append(parts, fmt.Sprintf("%d %s held", m.shields, plural(m.shields, "shield", "shields")))
	}
	switch {
	case m.rest.Today:
		parts = append(parts, "incense burns: a rest day")
	case m.rest.Taken == "":
		parts = append(parts, "rest with incense (i)")
	}
	// The note's parts go on under it when the window is too narrow for them.
	lines := []string{parts[0]}
	for _, p := range parts[1:] {
		if last := lines[len(lines)-1]; m.width <= 0 || 12+lipgloss.Width(last+" · "+p) <= m.width {
			lines[len(lines)-1] = last + " · " + p
		} else {
			lines = append(lines, p)
		}
	}
	for i, l := range lines {
		lines[i] = ui.MutedStyle.Render(l)
	}
	note := strings.Join(lines, "\n            ")
	return b.String() + "            " + note + m.renderFestival() + m.renderTerm() + m.renderInnerDemon() + m.renderLetterLine()
}

// weatherNote says what a term's weather does on the road.
var weatherNote = map[string]string{
	"cold": "cold: the party eats more",
	"heat": "hot: the party drinks more",
	"rain": "rain fills the gourds",
}

// renderTerm is the solar term (节气) in effect, and its weather on the road.
func (m Model) renderTerm() string {
	t, starts := journey.TermOn(m.now())
	if t.Name == "" {
		return ""
	}
	name := t.Name
	if starts {
		name = "今日" + t.Name
	}
	rest := t.Text
	if w := weatherNote[t.Weather]; w != "" {
		rest += " · " + w
	}
	// The name and English lead the first line; a word as wide stands in
	// for them while the rest wraps, muted, under the indent.
	head := ui.ChineseStyle.Render(name) + " " + t.English
	stand := strings.Repeat("x", lipgloss.Width(head))
	lines := m.wrapUnder(stand+" "+rest, termIndent)
	first := strings.TrimPrefix(lines[0], stand)
	out := "\n  " + ui.SubtitleStyle.Render("节气") + "      " + head + ui.MutedStyle.Render(first)
	for _, l := range lines[1:] {
		out += "\n" + strings.Repeat(" ", termIndent) + ui.MutedStyle.Render(l)
	}
	return out
}

// termIndent is where the solar term's text starts: two spaces, 节气 and
// six spaces.
const termIndent = 12

// wrapUnder wraps text to the room left in the window after indent
// columns, or to 76 columns in a window of unknown width.
func (m Model) wrapUnder(text string, indent int) []string {
	width := 76
	if m.width > 0 {
		width = max(m.width-indent-2, 10)
	}
	return ui.WrapDisplay(text, width)
}

// renderFestival names the festival on today, or counts down to the next.
func (m Model) renderFestival() string {
	o, on, ok := journey.FestivalNow(m.now())
	switch {
	case !ok:
		return ""
	case on:
		return "\n  " + ui.SubtitleStyle.Render("节日") + "      " + ui.WarningStyle.Render(o.Name+"快乐！") + " " + o.English + ui.MutedStyle.Render(" · its story, questions and a 元宝 (y)")
	}
	days := o.DaysUntil(m.now())
	return "\n  " + ui.SubtitleStyle.Render("节日") + "      " + ui.MutedStyle.Render(fmt.Sprintf("next: %s %s in %d %s (y)", o.Name, o.English, days, plural(days, "day", "days")))
}

// renderInnerDemon says whether the week's missed words have woken the
// Inner Demon.
func (m Model) renderInnerDemon() string {
	label := "\n  " + ui.SubtitleStyle.Render("心魔") + "      "
	if m.missed >= journey.InnerDemonWakes {
		return label + ui.ErrorStyle.Render(fmt.Sprintf("the Inner Demon wakes: %d words you missed this week (m)", m.missed))
	}
	return label + ui.MutedStyle.Render(fmt.Sprintf("sleeps: %d of %d missed words this week wake it", m.missed, journey.InnerDemonWakes))
}

// firstCheckDue is the backlog at which a learner who hasn't taken the
// level check is pointed to it first: it moves the words they know out of
// the way.
const firstCheckDue = 500

// renderStartHere suggests one next step: the level check for a new
// learner facing a big backlog, due reviews, then the open journey stage,
// then reading. A long step wraps under its first word.
func (m Model) renderStartHere() string {
	key, what := m.startHere()
	lead := "  " + ui.WarningStyle.Render("▶ Start here") + "   " + ui.ChineseStyle.Render(key) + "  "
	indent := lipgloss.Width(lead)
	lines := m.wrapUnder(what, indent)
	for i := 1; i < len(lines); i++ {
		lines[i] = strings.Repeat(" ", indent) + lines[i]
	}
	return lead + strings.Join(lines, "\n")
}

// startHere is the one next step: its key and what it does.
func (m Model) startHere() (key, what string) {
	key, what = "t", "Read & listen to something new"
	switch s := m.journeyState.Stage; {
	case !m.assessed && m.due > firstCheckDue:
		key, what = "a", fmt.Sprintf("Check your level first: words you already know leave today's %s due", thousands(m.due))
	case m.due > 0:
		if dailyChunk := ui.Prefs.ReviewChunk; m.due > dailyChunk {
			key, what = "r", fmt.Sprintf("Review %d of your %s due words", dailyChunk, thousands(m.due))
		} else {
			key, what = "r", fmt.Sprintf("Review your %s due %s", thousands(m.due), plural(m.due, "word", "words"))
		}
		if s != nil && s.Status == journey.StageLocked {
			what += fmt.Sprintf(": it opens tribulation %d (%s)", s.Number, journey.NeedText(*s, m.journeyState.Counts))
		}
	case s != nil && s.Status == journey.StageOpen:
		key, what = "esc", fmt.Sprintf("Tribulation %d is open: walk to its red marker on the road", s.Number)
	}
	return key, what
}

// renderMenu lays the menu groups side by side, or stacked when narrow.
func (m Model) renderMenu() string {
	cols := make([]string, 0, len(ui.DashboardMenu))
	for _, g := range ui.DashboardMenu {
		lines := []string{ui.SubtitleStyle.Render("  " + strings.ToUpper(g.Title))}
		for _, it := range g.Items {
			lines = append(lines, "  "+ui.ChineseStyle.Render(it.Key)+"  "+it.Label)
		}
		cols = append(cols, lipgloss.NewStyle().Width(menuColumnWidth).Render(strings.Join(lines, "\n")))
	}
	if m.width > 0 && m.width < menuColumnWidth*len(cols)+4 {
		return strings.Join(cols, "\n\n")
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cols...)
}

// renderJourney is where the pilgrimage stands and who is next, with a
// companion's word.
func (m Model) renderJourney() string {
	st := m.journeyState
	rank := ui.ChineseStyle.Render(st.Rank.Name) + " " + st.Rank.English
	where := func(rank string) string {
		return fmt.Sprintf("  %s  Level %d %s · %s · Tribulation %d %s", ui.SubtitleStyle.Render("Journey"),
			st.Level.N, ui.MutedStyle.Render(fmt.Sprintf("(%d/%d)", st.Level.Into, st.Level.Need)),
			rank, st.Progress.Tribulation, st.Progress.Location)
	}
	line := where(rank)
	if m.width > 0 && lipgloss.Width(line) > m.width { // a long place name in a narrow window
		line = where(ui.ChineseStyle.Render(st.Rank.Name))
	}
	if m.xp > 0 {
		line += fmt.Sprintf(" · %s XP", thousands(m.xp))
	}
	if s := st.Stage; s != nil {
		next := fmt.Sprintf("  %s %s %s", ui.MutedStyle.Render("Next:"), s.Opponent.Name, s.Opponent.English)
		style, why := ui.MutedStyle, "("+journey.NeedText(*s, st.Counts)+")"
		if s.Status == journey.StageOpen {
			style, why = ui.WarningStyle, "(ready: walk to its red ! on the road)"
		}
		if m.width > 0 && lipgloss.Width(next)+1+lipgloss.Width(why) > m.width {
			next += "\n" + style.Render(hang(why, 8, m.width)) // under the name
		} else {
			next += " " + style.Render(why)
		}
		line += "\n" + next
	}
	if d := journey.RandomDialogue("idle", st.Rank.Current); d != nil {
		line += "\n" + ui.MutedStyle.Render(hang(d.Speaker+"："+d.Line, 2, m.width))
	}
	return line + "\n"
}

// thousands writes 10789 as "10,789".
func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// hang wraps text to the window, indent spaces in on every line; a window
// of unknown width isn't wrapped.
func hang(text string, indent, width int) string {
	pad := strings.Repeat(" ", indent)
	if width <= 0 {
		return pad + text
	}
	return pad + strings.Join(ui.WrapDisplay(text, max(width-indent-1, 16)), "\n"+pad)
}

// pack joins keys with " · ", two spaces in, starting a new line before a
// key that would run past the window.
func pack(keys []string, width int) string {
	var lines []string
	line := ""
	for _, k := range keys {
		next := k
		if line != "" {
			next = line + " · " + k
		}
		if line != "" && width > 0 && lipgloss.Width("  "+next) > width {
			lines = append(lines, "  "+line)
			next = k
		}
		line = next
	}
	return strings.Join(append(lines, "  "+line), "\n")
}
