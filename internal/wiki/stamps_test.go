package wiki

import (
	"testing"
	"time"
)

// Reviews stamped in other offsets (an iPhone in UTC, a Mac in Chicago)
// are counted by when they happened, not by how their text sorts.
func TestReviewTimesInOtherOffsetsCountByTheClock(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	s := gentleWiki(t)
	db, err := s.progress()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct{ card, at string }{
		{"a", "2026-11-29T23:30:00-06:00"}, // last night in Chicago
		{"b", "2026-11-30T01:00:00Z"},      // last night too: 19:00 in Chicago, though its text sorts after midnight
		{"c", "2026-11-30T08:00:00-06:00"}, // this morning
	} {
		if _, err := db.Exec(`INSERT INTO reviews (card_id, at, rating, interval_was, interval_now) VALUES (?, ?, 2, 0, 1)`, r.card, r.at); err != nil {
			t.Fatal(err)
		}
	}
	if err := reviewTimesInUTC(db); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE at NOT LIKE '%Z'`).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d stamps not in UTC (%v)", left, err)
	}
	var b string
	if err := db.QueryRow(`SELECT at FROM reviews WHERE card_id = 'a'`).Scan(&b); err != nil || b != "2026-11-30T05:30:00Z" {
		t.Errorf("a's stamp %q %v", b, err)
	}

	now := time.Date(2026, 11, 30, 9, 0, 0, 0, chicago)
	if n, err := s.firstReviewedToday(now); err != nil || n != 1 {
		t.Errorf("first reviewed today: %d %v, want 1 (c)", n, err)
	}
	if _, total, err := s.ReviewsBetween(time.Date(2026, 11, 29, 0, 0, 0, 0, chicago), time.Date(2026, 11, 30, 0, 0, 0, 0, chicago)); err != nil || total != 2 {
		t.Errorf("reviews yesterday: %d %v, want 2 (a, b)", total, err)
	}
}

func TestANewReviewIsStampedInUTC(t *testing.T) {
	if got := stamp(time.Date(2026, 11, 30, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))); got != "2026-11-30T00:00:00Z" {
		t.Errorf("stamp %q", got)
	}
	if got := inUTC("not a time"); got != "not a time" {
		t.Errorf("unparsed %q", got)
	}
}

// Sync keeps the schedule answered last, by the clock: here this device's
// last answer, stamped in Chicago, came after the other's in UTC although
// its text sorts first.
func TestSyncKeepsTheLaterAnswerAcrossOffsets(t *testing.T) {
	s := gentleWiki(t)
	db, err := s.progress()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO schedules (card_id, last_reviewed) VALUES ('a', '2026-11-30')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO reviews (card_id, at, rating, interval_was, interval_now) VALUES ('a', '2026-11-30T20:00:00-06:00', 2, 0, 1)`); err != nil {
		t.Fatal(err)
	}
	if err := reviewTimesInUTC(db); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck // read only
	if newerSchedule(tx, "a", "2026-11-30", "2026-11-30T23:00:00Z") {
		t.Error("their answer at 17:00 Chicago time beat ours at 20:00")
	}
	if !newerSchedule(tx, "a", "2026-11-30", "2026-12-01T03:00:00Z") {
		t.Error("their answer at 21:00 Chicago time lost to ours at 20:00")
	}
}
