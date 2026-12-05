package shrine

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// A staff bought and paid for that can't be put on shows the purse after
// paying, and the staff as owned, not still for sale (#629).
func TestABuyThatCantBePutOnShowsThePursePaid(t *testing.T) {
	m := pick(t, shrineWith(t, 100), "peach-staff")
	dir := m.store.Progress // empty means the wiki's own folder
	if dir == "" {
		dir = m.store.Dir
	}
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
	run(`CREATE TRIGGER wear BEFORE UPDATE ON docs WHEN NEW.name = 'journey.yaml' AND NEW.body LIKE '%worn:%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	m, _ = m.Update(enter)
	run(`DROP TRIGGER wear`)
	if !m.noteErr || !strings.Contains(m.note, "could not put it on") {
		t.Fatalf("note %q; want the buy that couldn't be put on", m.note)
	}
	if m.shelf.Wallet.Tongqian != 20 || !m.shelf.Owns("peach-staff") {
		t.Errorf("purse %+v, owns the staff %v; want 20 left and the staff owned", m.shelf.Wallet, m.shelf.Owns("peach-staff"))
	}
}
