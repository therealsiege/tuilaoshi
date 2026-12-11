package rpg

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestTheAnswerModeFollowsHowWellTheWordIsKnown(t *testing.T) {
	learning, known := card("1", "书", "shū", "book"), card("2", "水", "shuǐ", "water")
	known.ReviewInterval = KnownInterval
	if got := ModeFor(learning, false); got != ModeChoose {
		t.Errorf("a word being learned: %s, want choose", got)
	}
	if got := ModeFor(known, false); got != ModePinyin {
		t.Errorf("a known word: %s, want pinyin", got)
	}
	if got := ModeFor(learning, true); got != ModeWrite {
		t.Errorf("against a boss: %s, want write", got)
	}
	if got := ModeFor(card("3", "山", "", "mountain"), false); got != ModeChoose {
		t.Errorf("a word without pinyin: %s, want choose", got)
	}
}

func TestAskAsksByTheMode(t *testing.T) {
	deck := testDeck()
	b := testBattle(deck)
	for range 20 {
		q := b.Ask(deck, false)
		if q == nil || q.Mode() != ModeChoose || len(q.Choices) != 4 {
			t.Fatalf("new words should be picked from four: %+v", q)
		}
	}
	for i := range deck {
		deck[i].ReviewInterval, deck[i].LastReviewed, deck[i].NextReview = 30, time.Now(), time.Now().AddDate(0, 0, 30)
	}
	q := b.Ask(deck, false)
	if q == nil || q.Mode() != ModePinyin || len(q.Choices) != 0 {
		t.Fatalf("known words should have their pinyin typed: %+v", q)
	}
	if q.CorrectAnswer() != q.Pinyin {
		t.Errorf("the right answer is %q, want the pinyin %q", q.CorrectAnswer(), q.Pinyin)
	}
	if q = b.Ask(deck, true); q == nil || q.Mode() != ModeWrite || !q.Accepts(q.Chinese) {
		t.Fatalf("a boss has the word written: %+v", q)
	}
}

func TestTypedPinyinTakesMarksOrNumbers(t *testing.T) {
	b := testBattle(testDeck())
	q := b.pinyinQuestion(card("1", "你好", "nǐ hǎo", "hello"), newDeck(testDeck()))
	for _, typed := range []string{"nǐ hǎo", "ni3 hao3", "Ni3hao3", " nǐhǎo "} {
		if !q.Accepts(typed) {
			t.Errorf("%q should be right", typed)
		}
	}
	for _, typed := range []string{"", "ni hao", "ni2 hao3", "nihao33x"} {
		if q.Accepts(typed) {
			t.Errorf("%q should be wrong", typed)
		}
	}
	if PinyinKey("lǜ") != PinyinKey("lv4") || PinyinKey("ma5") != PinyinKey("ma") {
		t.Error("ü types as v, and the neutral tone needs no number")
	}
}

func TestTheTurnSettlesAndTimesOut(t *testing.T) {
	b := testBattle(testDeck())
	b.Question = b.GenerateQuestion(testDeck())
	if b.Settle() {
		t.Fatal("a battle under way isn't settled")
	}
	hp := b.Player.HP
	if dmg := b.TimeOut(); dmg == 0 || b.Player.HP != hp-dmg || b.CorrectHits != 0 || b.Answered != 1 {
		t.Errorf("time running out is a miss: dmg %d, hp %d -> %d", dmg, hp, b.Player.HP)
	}
	b.Enemy.HP = 0
	if !b.Settle() || b.State != BattleVictory {
		t.Errorf("the enemy down: state %v", b.State)
	}
	b.Enemy.HP, b.Player.HP = 10, 0
	if !b.Settle() || b.State != BattleDefeat {
		t.Errorf("the player down: state %v", b.State)
	}
}

func TestFinishIsTheFinishingBlow(t *testing.T) {
	b := testBattle(testDeck())
	b.Question = &CombatQuestion{Category: "grammar", Damage: 1}
	hp := b.Player.HP
	if right, dmg := b.Finish(false); right || dmg == 0 || b.Player.HP >= hp || b.Enemy.HP != b.Enemy.MaxHP {
		t.Errorf("a wrong sentence lets the enemy strike: %v %d", right, dmg)
	}
	if right, dmg := b.Finish(true); !right || dmg != b.Enemy.MaxHP || b.Enemy.HP != 0 || b.TotalDealt != b.Enemy.MaxHP {
		t.Errorf("a right one takes the enemy's last HP: %v %d, enemy %d, dealt %d", right, dmg, b.Enemy.HP, b.TotalDealt)
	}
}

// A word due again that can't be picked from four (its only other word
// shares its meaning) is drawn far more often than a known word, which can
// always be typed; Ask still finds the typed question every time (#597).
func TestAskFindsTheOneQuestionThatCanBeFormed(t *testing.T) {
	now := time.Now()
	due := model.Card{ID: "a", Chinese: "你", English: "you", ReviewInterval: 1,
		LastReviewed: now.AddDate(0, 0, -3), NextReview: now.AddDate(0, 0, -2)}
	known := model.Card{ID: "b", Chinese: "您", Pinyin: "nín", English: "you (polite)", ReviewInterval: 30,
		LastReviewed: now, NextReview: now.AddDate(0, 0, 30)}
	deck := []model.Card{due, known}
	b := testBattle(deck)
	for i := range 200 {
		q := b.Ask(deck, false)
		if q == nil {
			t.Fatalf("try %d: no question, though 您's pinyin can be typed", i)
		}
		if q.Chinese != "您" || q.Mode() != ModePinyin {
			t.Fatalf("try %d: asked %s as %s", i, q.Chinese, q.Mode())
		}
	}
}

// ü typed as u: (nu:3, the CC-CEDICT spelling) is the same as v or ü (#884).
func TestPinyinKeyReadsUColonAsUmlaut(t *testing.T) {
	for _, typed := range []string{"nu:3", "NU:3", "nv3"} {
		if PinyinKey(typed) != PinyinKey("nǚ") {
			t.Errorf("%q is not nǚ", typed)
		}
	}
	if PinyinKey("lu:4") != PinyinKey("lǜ") || PinyinKey("nu:3") == PinyinKey("nǔ") {
		t.Error("u: should be ü, not u")
	}
}
