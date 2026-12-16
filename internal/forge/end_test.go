package forge

import (
	"database/sql"
	"math/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A round whose materials can't be saved keeps them, and ending it again
// saves them without saving its answers twice.
func TestARoundWhoseMaterialsFailSavesThemWhenEndedAgain(t *testing.T) {
	s := roundStore(t)
	now := time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local)
	r, err := NewRound(s, rand.New(rand.NewSource(1)), now, func(c model.Card) bool { return c.Chinese != "好" })
	if err != nil {
		t.Fatal(err)
	}
	if err := r.AddParts(s, map[string][]string{"河": {"氵", "可"}, "林": {"木", "木"}}); err != nil {
		t.Fatal(err)
	}
	if !r.Start() {
		t.Fatal("nothing to forge")
	}
	pick(&r, r.Parts())
	r.Strike(s, now)
	if r.Earned() == "" {
		t.Fatal("the right parts earned nothing")
	}
	dir := s.Progress
	if dir == "" {
		dir = s.Dir
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER full BEFORE INSERT ON docs WHEN NEW.name = 'journey.yaml' AND NEW.body LIKE '%materials:%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if err := r.End(s, now); err == nil {
		t.Fatal("materials that couldn't be saved said they were")
	}
	if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
		t.Fatal(err)
	}
	if err := r.End(s, now); err != nil {
		t.Fatal(err)
	}
	mats, err := s.Materials()
	if err != nil || len(mats) != 1 {
		t.Errorf("materials after ending again: %v %v", mats, err)
	}
	pages := s.Pages
	if pages == "" {
		pages = s.Dir
	}
	if sessions, err := filepath.Glob(filepath.Join(pages, "sessions", "*.md")); err != nil || len(sessions) != 1 {
		t.Errorf("%d sessions saved, want 1 (%v)", len(sessions), err)
	}
}
