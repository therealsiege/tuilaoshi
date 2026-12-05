package theatre

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

const (
	longZH = "孙悟空把金箍棒往地上一插，对着那些小妖大声说道：你们这些不知天高地厚的妖怪，还不快快把我师父放出来！"
	longEN = "Sun Wukong planted his golden-hooped staff in the ground and shouted at the little demons: you who know nothing of heaven and earth, set my master free at once!"
)

// fitsWithin fails the test for any line of v wider than width columns, and
// when a word that must show is missing.
func fitsWithin(t *testing.T, v string, width int, want ...string) {
	t.Helper()
	for _, line := range strings.Split(v, "\n") {
		if w := lipgloss.Width(line); w > width {
			t.Errorf("line %d columns wide in a %d-column window: %q", w, width, line)
		}
	}
	for _, s := range want {
		if !strings.Contains(v, s) {
			t.Errorf("%q lost:\n%s", s, v)
		}
	}
}

// A scene's long lines, their English and long choices are wrapped to the
// window, with or without the answer shown.
func TestASceneIsWrappedToTheWindow(t *testing.T) {
	line := model.DialogueLine{Speaker: "孙悟空", Chinese: longZH, English: longEN}
	m := New(nil, nil).SetSize(60, 40)
	m.eps = []episode.Episode{{Episode: model.Episode{Title: "Show", Lines: []model.DialogueLine{line, line}}}}
	m.scenes = []episode.Scene{{Lines: []model.DialogueLine{line, line}, Choices: []string{longEN, "Short."}, Right: 0}}
	m.screen, m.answered = screenScene, -1
	fitsWithin(t, m.View(), 60, "放出来", "1  Sun Wukong")
	m.answered = 1
	fitsWithin(t, m.View(), 60, "放出来", "once!  ✓", "Short.  ✗")
}

// The listening drill's choices and the line it shows once answered are
// wrapped to the window.
func TestListeningIsWrappedToTheWindow(t *testing.T) {
	m := New(nil, nil).SetSize(60, 40)
	m.eps = []episode.Episode{{Episode: model.Episode{Title: "Show", Lines: []model.DialogueLine{{Chinese: longZH, English: longEN}}}}}
	m.screen = screenListen
	m.listen.drill = episode.Drill{Choices: []string{longEN, "Short."}, Right: 0}
	fitsWithin(t, m.View(), 60, "1  Sun Wukong", "2  Short.")
	m.listen.answered, m.listen.picked = true, 1
	fitsWithin(t, m.View(), 60, "放出来", "once!")
}

// The list's empty hint, the episode screen's word line and help line, and a
// note all wrap to the window instead of running past it (#696).
func TestTheListAndEpisodeScreensFitTheWindow(t *testing.T) {
	for _, w := range []int{80, 60} {
		empty := New(nil, nil).SetSize(w, 24)
		fitsWithin(t, uitest.Plain(empty.View()), w, "wiki/private/episodes")

		m := theatreWith(t, 0).SetSize(w, 24)
		m, _ = m.Update(enter)
		if m.screen != screenEpisode {
			t.Fatalf("enter didn't open the episode: screen %d", m.screen)
		}
		m.note = longEN
		fitsWithin(t, uitest.Plain(m.View()), w, "esc back", "once!")
	}
}
