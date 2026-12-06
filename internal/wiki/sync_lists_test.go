package wiki

import (
	"testing"
	"time"
)

func syncAll(t *testing.T, root string, stores ...*Store) {
	t.Helper()
	names := []string{"phone", "mac"}
	for i, s := range stores {
		if err := s.Sync(root, names[i%2]); err != nil {
			t.Fatal(err)
		}
	}
}

// A mock test sat on each device before either syncs: both sittings stay,
// on both, oldest first.
func TestMockSittingsFromTwoDevicesAreBothKept(t *testing.T) {
	root := t.TempDir()
	phone, mac := newTestStore(t), newTestStore(t)
	if err := phone.SaveMockSitting(MockSitting{Date: "2026-12-05", Level: 3, Total: 200, Max: 300}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond) // docs are stamped to the second
	if err := mac.SaveMockSitting(MockSitting{Date: "2026-12-06", Level: 4, Total: 150, Max: 300}); err != nil {
		t.Fatal(err)
	}
	syncAll(t, root, phone, mac, phone)
	for name, s := range map[string]*Store{"phone": phone, "mac": mac} {
		got, err := s.MockSittings()
		if err != nil || len(got) != 2 || got[0].Date != "2026-12-05" || got[1].Date != "2026-12-06" {
			t.Errorf("%s sittings %+v (%v): want both, oldest first", name, got, err)
		}
	}
	// Syncing again changes nothing: the same sitting isn't added twice.
	syncAll(t, root, mac, phone)
	if got, _ := phone.MockSittings(); len(got) != 2 { //nolint:errcheck // checked above
		t.Errorf("%d sittings after another sync", len(got))
	}
}

// A letter from each device stays; one read on either is read.
func TestLettersFromTwoDevicesMerge(t *testing.T) {
	root := t.TempDir()
	phone, mac := newTestStore(t), newTestStore(t)
	if err := phone.SaveLetter(Letter{Week: "2026-11-30", Text: "信", English: "letter"}); err != nil {
		t.Fatal(err)
	}
	syncAll(t, root, phone, mac)
	if err := mac.SaveLetter(Letter{Week: "2026-11-30", Text: "信", English: "letter", Read: true}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	if err := phone.SaveLetter(Letter{Week: "2026-12-07", Text: "新信", English: "new letter"}); err != nil {
		t.Fatal(err)
	}
	syncAll(t, root, mac, phone)
	got, err := phone.Letters()
	if err != nil || len(got) != 2 || !got[0].Read || got[1].Week != "2026-12-07" {
		t.Errorf("phone letters %+v (%v): want both weeks, the first read", got, err)
	}
}

// A chapter told on each device stays, in order.
func TestStoryChaptersFromTwoDevicesMerge(t *testing.T) {
	root := t.TempDir()
	phone, mac := newTestStore(t), newTestStore(t)
	if err := mac.SaveStoryChapter(StoryChapter{Number: 1, Title: "第一回", Text: "一", Date: "2026-12-05"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	if err := phone.SaveStoryChapter(StoryChapter{Number: 2, Title: "第二回", Text: "二", Date: "2026-12-06"}); err != nil {
		t.Fatal(err)
	}
	syncAll(t, root, phone, mac, phone)
	got, err := phone.StoryChaptersTold()
	if err != nil || len(got) != 2 || got[0].Number != 1 || got[1].Number != 2 {
		t.Errorf("phone chapters %+v (%v): want 1 and 2", got, err)
	}
}
