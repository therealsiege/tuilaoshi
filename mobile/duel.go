package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
)

// The idiom-chain duel (成语接龙) on the phone, by the Mac's rules
// (bonds.Duel): StartDuel has the companion open, DuelPlay answers with an
// idiom starting where theirs ended, DuelHint asks for one (that link earns
// no bond), and EndDuel saves what was played. Claude referees and plays the
// companion through the game's server; when it can't be reached the duel
// stays as it was and its note says why, plainly.

type idiomView struct {
	Text    string `json:"text"`
	Pinyin  string `json:"pinyin"`
	Meaning string `json:"meaning"`
}

type duelView struct {
	With     string     `json:"with"`
	English  string     `json:"english"`
	Chain    []string   `json:"chain"` // the idioms before the last
	Last     *idiomView `json:"last,omitempty"`
	Lives    int        `json:"lives"`
	MaxLives int        `json:"maxLives"`
	Links    int        `json:"links"`
	ToWin    int        `json:"toWin"`
	Hint     *idiomView `json:"hint,omitempty"` // the first character shows; the rest are blanks
	Won      bool       `json:"won,omitempty"`
	Over     bool       `json:"over,omitempty"`
	Pay      int        `json:"pay"`
	Note     string     `json:"note,omitempty"`
}

func toDuel(d *bonds.Duel) (string, error) {
	out := duelView{With: d.With.Name, English: d.With.English, Chain: []string{}, Lives: d.Lives, MaxLives: bonds.DuelLives,
		Links: d.Links, ToWin: bonds.DuelLinks, Won: d.Won, Over: d.Over, Pay: bonds.DuelWinPay, Note: d.Note}
	if n := len(d.Chain); n > 1 {
		out.Chain = append(out.Chain, d.Chain[:n-1]...)
	}
	if d.Last.Text != "" {
		out.Last = &idiomView{d.Last.Text, d.Last.Pinyin, d.Last.Meaning}
	}
	if h := d.Hint; h != nil {
		r := []rune(h.Text)
		blanks := ""
		for range max(len(r)-1, 0) {
			blanks += "□"
		}
		out.Hint = &idiomView{string(r[:min(1, len(r))]) + blanks, h.Pinyin, h.Meaning}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// duelMove asks Claude for the open duel's next move and applies it. The
// caller holds c.mu, which is let go while Claude thinks, so leaving the
// duel and the rest of the game don't wait; a second move waits its turn,
// and an answer that comes after the duel was left is dropped (it was
// saved when it was left).
func (c *Core) duelMove(cl *claude.Client, attempt string, hint bool) error {
	d := c.duel
	if c.duelWaits == d {
		return errDuelWaits
	}
	d.Note = ""
	chain := append([]string(nil), d.Chain...)
	c.duelWaits = d
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	turn, err := cl.IdiomMove(ctx, d.With.Name, chain, attempt, hint)
	c.mu.Lock()
	if c.duelWaits == d {
		c.duelWaits = nil
	}
	if c.duel != d {
		return errDuelLeft
	}
	if err != nil {
		d.Note = plainly(err)
		return nil
	}
	return d.Apply(c.store, turn, attempt, hint, time.Now())
}

var (
	errDuelWaits = errors.New("wait for the answer to the last move")
	errDuelLeft  = errors.New("the duel was left while Claude thought")
)

// StartDuel opens a duel with a member (the Monkey King duels before he
// joins) and returns it as JSON once the companion has opened. When
// Claude can't be reached the error says why, plainly.
func (c *Core) StartDuel(server, token, name string) (string, error) {
	m, err := c.member(name)
	if err != nil {
		return "", err
	}
	if why := bonds.DuelRefusal(m); why != "" {
		return "", errors.New(why)
	}
	cl, err := viaServer(server, token)
	if err != nil {
		return "", errors.New(plainly(err))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.duel != nil { // one left whose save failed
		if err := c.duel.Finish(c.store, time.Now()); err != nil {
			return "", err
		}
	}
	c.duel = bonds.NewDuel(m, time.Now())
	if err := c.duelMove(cl, "", false); err != nil {
		return "", err
	}
	if len(c.duel.Chain) == 0 {
		note := c.duel.Note
		if note == "" {
			note = c.duel.With.Name + " couldn't think of an opening idiom. Try again."
		}
		c.duel = nil
		return "", errors.New(note)
	}
	return toDuel(c.duel)
}

// onDuel runs a move in the open duel.
func (c *Core) onDuel(server, token string, move func(*claude.Client) error) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.duel
	if d == nil {
		return "", errors.New("no duel is open")
	}
	if d.Over {
		return toDuel(d)
	}
	cl, err := viaServer(server, token)
	if err != nil {
		d.Note = plainly(err)
		return toDuel(d)
	}
	if err := move(cl); err != nil {
		return "", err
	}
	return toDuel(d)
}

// DuelPlay answers with the idiom typed (its four Han characters).
func (c *Core) DuelPlay(server, token, typed string) (string, error) {
	attempt, why := bonds.Attempt(typed)
	if why != "" {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.duel == nil {
			return "", errors.New("no duel is open")
		}
		c.duel.Note = why
		return toDuel(c.duel)
	}
	return c.onDuel(server, token, func(cl *claude.Client) error { return c.duelMove(cl, attempt, false) })
}

// DuelHint asks for an idiom that would chain; the next link earns no bond.
func (c *Core) DuelHint(server, token string) (string, error) {
	return c.onDuel(server, token, func(cl *claude.Client) error { return c.duelMove(cl, "", true) })
}

// EndDuel saves the duel (its answers, the idioms met, a win's copper) and
// closes it. One that can't be saved stays, to end again.
func (c *Core) EndDuel() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.duel
	if d == nil {
		return nil
	}
	if err := d.Finish(c.store, time.Now()); err != nil {
		return err
	}
	c.duel = nil
	return nil
}
