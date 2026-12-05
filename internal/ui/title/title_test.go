package title

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

var day = time.Date(2026, 11, 22, 9, 0, 0, 0, time.Local)

func titleFor(t *testing.T, store *wiki.Store) Model {
	t.Helper()
	t.Setenv("ANTHROPIC_API_KEY", "") // snapshots show the offline notice wherever they run
	m := New(store, nil)
	m.now = func() time.Time { return day }
	return m.SetSize(100, 40).Refresh()
}

var (
	enter = tea.KeyMsg{Type: tea.KeyEnter}
	down  = tea.KeyMsg{Type: tea.KeyDown}
)

func press(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func isStarted(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(StartedMsg)
	return ok
}

func TestFirstLaunchOffersANewJourney(t *testing.T) {
	m := titleFor(t, uitest.Wiki(t, nil))
	uitest.Golden(t, "first", m.View())
	if m.menu[0] != choiceNew {
		t.Fatalf("menu %v, want New first with no saves", m.menu)
	}
	m, _ = m.Update(enter)
	m, cmd := m.Update(enter) // the default name
	if !isStarted(cmd) || m.store.Save == "" {
		t.Fatal("a new journey didn't start")
	}
	saves, err := m.store.Saves()
	if err != nil || len(saves) != 1 || saves[0].Name != "第1次西行" {
		t.Fatalf("saves %+v %v", saves, err)
	}
}

func TestContinueAndLoad(t *testing.T) {
	store := uitest.Wiki(t, nil)
	older, err := store.NewSave("older", day.Add(-48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.NewSave("newer", day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	m := titleFor(t, store)
	uitest.Golden(t, "saves", m.View())
	if !strings.Contains(m.View(), "newer") {
		t.Fatalf("continue doesn't name the latest journey:\n%s", m.View())
	}
	m, _ = m.Update(down)
	m, _ = m.Update(down) // Load
	m, _ = m.Update(enter)
	m, _ = m.Update(down) // older
	m, _ = m.Update(press("d"))
	if !strings.Contains(m.View(), "Press d again") {
		t.Fatalf("delete didn't ask to confirm:\n%s", m.View())
	}
	m, _ = m.Update(press("x")) // anything else cancels
	_, cmd := m.Update(enter)
	if !isStarted(cmd) || store.Save != older {
		t.Fatalf("loading the older journey: started %v, save %q", isStarted(cmd), store.Save)
	}
}

// Deleting the last journey goes back to a menu whose cursor is on New, not
// on whatever choice now sits where Load was (Quit), so enter doesn't quit.
func TestDeletingTheLastJourneyLeavesTheCursorOnNew(t *testing.T) {
	store := uitest.Wiki(t, nil)
	if _, err := store.NewSave("only", day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	m := titleFor(t, store)
	m, _ = m.Update(down)
	m, _ = m.Update(down) // Load
	m, _ = m.Update(enter)
	m, _ = m.Update(press("d"))
	m, _ = m.Update(press("d"))
	if m.screen != screenMenu || len(m.saves) != 0 {
		t.Fatalf("after deleting the only journey: screen %v, %d saves", m.screen, len(m.saves))
	}
	if m.menu[m.cursor] != choiceNew {
		t.Fatalf("cursor on %v, want New", m.menu[m.cursor])
	}
	if _, cmd := m.Update(enter); cmd != nil {
		if _, quit := cmd().(tea.QuitMsg); quit {
			t.Fatal("enter quits the game")
		}
	}
}

// A second enter on the name, arriving before the app has switched to the
// started journey (a double press, or key repeat), doesn't start another.
func TestADoubleEnterOnTheNameStartsOneJourney(t *testing.T) {
	m := titleFor(t, uitest.Wiki(t, nil))
	m, _ = m.Update(enter)
	m, first := m.Update(enter)
	m, second := m.Update(enter)
	if !isStarted(first) || isStarted(second) {
		t.Errorf("started on the first enter %v, again on the second %v", isStarted(first), isStarted(second))
	}
	if saves, err := m.store.Saves(); err != nil || len(saves) != 1 {
		t.Fatalf("a double enter made %d journeys (%v), want 1", len(saves), err)
	}
	// Back on the title later, it works again (the cursor stays on New).
	m = m.Refresh()
	m, _ = m.Update(enter)
	if m.screen != screenName {
		t.Errorf("the title after a refresh doesn't take keys: screen %d", m.screen)
	}
}

// At 80 columns and narrower every line of the title fits the window: the
// offline notice wraps, and a save's detail wraps under its own column on
// the menu and the load list, as does the delete question (#695).
func TestTitleLinesFitTheWindow(t *testing.T) {
	store := uitest.Wiki(t, nil)
	long := "一二三四五六七八九十一二三四五" // 30 columns, the longest name the box takes
	if _, err := store.NewSave(long, day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{80, 60} {
		m := titleFor(t, store).SetSize(w, 24)
		fits := func(screen string) {
			t.Helper()
			for _, l := range strings.Split(uitest.Plain(m.View()), "\n") {
				if lw := lipgloss.Width(l); lw > w {
					t.Errorf("%s at %d columns: a %d-column line: %q", screen, w, lw, l)
				}
			}
		}
		fits("menu")
		m, _ = m.Update(down)
		m, _ = m.Update(down) // Load
		m, _ = m.Update(enter)
		fits("load list")
		m, _ = m.Update(press("d"))
		fits("delete question")
	}
}

// Styled, as in a terminal, a detail that wraps keeps every line inside the
// window: each wrapped line is styled on its own, so the first isn't padded
// out to the width of the indented lines under it.
func TestAWrappedDetailFitsTheWindowStyled(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	store := uitest.Wiki(t, nil)
	if _, err := store.NewSave("一二三四五六七八九十一二三四五", day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	m := titleFor(t, store).SetSize(60, 24)
	for _, screen := range []string{"menu", "load list"} {
		for _, l := range strings.Split(m.View(), "\n") {
			if lw := lipgloss.Width(l); lw > 60 {
				t.Errorf("%s: a %d-column line: %q", screen, lw, uitest.Plain(l))
			}
		}
		m, _ = m.Update(down)
		m, _ = m.Update(down)
		m, _ = m.Update(enter)
	}
}
