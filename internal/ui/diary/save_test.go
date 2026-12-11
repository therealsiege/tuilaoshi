package diary

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// failSaves makes every save of the progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, dir string) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	run := func(q string) {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full_i`) }
}

// A graded entry that can't be saved isn't shown as kept: it stays on the
// screen, and enter saves it, with its morale, without another grade (#488).
func TestAGradedEntryThatCantBeSavedIsSavedOnEnter(t *testing.T) {
	m := diaryWith(t, 2)
	tr, _, err := journey.LoadTrail(m.store, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr.Morale[journey.Master] = 50
	if err := m.store.SaveTrail(tr); err != nil {
		t.Fatal(err)
	}
	restore := failSaves(t, m.store.Dir)
	m = write(t, m, "今天我们走了很远的路。")
	if m.written || m.saveErr == nil || !strings.Contains(m.View(), "enter saves it again") {
		t.Fatalf("an entry that wasn't saved: written %v, err %v\n%s", m.written, m.saveErr, m.View())
	}
	if v := uitest.Plain(m.View()); !strings.Contains(v, "Could not save the entry: ") || strings.Contains(v, "Could not read") {
		t.Errorf("a failed save reads as a failed read:\n%s", v)
	}
	if entries, err := m.store.Diary(); err != nil || len(entries) != 0 {
		t.Fatalf("entries %+v %v", entries, err)
	}
	restore()
	m.grader = nil // no second grade
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil || !m.written || m.saveErr != nil {
		t.Fatalf("enter didn't save the graded entry: written %v, err %v, cmd %v", m.written, m.saveErr, cmd != nil)
	}
	entries, err := m.store.Diary()
	if err != nil || len(entries) != 1 || entries[0].Score != 2 || entries[0].Text != "今天我们走了很远的路。" {
		t.Fatalf("entries %+v %v", entries, err)
	}
	if tr, _, err = journey.LoadTrail(m.store, nil); err != nil || tr.Morale[journey.Master] != 60 {
		t.Errorf("morale %d %v, want 60", tr.Morale[journey.Master], err)
	}
}

// An entry graded but not saved is saved when the diary is left, as when
// the game quits; one that still can't be saved is reported (#727).
func TestAnUnsavedEntryIsSavedOnLeaving(t *testing.T) {
	m := diaryWith(t, 2)
	restore := failSaves(t, m.store.Dir)
	m = write(t, m, "今天我们走了很远的路。")
	if m.written {
		t.Fatal("the entry was saved with saves failing")
	}
	if m = m.Leave(); m.SaveErr() == nil {
		t.Error("leaving with saves still failing reports nothing")
	}
	restore()
	if m = m.Leave(); m.SaveErr() != nil || !m.written {
		t.Fatalf("leaving: err %v, written %v; want the entry saved", m.SaveErr(), m.written)
	}
	if entries, err := m.store.Diary(); err != nil || len(entries) != 1 {
		t.Errorf("entries %+v %v, want the one", entries, err)
	}
}
