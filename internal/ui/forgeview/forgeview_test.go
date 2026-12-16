package forgeview

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

var parts = map[string][]string{"河": {"氵", "可"}, "林": {"木", "木"}, "好": {"女", "子"}}

func forgeWith(t *testing.T) Model {
	t.Helper()
	m, cmd := unlooked(t).Refresh()
	if m.state != stateLoading || cmd == nil {
		t.Fatalf("new characters should be looked up first: state %d", m.state)
	}
	m, _ = m.Update(cmd())
	if m.state != stateForging || len(m.round.Queue) != 3 {
		t.Fatalf("after lookup: state %d, %d to forge", m.state, len(m.round.Queue))
	}
	if again, cmd := New(m.store, nil).Refresh(); cmd != nil || again.state != stateForging {
		t.Error("cached parts should need no lookup")
	}
	return m
}

// unlooked is the forge over three characters whose parts aren't looked up yet.
func unlooked(t *testing.T) Model {
	t.Helper()
	pages := map[string]string{}
	for ch, rad := range map[string]string{"河": "氵(water)", "林": "木(wood)", "好": "女(woman)"} {
		pages["characters/"+ch+".md"] = fmt.Sprintf("---\ntype: character\nreview_interval: 1\n---\n\n# %s\n\n- **Character**: %s\n- **Pinyin**: p\n- **Meaning**: m %s\n- **Radical**: %s\n", ch, ch, ch, rad)
	}
	m := New(uitest.Wiki(t, pages), nil)
	asked := 0
	m.decompose = func(_ context.Context, chars []string) (map[string][]string, error) {
		asked++
		out := map[string][]string{}
		for _, c := range chars {
			out[c] = parts[c]
		}
		return out, nil
	}
	m.now = func() time.Time { return time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local) }
	return m.SetSize(100, 30)
}

// pickParts presses the tray numbers for the current character's parts.
func pickParts(m Model, want []string) Model {
	used := map[int]bool{}
	for _, p := range want {
		for i, t := range m.round.Tray {
			if t == p && (!used[i] || countIn(want, p) > 1) {
				used[i] = true
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(fmt.Sprint(i + 1))})
				break
			}
		}
	}
	return m
}

func countIn(s []string, x string) int {
	n := 0
	for _, v := range s {
		if v == x {
			n++
		}
	}
	return n
}

var enter = tea.KeyMsg{Type: tea.KeyEnter}

func TestForgeRightAndWrongThenSave(t *testing.T) {
	m := forgeWith(t)
	first := m.round.Queue[0]
	m = pickParts(m, parts[first.Chinese])
	m, _ = m.Update(enter)
	if m.state != stateResult || !m.round.Right || !strings.Contains(m.View(), "Forged!") || len(m.round.Loot) != 1 {
		t.Fatalf("right parts: state %d right %v loot %v\n%s", m.state, m.round.Right, m.round.Loot, m.View())
	}
	m, _ = m.Update(enter)
	second := m.round.Queue[1]
	wrong := parts[second.Chinese][:1]
	m = pickParts(m, wrong)
	m, _ = m.Update(enter)
	if m.round.Right || !strings.Contains(m.View(), "cracks") {
		t.Fatalf("one part of two forged:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	w, err := m.store.Wallet()
	mats, merr := m.store.Materials()
	if err != nil || merr != nil || w.Tongqian != 1 || len(mats) != 1 {
		t.Errorf("after the forge: purse %+v, materials %v (%v %v)", w, mats, err, merr)
	}
}

// A lookup answered after the forge was left and opened again doesn't
// restart the round under way.
func TestALateLookupDoesntRestartTheRound(t *testing.T) {
	m, first := unlooked(t).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m, second := m.Refresh()
	if first == nil || second == nil {
		t.Fatal("both openings should look the parts up")
	}
	m, _ = m.Update(second())
	m = pickParts(m, parts[m.round.Queue[0].Chinese])
	m, _ = m.Update(enter)
	m, _ = m.Update(enter)
	if m.round.Cur != 1 {
		t.Fatalf("on the second character: cur %d", m.round.Cur)
	}
	m, _ = m.Update(first())
	if m.round.Cur != 1 || m.state != stateForging {
		t.Errorf("the late lookup restarted the round: cur %d, state %d", m.round.Cur, m.state)
	}
}

// A round finished whose save fails stays on screen saying why, and enter
// tries the save again, instead of a new round dropping it unsaved.
func TestARoundWhoseSaveFailsIsKeptToTryAgain(t *testing.T) {
	m := forgeWith(t)
	sessions := filepath.Join(m.store.Dir, "sessions")
	if err := os.WriteFile(sessions, []byte("not a folder"), 0o644); err != nil {
		t.Fatal(err)
	}
	for range m.round.Queue {
		m = pickParts(m, parts[m.round.Card().Chinese])
		m, _ = m.Update(enter) // forge
		m, _ = m.Update(enter) // next, or the round's end
	}
	if m.SaveErr() == nil || !strings.Contains(m.View(), "Could not save the forge") {
		t.Fatalf("the failed save isn't shown: err %v\n%s", m.SaveErr(), m.View())
	}
	if err := os.Remove(sessions); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(enter)
	files, err := filepath.Glob(filepath.Join(sessions, "*.md"))
	if err != nil || len(files) != 1 || m.SaveErr() != nil {
		t.Errorf("tried again: %d sessions (%v), err %v", len(files), err, m.SaveErr())
	}
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != 3 {
		t.Errorf("purse %+v (%v); want the round's 3 paid", w, err)
	}
}
