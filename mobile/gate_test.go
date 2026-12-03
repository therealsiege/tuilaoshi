package mobile

import (
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// beforeTheLair is the first region with its first three tribulations
// won and its lair open to fight, the pilgrim standing just east of it.
func beforeTheLair(t *testing.T) *Core {
	t.Helper()
	fixRolls(t, never, never)
	old := gateRand
	gateRand = func() *rand.Rand { return rand.New(rand.NewSource(1)) }
	t.Cleanup(func() { gateRand = old })
	c, _ := openRoad(t)
	for n := 1; n <= 3; n++ {
		if err := c.store.RecordStageCleared(n, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	c.forgetRoad()
	if _, err := c.Road(); err != nil {
		t.Fatal(err)
	}
	w := c.walk
	stages := journey.Stages(w.Counts, w.Cleared)
	w.Stage = &stages[w.Region.Region.To-1]
	w.Stage.Status = journey.StageOpen // as if enough were learned
	lair := w.Region.Lair()
	w.Pos = journey.Point{X: lair.X + 1, Y: lair.Y}
	if w.Region.At(w.Pos) == journey.TileBlock {
		t.Fatalf("no road east of the lair at %v", lair)
	}
	return c
}

// inOrder is the shown tiles' positions that lay the round's sentence.
func inOrder(c *Core) []int {
	var out []int
	for w := range c.gate.Sentence().Words {
		out = append(out, slices.Index(c.gate.Tiles, w))
	}
	return out
}

func TestTheLairsGrammarGateIsLaidInTiles(t *testing.T) {
	c := beforeTheLair(t)
	o := step(t, c, -1, 0)
	g := o.Gate
	if o.Kind != "tribulation" || g == nil || g.Pattern == "" || g.Explain == "" || len(g.Examples) == 0 || g.Rounds != 5 || g.Typed || len(g.Tiles) < 2 || g.English == "" {
		t.Fatalf("walking into the lair: %+v %+v", o, g)
	}
	if _, err := c.Step(-1, 0); err == nil {
		t.Error("a step with the gate open")
	}
	if g = must[*roadGate](t)(c.LayTile(0)); g.Laid != "more" || !g.Tiles[0].Laid || g.Built != g.Tiles[0].Word {
		t.Errorf("one tile laid: %+v", g)
	}
	if g = must[*roadGate](t)(c.UndoTile()); g.Tiles[0].Laid || g.Built != "" {
		t.Errorf("undone: %+v", g)
	}
	wrong := inOrder(c)
	wrong[0], wrong[1] = wrong[1], wrong[0]
	for _, p := range wrong {
		g = must[*roadGate](t)(c.LayTile(p))
	}
	if g.Laid != "wrong" || g.Round != 0 || !strings.HasPrefix(g.Note, "不对") {
		t.Errorf("out of order: %+v", g)
	}
	for round := 0; round < 5; round++ {
		for _, p := range inOrder(c) {
			g = must[*roadGate](t)(c.LayTile(p))
		}
		if g.Laid != "right" || g.Round != round+1 || !strings.HasPrefix(g.Note, "对！") {
			t.Fatalf("round %d laid right: %+v", round, g)
		}
	}
	if !g.Passed || len(g.Tiles) != 0 {
		t.Fatalf("five sentences laid: %+v", g)
	}
	if on := must[stepOutcome](t)(c.WalkOn()); !strings.HasPrefix(on.Text, "The gate stands open") {
		t.Errorf("walking on from the gate: %+v", on)
	}
	if rm := must[roadMap](t)(c.Road()); rm.Gate == nil || !rm.Gate.Passed {
		t.Errorf("the gate on the road: %+v", rm.Gate)
	}
}

func TestAGateCanBeLeftAndCheckedForThePattern(t *testing.T) {
	c := beforeTheLair(t)
	if _, err := c.Gate(); err == nil {
		t.Error("a gate with none open")
	}
	if _, err := c.CheckSentence("我把书放在桌子上。"); err == nil {
		t.Error("a sentence checked with no gate open")
	}
	step(t, c, -1, 0)
	g := must[*roadGate](t)(c.Gate())
	check := must[sentenceCheck](t)(c.CheckSentence("我很好。"))
	if check.Uses || !strings.Contains(check.Note, g.Pattern) || !strings.Contains(check.Task, g.Pattern) || check.Criteria == "" {
		t.Errorf("a sentence without %s: %+v", g.Pattern, check)
	}
	if on := must[stepOutcome](t)(c.WalkOn()); on.Text != "The grammar gate waits before the lair." {
		t.Errorf("leaving the gate: %+v", on)
	}
	if rm := must[roadMap](t)(c.Road()); rm.Gate == nil || rm.Gate.Passed {
		t.Errorf("a gate left unpassed: %+v", rm.Gate)
	}
}

// typedRound is the lair's gate opened signed in, its four tile rounds laid.
func typedRound(t *testing.T) *Core {
	t.Helper()
	c := beforeTheLair(t)
	c.SetGrading(true)
	step(t, c, -1, 0)
	var g *roadGate
	for range 4 {
		for _, p := range inOrder(c) {
			g = must[*roadGate](t)(c.LayTile(p))
		}
	}
	if !g.Typed || g.Round != 4 || len(g.Tiles) != 0 {
		t.Fatalf("after four tile rounds: %+v", g)
	}
	return c
}

func TestSignedInTheGateEndsWithASentenceClaudeGrades(t *testing.T) {
	c := typedRound(t)
	srv := claudetest.New(t, "SCORE: 0\nFEEDBACK: 把 needs a verb after the object.", "SCORE: 2\nFEEDBACK: 很好！")
	g := must[*roadGate](t)(c.GateWrite(srv.URL, "tok", "我很好。"))
	if !g.Typed || !strings.Contains(g.Note, g.Pattern) || len(srv.Requests()) != 0 {
		t.Fatalf("a sentence without %s went to Claude: %+v", g.Pattern, g)
	}
	own := c.gate.Examples[0].Chinese // uses the pattern
	if g = must[*roadGate](t)(c.GateWrite(srv.URL, "tok", own)); !g.Typed || g.Passed || g.Note != "Not yet: mend it and send it again." || g.Feedback == "" {
		t.Fatalf("a sentence Claude scored 0: %+v", g)
	}
	if g = must[*roadGate](t)(c.GateWrite(srv.URL, "tok", own)); !g.Passed || !strings.HasPrefix(g.Note, "对！") || g.Feedback != "很好！" {
		t.Fatalf("a sentence Claude passed: %+v", g)
	}
	if body := fmt.Sprint(srv.Requests()[0].Body); !strings.Contains(body, c.gate.Pattern) {
		t.Errorf("graded without the Mac's task: %s", body)
	}
	if rm := must[roadMap](t)(c.Road()); rm.Gate == nil || !rm.Gate.Passed {
		t.Errorf("the gate on the road: %+v", rm.Gate)
	}
}

func TestWithoutClaudeTheTypedRoundIsLaidInTiles(t *testing.T) {
	c := typedRound(t)
	g := must[*roadGate](t)(c.GateWrite("", "", c.gate.Examples[0].Chinese))
	if !g.Typed || !strings.Contains(g.Note, "Lay tiles instead") || !strings.Contains(g.Note, "Sign in") {
		t.Fatalf("signed out: %+v", g)
	}
	if g = must[*roadGate](t)(c.GateTilesInstead()); g.Typed || len(g.Tiles) < 2 || g.English == "" || g.Note != "" {
		t.Fatalf("tiles instead: %+v", g)
	}
	for _, p := range inOrder(c) {
		g = must[*roadGate](t)(c.LayTile(p))
	}
	if !g.Passed {
		t.Errorf("the fifth sentence laid: %+v", g)
	}
}

// The UI tests' hook: a new pilgrim stands by the lair, and one step west
// meets its gate, tiles only when not signed in.
func TestStandAtLairMeetsTheGateInOneStep(t *testing.T) {
	fixRolls(t, never, never)
	wikiDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(wikiDir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range 100 { // enough to know for the lair's tribulation
		page := fmt.Sprintf("---\ntype: character\nlevel: HSK1\n---\n\n# %c\n\n- **Character**: %c\n- **Pinyin**: zì\n- **Meaning**: word %d\n", rune(0x4e00+i), rune(0x4e00+i), i)
		if err := os.WriteFile(filepath.Join(wikiDir, "characters", fmt.Sprintf("c%03d.md", i)), []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, _ := openRoadIn(t, wikiDir, t.TempDir())
	if err := c.StandAtLair(); err != nil {
		t.Fatal(err)
	}
	o := step(t, c, -1, 0)
	if o.Kind != "tribulation" || o.Gate == nil || o.Gate.Passed || o.Gate.Typed || o.Gate.Round != 0 || len(o.Gate.Tiles) < 2 {
		t.Fatalf("one step west of the lair: %+v %+v", o, o.Gate)
	}
}

// A grade that comes after the gate was left for another typed round
// counts for neither: the sentence was written for the first.
func TestALateGradeDoesNotPassAnotherGate(t *testing.T) {
	c := typedRound(t)
	first := c.gate
	srv := claudetest.New(t, "SCORE: 2\nFEEDBACK: 很好！")
	to, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(to)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock() // while Claude reads, another gate's typed round is reached
		other := *first
		c.gate = &other
		c.mu.Unlock()
		proxy.ServeHTTP(w, r)
	}))
	defer slow.Close()
	g := must[*roadGate](t)(c.GateWrite(slow.URL, "tok", first.Examples[0].Chinese))
	if len(srv.Requests()) != 1 || c.gate == first {
		t.Fatalf("%d requests; the gate wasn't changed mid-grade", len(srv.Requests()))
	}
	if g.Passed || !g.Typed || g.Feedback != "" || first.Passed() {
		t.Errorf("the late grade counted: %+v, first passed %v", g, first.Passed())
	}
	if rm := must[roadMap](t)(c.Road()); rm.Gate != nil && rm.Gate.Passed {
		t.Error("the late grade was saved as a passed gate")
	}
}
