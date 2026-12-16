package dashboard

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Camp's footer (with audio on), purse and bounties fit an 80- or
// 60-column window (#723).
func TestCampFitsTheWindow(t *testing.T) {
	t.Setenv("FISH_AUDIO_API_KEY", "test") // audio on, so the footer names the voices
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	for _, width := range []int{80, 60} {
		m := New(store, audio.New())
		m.now = func() time.Time { return time.Date(2026, 11, 22, 9, 0, 0, 0, time.Local) }
		m = m.SetSize(width, 40).Refresh()
		out := m.View()
		if !strings.Contains(out, "audio on") {
			t.Fatalf("no audio in the footer:\n%s", out)
		}
		if n := len(regexp.MustCompile(`\+\d+ 铜钱`).FindAllString(uitest.Plain(out), -1)); n != len(m.bounties) {
			t.Errorf("%d columns: %d bounty pays shown for %d bounties:\n%s", width, n, len(m.bounties), uitest.Plain(out))
		}
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "节气") { // the solar term: #669
				continue
			}
			if lipgloss.Width(l) > width {
				t.Errorf("%d columns: a line %d wide: %q", width, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
}
