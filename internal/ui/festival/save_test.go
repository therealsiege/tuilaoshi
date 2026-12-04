package festival

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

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

// A right answer whose pay can't be saved isn't shown as paid, and can be
// given again.
func TestAnAnswerThatCantBeSavedIsAskedAgain(t *testing.T) {
	m := festivalOn(t, "2026-12-22")
	m, _ = m.Update(press("1"))
	restore := failSaves(t, m.store.Dir)
	right := press(string(rune('1' + m.right)))
	m, _ = m.Update(right)
	if m.answered >= 0 || strings.Contains(m.View(), "Right!") || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("an answer that wasn't saved:\n%s", m.View())
	}
	restore()
	m, _ = m.Update(right)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != QuestionPay || !strings.Contains(m.View(), "Right!") {
		t.Errorf("answered again: purse %+v %v\n%s", w, err, m.View())
	}
}

// A festival whose questions are all answered but whose reward wasn't
// saved pays it when the screen is next opened.
func TestAnUnpaidFestivalPaysWhenOpened(t *testing.T) {
	m := festivalOn(t, "2026-12-22")
	for i := range m.occ.Questions {
		if err := m.store.FinishQuest(m.questID(i), wiki.Wallet{}); err != nil {
			t.Fatal(err)
		}
	}
	m = m.Refresh()
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != FestivalPay || w.Yuanbao != FestivalIngots || !m.claimed {
		t.Errorf("reopened: purse %+v %v, claimed %v", w, err, m.claimed)
	}
}
