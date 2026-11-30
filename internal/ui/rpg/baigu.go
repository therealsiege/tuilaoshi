package rpg

import (
	"context"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
)

// 三打白骨精: the White Bone Demon's tribulation, fought as her three
// disguises by the rules in internal/fight (baigu.go). This screen reads
// the girl's words, speaks the old woman's story, and has the old man's
// round written and graded by Claude where there is a key.

// stateBaigu is the three disguises, entered from the tribulation's intro.
const stateBaigu viewState = 100

const (
	baiguAsk     = fight.BaiguAsk
	baiguGrading = fight.BaiguGrading
	baiguRight   = fight.BaiguRight
	baiguWrong   = fight.BaiguWrong
	baiguWon     = fight.BaiguWon
)

// baiguPay is the copper paid for seeing through all three, as for a boss.
const baiguPay = fight.BaiguPay

// Grader grades Chinese written for a task against criteria, 0-2, with feedback.
type Grader func(ctx context.Context, task, criteria, answer string) (int, string, error)

// baiguGradeMsg carries Claude's grade of a written answer; seq ties it to
// the answer it grades.
type baiguGradeMsg struct {
	seq      int
	score    int
	feedback string
	err      error
}

// baiguState is how far the three disguises have gone (fight.Baigu), and
// what this screen keeps beside: the written answer and its grading, and
// how the passage is shown.
type baiguState struct {
	fight.Baigu
	typed    string // the written answer
	feedback string // Claude's note on the written answer
	note     string // why grading failed
	listen   bool   // the old woman's story is spoken, so its words stay hidden
	english  bool   // e: show the passage's English where the screen is too short for both
	seq      int    // written answers sent, so a stale grade is ignored
}

// WithClaude lets the old man's round be answered in writing and graded by
// Claude; without a client it is answered by choosing a sentence.
func (m Model) WithClaude(c *claude.Client) Model {
	if c != nil {
		m.grader = c.GradeWriting
	}
	return m
}

// InputComposing reports whether a typed answer is mid-composition, so esc
// cancels it rather than fleeing.
func (m Model) InputComposing() bool {
	return m.input.Composing() || (m.state == stateBaigu && m.bgIn.Composing())
}

// newBaiguInput is the answer box for the old man's round.
func newBaiguInput(dict *input.Dict) input.Model {
	in := input.NewWithDict(dict)
	in.SetPlaceholder("write in Chinese: type pinyin, then pick characters")
	in.SetCharLimit(60)
	return in
}

// baiguFight reports whether this road battle is the White Bone Demon's
// tribulation, fought as her three disguises.
func (m Model) baiguFight() bool {
	return m.road && fight.BaiguFight(m.stage)
}

// startBaigu readies the three disguises in place of the stage's gauntlet;
// the boss battle stays loaded for the intro's portrait and the wounds.
func (m *Model) startBaigu() {
	m.gauntlet, m.foe = nil, 0
	m.battle = m.stageBattle()
	m.bg = baiguState{Baigu: fight.NewBaigu(rand.New(rand.NewSource(time.Now().UnixNano())))}
}

// baiguRound is the disguise faced now and the round it is told in.
func (m Model) baiguRound() (journey.Disguise, journey.BaiguRound) { return m.bg.Round() }

// baiguWrites reports whether the current round is answered by writing.
func (m Model) baiguWrites() bool {
	d, _ := m.baiguRound()
	return d.Skill == "writing" && m.grader != nil
}

// askBaigu starts the current disguise's round: choices shuffled, the old
// woman's story spoken when there is a voice, the answer box readied for
// the old man.
func (m Model) askBaigu() (Model, tea.Cmd) {
	m.state = stateBaigu
	d, r := m.baiguRound()
	bg := &m.bg
	bg.Ask()
	bg.typed, bg.feedback, bg.note = "", "", ""
	bg.listen, bg.english = false, false
	switch {
	case d.Skill == "listening" && ui.Audible(m.tts):
		m.ttsErr = nil
		bg.listen = true
		return m, ui.SpeakCmd(m.tts, r.Text, "zh")
	case m.baiguWrites():
		m.bgIn.Reset()
		m.bgIn.SetMode(ui.AnswerMode())
		return m, m.bgIn.Focus()
	}
	return m, nil
}

// updateBaigu handles keys while the disguises are faced.
func (m Model) updateBaigu(msg tea.KeyMsg) (Model, tea.Cmd) {
	enter := key.Matches(msg, m.gkeys.Enter) || msg.Type == tea.KeySpace
	switch m.bg.Phase {
	case baiguAsk:
		if m.baiguWrites() {
			if key.Matches(msg, m.gkeys.Enter) && !m.bgIn.Composing() {
				return m.submitBaigu()
			}
			var cmd tea.Cmd
			m.bgIn, cmd = m.bgIn.Update(msg)
			return m, cmd
		}
		if s := msg.String(); s == "r" && m.bg.listen {
			_, r := m.baiguRound()
			return m, ui.SpeakCmd(m.tts, r.Text, "zh")
		} else if len(s) == 1 && s[0] >= '1' && int(s[0]-'1') < len(m.bg.Order) {
			right, err := m.bg.Choose(int(s[0] - '1'))
			if err != nil {
				return m, nil
			}
			return m.judged(right), nil
		}
	case baiguRight, baiguWrong:
		if enter {
			if err := m.bg.Next(); err != nil {
				return m, nil
			}
			if m.bg.Phase == baiguWon {
				return m.winBaigu(), nil
			}
			return m.askBaigu()
		}
	case baiguWon:
		if enter {
			return m, ui.SwitchTo(ui.ViewMap)
		}
	}
	if msg.String() == "e" && (m.bg.Phase == baiguRight || m.bg.Phase == baiguWrong) {
		m.bg.english = !m.bg.english
	}
	return m, nil
}

// submitBaigu sends the written answer to Claude.
func (m Model) submitBaigu() (Model, tea.Cmd) {
	text := strings.TrimSpace(m.bgIn.Value())
	if text == "" {
		return m, nil
	}
	_, r := m.baiguRound()
	m.bgIn.Blur()
	m.bg.typed, m.bg.Phase, m.bg.note = text, baiguGrading, ""
	m.bg.seq++
	seq, grader := m.bg.seq, m.grader
	task := r.Text + "\n" + r.Question + " (" + r.QuestionEnglish + ")"
	return m, func() tea.Msg {
		score, fb, err := grader(context.Background(), task, r.Criteria, text)
		return baiguGradeMsg{seq: seq, score: score, feedback: fb, err: err}
	}
}

// onBaiguGrade judges the written answer by Claude's grade; when Claude
// can't be reached the answer can be sent again.
func (m Model) onBaiguGrade(msg baiguGradeMsg) (Model, tea.Cmd) {
	if m.state != stateBaigu || m.bg.Phase != baiguGrading || msg.seq != m.bg.seq {
		return m, nil
	}
	if msg.err != nil {
		m.bg.Phase, m.bg.note = baiguAsk, "Couldn't reach Claude: "+msg.err.Error()
		return m, m.bgIn.Focus()
	}
	m.bg.feedback = msg.feedback
	return m.judgeBaigu(msg.score > 0), nil
}

// judgeBaigu settles the current disguise by a written answer graded.
func (m Model) judgeBaigu(right bool) Model {
	m.bg.Judge(right)
	return m.judged(right)
}

// judged sounds the disguise just settled (fight.Baigu.Judge): seen
// through, or the wrong thing unmasked, which angers the master.
func (m Model) judged(right bool) Model {
	m.bg.listen = false // her words show once answered
	if right {
		ui.Cue(audio.Right)
		return m
	}
	ui.Cue(audio.Wrong)
	if m.store != nil {
		if err := fight.AngerMaster(m.store); err != nil {
			m.saveErr = err
		}
	}
	return m
}

// winBaigu clears the tribulation as a won boss battle does: the boss's
// copper and ingot, her card in the collection, and the stage recorded.
func (m Model) winBaigu() Model {
	ui.Cue(audio.Victory)
	if m.store == nil || m.saved {
		return m
	}
	paid, err := fight.WinBaigu(m.store, *m.stage)
	if err != nil {
		m.saveErr = err
		return m
	}
	m.earned, m.wallet = paid.Earned, paid.Wallet
	m.saved = true
	return m
}

// Typing reports whether a text box has the keyboard (a typed answer, or
// the old man's round), so the app lets ? be typed.
func (m Model) Typing() bool {
	return m.input.Focused() || (m.state == stateBaigu && m.bgIn.Focused())
}
