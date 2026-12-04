package wiki

import (
	"testing"
	"time"
)

// A word kept on a page survives whatever its text holds: line breaks and
// bars, which would end a table's row or cell, don't reach the page.
func TestKeptWordsFitTheirRows(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	for name, keep := range map[string]func(*Store, Word) (bool, error){
		"idiom": func(s *Store, w Word) (bool, error) {
			n, err := s.AddIdioms([]Word{w}, now)
			return n == 1, err
		},
		"sentence": func(s *Store, w Word) (bool, error) { return s.AddSentenceCard(w, "他\r\n走了", now) },
	} {
		t.Run(name, func(t *testing.T) {
			store := NewStore(t.TempDir())
			t.Cleanup(func() { _ = store.Close() }) //nolint:errcheck // test cleanup
			w := Word{Chinese: "一心\n一意", Pinyin: "yīxīn\nyíyì", Meaning: "with one\nheart | mind\r\nfully"}
			if ok, err := keep(store, w); err != nil || !ok {
				t.Fatalf("kept %v, %v", ok, err)
			}
			if ok, err := keep(store, w); err != nil || ok {
				t.Errorf("kept the same word twice: %v, %v", ok, err)
			}
			cards, err := store.DrillableCards()
			if err != nil || len(cards) != 1 {
				t.Fatalf("cards %+v, %v; want one", cards, err)
			}
			c := cards[0]
			if c.Chinese != "一心 一意" || c.Pinyin != "yīxīn yíyì" || c.English != "with one heart / mind fully" {
				t.Errorf("card %q %q %q", c.Chinese, c.Pinyin, c.English)
			}
		})
	}
}
