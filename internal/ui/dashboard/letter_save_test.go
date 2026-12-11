package dashboard

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A letter whose reading can't be saved stays unread, and opening it again
// saves it read.
func TestALetterWhoseReadingFailsIsSavedOnTheNextOpening(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	monday := time.Date(2026, 11, 30, 9, 0, 0, 0, time.Local)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RecordReview(&cards[0], model.DiffGood, monday.AddDate(0, 0, -3)); err != nil {
		t.Fatal(err)
	}
	m := New(store, nil)
	m.now = func() time.Time { return monday }
	m = m.SetSize(110, 40).Refresh()
	if m.letter == nil || m.letter.Read {
		t.Fatalf("no unread letter: %+v", m.letter)
	}

	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	n := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}
	m, _ = m.Update(n)
	if m.loadErr == nil || m.letter.Read {
		t.Errorf("a reading that wasn't saved: err %v, read %v", m.loadErr, m.letter.Read)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, err := db.Exec(`DROP TRIGGER full_i`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(n)
	if letters, err := store.Letters(); err != nil || len(letters) != 1 || !letters[0].Read || !m.letter.Read {
		t.Errorf("opened again, the letter isn't saved read: %+v %v", letters, err)
	}
}
