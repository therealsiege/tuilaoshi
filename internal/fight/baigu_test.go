package fight

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// baiguWiki is a wiki with stage 20, the White Bone Demon's, open.
func baiguWiki(t *testing.T) *wiki.Store {
	t.Helper()
	return testWiki(t, journey.TribulationAt(20).Unlock, 19)
}

// shownAt is where the right choice, or a wrong one, is shown.
func shownAt(bg *Baigu, right bool) int {
	for i, j := range bg.Order {
		if (j == 0) == right {
			return i
		}
	}
	return -1
}

func morale(t *testing.T, store *wiki.Store) int {
	t.Helper()
	cleared, err := store.ClearedStages()
	if err != nil {
		t.Fatal(err)
	}
	tr, members, err := journey.LoadTrail(store, cleared)
	if err != nil {
		t.Fatal(err)
	}
	tr.Join(members)
	return tr.Morale[journey.Master]
}

func TestTheWhiteBoneDemonsStageIsHerDisguises(t *testing.T) {
	store := baiguWiki(t)
	r, err := Stage(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if r.Baigu == nil || len(r.Gauntlet) != 0 || !r.For.LastFoe || r.Battle.Question != nil {
		t.Fatalf("stage %d: baigu %t, gauntlet %d, question %t; want her disguises alone", r.For.Stage.Number, r.Baigu != nil, len(r.Gauntlet), r.Battle.Question != nil)
	}
	if r.Battle.Enemy.Chinese != journey.BaiguDemon {
		t.Errorf("the battle behind the disguises is %s's", r.Battle.Enemy.Chinese)
	}
	if err := r.Choose(0); err == nil {
		t.Error("a battle question answered during the disguises")
	}
	if st := journey.Stages(journey.Counts{}, nil)[0]; BaiguFight(&st) {
		t.Error("stage 1 is fought as her disguises")
	}
}

func TestAWrongUnmaskingAngersTheMasterAndTellsItAgain(t *testing.T) {
	store := baiguWiki(t)
	r, err := Stage(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	was, round := morale(t, store), r.Baigu.Variant[0]
	if err := r.BaiguNext(); err == nil {
		t.Error("went on before answering")
	}
	if err := r.BaiguChoose(shownAt(r.Baigu, false)); err != nil {
		t.Fatal(err)
	}
	if r.Baigu.Phase != BaiguWrong || r.Baigu.Misses != 1 || morale(t, store) != was-journey.BaiguMorale {
		t.Fatalf("wrong: phase %d, misses %d, morale %d -> %d", r.Baigu.Phase, r.Baigu.Misses, was, morale(t, store))
	}
	if err := r.BaiguChoose(0); err == nil {
		t.Error("answered the same disguise twice")
	}
	if err := r.BaiguNext(); err != nil {
		t.Fatal(err)
	}
	d, _ := r.Baigu.Round()
	if r.Baigu.Disguise != 0 || r.Baigu.Variant[0] != (round+1)%len(d.Rounds) || r.Baigu.Phase != BaiguAsk {
		t.Errorf("after a miss: disguise %d, round %d (was %d), phase %d; want the girl told again", r.Baigu.Disguise, r.Baigu.Variant[0], round, r.Baigu.Phase)
	}
}

func TestSeeingThroughAllThreeClearsTheTribulation(t *testing.T) {
	store := baiguWiki(t)
	r, err := Stage(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	before, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	for i, skill := range []string{"reading", "listening", "writing"} {
		if d, _ := r.Baigu.Round(); r.Baigu.Disguise != i || d.Skill != skill {
			t.Fatalf("disguise %d tests %s, want %s", r.Baigu.Disguise, d.Skill, skill)
		}
		if err := r.BaiguChoose(shownAt(r.Baigu, true)); err != nil {
			t.Fatal(err)
		}
		if !r.Baigu.Seen(i) || r.Result != nil {
			t.Fatalf("disguise %d: seen %v, result %v", i, r.Baigu.Seen(i), r.Result)
		}
		if err := r.BaiguNext(); err != nil {
			t.Fatal(err)
		}
	}
	res := r.Result
	if r.Baigu.Phase != BaiguWon || res == nil || !res.Won || res.Cleared != 20 || res.Err != nil {
		t.Fatalf("after all three: phase %d, result %+v", r.Baigu.Phase, res)
	}
	if res.Paid.Earned != (wiki.Wallet{Tongqian: BaiguPay, Yuanbao: 1}) || res.Paid.Wallet.Tongqian != before.Tongqian+BaiguPay {
		t.Errorf("paid %+v, want a boss's pay", res.Paid)
	}
	if cleared, err := store.ClearedStages(); err != nil || cleared[20] == "" {
		t.Error("stage 20 not recorded as cleared")
	}
	if err := r.BaiguChoose(0); err != errOver {
		t.Errorf("answered after the win: %v", err)
	}
	if err := r.Leave(); err != nil {
		t.Errorf("leaving after the win: %v", err)
	}
}

// missAll writes a session missing every card, as this week's.
func missAll(t *testing.T, store *wiki.Store) int {
	t.Helper()
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	sess := model.Session{StartedAt: time.Now(), EndedAt: time.Now(), Type: "review"}
	for _, c := range cards {
		sess.Items = append(sess.Items, model.SessionItem{CardID: c.ID})
	}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	return len(cards)
}

func TestTheInnerDemonWakesOnTheWeeksMisses(t *testing.T) {
	store := testWiki(t, 0, 0)
	if _, err := InnerDemon(store, "", seeded()); err == nil {
		t.Fatal("the Inner Demon fought with nothing missed")
	}
	store = testWiki(t, journey.InnerDemonWakes, 0)
	n := missAll(t, store)
	r, err := InnerDemon(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if !r.For.Inner || r.For.Road || !r.Boss() || r.Phase != "" || r.Battle.Enemy.Chinese != "心魔" || len(r.cards) != n {
		t.Fatalf("inner demon: %+v with %d cards, want %d", r.For, len(r.cards), n)
	}
	wounds := placeOf(t, store).Wounds
	for i, ingots := range []int{1, 0} {
		r, err := InnerDemon(store, "", seeded())
		if err != nil {
			t.Fatal(err)
		}
		if fightOut(t, r, true); !r.Result.Won || r.Result.Paid.Earned.Yuanbao != ingots {
			t.Errorf("win %d: %+v, want %d ingots", i+1, r.Result, ingots)
		}
	}
	if r, err = InnerDemon(store, "", seeded()); err != nil {
		t.Fatal(err)
	}
	if fightOut(t, r, false); r.Result.Won || r.Result.Fell {
		t.Errorf("a loss at camp: %+v, want no fall to town", r.Result)
	}
	if placeOf(t, store).Wounds != wounds {
		t.Errorf("camp fights left wounds %d, were %d", placeOf(t, store).Wounds, wounds)
	}
}

func TestANightmareBringsBackABeatenBoss(t *testing.T) {
	if _, err := Nightmare(testWiki(t, 0, 0), "", seeded()); err == nil {
		t.Fatal("a nightmare before any boss is beaten")
	}
	store := testWiki(t, 4, 8) // stage 8's boss beaten
	boss := NightmareBoss(store, journey.Counts{}, map[int]string{8: "x"})
	if boss == nil {
		t.Fatal("no nightmare boss after a boss's stage")
	}
	r, err := Nightmare(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if r.For.Nightmare != boss.Name || r.For.Road || !r.Boss() || r.Battle.Enemy.Chinese != boss.Name {
		t.Fatalf("nightmare: %+v against %s, want %s", r.For, r.Battle.Enemy.Chinese, boss.Name)
	}
	if fightOut(t, r, true); !r.Result.Won || r.Result.Paid.Earned.Yuanbao != 1 {
		t.Errorf("the first nightmare win: %+v, want an ingot", r.Result)
	}
}

// A nightmare asks the words being studied, as on the Mac, not words the
// learner hasn't met yet (#438).
func TestANightmareAsksOnlyWordsBeingStudied(t *testing.T) {
	store := testWiki(t, 20, 8) // 20 studied words, the last four new
	set := wiki.DefaultSettings()
	set.NewWords = 0 // so none of the four joins today
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	r, err := Nightmare(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.cards) == 0 {
		t.Fatal("a nightmare with no words")
	}
	for _, c := range r.cards {
		if i := int([]rune(c.Chinese)[0] - 0x4E00); i >= 20 {
			t.Errorf("the nightmare asks %s, a word not yet studied", c.Chinese)
		}
	}
}

// A win over the White Bone Demon that can't be saved pays nothing, so
// winning again (her stage is still open) pays her once, not twice.
func TestAWinOverTheWhiteBoneDemonThatCantBeSavedPaysOnce(t *testing.T) {
	store := baiguWiki(t)
	r, err := Stage(store, "", seeded())
	if err != nil {
		t.Fatal(err)
	}
	stage := *r.For.Stage
	before, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	dir := store.Progress
	if dir == "" {
		dir = store.Dir
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER full BEFORE INSERT ON docs WHEN NEW.body LIKE '%` + journey.BaiguDemon + `%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := WinBaigu(store, stage); err == nil {
		t.Fatal("a win that couldn't be saved said it was")
	}
	if w, err := store.Wallet(); err != nil || w != before {
		t.Errorf("a win that couldn't be saved paid: %+v, was %+v (%v)", w, before, err)
	}
	if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
		t.Fatal(err)
	}
	paid, err := WinBaigu(store, stage)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Earned.Yuanbao != 1 || paid.Earned.Tongqian < BaiguPay || paid.Wallet.Yuanbao != before.Yuanbao+1 {
		t.Errorf("won again: %+v, want her pay once (from %+v)", paid, before)
	}
	if again, err := WinBaigu(store, stage); err != nil || again.Earned != (wiki.Wallet{}) {
		t.Errorf("a stage already cleared paid again: %+v %v", again, err)
	}
}
