package drill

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
// again, and the combo waits for it; rating it again saves it once.
func TestARatingThatFailsToSaveIsRatedAgain(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadCardsMsg{})
	m.input.SetValue(m.cards[m.current].English)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	state, before := m.state, m.cards[m.current]

	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER fail_review BEFORE INSERT ON reviews BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m.state != state || m.current != 0 || m.SaveErr() == nil || m.combo != 0 {
		t.Fatalf("after a failed save: state %v (was %v), card %d, combo %d, err %v; want the card still to rate", m.state, state, m.current, m.combo, m.SaveErr())
	}
	if got := m.cards[m.current]; got.ReviewInterval != before.ReviewInterval || !got.NextReview.Equal(before.NextReview) {
		t.Errorf("the unsaved rating rescheduled the card: %d %v, was %d %v", got.ReviewInterval, got.NextReview, before.ReviewInterval, before.NextReview)
	}
	if v := m.View(); !strings.Contains(v, "Rate it again") {
		t.Errorf("the failed save isn't shown:\n%s", v)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_review`); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m.state != stateDone || m.SaveErr() != nil {
		t.Errorf("rating again: state %v, err %v; want the deck done and saved", m.state, m.SaveErr())
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM reviews`).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d reviews saved (%v), want 1", n, err)
	}
}
