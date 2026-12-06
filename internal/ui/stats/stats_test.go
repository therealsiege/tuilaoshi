package stats

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestReviewLevel(t *testing.T) {
	tests := []struct {
		interval int
		want     string
	}{
		{0, "New"}, {1, "Learning"}, {3, "Learning"}, {4, "Familiar"},
		{14, "Familiar"}, {15, "Confident"}, {30, "Confident"}, {31, "Long-term"},
	}
	for _, tt := range tests {
		if got := reviewLevel(tt.interval); got != tt.want {
			t.Errorf("reviewLevel(%d) = %q, want %q", tt.interval, got, tt.want)
		}
	}
}

func TestMasteredCountMatchesJourney(t *testing.T) {
	pages := []model.Page{
		{Type: "character", ReviewInterval: 7},
		{Type: "character", ReviewInterval: 40},
		{Type: "character", ReviewInterval: 6},
		{Type: "vocabulary", ReviewInterval: 90},
	}
	m := Model{pages: pages}
	out := m.renderMasteryLevels()
	want := "Characters mastered: 2"
	if journey.CountMastered(pages) != 2 || !strings.Contains(out, want) {
		t.Errorf("stats should show %q (journey count %d); got:\n%s", want, journey.CountMastered(pages), out)
	}
	if strings.Contains(out, "Mastered ") {
		t.Errorf("review levels should not use the word Mastered:\n%s", out)
	}
}

func TestHardWordsAndTheWeekAhead(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": "---\ntype: character\nreview_interval: 3\n---\n\n# 书\n\n- **Character**: 书\n- **Pinyin**: shū\n- **Meaning**: book\n"})
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) != 1 {
		t.Fatalf("cards %v %v", cards, err)
	}
	for range wiki.HardWordLapses {
		if err := store.RecordReview(&cards[0], model.DiffAgain, now); err != nil {
			t.Fatal(err)
		}
	}
	m := New(store)
	m.now = func() time.Time { return now }
	out := m.Refresh().View()
	for _, want := range []string{"Hard Words", "书", "×6", "Retention: 0% of 6 reviews", "Tomorrow", "If FSRS scheduled: 1"} {
		if want == "Tomorrow" {
			want = now.AddDate(0, 0, 1).Format("Mon") // the missed word is due tomorrow
		}
		if !strings.Contains(out, want) {
			t.Errorf("progress lacks %q:\n%s", want, out)
		}
	}
}

func TestKnownByLevel(t *testing.T) {
	m := Model{cards: []cardStat{
		{typ: model.CardCharacter, level: "HSK1", interval: journey.LearnedInterval()},
		{typ: model.CardCharacter, level: "HSK1"},
		{typ: model.CardVocabulary, level: "HSK4", interval: 90},
		{typ: model.CardGrammar, level: "HSK4", interval: 90},
	}}
	out := strings.Join(m.renderKnownByLevel(), "\n")
	if !strings.Contains(out, "HSK1") || !strings.Contains(out, "1/2") || !strings.Contains(out, "1/1") || strings.Contains(out, "HSK2") {
		t.Errorf("known by level:\n%s", out)
	}
}

// A day's bar is as tall as its count: a day with half the week's most
// draws four full rows and no sliver on top.
func TestAWeekBarHasNoSliverOverAnExactCount(t *testing.T) {
	var m Model
	m.week[3].CardsReviewed = 4
	m.week[4].CardsReviewed = 8
	if out := m.renderWeekActivity(); strings.Contains(out, "▁") {
		t.Errorf("a sliver over an exact count:\n%s", out)
	}
}

// A day with a few words due draws a bar, however busy the week's peak.
func TestASmallDayAheadDrawsABar(t *testing.T) {
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	m := Model{now: func() time.Time { return now }}
	m.hist.forecast = []int{1, 0, 0, 0, 0, 0, 40}
	for line := range strings.SplitSeq(m.renderAhead(), "\n") {
		if strings.Contains(line, "Today") && !strings.Contains(line, "█") {
			t.Errorf("a day with 1 due draws no bar: %q", line)
		}
	}
}

// A day with nothing due draws an empty bar as wide as the rest, so the
// counts stay in one column.
func TestADayWithNothingDueKeepsTheCountsInLine(t *testing.T) {
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
	m := Model{now: func() time.Time { return now }}
	m.hist.forecast = []int{1, 0, 0, 0, 0, 0, 40}
	widths := map[int]bool{}
	for _, line := range strings.Split(m.renderAhead(), "\n")[2:9] {
		widths[lipgloss.Width(strings.TrimRight(line, " "))] = true // where the count ends
	}
	if len(widths) != 1 {
		t.Errorf("the week's lines have widths %v, want one:\n%s", widths, m.renderAhead())
	}
	if got := lipgloss.Width(miniBar(0, 15)); got != 15 {
		t.Errorf("an empty bar is %d cells wide, want 15", got)
	}
}

func TestTheNumbersScrollInASmallWindow(t *testing.T) {
	m := New(uitest.Wiki(t, nil)).SetSize(80, 24).Refresh()
	out := m.View()
	if n := strings.Count(out, "\n") + 1; n > 24 || !strings.Contains(out, "学习统计") || !strings.Contains(out, "↑↓ scroll") {
		t.Fatalf("%d lines, or no title or scroll hint:\n%s", n, out)
	}
	for range 100 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	if out = m.View(); !strings.Contains(out, "学习统计") || !strings.Contains(out, "Streak") {
		t.Errorf("scrolled to the end, the title stays and the last section shows:\n%s", out)
	}
}

// Scrolled to the end, a taller window keeps the end in view and ↑ moves
// the page at once (#544).
func TestUpScrollsAtOnceAfterTheWindowGrows(t *testing.T) {
	m := New(uitest.Wiki(t, nil)).SetSize(80, 16).Refresh()
	for range 100 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m = m.SetSize(80, 24)
	if m.scroll != m.lastScroll() {
		t.Fatalf("scroll %d past the end %d", m.scroll, m.lastScroll())
	}
	before := m.View()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.View() == before {
		t.Errorf("up didn't move the page:\n%s", before)
	}
}

func TestTheNumbersFitEightyColumns(t *testing.T) {
	m := New(uitest.Wiki(t, nil)).SetSize(80, 24).Refresh()
	for range 3 {
		for _, l := range strings.Split(m.View(), "\n") {
			if w := lipgloss.Width(l); w > 80 {
				t.Errorf("a line %d wide: %s", w, l)
			}
		}
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	}
}

// Each day of the week's activity is labelled by its weekday.
func TestTheWeekIsLabelledByWeekday(t *testing.T) {
	var m Model
	for i := range m.week {
		m.week[i] = wiki.DailyStats{Date: time.Date(2026, 11, 28+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), CardsReviewed: i}
	}
	if out := m.renderWeekActivity(); !strings.Contains(out, "Sa  Su  Mo  Tu  We  Th  Fr") {
		t.Errorf("week activity:\n%s", out)
	}
}

// A window only a line or two tall shows what fits and doesn't crash.
func TestTheNumbersInAWindowOneOrTwoLinesTall(t *testing.T) {
	for h := 1; h <= 3; h++ {
		m := New(uitest.Wiki(t, nil)).SetSize(80, h).Refresh()
		for range 3 {
			out := m.View()
			if n := strings.Count(out, "\n") + 1; n > h {
				t.Errorf("height %d: %d lines:\n%s", h, n, out)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
}

// A vocabulary page's words are scheduled one by one: learning them moves
// the progress panels, and a word not yet reviewed is new, whatever the
// page's own interval says.
func TestLearnedVocabularyWordsCountInProgress(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"vocabulary/greetings.md": "---\ntype: vocabulary\nlevel: HSK1\nreview_interval: 2\n---\n\n# Greetings\n\n| Word | Pinyin | English |\n|------|--------|---------|\n| 你好 | nǐ hǎo | hello |\n| 再见 | zàijiàn | goodbye |\n| 谢谢 | xièxie | thanks |\n"})
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) != 3 {
		t.Fatalf("cards %v %v", cards, err)
	}
	for i := range cards {
		if cards[i].Chinese == "谢谢" { // never reviewed: new, not its page's 2 days
			continue
		}
		for at := now; cards[i].ReviewInterval < 40; at = cards[i].NextReview {
			if err := store.RecordReview(&cards[i], model.DiffEasy, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	m := New(store)
	m.now = func() time.Time { return now }
	m = m.Refresh()
	if out := uitest.Plain(m.renderMasteryLevels()); !regexp.MustCompile(`Long-term\s+\S+ 2 `).MatchString(out) || !regexp.MustCompile(`New\s+\S+ 1 `).MatchString(out) {
		t.Errorf("two words learned and one new, mastery levels:\n%s", out)
	}
	if out := uitest.Plain(m.renderSRSDistribution()); !strings.Contains(out, "30d+") || !regexp.MustCompile(`30d\+\s+\S+ 2`).MatchString(out) || !regexp.MustCompile(`2-3d\s+\S+ 0`).MatchString(out) {
		t.Errorf("both words past 30 days, distribution:\n%s", out)
	}
	if out := uitest.Plain(strings.Join(m.renderKnownByLevel(), "\n")); !strings.Contains(out, "2/3") {
		t.Errorf("known by level:\n%s", out)
	}
}

// A day of 100 or more reviews keeps a space before the next day's count,
// and each count starts under its own bar.
func TestAWeekOfThreeDigitCountsStaysInColumns(t *testing.T) {
	var m Model
	for i := range m.week {
		m.week[i] = wiki.DailyStats{Date: time.Date(2026, 11, 28+i, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), CardsReviewed: 120 - i*10}
	}
	lines := strings.Split(m.renderWeekActivity(), "\n")
	counts, top := lines[len(lines)-1], lines[2]
	if !strings.Contains(counts, "120 110 100 90  80  70  60") {
		t.Errorf("counts run together: %q", counts)
	}
	for i, r := range []rune(top) {
		if r == '█' && []rune(counts)[i] == ' ' {
			t.Errorf("a bar at column %d has no count under it:\n%s\n%s", i, top, counts)
		}
	}
}

// The SRS and mastery bars are drawn against the biggest bucket, so 12
// cards and 900 don't both fill the bar, and a bucket of 1 still shows.
func TestTheIntervalBarsAreScaledToTheBiggestBucket(t *testing.T) {
	var m Model
	for range 900 {
		m.cards = append(m.cards, cardStat{interval: 40})
	}
	for range 12 {
		m.cards = append(m.cards, cardStat{interval: 2})
	}
	m.cards = append(m.cards, cardStat{interval: 10})
	count := regexp.MustCompile(`[█░]+ (\d+)`)
	for _, out := range []string{m.renderSRSDistribution(), m.renderMasteryLevels()} {
		for line := range strings.SplitSeq(out, "\n") {
			c := count.FindStringSubmatch(line)
			if c == nil || strings.Contains(line, "/") { // known by level
				continue
			}
			full := strings.Count(line, "█")
			switch c[1] {
			case "900":
				if full != 12 {
					t.Errorf("the biggest bucket draws %d of 12: %q", full, line)
				}
			case "12":
				if full > 1 {
					t.Errorf("12 cards beside 900 draw %d of 12: %q", full, line)
				}
			case "1":
				if full != 1 {
					t.Errorf("a bucket of 1 draws %d: %q", full, line)
				}
			}
		}
	}
}
