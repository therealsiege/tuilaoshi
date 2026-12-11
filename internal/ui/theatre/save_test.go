package theatre

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// failSaves makes every save of the journey fail until the returned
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

// A right answer whose pay can't be saved says so, isn't shown as paid,
// and can be given again.
func TestASceneWhosePayCantBeSavedIsAskedAgain(t *testing.T) {
	m := theatreWith(t, 0)
	m, _ = m.Update(enter)
	m, _ = m.Update(enter)
	right := press(fmt.Sprint(m.scenes[0].Right + 1))
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(right)
	if v := m.View(); !strings.Contains(v, "disk full") || strings.Contains(v, "Right!") {
		t.Fatalf("a pay that wasn't saved:\n%s", v)
	}
	restore()
	m, _ = m.Update(right)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != episode.ScenePay {
		t.Fatalf("answered again: purse %+v %v", w, err)
	}
	if v := m.View(); strings.Contains(v, "disk full") || !strings.Contains(v, "Right!") {
		t.Fatalf("after a save that worked:\n%s", v)
	}
}

// An episode whose every scene is answered but whose finish reward wasn't
// saved pays it when it is opened again.
func TestAFinishRewardThatWasntSavedIsPaidOnOpening(t *testing.T) {
	m := theatreWith(t, 0)
	e := m.eps[0]
	for _, s := range e.Scenes() {
		if err := m.store.FinishQuest(e.QuestID(s.Index), wiki.Wallet{}); err != nil {
			t.Fatal(err)
		}
	}
	m = m.Refresh()
	m, _ = m.Update(enter)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != episode.FinishCopper || w.Yuanbao != episode.FinishIngots {
		t.Fatalf("opened a finished episode: purse %+v %v", w, err)
	}
	if !strings.Contains(m.View(), "Episode finished!") {
		t.Errorf("the reward isn't shown:\n%s", m.View())
	}
}

// A listening drill whose session can't be saved says so and stays, and
// esc saves it once the save works.
func TestAListeningSessionThatCantBeSavedStays(t *testing.T) {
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
	pages := m.store.Pages
	if pages == "" {
		pages = m.store.Dir
	}
	sessions := filepath.Join(pages, "sessions")
	if err := os.WriteFile(sessions, nil, 0644); err != nil {
		t.Fatal(err)
	}
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	m, _ = m.Update(esc)
	if m.screen != screenListen || !strings.Contains(m.View(), "sessions") {
		t.Fatalf("a session that wasn't saved: screen %d\n%s", m.screen, m.View())
	}
	if err := os.Remove(sessions); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(esc)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != 1 || m.screen != screenEpisode {
		t.Fatalf("esc again: screen %d, purse %+v %v", m.screen, w, err)
	}
}
