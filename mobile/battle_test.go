package mobile

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
)

// wordsWiki is a wiki of characters, mastered of them known well.
func wordsWiki(t *testing.T, mastered int) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < mastered+6; i++ {
		interval := 7
		if i >= mastered {
			interval = 1
		}
		ch := string(rune(0x4E00 + i))
		page := fmt.Sprintf("---\ntype: character\nreview_interval: %d\n---\n\n# %s\n\n- **Character**: %s\n- **Pinyin**: p%d\n- **Meaning**: meaning %d\n", interval, ch, ch, i, i)
		if err := os.WriteFile(filepath.Join(dir, "characters", fmt.Sprintf("c%d.md", i)), []byte(page), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fixFight(t *testing.T) {
	t.Helper()
	old := fightRand
	fightRand = func() *rand.Rand { return rand.New(rand.NewSource(1)) }
	t.Cleanup(func() { fightRand = old })
}

// answerRight answers the battle's question rightly, as the engine knows it.
func answerRight(t *testing.T, c *Core) battleState {
	t.Helper()
	q := c.battle.Battle.Question
	switch q.Mode() {
	case rpg.ModeChoose:
		return must[battleState](t)(c.BattleChoose(q.Correct))
	case rpg.ModeTiles:
		var b battleState
		for w := range c.battle.Gate.Sentence().Words {
			b = must[battleState](t)(c.BattleLay(slices.Index(c.battle.Gate.Tiles, w)))
		}
		return b
	}
	return must[battleState](t)(c.BattleAnswer(q.Accepted[0]))
}

func fightToTheEnd(t *testing.T, c *Core) battleState {
	t.Helper()
	for range 200 {
		if b := answerRight(t, c); b.Result != nil {
			return b
		}
	}
	t.Fatal("the battle never ended")
	return battleState{}
}

func TestASoldierMetOnWildGroundIsFought(t *testing.T) {
	fixRolls(t, never, never)
	fixFight(t)
	c, rm := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	if _, err := c.BattleState(); err != errNoBattle {
		t.Errorf("no battle yet: %v", err)
	}
	c.ForceEncounters(true)
	step(t, c, -1, 0)
	o := step(t, c, 0, -1) // onto wild ground
	if rm.Tiles[o.Pos.Y][o.Pos.X] != 'G' || o.Kind != "encounter" || o.Soldier == nil {
		t.Fatalf("a forced encounter on wild ground: %+v", o)
	}
	data, err := c.StartEncounter(o.Soldier.Name)
	if err != nil || !strings.Contains(data, `"abilities":[]`) || !strings.Contains(data, `"party":[]`) {
		t.Errorf("lists cross as lists, empty or not: %s %v", data, err)
	}
	b := must[battleState](t)(c.BattleState())
	if b.Kind != "encounter" || b.Foe.Name != o.Soldier.Name || b.Foe.HP != b.Foe.MaxHP || b.Foe.Portrait != "portrait-"+o.Soldier.Name || b.Foe.Rank == "" {
		t.Errorf("the foe: %+v", b.Foe)
	}
	if b.Player.HP <= 0 || b.Player.HP != b.Player.MaxHP || len(b.Foes) != 1 || b.Phase != "" || b.Result != nil {
		t.Errorf("the battle: %+v", b)
	}
	if q := b.Question; q == nil || q.Mode != "choose" || len(q.Choices) != 4 || q.Prompt == "" {
		t.Fatalf("new words are picked from four: %+v", q)
	}
	if _, err := c.BattleAnswer("书"); err == nil {
		t.Error("a choice question isn't typed")
	}
	wrong := (c.battle.Battle.Question.Correct + 1) % 4
	b = must[battleState](t)(c.BattleChoose(wrong))
	if b.Last == nil || b.Last.Correct || b.Last.Damage <= 0 || b.Last.Right == "" || b.Player.HP >= b.Player.MaxHP || b.Combo != 0 {
		t.Errorf("a miss: %+v, HP %d", b.Last, b.Player.HP)
	}
	// Deep wounds: the miss alone can be as little as the answers heal back.
	c.battle.Battle.Player.HP = c.battle.Battle.Player.MaxHP / 2
	b = answerRight(t, c)
	if !b.Last.Correct || b.Foe.HP >= b.Foe.MaxHP || b.Combo != 1 {
		t.Errorf("a hit: %+v, foe %d", b.Last, b.Foe.HP)
	}
	b = fightToTheEnd(t, c)
	if r := b.Result; !r.Won || r.Tongqian <= 0 || r.Purse.Tongqian < r.Tongqian || r.Accuracy == 0 || r.Error != "" || r.Cleared != 0 {
		t.Errorf("the win: %+v", r)
	}
	if b.Question != nil {
		t.Error("no question once the battle is over")
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}
	var tr trailState
	data, err = c.Trail()
	if err != nil || json.Unmarshal([]byte(data), &tr) != nil || tr.HP < b.Player.HP || tr.HP >= tr.MaxHP {
		t.Errorf("the wounds carry onto the road, healed a little by the answers: trail HP %d, battle %d (%v)", tr.HP, b.Player.HP, err)
	}
}

func TestTheOpenTribulationIsFoughtAndCleared(t *testing.T) {
	fixRolls(t, never, never)
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	b := must[battleState](t)(c.StartStage())
	if b.Kind != "stage" || b.Stage == nil || b.Stage.Number != 1 || b.Stage.Boss || len(b.Foes) < 2 || b.Fight != 1 || b.Foe.Name != b.Foes[0] {
		t.Fatalf("stage 1: %+v", b)
	}
	for n := 1; n < len(b.Foes); n++ {
		b = fightToTheEnd(t, c)
		if !b.Result.Won || b.Result.Next != b.Foes[n] {
			t.Fatalf("fight %d: %+v", n, b.Result)
		}
		b = must[battleState](t)(c.NextFoe())
		if b.Fight != n+1 || b.Foe.Name != b.Foes[n] || b.Result != nil {
			t.Fatalf("fight %d: %+v", n+1, b)
		}
	}
	b = fightToTheEnd(t, c)
	if r := b.Result; !r.Won || r.Cleared != 1 || r.Next != "" {
		t.Fatalf("the demon beaten: %+v", r)
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}
	var rm roadMap
	data, err := c.Road()
	if err != nil || json.Unmarshal([]byte(data), &rm) != nil || rm.Stages[0].State != "cleared" || rm.Stages[1].State == "cleared" {
		t.Errorf("the road shows stage 1 cleared: %+v %v", rm.Stages, err)
	}
	if _, err := c.NextFoe(); err != errNoBattle {
		t.Errorf("the battle is closed: %v", err)
	}
}

func TestTheLairWaitsForItsGate(t *testing.T) {
	c := beforeTheLair(t)
	if _, err := c.StartStage(); err == nil || !strings.Contains(err.Error(), "grammar gate") {
		t.Errorf("the lair before its gate: %v", err)
	}
}

func TestABossFallsToGrammarOnThePhone(t *testing.T) {
	fixRolls(t, never, never)
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, journey.TribulationAt(8).Unlock), t.TempDir())
	for n := 1; n <= 7; n++ {
		if err := c.store.RecordStageCleared(n, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	c.forgetRoad()
	b := must[battleState](t)(c.StartStage())
	if b.Stage == nil || b.Stage.Number != 8 || !b.Stage.Boss || b.Phase != "" {
		t.Fatalf("stage 8, its soldiers first: %+v", b.Stage)
	}
	r := c.battle
	for !r.For.LastFoe { // through its soldiers

		fightToTheEnd(t, c)
		must[battleState](t)(c.NextFoe())
	}
	b = must[battleState](t)(c.BattleState())
	if b.Phase != "vocabulary" || len(b.Phases) != 2 || b.Question.Mode != "write" || b.Foe.Rank != "boss" {
		t.Fatalf("the boss's words come first, written: phase %q, %+v", b.Phase, b.Question)
	}
	r.Battle.Player.HP = 1000 // outlast it
	for b.Phase == "vocabulary" {
		b = answerRight(t, c)
	}
	if q := b.Question; b.Phase != "grammar" || q == nil || q.Mode != "tiles" || len(q.Tiles) < 2 || b.Foe.HP <= 0 || b.Result != nil {
		t.Fatalf("the grammar phase: %+v", b)
	}
	first := slices.Index(c.battle.Gate.Tiles, 0)
	if b = must[battleState](t)(c.BattleLay(first)); !b.Question.Tiles[first].Laid || b.Question.Built == "" {
		t.Errorf("a tile laid: %+v", b.Question)
	}
	b = must[battleState](t)(c.BattleUndo())
	b = answerRight(t, c)
	if r := b.Result; r == nil || !r.Won || r.Cleared != 8 || r.Yuanbao != 1 {
		t.Fatalf("the finishing blow: %+v", r)
	}
}

func TestWukongsRevealOnThePhone(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	for n := 1; n <= 8; n++ {
		if err := c.store.RecordStageCleared(n, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	b := must[battleState](t)(c.StartEncounter(journey.SoldiersAt(9)[0].Name))
	i := slices.IndexFunc(b.Party, func(m battleMember) bool { return m.Effect == "reveal" })
	if i < 0 || !b.Party[i].Active || !b.Party[i].Ready || b.Party[i].Uses != 1 || b.Party[i].Name != "孙悟空" {
		t.Fatalf("孙悟空's reveal is ready: %+v", b.Party)
	}
	b = must[battleState](t)(c.UseAbility("reveal"))
	if len(b.Question.Choices) != 2 || b.Party[i].Ready || b.Last == nil || b.Last.Event == "" {
		t.Errorf("revealed: %+v", b)
	}
	if _, err := c.UseAbility("reveal"); err == nil {
		t.Error("one reveal a battle")
	}
}

// A boss's character written by hand: the recogniser's readings go to the
// engine, which takes the first the question accepts, so a misreading
// ahead of the right one doesn't cost the hit; none right is a miss.
func TestAWrittenAnswerTakesTheReadingThatFits(t *testing.T) {
	fixRolls(t, never, never)
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, journey.TribulationAt(8).Unlock), t.TempDir())
	for n := 1; n <= 7; n++ {
		if err := c.store.RecordStageCleared(n, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	c.forgetRoad()
	must[battleState](t)(c.StartStage())
	for !c.battle.For.LastFoe {
		fightToTheEnd(t, c)
		must[battleState](t)(c.NextFoe())
	}
	c.battle.Battle.Player.HP = 1000
	right := c.battle.Battle.Question.Chinese
	readings, err := json.Marshal([]string{"口", right, "日"})
	if err != nil {
		t.Fatal(err)
	}
	b := must[battleState](t)(c.BattleWrite(string(readings)))
	if b.Last == nil || !b.Last.Correct {
		t.Errorf("%s read second: %+v", right, b.Last)
	}
	b = must[battleState](t)(c.BattleWrite(`["口","日"]`))
	if b.Last == nil || b.Last.Correct {
		t.Errorf("no reading right: %+v", b.Last)
	}
	if _, err := c.BattleWrite(`[]`); err == nil {
		t.Error("nothing read was answered")
	}
}

// The phone clears the answer and restarts the timer on a new question, and
// a word may be asked twice running.
func TestEachQuestionHasItsOwnNumber(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	before := must[battleState](t)(c.StartEncounter(journey.Soldiers()[0].Name))
	repeated := false
	for range 200 {
		c.battle.Battle.Player.HP, c.battle.Battle.Enemy.HP = c.battle.Battle.Player.MaxHP, 1_000_000 // neither falls
		if same := must[battleState](t)(c.BattleState()); same.Question.Number != before.Question.Number {
			t.Fatal("looking at a question changed its number")
		}
		b := answerRight(t, c)
		if b.Question == nil {
			t.Fatalf("the battle ended: %+v", b.Result)
		}
		if b.Question.Number <= before.Question.Number {
			t.Fatalf("question %d came after %d", b.Question.Number, before.Question.Number)
		}
		repeated = repeated || b.Question.Prompt == before.Question.Prompt
		before = b
	}
	if !repeated {
		t.Error("no word was asked twice running: the test shows nothing")
	}
}

func TestABattleThatCantBeSavedCanBeLeftAgain(t *testing.T) {
	for _, again := range []string{"leave", "start"} {
		t.Run(again, func(t *testing.T) {
			fixRolls(t, never, never)
			fixFight(t)
			c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
			soldier := journey.Soldiers()[0].Name
			must[battleState](t)(c.StartEncounter(soldier))
			answerRight(t, c)
			root := c.store.Pages
			if root == "" {
				root = c.store.Dir
			}
			dir := filepath.Join(root, "sessions") // a file there: no session can be saved
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dir, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := c.LeaveBattle(); err == nil {
				t.Fatal("leaving an unsaved battle says nothing")
			}
			if _, err := c.StartEncounter(soldier); err == nil {
				t.Error("a new battle takes an unsaved one's place")
			}
			if err := os.Remove(dir); err != nil {
				t.Fatal(err)
			}
			if again == "start" {
				must[battleState](t)(c.StartEncounter(soldier))
			}
			for range 2 { // a second leave saves nothing more
				if err := c.LeaveBattle(); err != nil {
					t.Fatal(err)
				}
			}
			if n := c.store.TodayStats(time.Now()).CardsReviewed; n != 1 {
				t.Errorf("%d answers kept, want the one given", n)
			}
			if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
				t.Errorf("sessions saved: %v %v, want one", files, err)
			}
		})
	}
}
