package party

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Every line of a duel fits a narrow window: the score line, a long chain,
// the idiom to answer and its meaning, a hint, the input, a note, the end
// of the duel and the help line. The idiom to answer still shows.
func TestEveryDuelLineFitsANarrowWindow(t *testing.T) {
	last := claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "with one heart and one mind; wholeheartedly, giving it all of one's attention"}
	for _, w := range []int{100, 80, 60, 50, 40} {
		m := partyWith(t, "cleared: {}\n").SetSize(w, 30)
		m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
			return claude.IdiomTurn{Valid: true, Reply: last}, nil
		}
		m, open := m.Update(press("i"))
		m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
		d := m.duel
		d.Chain = strings.Split("画蛇添足 足智多谋 谋事在人 人山人海 海阔天空 空前绝后 后来居上 上下一心 一心一意", " ")
		hint := claude.Idiom{Text: "意气风发", Pinyin: "yì qì fēng fā", Meaning: "high-spirited and vigorous, full of youthful energy and daring"}
		d.Hint = &hint
		d.Note = "画饼充饥 doesn't start with 意, the last character of 一心一意: an idiom that starts with 意, or a character that sounds like it, links the chain."
		views := map[string]string{"playing": m.View()}
		d.Over, d.Won = true, true
		views["won"] = m.View()
		d.Won = false
		views["lost"] = m.View()
		for name, v := range views {
			v = uitest.Plain(v)
			for _, l := range strings.Split(v, "\n") {
				if lw := lipgloss.Width(l); lw > w {
					t.Errorf("%s at %d columns: a %d-column line %q", name, w, lw, l)
				}
			}
			if !strings.Contains(v, "一心一意") {
				t.Errorf("%s at %d columns: the idiom to answer is gone:\n%s", name, w, v)
			}
		}
	}
}

// Every line of a talk fits a narrow window: the title, the words to use
// with their meanings, and a note under the input.
func TestEveryTalkLineFitsANarrowWindow(t *testing.T) {
	for _, w := range []int{100, 80, 60, 50, 40} {
		m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n").SetSize(w, 30)
		m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
			return "你好！\nBOND: 0", nil
		}
		m, cmd := m.Update(press("t"))
		m = runTalk(t, m, cmd)
		m.talk.Words = []model.Card{
			{Chinese: "认真", Pinyin: "rènzhēn", English: "conscientious, earnest; to take seriously"},
			{Chinese: "坚持", Pinyin: "jiānchí", English: "to persist in, to insist on, to keep at"},
			{Chinese: "办法", Pinyin: "bànfǎ", English: "means, method, way of doing it"},
		}
		m.note = "Couldn't reach Claude: Post \"https://api.anthropic.com/v1/messages\": dial tcp: lookup api.anthropic.com: no such host"
		v := uitest.Plain(m.View())
		for _, l := range strings.Split(v, "\n") {
			if lw := lipgloss.Width(l); lw > w {
				t.Errorf("talk at %d columns: a %d-column line %q", w, lw, l)
			}
		}
		for _, word := range []string{"认真", "坚持", "办法", "no such host"} {
			if !strings.Contains(strings.Join(strings.Fields(v), ""), strings.Join(strings.Fields(word), "")) {
				t.Errorf("talk at %d columns: %s is gone:\n%s", w, word, v)
			}
		}
	}
}
