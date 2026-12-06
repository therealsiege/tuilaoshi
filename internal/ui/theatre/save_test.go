package theatre

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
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
	run := func(stmts ...string) {
		for _, q := range stmts {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER full_u BEFORE UPDATE ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full_i`, `DROP TRIGGER full_u`) }
}

// A listening drill that can't be saved says so, and esc tries again.
func TestAListeningDrillThatCantBeSavedIsKept(t *testing.T) {
	m := theatreWith(t, 0)
	playClip = func(string, time.Duration, time.Duration) error { return nil }
	m, _ = m.Update(enter)
	m, _ = m.Update(press("l"))
	if m.listen.drill.Type {
		m.listen.input.SetValue(m.eps[0].Lines[m.listen.drill.Line].Chinese)
		m, _ = m.Update(enter)
	} else {
		m, _ = m.Update(press(fmt.Sprint(m.listen.drill.Right + 1)))
	}
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.screen != screenListen || len(m.listen.session.Items) == 0 || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("a drill that wasn't saved: screen %d, %d answers\n%s", m.screen, len(m.listen.session.Items), m.View())
	}
	restore()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != 1 || m.screen != screenEpisode || !strings.Contains(m.note, "Listening saved") {
		t.Errorf("saved again: purse %+v %v, screen %d, note %q", w, err, m.screen, m.note)
	}
}

// A scene answered right whose reward can't be saved isn't shown as paid,
// and can be answered again.
func TestASceneThatCantBeSavedIsAskedAgain(t *testing.T) {
	m := theatreWith(t, 0)
	m, _ = m.Update(enter)
	m, _ = m.Update(enter)
	restore := failSaves(t, m.store.Dir)
	right := press(fmt.Sprint(m.scenes[0].Right + 1))
	m, _ = m.Update(right)
	if m.answered >= 0 || strings.Contains(m.View(), "Right") || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("a scene that wasn't saved:\n%s", m.View())
	}
	restore()
	m, _ = m.Update(right)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != episode.ScenePay || strings.Contains(m.View(), "disk full") {
		t.Errorf("answered again: purse %+v %v\n%s", w, err, m.View())
	}
}

// ↓ on an empty list leaves the cursor on the first episode to come.
func TestDownOnNoEpisodesKeepsTheCursor(t *testing.T) {
	m := New(uitest.Wiki(t, nil), nil)
	m.now = func() time.Time { return day }
	m = m.Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 0 {
		t.Errorf("cursor %d on an empty list", m.cursor)
	}
}

// An episode whose scenes are all answered but whose reward wasn't saved
// pays it when it's next opened.
func TestAnUnpaidFinishedEpisodePaysWhenOpened(t *testing.T) {
	m := theatreWith(t, 0)
	e := m.eps[0]
	for _, s := range e.Scenes() {
		if err := m.store.FinishQuest(e.QuestID(s.Index), wiki.Wallet{}); err != nil {
			t.Fatal(err)
		}
	}
	m = m.Refresh()
	m, _ = m.Update(enter)
	w, err := m.store.Wallet()
	if err != nil || w.Tongqian != episode.FinishCopper || w.Yuanbao != episode.FinishIngots || !strings.Contains(m.note, "Episode finished") {
		t.Errorf("opening a finished, unpaid episode: purse %+v %v, note %q", w, err, m.note)
	}
}
