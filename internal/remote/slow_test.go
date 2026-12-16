package remote

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A course file that takes longer than a call's timeout to arrive, on a
// slow phone link, still downloads: the timeout bounds waiting for the
// reply, and the download's own context bounds the rest.
func TestASlowContentFileStillDownloads(t *testing.T) {
	defer func(d time.Duration) { callTimeout = d }(callTimeout)
	callTimeout = 200 * time.Millisecond
	body := strings.Repeat("音", 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		for _, ch := range body {
			if _, err := w.Write([]byte(string(ch))); err != nil {
				return
			}
			w.(http.Flusher).Flush()
			time.Sleep(50 * time.Millisecond) // 10 pieces: half a second in all
		}
	}))
	defer srv.Close()
	c := Client{Base: srv.URL, Token: "token-ok"}
	data, err := c.GetContent(context.Background(), "courses/a/audio.mp3", hashOf([]byte(body)))
	if err != nil || string(data) != body {
		t.Fatalf("slow download: %q, %v", data, err)
	}
}

// A server that never answers is still given up on after the timeout.
func TestAServerThatNeverAnswersTimesOut(t *testing.T) {
	defer func(d time.Duration) { callTimeout = d }(callTimeout)
	callTimeout = 100 * time.Millisecond
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	c := Client{Base: srv.URL, Token: "token-ok"}
	start := time.Now()
	if _, err := c.GetContent(context.Background(), "courses/a/audio.mp3", "x"); err == nil {
		t.Fatal("a server that never answered gave a file")
	}
	if _, _, err := c.PairingCode(context.Background()); err == nil {
		t.Fatal("a call to a server that never answered succeeded")
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("gave up after %v", d)
	}
}
