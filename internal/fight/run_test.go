package fight

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/road"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// testWiki is a wiki with mastered characters (four more being learned)
// and stages 1..cleared won.
func testWiki(t *testing.T, mastered, cleared int) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	write := func(name, content string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// The mastered words were studied (their reviews are kept as the
	// game's schedule below); the last four are new.
	for i := 0; i < mastered+4; i++ {
		schedule := "review_interval: 7\nlast_reviewed: 2026-11-20\nnext_review: 2099-01-01\n"
		if i >= mastered {
			schedule = "review_interval: 1\n"
		}
		ch := string(rune(0x4E00 + i))
		write(fmt.Sprintf("characters/c%d.md", i), fmt.Sprintf(
			"---\ntype: character\n%s---\n\n# %s\n\n- **Character**: %s\n- **Pinyin**: p%d\n- **Meaning**: meaning %d\n", schedule, ch, ch, i, i))
	}
	if cleared > 0 {
		var b strings.Builder
		b.WriteString("cleared:\n")
		for i := 1; i <= cleared; i++ {
			fmt.Fprintf(&b, "    %d: \"2026-11-21\"\n", i)
		}
		write("journey.yaml", b.String())
	}
	store := wiki.NewStore(dir)
	if _, err := store.KeepPageReviews(time.Now()); err != nil {
		t.Fatal(err)
	}
	return store
}

func placeOf(t *testing.T, store *wiki.Store) wiki.Place {
	t.Helper()
	place, err := store.Place()
	if err != nil {
		t.Fatal(err)
	}
	return place
}

func seeded() *rand.Rand { return rand.New(rand.NewSource(1)) }

// answer answers the question being asked rightly, or wrongly.
func answer(t *testing.T, r *Run, right bool) {
	t.Helper()
	q := r.Battle.Question
	var err error
	switch q.Mode() {
	case rpg.ModeChoose:
		i := q.Correct
		if !right {
			i = (i + 1) % len(q.Choices)
		}
		err = r.Choose(i)
	case rpg.ModePinyin, rpg.ModeWrite:
		text := q.Accepted[0]
		if !right {
			text = "不对"
		}
		err = r.Answer(text)
	case rpg.ModeTiles:
		order := inOrder(r.Gate)
		if !right {
			order[0], order[1] = order[1], order[0]
		}
		for _, p := range order {
			if err = r.Lay(p); err != nil {
				break
			}
		}
	}
	if err != nil {
		t.Fatalf("answering %s: %v", q.Mode(), err)
	}
}

// inOrder is the shown tiles' positions that lay the sentence.
func inOrder(g *road.Gate) []int {
	var out []int
	for w := range g.Sentence().Words {
		out = append(out, slices.Index(g.Tiles, w))
	}
	return out
}

// fightOut answers until the battle ends, and returns how many answers it took.
func fightOut(t *testing.T, r *Run, right bool) int {
	t.Helper()
	for n := 1; n < 200; n++ {
		answer(t, r, right)
		if r.Result != nil {
			return n
		}
	}
	t.Fatal("the battle never ended")
	return 0
}

func TestAnEncounterIsFoughtAndPaid(t *testing.T) {
	store := testWiki(t, 0, 0)
	r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if r.Battle.Enemy.Chinese != journey.SoldiersAt(1)[0].Name || r.Battle.Question == nil || r.Boss() || r.Phase != "" {
		t.Fatalf("the encounter: enemy %s, question %+v", r.Battle.Enemy.Chinese, r.Battle.Question)
	}
	if q := r.Battle.Question; q.Mode() != rpg.ModeChoose || len(q.Choices) != 4 {
		t.Errorf("new words are picked from four: %+v", q)
	}
	fightOut(t, r, true)
	res := r.Result
	if !res.Won || res.Err != nil || res.Paid.Earned.Tongqian <= 0 || res.Cleared != 0 || res.Fell {
		t.Fatalf("won the encounter: %+v", res)
	}
	if r.Last == nil || !r.Last.Correct || r.Last.Damage <= 0 || r.Last.Right == "" {
		t.Errorf("the last answer: %+v", r.Last)
	}
	if err := r.Choose(0); err != errOver {
		t.Errorf("answering after the end: %v", err)
	}
	place := placeOf(t, store)
	if place.Wounds != r.Battle.Player.MaxHP-r.Battle.Player.HP {
		t.Errorf("wounds %d, want %d", place.Wounds, r.Battle.Player.MaxHP-r.Battle.Player.HP)
	}
	if store.TotalXP() == 0 {
		t.Error("the battle should be saved as a session")
	}
}

func TestKnownWordsHaveTheirPinyinTyped(t *testing.T) {
	// Questions favour the words falling due, so one short fight may ask
	// only the four still being learnt; a few fights must reach a known one.
	store := testWiki(t, 30, 0)
	modes := map[string]bool{}
	for i := 0; i < 20 && !modes[rpg.ModePinyin]; i++ {
		r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
		if err != nil {
			t.Fatal(err)
		}
		for r.Result == nil {
			modes[r.Battle.Question.Mode()] = true
			answer(t, r, true)
		}
	}
	if !modes[rpg.ModePinyin] {
		t.Errorf("modes asked %v, want typed pinyin for mastered words", modes)
	}
}

func TestTheOpenStageIsFoughtThroughItsGauntlet(t *testing.T) {
	store := testWiki(t, 0, 0)
	r, err := Stage(store, "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if r.For.Stage == nil || r.For.Stage.Number != 1 || len(r.Gauntlet) == 0 || r.For.LastFoe {
		t.Fatalf("stage 1's gauntlet: %+v", r.For)
	}
	if err := r.NextFoe(); err != errNotOver {
		t.Errorf("next foe mid-fight: %v", err)
	}
	for i := 0; i < len(r.Gauntlet); i++ {
		fightOut(t, r, true)
		if !r.Result.Won || r.Result.Cleared != 0 || r.Result.Next != r.Opponent(i+1) {
			t.Fatalf("fight %d: %+v", i+1, r.Result)
		}
		hp := r.Battle.Player.HP
		if err := r.NextFoe(); err != nil {
			t.Fatal(err)
		}
		if r.Battle.Player.HP != Rested(hp, r.Battle.Player.MaxHP) || r.Result != nil {
			t.Errorf("fight %d's HP %d carried as %d", i+2, hp, r.Battle.Player.HP)
		}
	}
	if !r.For.LastFoe || r.Battle.Enemy.Chinese != r.For.Stage.Opponent.Name {
		t.Fatalf("the last fight should be the demon, not %s", r.Battle.Enemy.Chinese)
	}
	fightOut(t, r, true)
	if res := r.Result; !res.Won || res.Cleared != 1 || res.Err != nil {
		t.Fatalf("the demon beaten: %+v", res)
	}
	if cleared, err := store.ClearedStages(); err != nil || cleared[1] == "" {
		t.Error("stage 1 should be cleared")
	}
	if err := r.NextFoe(); err == nil {
		t.Error("no foe after the demon")
	}
}

func TestClearingAStageBringsWhoJoinsThere(t *testing.T) {
	r, err := Stage(testWiki(t, journey.TribulationAt(9).Unlock, 8), "adaptive", seeded())
	if err != nil || r.For.Stage.Number != 9 {
		t.Fatalf("stage 9: %v", err)
	}
	r.Foe, r.For.LastFoe = len(r.Gauntlet), true
	r.Battle = StageBattle(r.cards, *r.For.Stage, r.Gauntlet, r.Foe, r.mastered)
	if err := r.begin(); err != nil {
		t.Fatal(err)
	}
	fightOut(t, r, true)
	if res := r.Result; !res.Won || len(res.Joined) != 1 || res.Joined[0].Name != "白龙马" {
		t.Errorf("stage 9 brings the horse: %+v", res)
	}
}

func TestALostRoadBattleCarriesThePilgrimBack(t *testing.T) {
	store := testWiki(t, 0, 0)
	if err := store.SetPlace(wiki.Place{Region: "lingshan-origins", X: 30, Y: 8}); err != nil {
		t.Fatal(err)
	}
	r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	fightOut(t, r, false)
	if res := r.Result; res.Won || !res.Fell || res.Err != nil {
		t.Fatalf("lost: %+v", res)
	}
	place := placeOf(t, store)
	if place.Wounds != r.Battle.Player.MaxHP/2 || place.X == 30 {
		t.Errorf("carried back to %+v", place)
	}
}

func TestABossFallsInTwoPhases(t *testing.T) {
	store := testWiki(t, journey.TribulationAt(8).Unlock, 7)
	r, err := Stage(store, "adaptive", seeded())
	if err != nil || r.For.Stage.Number != 8 || r.For.Stage.Boss == nil {
		t.Fatalf("the boss stage: %v", err)
	}
	r.Foe, r.For.LastFoe = len(r.Gauntlet), true
	r.Battle = StageBattle(r.cards, *r.For.Stage, r.Gauntlet, r.Foe, r.mastered)
	if err := r.begin(); err != nil {
		t.Fatal(err)
	}
	if !r.Boss() || r.Phase != PhaseVocabulary || r.Battle.Question.Mode() != rpg.ModeWrite {
		t.Fatalf("the boss's first phase writes its words: phase %q, mode %s", r.Phase, r.Battle.Question.Mode())
	}
	r.Battle.Player.HP = 1000 // outlast it
	for r.Phase == PhaseVocabulary {
		answer(t, r, true)
		if r.Result != nil {
			t.Fatal("the boss fell to vocabulary")
		}
	}
	b := r.Battle
	if b.Enemy.HP <= 0 || b.Enemy.HP*100 > b.Enemy.MaxHP*GrammarAt || b.Question.Mode() != rpg.ModeTiles || len(b.Question.Pieces) < 2 {
		t.Fatalf("the grammar phase: enemy %d/%d, question %+v", b.Enemy.HP, b.Enemy.MaxHP, b.Question)
	}
	hp := b.Player.HP
	answer(t, r, false)
	if r.Result != nil || r.Last.Correct || b.Player.HP >= hp || r.Phase != PhaseGrammar {
		t.Fatalf("a sentence laid wrong: %+v", r.Last)
	}
	if err := r.Choose(0); err == nil {
		t.Error("the grammar phase isn't answered by choosing")
	}
	answer(t, r, true)
	if res := r.Result; res == nil || !res.Won || res.Cleared != 8 || b.Enemy.HP != 0 {
		t.Fatalf("the finishing blow: %+v", res)
	}
	if res := r.Result; res.Paid.Earned.Yuanbao != 1 {
		t.Errorf("a boss's stage pays an ingot: %+v", res.Paid)
	}
}

func TestWukongsRevealIsUsed(t *testing.T) {
	r, err := Encounter(testWiki(t, 0, 8), journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if r.Battle.Effects.Reveals == 0 {
		t.Fatal("孙悟空 has joined at stage 8, so a reveal is ready")
	}
	if err := r.UseAbility("shield"); err == nil {
		t.Error("沙悟净's shield works by itself")
	}
	if err := r.UseAbility("reveal"); err != nil || len(r.Battle.Question.Choices) != 2 || r.Last.Event == "" {
		t.Fatalf("the reveal: %v, choices %v", err, r.Battle.Question.Choices)
	}
	if err := r.UseAbility("reveal"); err == nil {
		t.Error("one reveal a battle")
	}
}

func TestLeavingKeepsTheWoundsAndAnswers(t *testing.T) {
	store := testWiki(t, 0, 0)
	r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	answer(t, r, false)
	if err := r.Leave(); err != nil {
		t.Fatal(err)
	}
	place := placeOf(t, store)
	if place.Wounds == 0 {
		t.Errorf("fled with wounds %d", place.Wounds)
	}
	if !r.saved {
		t.Error("the answers should be saved")
	}
}

// A known word missed against one foe and answered right against a later
// foe of the same stage keeps its miss: the later answer doesn't grow the
// interval it had before the stage, read from the stage's old copy (#601).
func TestAWordMissedAgainstOneFoeStaysMissedForTheNext(t *testing.T) {
	for try := 0; try < 40; try++ {
		store := testWiki(t, 6, 0)
		r, err := Stage(store, "adaptive", seeded())
		if err != nil {
			t.Fatal(err)
		}
		missed := ""
		for r.Result == nil {
			right := true
			if q := r.Battle.Question; missed == "" && q.Mode() == rpg.ModePinyin {
				missed, right = q.Card.ID, false
			}
			answer(t, r, right)
		}
		asked := false
		for missed != "" && !asked && r.NextFoe() == nil {
			for r.Result == nil {
				asked = asked || r.Battle.Question.Card.ID == missed
				answer(t, r, true)
			}
		}
		if !asked {
			continue // the word didn't come up again: fight the stage anew
		}
		cards, err := store.DrillableCards()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cards {
			if c.ID == missed && c.ReviewInterval >= 7 {
				t.Errorf("%s missed, then right against a later foe: interval %d, grown from before the miss", c.ID, c.ReviewInterval)
			}
		}
		return
	}
	t.Fatal("no stage asked a missed word again")
}
