package wiki

import (
	"testing"
	"time"
)

// Coins paid for study and for bounties are saved with study.yaml, through
// writeYAMLs rather than writeJourney; they must still reach the purse's
// ledger, or the next sync (which sets the coins from the ledger) drops
// them. The studio has 100 and syncs, earns 40 that way, the phone earns
// 1, and both sync: both should hold 141, not 101 (a bounty pays its own
// amount, so that case holds 100 + its pay + 1).
func TestSyncKeepsStudyAndBountyPay(t *testing.T) {
	for _, tc := range []struct {
		name string
		earn func(t *testing.T, s *Store)
	}{
		{"study", func(t *testing.T, s *Store) {
			if err := s.payForSession(answers(time.Now(), 40, 0)); err != nil {
				t.Fatal(err)
			}
		}},
		{"bounty", func(t *testing.T, s *Store) {
			now := time.Now()
			b := BountiesFor(now.Format(dateFmt))[0]
			if err := s.Tally(b.ID, b.Target, now); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			studio, phone := newTestStore(t), newTestStore(t)
			if err := studio.Earn(Wallet{Tongqian: 100}); err != nil {
				t.Fatal(err)
			}
			syncBoth(t, root, studio, phone)

			tc.earn(t, studio)
			earned := purse(t, studio).Tongqian - 100
			if earned <= 0 {
				t.Fatalf("the %s path paid nothing", tc.name)
			}
			if err := phone.Earn(Wallet{Tongqian: 1}); err != nil {
				t.Fatal(err)
			}
			syncBoth(t, root, studio, phone)
			want := 100 + earned + 1
			for _, s := range []*Store{studio, phone} {
				if got := purse(t, s); got.Tongqian != want {
					t.Errorf("%s pay lost in sync: %d copper, want %d", tc.name, got.Tongqian, want)
				}
			}
		})
	}
}
