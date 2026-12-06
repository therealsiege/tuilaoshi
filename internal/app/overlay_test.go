package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/celebrate"
)

// A popup in a window taller than the screen under it is drawn whole, in
// the middle of the window, rather than past the screen's last line.
func TestAPopupShowsOnAShortScreenInATallWindow(t *testing.T) {
	m := Model{width: 100, height: 60}
	base := strings.Repeat("camp\n", 9) + "camp"
	c := celebrate.RankUpCelebration("练气", "Qi Refining")
	m.celebration = &c
	out := m.renderCelebrationOverlay(base)
	if !strings.Contains(out, "Press any key") || !strings.Contains(out, "练气") {
		t.Errorf("the celebration isn't shown:\n%s", out)
	}
	if lines := strings.Split(out, "\n"); len(lines) > m.height {
		t.Errorf("%d lines in a %d-line window", len(lines), m.height)
	}
	help := m.renderHelpOverlay(base)
	if !strings.Contains(help, "╰") || !strings.Contains(help, "╭") {
		t.Errorf("the help isn't shown whole:\n%s", help)
	}
	for _, l := range strings.Split(help, "\n") {
		if lipgloss.Width(l) > m.width {
			t.Errorf("a line %d wide", lipgloss.Width(l))
		}
	}
}
