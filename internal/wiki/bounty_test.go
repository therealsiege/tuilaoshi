package wiki

import (
	"testing"
	"time"
)

func TestBountiesChangeDailyAndPayOnce(t *testing.T) {
	days := map[string]bool{}
	for d := 0; d < 10; d++ {
		day := time.Date(2026, 11, 1+d, 0, 0, 0, 0, time.UTC).Format(dateFmt)
		b := BountiesFor(day)
		if len(b) != bountiesPerDay {
			t.Fatalf("%s has %d bounties", day, len(b))
		}
		days[b[0].ID+b[1].ID+b[2].ID] = true
	}
	if len(days) < 2 {
		t.Error("the same bounties every day")
	}

	rec, game := studyRecord{}, journeyRecord{}
	today := "2026-11-22"
	bounties := BountiesFor(today)
	for i, b := range bounties {
		tally(&rec, &game, today, b.ID, b.Target)
		tally(&rec, &game, today, b.ID, b.Target) // met twice, paid once
		if want := i + 1; len(rec.BountiesPaid) != want {
			t.Fatalf("after %d bounties, %d paid", want, len(rec.BountiesPaid))
		}
	}
	pay := 0
	for _, b := range bounties {
		pay += b.Pay
	}
	if game.Coins.Tongqian != pay || rec.Shields != 1 {
		t.Errorf("all bounties met: %d copper (want %d), %d shields (want 1)", game.Coins.Tongqian, pay, rec.Shields)
	}
	tally(&rec, &game, "2026-11-23", bounties[0].ID, 1)
	if len(rec.BountiesPaid) != 0 || rec.Tally[bounties[0].ID] != 1 {
		t.Errorf("a new day should start fresh: %+v", rec)
	}
}

func TestShieldCoversAMissedDay(t *testing.T) {
	store := NewStore(t.TempDir())
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	// Studied two days ago, missed yesterday, holding one shield.
	if err := store.WriteSession(answers(now.AddDate(0, 0, -2), 1, 0)); err != nil {
		t.Fatal(err)
	}
	if err := store.writeStudy(studyRecord{Shields: 1}); err != nil {
		t.Fatal(err)
	}
	if err := store.WriteSession(answers(now, 1, 0)); err != nil {
		t.Fatal(err)
	}
	if got := store.Streak(now); got != 3 {
		t.Errorf("streak %d, want 3 with yesterday shielded", got)
	}
	if _, shields, err := store.Bounties(time.Now()); err != nil || shields != 0 {
		t.Errorf("shields left %d %v, want 0", shields, err)
	}
	if err := store.deleteDoc(studyFile); err != nil {
		t.Fatal(err)
	}
	if got := store.Streak(now); got != 1 {
		t.Errorf("without the shield the streak is %d, want 1", got)
	}
}

// Tally counts toward its own day's bounties: a battle bounty met on a
// fixed day is paid that day, and the next day's tally starts fresh.
func TestTallyPaysOnItsDayAndTheNextStartsFresh(t *testing.T) {
	store := newTestStore(t)
	var day time.Time
	var battle Bounty
	for d := 1; d <= 30 && battle.ID == ""; d++ { // a day whose bounties include battles
		day = time.Date(2026, 11, d, 9, 0, 0, 0, time.Local)
		for _, b := range BountiesFor(day.Format(dateFmt)) {
			if b.ID == "battle_won" {
				battle = b
			}
		}
	}
	if battle.ID == "" {
		t.Fatal("no day in November has a battle bounty")
	}
	before, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	for range battle.Target {
		if err := store.Tally("battle_won", 1, day); err != nil {
			t.Fatal(err)
		}
	}
	after, err := store.Wallet()
	if err != nil || after.Tongqian-before.Tongqian != battle.Pay {
		t.Errorf("paid %d (%v), want %d", after.Tongqian-before.Tongqian, err, battle.Pay)
	}
	status := func(at time.Time) BountyStatus {
		t.Helper()
		got, _, err := store.Bounties(at)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range got {
			if b.ID == "battle_won" {
				return b
			}
		}
		return BountyStatus{}
	}
	if s := status(day); !s.Done {
		t.Errorf("on its day: %+v", s)
	}
	if s := status(day.AddDate(0, 0, 1)); s.Done || s.Have != 0 {
		t.Errorf("the next day: %+v, want a fresh tally", s)
	}
}
