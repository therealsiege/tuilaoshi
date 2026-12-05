package journey

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestTheBestiarysColumnIsStraight(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor) // styled, as in a terminal
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	m := New(wiki.NewStore(t.TempDir()))
	entries := journey.Bestiary()
	m.state.Bosses = []journey.Boss{{Name: entries[1].Name, Defeated: true}}
	for _, cursor := range []int{0, 2} { // a four-character name selected, then a three
		m.bestiaryCursor = cursor
		col := -1
		for _, l := range strings.Split(m.renderBestiary(), "\n") {
			i := strings.Index(l, "│")
			if i < 0 {
				continue
			}
			at := lipgloss.Width(l[:i])
			if col < 0 {
				col = at
			}
			if at != col {
				t.Fatalf("cursor %d: │ at column %d, want %d:\n%s", cursor, at, col, m.renderBestiary())
			}
		}
		if col < 0 {
			t.Fatal("no column drawn")
		}
	}
}

func TestPadToWidthCutsWhatIsTooWide(t *testing.T) {
	if got := padToWidth("混世魔王  Havoc Monster of the World", 12); lipgloss.Width(got) != 12 || !strings.HasSuffix(got, "…") {
		t.Errorf("cut to %d columns: %q", lipgloss.Width(got), got)
	}
}

// The selected demon is marked ▸, the mark the app follows to keep the
// selection in view when the screen is taller than the window (fitToWindow).
func TestTheBestiaryMarksTheSelectionForScrolling(t *testing.T) {
	m := New(wiki.NewStore(t.TempDir()))
	entries := journey.Bestiary()
	m.bestiaryCursor = 15
	var marked []string
	for _, l := range strings.Split(m.renderBestiary(), "\n") {
		if strings.Contains(l, "▸") {
			marked = append(marked, l)
		}
	}
	if len(marked) != 1 || !strings.Contains(marked[0], entries[15].Name) {
		t.Errorf("lines marked ▸: %q, want only %s's", marked, entries[15].Name)
	}
}

// The details beside the list keep their two-space indent on every
// wrapped line, not only the first (#721).
func TestTheBestiarysWrappedDetailsKeepTheirIndent(t *testing.T) {
	m := New(wiki.NewStore(t.TempDir()))
	m.width = 80
	for _, l := range strings.Split(m.renderBestiary(), "\n") {
		_, right, ok := strings.Cut(l, "│")
		if !ok || strings.TrimSpace(right) == "" {
			continue
		}
		if !strings.HasPrefix(right, "   ") { // the separator's space, then two in
			t.Errorf("a detail line out of its indent: %q", right)
		}
	}
}
