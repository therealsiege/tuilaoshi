package bonds

import (
	"fmt"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Talk is a conversation with a companion: they speak in their own voice
// around a few words the learner is studying and grade each reply; real
// Chinese that uses the words raises the bond, up to wiki.TalkCap points
// a day.
type Talk struct {
	With    Member
	System  string
	History []claude.ChatMessage // what Claude has seen, including the hidden opener
	Words   []model.Card
	Gained  int // bond points earned in this conversation

	unsaved int // bond points graded but not yet saved
}

// NewTalk opens a conversation with a member on a system prompt (see
// journey.TalkPrompt) around words. Its first message is journey.TalkOpener.
func NewTalk(with Member, system string, words []model.Card) *Talk {
	return &Talk{With: with, System: system, Words: words}
}

// CompanionTalk is a member's own conversation, around words.
func CompanionTalk(with Member, words []model.Card) *Talk {
	return NewTalk(with, journey.TalkPrompt(with.Companion, with.Bond, words), words)
}

// Say records the learner's message (or the opener) and returns the
// history Claude is to see before it.
func (t *Talk) Say(msg string) []claude.ChatMessage {
	before := append([]claude.ChatMessage(nil), t.History...)
	t.History = append(t.History, claude.ChatMessage{Role: "user", Content: msg})
	return before
}

// Failed takes back the last message when Claude couldn't answer it, so
// the learner can send it again.
func (t *Talk) Failed() {
	if n := len(t.History); n > 0 && t.History[n-1].Role == "user" {
		t.History = t.History[:n-1]
	}
}

// Heard keeps the companion's reply and credits the learner's last
// message, returning what to tell the learner ("" after the opener).
func (t *Talk) Heard(store *wiki.Store, reply string, now time.Time) (string, error) {
	text, grade := journey.ParseTalkReply(reply)
	t.History = append(t.History, claude.ChatMessage{Role: "assistant", Content: text})
	if len(t.History) <= 2 { // the opener
		return "", nil
	}
	t.unsaved += grade
	added, err := t.saveBond(store, now)
	switch {
	case err != nil:
		return "The bond couldn't be saved; it's kept for your next reply: " + err.Error(), err
	case added > 0:
		t.Gained += added
		return fmt.Sprintf("Bond +%d with %s", added, t.With.Name), nil
	case grade > 0:
		return fmt.Sprintf("You've talked enough with %s today to raise the bond; keep chatting for practice.", t.With.Name), nil
	}
	return "Answer in Chinese, using one of the words, to raise the bond.", nil
}

// End saves bond points still unsaved when the conversation is left.
func (t *Talk) End(store *wiki.Store, now time.Time) error {
	_, err := t.saveBond(store, now)
	return err
}

// saveBond saves the bond points graded and not yet saved, returning how
// many were added (the day's cap may take some); on a failure they're kept.
func (t *Talk) saveBond(store *wiki.Store, now time.Time) (int, error) {
	if t.unsaved == 0 {
		return 0, nil
	}
	added, err := store.AddTalkBond(t.With.Name, t.unsaved, now)
	if err != nil {
		return 0, err
	}
	t.unsaved = 0
	return added, nil
}

// Shown is the conversation as the learner sees it: without the hidden
// opener.
func (t *Talk) Shown() []claude.ChatMessage {
	if len(t.History) == 0 {
		return nil
	}
	return t.History[1:]
}
