package reader

import (
	"database/sql"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A word marked, the text closed and opened again, and the word marked
// again is forgotten from where the first mark left it, not from the
// schedule it had when the reader was opened.
func TestAWordMarkedAgainAfterReopeningStartsFromTheFirstMark(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh()
	id := m.decks["菜单"][0].ID
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`INSERT INTO schedules (card_id, introduced, last_reviewed, review_interval, next_review, reps, lapses)
		VALUES (?, '2026-10-01', '2026-11-01', 30, '2026-12-01', 3, 0)`, id); err != nil {
		t.Fatal(err)
	}
	m = m.Refresh()
	markMenu := func() {
		t.Helper()
		m = press(m, tea.KeyEnter) // open the reading
		for m.current() != "菜单" && m.cursor < len(m.words)-1 {
			m = press(m, tea.KeyRight)
		}
		if m = press(m, tea.KeyEnter); !m.marked["菜单"] || m.saveErr != nil {
			t.Fatalf("mark failed: %v", m.saveErr)
		}
		m = press(m, tea.KeyEsc)
	}
	markMenu()
	markMenu()
	rows, err := db.Query(`SELECT interval_was FROM reviews WHERE card_id = ? ORDER BY rowid`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close() //nolint:errcheck // test
	var was []int
	for rows.Next() {
		var w int
		if err := rows.Scan(&w); err != nil {
			t.Fatal(err)
		}
		was = append(was, w)
	}
	if len(was) != 2 || was[0] != 30 || was[1] == 30 {
		t.Errorf("intervals before each mark %v; want [30, what the first mark left]", was)
	}
}
