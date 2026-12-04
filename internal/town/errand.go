package town

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Errands (任务对话): a town offers one a day, a goal and a person to see,
// such as booking a room for five at the inn and asking for hot water.
// Claude plays the person and says, after each reply, which of the goal's
// points the learner has got across; when every point is done the errand
// pays its reward and lifts the party's spirits. After journey.ErrandTurns
// things said without finishing, the person has to see to someone else.

// Errand is an errand under way.
type Errand struct {
	Town     journey.Town
	Errand   journey.Errand
	Done     map[string]bool // points got across, by id
	Turns    int             // things said
	History  []claude.ChatMessage
	Lines    []Line
	Finished bool // every point done and the reward paid
}

// OutOfTurns reports whether every turn is spent without finishing.
func (e *Errand) OutOfTurns() bool {
	return !e.Finished && !e.Owed() && e.Turns >= journey.ErrandTurns
}

// Owed reports whether every point is done but the reward isn't saved yet:
// Settle tries again, even after the last turn.
func (e *Errand) Owed() bool { return !e.Finished && len(e.Done) >= len(e.Errand.Points) }

// errandPrompt sets the person's character, the points to listen for and
// the reply format.
const errandPrompt = `You are %s (%s), a %s in %s, a town on the road west in Journey to the West. %s
A travelling monk who is learning Chinese (around HSK3-4) has come to you on an errand. Without telling you outright, they need to get these points across, each with an id:
%s
Stay in character and react naturally to what they say. Don't guess or offer what they want before they say it; if something is unclear, ask about it simply. A point counts once its meaning has been said in understandable Chinese, even with small mistakes.
Answer in one to three short sentences of simple spoken Chinese (HSK3-4), in character.
Then on separate lines, exactly:
EN: <the English of what you said>
DONE: <the ids of every point the traveller has got across so far in the whole conversation, separated by commas, or none>`

// ErrandSystem is the person's system prompt for an errand in a town.
func ErrandSystem(e journey.Errand, town string) string {
	var points strings.Builder
	for _, p := range e.Points {
		fmt.Fprintf(&points, "- %s: %s\n", p.ID, p.Listen)
	}
	return fmt.Sprintf(errandPrompt, e.Name, e.Role, e.RoleEnglish, town, e.Persona, strings.TrimRight(points.String(), "\n"))
}

// ParseErrand reads the person's reply: the Chinese, its English, and the
// ids of the points done, keeping only the errand's own.
func ParseErrand(reply string, e journey.Errand) (zh, en string, done []string) {
	var said []string
	for _, line := range strings.Split(reply, "\n") {
		line = strings.TrimSpace(line)
		if v, ok := journey.ReplyField(line, "EN"); ok {
			en = v
		} else if v, ok := journey.ReplyField(line, "DONE"); ok {
			for _, id := range strings.FieldsFunc(v, func(r rune) bool { return r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
				id = strings.ToLower(id)
				if slices.ContainsFunc(e.Points, func(p journey.ErrandPoint) bool { return p.ID == id }) && !slices.Contains(done, id) {
					done = append(done, id)
				}
			}
		} else if line != "" {
			said = append(said, line)
		}
	}
	return strings.Join(said, " "), en, done
}

// StartErrand starts the town's errand for today, spending the day's
// errand, unless it was taken: then it says so.
func StartErrand(s *wiki.Store, t journey.Town, now time.Time) (*Errand, string, error) {
	taken, err := s.ErrandTaken(t.ID, now)
	if err != nil {
		return nil, "", err
	}
	if taken {
		return nil, "You've done this town's errand today: there's another tomorrow.", nil
	}
	if err := s.TakeErrand(t.ID, now); err != nil {
		return nil, "", err
	}
	e := journey.ErrandFor(t.ID, now)
	return &Errand{
		Town:    t,
		Errand:  e,
		Done:    map[string]bool{},
		Lines:   []Line{{true, e.Opening, e.OpeningEnglish}},
		History: []claude.ChatMessage{{Role: "user", Content: "（客人走过来）"}, {Role: "assistant", Content: e.Opening}},
	}, "", nil
}

// Say spends a turn on something said and returns the person's system
// prompt and the talk before it, for the Talker; the reply goes to Hear,
// or a failed call to Unsay.
func (e *Errand) Say(said string) (string, []claude.ChatMessage) {
	e.Turns++
	e.Lines = append(e.Lines, Line{false, said, ""})
	history := append([]claude.ChatMessage{}, e.History...)
	e.History = append(e.History, claude.ChatMessage{Role: "user", Content: said})
	return ErrandSystem(e.Errand, e.Town.Name), history
}

// Unsay takes back what was said when the call failed: it costs no turn.
func (e *Errand) Unsay() {
	e.Turns--
	e.Lines = e.Lines[:len(e.Lines)-1]
	e.History = e.History[:len(e.History)-1]
}

// Hear takes the person's reply and checks off the points done; when all
// are, it pays the reward once and lifts the party's spirits. A reply with
// no Chinese in it takes back what was said (claude.ErrNoReply).
func (e *Errand) Hear(s *wiki.Store, reply string, now time.Time) error {
	zh, en, done := ParseErrand(reply, e.Errand)
	if zh == "" {
		e.Unsay()
		return claude.ErrNoReply
	}
	e.Lines = append(e.Lines, Line{true, zh, en})
	e.History = append(e.History, claude.ChatMessage{Role: "assistant", Content: zh})
	for _, id := range done {
		e.Done[id] = true
	}
	return e.Settle(s, now)
}

// Settle pays an owed errand's reward once and lifts the party's spirits;
// if the reward can't be saved, the errand stays owed and can try again.
func (e *Errand) Settle(s *wiki.Store, now time.Time) error {
	if !e.Owed() {
		return nil
	}
	// The reward and the lift are saved in one write: a lift saved apart
	// could fail after the reward, and the finished errand never lifts again.
	cleared, err := s.ClearedStages()
	if err != nil {
		return err
	}
	tr, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return err
	}
	tr.Apply(journey.Outcome{Morale: journey.ErrandMorale}, members)
	if err := s.FinishErrandWithTrail(e.Town.ID, e.Errand.Goal, now, wiki.Wallet{Tongqian: e.Errand.Reward}, tr); err != nil {
		return err
	}
	e.Finished = true
	return nil
}

// Talk says something and hears the reply through talk; a failed call or
// a blank reply is taken back. An owed reward is paid instead.
func (e *Errand) Talk(ctx context.Context, s *wiki.Store, talk Talker, said string, now time.Time) error {
	if e.Owed() { // the reward failed to save: pay it, nothing is said
		return e.Settle(s, now)
	}
	if e.Finished || e.OutOfTurns() {
		return fmt.Errorf("the errand is over")
	}
	system, history := e.Say(said)
	reply, err := talk(ctx, system, history, said)
	if err != nil {
		e.Unsay()
		return err
	}
	return e.Hear(s, reply, now)
}

// LastWords is the person's last words, to read aloud.
func (e *Errand) LastWords() string { return lastWords(e.Lines) }
