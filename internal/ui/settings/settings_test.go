package settings

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestChangingASettingSavesAndAppliesIt(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	m := New(uitest.Wiki(t, nil)).Refresh()
	uitest.Golden(t, "settings", m.View())
	m.cursor = row(t, "Wild encounters")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if ui.Prefs.Encounters != "off" || !strings.Contains(m.View(), "Saved") {
		t.Fatalf("encounters %q after two steps right", ui.Prefs.Encounters)
	}
	saved, err := m.store.Settings()
	if err != nil || saved.Encounters != "off" {
		t.Errorf("saved %+v %v", saved, err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // wraps to normal
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})  // and back to off
	if ui.Prefs.Encounters != "off" {
		t.Errorf("left and right don't cycle: %q", ui.Prefs.Encounters)
	}
	m.cursor = row(t, "Review chunk")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if ui.Prefs.ReviewChunk != 30 {
		t.Errorf("review chunk %d, want 30", ui.Prefs.ReviewChunk)
	}
}

// row finds a setting's row by its label.
func row(t *testing.T, label string) int {
	t.Helper()
	for i, o := range options {
		if o.label == label {
			return i
		}
	}
	t.Fatalf("no setting %q", label)
	return 0
}

// A number set on the iPhone that the list lacks (15 new words; the phone
// steps by one) shows as chosen, and → and ← go to its neighbours instead
// of wrapping round to 0.
func TestANumberFromThePhoneStepsToItsNeighbours(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	store := uitest.Wiki(t, nil)
	set, err := store.Settings()
	if err != nil {
		t.Fatal(err)
	}
	set.NewWords = 15
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	m := New(store).Refresh()
	m.cursor = row(t, "New words a day")
	if v := uitest.Plain(m.View()); !strings.Contains(v, " 10  15  20 ") {
		t.Errorf("15 isn't shown among the choices:\n%s", v)
	}
	for _, tt := range []struct {
		key  tea.KeyType
		want int
	}{{tea.KeyRight, 20}, {tea.KeyLeft, 10}} {
		set.NewWords = 15
		if err := store.SaveSettings(set); err != nil {
			t.Fatal(err)
		}
		m = New(store).Refresh()
		m.cursor = row(t, "New words a day")
		m, _ = m.Update(tea.KeyMsg{Type: tt.key})
		if got, err := store.Settings(); err != nil || got.NewWords != tt.want {
			t.Errorf("15 then %v saved %d (%v), want %d", tt.key, got.NewWords, err, tt.want)
		}
	}
}

// A long help wraps inside the window, every line two spaces in.
func TestALongHelpWrapsUnderItsIndent(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	m := New(uitest.Wiki(t, nil)).Refresh()
	m.width = 60
	for i := range options {
		m.cursor = i
		help := options[i].help
		if len(help) < 60 {
			continue
		}
		out := uitest.Plain(m.View())
		first := strings.Fields(help)[0]
		at := strings.Index(out, "  "+first)
		if at < 0 {
			t.Fatalf("no help for %s:\n%s", options[i].label, out)
		}
		for _, l := range strings.Split(strings.TrimRight(out[at:], "\n"), "\n") {
			if l == "" {
				break // the help's end
			}
			if !strings.HasPrefix(l, "  ") || lipgloss.Width(l) > 60 {
				t.Errorf("%s's help line %q isn't two spaces in, inside 60 columns", options[i].label, l)
			}
		}
	}
}

// A word the list doesn't offer (an old or hand-edited settings file) steps
// to the first choice with → and the last with ←, as it would from either
// end, instead of both landing on the first.
func TestAnUnknownWordStepsToEitherEnd(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	store := uitest.Wiki(t, nil)
	for _, tt := range []struct {
		key  tea.KeyType
		want string
	}{{tea.KeyRight, "adaptive"}, {tea.KeyLeft, "sterner"}} {
		set, err := store.Settings()
		if err != nil {
			t.Fatal(err)
		}
		set.Difficulty = "brutal"
		if err := store.SaveSettings(set); err != nil {
			t.Fatal(err)
		}
		m := New(store).Refresh()
		m.cursor = row(t, "Battles")
		m, _ = m.Update(tea.KeyMsg{Type: tt.key})
		if got, err := store.Settings(); err != nil || got.Difficulty != tt.want {
			t.Errorf("brutal then %v saved %q (%v), want %q", tt.key, got.Difficulty, err, tt.want)
		}
	}
}
