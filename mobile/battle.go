package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"path/filepath"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
)

// Battles on the road, by the Mac's rules (internal/fight): a soldier met
// on wild ground (StartEncounter), or the open tribulation's soldiers and
// then its demon (StartStage). Each answer returns the battle with the
// next question, or how it ended; a boss falls in two phases, its words
// and then a grammar sentence laid in tiles as the finishing blow.

// fightRand seeds a battle's gauntlet and a boss's sentences; tests fix it.
var fightRand = func() *rand.Rand { return rand.New(rand.NewSource(rand.Int63())) }

var errNoBattle = errors.New("no battle is being fought")

type battleFighter struct {
	Name     string `json:"name"`
	English  string `json:"english,omitempty"`
	Rank     string `json:"rank,omitempty"`     // minion, elite, captain, demon or boss
	Portrait string `json:"portrait,omitempty"` // the image's name in the app's portraits
	HP       int    `json:"hp"`
	MaxHP    int    `json:"maxHP"`
}

type battleStage struct {
	Number  int    `json:"number"`
	Name    string `json:"name"`
	English string `json:"english"`
	Boss    bool   `json:"boss,omitempty"`
}

type battleMember struct {
	Name    string `json:"name"`
	English string `json:"english"`
	Ability string `json:"ability"`          // its name, e.g. 火眼金睛
	Effect  string `json:"effect"`           // reveal, first_strike, half_combo or shield
	Says    string `json:"says"`             // what it does
	Active  bool   `json:"active,omitempty"` // used with UseAbility; the others work by themselves
	Ready   bool   `json:"ready,omitempty"`  // can help now
	Uses    int    `json:"uses,omitempty"`   // reveals or shields left
	Ill     bool   `json:"ill,omitempty"`    // too ill on the trail to help
}

type battleQuestion struct {
	Number   int        `json:"number"` // grows with each question, even a word asked twice running
	Prompt   string     `json:"prompt"`
	Mode     string     `json:"mode"` // choose, pinyin, write or tiles
	Category string     `json:"category"`
	Choices  []string   `json:"choices,omitempty"`
	Tiles    []gateTile `json:"tiles,omitempty"` // tiles: in the order shown; lay them by position
	Built    string     `json:"built,omitempty"` // tiles: laid so far
	Seconds  int        `json:"seconds,omitempty"`
}

type battleTurn struct {
	Correct bool     `json:"correct"`
	Damage  int      `json:"damage,omitempty"`
	Answer  string   `json:"answer,omitempty"`
	Right   string   `json:"right,omitempty"`
	Event   string   `json:"event,omitempty"`
	Chinese string   `json:"chinese,omitempty"`
	Pinyin  string   `json:"pinyin,omitempty"`
	English string   `json:"english,omitempty"`
	Hints   []string `json:"hints,omitempty"`
}

type battleResult struct {
	Won      bool       `json:"won"`
	XP       int        `json:"xp"`
	Accuracy int        `json:"accuracy"`
	MaxCombo int        `json:"maxCombo"`
	Tongqian int        `json:"tongqian"` // earned
	Yuanbao  int        `json:"yuanbao"`
	Purse    purse      `json:"purse"`
	Bonded   []string   `json:"bonded,omitempty"`
	Loot     []stepName `json:"loot,omitempty"`
	Cleared  int        `json:"cleared,omitempty"` // the stage cleared
	Joined   []stepName `json:"joined,omitempty"`  // who joins the party for it
	Next     string     `json:"next,omitempty"`    // the stage's next foe: NextFoe
	Fell     bool       `json:"fell,omitempty"`    // carried back to the last town
	Error    string     `json:"error,omitempty"`   // what couldn't be saved
}

type purse struct {
	Tongqian int `json:"tongqian"`
	Yuanbao  int `json:"yuanbao"`
}

type battleState struct {
	Kind      string          `json:"kind"` // encounter, stage, baigu (her disguises), inner (the Inner Demon) or nightmare
	Stage     *battleStage    `json:"stage,omitempty"`
	Foe       battleFighter   `json:"foe"`
	Player    battleFighter   `json:"player"`
	Fight     int             `json:"fight"` // a stage's fight under way, from 1
	Foes      []string        `json:"foes"`  // a stage's foes in order
	Party     []battleMember  `json:"party"` // who has joined
	Abilities []string        `json:"abilities"`
	Question  *battleQuestion `json:"question,omitempty"`
	Combo     int             `json:"combo"`
	MaxCombo  int             `json:"maxCombo"`
	Phase     string          `json:"phase,omitempty"`  // a boss's: vocabulary or grammar
	Phases    []string        `json:"phases,omitempty"` // a boss's, in order
	Last      *battleTurn     `json:"last,omitempty"`
	Result    *battleResult   `json:"result,omitempty"` // the battle is over
	Baigu     *baiguView      `json:"baigu,omitempty"`  // the White Bone Demon's disguises, fought in place of questions
}

// StartEncounter starts the fight with the soldier met on wild ground,
// named as Step said, and returns the battle.
func (c *Core) StartEncounter(soldier string) (string, error) {
	var s *journey.Soldier
	for _, x := range journey.Soldiers() {
		if x.Name == soldier {
			s = &x
			break
		}
	}
	if s == nil {
		return "", errors.New("no soldier " + soldier)
	}
	return c.start(func(setting string) (*fight.Run, error) { return fight.Encounter(c.store, *s, setting, fightRand()) })
}

// StartStage starts the open tribulation's battle, its soldiers first,
// and returns it. The lair's grammar gate must be passed first.
func (c *Core) StartStage() (string, error) {
	c.mu.Lock()
	barred, err := c.lairBarred()
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	if barred {
		return "", errors.New("the grammar gate stands before the lair: pass it first")
	}
	c.mu.Lock()
	first := c.bossFirst
	c.mu.Unlock()
	return c.start(func(setting string) (*fight.Run, error) {
		r, err := fight.Stage(c.store, setting, fightRand())
		if err == nil && first {
			err = r.SkipToDemon()
		}
		return r, err
	})
}

// lairBarred reports whether the open stage is its region's lair with the
// grammar gate not yet passed. c.mu must be held: Step moves the walk.
func (c *Core) lairBarred() (bool, error) {
	w, err := c.loadedWalk()
	if err != nil {
		return false, err
	}
	s := w.Stage
	return s != nil && s.Number == w.Region.Region.To && !w.GatePassed(), nil
}

func (c *Core) start(open func(setting string) (*fight.Run, error)) (string, error) {
	set, err := c.store.Settings()
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	if c.battle != nil { // one left whose save failed
		err = c.battle.SaveAnswers()
	}
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	r, err := open(set.Difficulty)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.battle = r
	return c.battleJSON()
}

// BattleState is the battle being fought, as JSON: the foe and the
// pilgrim with their HP, a stage's foes, the party and its abilities, the
// question with how it is answered, the combo, a boss's phase, what came
// of the last answer, and how the battle ended once it has.
func (c *Core) BattleState() (string, error) {
	return c.onBattle(func(*fight.Run) error { return nil })
}

// BattleChoose answers a question picked from its choices (from 0).
func (c *Core) BattleChoose(i int) (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.Choose(i) })
}

// BattleAnswer answers a typed question: the pinyin, or the word written.
func (c *Core) BattleAnswer(text string) (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.Answer(text) })
}

// BattleLay lays the shown tile at position p next, in a boss's grammar phase.
func (c *Core) BattleLay(p int) (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.Lay(p) })
}

// BattleUndo takes back the last tile laid.
func (c *Core) BattleUndo() (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.Undo() })
}

// BattleWrite answers a written question with what the phone's
// handwriting recogniser read (JSON, likeliest first); the engine takes
// the first reading the question accepts, else the likeliest.
func (c *Core) BattleWrite(readingsJSON string) (string, error) {
	var readings []string
	if err := json.Unmarshal([]byte(readingsJSON), &readings); err != nil {
		return "", fmt.Errorf("reading what was written: %w", err)
	}
	return c.onBattle(func(r *fight.Run) error { return r.AnswerWritten(readings) })
}

// BattleTimeOut answers the question wrong: a burning foe's time ran out.
func (c *Core) BattleTimeOut() (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.TimeOut() })
}

// UseAbility uses a party ability that waits to be used (reveal).
func (c *Core) UseAbility(effect string) (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.UseAbility(effect) })
}

// NextFoe goes on to the stage's next fight once a soldier falls.
func (c *Core) NextFoe() (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.NextFoe() })
}

// LeaveBattle closes the battle: fled mid-fight, the wounds and answers
// so far are kept. One that can't be saved stays, to leave again. The
// road reloads afterwards.
func (c *Core) LeaveBattle() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.battle == nil {
		return nil
	}
	c.walk = nil
	if err := c.battle.Leave(); err != nil {
		return err
	}
	c.battle = nil
	return nil
}

// ForceEncounters makes every step onto wild ground meet a soldier, for
// the app's UI tests (-force-encounter).
func (c *Core) ForceEncounters(on bool) {
	c.mu.Lock()
	c.forced = on
	c.mu.Unlock()
}

// BossFirst opens every stage battle on its demon, past the soldiers, for
// the app's UI tests (-boss-first).
func (c *Core) BossFirst(on bool) {
	c.mu.Lock()
	c.bossFirst = on
	c.mu.Unlock()
}

func (c *Core) onBattle(do func(*fight.Run) error) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.battle == nil {
		return "", errNoBattle
	}
	if err := do(c.battle); err != nil {
		return "", err
	}
	if c.battle.Result != nil {
		c.walk = nil // a stage cleared or a fall changes the road
	}
	return c.battleJSON()
}

// battleJSON is the battle as JSON. The caller holds c.mu.
func (c *Core) battleJSON() (string, error) {
	data, err := json.Marshal(c.toBattle(c.battle))
	return string(data), err
}

func (c *Core) toBattle(r *fight.Run) battleState {
	b := r.Battle
	out := battleState{Kind: "encounter", Fight: 1, Foes: []string{b.Enemy.Chinese}, Abilities: append([]string{}, r.Abilities...), Combo: b.Combo, MaxCombo: b.MaxCombo,
		Foe:    battleFighter{b.Enemy.Chinese, b.Enemy.Name, b.Rank, portrait(b.Enemy.ImagePath), b.Enemy.HP, b.Enemy.MaxHP},
		Player: battleFighter{Name: b.Player.Name, HP: b.Player.HP, MaxHP: b.Player.MaxHP}, Party: c.toParty(r)}
	if s := r.For.Stage; s != nil {
		out.Kind, out.Stage, out.Fight = "stage", &battleStage{s.Number, s.Name, s.English, s.Boss != nil}, r.Foe+1
		out.Foes = nil
		for i := 0; i <= len(r.Gauntlet); i++ {
			out.Foes = append(out.Foes, r.Opponent(i))
		}
	}
	switch {
	case r.Baigu != nil:
		out.Kind, out.Baigu = "baigu", c.toBaigu(r.Baigu)
	case r.For.Inner:
		out.Kind = "inner"
	case r.For.Nightmare != "":
		out.Kind = "nightmare"
	}
	if r.Phase != "" {
		out.Phase, out.Phases = r.Phase, fight.Phases
	}
	if l := r.Last; l != nil {
		out.Last = &battleTurn{l.Correct, l.Damage, l.Answer, l.Right, l.Event, l.Chinese, l.Pinyin, l.English, l.Hints}
	}
	if res := r.Result; res != nil {
		out.Result = toResult(res)
		return out
	}
	if q := b.Question; q != nil {
		bq := &battleQuestion{Number: r.Asked, Prompt: q.Prompt, Mode: q.Mode(), Category: q.Category, Choices: q.Choices, Seconds: int(b.Effects.TimeLimit.Seconds())}
		if q.Mode() == rpg.ModeTiles && r.Gate != nil {
			bq.Choices = nil
			for p, word := range q.Pieces {
				bq.Tiles = append(bq.Tiles, gateTile{word, slices.Contains(r.Gate.Picked, p)})
			}
			bq.Built = strings.Join(r.Gate.Chosen(r.Gate.Picked), "")
		}
		out.Question = bq
	}
	return out
}

func toResult(res *fight.Result) *battleResult {
	p := res.Paid
	out := &battleResult{Won: res.Won, XP: res.XP, Accuracy: res.Accuracy, MaxCombo: res.MaxCombo, Tongqian: p.Earned.Tongqian, Yuanbao: p.Earned.Yuanbao,
		Purse: purse{p.Wallet.Tongqian, p.Wallet.Yuanbao}, Bonded: p.Bonded, Cleared: res.Cleared, Next: res.Next, Fell: res.Fell}
	for _, id := range p.Loot {
		if m := journey.MaterialByID(id); m != nil {
			out.Loot = append(out.Loot, stepName{ID: id, Name: m.Name, English: m.English})
		}
	}
	for _, j := range res.Joined {
		out.Joined = append(out.Joined, stepName{Name: j.Name, English: j.English})
	}
	if res.Err != nil {
		out.Error = res.Err.Error()
	}
	return out
}

// toParty is who has joined, with what each ability can do now.
func (c *Core) toParty(r *fight.Run) []battleMember {
	b := r.Battle
	able, _, err := fight.AbleParty(c.store, r.For.Cleared)
	if err != nil {
		able = nil // the trail unread: no one counts as ill
	}
	out := []battleMember{}
	for i, m := range journey.Party(r.For.Cleared) {
		if !m.Unlocked || m.Effect == "" {
			continue
		}
		bm := battleMember{Name: m.Name, English: m.English, Ability: m.Ability, Effect: m.Effect, Says: m.AbilityDesc, Ill: i < len(able) && !able[i].Unlocked}
		e := b.Effects
		switch m.Effect {
		case "reveal":
			q := b.Question
			bm.Active, bm.Uses = true, e.Reveals
			bm.Ready = e.Reveals > 0 && q != nil && q.Mode() == rpg.ModeChoose && len(q.Choices) >= 3
		case "shield":
			bm.Uses, bm.Ready = e.Shields, e.Shields > 0
		case "first_strike":
			bm.Ready = e.FirstStrike && b.CorrectHits == 0
		case "half_combo":
			bm.Ready = e.HalfCombo
		}
		bm.Ready = bm.Ready && !bm.Ill && r.Result == nil
		out = append(out, bm)
	}
	return out
}

// portrait is an enemy's picture's name among the app's portraits: its
// image file's name, e.g. portrait-白骨精.
func portrait(path string) string {
	if path == "" {
		return ""
	}
	return "portrait-" + strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
