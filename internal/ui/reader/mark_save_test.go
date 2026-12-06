package reader

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

const moreFood = `---
type: vocabulary
level: HSK2
---

# More food

| Word | Pinyin | English |
|------|--------|---------|
| 菜单 | càidān | menu |
`

// A word in two decks whose second card fails to save is tried again
// with enter, and the card saved the first time isn't forgotten twice.
func TestAMarkTriedAgainForgetsEachCardOnce(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food, "vocabulary/more.md": moreFood})
	m := New(store).SetSize(80, 30).Refresh()
	m = press(m, tea.KeyEnter)
	for m.current() != "菜单" && m.cursor < len(m.words)-1 {
		m = press(m, tea.KeyRight)
	}
	cards := m.decks["菜单"]
	if len(cards) != 2 {
		t.Fatalf("菜单 in %d decks, want 2", len(cards))
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER fail_second BEFORE INSERT ON reviews WHEN NEW.card_id = '` + cards[1].ID + `'
		BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if m = press(m, tea.KeyEnter); m.saveErr == nil || m.marked["菜单"] {
		t.Fatalf("the failed save wasn't shown: err %v, marked %v", m.saveErr, m.marked["菜单"])
	}
	if _, err := db.Exec(`DROP TRIGGER fail_second`); err != nil {
		t.Fatal(err)
	}
	if m = press(m, tea.KeyEnter); !m.marked["菜单"] || m.saveErr != nil {
		t.Fatalf("enter didn't try again: err %v", m.saveErr)
	}
	for _, c := range cards {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, c.ID).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s forgotten %d times, want once (err %v)", c.ID, n, err)
		}
	}
}

// A mark that failed to save in one text isn't reported again in the next
// text opened, where nothing has failed.
func TestOpeningATextClearsAnEarlierSaveError(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh()
	m = press(m, tea.KeyEnter)
	for len(m.decks[m.current()]) == 0 && m.cursor < len(m.words)-1 {
		m = press(m, tea.KeyRight)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER fail_all BEFORE INSERT ON reviews BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if m = press(m, tea.KeyEnter); m.saveErr == nil {
		t.Fatal("the failed save wasn't shown")
	}
	m = press(m, tea.KeyEsc)
	if m = press(m, tea.KeyEnter); !m.open || m.saveErr != nil {
		t.Fatalf("reopened text: open %v, still shows %v", m.open, m.saveErr)
	}
}

// A sentence card that fails to save is shown; one made after it that
// saves clears the error, so the window doesn't say both.
func TestASavedSentenceCardClearsAnEarlierSaveError(t *testing.T) {
	m := openRestaurant(t)
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	page := filepath.Join(m.store.Dir, "private", "vocabulary", "sentence-cards.md")
	if err := os.MkdirAll(page, 0o755); err != nil { // a folder where the page goes: it can't be read
		t.Fatal(err)
	}
	c := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}
	if m, _ = m.Update(c); m.saveErr == nil {
		t.Fatal("the failed card wasn't shown")
	}
	if err := os.Remove(page); err != nil {
		t.Fatal(err)
	}
	if m, _ = m.Update(c); m.saveErr != nil || !strings.Contains(m.status, "joins your reviews") {
		t.Errorf("saved card: status %q, still shows %v", m.status, m.saveErr)
	}
}

// A mark that fails to save doesn't keep the last word's success line
// under its error, as if it had worked (#654).
func TestAFailedMarkDropsTheLastWordsSuccess(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food, "vocabulary/people.md": "---\ntype: vocabulary\nlevel: HSK2\n---\n\n# People\n\n| Word | Pinyin | English |\n|------|--------|---------|\n| 服务员 | fúwùyuán | waiter |\n| 小张 | Xiǎo Zhāng | Little Zhang |\n"})
	m := New(store).SetSize(80, 30).Refresh()
	m = press(m, tea.KeyEnter)
	first := m.current()
	if m = press(m, tea.KeyEnter); !m.marked[first] || !strings.Contains(m.status, "will come back") {
		t.Fatalf("marking %s: status %q, err %v", first, m.status, m.saveErr)
	}
	if m = press(m, tea.KeyDown); m.current() != "小张" {
		t.Fatalf("down went to %q, want 小张", m.current())
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER fail_all BEFORE INSERT ON reviews BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if m = press(m, tea.KeyEnter); m.saveErr == nil {
		t.Fatal("the failed mark wasn't shown")
	}
	if strings.Contains(m.status, "will come back") {
		t.Errorf("a failed mark of 小张 still says %q", m.status)
	}
}
