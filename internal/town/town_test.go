package town

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

var day = time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC)

// store is a new pilgrim's progress with copper in the purse and stages
// 1..11 cleared, so the party has joined.
func store(t *testing.T, copper int) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString("cleared:\n")
	for i := 1; i <= 11; i++ {
		b.WriteString("    " + fmt.Sprint(i) + ": \"2026-11-01\"\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "journey.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	s := wiki.NewStore(dir)
	t.Cleanup(func() { s.Close() }) //nolint:errcheck // test
	if copper > 0 {
		if err := s.Earn(wiki.Wallet{Tongqian: copper}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func changan(t *testing.T) journey.Town {
	t.Helper()
	tw, ok := ByID("changan")
	if !ok {
		t.Fatal("no changan")
	}
	return tw
}

func purse(t *testing.T, s *wiki.Store) int {
	t.Helper()
	w, err := s.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return w.Tongqian
}

func TestTheInnTheStoreAndTheTemple(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	if note, err := Rest(s, tw); err != nil || !strings.Contains(note, "A room here is") {
		t.Errorf("an empty purse rests nowhere: %q %v", note, err)
	}
	s = store(t, 500)
	if note, err := Rest(s, tw); err != nil || !strings.Contains(note, "wakes restored") || purse(t, s) != 500-tw.Price(journey.InnPrice) {
		t.Errorf("rest: %q %v, purse %d", note, err, purse(t, s))
	}
	left := purse(t, s)
	if note, err := Offer(s, tw, day); err != nil || !strings.Contains(note, "incense") || purse(t, s) != left-tw.Price(journey.OfferingPrice) {
		t.Errorf("offer: %q %v", note, err)
	}
	if note, _ := Offer(s, tw, day); !strings.Contains(note, "tomorrow") { //nolint:errcheck // test
		t.Errorf("a second offering the same day: %q", note)
	}
	if note, err := Trade(s); err != nil || !strings.Contains(note, "pack is empty") {
		t.Errorf("trading with nothing: %q %v", note, err)
	}
}

func TestAMeasureWordBuysAtTheTownsPrice(t *testing.T) {
	tw := changan(t)
	p := NewPurchase(false, 0, rand.New(rand.NewSource(1)))
	if p.Right != "包" || len(p.Choices) != 4 || p.Asked("___") != "老板，我要一___斋饭。" {
		t.Fatalf("purchase %+v %q", p, p.Asked("___"))
	}
	s := store(t, 500)
	if _, _, err := p.Buy(s, tw, "包"); err != nil || purse(t, s) != 500-tw.Price(journey.FoodPrice) {
		t.Errorf("right word: purse %d %v", purse(t, s), err)
	}
	s = store(t, 500)
	if _, _, err := p.Buy(s, tw, "条"); err != nil || purse(t, s) != 500-tw.Price(journey.FoodPrice)*(100+WrongMeasureMarkup)/100 {
		t.Errorf("wrong word: purse %d %v", purse(t, s), err)
	}
	if zh, _ := p.Laugh(); !strings.Contains(zh, "斋饭论包") {
		t.Errorf("laugh %q", zh)
	}
	sandals := NewPurchase(true, 4, rand.New(rand.NewSource(1)))
	if sandals.Right != "双" || sandals.Asked("双") != "老板，我要四双草鞋。" {
		t.Errorf("sandals %+v", sandals)
	}
}

func TestAReadingRequestPaysOnceOrClosesForTheDay(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	q := tw.Quests[0]
	choices, right := Shuffle(q, rand.New(rand.NewSource(3)))
	if choices[right] != q.Choices[0] {
		t.Fatalf("the right answer moved: %v %d", choices, right)
	}
	if err := Answer(s, q, true, day); err != nil || purse(t, s) != q.Pay(1) {
		t.Fatalf("paid %d %v", purse(t, s), err)
	}
	states, err := s.Quests(day)
	if err != nil || Closed(q, states[q.ID]) == "" {
		t.Errorf("a done request opens again: %v", err)
	}
	q2 := tw.Quests[1]
	if err := Answer(s, q2, false, day); err != nil {
		t.Fatal(err)
	}
	states, _ = s.Quests(day) //nolint:errcheck // test
	if note := Closed(q2, states[q2.ID]); !strings.Contains(note, "tomorrow") {
		t.Errorf("a wrong answer should close it today: %q", note)
	}
}

func TestAlmsOnceADay(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	a, order, note, err := OpenAlms(s, tw, day, rand.New(rand.NewSource(1)))
	if err != nil || note != "" || len(order) != len(a.Choices) || a.Text == "" {
		t.Fatalf("alms %+v %v %q %v", a, order, note, err)
	}
	if err := AskAlms(s, tw, day, true); err != nil {
		t.Fatal(err)
	}
	tr, _, err := journey.LoadTrail(s, nil)
	if err != nil || tr.Food != journey.StartFood+journey.AlmsFood {
		t.Errorf("food %d %v", tr.Food, err)
	}
	if _, _, note, _ := OpenAlms(s, tw, day, rand.New(rand.NewSource(1))); !strings.Contains(note, "tomorrow") { //nolint:errcheck // test
		t.Errorf("asked twice: %q", note)
	}
}

func TestARiddleADay(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	r, note, err := NextRiddle(s, tw, day)
	if err != nil || note != "" || !r.Solves(r.Answer) {
		t.Fatalf("riddle %+v %q %v", r, note, err)
	}
	if _, err := FinishRiddle(s, tw, day, true); err != nil || purse(t, s) != RiddlePay(day) {
		t.Errorf("paid %d %v", purse(t, s), err)
	}
	if _, note, _ := NextRiddle(s, tw, day); !strings.Contains(note, "tomorrow") { //nolint:errcheck // test
		t.Errorf("a second riddle today: %q", note)
	}
}

func TestTheGateStampsTheRescript(t *testing.T) {
	s := store(t, 0)
	g := journey.Gates()[0]
	tw, _ := ByID(g.Town)
	if _, open := GateOpen(tw, nil); !open {
		t.Fatalf("%s's gate should be open", tw.ID)
	}
	if err := StampGate(s, g); err != nil || purse(t, s) != journey.StampPay {
		t.Fatalf("stamp: %d %v", purse(t, s), err)
	}
	stamps, _ := s.Stamps() //nolint:errcheck // test
	if _, open := GateOpen(tw, stamps); open {
		t.Error("a stamped gate is open again")
	}
	seals := Seals(stamps, 11)
	if len(seals) != len(journey.Gates()) || !seals[0].Stamped || seals[0].Town.ID != g.Town {
		t.Errorf("seals %+v", seals[0])
	}
}

func TestAStonePaysLessWithTheHint(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	if err := OpenStone(s, tw, true); err != nil || purse(t, s) != StoneHintPay {
		t.Errorf("hinted stone paid %d %v", purse(t, s), err)
	}
	w, _ := s.Wallet() //nolint:errcheck // test
	if w.Yuanbao != 0 {
		t.Errorf("an ingot after the hint: %+v", w)
	}
}

func TestAHuntIsAcceptedThenCollected(t *testing.T) {
	s := store(t, 0)
	var q journey.SideQuest
	for _, tw := range journey.Towns() {
		for _, x := range tw.Quests {
			if x.Hunting() && q.ID == "" {
				q = x
			}
		}
	}
	if note, err := Hunt(s, q); err != nil || !strings.Contains(note, "Accepted") {
		t.Fatalf("accept %q %v", note, err)
	}
	if note, err := Hunt(s, q); err != nil || note != "" {
		t.Errorf("under way says nothing: %q %v", note, err)
	}
	hunts, _ := s.Hunts() //nolint:errcheck // test
	if taken, beaten := HuntState(hunts, q); !taken || beaten != 0 {
		t.Errorf("state %v %d", taken, beaten)
	}
}

// spoilTrail leaves the trail unreadable, so what is bought can't be kept.
func spoilTrail(t *testing.T, s *wiki.Store) {
	t.Helper()
	if err := s.SaveTrail("spoilt"); err != nil {
		t.Fatal(err)
	}
}

func TestCoinsComeBackWhenWhatTheyBoughtIsntKept(t *testing.T) {
	tw := changan(t)
	h := NewHaggle(tw)
	for name, buy := range map[string]func(*wiki.Store) (string, error){
		"food": func(s *wiki.Store) (string, error) {
			note, _, err := Buy(s, tw, 0)
			return note, err
		},
		"inn":      func(s *wiki.Store) (string, error) { return Rest(s, tw) },
		"offering": func(s *wiki.Store) (string, error) { return Offer(s, tw, day) },
		"haggle":   func(s *wiki.Store) (string, error) { return h.Buy(s, day) },
	} {
		s := store(t, 500)
		spoilTrail(t, s)
		if note, err := buy(s); err == nil || note != "" || purse(t, s) != 500 {
			t.Errorf("%s: %q %v, purse %d, want an error and 500", name, note, err, purse(t, s))
		}
	}
	if h.Bought {
		t.Error("a sack that wasn't kept counts as bought")
	}
}

func TestAMaterialComesBackWhenItsFoodIsntKept(t *testing.T) {
	s := store(t, 0)
	if err := s.AddMaterials([]string{"jade"}); err != nil {
		t.Fatal(err)
	}
	spoilTrail(t, s)
	note, err := Trade(s)
	held, herr := s.Materials()
	if err == nil || note != "" || herr != nil || held["jade"] != 1 {
		t.Errorf("trade %q %v, held %v %v", note, err, held, herr)
	}
}

func TestAStoreErrorIsNotAnEmptyPurse(t *testing.T) {
	tw := changan(t)
	h := NewHaggle(tw)
	for name, buy := range map[string]func(*wiki.Store) (string, error){
		"food": func(s *wiki.Store) (string, error) {
			note, _, err := Buy(s, tw, 0)
			return note, err
		},
		"haggle": func(s *wiki.Store) (string, error) { return h.Buy(s, day) },
	} {
		s := store(t, 500)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if note, err := buy(s); err == nil || note != "" {
			t.Errorf("%s with the progress closed: %q %v", name, note, err)
		}
	}
}

// A night at the inn whose party can't be restored changes nothing: the
// coins stay in the purse and the wounds stay too, not a free heal (#586).
func TestARestThatCantBeSavedKeepsTheWounds(t *testing.T) {
	s, tw := store(t, 500), changan(t)
	if err := s.SetWounds(40); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveTrail(map[string]string{"food": "lots"}); err != nil { // a trail that can't be read
		t.Fatal(err)
	}
	if _, err := Rest(s, tw); err == nil {
		t.Fatal("a rest whose trail can't be read reports nothing")
	}
	p, err := s.Place()
	if err != nil || p.Wounds != 40 || purse(t, s) != 500 {
		t.Errorf("after the failed rest: wounds %d (%v), purse %d; want 40 and 500", p.Wounds, err, purse(t, s))
	}
}
