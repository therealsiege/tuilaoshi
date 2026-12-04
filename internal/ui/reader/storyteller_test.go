package reader

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

const chapterOne = "很久以前，有一座花果山。山上有一块石头。\n石头里出来一只猴子，他看了看菜单。\n欲知后事如何，且听下回分解。"

func typeKey(m Model, s string) (Model, tea.Cmd) {
	return m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

// storyteller is a reader on 2026-11-25 whose storyteller is a fake that
// counts the chapters asked for.
func storyteller(t *testing.T, asked *[]int) Model {
	t.Helper()
	m := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).SetSize(80, 30)
	m.now = func() time.Time { return time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local) }
	m.teller = func(_ context.Context, n int, known []string) (claude.Chapter, error) {
		*asked = append(*asked, n)
		if !reflect.DeepEqual(known, []string{"菜单"}) {
			return claude.Chapter{}, errors.New("known words not passed")
		}
		return claude.Chapter{Title: "石猴出世", Text: chapterOne, English: "A stone monkey is born.",
			Questions: []claude.Question{{Ask: "猴子是从哪里出来的？", Choices: []string{"石头里", "水里", "树上"}}}}, nil
	}
	return m.Refresh()
}

func TestStorytellerTellsAChapterADay(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	if !strings.Contains(m.View(), "第1回 today") {
		t.Errorf("list doesn't offer today's chapter:\n%s", m.View())
	}
	m, _ = typeKey(m, "s")
	if !m.Open() {
		t.Fatal("s did not open the storyteller")
	}
	uitest.Golden(t, "storyteller", m.View())

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !strings.Contains(m.View(), "clears his throat") {
		t.Fatalf("enter didn't start the story:\n%s", m.View())
	}
	m, _ = m.Update(cmd())
	if !m.open || !m.chapterOpen || m.status != "" {
		t.Fatalf("the told chapter isn't open: status %q", m.status)
	}
	uitest.Golden(t, "chapter", m.View())
	if m.Hear() != strings.ReplaceAll(chapterOne, "\n", "") {
		t.Errorf("Hear() = %q", m.Hear())
	}
	for m.current() != "菜单" && m.cursor < len(m.words)-1 {
		m = press(m, tea.KeyRight)
	}
	if m = press(m, tea.KeyEnter); !m.marked["菜单"] {
		t.Errorf("enter didn't send 菜单 to the reviews: %q", m.status)
	}

	// The chapter is kept, and no second chapter is told today.
	m = press(m, tea.KeyEsc)
	if m.open || !m.story {
		t.Fatal("esc didn't return to the storyteller's chapters")
	}
	m = m.Refresh().openShelf()
	if len(m.chapters) != 1 || m.chapters[0].Date != "2026-11-25" {
		t.Fatalf("chapters kept: %+v", m.chapters)
	}
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil || !strings.Contains(m.status, "第2回 is told tomorrow") {
		t.Errorf("a second chapter today: status %q", m.status)
	}
	m = press(m, tea.KeyDown)
	if m = press(m, tea.KeyEnter); !m.chapterOpen || !strings.Contains(m.View(), "石猴出世") {
		t.Errorf("chapter 1 doesn't open again:\n%s", m.View())
	}

	m = m.Refresh().openShelf()
	m.now = func() time.Time { return time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local) }
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("the next day's chapter wasn't told")
	}
	cmd()
	if !reflect.DeepEqual(asked, []int{1, 2}) {
		t.Errorf("chapters asked for %v; want 1 then 2", asked)
	}
}

func TestStorytellerNeedsAKey(t *testing.T) {
	m := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).SetSize(80, 30).Refresh()
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil || !strings.Contains(m.View(), "ANTHROPIC_API_KEY") {
		t.Errorf("without a key:\n%s", m.View())
	}
	if m.Hear() != "" {
		t.Error("Hear() with no chapter open should be empty")
	}
}

func TestStorytellerErrorIsShown(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	m.teller = func(context.Context, int, []string) (claude.Chapter, error) {
		return claude.Chapter{}, errors.New("overloaded")
	}
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	if m.telling.Load() || !strings.Contains(m.status, "overloaded") || len(m.chapters) != 0 {
		t.Errorf("after an error: telling %v, status %q, chapters %d", m.telling.Load(), m.status, len(m.chapters))
	}
}

func TestHearingAChapterFirst(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // back to the shelf
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = typeKey(m, "l")
	if m.listening == nil || strings.Contains(m.View(), "花果山") || !strings.Contains(m.View(), "猴子是从哪里出来的") {
		t.Fatalf("hearing mode should ask, with the text hidden:\n%s", m.View())
	}
	if m.Hear() != chapterOne {
		t.Errorf("ctrl+r should read the chapter: %q", m.Hear())
	}
	right := 0
	for i, c := range m.listening.order[0] {
		if c == 0 {
			right = i
		}
	}
	m, _ = typeKey(m, string(rune('1'+right)))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "1 of 1 right") {
		t.Fatalf("after the questions:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.listening != nil || !m.chapterOpen || !strings.Contains(m.View(), "花果山") {
		t.Errorf("the text should open after the questions:\n%s", m.View())
	}
}

// A chapter told after the learner left the storyteller for a reading is
// kept on the shelf, and the reading stays open.
func TestAChapterToldAfterLeavingTheShelfKeepsTheReading(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food})
	m := New(store).SetSize(80, 30)
	m.now = func() time.Time { return time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local) }
	m.teller = func(context.Context, int, []string) (claude.Chapter, error) {
		return claude.Chapter{Title: "石猴出世", Text: chapterOne, English: "A stone monkey is born."}, nil
	}
	m = m.Refresh()
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter didn't ask for a chapter")
	}
	m = press(m, tea.KeyEsc)   // leave the shelf while he tells it
	m = press(m, tea.KeyEnter) // and open the reading
	if !m.open || m.current() != "服务员" {
		t.Fatalf("the reading didn't open: %q", m.current())
	}
	m, _ = m.Update(cmd())
	if !m.open || m.chapterOpen || m.current() != "服务员" {
		t.Errorf("the late chapter replaced the reading:\n%s", m.View())
	}
	if !strings.Contains(m.status, "第1回 is told") {
		t.Errorf("status %q doesn't say the chapter is told", m.status)
	}
	if m = press(m, tea.KeyEsc); m.story {
		t.Error("esc from the reading went to the storyteller's shelf")
	}
	if m = m.openShelf(); len(m.chapters) != 1 || m.telling.Load() {
		t.Errorf("the chapter isn't on the shelf: %d told, telling %v", len(m.chapters), m.telling.Load())
	}
}

// Leaving and coming back while the storyteller is still telling doesn't
// ask him for the same chapter again: the first telling is still running.
func TestComingBackWhileHeTellsDoesntAskTwice(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	m, _ = typeKey(m, "s")
	m, first := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if first == nil {
		t.Fatal("enter didn't ask for a chapter")
	}
	m = m.Refresh() // away to another screen and back; the reply goes elsewhere
	m, _ = typeKey(m, "s")
	if !strings.Contains(m.View(), "clears his throat") {
		t.Errorf("the shelf forgot he is telling:\n%s", m.View())
	}
	if _, again := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); again != nil {
		t.Fatal("enter asked for the chapter a second time")
	}
	first() // the first telling ends, saved, while the learner is here
	m = m.Refresh()
	m, _ = typeKey(m, "s")
	if len(asked) != 1 || len(m.chapters) != 1 || strings.Contains(m.View(), "clears his throat") {
		t.Errorf("asked %v, %d told:\n%s", asked, len(m.chapters), m.View())
	}
}

// A chapter told while the cursor moved down the shelf, whose chapters
// then can't be read, keeps the ones the shelf knew and the new one, so
// enter on the shelf opens a chapter instead of crashing.
func TestAChapterToldWhenTheShelfCantBeReadKeepsTheShelf(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m = press(m, tea.KeyEsc)
	m = m.Refresh().openShelf()
	m.now = func() time.Time { return time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local) }
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("the next day's chapter wasn't asked for")
	}
	m = press(m, tea.KeyDown) // to chapter 1 while chapter 2 is told
	told := cmd()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(m.store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`UPDATE docs SET body = 'chapters: [unclosed' WHERE name = 'storyteller.yaml'`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(told)
	if m.loadErr == nil {
		t.Error("the shelf that couldn't be read isn't shown")
	}
	m = press(m, tea.KeyEsc)
	if len(m.chapters) != 2 || m.shelfCursor > len(m.chapters) {
		t.Fatalf("shelf %d chapters, cursor %d", len(m.chapters), m.shelfCursor)
	}
	if m = press(m, tea.KeyEnter); !m.chapterOpen {
		t.Errorf("enter on the shelf didn't open a chapter:\n%s", m.View())
	}
}
