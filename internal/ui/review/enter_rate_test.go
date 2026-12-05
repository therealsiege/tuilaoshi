package review

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Enter rates from the grade (#352): Again after a wrong answer, Good
// after a right one, and the help line names which.
func TestEnterRatesFromTheGrade(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer func(english string) string
		rating int
		help   string
	}{
		{"wrong", func(string) string { return "zzzz" }, 0, "enter Again"},
		{"right", func(e string) string { return e }, 2, "enter Good"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
			store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
			m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
			m, _ = m.Update(loadDueMsg{})
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m.input.SetValue(tc.answer(m.items[m.cursor].English))
			m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m, _ = m.Update(cmd())
			if m.state != stateDifficulty {
				t.Fatalf("state %v, want the rating screen", m.state)
			}
			if v := m.View(); !strings.Contains(v, tc.help) {
				t.Errorf("help line doesn't say %q:\n%s", tc.help, v)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

			db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close() //nolint:errcheck // test
			var rating int
			if err := db.QueryRow(`SELECT rating FROM reviews`).Scan(&rating); err != nil || rating != tc.rating {
				t.Errorf("enter rated %d (%v), want %d", rating, err, tc.rating)
			}
		})
	}
}
