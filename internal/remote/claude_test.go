package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAskJoinsClaudesStreamedText(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/claude" || r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range []string{
			`{"type":"message_start"}`,
			`{"type":"content_block_delta","delta":{"type":"text_delta","text":"SCORE: 2\n"}}`,
			`{"type":"content_block_delta","delta":{"type":"text_delta","text":"FEEDBACK: 很好。"}}`,
			`{"type":"message_stop"}`,
		} {
			var e struct{ Type string }
			if err := json.Unmarshal([]byte(ev), &e); err != nil {
				t.Error(err)
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Type, ev); err != nil {
				t.Error(err)
			}
		}
	}))
	defer srv.Close()

	text, err := Client{Base: srv.URL, Token: "tok"}.Ask(context.Background(), "grade it", "我推荐这本书。", 300)
	if err != nil || text != "SCORE: 2\nFEEDBACK: 很好。" {
		t.Fatalf("text %q, err %v", text, err)
	}
	if got["system"] != "grade it" || got["max_tokens"] != float64(300) {
		t.Errorf("sent %v", got)
	}

	if _, err := (Client{Base: srv.URL, Token: "bad"}).Ask(context.Background(), "", "hi", 10); err == nil || !strings.Contains(err.Error(), "unauthorized") {
		t.Errorf("a refused token: %v", err)
	}
}

func TestAskReportsAnErrorMidReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := fmt.Fprint(w, "event: error\ndata: {\"type\":\"error\",\"error\":{\"message\":\"could not reach Claude\"}}\n\n"); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	if _, err := (Client{Base: srv.URL, Token: "t"}).Ask(context.Background(), "", "hi", 10); err == nil || !strings.Contains(err.Error(), "could not reach Claude") {
		t.Errorf("err %v", err)
	}
	if _, err := (Client{Base: "http://127.0.0.1:1", Token: "t"}).Ask(context.Background(), "", "hi", 10); err == nil {
		t.Error("an unreachable server should say so")
	}
}
