package review

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A rating that fails to save keeps the card, unchanged, to be rated
// again; rating it again saves it once.
func TestARatingThatFailsToSaveIsRatedAgain(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadDueMsg{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.input.SetValue(m.items[m.cursor].English)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	before := m.items[m.cursor]

	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER fail_review BEFORE INSERT ON reviews BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m.state != stateDifficulty || m.cursor != 0 || m.SaveErr() == nil {
		t.Fatalf("after a failed save: state %v, cursor %d, err %v; want the card still to rate", m.state, m.cursor, m.SaveErr())
	}
	if got := m.items[m.cursor]; got.ReviewInterval != before.ReviewInterval || !got.NextReview.Equal(before.NextReview) {
		t.Errorf("the unsaved rating rescheduled the card: %d %v, was %d %v", got.ReviewInterval, got.NextReview, before.ReviewInterval, before.NextReview)
	}
	if v := m.View(); !strings.Contains(v, "Rate it again") {
		t.Errorf("the failed save isn't shown:\n%s", v)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_review`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m.SaveErr() != nil {
		t.Errorf("rating again didn't clear the error: %v", m.SaveErr())
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM reviews`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d reviews saved (%v), want 1", n, err)
	}
	if len(m.session.Items) > 1 {
		t.Errorf("session items %+v, want the one rating", m.session.Items)
	}
}
