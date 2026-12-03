package remote

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

// fakeContent keeps content the way web/app/api/content does: only
// "token-ok" is allow-listed, uploads carry their hash.
type fakeContent struct {
	mu      sync.Mutex
	files   map[string][]byte
	puts    int
	corrupt string // a path served with the wrong bytes
}

func newFakeContent() *fakeContent { return &fakeContent{files: map[string][]byte{}} }

func (f *fakeContent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer token-ok" {
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":"this account may not read or write the course content"}`)) //nolint:errcheck // test server
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, "/api/content/")
	switch {
	case r.Method == "GET" && rel == "manifest":
		out := []ContentFile{}
		for p, data := range f.files {
			out = append(out, ContentFile{Path: p, SHA256: hashOf(data), Size: int64(len(data))})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
		_ = json.NewEncoder(w).Encode(map[string]any{"files": out}) //nolint:errcheck // test server
	case !ContentPath(rel):
		w.WriteHeader(400)
	case r.Method == "PUT":
		data, _ := io.ReadAll(r.Body) //nolint:errcheck // test server
		if r.Header.Get("X-Content-SHA256") != hashOf(data) {
			w.WriteHeader(400)
			return
		}
		f.files[rel] = data
		f.puts++
	case r.Method == "GET":
		data, ok := f.files[rel]
		if !ok {
			w.WriteHeader(404)
			return
		}
		if rel == f.corrupt {
			data = append([]byte("x"), data...)
		}
		_, _ = w.Write(data) //nolint:errcheck // test server
	case r.Method == "DELETE":
		delete(f.files, rel)
	default:
		w.WriteHeader(404)
	}
}

// A synthetic course: never the real one, which is copyrighted.
func writeCourse(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublishSendsOnlyChangedFiles(t *testing.T) {
	fake := newFakeContent()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	c := Client{Base: srv.URL, Token: "token-ok"}
	ctx := context.Background()
	root := t.TempDir()
	writeCourse(t, root, map[string]string{
		"test-course/vocabulary/l01.md":          "# 词\n",
		"test-course/episodes/e1/zh.srt":         "1\n00:00:00,000 --> 00:00:01,000\n你好\n",
		"test-course/episodes/e1/audio.mp3":      "ID3 not really audio",
		"test-course/.DS_Store":                  "junk",
		"test-course/notes.docx":                 "not a course file",
		"test-course/episodes/e1/.audio.mp3.tmp": "partial",
	})

	var calls int
	r, err := c.Publish(ctx, root, false, func(done, total int) { calls++ })
	if err != nil {
		t.Fatal(err)
	}
	if r != (PublishResult{Uploaded: 3, Skipped: 3}) || calls != 3 {
		t.Fatalf("first publish = %+v (%d progress calls)", r, calls)
	}
	if r, err = c.Publish(ctx, root, false, nil); err != nil || r.Uploaded != 0 || r.Unchanged != 3 {
		t.Fatalf("second publish = %+v, %v; want nothing sent", r, err)
	}
	writeCourse(t, root, map[string]string{"test-course/vocabulary/l01.md": "# 词语\n"})
	if r, err = c.Publish(ctx, root, false, nil); err != nil || r.Uploaded != 1 || fake.puts != 4 {
		t.Fatalf("after one change = %+v, %v, %d puts", r, err, fake.puts)
	}

	if err := os.Remove(filepath.Join(root, "test-course/episodes/e1/zh.srt")); err != nil {
		t.Fatal(err)
	}
	if r, err = c.Publish(ctx, root, false, nil); err != nil || r.Deleted != 0 || len(fake.files) != 3 {
		t.Fatalf("without -prune nothing is deleted: %+v", r)
	}
	if r, err = c.Publish(ctx, root, true, nil); err != nil || r.Deleted != 1 || len(fake.files) != 2 {
		t.Fatalf("with prune = %+v, %v; server has %d", r, err, len(fake.files))
	}
}

func TestDownloadMirrorsTheServer(t *testing.T) {
	fake := newFakeContent()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	c := Client{Base: srv.URL, Token: "token-ok"}
	ctx := context.Background()
	fake.files["test-course/vocabulary/l01.md"] = []byte("# 词\n")
	fake.files["test-course/episodes/e1/audio.mp3"] = []byte{0x49, 0x44, 0x33, 0xff}
	dest := filepath.Join(t.TempDir(), "courses")
	writeCourse(t, dest, map[string]string{"old-course/vocabulary/gone.md": "stale"})

	r, err := c.Download(ctx, dest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Downloaded != 2 || r.Removed != 1 || r.Total != 2 || r.Bytes != int64(len("# 词\n")+4) {
		t.Fatalf("first download = %+v", r)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "test-course/vocabulary/l01.md")); string(got) != "# 词\n" { //nolint:errcheck // compared
		t.Errorf("page = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "old-course/vocabulary/gone.md")); !os.IsNotExist(err) {
		t.Error("a file the server doesn't list should be removed")
	}
	if r, err = c.Download(ctx, dest, nil); err != nil || r.Downloaded != 0 || r.Unchanged != 2 {
		t.Fatalf("second download = %+v, %v; want nothing fetched", r, err)
	}

	fake.files["test-course/vocabulary/l01.md"] = []byte("# 词语\n")
	fake.corrupt = "test-course/vocabulary/l01.md"
	if _, err = c.Download(ctx, dest, nil); err == nil || !strings.Contains(err.Error(), "hash") {
		t.Fatalf("a corrupt download should fail, got %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "test-course/vocabulary/l01.md")); string(got) != "# 词\n" { //nolint:errcheck // compared
		t.Errorf("a failed download must leave the old file, got %q", got)
	}
	fake.corrupt = ""
	if r, err = c.Download(ctx, dest, nil); err != nil || r.Downloaded != 1 {
		t.Fatalf("after one change = %+v, %v", r, err)
	}
}

func TestContentRefusedOffTheAllowList(t *testing.T) {
	srv := httptest.NewServer(newFakeContent())
	defer srv.Close()
	_, err := Client{Base: srv.URL, Token: "token-stranger"}.Download(context.Background(), t.TempDir(), nil)
	var se *StatusError
	if !errors.As(err, &se) || se.Code != 403 {
		t.Fatalf("err = %v; want a 403 StatusError", err)
	}
}

func TestContentPaths(t *testing.T) {
	for rel, want := range map[string]bool{
		"c/vocabulary/l01.md": true, "c/episodes/e/audio.mp3": true, "c/p/x.JPG": true,
		"l01.md": false, "c/../x.md": false, "c/.hidden.md": false, "c/x.exe": false,
		"manifest/x.md": false, "a/b/c/d/e/f/g/h/i.md": false, "/c/x.md": false, `c\x.md`: false,
	} {
		if got := ContentPath(rel); got != want {
			t.Errorf("ContentPath(%q) = %v, want %v", rel, got, want)
		}
	}
}

func TestSavedSessionRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tuilaoshi", "session.json")
	if s, err := LoadSaved(path); s != nil || err != nil {
		t.Fatalf("no file = %v, %v; want nil, nil", s, err)
	}
	want := Saved{Base: "https://example.test", Token: "t", Device: "mac"}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 { //nolint:errcheck // checked by the mode
		t.Errorf("session file mode = %v; want 0600", info.Mode().Perm())
	}
	if got, err := LoadSaved(path); err != nil || *got != want {
		t.Fatalf("loaded %+v, %v", got, err)
	}
}
