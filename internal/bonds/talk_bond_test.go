package bonds

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// A reply's bond points that can't be saved are kept, said to be kept,
// and saved with the next reply that can be (#867).
func TestATalkBondThatCantBeSavedIsSavedLater(t *testing.T) {
	s := storeWith(t, "cleared: {8: \"2026-11-01\"}\n")
	tk := CompanionTalk(wukong(t, s), nil)
	tk.Say(journey.TalkOpener)
	if _, err := tk.Heard(s, "小兄弟，今天走了多少路？\nBOND: 0", now); err != nil {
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
	tk.Say("我们走了很远")
	note, err := tk.Heard(s, "不错！\nBOND: 2", now)
	if err == nil || !strings.Contains(note, "bond") {
		t.Fatalf("a bond that couldn't be saved: note %q, err %v", note, err)
	}
	exec(`DROP TRIGGER full_i`)
	exec(`DROP TRIGGER full_u`)

	tk.Say("明天再走")
	note, err = tk.Heard(s, "好！\nBOND: 1", now)
	points, perr := s.BondPoints()
	if err != nil || perr != nil || points["孙悟空"] != 3 || tk.Gained != 3 || note != "Bond +3 with 孙悟空" {
		t.Errorf("the next reply saves both: note %q, err %v, bonds %v (%v), gained %d", note, err, points, perr, tk.Gained)
	}
}
