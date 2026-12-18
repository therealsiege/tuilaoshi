package wiki

import (
	"slices"
	"strings"
	"testing"
)

func syncBoth(t *testing.T, root string, a, b *Store) {
	t.Helper()
	for _, step := range []struct {
		s    *Store
		name string
	}{{a, "studio"}, {b, "phone"}, {a, "studio"}} {
		if err := step.s.Sync(root, step.name); err != nil {
			t.Fatal(err)
		}
	}
}

func purse(t *testing.T, s *Store) Wallet {
	t.Helper()
	w, err := s.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// #133: coins earned on two devices between syncs are all kept, and a
// purchase on one counts against coins earned on the other.
func TestSyncKeepsCoinsFromBothDevices(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	if err := studio.Earn(Wallet{Tongqian: 100}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	if got := purse(t, phone); got.Tongqian != 100 {
		t.Fatalf("the phone should have the studio's 100: %+v", got)
	}

	if err := phone.Earn(Wallet{Tongqian: 30}); err != nil {
		t.Fatal(err)
	}
	if err := studio.Earn(Wallet{Tongqian: 20, Yuanbao: 1}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	for _, s := range []*Store{studio, phone} {
		if got := purse(t, s); got != (Wallet{Tongqian: 150, Yuanbao: 1}) {
			t.Errorf("both devices' coins should be kept: %+v", got)
		}
	}

	if err := phone.Spend(Wallet{Tongqian: 50}); err != nil {
		t.Fatal(err)
	}
	if err := studio.Earn(Wallet{Tongqian: 10}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	syncBoth(t, root, studio, phone) // syncing again counts nothing twice
	for _, s := range []*Store{studio, phone} {
		if got := purse(t, s); got != (Wallet{Tongqian: 110, Yuanbao: 1}) {
			t.Errorf("a purchase and an earning on two devices should both count: %+v", got)
		}
	}
}

// A purse saved before the ledger becomes its base, once, not once per device.
func TestSyncMigratesAnOldPurse(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	for _, s := range []*Store{studio, phone} {
		if err := s.writeDoc(journeyFile, []byte("cleared: {}\ncoins:\n  tongqian: 100\n")); err != nil {
			t.Fatal(err)
		}
	}
	syncBoth(t, root, studio, phone)
	if got := purse(t, phone); got.Tongqian != 100 {
		t.Fatalf("an old purse synced should stay 100: %+v", got)
	}
	if err := studio.Earn(Wallet{Tongqian: 5}); err != nil {
		t.Fatal(err)
	}
	if err := phone.Earn(Wallet{Tongqian: 7}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	for _, s := range []*Store{studio, phone} {
		if got := purse(t, s); got.Tongqian != 112 {
			t.Errorf("earnings after the upgrade should add to the old purse: %+v", got)
		}
	}
}

// Sets are unioned, counters take the maximum, and days the later one.
func TestSyncMergesJourneyFieldByField(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	edit := func(s *Store, f func(*journeyRecord)) {
		t.Helper()
		rec, err := s.readJourney()
		if err != nil {
			t.Fatal(err)
		}
		f(&rec)
		if err := s.writeJourney(rec); err != nil {
			t.Fatal(err)
		}
	}
	edit(studio, func(r *journeyRecord) {
		r.Cleared[1] = "2026-12-01"
		r.Owned = []string{"staff"}
		r.Bonds = map[string]int{"wukong": 5, "bajie": 2}
		r.Alms = map[string]string{"town1": "2026-12-03"}
		r.Wounds = 4
	})
	edit(phone, func(r *journeyRecord) {
		r.Cleared[1] = "2026-12-02"
		r.Cleared[2] = "2026-12-04"
		r.Owned = []string{"robe"}
		r.Bonds = map[string]int{"wukong": 3, "bajie": 6}
		r.Alms = map[string]string{"town1": "2026-12-01", "town2": "2026-12-02"}
		r.Diary = []DiaryEntry{{Date: "2026-12-02", Text: "路上"}}
	})
	syncBoth(t, root, studio, phone)
	for _, s := range []*Store{studio, phone} {
		rec, err := s.readJourney()
		if err != nil {
			t.Fatal(err)
		}
		if rec.Cleared[1] != "2026-12-01" || rec.Cleared[2] != "2026-12-04" {
			t.Errorf("cleared stages should be unioned, first clear kept: %v", rec.Cleared)
		}
		if !slices.Contains(rec.Owned, "staff") || !slices.Contains(rec.Owned, "robe") {
			t.Errorf("gear owned on either device should be kept: %v", rec.Owned)
		}
		if rec.Bonds["wukong"] != 5 || rec.Bonds["bajie"] != 6 {
			t.Errorf("bonds should take the maximum: %v", rec.Bonds)
		}
		if rec.Alms["town1"] != "2026-12-03" || rec.Alms["town2"] != "2026-12-02" {
			t.Errorf("alms days should take the later day: %v", rec.Alms)
		}
		if len(rec.Diary) != 1 {
			t.Errorf("the diary entry should be on both, once: %v", rec.Diary)
		}
	}
}

func TestSyncMergesStudyFieldByField(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	if err := studio.writeStudy(studyRecord{
		PaidDay: "2026-12-05", PaidCards: []string{"a"},
		TallyDay: "2026-12-05", Tally: map[string]int{"fresh": 4, "streak": 1}, BountiesPaid: []string{"b1"},
		Shielded: []string{"2026-11-30"}, DailyPaid: "2026-12-04",
	}); err != nil {
		t.Fatal(err)
	}
	if err := phone.writeStudy(studyRecord{
		PaidDay: "2026-12-05", PaidCards: []string{"b"},
		TallyDay: "2026-12-05", Tally: map[string]int{"fresh": 2, "streak": 3}, BountiesPaid: []string{"b2"},
		Shielded: []string{"2026-11-20"}, DailyPaid: "2026-12-05",
	}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	for _, s := range []*Store{studio, phone} {
		rec, err := s.readStudy()
		if err != nil {
			t.Fatal(err)
		}
		if len(rec.PaidCards) != 2 || len(rec.BountiesPaid) != 2 || len(rec.Shielded) != 2 {
			t.Errorf("the day's paid cards, bounties paid and shielded days should be unioned: %+v", rec)
		}
		if rec.Tally["fresh"] != 4 || rec.Tally["streak"] != 3 {
			t.Errorf("the day's tallies should take the maximum: %v", rec.Tally)
		}
		if rec.DailyPaid != "2026-12-05" {
			t.Errorf("the daily bonus day should be the later: %q", rec.DailyPaid)
		}
	}

	// A new day on one device replaces the old day's tally.
	if err := phone.writeStudy(studyRecord{TallyDay: "2026-12-06", Tally: map[string]int{"fresh": 1}}); err != nil {
		t.Fatal(err)
	}
	syncBoth(t, root, studio, phone)
	if rec, err := studio.readStudy(); err != nil || rec.TallyDay != "2026-12-06" || rec.Tally["fresh"] != 1 || rec.BountiesPaid != nil {
		t.Errorf("the later day's tally should win whole: %+v %v", rec, err)
	}
}

// A field a newer build added, unknown here, survives the merge.
func TestSyncKeepsFieldsItDoesNotKnow(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	if err := studio.Earn(Wallet{Tongqian: 1}); err != nil {
		t.Fatal(err)
	}
	if err := phone.writeDoc(journeyFile, []byte("cleared: {}\nfuture_field: kept\n")); err != nil {
		t.Fatal(err)
	}
	if err := studio.Sync(root, "studio"); err != nil {
		t.Fatal(err)
	}
	if err := phone.Sync(root, "phone"); err != nil {
		t.Fatal(err)
	}
	body, _, err := phone.readDoc(journeyFile)
	if err != nil || !strings.Contains(string(body), "future_field: kept") {
		t.Errorf("an unknown field was dropped: %s %v", body, err)
	}
}

// A set's paid members are unioned like Claimed: members paid on either
// device are kept, so neither device pays them again.
func TestSyncKeepsMembersPaidOnBothDevices(t *testing.T) {
	root := t.TempDir()
	studio, phone := newTestStore(t), newTestStore(t)
	if ok, err := studio.ClaimMembers("pilgrims", []string{"wukong"}, Wallet{Tongqian: 100}); err != nil || !ok {
		t.Fatalf("claim: %v %v", ok, err)
	}
	syncBoth(t, root, studio, phone)

	each := Wallet{Tongqian: 10}
	if n, err := studio.PayMembers("pilgrims", []string{"wukong", "bajie"}, each); err != nil || n != 1 {
		t.Fatalf("studio pays bajie: %d %v", n, err)
	}
	if n, err := phone.PayMembers("pilgrims", []string{"wukong", "wujing"}, each); err != nil || n != 1 {
		t.Fatalf("phone pays wujing: %d %v", n, err)
	}
	syncBoth(t, root, studio, phone)
	for _, s := range []*Store{studio, phone} {
		c, err := s.Collection()
		if err != nil {
			t.Fatal(err)
		}
		got := slices.Sorted(slices.Values(c.Paid["pilgrims"]))
		if !slices.Equal(got, []string{"bajie", "wujing", "wukong"}) {
			t.Errorf("members paid on either device should be kept: %v", c.Paid)
		}
		if n, err := s.PayMembers("pilgrims", []string{"wukong", "bajie", "wujing"}, each); err != nil || n != 0 {
			t.Errorf("no member should be paid twice: paid %d (%v)", n, err)
		}
		if got := purse(t, s); got.Tongqian != 120 {
			t.Errorf("the claim and two members should be paid once each: %+v", got)
		}
	}
}
