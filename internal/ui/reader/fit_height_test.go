package reader

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The reading list fits the window at every width and place in the list:
// the wrapped note under it and a save error above it take rows too (#835).
func TestTheReadingListFitsTheWindowHeight(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	pages := map[string]string{"vocabulary/food.md": food}
	for i := range 30 {
		pages[fmt.Sprintf("readings/r%02d.md", i)] = strings.Replace(restaurant, "title:", fmt.Sprintf("title: R%02d", i), 1)
	}
	store := uitest.Wiki(t, pages)
	for _, w := range []int{40, 60, 80, 120} {
		for _, h := range []int{20, 24, 30} {
			for _, saveErr := range []error{nil, errors.New("disk full")} {
				m := New(store).SetSize(w, h).Refresh()
				m.saveErr = saveErr
				for i := range len(m.items) {
					if got := lipgloss.Height(m.View()); got > h {
						t.Errorf("%dx%d window, save error %v, reading %d selected: %d rows drawn", w, h, saveErr, i, got)
						break
					}
					m = press(m, tea.KeyDown)
				}
			}
		}
	}
}
