package assessment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

var chars = map[int][]string{
	3: {"书 shū book", "水 shuǐ water", "火 huǒ fire", "山 shān mountain"},
	4: {"舟 zhōu boat", "弓 gōng bow", "矛 máo spear", "鼎 dǐng cauldron"},
}

func assessWiki(t *testing.T) Model {
	t.Helper()
	pages := map[string]string{"overview.md": "# Overview\n\n## Current Level Assessment\n_Pending_\n\n| Skill | Estimated Level | Confidence | Last Assessed |\n|---|---|---|---|\n| Speaking | ? | — | — |\n\n## Roadmap\n"}
	for level, list := range chars {
		for _, c := range list {
			f := strings.Fields(c)
			pages[fmt.Sprintf("characters/%s.md", f[1])] = fmt.Sprintf(
				"---\ntype: character\nlevel: HSK%d\n---\n\n# %s (%s)\n\n- **Character**: %s\n- **Pinyin**: %s\n- **Meaning**: %s\n", level, f[0], f[1], f[0], f[1], f[2])
		}
	}
	return New(uitest.Wiki(t, pages)).SetSize(80, 30).Refresh()
}

func TestAssessmentUpdatesOverview(t *testing.T) {
	m := assessWiki(t)
	uitest.Golden(t, "intro", m.View())

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for i := 0; m.phase == phaseAsking && i < 50; i++ {
		m.selected = m.check.Question.Correct // knows every character
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m.phase != phaseResults || m.saveErr != nil {
		t.Fatalf("phase %v, save error %v", m.phase, m.saveErr)
	}
	data, err := os.ReadFile(filepath.Join(m.store.Dir, "overview.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, want := range []string{
		"| Character recognition | HSK4+ (highest in wiki) | 3/3 right at HSK4 |",
		"| Speaking | ? | — | — |",
		"## Roadmap",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("overview.md missing %q:\n%s", want, page)
		}
	}
}

// With no skill that has cards to ask about, enter doesn't run a check
// that saves nothing but a date and marks the learner assessed.
func TestNothingToAskIsNotAnAssessment(t *testing.T) {
	m := New(uitest.Wiki(t, nil)).SetSize(80, 30).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.phase != phaseIntro || strings.Contains(m.View(), "enter start") {
		t.Errorf("a check with nothing to ask: phase %v\n%s", m.phase, m.View())
	}
	if done, err := m.store.Assessed(); err != nil || done {
		t.Errorf("marked assessed with nothing asked: %v %v", done, err)
	}
}

func TestAssessmentFindsLowerLevelWhenWrong(t *testing.T) {
	m := assessWiki(t)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for i := 0; m.phase == phaseAsking && i < 50; i++ {
		m.selected = (m.check.Question.Correct + 1) % len(m.check.Question.Choices) // knows nothing
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if got := m.results[0].Label(); got != "below HSK3" {
		t.Errorf("character result %q, want below HSK3", got)
	}
}

func TestKnownWordsCanBeMarkedAfterTheCheck(t *testing.T) {
	m := assessWiki(t)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for i := 0; m.phase == phaseAsking && i < 50; i++ {
		m.selected = m.check.Question.Correct
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if len(m.known) != 8 || !strings.Contains(m.View(), "Mark the 8 characters") {
		t.Fatalf("known %d:\n%s", len(m.known), m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.marked != 8 || m.saveErr != nil || !strings.Contains(m.View(), "8 words marked known") {
		t.Errorf("marked %d %v:\n%s", m.marked, m.saveErr, m.View())
	}
	if ok, err := m.store.Assessed(); err != nil || !ok {
		t.Errorf("assessed %v %v", ok, err)
	}
}

func TestACheckThatFailedToSaveIsSavedAgain(t *testing.T) {
	m := assessWiki(t)
	page := filepath.Join(m.store.Dir, "overview.md")
	good, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(page); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for i := 0; m.phase == phaseAsking && i < 50; i++ {
		m.selected = m.check.Question.Correct
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m.saveErr == nil || !strings.Contains(m.View(), "s save again") {
		t.Fatalf("a failed save offers another: %v\n%s", m.saveErr, m.View())
	}
	again := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")}
	if m, _ = m.Update(again); m.saveErr == nil {
		t.Fatal("it still can't be saved")
	}
	if err := os.WriteFile(page, good, 0o644); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(again)
	if m.saveErr != nil || strings.Contains(m.View(), "save again") {
		t.Fatalf("saved: %v\n%s", m.saveErr, m.View())
	}
	if data, err := os.ReadFile(page); err != nil || !strings.Contains(string(data), "3/3 right at HSK4") {
		t.Errorf("overview.md: %v\n%s", err, data)
	}
}

// Leaving the results of a level check that couldn't update overview.md
// saves them again, and says while they still can't be (#571).
func TestLeavingTheScreenSavesAnUnsavedCheck(t *testing.T) {
	m := assessWiki(t)
	page := filepath.Join(m.store.Dir, "overview.md")
	good, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(page); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for i := 0; m.phase == phaseAsking && i < 50; i++ {
		m.selected = m.check.Question.Correct
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m = m.Leave(); m.SaveErr() == nil {
		t.Fatal("left results that still can't be saved without saying so")
	}
	if err := os.WriteFile(page, good, 0o644); err != nil {
		t.Fatal(err)
	}
	if m = m.Leave(); m.SaveErr() != nil {
		t.Fatalf("saved on leaving, but still reported: %v", m.SaveErr())
	}
	if data, err := os.ReadFile(page); err != nil || !strings.Contains(string(data), "3/3 right at HSK4") {
		t.Errorf("overview.md: %v\n%s", err, data)
	}
}

// Going on from a level check's results (m for the mock test, enter for
// the dashboard) saves them first when they couldn't be saved, and stays
// on the results while they still can't be, as the mock test's results
// do: going on used to drop them without a word.
func TestGoingOnFromUnsavedResultsSavesThemFirst(t *testing.T) {
	for _, k := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("m")}, {Type: tea.KeyEnter}} {
		t.Run(k.String(), func(t *testing.T) {
			m := assessWiki(t)
			page := filepath.Join(m.store.Dir, "overview.md")
			good, err := os.ReadFile(page)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(page); err != nil {
				t.Fatal(err)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			for i := 0; m.phase == phaseAsking && i < 50; i++ {
				m.selected = m.check.Question.Correct
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			}
			if m.saveErr == nil {
				t.Fatal("results that couldn't be saved said they were")
			}
			m, cmd := m.Update(k)
			if m.phase != phaseResults || cmd != nil || m.SaveErr() == nil {
				t.Fatalf("went on from results that still can't be saved: phase %d, cmd %v, err %v", m.phase, cmd != nil, m.SaveErr())
			}
			if err := os.WriteFile(page, good, 0o644); err != nil {
				t.Fatal(err)
			}
			m, cmd = m.Update(k)
			if m.SaveErr() != nil || (k.Type == tea.KeyEnter && cmd == nil) || (k.Type != tea.KeyEnter && m.phase != phaseMockPick) {
				t.Fatalf("didn't go on once saved: phase %d, cmd %v, err %v", m.phase, cmd != nil, m.SaveErr())
			}
			if data, err := os.ReadFile(page); err != nil || !strings.Contains(string(data), "3/3 right at HSK4") {
				t.Errorf("overview.md: %v\n%s", err, data)
			}
		})
	}
}
