package collection

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func collectionWiki(t *testing.T) Model {
	t.Helper()
	page := func(ch, rad, interval string) string {
		return "---\ntype: character\nreview_interval: " + interval +
			"\n---\n\n# " + ch + "\n\n- **Character**: " + ch + "\n- **Radical**: " + rad + "\n"
	}
	store := uitest.Wiki(t, map[string]string{
		"characters/he2.md":  page("河", "氵 water", "7"),
		"characters/hai3.md": page("海", "氵 water", "1"),
		"characters/huo3.md": page("火", "火 fire", "7"),
		"journey.yaml":       "cleared: {}\ndefeated: [熊山君]\n",
	})
	return New(store).SetSize(100, 30).Refresh()
}

var enter = tea.KeyMsg{Type: tea.KeyEnter}

func TestCollectionScreens(t *testing.T) {
	m := collectionWiki(t)
	uitest.Golden(t, "enemies", m.View())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	uitest.Golden(t, "characters", m.View())
}

func TestClaimACompleteSetOnce(t *testing.T) {
	m := collectionWiki(t)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if s := m.book.Sets[tabCharacters][m.cursor[tabCharacters]]; s.ID != "radical-氵" {
		t.Fatalf("first set is %s, want the larger water family", s.ID)
	}
	m, _ = m.Update(enter)
	if !m.noteErr || !strings.Contains(m.note, "1 more") {
		t.Errorf("claiming an incomplete set: %q", m.note)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // fire: 火 is mastered
	m, _ = m.Update(enter)
	w, err := m.store.Wallet()
	if m.noteErr || err != nil || w.Yuanbao != 1 || w.Tongqian != 10 {
		t.Fatalf("claiming fire: %q, purse %+v %v", m.note, w, err)
	}
	m, _ = m.Update(enter)
	if w, err := m.store.Wallet(); err != nil || w.Yuanbao != 1 || !strings.Contains(m.note, "Already") {
		t.Errorf("claimed twice: %q, purse %+v", m.note, w)
	}
}

var rads = []string{"氵", "火", "木", "口", "人", "女", "心", "手", "日", "月", "土", "金"}

// radicalWiki is a wiki with one mastered character, so one set, per radical in rads.
func radicalWiki(t *testing.T) *wiki.Store {
	t.Helper()
	files := map[string]string{"journey.yaml": "cleared: {}\n"}
	for i, r := range rads {
		files[fmt.Sprintf("characters/c%d.md", i)] = "---\ntype: character\nreview_interval: 7\n---\n\n# " + r +
			"\n\n- **Character**: " + r + "\n- **Radical**: " + r + " r\n"
	}
	return uitest.Wiki(t, files)
}

// A list that shrinks while scrolled down (pages removed, older progress
// imported) draws from the top again instead of panicking.
func TestAShrunkenListDraws(t *testing.T) {
	store := radicalWiki(t)
	m := New(store).SetSize(100, chromeRows+5).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if len(m.book.Sets[m.tab]) != len(rads) {
		t.Fatalf("%d radical sets, want %d", len(m.book.Sets[m.tab]), len(rads))
	}
	for range rads {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	for i := 1; i < len(rads); i++ {
		if err := os.Remove(filepath.Join(store.Dir, fmt.Sprintf("characters/c%d.md", i))); err != nil {
			t.Fatal(err)
		}
	}
	m = m.Refresh()
	if v := m.View(); !strings.Contains(v, "▸") {
		t.Errorf("the one set left isn't shown selected:\n%s", v)
	}
}

// A window made shorter keeps the selected set in the list (#590).
func TestAShorterWindowKeepsTheSelectedSet(t *testing.T) {
	m := New(radicalWiki(t)).SetSize(100, chromeRows+len(rads)).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	for range rads {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	last := m.book.Sets[m.tab][len(rads)-1].Name
	m = m.SetSize(100, chromeRows+5)
	if v := m.View(); !strings.Contains(v, "▸ "+last) {
		t.Errorf("after the window shrank, the selected set %s isn't shown selected:\n%s", last, v)
	}
}
