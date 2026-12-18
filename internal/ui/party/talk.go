package party

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Talking with a companion (the rules are bonds.Talk): they speak in their
// own voice around three words the learner is studying, and grade each
// reply; real Chinese that uses the words raises the bond.

// Talker sends a conversation to Claude with a system prompt.
type Talker func(ctx context.Context, system string, history []claude.ChatMessage, msg string) (string, error)

type talkReplyMsg struct {
	of   *talk // the talk it answers
	text string
	err  error
}

// talk is an open conversation.
type talk struct {
	*bonds.Talk
	waiting bool
}

// startTalk opens a conversation with the selected companion.
func (m Model) startTalk() (Model, tea.Cmd) {
	if len(m.members) == 0 {
		return m, nil
	}
	b := m.members[m.cursor]
	switch {
	case bonds.TalkRefusal(b) != "":
		m.note = bonds.TalkRefusal(b)
		return m, nil
	case m.talker == nil:
		m.note = "Talking needs ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)."
		return m, nil
	}
	cards, err := m.store.StudyCards(time.Now()) // the words on their saved schedules, and today's new ones
	if err != nil {
		m.loadErr = err
	}
	words := bonds.StudyWords(cards, rand.New(rand.NewSource(time.Now().UnixNano())))
	return m.openTalk(bonds.CompanionTalk(b, words))
}

// openTalk starts a conversation.
func (m Model) openTalk(t *bonds.Talk) (Model, tea.Cmd) {
	m.talk = &talk{Talk: t}
	m.input.Reset()
	m.note = ""
	return m, tea.Batch(m.send(journey.TalkOpener), m.input.Focus())
}

// TalkAbout opens a conversation about an episode with the Monkey King,
// built around its words. He tells these stories himself, so he will talk
// them over before joining the pilgrimage.
func (m Model) TalkAbout(title string, lines []model.DialogueLine, words []model.Card) (Model, tea.Cmd) {
	m = m.Refresh()
	if m.talker == nil {
		m.note = "Talking needs ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)."
		return m, nil
	}
	for i, b := range m.members {
		if b.Name == episode.Talker {
			m.cursor = i
			words = episode.TalkWords(words, bonds.TalkWords)
			return m.openTalk(bonds.NewTalk(b, episode.TalkPrompt(b.Companion, b.Bond, title, lines, words), words))
		}
	}
	return m, nil
}

// send asks the companion to answer msg.
func (m *Model) send(msg string) tea.Cmd {
	t := m.talk
	t.waiting = true
	history := t.Say(msg)
	talker, system := m.talker, t.System
	return func() tea.Msg {
		reply, err := talker(context.Background(), system, history, msg)
		return talkReplyMsg{t, reply, err}
	}
}

// onReply shows the companion's answer and credits the learner's last message.
func (m Model) onReply(msg talkReplyMsg) Model {
	t := m.talk
	if t == nil || msg.of != t {
		return m // that talk was ended
	}
	t.waiting = false
	if msg.err != nil {
		t.Failed() // let the learner try again
		m.note = "Couldn't reach Claude: " + msg.err.Error()
		if len(t.History) == 0 {
			// The opener failed: end the talk, as the iPhone does, or the
			// learner's first line would be taken for the opener.
			m.talk = nil
		}
		return m
	}
	if note, _ := t.Heard(m.store, msg.text, time.Now()); note != "" { //nolint:errcheck // the note carries the error
		m.note = note
	}
	return m
}

// updateTalk types and sends; esc ends the conversation.
func (m Model) updateTalk(k tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case k.Type == tea.KeyEsc && !m.input.Composing():
		err := m.talk.End(m.store, time.Now())
		m.talk = nil
		m = m.Refresh()
		if err != nil {
			m.note = "Could not save the bond: " + err.Error()
		}
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		text := strings.TrimSpace(m.input.Value())
		if text == "" || m.talk.waiting {
			return m, nil
		}
		m.input.Reset()
		return m, m.send(text)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

func (m Model) talkView() string {
	t := m.talk
	var b strings.Builder
	b.WriteString(m.title("谈心 Talking with "+t.With.Name+" "+t.With.English) + "\n")
	var words []string
	for _, w := range t.Words {
		english := strings.Fields(w.English) // each word muted, so a wrap keeps the colour
		for i, e := range english {
			english[i] = ui.MutedStyle.Render(e)
		}
		words = append(words, ui.ChineseStyle.Render(w.Chinese)+" "+w.Pinyin+" "+strings.Join(english, " "))
	}
	b.WriteString(ui.WrapIndent("Use these: "+strings.Join(words, " · "), m.width) + "\n\n")

	width := m.talkWidth()
	var lines []string
	for _, h := range t.Shown() { // the opener stays hidden
		who := ui.ChineseStyle.Render(t.With.Name + "：")
		if h.Role == "user" {
			who = ui.SubtitleStyle.Render("你：")
		}
		lines = append(lines, who)
		for _, l := range strings.Split(ui.WrapText(h.Content, width), "\n") {
			lines = append(lines, "  "+l)
		}
	}
	if t.waiting {
		lines = append(lines, ui.MutedStyle.Render(t.With.Name+" is thinking…"))
	}
	if keep := max(m.height-12, 6); len(lines) > keep {
		lines = lines[len(lines)-keep:]
	}
	for _, l := range lines {
		b.WriteString("  " + l + "\n")
	}
	b.WriteString("\n  " + m.input.View() + "\n")
	if m.note != "" {
		b.WriteString(ui.WarningStyle.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	b.WriteString(ui.HelpStyle.Width(max(m.width, 0)).Render(fmt.Sprintf("  enter send · ctrl+space pinyin/English · esc end · bond from talk today, up to %d", wiki.TalkCap)))
	return b.String()
}

// talkWidth is the columns a talk's lines wrap to.
func (m Model) talkWidth() int {
	if m.width > 0 {
		return max(m.width-8, 30)
	}
	return 76
}
