package wiki

import (
	"sync"
	"testing"
	"time"
)

// The app calls the engine from many tasks at once; progress written by
// overlapping calls must all be kept.
func TestOverlappingEarningsAreAllKept(t *testing.T) {
	store := newTestStore(t)
	const n = 50
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if err := store.Earn(Wallet{Tongqian: 1}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if w, err := store.Wallet(); err != nil || w.Tongqian != n {
		t.Errorf("purse %d (%v) after %d overlapping earnings of 1", w.Tongqian, err, n)
	}
}

// The same holds for the study bookkeeping, and for edits of two documents
// at once (a purse and the study ahead), and through the phone's sync.
func TestOverlappingEditsOfEveryDocumentAreKept(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	const n = 40
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if err := store.StudyAhead(1, now); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := store.Earn(Wallet{Yuanbao: 1}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Go(func() {
		if err := store.Sync(t.TempDir(), "phone"); err != nil {
			t.Error(err)
		}
	})
	wg.Wait()
	rec, err := store.readStudy()
	if err != nil || rec.Ahead != n {
		t.Errorf("studied ahead %d (%v), want %d", rec.Ahead, err, n)
	}
	if w, err := store.Wallet(); err != nil || w.Yuanbao != n {
		t.Errorf("ingots %d (%v), want %d", w.Yuanbao, err, n)
	}
}
