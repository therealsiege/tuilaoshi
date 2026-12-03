package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The engine calls the app makes that had no test: each one's JSON, by
// the field names the Swift side decodes, and what it does.

// raw is an engine call's JSON, failing the test on an error.
func raw(t *testing.T) func(string, error) string {
	return func(data string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
}

// keys checks that a JSON object has each field the app decodes.
func keys(t *testing.T, data string, want ...string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	for _, k := range want {
		if _, ok := m[k]; !ok {
			t.Errorf("no %q in %s", k, data)
		}
	}
	return m
}

func TestSettingsAreSavedAndReadBack(t *testing.T) {
	c := openCore(t)
	data, err := c.Settings()
	if err != nil {
		t.Fatal(err)
	}
	m := keys(t, data, "speech", "effects", "toneColours", "reviewChunk", "newWords", "difficulty", "scheduler")
	before, err := c.store.Settings()
	if err != nil {
		t.Fatal(err)
	}
	m["newWords"] = float64(before.NewWords + 5)
	changed, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SaveSettings(string(changed)); err != nil {
		t.Fatal(err)
	}
	after, err := c.store.Settings()
	if err != nil || after.NewWords != before.NewWords+5 || after.Encounters != before.Encounters {
		t.Errorf("saved %+v (%v); want new words %d and the Mac's encounters kept", after, err, before.NewWords+5)
	}
}

func TestCampsNumbersHaveTheirFields(t *testing.T) {
	c := openCore(t)
	if data, err := c.Letter(); err != nil || data != "null" {
		t.Errorf("a new pilgrim's letter: %s %v, want null", data, err)
	}
	today, err := Today()
	if err != nil {
		t.Fatal(err)
	}
	if m := keys(t, today, "term", "termEnglish", "termStarts", "tribulations"); m["tribulations"] != float64(len(journey.AllTribulations())) {
		t.Errorf("today %v", m)
	}
	progress, err := c.Progress()
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Week  []map[string]any `json:"week"`
		Ahead []int            `json:"ahead"`
	}
	keys(t, progress, "week", "ahead", "hard", "streak", "characters", "words", "grammar", "readings")
	if err := json.Unmarshal([]byte(progress), &p); err != nil || len(p.Week) != 7 || len(p.Ahead) != 7 {
		t.Errorf("progress %s %v: want seven days back and seven ahead", progress, err)
	}
}

// fakeServer keeps each device's upload and hands the others back, as the
// game's server's /api/sync does, and gives out a pairing code.
type fakeServer struct {
	mu    sync.Mutex
	files map[string]map[string]string
}

func (f *fakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == "POST" && r.URL.Path == "/api/pair":
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "ABC123", "expiresAt": "2026-12-03T00:00:00Z"}) //nolint:errcheck // test
	case r.Method == "GET" && r.URL.Path == "/api/sync":
		type dev struct {
			Device string            `json:"device"`
			Files  map[string]string `json:"files"`
		}
		out := struct {
			Devices []dev `json:"devices"`
		}{Devices: []dev{}}
		for d, fs := range f.files {
			out.Devices = append(out.Devices, dev{d, fs})
		}
		_ = json.NewEncoder(w).Encode(out) //nolint:errcheck // test
	case r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/api/sync/"):
		body, _ := io.ReadAll(r.Body) //nolint:errcheck // test
		var in struct {
			Files map[string]string `json:"files"`
		}
		if err := json.Unmarshal(body, &in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.files[strings.TrimPrefix(r.URL.Path, "/api/sync/")] = in.Files
		_, _ = w.Write([]byte("{}")) //nolint:errcheck // test
	default:
		http.NotFound(w, r)
	}
}

// A review on one phone reaches another through the server.
func TestSyncWithServerCarriesAReviewAcross(t *testing.T) {
	fake := &fakeServer{files: map[string]map[string]string{}}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	if code, err := PairingCode(srv.URL, "tok"); err != nil || code != "ABC123" {
		t.Errorf("pairing code %q %v", code, err)
	}
	wiki := fixtureWiki(t)
	open := func() *Core {
		c, err := Open(wiki, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() }) //nolint:errcheck // test
		return c
	}
	phone, ipad := open(), open()
	if _, err := phone.Review("characters/shu1.md", 2); err != nil {
		t.Fatal(err)
	}
	if err := phone.SyncWithServer(srv.URL, "tok", "phone"); err != nil {
		t.Fatal(err)
	}
	before, err := ipad.DueCount()
	if err != nil || before != 1 {
		t.Fatalf("the iPad before syncing: %d due %v", before, err)
	}
	if err := ipad.SyncWithServer(srv.URL, "tok", "ipad"); err != nil {
		t.Fatal(err)
	}
	if after, err := ipad.DueCount(); err != nil || after != 0 {
		t.Errorf("the iPad after syncing: %d due %v, want the phone's review", after, err)
	}
}

// questOf is the first request of a kind on Chang'an's board.
func questOf(t *testing.T, kind string) journey.SideQuest {
	t.Helper()
	for _, q := range journey.Towns()[0].Quests {
		if q.Kind == kind {
			return q
		}
	}
	t.Fatalf("no %s request in %s", kind, journey.Towns()[0].Name)
	return journey.SideQuest{}
}

func TestAWritingRequestIsGradedAndPaidOnce(t *testing.T) {
	c := townCore(t, 0)
	q := questOf(t, "write")
	if _, err := c.WriteQuest("", "", "changan", q.ID, "我写好了。"); err == nil {
		t.Error("graded signed out")
	}
	srv := claudetest.New(t, "SCORE: 2\nFEEDBACK: 很好。")
	got := keys(t, raw(t)(c.WriteQuest(srv.URL, "tok", "changan", q.ID, "我写好了。")), "score", "feedback", "pay")
	if got["score"] != float64(2) || got["pay"] != float64(q.Pay(2)) {
		t.Errorf("graded %v", got)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != q.Pay(2) {
		t.Errorf("purse %+v %v, want %d", w, err, q.Pay(2))
	}
	if _, err := c.WriteQuest(srv.URL, "tok", "changan", q.ID, "再写一次。"); err == nil {
		t.Error("a request done today was graded again")
	}
}

// Two sends read at the same time: one is paid, and only it says so.
func TestAWritingRequestSentTwiceAtOnceIsPaidOnce(t *testing.T) {
	c := townCore(t, 0)
	q := questOf(t, "write")
	claudeSrv := claudetest.New(t, "SCORE: 2\nFEEDBACK: 很好。")
	var both sync.WaitGroup // neither is answered until both are sent
	both.Add(2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		both.Done()
		both.Wait()
		claudeSrv.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := c.WriteQuest(srv.URL, "tok", "changan", q.ID, "我写好了。")
			errs <- err
		}()
	}
	paid := 0
	for range 2 {
		if err := <-errs; err == nil {
			paid++
		}
	}
	if paid != 1 {
		t.Errorf("%d sends say they were paid, want 1", paid)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != q.Pay(2) {
		t.Errorf("purse %+v %v, want %d", w, err, q.Pay(2))
	}
}

func TestAHuntIsAcceptedThenWaitsForItsSoldiers(t *testing.T) {
	c := townCore(t, 0)
	q := questOf(t, "hunt")
	first := keys(t, raw(t)(c.HuntQuest("changan", q.ID)), "note")
	again := keys(t, raw(t)(c.HuntQuest("changan", q.ID)), "note")
	if first["note"] == "" || again["note"] == first["note"] {
		t.Errorf("accepted %q, then %q: want different notes", first["note"], again["note"])
	}
	if _, err := c.HuntQuest("changan", questOf(t, "write").ID); err == nil {
		t.Error("a writing request taken as a hunt")
	}
}

func TestABurningFoesTimeRunsOut(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, 0), t.TempDir())
	b := must[battleState](t)(c.StartEncounter(journey.SoldiersAt(1)[0].Name))
	hp := b.Player.HP
	b = must[battleState](t)(c.BattleTimeOut())
	if b.Last == nil || b.Last.Correct || b.Player.HP >= hp {
		t.Errorf("time out: last %+v, HP %d from %d", b.Last, b.Player.HP, hp)
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.BattleTimeOut(); err == nil {
		t.Error("a time-out with no battle")
	}
}

func TestTheMockClockEndsASectionAndLeavingSavesNothing(t *testing.T) {
	fixMock(t)
	c := openWiki(t, uitest.MockTestPages())
	if m := must[mockOut](t)(c.MockTick()); m.Sitting {
		t.Errorf("a tick with no paper: %+v", m)
	}
	m := must[mockOut](t)(c.StartMock(4, false, false))
	first := m.Section
	if m = must[mockOut](t)(c.MockTick()); m.Section != first {
		t.Errorf("a tick in time moved on to %q", m.Section)
	}
	c.tests.sitting.Deadline = time.Now().Add(-time.Second)
	if m = must[mockOut](t)(c.MockTick()); m.Section == first {
		t.Errorf("a tick past the deadline stayed in %q", first)
	}
	c.LeaveMock()
	if m = must[mockOut](t)(c.MockTest()); m.Sitting || len(m.Past) != 0 {
		t.Errorf("a paper left before the end: %+v", m)
	}
}

func TestALevelCheckLeftEarlySavesNothing(t *testing.T) {
	c := openWiki(t, uitest.MockTestPages())
	must[checkOut](t)(c.StartCheck())
	must[checkOut](t)(c.CheckAnswer(c.tests.check.Question.Correct))
	c.LeaveCheck()
	if c.tests.check != nil {
		t.Error("the check is still open")
	}
	if _, err := c.CheckAnswer(0); err == nil {
		t.Error("answered a check that was left")
	}
	if done, err := c.store.Assessed(); err != nil || done {
		t.Errorf("a check left early was saved (%v)", err)
	}
}

func TestTheForgeSampleNeedsNoServer(t *testing.T) {
	c := openWiki(t, map[string]string{
		"characters/ming2.md": charPage("明", "míng", "日 sun", "7"),
		"characters/hao3.md":  charPage("好", "hǎo", "女 woman", "7"),
		"characters/lin2.md":  charPage("林", "lín", "木 tree", "7"),
	})
	c.ForgeSample(true)
	data, err := c.StartForge("", "")
	if err != nil {
		t.Fatalf("the sample forge signed out: %v", err)
	}
	keys(t, data, "state")
}

// Each way a Claude call fails is said as the app's Swift says it.
func TestClaudesFailuresAreSaidPlainly(t *testing.T) {
	for err, want := range map[error]string{
		errNotSignedIn:                           "Sign in (Settings) first",
		fmt.Errorf("x: %w", claude.ErrServerCap): "used up",
		claude.ErrSignedOut:                      "Sign out and in again",
		claude.ErrInvitedOnly:                    "invited accounts",
		claude.ErrOffline:                        "You're offline",
		context.DeadlineExceeded:                 "didn't answer in time",
		errors.New("boom"):                       "Couldn't reach Claude",
	} {
		if got := plainly(err); !strings.Contains(got, want) {
			t.Errorf("%v: %q, want %q", err, got, want)
		}
	}
}

// A graded answer's score suggests the rating: wrong or 2 and under is
// again, 3 hard, 4 good, 5 easy.
func TestAGradeSuggestsItsRating(t *testing.T) {
	for _, c := range []struct {
		correct bool
		score   int
		want    int
	}{{false, 5, 0}, {true, 2, 0}, {true, 3, 1}, {true, 4, 2}, {true, 5, 3}} {
		if got := ratingFor(model.DrillResult{Correct: c.correct, Score: c.score}); got != c.want {
			t.Errorf("correct %v score %d: rating %d, want %d", c.correct, c.score, got, c.want)
		}
	}
}

// My progress lists a word missed again and again, and the gazette is the
// clerk's when Claude hasn't written one.
func TestProgressListsTheHardWordsAndTheClerkSetsTheGazette(t *testing.T) {
	c := openCore(t)
	for range wiki.HardWordLapses {
		if _, err := c.Review("characters/shu1.md", 0); err != nil {
			t.Fatal(err)
		}
	}
	var p struct {
		Hard []struct {
			Chinese string `json:"chinese"`
			Pinyin  string `json:"pinyin"`
			Lapses  int    `json:"lapses"`
		} `json:"hard"`
	}
	if err := json.Unmarshal([]byte(raw(t)(c.Progress())), &p); err != nil || len(p.Hard) != 1 || p.Hard[0].Chinese != "书" || p.Hard[0].Pinyin != "shū" || p.Hard[0].Lapses != wiki.HardWordLapses {
		t.Errorf("hard words %+v %v", p.Hard, err)
	}
	g := keys(t, raw(t)(c.Gazette()), "week", "text", "english", "byHand")
	if g["text"] == "" || g["week"] == "" {
		t.Errorf("the clerk's gazette %v", g)
	}
}
