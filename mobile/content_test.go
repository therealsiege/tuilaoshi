package mobile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A synthetic course on a fake content server: never the real course.
var testCourse = map[string]string{
	"test-course/episodes/t01/zh.srt":     "1\n00:00:01,000 --> 00:00:02,000\n你好\n",
	"test-course/episodes/t01/audio.mp3":  "ID3 not really audio",
	"test-course/vocabulary/lesson-01.md": "---\ntype: vocabulary\n---\n# Test words\n",
}

func contentServer(t *testing.T, files map[string]string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Header.Get("Authorization") {
		case "Bearer good":
		case "Bearer stranger":
			w.WriteHeader(403)
			_, _ = w.Write([]byte(`{"error":"this account may not read or write the course content"}`)) //nolint:errcheck // test server
			return
		default:
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":"invalid or expired token; sign in again"}`)) //nolint:errcheck // test server
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, "/api/content/")
		if rel == "manifest" {
			type entry struct {
				Path   string `json:"path"`
				SHA256 string `json:"sha256"`
			}
			out := []entry{}
			for p, body := range files {
				sum := sha256.Sum256([]byte(body))
				out = append(out, entry{p, hex.EncodeToString(sum[:])})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"files": out}) //nolint:errcheck // test server
			return
		}
		body, ok := files[rel]
		if !ok {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte(body)) //nolint:errcheck // test server
	}))
	t.Cleanup(srv.Close)
	return srv
}

type heard struct{ done, total int }

func (h *heard) Progress(done, total int) { h.done, h.total = done, total }

func TestThePhoneDownloadsTheCourseAndReadsIt(t *testing.T) {
	srv := contentServer(t, testCourse)
	progress := t.TempDir()
	c, err := Open(t.TempDir(), progress)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	if c.HasDownloadedContent() {
		t.Fatal("nothing downloaded yet")
	}
	listed := func() bool {
		t.Helper()
		pages, err := c.store.ListPages()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pages {
			if strings.HasSuffix(p.Path, "test-course/vocabulary/lesson-01.md") {
				return true
			}
		}
		return false
	}
	if listed() { // and the phone's store now keeps its page list
		t.Fatal("a course page listed before the download")
	}

	var h heard
	out, err := c.DownloadContent(srv.URL, "good", &h)
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Downloaded, Total int }
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Downloaded != 3 || r.Total != 3 || h != (heard{3, 3}) {
		t.Fatalf("download = %s (%v), progress %+v", out, err, h)
	}
	if !c.HasDownloadedContent() {
		t.Fatal("a whole download should be in place")
	}
	if !listed() {
		t.Error("the downloaded course's page isn't listed: the download should tell the store")
	}
	if _, err := os.Stat(filepath.Join(progress, "content.partial")); !os.IsNotExist(err) {
		t.Error("the partial folder should have become the content folder")
	}
	eps, err := c.store.CourseEpisodes()
	if err != nil || len(eps) != 1 || eps[0].Lines[0].Chinese != "你好" || filepath.Base(eps[0].Audio) != "audio.mp3" {
		t.Fatalf("episodes %+v, %v", eps, err)
	}
	if !strings.HasPrefix(eps[0].Audio, filepath.Join(progress, "content")) {
		t.Errorf("audio %s should play from the downloaded copy", eps[0].Audio)
	}
	if out, err = c.DownloadContent(srv.URL, "good", nil); err != nil || !strings.Contains(out, `"downloaded":0`) {
		t.Errorf("a second download = %s, %v; want nothing fetched", out, err)
	}
}

func TestDownloadSaysWhySignedOutOffOrRefused(t *testing.T) {
	srv := contentServer(t, testCourse)
	c, err := Open(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	for _, tc := range []struct{ server, token, want string }{
		{srv.URL, "", "signed out"},
		{srv.URL, "expired", "signed out"},
		{srv.URL, "stranger", "isn't allowed"},
		{"http://127.0.0.1:1", "good", "offline"},
	} {
		if _, err := c.DownloadContent(tc.server, tc.token, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s with %q: err = %v; want %q", tc.server, tc.token, err, tc.want)
		}
	}
	if c.HasDownloadedContent() {
		t.Error("a failed download must not take the bundle's place")
	}
}

// The phone's store lists its pages from memory: a page written outside
// it is listed once the engine is told, as a download tells it.
func TestAPageArrivingOutsideADownloadIsListedWhenTold(t *testing.T) {
	progress := t.TempDir()
	c, err := Open(fixtureWiki(t), progress)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() }) //nolint:errcheck // test
	if n, err := c.DueCount(); err != nil || n != 1 {
		t.Fatalf("before: %d due %v", n, err)
	}
	page := filepath.Join(contentDir(progress), "private", "courses", "test-course", "characters", "ren2.md")
	if err := os.MkdirAll(filepath.Dir(page), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\ntype: character\nlevel: HSK1\nreview_interval: 1\nnext_review: 2020-01-02\n---\n\n# 人\n\n- **Character**: 人\n- **Pinyin**: rén\n- **Meaning**: person\n"
	if err := os.WriteFile(page, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c.PagesChanged()
	if n, err := c.DueCount(); err != nil || n != 2 {
		t.Errorf("after: %d due %v, want the course's card too", n, err)
	}
}
