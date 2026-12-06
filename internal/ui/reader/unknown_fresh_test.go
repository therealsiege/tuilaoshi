package reader

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// A word marked unknown while reading, never reviewed before, is a new
// word met today, whatever its page's frontmatter says: it counts among
// today's new words, so it doesn't let another one in.
func TestAWordMarkedUnknownCountsAsLearnedToday(t *testing.T) {
	m := openRestaurant(t) // food.md has review_interval: 10 in its frontmatter
	before, err := m.store.NewToday(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	if m = press(m, tea.KeyEnter); !m.marked["菜单"] {
		t.Fatalf("not marked: %q %v", m.status, m.saveErr)
	}
	after, err := m.store.NewToday(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if after.Learned != before.Learned+1 {
		t.Errorf("new words learned today %d -> %d: the word marked unknown isn't counted", before.Learned, after.Learned)
	}
}
