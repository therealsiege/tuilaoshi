package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// audit is shaped like the real AUDIT.md: first verdicts, a re-audit
// section, then fixes, with goldhorn-entrance still off at the end.
const audit = `# Scene stills audit

- baigu-strike: ok
- bajie-hit: repainted, still off: Pigsy's rake has 10 teeth
- redboy-fire: repainted: ok (was: trousers)
- goldhorn-entrance: ok (pilgrims tiny on the far road)
- tiger-defeat: repainted, still off: crown

# Targeted edits

Approved by Clint: the sheets.

Now ok (2): redboy-fire
bajie-hit

Still off (2):
- tiger-defeat, goldhorn-entrance: kept as original

# Fixes

Rake head: a clean head was cut, so bajie-hit was pasted.

Now ok (1):
- tiger-defeat: redone from the original; Wukong's fillet
  gone, and bajie-hit unchanged

Still off (1):
- goldhorn-entrance: kept as original.
`

// artDir makes a clean art folder with a 64×36 still and its prompt for
// each name, the audit above, and a clip already made for those in done.
func artDir(t *testing.T, names []string, done ...string) string {
	t.Helper()
	art := t.TempDir()
	scene := filepath.Join(art, "scene")
	for _, d := range []string{scene, filepath.Join(art, "video")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 64, 36))); err != nil {
		t.Fatal(err)
	}
	write := func(path, s string) {
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range names {
		write(filepath.Join(scene, n+".png"), buf.String())
		write(filepath.Join(scene, n+".txt"), "Picture: a still.\n\nScene: The "+n+" moment.\n\nNever: text.\n")
	}
	write(filepath.Join(scene, "bajie-hit.before.png"), buf.String())
	write(filepath.Join(scene, "AUDIT.md"), audit)
	for _, n := range done {
		write(filepath.Join(art, "video", n+suffix), "old clip")
	}
	return art
}

func TestVerdictsLastWins(t *testing.T) {
	art := artDir(t, nil)
	known := []string{"baigu-strike", "bajie-hit", "redboy-fire", "goldhorn-entrance", "tiger-defeat", "unaudited"}
	got, err := verdicts(filepath.Join(art, "scene", "AUDIT.md"), known)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"baigu-strike": true, "bajie-hit": true, "redboy-fire": true, "goldhorn-entrance": false, "tiger-defeat": true}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("verdicts = %v\nwant       %v", got, want)
	}
}

func TestPlan(t *testing.T) {
	art := artDir(t, []string{"baigu-strike", "bajie-hit", "goldhorn-entrance", "redboy-fire", "unaudited"}, "redboy-fire")
	p, err := makePlan(art, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(p.todo, ",") != "baigu-strike,bajie-hit" {
		t.Errorf("todo = %v", p.todo)
	}
	skipped := strings.Join(p.skipped, "\n")
	for _, s := range []string{"goldhorn-entrance: still off", "redboy-fire: kept", "unaudited: not in AUDIT.md"} {
		if !strings.Contains(skipped, s) {
			t.Errorf("skipped lacks %q:\n%s", s, skipped)
		}
	}
	if strings.Contains(skipped, "before") {
		t.Errorf("a draft was planned: %s", skipped)
	}
	if _, err := makePlan(art, []string{"nope"}); err == nil {
		t.Error("an unknown -only name should be an error")
	}
	if p, err = makePlan(art, []string{"bajie-hit"}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(p.todo, ",") != "bajie-hit" || len(p.skipped) != 0 {
		t.Errorf("-only bajie-hit planned %v, skipped %v", p.todo, p.skipped)
	}
}

func TestPrompt(t *testing.T) {
	art := artDir(t, []string{"baigu-strike"})
	got, err := prompt(filepath.Join(art, "scene", "baigu-strike.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "The baigu-strike moment.") || !strings.HasSuffix(got, style) {
		t.Errorf("prompt = %q", got)
	}
}

// fake is Vercel Blob and Higgsfield in one test server. Clips after the
// first credit are refused the way Higgsfield refuses them.
type fake struct {
	mu       sync.Mutex
	credits  int
	uploads  []string // pathnames
	submits  []string // prompts
	statuses map[string]int
	auth     []string
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	switch {
	case r.Method == http.MethodPut && r.URL.Path == "/blob/":
		p := r.URL.Query().Get("pathname")
		f.uploads = append(f.uploads, p)
		_ = json.NewEncoder(w).Encode(map[string]string{"url": "http://" + r.Host + "/public/" + p}) //nolint:errcheck // test server
	case r.Method == http.MethodPost && r.URL.Path == "/bytedance/seedance-2.5/image-to-video":
		var body struct {
			ImageURL string `json:"image_url"`
			Prompt   string `json:"prompt"`
			Duration int    `json:"duration"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck // test server
		if body.Duration != 10 || !strings.Contains(body.ImageURL, "/public/cut-test/") {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		f.submits = append(f.submits, body.Prompt)
		id := fmt.Sprint(len(f.submits))
		f.statuses[id] = 0
		_ = json.NewEncoder(w).Encode(map[string]string{"request_id": id}) //nolint:errcheck // test server
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/requests/"):
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/requests/"), "/status")
		f.statuses[id]++
		s := map[string]any{"status": "in_progress"}
		if f.statuses[id] > 1 {
			if f.credits == 0 {
				s = map[string]any{"status": "failed", "error": "Your credit balance is too low to complete this request."}
			} else {
				f.credits--
				s = map[string]any{"status": "completed", "video": map[string]string{"url": "http://" + r.Host + "/clips/" + id + ".mp4"}}
			}
		}
		_ = json.NewEncoder(w).Encode(s) //nolint:errcheck // test server
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/clips/"):
		_, _ = w.Write([]byte("mp4 bytes")) //nolint:errcheck // test server
	default:
		http.NotFound(w, r)
	}
}

func testRunner(t *testing.T, art string, f *fake, jobs int) (runner, *bytes.Buffer) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	var out bytes.Buffer
	return runner{
		art: art, folder: "cut-test", jobs: jobs, seconds: 10, out: &out,
		r: remote{
			client: srv.Client(), blobAPI: srv.URL + "/blob", blobToken: "blob-secret",
			api: srv.URL, auth: "Key id:secret", model: "bytedance/seedance-2.5/image-to-video",
			poll: time.Millisecond, timeout: 5 * time.Second,
		},
	}, &out
}

func TestRunSavesClips(t *testing.T) {
	names := []string{"baigu-strike", "bajie-hit", "redboy-fire"}
	art := artDir(t, names)
	f := &fake{credits: 10, statuses: map[string]int{}}
	rn, out := testRunner(t, art, f, 6)
	failed, unstarted := rn.run(names)
	if failed != 0 || len(unstarted) != 0 {
		t.Fatalf("failed %d, unstarted %v:\n%s", failed, unstarted, out)
	}
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(art, "video", n+suffix))
		if err != nil || string(data) != "mp4 bytes" {
			t.Errorf("%s: clip %q, %v", n, data, err)
		}
	}
	sort.Strings(f.uploads)
	if strings.Join(f.uploads, ",") != "cut-test/baigu-strike.jpg,cut-test/bajie-hit.jpg,cut-test/redboy-fire.jpg" {
		t.Errorf("uploads = %v", f.uploads)
	}
	for _, a := range f.auth {
		if a != "Bearer blob-secret" && a != "Key id:secret" && a != "" {
			t.Errorf("unexpected Authorization %q", a)
		}
	}
	if strings.Contains(out.String(), "secret") {
		t.Errorf("a key was printed:\n%s", out)
	}
}

func TestRunStopsWhenCreditRunsOut(t *testing.T) {
	names := []string{"a", "b", "c", "d"}
	art := artDir(t, names)
	f := &fake{credits: 1, statuses: map[string]int{}}
	rn, out := testRunner(t, art, f, 1) // one at a time, so the order is fixed
	failed, unstarted := rn.run(names)
	if failed != 0 {
		t.Errorf("failed = %d, want 0 (credit is not a failure)", failed)
	}
	if strings.Join(unstarted, ",") != "b,c,d" {
		t.Errorf("unstarted = %v, want b,c,d", unstarted)
	}
	if len(f.submits) != 2 {
		t.Errorf("%d clips asked for, want 2 (none after the credit ran out)", len(f.submits))
	}
	if !exists(filepath.Join(art, "video", "a"+suffix)) || exists(filepath.Join(art, "video", "b"+suffix)) {
		t.Error("want a's clip only")
	}
	if !strings.Contains(out.String(), "credit balance is too low") {
		t.Errorf("no credit message:\n%s", out)
	}
}

func TestRefusedSubmitWithCreditMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"detail":"Your credit balance is too low to complete this request."}`, http.StatusPaymentRequired)
	}))
	defer srv.Close()
	r := remote{client: srv.Client(), api: srv.URL, model: "m", poll: time.Millisecond, timeout: time.Second}
	if _, err := r.animate("http://x/y.jpg", "p", 10); !errors.Is(err, errCredits) {
		t.Errorf("err = %v, want errCredits", err)
	}
}

func TestJPEGShrinks(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2400, 1350))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "big.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := jpegOf(path, 1920)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "jpeg" || cfg.Width != 1920 || cfg.Height != 1080 {
		t.Errorf("got %s %dx%d, %v", format, cfg.Width, cfg.Height, err)
	}
}

func TestReadKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(path, []byte("# keys\nexport HIGGSFIELD_API_ID=\"abc\"\nHIGGSFIELD_API_KEY='def'\nOTHER=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	k, err := readKeys(path, "HIGGSFIELD_API_ID", "HIGGSFIELD_API_KEY")
	if err != nil || k["HIGGSFIELD_API_ID"] != "abc" || k["HIGGSFIELD_API_KEY"] != "def" || k["OTHER"] != "" {
		t.Errorf("readKeys = %v, %v", k, err)
	}
}
