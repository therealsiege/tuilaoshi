package mobile

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// rightShown is where the disguise's right choice is shown.
func rightShown(c *Core) int {
	for i, j := range c.battle.Baigu.Order {
		if j == 0 {
			return i
		}
	}
	return -1
}

func TestTheWhiteBoneDemonComesInHerDisguisesOnThePhone(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, journey.TribulationAt(20).Unlock), t.TempDir())
	if err := c.ReachStage(20); err != nil {
		t.Fatal(err)
	}
	b := must[battleState](t)(c.StartStage())
	bg := b.Baigu
	if b.Kind != "baigu" || bg == nil || b.Question != nil || b.Foe.Name != journey.BaiguDemon || b.Foe.Portrait != "portrait-白骨精" {
		t.Fatalf("stage 20 on the phone: kind %s, question %v, foe %+v", b.Kind, b.Question, b.Foe)
	}
	if len(bg.Disguises) != 3 || bg.Disguises[0].Name != "村姑" || bg.Skill != "reading" || bg.Phase != "ask" || len(bg.Choices) != 3 {
		t.Fatalf("the first disguise: %+v", bg)
	}
	if bg.Early || bg.Choices[0].English != "" || bg.English != "" {
		t.Errorf("a learner past the early levels sees English only once answered: %+v", bg.Choices)
	}
	var words, glossed int
	for _, tok := range bg.Tokens {
		if tok.Word {
			words++
		}
		if tok.Pinyin != "" {
			glossed++
		}
	}
	if words == 0 || glossed == 0 || !strings.Contains(bg.Text, "篮子") {
		t.Errorf("the passage in words: %d words, %d with pinyin", words, glossed)
	}

	// A wrong unmasking, then the right one, for each disguise.
	wrong := (rightShown(c) + 1) % 3
	b = must[battleState](t)(c.BaiguChoose(wrong))
	if b.Baigu.Phase != "wrong" || b.Baigu.Angry == "" || b.Baigu.Morale != journey.BaiguMorale || !b.Baigu.Choices[wrong].Picked || b.Baigu.English == "" {
		t.Fatalf("a wrong unmasking: %+v", b.Baigu)
	}
	must[battleState](t)(c.BaiguNext())
	for i := range 3 {
		b = must[battleState](t)(c.BaiguChoose(rightShown(c)))
		if b.Baigu.Phase != "right" || !b.Baigu.Disguises[i].Seen {
			t.Fatalf("disguise %d seen through: %+v", i, b.Baigu)
		}
		b = must[battleState](t)(c.BaiguNext())
	}
	if b.Baigu.Phase != "won" || b.Baigu.Won == "" || b.Result == nil || !b.Result.Won || b.Result.Cleared != 20 || b.Result.Yuanbao != 1 {
		t.Fatalf("after all three: %+v %+v", b.Baigu, b.Result)
	}
	if _, err := c.BaiguChoose(0); err == nil {
		t.Error("answered after the win")
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}
}

func TestTheInnerDemonAndANightmareAreFoughtAtCamp(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, journey.InnerDemonWakes), t.TempDir())
	var fights struct {
		Inner     campFoe  `json:"inner"`
		Nightmare *campFoe `json:"nightmare"`
	}
	fights = must[struct {
		Inner     campFoe  `json:"inner"`
		Nightmare *campFoe `json:"nightmare"`
	}](t)(c.CampFights())
	if fights.Inner.Awake || fights.Nightmare != nil {
		t.Fatalf("a new pilgrim's camp fights: %+v", fights)
	}
	if _, err := c.StartInnerDemon(); err == nil {
		t.Error("fought a sleeping Inner Demon")
	}
	cards, err := c.store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	sess := model.Session{StartedAt: time.Now(), EndedAt: time.Now(), Type: "review"}
	for _, cd := range cards {
		sess.Items = append(sess.Items, model.SessionItem{CardID: cd.ID})
	}
	if err := c.store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	if err := c.ReachStage(9); err != nil { // stage 8's boss beaten
		t.Fatal(err)
	}
	fights = must[struct {
		Inner     campFoe  `json:"inner"`
		Nightmare *campFoe `json:"nightmare"`
	}](t)(c.CampFights())
	if !fights.Inner.Awake || fights.Nightmare == nil || !fights.Nightmare.First {
		t.Fatalf("camp fights after a week's misses and a boss: %+v %+v", fights.Inner, fights.Nightmare)
	}
	b := must[battleState](t)(c.StartInnerDemon())
	if b.Kind != "inner" || b.Foe.Name != "心魔" || b.Foe.Rank != "boss" || b.Phases != nil {
		t.Fatalf("the Inner Demon: %+v", b)
	}
	if b = fightToTheEnd(t, c); !b.Result.Won || b.Result.Fell {
		t.Errorf("the Inner Demon's end: %+v", b.Result)
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}
	b = must[battleState](t)(c.StartNightmare())
	if b.Kind != "nightmare" || b.Foe.Name != fights.Nightmare.Name {
		t.Fatalf("the nightmare: %s against %s, want %s", b.Kind, b.Foe.Name, fights.Nightmare.Name)
	}
}

func TestAnEarlyLearnerSeesTheChoicesGlossed(t *testing.T) {
	c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	bg := fight.NewBaigu(rand.New(rand.NewSource(1)))
	bg.Ask()
	v := c.toBaigu(&bg)
	if !v.Early || v.Choices[0].English == "" || v.English != "" || v.Choices[0].Right {
		t.Errorf("an early learner, before answering: %+v", v.Choices)
	}
}
