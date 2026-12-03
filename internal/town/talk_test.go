package town

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// replies is a Talker that answers with each of replies in turn.
func replies(rs ...string) Talker {
	return func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		if len(rs) == 0 {
			return "", errors.New("offline")
		}
		r := rs[0]
		rs = rs[1:]
		return r, nil
	}
}

func TestParseHaggle(t *testing.T) {
	zh, en, price := ParseHaggle("好吧，二十五个铜钱。\nEN: Fine, 25 copper.\nPRICE: 25", 39, 18)
	if zh != "好吧，二十五个铜钱。" || en != "Fine, 25 copper." || price != 25 {
		t.Errorf("%q %q %d", zh, en, price)
	}
	if _, _, price := ParseHaggle("五个！\nPRICE: 5", 39, 18); price != 18 {
		t.Errorf("below the floor: %d", price)
	}
	if _, _, price := ParseHaggle("嗯……", 30, 18); price != 30 {
		t.Errorf("no PRICE line keeps the price: %d", price)
	}
}

func TestHagglingDownAndBuying(t *testing.T) {
	s, tw := store(t, 100), changan(t)
	h := NewHaggle(tw)
	base := tw.Price(journey.FoodPrice) * HaggleBundle / journey.FoodBundle
	if h.Price != base*HaggleAsk/100 || h.Floor != base*HaggleFloor/100 || len(h.Lines) != 1 {
		t.Fatalf("asking %+v", h)
	}
	if err := h.Talk(context.Background(), replies("那就二十五个吧。\nEN: Then 25.\nPRICE: 25"), "我们是出家人。"); err != nil {
		t.Fatal(err)
	}
	if h.Price != 25 || h.Rounds != 1 || len(h.Lines) != 3 || h.Lines[2].En != "Then 25." {
		t.Fatalf("after a round %+v", h)
	}
	for range HaggleRounds - 1 {
		if err := h.Talk(context.Background(), replies("不行。\nPRICE: 25"), "便宜一点儿吧。"); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.Talk(context.Background(), replies("不行。"), "再便宜一点儿！"); !errors.Is(err, ErrLastPrice) {
		t.Errorf("a round past the last: %v", err)
	}
	if _, err := h.Buy(s, day); err != nil || !h.Bought || purse(t, s) != 75 {
		t.Errorf("bought %v, purse %d %v", h.Bought, purse(t, s), err)
	}
}

// A reply of labels alone has no Chinese: it costs nothing, pays nothing
// and leaves no empty message in the talk, which the API would refuse.
func TestATownspersonWhoSaysNothing(t *testing.T) {
	ctx := context.Background()
	h := NewHaggle(changan(t))
	price, lines, history := h.Price, len(h.Lines), len(h.History)
	if err := h.Talk(ctx, replies(fmt.Sprintf("EN: Fine.\nPRICE: %d", price-1)), "太贵了"); !errors.Is(err, claude.ErrNoReply) {
		t.Errorf("haggle: %v", err)
	}
	if h.Rounds != 0 || h.Price != price || len(h.Lines) != lines || len(h.History) != history {
		t.Errorf("haggle: %d rounds, price %d, %d lines, %d in history", h.Rounds, h.Price, len(h.Lines), len(h.History))
	}

	e := &Errand{Errand: innErrand(t), Done: map[string]bool{}}
	if err := e.Talk(ctx, nil, replies("EN: Fine.\nDONE: room"), "我要一间房", time.Now()); !errors.Is(err, claude.ErrNoReply) {
		t.Errorf("errand: %v", err)
	}
	if e.Turns != 0 || len(e.Done) != 0 || len(e.Lines) != 0 || len(e.History) != 0 {
		t.Errorf("errand: %+v", e)
	}

	r := &Rumour{Talks: make([][]Exchange, 3), Mystery: journey.Mystery{Villagers: make([]journey.Villager, 3)}}
	if err := r.Talk(ctx, replies("EN: At home."), 0, "你昨天在哪儿？"); !errors.Is(err, claude.ErrNoReply) {
		t.Errorf("rumour: %v", err)
	}
	if r.Asked != 0 || len(r.Talks[0]) != 0 {
		t.Errorf("rumour: asked %d, %+v", r.Asked, r.Talks[0])
	}
}

func innErrand(t *testing.T) journey.Errand {
	t.Helper()
	for _, e := range journey.Errands() {
		if e.ID == "inn-room" {
			return e
		}
	}
	t.Fatal("no inn-room errand")
	return journey.Errand{}
}

func TestParseHaggleReadsADressedPrice(t *testing.T) {
	for _, line := range []string{"PRICE: 25 铜钱", "**PRICE:** 25", "PRICE：25", "Price: 25", "**PRICE: 25**"} {
		if zh, _, price := ParseHaggle("好。\n"+line, 39, 18); zh != "好。" || price != 25 {
			t.Errorf("%q: %q %d", line, zh, price)
		}
	}
	if _, _, price := ParseHaggle("好。\nPRICE: none", 39, 18); price != 39 {
		t.Errorf("no price: %d", price)
	}
}

func TestParseErrandReadsADressedList(t *testing.T) {
	e := journey.Errand{Points: []journey.ErrandPoint{{ID: "room"}, {ID: "five"}}}
	for _, line := range []string{"DONE: room, five.", "DONE: room、five", "DONE: [room, five]", "**DONE:** room, five"} {
		if zh, _, done := ParseErrand("好。\n"+line, e); zh != "好。" || strings.Join(done, " ") != "room five" {
			t.Errorf("%q: %q %v", line, zh, done)
		}
	}
}

func TestParseErrand(t *testing.T) {
	e := innErrand(t)
	zh, en, done := ParseErrand("好的，一间房。\n几位？\nEN: Fine, one room. How many of you?\nDONE: room, Five ,hat", e)
	if zh != "好的，一间房。 几位？" || en != "Fine, one room. How many of you?" || strings.Join(done, " ") != "room five" {
		t.Errorf("%q %q %v", zh, en, done)
	}
	if _, _, done := ParseErrand("客官请说。\nEN: Go on.\nDONE: none", e); len(done) != 0 {
		t.Errorf("none done: %v", done)
	}
	if _, _, done := ParseErrand("好。\nDONE: room，water，room", e); strings.Join(done, " ") != "room water" {
		t.Errorf("Chinese commas and repeats: %v", done)
	}
}

func TestAnErrandIsDoneByTalking(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	e, note, err := StartErrand(s, tw, day)
	if err != nil || note != "" || e == nil {
		t.Fatalf("start %q %v", note, err)
	}
	if _, note, _ := StartErrand(s, tw, day); !strings.Contains(note, "tomorrow") { //nolint:errcheck // test
		t.Errorf("a second errand today: %q", note)
	}
	if err := e.Talk(context.Background(), s, replies(), "你好", day); err == nil || e.Turns != 0 || len(e.Lines) != 1 {
		t.Errorf("a failed call costs a turn: %v, turns %d", err, e.Turns)
	}
	var all []string
	for _, p := range e.Errand.Points {
		all = append(all, p.ID)
	}
	if err := e.Talk(context.Background(), s, replies("好的！\nEN: Fine!\nDONE: "+strings.Join(all, ", ")), "我们要……", day); err != nil {
		t.Fatal(err)
	}
	if !e.Finished || purse(t, s) != e.Errand.Reward || e.LastWords() != "好的！" {
		t.Errorf("finished %v, purse %d, last %q", e.Finished, purse(t, s), e.LastWords())
	}
	if err := e.Talk(context.Background(), s, replies("慢走！\nDONE: "+all[0]), "谢谢", day); err == nil || purse(t, s) != e.Errand.Reward {
		t.Errorf("talked past the end, purse %d", purse(t, s))
	}
}

func TestUnmaskingTheDemon(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	r, note, err := OpenRumour(s, tw, day, rand.New(rand.NewSource(1)))
	if err != nil || note != "" || len(r.Talks) != len(r.Mystery.Villagers) || r.Accused != -1 {
		t.Fatalf("rumour %q %v", note, err)
	}
	if err := r.Talk(context.Background(), replies(), 0, "你昨天在哪儿？"); err == nil || r.Asked != 0 || len(r.Talks[0]) != 0 {
		t.Errorf("a failed call costs a question: asked %d", r.Asked)
	}
	if err := r.Talk(context.Background(), replies("我在家。\nEN: At home."), 0, "你昨天在哪儿？"); err != nil {
		t.Fatal(err)
	}
	if x := r.Talks[0][0]; x.Answer != "我在家。" || x.English != "At home." || r.LastWords(0) != "我在家。" {
		t.Errorf("exchange %+v", x)
	}
	if err := r.Accuse(s, r.Demon, day); err != nil {
		t.Fatal(err)
	}
	if purse(t, s) != journey.MysteryBounty || (r.Foe == nil && !r.Materials) {
		t.Errorf("unmasked: purse %d, foe %v, core %v", purse(t, s), r.Foe, r.Materials)
	}
	deeds, err := s.Deeds()
	if err != nil || len(deeds) != 1 || deeds[0].Kind != wiki.DeedUnmask {
		t.Errorf("deeds %+v %v", deeds, err)
	}
	if _, note, _ := OpenRumour(s, tw, day, rand.New(rand.NewSource(1))); !strings.Contains(note, "settled") { //nolint:errcheck // test
		t.Errorf("a second rumour today: %q", note)
	}
}
