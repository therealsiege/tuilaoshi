package dashboard

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The first camp of the day counts the frequency words it has just added
// among today's new words.
func TestTheFirstCampOfTheDayCountsTheFrequencyWordsItAdds(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	list := "- {w: 妖怪, n: 700, py: yāoguài, en: demon}\n- {w: 法宝, n: 600, py: fǎbǎo, en: magic weapon}\n"
	if err := os.MkdirAll(filepath.Join(store.Dir, "private"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, wiki.FrequencyFile), []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 22, 9, 0, 0, 0, time.Local)
	m := New(store, nil)
	m.now = func() time.Time { return now }
	m = m.SetSize(110, 40).Refresh()
	if m.newWords == 0 {
		t.Fatal("no frequency words were added")
	}
	want, err := store.NewToday(now)
	if err != nil {
		t.Fatal(err)
	}
	if m.newToday != want {
		t.Errorf("first camp of the day counts %+v; with the words just added it is %+v", m.newToday, want)
	}
}
