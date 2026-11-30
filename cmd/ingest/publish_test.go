package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/remote"
)

// -publish uploads the courses with the Mac's saved pairing; synthetic
// files only, never the real course.
func TestPublishUsesTheMacsPairing(t *testing.T) {
	var mu sync.Mutex
	var puts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer mac-token" {
			w.WriteHeader(401)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/api/content/manifest" {
			_, _ = w.Write([]byte(`{"files":[]}`)) //nolint:errcheck // test server
			return
		}
		if r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/api/content/") {
			puts = append(puts, strings.TrimPrefix(r.URL.Path, "/api/content/"))
			_, _ = w.Write([]byte(`{}`)) //nolint:errcheck // test server
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()

	wikiDir := t.TempDir()
	page := filepath.Join(wikiDir, "private", "courses", "test-course", "vocabulary", "l01.md")
	if err := os.MkdirAll(filepath.Dir(page), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, []byte("# 词\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	session := filepath.Join(t.TempDir(), "session.json")
	if err := publish(wikiDir, false, session); err == nil || !strings.Contains(err.Error(), "isn't paired") {
		t.Fatalf("unpaired: err = %v", err)
	}
	if err := (remote.Saved{Base: srv.URL, Token: "mac-token", Device: "mac"}).Save(session); err != nil {
		t.Fatal(err)
	}
	if err := publish(wikiDir, false, session); err != nil {
		t.Fatal(err)
	}
	if len(puts) != 1 || puts[0] != "test-course/vocabulary/l01.md" {
		t.Errorf("uploaded %v", puts)
	}
}
