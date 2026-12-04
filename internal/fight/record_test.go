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
	reviewed := Reviewed{}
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

// A word missed twice in one battle is one lapse: the first miss already
// made it due tomorrow. A miss after a right answer still counts, logged
// from where that answer left the card.
func TestAWordMissedTwiceInABattleLapsesOnce(t *testing.T) {
	store := testWiki(t, 4, 0)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) < 2 {
		t.Fatalf("cards: %d, %v", len(cards), err)
	}
	var session model.Session
	reviewed := Reviewed{}
	missed := &rpg.CombatQuestion{Card: cards[0]}
	for range 2 {
		if err := Record(store, &session, reviewed, missed, "x", false); err != nil {
			t.Fatal(err)
		}
	}
	hitThenMissed := &rpg.CombatQuestion{Card: cards[1]}
	if err := Record(store, &session, reviewed, hitThenMissed, "a", true); err != nil {
		t.Fatal(err)
	}
	if err := Record(store, &session, reviewed, hitThenMissed, "x", false); err != nil {
		t.Fatal(err)
	}
	if len(session.Items) != 4 {
		t.Errorf("%d answers logged in the session, want all 4", len(session.Items))
	}

	dir := store.Progress
	if dir == "" {
		dir = store.Dir
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	var reviews, lapses int
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, missed.Card.ID).Scan(&reviews); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT lapses FROM schedules WHERE card_id = ?`, missed.Card.ID).Scan(&lapses); err != nil {
		t.Fatal(err)
	}
	if reviews != 1 || lapses != 1 {
		t.Errorf("a word missed twice: %d reviews and %d lapses, want 1 and 1", reviews, lapses)
	}

	rows, err := db.Query(`SELECT interval_was, interval_now FROM reviews WHERE card_id = ? ORDER BY rowid`, hitThenMissed.Card.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close() //nolint:errcheck // test
	var log [][2]int
	for rows.Next() {
		var was, now int
		if err := rows.Scan(&was, &now); err != nil {
			t.Fatal(err)
		}
		log = append(log, [2]int{was, now})
	}
	if len(log) != 2 {
		t.Fatalf("a hit then a miss: %d reviews, want 2", len(log))
	}
	if log[1][0] != log[0][1] {
		t.Errorf("the miss after a hit was logged from interval %d, want %d, where the hit left it", log[1][0], log[0][1])
	}
}
