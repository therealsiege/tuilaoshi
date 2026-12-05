package party

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Every line of the party screen, and of an open bond scene with its
// translation, fits a narrow window.
func TestEveryLineFitsANarrowWindow(t *testing.T) {
	for _, w := range []int{100, 80, 60, 50, 40} {
		m := partyWith(t, "cleared: {8: \"2026-11-01\"}\nbonds: {孙悟空: 16}\n").SetSize(w, 30)
		scene, _ := m.Update(press("1"))
		translated, _ := scene.Update(press("e"))
		for name, v := range map[string]string{"party": m.View(), "scene": scene.View(), "translation": translated.View()} {
			for _, l := range strings.Split(uitest.Plain(v), "\n") {
				if lw := lipgloss.Width(l); lw > w {
					t.Errorf("%s at %d columns: a %d-column line %q", name, w, lw, l)
				}
			}
		}
	}
}
