package journey

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The rank count stays on the bar's line inside the rank box (#663).
func TestTheRankCountSitsBesideItsBar(t *testing.T) {
	m := New(wiki.NewStore(t.TempDir())).SetSize(80, 40)
	m.state.Rank = journey.Rank{Name: "练气", English: "Qi Refining", Level: 1, Current: 150, Required: 200, NextName: "筑基"}
	box := m.renderJourney()
	for _, line := range strings.Split(box, "\n") {
		if strings.Contains(line, "150/200") {
			if !strings.Contains(line, "░") {
				t.Errorf("the count is on a line of its own: %q\n%s", line, box)
			}
			return
		}
	}
	t.Errorf("no 150/200 in:\n%s", box)
}
