package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	campnews "github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/segment"
)

// The tutor chat and sparring (the idiom-chain duel) on the phone, with the
// Mac's prompts and rules (internal/camp). Like the other Claude calls each
// takes the server and the token, and a call that can't be made (signed
// out, a message that can't be sent) is refused before anything is asked
// of Claude.

type chatReply struct {
	Reply  string        `json:"reply"`
	Spoken string        `json:"spoken"` // the reply's Chinese, for the voice
	Lines  []readingLine `json:"lines"`  // the reply split into words and glossed
}

// Chat sends a message to the tutor with the conversation so far (JSON
// [{role, content}], the learner first) and returns the tutor's answer as
// JSON: the reply, its Chinese to read aloud, and its lines glossed word by
// word for pinyin over the characters.
func (c *Core) Chat(server, token, historyJSON, message string) (string, error) {
	text, err := campnews.ChatText(message)
	if err != nil {
		return "", err
	}
	var history []claude.ChatMessage
	if strings.TrimSpace(historyJSON) != "" {
		var turns []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal([]byte(historyJSON), &turns); err != nil {
			return "", fmt.Errorf("reading the conversation: %w", err)
		}
		for _, t := range turns {
			history = append(history, claude.ChatMessage{Role: t.Role, Content: t.Content})
		}
	}
	if err := campnews.ChatHistory(history); err != nil {
		return "", err
	}
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	reply, err := cl.Chat(ctx, history, text)
	if err != nil {
		return "", err
	}
	out := chatReply{Reply: reply, Spoken: campnews.SpokenChinese(reply), Lines: textLines(reply)}
	gloss, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	for i := range out.Lines {
		out.Lines[i].Tokens = gloss(out.Lines[i].Tokens[0].Text, out.Lines[i].Pinyin)
	}
	readCommon(out.Lines)
	data, err := json.Marshal(out)
	return string(data), err
}

// textLines is text as reading lines, one token each, blank lines dropped.
func textLines(text string) []readingLine {
	lines := []readingLine{}
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, readingLine{Tokens: []token{{Text: l}}})
		}
	}
	return lines
}

// commonPinyin is the usual reading of each common character.
var commonPinyin = func() map[string]string {
	m := map[string]string{}
	for _, c := range segment.CommonChars {
		if _, ok := m[c.Char]; !ok {
			m[c.Char] = c.Pinyin
		}
	}
	return m
}()

// readCommon gives a common character the glossary didn't know its usual
// reading, so pinyin stands over most of a reply.
func readCommon(lines []readingLine) {
	for i := range lines {
		for j, t := range lines[i].Tokens {
			if t.Word && t.Pinyin == "" {
				lines[i].Tokens[j].Pinyin = commonPinyin[t.Text]
			}
		}
	}
}

type sparPartner struct {
	Name    string `json:"name"`
	English string `json:"english"`
	Joined  bool   `json:"joined"`
	Why     string `json:"why,omitempty"` // why they can't duel yet
}

// SparPartners lists the companions to duel as JSON: each with whether
// they've joined, and why one who can't duel yet can't.
func (c *Core) SparPartners() (string, error) {
	cleared, err := c.store.ClearedStages()
	if err != nil {
		return "", err
	}
	out := []sparPartner{}
	for _, m := range journey.Party(cleared) {
		if journey.BondFor(m.Name) == nil {
			continue
		}
		p := sparPartner{Name: m.Name, English: m.English, Joined: m.Unlocked}
		if err := campnews.CanDuel(m.Name, m.Unlocked); err != nil {
			p.Why = err.Error()
		}
		out = append(out, p)
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// SparStart opens a duel with a companion and returns it as JSON after
// their opening idiom; pass it back to SparPlay, SparHint and SparEnd.
func (c *Core) SparStart(server, token, companion string) (string, error) {
	cleared, err := c.store.ClearedStages()
	if err != nil {
		return "", err
	}
	var found *journey.Companion
	for _, m := range journey.Party(cleared) {
		if m.Name == companion && journey.BondFor(m.Name) != nil {
			found = &m
		}
	}
	if found == nil {
		return "", fmt.Errorf("no companion %q to duel", companion)
	}
	if err := campnews.CanDuel(found.Name, found.Unlocked); err != nil {
		return "", err
	}
	if err := c.saveOwedSpars(); err != nil {
		return "", fmt.Errorf("an earlier duel couldn't be saved: %w", err)
	}
	return c.sparMove(server, token, campnews.NewDuel(found.Name, time.Now()), "", false)
}

// SparPlay plays the learner's idiom in the duel (JSON, from SparStart or
// an earlier move) and returns the duel after the referee's answer. An
// idiom that isn't four characters is refused without asking Claude.
func (c *Core) SparPlay(server, token, duelJSON, idiom string) (string, error) {
	d, err := readDuel(duelJSON)
	if err != nil {
		return "", err
	}
	attempt, ok := campnews.DuelAttempt(idiom)
	if !ok {
		return "", campnews.ErrNotFour
	}
	return c.sparMove(server, token, d, attempt, false)
}

// SparHint asks for an idiom the learner could play; the link it helps
// with earns no bond.
func (c *Core) SparHint(server, token, duelJSON string) (string, error) {
	d, err := readDuel(duelJSON)
	if err != nil {
		return "", err
	}
	return c.sparMove(server, token, d, "", true)
}

// SparEnd saves a duel left before it was over, as leaving it on the Mac
// does; a finished duel was saved when it ended. A duel whose save failed,
// left or finished, is saved again: only what wasn't saved before.
func (c *Core) SparEnd(duelJSON string) error {
	var d campnews.Duel
	if err := json.Unmarshal([]byte(duelJSON), &d); err != nil {
		return fmt.Errorf("reading the duel: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := sparKey(&d)
	if owed := c.sparsOwed[key]; owed != nil {
		return c.saveSpar(key, owed)
	}
	if d.Over || c.sparsEnded[key] {
		return nil // a move in flight finished it
	}
	c.sparEnded(&d)
	return c.saveSpar(key, &d)
}

// saveSpar saves an ended duel, keeping it to save again if anything
// failed. The caller holds c.mu.
func (c *Core) saveSpar(key string, d *campnews.Duel) error {
	err := d.Finish(c.store, time.Now())
	c.oweSpar(key, d)
	return err
}

// oweSpar keeps an ended duel that isn't all saved, or forgets it once it
// is. The caller holds c.mu.
func (c *Core) oweSpar(key string, d *campnews.Duel) {
	if d.Saved() {
		delete(c.sparsOwed, key)
		return
	}
	if c.sparsOwed == nil {
		c.sparsOwed = map[string]*campnews.Duel{}
	}
	c.sparsOwed[key] = d
}

// saveOwedSpars tries again to save each ended duel that isn't all saved.
func (c *Core) saveOwedSpars() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var errs []error
	for key, d := range c.sparsOwed {
		errs = append(errs, c.saveSpar(key, d))
	}
	return errors.Join(errs...)
}

// errLeftSpar refuses a move on a duel that is over, or was left while
// the referee thought (it was saved then).
var errLeftSpar = errors.New("this duel is over; start another")

// sparKey names a duel by its companion and when it started.
func sparKey(d *campnews.Duel) string {
	return d.With + " " + d.Session.StartedAt.Format(time.RFC3339Nano)
}

// sparEnded marks the duel saved, so neither a late move nor a late
// SparEnd saves it again. The caller holds c.mu.
func (c *Core) sparEnded(d *campnews.Duel) {
	if c.sparsEnded == nil {
		c.sparsEnded = map[string]bool{}
	}
	c.sparsEnded[sparKey(d)] = true
}

func readDuel(data string) (*campnews.Duel, error) {
	var d campnews.Duel
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		return nil, fmt.Errorf("reading the duel: %w", err)
	}
	if d.With == "" || d.Over {
		return nil, errLeftSpar
	}
	return &d, nil
}

// sparMove asks the referee for the next move and applies it. When Claude
// can't be reached the call fails and the duel is as it was.
func (c *Core) sparMove(server, token string, d *campnews.Duel, attempt string, hint bool) (string, error) {
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	left := c.sparsEnded[sparKey(d)]
	c.mu.Unlock()
	if left {
		return "", errLeftSpar
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	turn, err := cl.IdiomMove(ctx, d.With, d.Chain, attempt, hint)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sparsEnded[sparKey(d)] { // left while the referee thought: saved then
		return "", errLeftSpar
	}
	err = d.Apply(c.store, turn, attempt, hint, time.Now())
	out := sparOut{Duel: d}
	if d.Over {
		// The move was played: show the ending, and what wasn't saved;
		// SparEnd on it saves that.
		c.sparEnded(d)
		c.oweSpar(sparKey(d), d)
		if err != nil {
			out.SaveError, err = err.Error(), nil
		}
	}
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// sparOut is a duel as the phone gets it, with why its ending couldn't be
// saved.
type sparOut struct {
	*campnews.Duel
	SaveError string `json:"saveError,omitempty"`
}
