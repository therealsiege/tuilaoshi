package rpg

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestStageSceneShowsOnceBeforeTheFight(t *testing.T) {
	m := New(stageWiki(t, 0, 0), nil, nil).SetSize(80, 30).RoadFight()
	if m.state != stateScene || m.sceneOf == nil || m.sceneOf.Stage != 1 {
		t.Fatalf("state %s; want stage 1's scene first", stateNames[m.state])
	}
	uitest.Golden(t, "scene", m.View())

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	if !strings.Contains(m.View(), "This is Flower-Fruit Mountain") {
		t.Error("e did not show the translation")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.state != stateScene {
		t.Fatal("moving through words left the scene")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.state != stateIntro {
		t.Fatalf("tab: state %s, want the battle intro", stateNames[m.state])
	}
	if seen, err := m.store.SceneSeen(1); err != nil || !seen {
		t.Fatalf("scene not recorded as seen: %v %v", seen, err)
	}
	if m = m.RoadFight(); m.state != stateIntro {
		t.Errorf("second visit: state %s; the scene shows only once", stateNames[m.state])
	}
}

func TestStageWithoutSceneDescribesItsTribulation(t *testing.T) {
	t9 := journey.TribulationAt(9)
	m := New(stageWiki(t, t9.Unlock, 8), nil, nil).SetSize(80, 30).RoadFight()
	if m.state != stateIntro || m.stage == nil || m.stage.Number != 9 {
		t.Fatalf("state %s, stage %v; want stage 9's intro (it has no scene)", stateNames[m.state], m.stage)
	}
	if v := uitest.Plain(m.View()); !strings.Contains(strings.Join(strings.Fields(v), " "), strings.Join(strings.Fields(t9.Desc)[:6], " ")) {
		t.Errorf("intro doesn't describe tribulation 9:\n%s", v)
	}
}

// The scene, its translation and a stage's description fit the terminal,
// sized before the scene opens or while it is open (#622).
func TestTheSceneAndStageTextFitANarrowTerminal(t *testing.T) {
	fits := func(what, view string) {
		t.Helper()
		for _, l := range strings.Split(view, "\n") {
			if strings.Trim(uitest.Plain(l), " ─") == "" {
				continue // the reader's divider is a fixed 40 columns, wherever it shows
			}
			if w := lipgloss.Width(l); w > 40 {
				t.Errorf("%s: a line %d wide in 40 columns: %s", what, w, uitest.Plain(l))
			}
		}
	}
	m := New(stageWiki(t, 0, 0), nil, nil).SetSize(80, 30).RoadFight().SetSize(40, 30)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	text, _, _ := strings.Cut(m.View(), "\n  "+m.sceneOf.Speaker) // the speaker's line and help are short already
	fits("resized scene", text)
	m = New(stageWiki(t, 0, 0), nil, nil).SetSize(40, 30).RoadFight()
	text, _, _ = strings.Cut(m.View(), "\n  "+m.sceneOf.Speaker)
	fits("scene", text)

	t9 := journey.TribulationAt(9)
	m = New(stageWiki(t, t9.Unlock, 8), nil, nil).SetSize(40, 30).RoadFight()
	desc := strings.Fields(t9.Desc)
	for _, l := range strings.Split(m.View(), "\n") {
		if strings.Contains(l, desc[0]) {
			fits("stage 9's description", l)
		}
	}
}
