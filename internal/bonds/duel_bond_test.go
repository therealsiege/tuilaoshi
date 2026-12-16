package bonds

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

// A link's bond point that can't be saved is kept, and saved with the next
// link that can be (#863).
func TestADuelBondThatCantBeSavedIsSavedLater(t *testing.T) {
	s := storeWith(t, "cleared: {}\n")
	d := NewDuel(wukong(t, s), now)
	reply := func(text string) claude.IdiomTurn {
		return claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: text}}
	}
	if err := d.Apply(s, reply("一心一意"), "", false, now); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", "file:"+filepath.Join(s.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	exec(`CREATE TRIGGER full_u BEFORE UPDATE ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	if err := d.Apply(s, reply("意气风发"), "意马心猿", false, now); err == nil {
		t.Fatal("a bond that couldn't be saved went unreported")
	}
	exec(`DROP TRIGGER full_i`)
	exec(`DROP TRIGGER full_u`)

	if err := d.Apply(s, reply("发愤图强"), "猿啼鹤唳", false, now); err != nil {
		t.Fatal(err)
	}
	points, err := s.BondPoints()
	if err != nil || points["孙悟空"] != 2 {
		t.Errorf("bond %d (%v) after two links, one first saved late: want 2", points["孙悟空"], err)
	}
}
