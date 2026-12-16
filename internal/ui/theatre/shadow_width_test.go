package theatre

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Shadowing fits a 40-column window: a 22-character line, its English,
// what was heard, the per-character result, a long note and the keys all
// wrap (#859).
func TestShadowingFitsFortyColumns(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	const w = 40
	line := model.DialogueLine{Speaker: "孙悟空", Chinese: "你们这些不知天高地厚的妖怪还不快放我师父",
		English: "You who know nothing of heaven and earth, set my master free!"}
	m := New(nil, nil).SetSize(w, 30)
	m.eps = []episode.Episode{{Episode: model.Episode{Title: "Show", Lines: []model.DialogueLine{line}}}}
	m.screen, m.shadow = screenShadow, shadowState{}
	m.note = "recording: no microphone was found; check System Settings › Privacy › Microphone"
	fitsWithin(t, m.View(), w, "师父", "Microphone")

	heard := "你们这些不知道天高地厚的妖怪还不快放了我的师父吧"
	m.shadow.phase, m.shadow.heard = shadowHeard, heard
	m.shadow.result = episode.CompareShadow(line.Chinese, heard)
	m.note = ""
	fitsWithin(t, m.View(), w, "heaven", "吧")
}
