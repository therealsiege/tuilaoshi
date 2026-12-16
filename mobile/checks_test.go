package mobile

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/assess"
	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func writeWiki(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func openWiki(t *testing.T, files map[string]string) *Core {
	t.Helper()
	c, err := Open(writeWiki(t, files), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() }) //nolint:errcheck // test
	return c
}

func charPage(ch, py, rad, interval string) string {
	return "---\ntype: character\nlevel: HSK3\nreview_interval: " + interval + "\n---\n\n# " + ch + "\n\n- **Character**: " + ch +
		"\n- **Pinyin**: " + py + "\n- **Meaning**: " + ch + " meaning\n- **Radical**: " + rad + "\n"
}

func TestTheCollectionIsClaimedOnThePhone(t *testing.T) {
	c := openWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "hé", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "hǎi", "氵 water", "1"),
		"characters/huo3.md": charPage("火", "huǒ", "火 fire", "7"),
	})
	if err := c.store.RecordDefeat("熊山君"); err != nil {
		t.Fatal(err)
	}
	col := must[collectionOut](t)(c.Collection())
	if len(col.Tabs) != 2 || col.Tabs[1].Sets[0].ID != "radical-氵" || col.Tabs[1].Sets[1].Members[0].Pinyin != "huǒ" {
		t.Fatalf("collection %+v", col.Tabs)
	}
	met, hidden := 0, 0
	for _, s := range col.Tabs[0].Sets {
		for _, m := range s.Members {
			if m.Got {
				met++
				if m.Chinese != "熊山君" || m.English == "" {
					t.Errorf("the beaten enemy: %+v", m)
				}
			} else if m.Chinese == "" {
				hidden++
			}
		}
	}
	if met != 1 || hidden == 0 {
		t.Errorf("enemies: %d met, %d hidden", met, hidden)
	}
	if out := must[collectionOut](t)(c.ClaimSet(1, "radical-氵")); !out.NoteErr || !strings.Contains(out.Note, "1 more") {
		t.Errorf("an incomplete set: %+v", out.Note)
	}
	out := must[collectionOut](t)(c.ClaimSet(1, "radical-灬"))
	if !out.Paid || !out.Tabs[1].Sets[1].Claimed {
		t.Errorf("claiming fire: %q", out.Note)
	}
	if out := must[collectionOut](t)(c.ClaimSet(1, "radical-灬")); out.Paid || out.Note != "Already claimed." {
		t.Errorf("claimed twice: %q", out.Note)
	}
	if _, err := c.ClaimSet(2, "radical-灬"); err == nil {
		t.Error("no third tab")
	}
}

// A tap claims the set it was on, even when a sync has reordered the
// radical families since the list was shown.
func TestASetIsClaimedByWhatWasTappedNotWhereItWas(t *testing.T) {
	c := openWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "hé", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "hǎi", "氵 water", "1"),
		"characters/huo3.md": charPage("火", "huǒ", "火 fire", "7"),
	})
	fire := must[collectionOut](t)(c.Collection()).Tabs[1].Sets[1]
	for _, p := range [][2]string{{"yan2", "炎"}, {"deng1", "灯"}} { // fire grows past water
		page := filepath.Join(c.store.Dir, "characters", p[0]+".md")
		if err := os.WriteFile(page, []byte(charPage(p[1], p[0], "火 fire", "7")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out := must[collectionOut](t)(c.ClaimSet(1, fire.ID)); !out.Paid {
		t.Errorf("claiming %s: %q", fire.ID, out.Note)
	}
	if out := must[collectionOut](t)(c.ClaimSet(1, "radical-none")); !out.NoteErr || out.Paid {
		t.Errorf("a set that isn't there: %q", out.Note)
	}
}

// A claim paid whose collection can't be read again still says it paid,
// rather than showing only the error (#635).
func TestAClaimPaidSaysSoWhenTheCollectionCantBeReadAgain(t *testing.T) {
	c := openWiki(t, map[string]string{"characters/huo3.md": charPage("火", "huǒ", "火 fire", "7")})
	fire := must[collectionOut](t)(c.Collection()).Tabs[1].Sets[0]
	run := onProgress(t, c)
	for _, on := range []string{"INSERT", "UPDATE"} { // the claim saves; a schedule it can't read follows it
		run(`CREATE TRIGGER spoil_` + on + ` AFTER ` + on + ` ON docs WHEN NEW.name LIKE '%journey%' BEGIN
			INSERT INTO schedules (card_id, review_interval) VALUES ('spoilt', 'not a number'); END`)
	}
	out := must[collectionOut](t)(c.ClaimSet(1, fire.ID))
	run(`DROP TRIGGER spoil_INSERT`)
	run(`DROP TRIGGER spoil_UPDATE`)
	run(`DELETE FROM schedules WHERE card_id = 'spoilt'`)
	if !out.Paid || !out.NoteErr || !strings.Contains(out.Note, "Earth God pays") || !strings.Contains(out.Note, "shown again") || out.Tabs == nil {
		t.Fatalf("a paid claim whose reload failed: %+v", out)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian == 0 {
		t.Errorf("purse %+v (%v), want the reward paid", w, err)
	}
}

func TestTheShrineSellsAndDressesThePilgrim(t *testing.T) {
	c := openWiki(t, map[string]string{})
	if err := c.store.Earn(wiki.Wallet{Tongqian: 100}); err != nil {
		t.Fatal(err)
	}
	sh := must[shrineOut](t)(c.Shrine())
	states := map[string]string{}
	for _, it := range sh.Items {
		states[it.ID] = it.State
	}
	if sh.Tongqian != 100 || states["peach-staff"] != "sale" || states["demon-mirror"] != "later" || states["hide-vest"] != "craft" {
		t.Fatalf("shelf %v purse %d", states, sh.Tongqian)
	}
	damage := sh.Pilgrim.Damage
	sh = must[shrineOut](t)(c.ShrineAct("peach-staff"))
	if sh.NoteErr || !sh.Coins || sh.Tongqian != 20 || sh.Pilgrim.Damage != damage+3 || sh.Pilgrim.Worn[0].Name == "" {
		t.Errorf("bought the staff: %q, purse %d, %+v", sh.Note, sh.Tongqian, sh.Pilgrim)
	}
	if sh = must[shrineOut](t)(c.ShrineAct("talisman")); !sh.NoteErr || !strings.Contains(sh.Note, "more 铜钱") {
		t.Errorf("beyond the purse: %q", sh.Note)
	}
	if _, err := c.ShrineAct("nothing"); err == nil {
		t.Error("an unknown item")
	}
}

func TestTheLevelCheckIsTakenAndSaved(t *testing.T) {
	files := map[string]string{"overview.md": "# Overview\n\n## Current Level Assessment\n_Pending_\n\n## Roadmap\n"}
	for i, ch := range []string{"书", "水", "火", "山"} {
		files["characters/c"+string(rune('0'+i))+".md"] = charPage(ch, "p", "一 one", "1")
	}
	c := openWiki(t, files)
	intro := must[checkOut](t)(c.LevelCheck())
	if len(intro.Skills) != 4 || intro.Skills[0].Levels != "HSK3–3" || intro.Prompt != "" || intro.Marked != -1 {
		t.Fatalf("intro %+v", intro)
	}
	q := must[checkOut](t)(c.StartCheck())
	for i := 0; !q.Finished && i < 50; i++ {
		if q.Chinese == "" || len(q.Choices) < 2 {
			t.Fatalf("question %+v", q)
		}
		q = must[checkOut](t)(c.CheckAnswer(c.tests.check.Question.Correct))
	}
	if !q.Finished || q.Results[0].Label != "HSK3+ (highest in wiki)" || q.SaveError != "" || q.Known != 4 {
		t.Fatalf("results %+v", q)
	}
	if _, err := c.CheckAnswer(0); err == nil {
		t.Error("answered after the end")
	}
	if p, err := c.store.ReadPage("overview.md"); err != nil || !strings.Contains(p.Body, "| Character recognition | HSK3+") {
		t.Errorf("overview.md %v:\n%s", err, p.Body)
	}
	if m := must[checkOut](t)(c.MarkKnown()); m.Marked != 4 {
		t.Errorf("marked %d", m.Marked)
	}
}

func fixMock(t *testing.T) {
	t.Helper()
	old := mockRand
	mockRand = func() *rand.Rand { return rand.New(rand.NewSource(7)) }
	t.Cleanup(func() { mockRand = old })
}

func TestTheMockTestIsSatWithoutVoiceOrServer(t *testing.T) {
	fixMock(t)
	c := openWiki(t, uitest.MockTestPages())
	if m := must[mockOut](t)(c.MockTest()); m.Sitting || len(m.Past) != 0 {
		t.Fatalf("before: %+v", m)
	}
	m := must[mockOut](t)(c.StartMock(4, false, false))
	if !m.Sitting || m.Section != assess.SectionNames[assess.Reading] || m.Seconds != 420 || m.Item == nil {
		t.Fatalf("started %+v", m)
	}
	for i := 0; !m.Done && i < 100; i++ {
		it := c.tests.sitting.Current()
		if it.Kind == assess.Tiles {
			m = must[mockOut](t)(c.MockPlace(0))
			if len(m.Item.Placed) == 1 {
				m = must[mockOut](t)(c.MockUndo())
				if len(m.Item.Placed) != 0 {
					t.Fatal("undo")
				}
			}
			for !m.Done && c.tests.sitting.Current().Kind == assess.Tiles && len(c.tests.sitting.Placed) < len(it.Tiles) {
				m = must[mockOut](t)(c.MockPlace(len(c.tests.sitting.Placed)))
			}
			continue
		}
		if m.Item.Kind == "gap" && len(m.Item.Pinyin) != len(m.Item.Choices) {
			t.Errorf("a gap's choices come with their pinyin: %+v", m.Item)
		}
		m = must[mockOut](t)(c.MockChoose(it.Correct))
	}
	if !m.Done || m.Most != 200 || len(m.Sections) != 3 || !m.Sections[0].Skipped || m.Verdict == "" || len(m.Past) != 1 {
		t.Fatalf("done %+v", m)
	}
	if _, err := c.MockChoose(0); err == nil {
		t.Error("answered after the end")
	}
}

func TestASittingThatCantBeSavedIsTriedAgain(t *testing.T) {
	fixMock(t)
	c := openWiki(t, uitest.MockTestPages())
	save := saveMock
	t.Cleanup(func() { saveMock = save })
	saveMock = func(*wiki.Store, wiki.MockSitting) error { return errors.New("disk full") }
	m := must[mockOut](t)(c.StartMock(4, false, false))
	for i := 0; !m.Done && i < 100; i++ {
		if it := c.tests.sitting.Current(); it.Kind == assess.Tiles {
			m = must[mockOut](t)(c.MockPlace(len(c.tests.sitting.Placed)))
		} else {
			m = must[mockOut](t)(c.MockChoose(it.Correct))
		}
	}
	if !m.Done || m.SaveErr == "" || len(m.Past) != 0 {
		t.Fatalf("a sitting that can't be saved: %+v", m)
	}
	if m = must[mockOut](t)(c.MockTest()); m.SaveErr == "" {
		t.Error("still unsaved, and it doesn't say so")
	}
	saveMock = save
	for range 2 { // and only once
		if m = must[mockOut](t)(c.MockTest()); m.SaveErr != "" || !m.Done || len(m.Past) != 1 {
			t.Errorf("tried again: %+v", m)
		}
	}
}

func TestTheWrittenSentenceUnreachedIsNotCounted(t *testing.T) {
	ungraded(t, "http://127.0.0.1:1")
}

func TestTheWrittenSentenceWithoutAReadableGradeIsNotCounted(t *testing.T) {
	ungraded(t, claudetest.New(t, "").URL)
	ungraded(t, claudetest.New(t, "I can't grade this.").URL)
}

// ungraded sits a mock test whose sentence goes to a server that gives no
// grade.
func ungraded(t *testing.T, server string) {
	t.Helper()
	fixMock(t)
	c := openWiki(t, uitest.MockTestPages())
	m := must[mockOut](t)(c.StartMock(4, true, true))
	if m.Section != assess.SectionNames[assess.Listening] || m.Item.Audio == "" {
		t.Fatalf("listening first when it can be heard: %+v", m)
	}
	for c.tests.sitting.Section != assess.Writing || c.tests.sitting.Current().Kind != assess.Compose {
		s := c.tests.sitting
		if s.Current().Kind == assess.Tiles {
			must[mockOut](t)(c.MockPlace(len(s.Placed)))
		} else {
			must[mockOut](t)(c.MockChoose(s.Current().Correct))
		}
	}
	if _, err := c.MockChoose(0); err == nil {
		t.Error("a sentence is not chosen")
	}
	m = must[mockOut](t)(c.GradeMock(server, "tok", "我推荐这本书。"))
	if !m.Done || !strings.Contains(m.Last, "isn't counted") || m.Sections[assess.Writing].Skipped {
		t.Fatalf("no grade from %s: %+v", server, m)
	}
	if got := c.tests.sitting.Scores[assess.Writing].Max; got != assess.TileItems {
		t.Errorf("writing out of %d: the sentence should leave the marks", got)
	}
}

func TestALevelCheckThatFailedToSaveIsSavedAgain(t *testing.T) {
	c := openWiki(t, uitest.MockTestPages())
	if _, err := c.SaveCheckAgain(); err == nil {
		t.Error("saved a check that wasn't taken")
	}
	page := filepath.Join(c.store.Dir, "overview.md")
	good := []byte("# Overview\n\n## Current Level Assessment\n\n## Roadmap\n")
	if err := os.RemoveAll(page); err != nil {
		t.Fatal(err)
	}
	q := must[checkOut](t)(c.StartCheck())
	for i := 0; !q.Finished && i < 50; i++ {
		q = must[checkOut](t)(c.CheckAnswer(c.tests.check.Question.Correct))
	}
	if !q.Finished || q.SaveError == "" {
		t.Fatalf("a check that can't be saved says so: %+v", q)
	}
	if q = must[checkOut](t)(c.SaveCheckAgain()); q.SaveError == "" {
		t.Error("it still can't be saved")
	}
	if err := os.WriteFile(page, good, 0o644); err != nil {
		t.Fatal(err)
	}
	if q = must[checkOut](t)(c.SaveCheckAgain()); q.SaveError != "" || len(q.Results) == 0 {
		t.Errorf("saved again: %+v", q)
	}
	if p, err := c.store.ReadPage("overview.md"); err != nil || !strings.Contains(p.Body, "| Vocabulary (passive) | HSK4+") {
		t.Errorf("overview.md %v:\n%s", err, p.Body)
	}
}

// Check again on a finished check whose save failed saves it first; while
// it still can't be saved the results stay, with why, rather than being
// thrown away for a fresh check (#829).
func TestCheckAgainSavesAnUnsavedCheckFirst(t *testing.T) {
	c := openWiki(t, uitest.MockTestPages())
	page := filepath.Join(c.store.Dir, "overview.md")
	if err := os.RemoveAll(page); err != nil {
		t.Fatal(err)
	}
	q := must[checkOut](t)(c.StartCheck())
	for i := 0; !q.Finished && i < 50; i++ {
		q = must[checkOut](t)(c.CheckAnswer(c.tests.check.Question.Correct))
	}
	if !q.Finished || q.SaveError == "" {
		t.Fatalf("a check that can't be saved says so: %+v", q)
	}
	if _, err := c.StartCheck(); err == nil {
		t.Error("check again threw away results that weren't saved")
	}
	if ch := c.tests.check; ch == nil || !ch.Done() {
		t.Fatal("the unsaved results are gone")
	}
	if err := os.WriteFile(page, []byte("# Overview\n\n## Current Level Assessment\n\n## Roadmap\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if q = must[checkOut](t)(c.StartCheck()); q.Finished || len(q.Choices) == 0 {
		t.Errorf("a fresh check once the old one saved: %+v", q)
	}
	if p, err := c.store.ReadPage("overview.md"); err != nil || !strings.Contains(p.Body, "| Vocabulary (passive) | HSK4+") {
		t.Errorf("the old results saved first: %v\n%s", err, p.Body)
	}
}
