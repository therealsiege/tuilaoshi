package stats

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Model is the statistics view model.
type Model struct {
	store   *wiki.Store
	stats   wiki.ContentStats
	daily   wiki.DailyStats
	week    [7]wiki.DailyStats
	streak  int
	pages   []model.Page
	cards   []cardStat // every card, a vocabulary page's words one by one (cards.go)
	hist    history    // the review log: week ahead, retention, hard words (ahead.go)
	now     func() time.Time
	loadErr error  // why the wiki could not be read, shown above the numbers
	spider  spider // the web of studied words, shown with w (webview.go)
	scroll  int    // the first line shown below the title when the page is taller than the window
	width   int
	height  int
}

// New creates a new stats model.
func New(store *wiki.Store) Model {
	return Model{
		store: store,
		now:   time.Now,
	}
}

type refreshMsg struct{}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return refreshMsg{} }
}

// Update refreshes the numbers, and handles the web's keys: w switches
// between the numbers and the web.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshMsg:
		return m.Refresh(), nil
	case tea.KeyMsg:
		switch {
		case m.spider.walk.active():
			return m.updateWalk(msg)
		case m.spider.on:
			return m.updateWeb(msg)
		case msg.String() == "w":
			m.spider.on = true
			return m.loadWeb(), nil
		case msg.Type == tea.KeyUp || msg.String() == "k":
			m.scroll = max(m.scroll-1, 0)
		case msg.Type == tea.KeyDown || msg.String() == "j":
			m.scroll = min(m.scroll+1, m.lastScroll())
		case msg.Type == tea.KeyPgUp:
			m.scroll = max(m.scroll-10, 0)
		case msg.Type == tea.KeyPgDown:
			m.scroll = min(m.scroll+10, m.lastScroll())
		}
	}
	return m, nil
}

// View shows the numbers, or the web, or a walk of the web.
func (m Model) View() string {
	switch {
	case m.spider.walk.active():
		return m.walkView()
	case m.spider.on:
		return m.webView()
	}
	return m.scrolled(m.numbersView())
}

// scrolled shows the numbers through the window when they are taller than
// it: the title stays, the rest scrolls with ↑↓, and the last line says
// how to.
func (m Model) scrolled(page string) string {
	lines := strings.Split(page, "\n")
	if m.height <= 0 || len(lines) <= m.height {
		return page
	}
	head, body := lines[:2], lines[2:]
	room := max(m.height-len(head)-1, 0) // a window a line or two tall has room only for the title
	top := min(m.scroll, len(body)-room)
	more := fmt.Sprintf("  ↑↓ scroll · line %d of %d · w the web · esc back", top+1, len(body))
	shown := append(append(head, body[top:top+room]...), ui.HelpStyle.UnsetMarginTop().Render(more))
	return strings.Join(shown[:min(len(shown), m.height)], "\n")
}

// pair puts two boxes side by side, or one above the other when the
// window is too narrow for both.
func (m Model) pair(left, right string) string {
	if m.width > 0 && lipgloss.Width(left)+2+lipgloss.Width(right) > m.width {
		return left + "\n" + right
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", right)
}

// lastScroll is the furthest the page can scroll in the window.
func (m Model) lastScroll() int {
	if m.height <= 0 {
		return 0
	}
	return max(strings.Count(m.numbersView(), "\n")+1-m.height+1, 0)
}

// numbersView is the whole page of numbers, however tall.
func (m Model) numbersView() string {
	var b strings.Builder

	title := ui.TitleStyle.Render("Study Statistics 学习统计")
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString(ui.LoadError(m.loadErr))

	// Section 1: Study Overview
	overviewBox := m.renderOverview()

	// Section 2: 7-Day Activity
	activityBox := m.renderWeekActivity()

	leftCol := ui.BorderStyle.Width(34).Render(overviewBox)
	rightCol := ui.BorderStyle.Width(42).Render(activityBox)
	b.WriteString(m.pair(leftCol, rightCol))
	b.WriteString("\n\n")

	// Section 3: SRS Distribution
	srsBox := m.renderSRSDistribution()

	// Section 4: Mastery Levels
	masteryBox := m.renderMasteryLevels()

	leftCol2 := ui.BorderStyle.Width(34).Render(srsBox)
	rightCol2 := ui.BorderStyle.Width(42).Render(masteryBox)
	b.WriteString(m.pair(leftCol2, rightCol2))
	b.WriteString("\n\n")

	// Section 5: the week ahead and the hard words, from the review log
	leftCol3 := ui.BorderStyle.Width(34).Render(m.renderAhead())
	rightCol3 := ui.BorderStyle.Width(42).Render(m.renderHardWords())
	b.WriteString(m.pair(leftCol3, rightCol3))
	b.WriteString("\n\n")

	// Section 6: Streak
	b.WriteString(m.renderStreak())
	b.WriteString("\n\n")

	b.WriteString(ui.HelpStyle.Render("  w spider's web 盘丝洞 • esc back to dashboard • ? help"))

	return b.String()
}

func (m Model) renderOverview() string {
	var lines []string
	lines = append(lines, ui.SubtitleStyle.Render("Study Overview"))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("  Characters: %d", m.stats.CharacterPages))
	lines = append(lines, fmt.Sprintf("  Vocabulary: %d", m.stats.VocabPages))
	lines = append(lines, fmt.Sprintf("  Grammar:    %d", m.stats.GrammarPages))
	lines = append(lines, fmt.Sprintf("  Readings:   %d", m.stats.ReadingPages))
	lines = append(lines, fmt.Sprintf("  Total:      %d pages", m.stats.TotalPages))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("  Reviewed today: %d cards", m.daily.CardsReviewed))
	if m.daily.CardsReviewed > 0 {
		pct := float64(m.daily.Correct) / float64(m.daily.CardsReviewed) * 100
		accText := fmt.Sprintf("  Accuracy:       %.0f%%", pct)
		if pct >= 80 {
			lines = append(lines, ui.SuccessStyle.Render(accText))
		} else if pct >= 50 {
			lines = append(lines, ui.WarningStyle.Render(accText))
		} else {
			lines = append(lines, ui.ErrorStyle.Render(accText))
		}
	} else {
		lines = append(lines, ui.MutedStyle.Render("  Accuracy:       --"))
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m Model) renderWeekActivity() string {
	var lines []string
	lines = append(lines, ui.SubtitleStyle.Render("7-Day Activity"))
	lines = append(lines, "")

	// Find max for scaling
	maxCards := 0
	for _, d := range m.week {
		if d.CardsReviewed > maxCards {
			maxCards = d.CardsReviewed
		}
	}

	bars := [8]string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	maxHeight := 8

	if maxCards == 0 {
		lines = append(lines, ui.MutedStyle.Render("  No activity this week"))
	} else {
		// Build bar chart rows from top to bottom
		for row := maxHeight; row >= 1; row-- {
			line := "  "
			for _, d := range m.week {
				level := 0
				if maxCards > 0 {
					level = d.CardsReviewed * maxHeight / maxCards
				}
				if level >= row {
					line += ui.SuccessStyle.Render(bars[7]) + dayGap
				} else if frac := d.CardsReviewed * maxHeight % maxCards; level == row-1 && frac > 0 {
					barIdx := frac * 7 / maxCards
					if barIdx > 7 {
						barIdx = 7
					}
					line += ui.SuccessStyle.Render(bars[barIdx]) + dayGap
				} else {
					line += " " + dayGap
				}
			}
			lines = append(lines, line)
		}

		// Day labels, each from the day its counts are
		dayLine := "  "
		for _, d := range m.week {
			dayLine += weekday(d.Date) + dayGap[1:]
		}
		lines = append(lines, ui.MutedStyle.Render(dayLine))

		// Counts
		countLine := "  "
		for _, d := range m.week {
			countLine += fmt.Sprintf("%-3d ", d.CardsReviewed) // always a space before the next day
		}
		lines = append(lines, ui.MutedStyle.Render(countLine))
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// dayGap follows each day's one-cell bar, so a day's column holds a
// count of 3 digits and a space before the next.
const dayGap = "   "

// weekday labels a day such as "2026-12-04" by its weekday in two letters,
// "Fr"; a date it can't read is left blank.
func weekday(date string) string {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return "  "
	}
	return day.Format("Mon")[:2]
}

func (m Model) renderSRSDistribution() string {
	var lines []string
	lines = append(lines, ui.SubtitleStyle.Render("SRS Distribution"))
	lines = append(lines, "")

	// Bucket cards by review interval
	buckets := map[string]int{
		"1d":     0,
		"2-3d":   0,
		"4-7d":   0,
		"8-14d":  0,
		"15-30d": 0,
		"30d+":   0,
	}
	bucketOrder := []string{"1d", "2-3d", "4-7d", "8-14d", "15-30d", "30d+"}

	for _, c := range m.cards {
		iv := c.interval
		if iv <= 0 {
			continue
		}
		switch {
		case iv <= 1:
			buckets["1d"]++
		case iv <= 3:
			buckets["2-3d"]++
		case iv <= 7:
			buckets["4-7d"]++
		case iv <= 14:
			buckets["8-14d"]++
		case iv <= 30:
			buckets["15-30d"]++
		default:
			buckets["30d+"]++
		}
	}

	peak := 0
	for _, n := range buckets {
		peak = max(peak, n)
	}
	for _, name := range bucketOrder {
		count := buckets[name]
		lines = append(lines, fmt.Sprintf("  %-7s %s %d", name, scaledBar(count, peak, 12), count)) // room for 5 digits
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m Model) renderMasteryLevels() string {
	var lines []string
	lines = append(lines, ui.SubtitleStyle.Render("Mastery Levels"))
	lines = append(lines, "")

	levels := map[string]int{}
	for _, c := range m.cards {
		levels[reviewLevel(c.interval)]++
	}

	styles := map[string]lipgloss.Style{
		"New":       ui.MutedStyle,
		"Learning":  ui.ErrorStyle,
		"Familiar":  ui.WarningStyle,
		"Confident": ui.SuccessStyle,
		"Long-term": lipgloss.NewStyle().Foreground(lipgloss.Color("#61AFEF")),
	}

	total, peak := 0, 0
	for _, c := range levels {
		total += c
		peak = max(peak, c)
	}

	for _, name := range levelOrder {
		count := levels[name]
		pct := ""
		if total > 0 {
			pct = fmt.Sprintf(" (%d%%)", count*100/total)
		}
		label := styles[name].Render(fmt.Sprintf("  %-10s", name))
		lines = append(lines, fmt.Sprintf("%s %s %d%s", label, scaledBar(count, peak, 12), count, ui.MutedStyle.Render(pct)))
	}

	// "Mastered" means one thing across the app: the journey's rule.
	lines = append(lines, "", fmt.Sprintf("  Characters mastered: %d", journey.CountMastered(m.pages)))
	lines = append(lines, m.renderKnownByLevel()...)
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// levelOrder lists review levels from newest to most settled.
var levelOrder = []string{"New", "Learning", "Familiar", "Confident", "Long-term"}

// reviewLevel buckets an item by its review interval in days. It is a
// spaced-repetition scale for all item types, separate from journey.IsMastered.
func reviewLevel(interval int) string {
	switch {
	case interval <= 0:
		return "New"
	case interval <= 3:
		return "Learning"
	case interval <= 14:
		return "Familiar"
	case interval <= 30:
		return "Confident"
	default:
		return "Long-term"
	}
}

func (m Model) renderStreak() string {
	var parts []string

	if m.streak == 0 {
		parts = append(parts, ui.MutedStyle.Render("  Streak: No active streak. Start studying today!"))
	} else {
		streakText := fmt.Sprintf("  Streak: %d day", m.streak)
		if m.streak != 1 {
			streakText += "s"
		}
		if m.streak >= 7 {
			parts = append(parts, ui.SuccessStyle.Render(streakText+" 🔥"))
		} else {
			parts = append(parts, streakText)
		}
	}

	// Daily goal progress
	goal := wiki.DailyGoal // the answers the daily bonus pays at
	reviewed := m.daily.CardsReviewed
	if reviewed >= goal {
		parts = append(parts, ui.SuccessStyle.Render(fmt.Sprintf("  Daily goal: %d/%d cards", reviewed, goal)))
	} else {
		parts = append(parts, fmt.Sprintf("  Daily goal: %d/%d cards  %s",
			reviewed, goal,
			ui.ProgressBar(reviewed, goal, 15)))
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// miniBar renders a small horizontal bar for distribution displays.
// scaledBar draws count against the biggest of its box, peak, so the bars
// tell buckets apart however many cards there are; a count above 0 always
// shows at least one cell.
func scaledBar(count, peak, maxWidth int) string {
	width := 0
	if peak > 0 {
		width = count * maxWidth / peak
	}
	if count > 0 {
		width = max(width, 1)
	}
	return miniBar(width, maxWidth)
}

func miniBar(count, maxWidth int) string {
	width := min(count, maxWidth)
	if width <= 0 {
		return ui.MutedStyle.Render(strings.Repeat("░", maxWidth)) // as wide as the rest, so the counts line up
	}
	return ui.SuccessStyle.Render(strings.Repeat("█", width)) +
		ui.MutedStyle.Render(strings.Repeat("░", maxWidth-width))
}

// SetSize updates terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	m.scroll = min(m.scroll, m.lastScroll()) // a taller window has less to scroll
	return m
}

// Refresh reloads data from the wiki store.
func (m Model) Refresh() Model {
	var statsErr, pagesErr error
	m.stats, statsErr = m.store.Stats()
	m.daily = m.store.TodayStats(m.now())
	m.streak = m.store.Streak(m.now())
	m.week = m.store.WeekStats(m.now())
	m.pages, pagesErr = m.store.ListPages()
	cards, cardsErr := m.store.DrillableCardsOf(m.pages)
	scheduled, schedErr := m.store.Scheduled()
	m.cards = cardStats(m.pages, cards, scheduled)
	var histErr error
	m.hist, histErr = loadHistory(m.store, m.now())
	m.loadErr = errors.Join(statsErr, pagesErr, cardsErr, schedErr, histErr)
	if m.spider.on {
		m = m.loadWeb()
	}
	return m
}
