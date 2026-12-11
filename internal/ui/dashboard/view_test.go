package dashboard

import (
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func dashboardFor(t *testing.T, width int) Model {
	t.Helper()
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, nil)
	m.now = func() time.Time { return time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC) } // fixes the day's bounties, in any zone
	return m.SetSize(width, 40).Refresh()
}

func TestDashboardScreens(t *testing.T) {
	uitest.Golden(t, "wide", dashboardFor(t, 110).View())
	uitest.Golden(t, "narrow", dashboardFor(t, 72).View())
}

func TestASmallWindowFoldsCamp(t *testing.T) {
	m := dashboardFor(t, 80).SetSize(80, 24)
	out := m.View()
	uitest.Golden(t, "small", out)
	if lines := strings.Count(out, "\n") + 1; lines > 24 {
		t.Errorf("camp takes %d lines in a 24-line window", lines)
	}
	for _, want := range []string{"Start here", "w Travel diary", ", Settings", "bounties 0/3"} {
		if !strings.Contains(uitest.Plain(out), want) {
			t.Errorf("short camp lacks %q:\n%s", want, out)
		}
	}
}

func TestStartHereSuggestsOneNextStep(t *testing.T) {
	m := dashboardFor(t, 110)
	if v := uitest.Plain(m.renderStartHere()); !strings.Contains(v, "r  Review your 1 due word") {
		t.Errorf("with a word due: %q", v)
	}
	m.due = 10789
	if v := uitest.Plain(m.renderStartHere()); !strings.Contains(v, "a  Check your level first") {
		t.Errorf("a new learner with a backlog: %q", v)
	}
	m.assessed = true
	if v := uitest.Plain(m.renderStartHere()); !strings.Contains(v, "r  Review 20 of your 10,789 due words") {
		t.Errorf("with a backlog: %q", v)
	}
	m.due = 0
	if v := uitest.Plain(m.renderStartHere()); !strings.Contains(v, "esc  Tribulation 1 is open") {
		t.Errorf("nothing due, stage 1 open: %q", v)
	}
	m.journeyState.Stage = nil
	if v := uitest.Plain(m.renderStartHere()); !strings.Contains(v, "t  Read & listen") {
		t.Errorf("nothing due, journey done: %q", v)
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 10789: "10,789", 1234567: "1,234,567"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}

// With no new words a day nothing is due; + studies ahead, and the new
// word joins today's reviews.
func TestPlusStudiesAhead(t *testing.T) {
	m := dashboardFor(t, 110)
	set := wiki.DefaultSettings()
	set.NewWords = 0
	if err := m.store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	if m = m.Refresh(); m.due != 0 {
		t.Fatalf("%d due with no new words a day", m.due)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("+")})
	if m.due != 1 || m.newToday.Left != 1 || !strings.Contains(uitest.Plain(m.renderToday()), "1 due (1 new)") {
		t.Errorf("after +: %d due, %+v\n%s", m.due, m.newToday, m.renderToday())
	}
}

// The new words that joined today's reviews are told that day only: camp
// left open past midnight doesn't still claim them the next.
func TestNewWordsJoinedAreToldTheDayTheyJoined(t *testing.T) {
	m := busyWeek(t)
	m.newWords = 5 // what this morning's refresh added
	if m = m.Refresh(); !strings.Contains(m.View(), "+5 new words") {
		t.Fatalf("the same day, the words that joined aren't told:\n%s", m.View())
	}
	m.now = func() time.Time { return gazetteMonday.AddDate(0, 0, 1) }
	if m = m.Refresh(); strings.Contains(m.View(), "+5 new words") {
		t.Errorf("the next day still tells yesterday's new words:\n%s", m.View())
	}
}

// A long next step wraps inside the window, each line under the first
// word of the step, whatever the key's width.
func TestALongStartHereWrapsUnderItsText(t *testing.T) {
	m := dashboardFor(t, 80)
	m.due = 10789 // "a  Check your level first: …", past 80 columns on one line
	lines := strings.Split(uitest.Plain(m.renderStartHere()), "\n")
	if len(lines) < 2 {
		t.Fatalf("a long step isn't wrapped: %q", lines)
	}
	at := strings.Index(lines[0], "Check")
	for _, l := range lines {
		if w := lipgloss.Width(l); w > 80 {
			t.Errorf("a %d-column line in an 80-column window: %q", w, l)
		}
	}
	for _, l := range lines[1:] {
		if lipgloss.Width(l)-lipgloss.Width(strings.TrimLeft(l, " ")) != lipgloss.Width(lines[0][:at]) {
			t.Errorf("%q isn't under the step's text:\n%s", l, strings.Join(lines, "\n"))
		}
	}
}
