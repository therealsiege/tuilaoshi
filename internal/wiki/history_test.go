package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func review(t *testing.T, store *Store, id string, d model.DrillDifficulty, at time.Time) {
	t.Helper()
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := findCard(t, cards, id)
	if err := store.RecordReview(&c, d, at); err != nil {
		t.Fatal(err)
	}
}

func TestHardWordsAreTheOnesMissedSixTimes(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	for range HardWordLapses {
		review(t, store, "characters/shu1.md", model.DiffAgain, now)
	}
	review(t, store, "vocabulary/food.md#米饭", model.DiffAgain, now)
	hard, err := store.HardWords()
	if err != nil || len(hard) != 1 || hard[0].CardID != "characters/shu1.md" || hard[0].Lapses != HardWordLapses {
		t.Errorf("hard words %+v %v", hard, err)
	}
}

func TestForecastAndRetention(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	review(t, store, "vocabulary/food.md#米饭", model.DiffAgain, now) // due tomorrow
	review(t, store, "characters/shu1.md", model.DiffGood, now)     // 3 × 2.5: due in 7 days
	f, err := store.DueForecast(now, 7)
	if err != nil || f[0] != 0 || f[1] != 1 {
		t.Errorf("forecast %v %v, want nothing today and 1 tomorrow", f, err)
	}
	if f, _ = store.DueForecast(now.AddDate(0, 0, 8), 1); f[0] != 2 { //nolint:errcheck // checked above
		t.Errorf("a week later both are due: %v", f)
	}
	right, total, err := store.Retention(now, 30)
	if err != nil || right != 1 || total != 2 {
		t.Errorf("retention %d/%d %v, want 1/2", right, total, err)
	}
}

func TestNewWordsWaitWhileTooManyAreDue(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	if why, err := store.NewWordsPaused(10, now); err != nil || why != "" {
		t.Fatalf("paused with nothing due: %q %v", why, err)
	}
	page := "---\ntype: vocabulary\n---\n\n| Word | Pinyin | English |\n|------|--------|---------|\n"
	var words []string
	for i := range PauseDue + 1 {
		w := string(rune('一'+i)) + string(rune('一'+i+200))
		words = append(words, w)
		page += "| " + w + " | yī | one |\n"
	}
	if err := os.WriteFile(filepath.Join(store.Dir, "vocabulary", "many.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range words {
		if _, err := db.Exec(`INSERT INTO schedules (card_id, last_reviewed, review_interval, next_review) VALUES (?, '2026-11-20', 1, '2026-11-21')`,
			"vocabulary/many.md#"+w); err != nil {
			t.Fatal(err)
		}
	}
	if why, err := store.NewWordsPaused(10, now); err != nil || why == "" {
		t.Errorf("not paused with %d due: %q %v", PauseDue+1, why, err)
	}
}

func TestKnownWordsLeaveTodayAndComeBackSpread(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	review(t, store, "vocabulary/food.md#米饭", model.DiffGood, now) // reviewed: keeps its schedule
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	n, err := store.MarkKnown(cards, now)
	if err != nil || n != len(cards)-1 {
		t.Fatalf("marked %d of %d %v, want all but the reviewed one", n, len(cards), err)
	}
	due, err := DueItems(store, now)
	if err != nil || len(due) != 0 {
		t.Errorf("due after marking known: %d %v", len(due), err)
	}
	cards, err = store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cards {
		days := int(c.NextReview.Sub(now).Hours()/24 + 0.5)
		if c.ID != "vocabulary/food.md#米饭" && (days < knownFrom || days > knownUntil) {
			t.Errorf("%s comes back in %d days, want %d-%d", c.ID, days, knownFrom, knownUntil)
		}
	}
	if ok, err := store.Assessed(); err != nil || !ok {
		t.Errorf("assessed %v %v", ok, err)
	}
}

func TestUsageIsCountedByDay(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local)
	for range 3 {
		if err := store.RecordUsage("claude-sonnet-5-5", 100, 50, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RecordUsage("claude-haiku-4-5", 10, 5, now); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordUsage("claude-haiku-4-5", 10, 5, now.AddDate(0, 0, -1)); err != nil {
		t.Fatal(err)
	}
	u, err := store.UsageOn(now)
	if err != nil || u.Calls != 4 || u.Input != 310 || u.Output != 155 {
		t.Errorf("today's usage %+v %v", u, err)
	}
}

// habitsOf is the review habits of reviews of 书 at the given times, read
// in loc.
func habitsOf(t *testing.T, loc *time.Location, times ...time.Time) Habits {
	t.Helper()
	store := newTestStore(t)
	for _, at := range times {
		review(t, store, "characters/shu1.md", model.DiffGood, at)
	}
	h, err := store.ReviewHabits(20, loc)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestReviewHabitsReadTheLearnersClock(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600) // stamps are kept in UTC; the hours are the learner's
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 11, day, hour, minute, 0, 0, loc) }
	for _, c := range []struct {
		name         string
		at           time.Time
		owl, earlier bool
	}{
		{"03:59", at(25, 3, 59), true, false},
		{"04:00", at(25, 4, 0), false, true},
		{"05:59", at(25, 5, 59), false, true},
		{"06:00", at(25, 6, 0), false, false},
	} {
		if h := habitsOf(t, loc, c.at); h.NightOwl != c.owl || h.EarlyBird != c.earlier {
			t.Errorf("%s: night owl %v, early bird %v", c.name, h.NightOwl, h.EarlyBird)
		}
	}
	// 2026-11-28 is a Saturday.
	if h := habitsOf(t, loc, at(28, 10, 0), at(30, 10, 0)); h.WeekendWarrior {
		t.Error("Saturday and Monday made a weekend")
	}
	if h := habitsOf(t, loc, at(28, 23, 30), at(29, 0, 30)); !h.WeekendWarrior {
		t.Error("late Saturday and just after midnight Sunday didn't")
	}
	many := make([]time.Time, 50)
	for i := range many {
		many[i] = at(25, 10, i)
	}
	if h := habitsOf(t, loc, many[:49]...); h.MostOneChar != 49 {
		t.Errorf("49 reviews of 书 counted %d", h.MostOneChar)
	}
	if h := habitsOf(t, loc, many...); h.MostOneChar != 50 {
		t.Errorf("50 reviews of 书 counted %d", h.MostOneChar)
	}
}

func TestReviewingAKnownWordIsNoNewWord(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) < 2 {
		t.Fatalf("%d cards %v", len(cards), err)
	}
	if _, err := store.MarkKnown(cards[:1], now); err != nil {
		t.Fatal(err)
	}
	later := now.AddDate(0, 0, knownUntil+1)
	known, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	for i := range known {
		if known[i].ID == cards[0].ID {
			if err := store.RecordReview(&known[i], model.DiffGood, later); err != nil {
				t.Fatal(err)
			}
		}
	}
	today, err := store.NewToday(later)
	if err != nil || today.Learned != 0 {
		t.Errorf("after reviewing a known word: learned %d %v, want 0", today.Learned, err)
	}
	fresh := cards[1]
	fresh.ReviewInterval = 0 // a new word, never scheduled
	if err := store.RecordReview(&fresh, model.DiffGood, later); err != nil {
		t.Fatal(err)
	}
	if today, err = store.NewToday(later); err != nil || today.Learned != 1 {
		t.Errorf("after a new word: learned %d %v, want 1", today.Learned, err)
	}
}

// pacific is a learner's zone far from UTC. The iPhone stamped its answers
// in UTC before #92, and answers synced from another device or made abroad
// carry other offsets: review times compare by the clock, not as text.
var pacific = time.FixedZone("UTC-8", -8*60*60)

func TestAnswersStampedInUTCCountOnTheirOwnDay(t *testing.T) {
	store := newTestStore(t)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	rice := findCard(t, cards, "vocabulary/food.md#米饭")
	rice.ReviewInterval = 0                                         // a new word
	lastNight := time.Date(2026, 12, 3, 22, 0, 0, 0, pacific).UTC() // 2026-12-04T06:00:00Z
	if err := store.RecordReview(&rice, model.DiffGood, lastNight); err != nil {
		t.Fatal(err)
	}

	today := time.Date(2026, 12, 4, 9, 0, 0, 0, pacific)
	if learned, err := store.firstReviewedToday(today); err != nil || learned != 0 {
		t.Errorf("a word learned last night counts %d against today's new words (%v), want 0", learned, err)
	}
	midnight := time.Date(2026, 12, 4, 0, 0, 0, 0, pacific)
	if _, total, err := store.ReviewsBetween(midnight, midnight.AddDate(0, 0, 1)); err != nil || total != 0 {
		t.Errorf("today has %d answers (%v), want 0", total, err)
	}
	if _, total, err := store.ReviewsBetween(midnight.AddDate(0, 0, -1), midnight); err != nil || total != 1 {
		t.Errorf("yesterday has %d answers (%v), want 1", total, err)
	}
}

func TestTheLatestAnswerIsLatestByTheClock(t *testing.T) {
	store := newTestStore(t)
	// The iPhone answers at 21:00 (stamped in UTC: 2026-11-03T05:00:00Z),
	// then the Mac at 22:00 (stamped 2026-11-02T22:00:00-08:00).
	nine := time.Date(2026, 11, 2, 21, 0, 0, 0, pacific)
	review(t, store, "vocabulary/food.md#米饭", model.DiffGood, nine.UTC())
	review(t, store, "vocabulary/food.md#米饭", model.DiffGood, nine.Add(time.Hour))

	// Another device's answer at 21:30 is older than this device's last.
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck // read-only
	if newerSchedule(tx, "vocabulary/food.md#米饭", "2026-11-02", nine.Add(30*time.Minute).Format(time.RFC3339)) {
		t.Error("an answer at 21:30 replaced the schedule of an answer at 22:00")
	}
}

// A later answer on a device in another time zone wins, even though its
// local date is earlier: the Mac in UTC+8 answers on 12-05 at 01:00
// (12-04T17:00Z), the iPhone in UTC-5 on 12-04 at 20:00 (12-05T01:00Z).
// An earlier answer from there still loses.
func TestALaterAnswerInAnotherZoneIsNewer(t *testing.T) {
	store := newTestStore(t)
	shanghai := time.FixedZone("UTC+8", 8*60*60)
	review(t, store, "vocabulary/food.md#米饭", model.DiffGood, time.Date(2026, 12, 5, 1, 0, 0, 0, shanghai))

	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck // read-only
	if !newerSchedule(tx, "vocabulary/food.md#米饭", "2026-12-04", "2026-12-05T01:00:00Z") {
		t.Error("an answer at 01:00Z lost to an answer at 17:00Z the day before")
	}
	if newerSchedule(tx, "vocabulary/food.md#米饭", "2026-12-04", "2026-12-04T09:00:00Z") {
		t.Error("an answer at 09:00Z replaced an answer at 17:00Z")
	}
	// An answer stamped weeks before its date (a date set from a page) doesn't decide.
	if !newerSchedule(tx, "vocabulary/food.md#米饭", "2026-12-06", "2026-11-01T09:00:00Z") {
		t.Error("a schedule from a later day lost because its last answer was weeks old")
	}
}

// Marking words known is all or nothing: when the study record can't be
// read, no word is marked, so "Could not mark them known" is true and a
// retry starts clean.
func TestMarkKnownMarksNothingWhenItFails(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	if err := store.writeDoc(studyFile, []byte("assessed: [not, a, date\n")); err != nil {
		t.Fatal(err)
	}
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.MarkKnown(cards, now); err == nil {
		t.Fatal("marked known over a study record that can't be read")
	}
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	var marked int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schedules`).Scan(&marked); err != nil || marked != 0 {
		t.Errorf("%d cards scheduled after a failed mark %v", marked, err)
	}
}

// A word whose page renamed it (or fixed its hanzi) leaves its old
// schedule row behind; that row is no card any more, so it isn't due.
func TestAWordGoneFromItsPageIsNotDue(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	review(t, store, "vocabulary/food.md#米饭", model.DiffAgain, now)
	for range HardWordLapses {
		review(t, store, "characters/shu1.md", model.DiffAgain, now)
	}
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE schedules SET card_id = 'vocabulary/food.md#米板' WHERE card_id = 'vocabulary/food.md#米饭'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE schedules SET card_id = 'characters/gone.md' WHERE card_id = 'characters/shu1.md'`); err != nil {
		t.Fatal(err)
	}
	if f, err := store.DueForecast(now.AddDate(0, 0, 1), 1); err != nil || f[0] != 0 {
		t.Errorf("forecast %v %v, want no card due", f, err)
	}
	if hard, err := store.HardWords(); err != nil || len(hard) != 0 {
		t.Errorf("hard words %+v %v, want none", hard, err)
	}
}
