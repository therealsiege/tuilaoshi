package fight

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
)

// A right answer whose review can't be saved isn't counted as this
// battle's review of the card, so the next right answer saves it.
func TestARightAnswerWhoseReviewFailsIsRecordedOnTheNext(t *testing.T) {
	store := testWiki(t, 4, 0)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards: %d, %v", len(cards), err)
	}
	q := &rpg.CombatQuestion{Card: cards[0]}
	dir := store.Progress
	if dir == "" {
		dir = store.Dir
	}
	// Open the progress file the way the store does, then make the card's review fail.
	if _, err := store.Wallet(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER full BEFORE INSERT ON reviews WHEN NEW.card_id = '` + q.Card.ID + `' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	var session model.Session
	reviewed := map[string]bool{}
	if err := Record(store, &session, reviewed, q, "a", true); err == nil {
		t.Fatal("a review that couldn't be saved said it was")
	}
	if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
		t.Fatal(err)
	}
	if err := Record(store, &session, reviewed, q, "a", true); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, q.Card.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("%d reviews saved for the card after the retry, want 1", n)
	}
	if err := Record(store, &session, reviewed, q, "a", true); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, q.Card.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("%d reviews saved after a third right answer, want 1 a battle", n)
	}
}
