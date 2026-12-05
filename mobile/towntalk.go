package mobile

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
)

// The towns' talks with Claude, through the game's server as every Claude
// call on the phone is (see claude.go): haggling with the merchant, the
// day's errand, and Fiery Eyes. Each start checks the sign-in first, so a
// signed-out learner spends nothing; a call that fails is taken back and
// costs no round, turn or question.

// talkTimeout bounds one reply from a townsperson.
const talkTimeout = time.Minute

var (
	errMerchantAnswering = errors.New("the merchant is still answering")
	errVillagerAnswering = errors.New("a villager is still answering")
)

// awaiting is talk with c.mu let go for the call, so the game goes on while
// Claude thinks, and with talk marked as awaiting its answer meanwhile, so
// a second line, a purchase or an accusation waits for it. The talk's own
// before and after (the round spent, the answer heard, a reward paid) run
// under c.mu, which the caller holds.
func (c *Core) awaiting(v *visit, talk any, call town.Talker) town.Talker {
	return func(ctx context.Context, system string, history []claude.ChatMessage, said string) (string, error) {
		v.waits = talk
		c.mu.Unlock()
		defer func() {
			c.mu.Lock()
			if v.waits == talk {
				v.waits = nil
			}
		}()
		return call(ctx, system, history, said)
	}
}

type lineView struct {
	Them    bool   `json:"them"`
	Chinese string `json:"chinese"`
	English string `json:"english,omitempty"`
}

func toLines(ls []town.Line) []lineView {
	out := []lineView{}
	for _, l := range ls {
		out = append(out, lineView{l.Them, l.Zh, l.En})
	}
	return out
}

type haggleView struct {
	Price      int        `json:"price"`
	Bundle     int        `json:"bundle"`
	RoundsLeft int        `json:"roundsLeft"`
	Lines      []lineView `json:"lines"`
	Bought     bool       `json:"bought"`
	Note       string     `json:"note,omitempty"`
}

func toHaggle(h *town.Haggle, note string) haggleView {
	return haggleView{h.Price, town.HaggleBundle, town.HaggleRounds - h.Rounds, toLines(h.Lines), h.Bought, note}
}

// StartHaggle meets the town's merchant, who asks too much for a sack of
// 斋饭, as JSON: the price, rounds left, and the talk so far.
func (c *Core) StartHaggle(server, token, id string) (string, error) {
	if _, err := claudeVia(server, token); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	v.haggle = town.NewHaggle(t)
	return marshal(toHaggle(v.haggle, ""))
}

// HaggleSay argues with the merchant in Chinese, played by Claude, and
// returns the haggle as JSON with the merchant's answer and new price.
func (c *Core) HaggleSay(server, token, id, said string) (string, error) {
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	h := v.haggle
	if h == nil || h.Bought {
		return "", errors.New("no haggle is under way")
	}
	if v.waits == h {
		return "", errMerchantAnswering
	}
	ctx, cancel := context.WithTimeout(context.Background(), talkTimeout)
	defer cancel()
	if err := h.Talk(ctx, c.awaiting(v, h, cl.ChatAs), strings.TrimSpace(said)); errors.Is(err, town.ErrLastPrice) {
		return marshal(toHaggle(h, "The merchant folds his arms: that is his last price."))
	} else if err != nil {
		return "", err
	}
	return marshal(toHaggle(h, ""))
}

// HaggleBuy buys the sack at the price on offer, as JSON: the haggle and
// a note on what was bought, or that the purse is short. A sack bought
// whose gazette entry can't be saved is still bought; the note says so.
func (c *Core) HaggleBuy(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	h := v.haggle
	if h == nil || h.Bought {
		return "", errors.New("no haggle is under way")
	}
	if v.waits == h {
		return "", errMerchantAnswering
	}
	note, err := h.Buy(c.store, time.Now())
	switch {
	case err != nil && !h.Bought:
		return "", err
	case err != nil: // paid for and in the pack; only the gazette's entry is lost
		note += " The gazette couldn't record it: " + err.Error()
	}
	return marshal(toHaggle(h, note))
}

type pointView struct {
	ID      string `json:"id"`
	Chinese string `json:"chinese"`
	English string `json:"english"`
	Done    bool   `json:"done"`
}

type errandView struct {
	Name        string      `json:"name"`
	Role        string      `json:"role"`
	RoleEnglish string      `json:"roleEnglish"`
	Goal        string      `json:"goal"`
	GoalEnglish string      `json:"goalEnglish"`
	Points      []pointView `json:"points"`
	TurnsLeft   int         `json:"turnsLeft"`
	Lines       []lineView  `json:"lines"`
	Finished    bool        `json:"finished"`
	Over        bool        `json:"over"` // finished, or out of turns
	Reward      int         `json:"reward"`
	Note        string      `json:"note,omitempty"`
	Unsaved     string      `json:"unsaved,omitempty"` // what of a finished errand couldn't be saved
}

func toErrand(e *town.Errand) errandView {
	er := e.Errand
	out := errandView{Name: er.Name, Role: er.Role, RoleEnglish: er.RoleEnglish, Goal: er.Goal, GoalEnglish: er.GoalEnglish,
		Points: []pointView{}, TurnsLeft: journey.ErrandTurns - e.Turns, Lines: toLines(e.Lines),
		Finished: e.Finished, Over: e.Finished || e.OutOfTurns(), Reward: er.Reward}
	for _, p := range er.Points {
		out.Points = append(out.Points, pointView{p.ID, p.Chinese, p.English, e.Done[p.ID]})
	}
	return out
}

// StartErrand starts the town's errand for today, as JSON: the person, the
// goal and its points, and their first words; or a note when today's was
// taken. Starting spends the day's errand.
func (c *Core) StartErrand(server, token, id string) (string, error) {
	if _, err := claudeVia(server, token); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.errand != nil && !v.errand.Finished && !v.errand.OutOfTurns() {
		return marshal(toErrand(v.errand)) // under way: carry on
	}
	e, note, err := town.StartErrand(c.store, t, time.Now())
	if err != nil {
		return "", err
	}
	if note != "" {
		return marshal(map[string]string{"note": note})
	}
	v.errand = e
	return marshal(toErrand(e))
}

// ErrandSay says something to the errand's person, played by Claude, and
// returns the errand as JSON with their reply and the points got across;
// the last point pays the reward. An errand finished whose spirits can't be
// saved is still shown, with the error in its unsaved note.
func (c *Core) ErrandSay(server, token, id, said string) (string, error) {
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	e := v.errand
	if e == nil {
		return "", errors.New("no errand is under way")
	}
	if v.waits == e {
		return "", errors.New(e.Errand.Name + " is still answering")
	}
	ctx, cancel := context.WithTimeout(context.Background(), talkTimeout)
	defer cancel()
	err = e.Talk(ctx, c.store, c.awaiting(v, e, cl.ChatAs), strings.TrimSpace(said), time.Now())
	if err != nil && !e.Finished { // nothing paid: say it again
		return "", err
	}
	out := toErrand(e)
	if err != nil { // finished and the reward paid; the party's spirits weren't saved
		out.Unsaved = "Part of this couldn't be saved: " + err.Error()
	}
	return marshal(out)
}

type exchangeView struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	English  string `json:"english,omitempty"`
}

type villagerView struct {
	Name    string         `json:"name"`
	Role    string         `json:"role"`
	English string         `json:"english"`
	Talks   []exchangeView `json:"talks"`
}

type verdictView struct {
	Right       bool   `json:"right"`
	Accused     string `json:"accused"`
	Demon       string `json:"demon"`
	Lie         string `json:"lie"`
	Flaw        string `json:"flaw"`
	FlawEnglish string `json:"flawEnglish"`
	Foe         string `json:"foe,omitempty"` // the soldier the demon shows itself as
	FoeEnglish  string `json:"foeEnglish,omitempty"`
	Core        bool   `json:"core"` // it fled dropping a demon core
	Bounty      int    `json:"bounty"`
	Unsaved     string `json:"unsaved,omitempty"` // unused since a verdict saves whole; kept for the app's decoder
}

type rumourView struct {
	Note             string         `json:"note,omitempty"`
	Title            string         `json:"title,omitempty"`
	English          string         `json:"english,omitempty"`
	Situation        string         `json:"situation,omitempty"`
	SituationEnglish string         `json:"situationEnglish,omitempty"`
	Facts            []string       `json:"facts,omitempty"`
	FactsEnglish     []string       `json:"factsEnglish,omitempty"`
	Villagers        []villagerView `json:"villagers,omitempty"`
	QuestionsLeft    int            `json:"questionsLeft"`
	Verdict          *verdictView   `json:"verdict,omitempty"`
}

func toRumour(r *town.Rumour) rumourView {
	m := r.Mystery
	out := rumourView{Title: m.Title, English: m.English, Situation: m.Situation, SituationEnglish: m.SituationEnglish,
		Facts: m.Facts, FactsEnglish: m.FactsEnglish, QuestionsLeft: journey.MysteryQuestions - r.Asked}
	for i, v := range m.Villagers {
		vv := villagerView{v.Name, v.Role, v.English, []exchangeView{}}
		for _, x := range r.Talks[i] {
			vv.Talks = append(vv.Talks, exchangeView{x.Question, x.Answer, x.English})
		}
		out.Villagers = append(out.Villagers, vv)
	}
	if r.Accused >= 0 {
		d := m.Villagers[r.Demon]
		out.Verdict = &verdictView{Right: r.Accused == r.Demon, Accused: m.Villagers[r.Accused].Name, Demon: d.Name,
			Lie: d.Lie, Flaw: d.Flaw, FlawEnglish: d.FlawEnglish, Core: r.Materials}
		if r.Foe != nil {
			out.Verdict.Foe, out.Verdict.FoeEnglish = r.Foe.Name, r.Foe.English
		}
		if out.Verdict.Right {
			out.Verdict.Bounty = journey.MysteryBounty
		}
	}
	return out
}

// OpenRumour follows the town's strange rumour, as JSON: the mystery under
// way here, or a new one, or a note when today's is settled.
func (c *Core) OpenRumour(server, token, id string) (string, error) {
	if _, err := claudeVia(server, token); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.rumour != nil && v.rumour.Accused < 0 {
		return marshal(toRumour(v.rumour))
	}
	r, note, err := town.OpenRumour(c.store, t, time.Now(), rng())
	if err != nil {
		return "", err
	}
	if note != "" {
		return marshal(rumourView{Note: note})
	}
	if c.demon != nil && *c.demon >= 0 && *c.demon < len(r.Mystery.Villagers) {
		r.Demon = *c.demon
	}
	v.rumour = r
	return marshal(toRumour(r))
}

// SetRumourDemon makes villager n (from 0) the demon of every mystery
// opened from now on, so the app's UI tests know whom to accuse
// (-rumour-demon, Debug builds only). A villager a mystery doesn't have
// leaves its demon chosen at random.
func (c *Core) SetRumourDemon(n int) {
	c.mu.Lock()
	c.demon = &n
	c.mu.Unlock()
}

// AskVillager puts a question in Chinese to villager who (from 0), played
// by Claude, and returns the mystery as JSON with their answer.
func (c *Core) AskVillager(server, token, id string, who int, question string) (string, error) {
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	r := v.rumour
	if r == nil || r.Accused >= 0 {
		return "", errors.New("no rumour is being followed")
	}
	if v.waits == r {
		return "", errVillagerAnswering
	}
	ctx, cancel := context.WithTimeout(context.Background(), talkTimeout)
	defer cancel()
	if err := r.Talk(ctx, c.awaiting(v, r, cl.ChatAs), who, strings.TrimSpace(question)); err != nil {
		return "", err
	}
	return marshal(toRumour(r))
}

// Accuse names villager who (from 0) the demon and settles the rumour for
// today, as JSON: the mystery with its verdict. A demon unmasked as a
// soldier (the verdict's foe) is fought with FightUnmasked. The verdict
// is saved with all it brings, or not at all, to accuse again.
func (c *Core) Accuse(id string, who int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	r := v.rumour
	if r == nil || r.Accused >= 0 {
		return "", errors.New("no rumour is being followed")
	}
	if v.waits == r {
		return "", errVillagerAnswering
	}
	if err := r.Accuse(c.store, who, time.Now()); err != nil { // nothing settled: accuse again
		return "", fmt.Errorf("accuse: %w", err)
	}
	return marshal(toRumour(r))
}

// FightUnmasked starts the fight with the demon the town's rumour unmasked
// as one of the region's soldiers, as the Mac does on leaving the mystery,
// and returns the battle. The demon is fought once: after this the verdict
// has no foe, unless the battle couldn't start, which gives it back.
func (c *Core) FightUnmasked(id string) (string, error) {
	c.mu.Lock()
	_, v, err := c.openTown(id)
	var r *town.Rumour
	var foe *journey.Soldier
	if err == nil && v.rumour != nil {
		r = v.rumour
		foe, r.Foe = r.Foe, nil // taken now, so an overlapping call can't fight it too
	}
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	if foe == nil {
		return "", errors.New("no unmasked demon to fight")
	}
	s := *foe
	state, err := c.start(func(setting string) (*fight.Run, error) { return fight.Encounter(c.store, s, setting, fightRand()) })
	if err != nil {
		c.mu.Lock()
		r.Foe = foe
		c.mu.Unlock()
	}
	return state, err
}
