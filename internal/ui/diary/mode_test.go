package diary

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The entry box starts in the mode chosen in Settings → Typing, as the
// battle's answers do.
func TestTheEntryStartsInTheTypingSetting(t *testing.T) {
	was := ui.Prefs.Input
	t.Cleanup(func() { ui.Prefs.Input = was })
	for _, tc := range []struct {
		pref string
		want input.Mode
	}{{"chinese", input.ModeChinese}, {"pinyin", input.ModePinyin}} {
		ui.Prefs.Input = tc.pref
		m := New(uitest.Wiki(t, nil), nil, input.NewDict())
		m.now = func() time.Time { return day }
		m, _ = m.SetSize(100, 40).Refresh()
		if got := m.input.Mode(); got != tc.want {
			t.Errorf("Typing %q: the entry opens in mode %v, want %v", tc.pref, got, tc.want)
		}
	}
}
