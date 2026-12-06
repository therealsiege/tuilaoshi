package world

import (
	"context"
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
	run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full_i`) }
}

func TestAGateWhoseSealCantBeSavedStaysOpen(t *testing.T) {
	m := worldAt(t, 25).OpenTown("baoxiang")
	m, _ = m.Update(press("p"))
	restore := failSaves(t, m.store.Dir)
	for _, q := range m.gate.Questions {
		m.input.SetValue(q.Sample())
		m, _ = m.Update(enter)
	}
	if m.answered >= 0 || strings.Contains(m.View(), "宝象国 印") || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("a seal that wasn't saved:\n%s", m.View())
	}
	restore()
	m, _ = m.Update(enter) // the last answer is still there to give
	stamps, err := m.store.Stamps()
	if err != nil || len(stamps) != 1 || !strings.Contains(m.View(), "宝象国 印") || strings.Contains(m.View(), "disk full") {
		t.Errorf("given again: %v %v\n%s", stamps, err, m.View())
	}
}

func TestAPurchaseThatCantBeSavedIsAskedAgain(t *testing.T) {
	m := worldAt(t, 11)
	if err := m.store.Earn(wiki.Wallet{Tongqian: 100}); err != nil {
		t.Fatal(err)
	}
	m = m.openBuy(false)
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(press("1"))
	if m.buying.picked != -1 || !strings.Contains(m.View(), "disk full") || strings.Contains(m.View(), "Bought") {
		t.Fatalf("a purchase that wasn't saved:\n%s", m.View())
	}
	restore()
	m, _ = m.Update(press("1"))
	if !strings.Contains(m.View(), "Bought") || strings.Contains(m.View(), "disk full") {
		t.Errorf("bought again:\n%s", m.View())
	}
}

func TestARequestWhoseAnswerCantBeSavedStaysOpen(t *testing.T) {
	m := worldAt(t, 11)
	for i, q := range m.towns[m.town].Quests {
		if !q.Writing() && !q.Hunting() {
			m.quest = i
			break
		}
	}
	m = m.openQuest()
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(press(itoa(m.right + 1)))
	if m.answered != -1 || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("an answer that wasn't saved:\n%s", m.View())
	}
	restore()
	m, _ = m.Update(press(itoa(m.right + 1)))
	if m.answered != m.right || strings.Contains(m.View(), "disk full") {
		t.Errorf("answered again:\n%s", m.View())
	}
}

func TestAWritingAnswerWhosePayCantBeSavedCanBeSentAgain(t *testing.T) {
	m := worldAt(t, 11)
	m.grader = func(context.Context, string, string, string) (int, string, error) {
		return 2, "好 good", nil
	}
	for i, q := range m.towns[0].Quests {
		if q.Writing() {
			m.quest = i
		}
	}
	m, _ = m.Update(enter)
	m.input.SetValue("大便宜")
	send := func() {
		t.Helper()
		m2, cmd := m.Update(enter)
		if cmd == nil {
			t.Fatalf("nothing sent:\n%s", m2.View())
		}
		m, _ = m2.Update(cmd())
	}
	restore := failSaves(t, m.store.Dir)
	send()
	if m.answered > 0 || strings.Contains(m.View(), "pays you") || !strings.Contains(m.View(), "disk full") {
		t.Fatalf("a payment that wasn't saved:\n%s", m.View())
	}
	restore()
	send()
	w, err := m.store.Wallet()
	if err != nil || w.Tongqian != 40 || !strings.Contains(m.View(), "pays you 40") || strings.Contains(m.View(), "disk full") {
		t.Errorf("sent again: purse %+v %v\n%s", w, err, m.View())
	}
}
