package mobile

import (
	"database/sql"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// townCore is a journey at tribulation 12, which reaches Chang'an, with
// copper in the purse.
func townCore(t *testing.T, copper int) *Core {
	t.Helper()
	c := openCore(t)
	if err := c.ReachStage(12); err != nil {
		t.Fatal(err)
	}
	if err := c.store.Earn(wiki.Wallet{Tongqian: copper}); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTownsAreReachedByTheRoad(t *testing.T) {
	c := openCore(t)
	towns := decode[[]townEntry](t)(c.Towns())
	if len(towns) != len(journey.Towns()) || towns[0].ID != "changan" || towns[0].Reached {
		t.Fatalf("a new pilgrim's towns %+v", towns[0])
	}
	if _, err := c.Town("changan"); err == nil || !strings.Contains(err.Error(), "further down the road") {
		t.Errorf("an unreached town opened: %v", err)
	}
	c = townCore(t, 0)
	if towns := decode[[]townEntry](t)(c.Towns()); !towns[0].Reached || !towns[2].Reached || towns[3].Reached {
		t.Errorf("at tribulation 12: %+v %+v", towns[2], towns[3])
	}
	tv := decode[townView](t)(c.Town("changan"))
	if tv.Name != "长安" || len(tv.Quests) == 0 || tv.Prices.Inn == 0 || tv.Food != journey.StartFood {
		t.Errorf("town %+v", tv)
	}
}

func TestTheInnAndTheStoreOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	note := decode[map[string]string](t)(c.TownDo("changan", "rest"))["note"]
	if !strings.Contains(note, "A room here is") {
		t.Errorf("resting with no copper: %q", note)
	}
	if _, err := c.TownDo("changan", "dance"); err == nil {
		t.Error("an unknown service")
	}
	c = townCore(t, 500)
	p := decode[purchaseView](t)(c.OpenPurchase("changan", false))
	if p.Item != "斋饭" || len(p.Choices) != 4 || !strings.Contains(p.Asked, "___") {
		t.Fatalf("purchase %+v", p)
	}
	wrong := "条"
	for _, m := range p.Choices {
		if m != "包" {
			wrong = m
		}
	}
	got := decode[map[string]any](t)(c.Purchase("changan", wrong))
	if got["correct"] != false || got["sold"] != true || got["right"] != "包" || !strings.Contains(got["laugh"].(string), "斋饭论包") {
		t.Errorf("a wrong measure word %+v", got)
	}
	if _, err := c.Purchase("changan", "包"); err == nil {
		t.Error("bought twice from one request")
	}
	tv := decode[townView](t)(c.Town("changan"))
	if tv.Food != journey.StartFood+journey.FoodBundle || tv.Tongqian != 500-tv.Prices.Food*120/100 {
		t.Errorf("after buying: food %d, purse %d", tv.Food, tv.Tongqian)
	}
}

func TestAShortPurseBuysNothingOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	p := decode[purchaseView](t)(c.OpenPurchase("changan", false))
	right := "包"
	if !slices.Contains(p.Choices, right) {
		t.Fatalf("no 包 among %v", p.Choices)
	}
	got := decode[map[string]any](t)(c.Purchase("changan", right))
	if got["correct"] != true || got["sold"] != false || !strings.Contains(got["note"].(string), "not enough") {
		t.Errorf("a right measure word with an empty purse %+v", got)
	}
}

func TestAReadingRequestOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	q := decode[questView](t)(c.OpenQuest("changan", "changan-baker"))
	if q.Kind != "read" || len(q.Choices) == 0 || q.English != "" || q.Closed != "" {
		t.Fatalf("quest %+v", q)
	}
	right := journey.Towns()[0].Quests[0].Choices[0]
	got := decode[map[string]any](t)(c.AnswerQuest("changan", "changan-baker", right))
	if got["correct"] != true || got["pay"].(float64) != 20 || got["english"] == "" {
		t.Errorf("answer %+v", got)
	}
	if q := decode[questView](t)(c.OpenQuest("changan", "changan-baker")); q.Status != "done" || q.Closed == "" {
		t.Errorf("a done request %+v", q)
	}
	if _, err := c.AnswerQuest("changan", "changan-baker", right); err == nil {
		t.Error("a done request paid twice")
	}
}

func TestAlmsRiddlesAndTheStoneOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	a := decode[map[string]any](t)(c.OpenAlms("changan"))
	if a["text"] == "" || len(a["choices"].([]any)) != 3 {
		t.Fatalf("alms %+v", a)
	}
	asked := decode[map[string]any](t)(c.AskAlms("changan", 0))
	if _, ok := asked["right"]; !ok || len(asked["choicesEnglish"].([]any)) != 3 {
		t.Errorf("asked %+v", asked)
	}
	if again := decode[map[string]any](t)(c.OpenAlms("changan")); !strings.Contains(again["note"].(string), "tomorrow") {
		t.Errorf("alms twice: %+v", again)
	}

	r := decode[riddleView](t)(c.OpenRiddle("changan"))
	if r.Riddle == "" || r.TriesLeft != journey.RiddleTries {
		t.Fatalf("riddle %+v", r)
	}
	for i := range journey.RiddleTries {
		r = decode[riddleView](t)(c.GuessRiddle("changan", "?"))
		if r.Over != (i == journey.RiddleTries-1) {
			t.Errorf("guess %d: %+v", i, r)
		}
	}
	if r.Solved || r.Answer == "" || r.Explain == "" {
		t.Errorf("given up %+v", r)
	}
	if r = decode[riddleView](t)(c.OpenRiddle("changan")); r.Note == "" {
		t.Errorf("a second riddle today %+v", r)
	}

	tw := journey.Towns()[0]
	if tw.Stone == nil {
		t.Skip("Chang'an has no stone")
	}
	s := decode[stoneView](t)(c.Stone("changan", true))
	if !s.Hinted || s.Pinyin == "" || s.Open {
		t.Fatalf("stone %+v", s)
	}
	if s = decode[stoneView](t)(c.OpenStone("changan", "不对")); s.Open {
		t.Error("a wrong idiom opened it")
	}
	if s = decode[stoneView](t)(c.OpenStone("changan", tw.Stone.Idiom)); !s.Open || !strings.Contains(s.Reward, "铜钱") {
		t.Errorf("opened %+v", s)
	}
}

func TestTheGateStampsThePapersOnThePhone(t *testing.T) {
	g := journey.Gates()[0]
	c := openCore(t)
	var stage int
	for _, x := range journey.Towns() {
		if x.ID == g.Town {
			stage = x.Stage
		}
	}
	if err := c.ReachStage(stage); err != nil {
		t.Fatal(err)
	}
	v := decode[gateView](t)(c.OpenGate(g.Town))
	if v.Number != 1 || v.Ask == "" || v.English != "" {
		t.Fatalf("gate %+v", v)
	}
	v = decode[gateView](t)(c.AnswerGate(g.Town, "我不知道"))
	v = decode[gateView](t)(c.AnswerGate(g.Town, "我不知道"))
	if !v.Missed || v.English == "" || v.Sample == "" {
		t.Errorf("two misses %+v", v)
	}
	for range g.Questions {
		v = decode[gateView](t)(c.AnswerGate(g.Town, v.Sample))
		if !v.Stamped {
			v = decode[gateView](t)(c.AnswerGate(g.Town, "?"))
			v = decode[gateView](t)(c.AnswerGate(g.Town, "?"))
		}
	}
	if !v.Stamped || v.Pay != journey.StampPay {
		t.Fatalf("after four answers %+v", v)
	}
	seals := decode[[]sealView](t)(c.Passport())
	if !seals[0].Stamped || seals[0].Town != g.Town {
		t.Errorf("passport %+v", seals[0])
	}
	if _, err := c.OpenGate(g.Town); err == nil {
		t.Error("a stamped gate asks again")
	}
}

func TestTownTalksGoThroughTheServer(t *testing.T) {
	c := townCore(t, 100)
	if _, err := c.StartHaggle("", "", "changan"); err == nil || !strings.Contains(err.Error(), "sign in") {
		t.Errorf("signed out: %v", err)
	}
	if _, err := c.StartErrand("", "", "changan"); err == nil {
		t.Error("an errand started signed out")
	}
	if taken, _ := c.store.ErrandTaken("changan", time.Now()); taken { //nolint:errcheck // test
		t.Error("a signed-out errand spent the day's")
	}
	srv := claudetest.New(t, "那就二十个吧。\nEN: Then twenty.\nPRICE: 20")
	h := decode[haggleView](t)(c.StartHaggle(srv.URL, "tok", "changan"))
	if h.Price == 0 || len(h.Lines) != 1 || h.RoundsLeft != 5 {
		t.Fatalf("haggle %+v", h)
	}
	h = decode[haggleView](t)(c.HaggleSay(srv.URL, "tok", "changan", "我们是出家人，便宜一点儿吧。"))
	if h.Price != 20 || len(h.Lines) != 3 || h.Lines[2].English != "Then twenty." || h.RoundsLeft != 4 {
		t.Errorf("after a round %+v", h)
	}
	srv.Refuse(http.StatusTooManyRequests)
	if _, err := c.HaggleSay(srv.URL, "tok", "changan", "再便宜一点儿！"); err == nil || !strings.Contains(err.Error(), "Claude limit") {
		t.Errorf("over the cap: %v", err)
	}
	h = decode[haggleView](t)(c.HaggleBuy("changan"))
	if !h.Bought || h.RoundsLeft != 4 || !strings.Contains(h.Note, "Bought") {
		t.Errorf("bought %+v", h)
	}
}

func TestAnErrandAndARumourThroughTheServer(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	e := decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan"))
	if e.Name == "" || len(e.Points) == 0 || len(e.Lines) != 1 || e.TurnsLeft != journey.ErrandTurns {
		t.Fatalf("errand %+v", e)
	}
	var ids []string
	for _, p := range e.Points {
		ids = append(ids, p.ID)
	}
	srv = claudetest.New(t, "好的！\nEN: Fine!\nDONE: "+strings.Join(ids, ", "))
	e = decode[errandView](t)(c.ErrandSay(srv.URL, "tok", "changan", "我们要……"))
	if !e.Finished || !e.Over || !e.Points[0].Done || len(e.Lines) != 3 {
		t.Errorf("errand done %+v", e)
	}
	if w, _ := c.store.Wallet(); w.Tongqian != e.Reward { //nolint:errcheck // test
		t.Errorf("paid %d, reward %d", w.Tongqian, e.Reward)
	}
	if again := decode[map[string]any](t)(c.StartErrand(srv.URL, "tok", "changan")); again["note"] == nil {
		t.Errorf("a second errand today %+v", again)
	}

	srv = claudetest.New(t, "我一直在家。\nEN: I was at home all along.")
	r := decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan"))
	if len(r.Villagers) != 3 || r.QuestionsLeft != journey.MysteryQuestions || r.Verdict != nil {
		t.Fatalf("rumour %+v", r)
	}
	r = decode[rumourView](t)(c.AskVillager(srv.URL, "tok", "changan", 1, "你昨天在哪儿？"))
	if x := r.Villagers[1].Talks; len(x) != 1 || x[0].Answer != "我一直在家。" || r.QuestionsLeft != journey.MysteryQuestions-1 {
		t.Errorf("asked %+v", r.Villagers[1])
	}
	r = decode[rumourView](t)(c.Accuse("changan", 0))
	if r.Verdict == nil || r.Verdict.Accused != r.Villagers[0].Name || r.Verdict.Flaw == "" {
		t.Errorf("verdict %+v", r.Verdict)
	}
	if again := decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan")); again.Note == "" {
		t.Errorf("a second rumour today %+v", again)
	}
}

func TestGlossGivesPinyinForKnownWords(t *testing.T) {
	c := openCore(t)
	toks := decode[[]token](t)(c.Gloss("我有一本书。"))
	for _, tok := range toks {
		if tok.Text == "书" && tok.Pinyin == "shū" && tok.English == "book" {
			return
		}
	}
	t.Errorf("书 not glossed: %+v", toks)
}

func TestTheUnmaskedDemonIsFoughtOnce(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan"))
	if _, err := c.FightUnmasked("changan"); err == nil {
		t.Error("a fight before anyone is unmasked")
	}
	r := decode[rumourView](t)(c.Accuse("changan", c.visit.rumour.Demon))
	if r.Verdict == nil || !r.Verdict.Right || r.Verdict.Foe == "" {
		t.Fatalf("verdict %+v", r.Verdict)
	}
	restore := spoilSettings(t, c)
	if _, err := c.FightUnmasked("changan"); err == nil {
		t.Fatal("a battle started without settings to read")
	}
	restore()
	if again := c.visit.rumour.Foe; again == nil || again.Name != r.Verdict.Foe {
		t.Fatalf("after a battle that didn't start, the demon is %+v", again)
	}
	b := must[battleState](t)(c.FightUnmasked("changan"))
	if b.Foe.Name != r.Verdict.Foe {
		t.Errorf("fought %q, unmasked %q", b.Foe.Name, r.Verdict.Foe)
	}
	if _, err := c.FightUnmasked("changan"); err == nil {
		t.Error("the demon fought twice")
	}
}

// spoilSettings makes the settings unreadable, so no battle can start,
// until the returned function removes them.
func spoilSettings(t *testing.T, c *Core) (restore func()) {
	t.Helper()
	run := onProgress(t, c)
	run(`INSERT OR REPLACE INTO docs (name, body, updated) VALUES ('settings.yaml', '[', '2026-12-03T00:00:00Z')`)
	return func() { run(`DELETE FROM docs WHERE name = 'settings.yaml'`) }
}

// failSaves makes every save of the progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, c *Core) (restore func()) {
	t.Helper()
	run := onProgress(t, c)
	run(`CREATE TRIGGER full BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full`) }
}

// onProgress runs SQL on the progress behind the engine's back.
func onProgress(t *testing.T, c *Core) (run func(sql string)) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(c.store.Progress, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	return func(q string) {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWhatATownCouldntSaveCanBeTriedAgain(t *testing.T) {
	c := townCore(t, 500)
	if err := c.ReachStage(26); err != nil {
		t.Fatal(err)
	}
	g := decode[gateView](t)(c.OpenGate("baoxiang"))
	gate := c.visit.gate
	for _, q := range gate.Questions[:g.Of-1] {
		decode[gateView](t)(c.AnswerGate("baoxiang", q.Sample()))
	}
	last := gate.Questions[g.Of-1].Sample()
	restore := failSaves(t, c)
	if _, err := c.AnswerGate("baoxiang", last); err == nil {
		t.Fatal("a seal that couldn't be saved")
	}
	restore()
	if got := decode[gateView](t)(c.AnswerGate("baoxiang", last)); !got.Stamped || got.Pay != journey.StampPay {
		t.Errorf("the last answer given again: %+v", got)
	}

	p := decode[purchaseView](t)(c.OpenPurchase("changan", false))
	restore = failSaves(t, c)
	if _, err := c.Purchase("changan", p.Choices[0]); err == nil {
		t.Fatal("a purchase that couldn't be saved")
	}
	restore()
	if _, err := c.Purchase("changan", p.Choices[0]); err != nil {
		t.Errorf("buying again: %v", err)
	}

	decode[map[string]any](t)(c.OpenAlms("changan"))
	restore = failSaves(t, c)
	if _, err := c.AskAlms("changan", 0); err == nil {
		t.Fatal("alms that couldn't be saved")
	}
	restore()
	if _, err := c.AskAlms("changan", 0); err != nil {
		t.Errorf("asking again: %v", err)
	}
}

// Opening the riddle again keeps the wrong guesses already made (#481).
func TestAReopenedRiddleOnThePhoneKeepsItsMisses(t *testing.T) {
	c := townCore(t, 0)
	decode[riddleView](t)(c.OpenRiddle("changan"))
	for range journey.RiddleTries - 1 {
		decode[riddleView](t)(c.GuessRiddle("changan", "?"))
	}
	r := decode[riddleView](t)(c.OpenRiddle("changan"))
	if r.TriesLeft != 1 {
		t.Fatalf("reopened with %d tries left", r.TriesLeft)
	}
	if r = decode[riddleView](t)(c.GuessRiddle("changan", "?")); !r.Over || r.Solved {
		t.Errorf("the last miss didn't end it: %+v", r)
	}
}

// A sack paid for whose gazette entry can't be saved is still shown bought,
// with the deed's error in its note, not as a purchase that failed (#595).
func TestASackBoughtWhoseDeedFailsIsShownBought(t *testing.T) {
	c := townCore(t, 100)
	srv := claudetest.New(t, "那就二十个吧。\nEN: Then twenty.\nPRICE: 20")
	decode[haggleView](t)(c.StartHaggle(srv.URL, "tok", "changan"))
	run := onProgress(t, c)
	run(`CREATE TRIGGER deeds BEFORE UPDATE ON docs WHEN NEW.name = 'journey.yaml' AND NEW.body LIKE '%deeds%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	h := decode[haggleView](t)(c.HaggleBuy("changan"))
	run(`DROP TRIGGER deeds`)
	if !h.Bought || !strings.Contains(h.Note, "Bought") || !strings.Contains(h.Note, "disk full") {
		t.Errorf("a sack bought whose deed failed: %+v", h)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian >= 100 {
		t.Errorf("the sack wasn't paid for: %+v %v", w, err)
	}
}

// An accusation whose deed can't be saved isn't settled at all: no
// bounty, and the accusation to make again, verdict, bounty and foe.
func TestAnAccusationWhoseDeedFailsCanBeMadeAgain(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan"))
	run := onProgress(t, c)
	run(`CREATE TRIGGER deeds BEFORE UPDATE ON docs WHEN NEW.name = 'journey.yaml' AND NEW.body LIKE '%deeds%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	if _, err := c.Accuse("changan", c.visit.rumour.Demon); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("a right accusation whose deed failed: %v", err)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != 0 {
		t.Errorf("purse %+v (%v), want no bounty for an accusation not saved", w, err)
	}
	run(`DROP TRIGGER deeds`)
	r := decode[rumourView](t)(c.Accuse("changan", c.visit.rumour.Demon))
	if r.Verdict == nil || !r.Verdict.Right || r.Verdict.Foe == "" || r.Verdict.Unsaved != "" {
		t.Fatalf("accused again: %+v", r.Verdict)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != journey.MysteryBounty {
		t.Errorf("purse %+v (%v), want the bounty paid", w, err)
	}
	must[battleState](t)(c.FightUnmasked("changan"))
}

// A request that isn't answered with a choice, and a negative number of
// due cards, are refused, not a panic that closes the app (#623).
func TestBadCallsIntoTheCoreAreRefused(t *testing.T) {
	c := townCore(t, 0)
	asked := 0
	for _, q := range journey.Towns()[0].Quests {
		if !q.Hunting() && !q.Writing() {
			continue
		}
		asked++
		if _, err := c.AnswerQuest("changan", q.ID, "包"); err == nil || !strings.Contains(err.Error(), "choice") {
			t.Errorf("%s answered with a choice: %v", q.ID, err)
		}
	}
	if asked == 0 {
		t.Fatal("no hunt or writing request in Chang'an to ask")
	}
	if got := decode[[]card](t)(c.DueCards(-1)); len(got) != 0 {
		t.Errorf("DueCards(-1) = %v, want none", got)
	}
}

// An errand's reward and the party's spirits are one write: a save that
// would fail after the reward has nothing left to fail, so the errand ends
// with the last reply and the reward, and nothing unsaved (#621).
func TestAFinishedErrandSavesItsRewardAndSpiritsTogether(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	e := decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan"))
	var ids []string
	for _, p := range e.Points {
		ids = append(ids, p.ID)
	}
	run := onProgress(t, c)
	run(`CREATE TABLE writes (n)`) // the first write goes through; any write after it fails
	run(`CREATE TRIGGER spirits BEFORE UPDATE ON docs WHEN NEW.name LIKE '%journey%' BEGIN
		SELECT RAISE(ABORT, 'disk full') WHERE (SELECT count(*) FROM writes) > 0;
		INSERT INTO writes VALUES (1); END`)
	srv = claudetest.New(t, "好的！\nEN: Fine!\nDONE: "+strings.Join(ids, ", "))
	e = decode[errandView](t)(c.ErrandSay(srv.URL, "tok", "changan", "我们要……"))
	run(`DROP TRIGGER spirits`)
	if !e.Finished || len(e.Lines) != 3 || e.Unsaved != "" {
		t.Fatalf("a finished errand: %+v", e)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != e.Reward {
		t.Errorf("purse %+v (%v), want the reward %d paid", w, err, e.Reward)
	}
}

// An errand's reward that fails to save on the last turn is paid by the
// next thing said, and reopening the errand carries on with it (#484).
func TestAnErrandRewardThatFailedToSaveIsPaidOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	e := decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan"))
	var ids []string
	for _, p := range e.Points {
		ids = append(ids, p.ID)
	}
	c.visit.errand.Turns = journey.ErrandTurns - 1
	restore := failSaves(t, c)
	srv = claudetest.New(t, "好的！\nEN: Fine!\nDONE: "+strings.Join(ids, ", "))
	if _, err := c.ErrandSay(srv.URL, "tok", "changan", "我们要……"); err == nil {
		t.Fatal("a reward that wasn't saved said nothing")
	}
	restore()
	if e = decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan")); e.Over || e.Finished {
		t.Fatalf("reopened an owed errand as over: %+v", e)
	}
	e = decode[errandView](t)(c.ErrandSay(srv.URL, "tok", "changan", "谢谢"))
	if w, err := c.store.Wallet(); err != nil || !e.Finished || w.Tongqian != e.Reward {
		t.Errorf("tried again: finished %v, purse %+v %v", e.Finished, w, err)
	}
}
