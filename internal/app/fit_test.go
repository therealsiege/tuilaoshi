package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestFitToWindowKeepsTitleKeysAndSelection(t *testing.T) {
	lines := []string{"Title", ""}
	for i := range 40 {
		marker := "  "
		if i == 30 {
			marker = "▸ "
		}
		lines = append(lines, fmt.Sprintf("%sitem %d", marker, i))
	}
	lines = append(lines, "", "↑↓ keys")
	out := fitToWindow(strings.Join(lines, "\n"), 24)
	got := strings.Split(out, "\n")
	if len(got) != 24 || got[0] != "Title" || got[23] != "↑↓ keys" || !strings.Contains(out, "▸ item 30") || !strings.Contains(out, "taller window") {
		t.Errorf("%d lines:\n%s", len(got), out)
	}
	if short := "a\nb\nc"; fitToWindow(short, 24) != short || fitToWindow(strings.Join(lines, "\n"), 0) != strings.Join(lines, "\n") {
		t.Error("a screen that fits, or an unknown height, should be left alone")
	}
}

// Settings learns the window's size, so its error wraps inside a narrow
// window (#580).
func TestResizeSizesSettings(t *testing.T) {
	m, err := New(uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter}).Dir)
	if err != nil {
		t.Fatal(err)
	}
	m = m.resize(40, 20)
	if want := m.settings.SetSize(40, 20); !reflect.DeepEqual(m.settings, want) {
		t.Errorf("settings wasn't given the window's size")
	}
}
