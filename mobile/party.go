package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The party and its bonds on the phone, by the Mac's rules (internal/bonds):
// Party lists the disciples and how far each bond has come, BondScene
// opens a scene a rank has reached, and StartTalk, TalkSay and EndTalk hold
// a conversation in Chinese that raises the bond. Talking goes to Claude
// through the game's server, signed in with the device's session; the
// learner is told plainly when it can't be reached.

// errNotSignedIn: Claude on the phone comes only through the game's server.
var errNotSignedIn = errors.New("sign in (Settings) first and turn on Claude there: Claude comes through the game's server")

// viaServer is Claude through the game's server at server, signed in with
// token. No API key is ever on the phone.
func viaServer(server, token string) (*claude.Client, error) {
	if strings.TrimSpace(server) == "" || token == "" {
		return nil, errNotSignedIn
	}
	return claude.NewServer(server, token, nil), nil
}

// plainly says why Claude didn't answer, in words for the learner.
func plainly(err error) string {
	switch {
	case errors.Is(err, errNotSignedIn):
		return "Sign in (Settings) first: Claude comes through the game's server."
	case errors.Is(err, claude.ErrServerCap):
		return "Today's Claude calls on the game's server are used up. They come back at midnight UTC."
	case errors.Is(err, claude.ErrSignedOut):
		return "The game's server didn't accept this iPhone's sign-in. Sign out and in again in Settings."
	case errors.Is(err, claude.ErrInvitedOnly):
		return "Claude features are for invited accounts. This one isn't on the list yet, so nothing was spent."
	case errors.Is(err, claude.ErrOffline):
		return "You're offline, or the game's server can't be reached. Nothing was spent; try again once you're connected."
	case errors.Is(err, context.DeadlineExceeded):
		return "The game's server didn't answer in time, so Claude couldn't be reached. Try again."
	}
	return "Couldn't reach Claude through the game's server: " + err.Error()
}

type bondScene struct {
	Title   string `json:"title"`
	English string `json:"english"`
	Open    bool   `json:"open"`
	OpensAt string `json:"opensAt,omitempty"` // the rank that opens it, while closed
}

type partyMember struct {
	Name        string      `json:"name"`
	English     string      `json:"english"`
	Joined      bool        `json:"joined"`
	Stage       int         `json:"stage"` // the tribulation they join at
	Ability     string      `json:"ability"`
	AbilityDesc string      `json:"abilityDesc"`
	Rank        string      `json:"rank"`
	RankEnglish string      `json:"rankEnglish"`
	Points      int         `json:"points"`
	Next        string      `json:"next,omitempty"`     // the next rank
	ToNext      int         `json:"toNext,omitempty"`   // points still to it
	Upgrade     string      `json:"upgrade"`            // the assist's upgrade
	UpgradeAt   string      `json:"upgradeAt"`          // the rank that brings it
	Upgraded    bool        `json:"upgraded,omitempty"` // reached
	Scenes      []bondScene `json:"scenes"`
	Talks       bool        `json:"talks"`             // can be talked with
	Duels       bool        `json:"duels"`             // can be duelled
	Refusal     string      `json:"refusal,omitempty"` // why not, when not
}

func toMember(m bonds.Member) partyMember {
	r := m.Rank()
	rank := journey.BondRanks[r]
	out := partyMember{Name: m.Name, English: m.English, Joined: m.Unlocked, Stage: m.Stage, Ability: m.Ability, AbilityDesc: m.AbilityDesc,
		Rank: rank.Name, RankEnglish: rank.English, Points: m.Points, Upgrade: m.Bond.UpgradeDesc,
		UpgradeAt: journey.BondRanks[journey.BondUpgradeRank].Name, Upgraded: m.Upgraded(), Scenes: []bondScene{},
		Talks: bonds.TalkRefusal(m) == "", Duels: bonds.DuelRefusal(m) == ""}
	if r+1 < len(journey.BondRanks) {
		next := journey.BondRanks[r+1]
		out.Next, out.ToNext = next.Name, next.Points-m.Points
	}
	if !out.Duels {
		out.Refusal = bonds.DuelRefusal(m)
	}
	for i, sc := range m.Bond.Scenes {
		open, _ := bonds.SceneOpen(m, i)
		s := bondScene{Open: open}
		if open {
			s.Title, s.English = sc.Title, sc.EnglishTitle
		} else if i+1 < len(journey.BondRanks) {
			s.OpensAt = journey.BondRanks[i+1].Name
		}
		out.Scenes = append(out.Scenes, s)
	}
	return out
}

// Party is the four disciples and their bonds, as JSON: who has joined,
// each bond's rank and points, the upgraded assist, and the scenes, with
// those still closed untitled and the rank that opens them.
func (c *Core) Party() (string, error) {
	members, err := bonds.Members(c.store)
	if err != nil {
		return "", err
	}
	out := struct {
		Members []partyMember `json:"members"`
		TalkCap int           `json:"talkCap"`
	}{Members: []partyMember{}, TalkCap: wiki.TalkCap}
	for _, m := range members {
		out.Members = append(out.Members, toMember(m))
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func (c *Core) member(name string) (bonds.Member, error) {
	members, err := bonds.Members(c.store)
	if err != nil {
		return bonds.Member{}, err
	}
	m := bonds.Find(members, name)
	if m == nil {
		return bonds.Member{}, fmt.Errorf("no disciple %q in the party", name)
	}
	return *m, nil
}

// BondScene opens a member's scene n (from 0) as JSON: its title, its
// lines split into words and glossed (with the journey's own glossary
// first), and its English. A scene the bond hasn't reached is refused.
func (c *Core) BondScene(name string, n int) (string, error) {
	m, err := c.member(name)
	if err != nil {
		return "", err
	}
	if ok, why := bonds.SceneOpen(m, n); !ok {
		if why == "" {
			why = fmt.Sprintf("%s has no scene %d", name, n+1)
		}
		return "", errors.New(why)
	}
	sc := m.Bond.Scenes[n]
	g, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	lines := []readingLine{}
	for _, l := range strings.Split(strings.TrimSpace(sc.Text), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, readingLine{Tokens: g(l, "")})
		}
	}
	data, err := json.Marshal(map[string]any{"title": sc.Title, "englishTitle": sc.EnglishTitle, "lines": lines, "english": strings.TrimSpace(sc.English)})
	return string(data), err
}

type talkWord struct {
	Chinese string `json:"chinese"`
	Pinyin  string `json:"pinyin"`
	English string `json:"english"`
}

type talkLine struct {
	You    bool    `json:"you,omitempty"` // the learner said it, else the companion
	Text   string  `json:"text"`
	Tokens []token `json:"tokens"` // the line in words, glossed from the decks
}

type talkView struct {
	With    string     `json:"with"`
	English string     `json:"english"`
	Words   []talkWord `json:"words"`
	Lines   []talkLine `json:"lines"`
	Note    string     `json:"note,omitempty"`
	Gained  int        `json:"gained"`
	Cap     int        `json:"cap"`
}

// toTalk is a talk as the phone shows it, each line glossed by the study
// words first and then the decks.
func (c *Core) toTalk(t *bonds.Talk, note string) (string, error) {
	out := talkView{With: t.With.Name, English: t.With.English, Words: []talkWord{}, Lines: []talkLine{}, Note: note, Gained: t.Gained, Cap: wiki.TalkCap}
	for _, w := range t.Words {
		out.Words = append(out.Words, talkWord{w.Chinese, w.Pinyin, w.English})
	}
	g, gerr := c.glosser(t.Words, pinyin.NewDict())
	for _, h := range t.Shown() {
		l := talkLine{You: h.Role == "user", Text: h.Content, Tokens: []token{{Text: h.Content}}}
		if gerr == nil {
			l.Tokens = g(h.Content, "")
		}
		out.Lines = append(out.Lines, l)
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// talkTo sends msg in talk t through Claude and keeps the reply. The caller
// holds c.mu, which is let go while Claude thinks, so leaving the talk and
// the rest of the game don't wait: t may no longer be the open talk after.
func (c *Core) talkTo(cl *claude.Client, t *bonds.Talk, msg string) (string, error) {
	history := t.Say(msg)
	c.talkWaits = t
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	reply, err := cl.ChatAs(ctx, t.System, history, msg)
	c.mu.Lock()
	if c.talkWaits == t {
		c.talkWaits = nil
	}
	if err != nil {
		t.Failed()
		return plainly(err), nil
	}
	return t.Heard(c.store, reply, time.Now())
}

// StartTalk opens a conversation with a member who has joined, around
// three words being studied, and returns it as JSON once the companion
// has spoken first. When Claude can't be reached the error says why,
// plainly.
func (c *Core) StartTalk(server, token, name string) (string, error) {
	m, err := c.member(name)
	if err != nil {
		return "", err
	}
	if why := bonds.TalkRefusal(m); why != "" {
		return "", errors.New(why)
	}
	cl, err := viaServer(server, token)
	if err != nil {
		return "", errors.New(plainly(err))
	}
	cards, err := c.store.StudyCards(time.Now()) // the words on their saved schedules, and today's new ones
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := bonds.CompanionTalk(m, bonds.StudyWords(cards, rand.New(rand.NewSource(time.Now().UnixNano()))))
	c.talk = t
	if note, err := c.talkTo(cl, t, journey.TalkOpener); err != nil || len(t.History) < 2 {
		if c.talk == t {
			c.talk = nil
		}
		if err == nil {
			err = errors.New(note)
		}
		return "", err
	}
	return c.toTalk(t, "")
}

// TalkSay sends the learner's message and returns the talk as JSON, with
// a note on the bond (or, when Claude couldn't be reached, why: the
// message can then be sent again).
func (c *Core) TalkSay(server, token, text string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.talk
	if t == nil {
		return "", errors.New("no conversation is open")
	}
	if c.talkWaits == t {
		return "", errors.New(t.With.Name + " is still answering")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return c.toTalk(t, "Say something in Chinese.")
	}
	cl, err := viaServer(server, token)
	if err != nil {
		return c.toTalk(t, plainly(err))
	}
	note, err := c.talkTo(cl, t, text)
	if err != nil {
		return "", err
	}
	return c.toTalk(t, note)
}

// EndTalk closes the conversation.
func (c *Core) EndTalk() {
	c.mu.Lock()
	c.talk = nil
	c.mu.Unlock()
}
