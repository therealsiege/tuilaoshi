package festival

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// A festival's reward that fails to save is paid when the question is
// left, and the note then says it was paid, not that it wasn't saved.
func TestARewardPaidOnLeavingSaysSo(t *testing.T) {
	m := festivalOn(t, "2026-12-22")
	dir := m.store.Progress
	if dir == "" {
		dir = m.store.Dir
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	// Fail any write that adds the festival's own claim, not its questions'.
	claim := "- festival:" + m.occ.Year()
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`CREATE TRIGGER full_` + op + ` BEFORE ` + op + ` ON docs WHEN NEW.body LIKE '%` + claim + `' || char(10) || '%' OR NEW.body LIKE '%` + claim + `' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
	}
	for i := range m.occ.Questions {
		m, _ = m.Update(press(string(rune('1' + i))))
		m, _ = m.Update(press(string(rune('1' + m.right))))
		if i < len(m.occ.Questions)-1 {
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
	}
	if !strings.Contains(m.note, "wasn't saved") || m.claimed {
		t.Fatalf("the reward's save failed: note %q, claimed %v", m.note, m.claimed)
	}
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`DROP TRIGGER full_` + op); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	w, err := m.store.Wallet()
	if err != nil || w.Yuanbao != FestivalIngots {
		t.Fatalf("leaving the question didn't pay the reward: purse %+v %v", w, err)
	}
	if !m.claimed || strings.Contains(m.note, "wasn't saved") || !strings.Contains(m.note, "reward") {
		t.Errorf("the reward was paid, but the note says %q", m.note)
	}
}
