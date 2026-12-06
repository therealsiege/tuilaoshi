package title

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestALongJourneyNameKeepsToOneLine(t *testing.T) {
	store := uitest.Wiki(t, nil)
	names := []string{"older", "Sun Wukong's second pilgrimag", "孙悟空的第二次西天取经之路"}
	for i, n := range names {
		if _, err := store.NewSave(n, day.Add(-time.Duration(i+1)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	m := titleFor(t, store)
	saves, err := store.Saves()
	if err != nil {
		t.Fatal(err)
	}
	view := m.loadView()
	lines := strings.Split(view, "\n")
	col := -1
	for _, s := range saves {
		d := describe(s, m.now())
		var line string
		for _, l := range lines {
			if strings.Contains(l, d) {
				line = l
			}
		}
		if line == "" || !strings.Contains(line, string([]rune(s.Name)[:3])) {
			t.Fatalf("%q's description %q isn't on one line with it:\n%s", s.Name, d, view)
		}
		at := lipgloss.Width(line[:strings.Index(line, d)])
		if col < 0 {
			col = at
		}
		if at != col {
			t.Errorf("%q's description at column %d, want %d:\n%s", s.Name, at, col, view)
		}
	}
}

func TestALongJourneyNameKeepsContinueToOneLine(t *testing.T) {
	store := uitest.Wiki(t, nil)
	name := "孙悟空和唐三藏的第二次西天取经之路长长长长长长长长长"
	if _, err := store.NewSave(name, day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	m := titleFor(t, store)
	saves, err := store.Saves()
	if err != nil {
		t.Fatal(err)
	}
	d := describe(saves[0], m.now())
	for _, l := range strings.Split(m.menuView(), "\n") {
		if strings.Contains(l, "Continue") {
			if w := lipgloss.Width(l); w > 100 || !strings.Contains(l, d) || !strings.Contains(l, "孙悟空") {
				t.Errorf("Continue is %d columns, want at most 100, with %q:\n%s", w, d, l)
			}
			return
		}
	}
	t.Fatalf("no Continue line:\n%s", m.menuView())
}
