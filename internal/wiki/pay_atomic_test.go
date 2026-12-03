package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A session's pay is saved in one write with the cards it pays for: when
// the coins can't be saved, the cards aren't marked paid either, so the
// session saved again still pays them (#740).
func TestASessionsPayIsSavedWithTheCardsItPays(t *testing.T) {
	store := NewStore(t.TempDir())
	if _, err := store.Wallet(); err != nil { // opens the progress
		t.Fatal(err)
	}
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TRIGGER full_i BEFORE INSERT ON docs WHEN NEW.name = 'journey.yaml' BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER full_u BEFORE UPDATE ON docs WHEN NEW.name = 'journey.yaml' BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	// It ends now, so it counts today even when run just before midnight.
	sess := model.Session{StartedAt: now.Add(-time.Minute), EndedAt: now, Type: "review", CardsTotal: 1, CardsCorrect: 1,
		Items: []model.SessionItem{{CardID: "characters/shu1.md", Correct: true}}}
	if err := store.WriteSession(sess); err == nil {
		t.Fatal("the session's pay was saved with the journey failing")
	}
	for _, q := range []string{`DROP TRIGGER full_i`, `DROP TRIGGER full_u`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	if w, err := store.Wallet(); err != nil || w.Tongqian != 1 {
		t.Errorf("wallet %+v %v after saving again, want the card's 1 铜钱", w, err)
	}
	// Nor is the session kept twice: a save whose pay failed kept no file,
	// so the day counts its one answer once (#752).
	files, err := os.ReadDir(filepath.Join(store.pagesDir(), sessionsDir))
	if err != nil || len(files) != 1 {
		t.Errorf("%d session files (%v), want 1", len(files), err)
	}
	if got := store.TodayStats(time.Now()).CardsReviewed; got != 1 {
		t.Errorf("today counts %d answers, want 1", got)
	}
}
