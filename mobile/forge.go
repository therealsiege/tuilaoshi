package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/forge"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// The character forge (字炉) on the phone, by the Mac's rules (forge.Round):
// StartForge picks a round of characters still being learned, asking
// Claude through the game's server for the parts of any not yet cached;
// ForgePick, ForgeUndo and ForgeStrike build the one shown from the tray;
// ForgeNext goes on (a new round after the last); EndForge saves. Signed
// out, or with the server unreachable, the characters already decomposed
// are forged and the note says why the others aren't.

// forgeSample is a few common characters with their parts, for UI tests
// (ForgeSample), which have no server to ask.
var forgeSample = map[string][]string{
	"好": {"女", "子"}, "河": {"氵", "可"}, "林": {"木", "木"}, "明": {"日", "月"},
	"妈": {"女", "马"}, "想": {"相", "心"}, "你": {"亻", "尔"}, "他": {"亻", "也"},
}

type forgeMaterial struct {
	Name    string `json:"name"`
	English string `json:"english"`
}

type forgeView struct {
	State   string         `json:"state"` // forging, struck or empty
	N       int            `json:"n"`     // the character's place in the round, from 1
	Of      int            `json:"of"`
	Pinyin  string         `json:"pinyin,omitempty"`
	English string         `json:"english,omitempty"`
	Slots   int            `json:"slots"`  // how many parts it has
	Picked  []string       `json:"picked"` // the parts picked, in order
	Tray    []string       `json:"tray"`
	Chinese string         `json:"chinese,omitempty"` // once struck
	Parts   []string       `json:"parts,omitempty"`   // once struck
	Right   bool           `json:"right,omitempty"`
	Earned  *forgeMaterial `json:"earned,omitempty"`
	Radical string         `json:"radical,omitempty"` // once struck
	Note    string         `json:"note,omitempty"`
}

func toForge(r *forge.Round, note string) (string, error) {
	out := forgeView{State: "empty", Picked: []string{}, Tray: []string{}, Note: note}
	if len(r.Queue) > 0 {
		c := r.Card()
		out.State, out.N, out.Of, out.Pinyin, out.English = "forging", r.Cur+1, len(r.Queue), c.Pinyin, c.English
		out.Slots, out.Tray = len(r.Parts()), r.Tray
		if p := r.PickedParts(); p != nil {
			out.Picked = p
		}
		if r.Struck {
			out.State, out.Chinese, out.Parts, out.Right, out.Radical = "struck", c.Chinese, r.Parts(), r.Right, r.Radicals[c.Chinese]
			if m := journey.MaterialByID(r.Earned()); m != nil {
				out.Earned = &forgeMaterial{m.Name, m.English}
			}
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// newRound starts a round, asking Claude for missing parts, and says why
// any characters were left out. The caller holds c.mu, which is let go
// while Claude thinks, so leaving the forge and the rest of the game don't
// wait; a second start waits its turn, and a round answered after the
// forge was left doesn't open (its parts are kept for the next).
func (c *Core) newRound(server, token string) (string, error) {
	if c.forgeWaits != nil {
		return "", errForgeWaits
	}
	var keep func(model.Card) bool
	if c.forgeSample {
		if err := c.store.SaveComponents(forgeSample); err != nil {
			return "", err
		}
		keep = func(cd model.Card) bool { _, ok := forgeSample[cd.Chinese]; return ok }
	}
	r, err := forge.NewRound(c.store, rand.New(rand.NewSource(time.Now().UnixNano())), time.Now(), keep)
	if err != nil {
		return "", err
	}
	note := ""
	if len(r.Missing) > 0 {
		cl, err := viaServer(server, token)
		if err == nil {
			missing := append([]string(nil), r.Missing...)
			c.forgeWaits = &r
			c.mu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			var parts map[string][]string
			parts, err = cl.DecomposeCharacters(ctx, missing)
			cancel()
			c.mu.Lock()
			left := c.forgeWaits != &r
			if !left {
				c.forgeWaits = nil
			}
			if err == nil {
				err = r.AddParts(c.store, parts)
			}
			if left {
				if err != nil {
					return "", err
				}
				return "", errForgeLeft
			}
		}
		if err != nil {
			note = "New characters' parts come from Claude, so only the ones already known are here. " + plainly(err)
		}
	}
	r.Start()
	c.forge = &r
	return toForge(c.forge, note)
}

var (
	errForgeWaits = errors.New("wait for the round being made")
	errForgeLeft  = errors.New("the forge was left while Claude thought")
)

// StartForge starts a round of the forge and returns it as JSON.
func (c *Core) StartForge(server, token string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.forgeWaits != nil {
		return "", errForgeWaits
	}
	if c.forge != nil {
		if err := c.forge.End(c.store, time.Now()); err != nil {
			return "", err
		}
		c.forge = nil
	}
	return c.newRound(server, token)
}

func (c *Core) onForge(do func(*forge.Round)) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.forge == nil || len(c.forge.Queue) == 0 {
		return "", errors.New("nothing is on the forge")
	}
	do(c.forge)
	return toForge(c.forge, "")
}

// ForgePick picks the tray's part at i (from 0).
func (c *Core) ForgePick(i int) (string, error) {
	return c.onForge(func(r *forge.Round) { r.Pick(i) })
}

// ForgeUndo takes the last part picked back.
func (c *Core) ForgeUndo() (string, error) { return c.onForge(func(r *forge.Round) { r.Undo() }) }

// ForgeStrike forges the parts picked.
func (c *Core) ForgeStrike() (string, error) {
	return c.onForge(func(r *forge.Round) { r.Strike(c.store, time.Now()) })
}

// ForgeNext goes on to the next character; after the round's last it
// saves the round and starts another, as the Mac does.
func (c *Core) ForgeNext(server, token string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.forge == nil {
		return "", errors.New("nothing is on the forge")
	}
	if c.forge.Next() {
		return toForge(c.forge, "")
	}
	if err := c.forge.End(c.store, time.Now()); err != nil {
		return "", err
	}
	c.forge = nil
	return c.newRound(server, token)
}

// EndForge saves the round: its answers as a study session (fresh recall
// pays) and the materials earned.
func (c *Core) EndForge() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.forge
	c.forgeWaits = nil // a round being made doesn't open
	if r == nil {
		return nil
	}
	if err := r.End(c.store, time.Now()); err != nil {
		return err // kept, to end again or for the next StartForge
	}
	c.forge = nil
	return nil
}

// ForgeSample makes the forge work a few common characters whose parts it
// knows without Claude. Only UI tests use it (-forge-sample).
func (c *Core) ForgeSample(on bool) {
	c.mu.Lock()
	c.forgeSample = on
	c.mu.Unlock()
}
