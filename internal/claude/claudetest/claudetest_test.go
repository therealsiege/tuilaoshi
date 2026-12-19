package claudetest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNewReturnsRunningServer(t *testing.T) {
	s := New(t, "hello")
	if s.URL == "" {
		t.Fatal("server URL is empty")
	}
	resp, err := http.Get(s.URL) //nolint:noctx
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	resp.Body.Close()
}

func TestServerStreamsReply(t *testing.T) {
	s := New(t, "ni hao")
	resp, err := http.Post(s.URL+"/api/claude", "application/json", strings.NewReader(`{"prompt":"hi"}`)) //nolint:noctx
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "ni hao") {
		t.Errorf("body does not contain reply text: %s", body)
	}
}

func TestServerCapturesRequests(t *testing.T) {
	s := New(t, "ok")
	req, _ := http.NewRequest("POST", s.URL+"/api/claude", strings.NewReader(`{"model":"test"}`)) //nolint:noctx
	req.Header.Set("Authorization", "Bearer tok123")
	req.Header.Set("X-Api-Key", "key456")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	reqs := s.Requests()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	if reqs[0].Path != "/api/claude" {
		t.Errorf("Path = %q, want /api/claude", reqs[0].Path)
	}
	if reqs[0].Auth != "Bearer tok123" {
		t.Errorf("Auth = %q, want Bearer tok123", reqs[0].Auth)
	}
	if reqs[0].APIKey != "key456" {
		t.Errorf("APIKey = %q, want key456", reqs[0].APIKey)
	}
	if reqs[0].Body["model"] != "test" {
		t.Errorf("Body[model] = %v, want test", reqs[0].Body["model"])
	}
}

func TestServerUsesRepliesInOrder(t *testing.T) {
	s := New(t, "first", "second", "third")
	for i, want := range []string{"first", "second", "third"} {
		resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(body), want) {
			t.Errorf("request %d: body missing %q", i, want)
		}
	}
}

func TestServerRepeatsLastReply(t *testing.T) {
	s := New(t, "only")
	for i := 0; i < 3; i++ {
		resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(body), "only") {
			t.Errorf("request %d: body missing 'only'", i)
		}
	}
}

func TestRefuseReturnsErrorStatus(t *testing.T) {
	s := New(t, "ok")
	s.Refuse(http.StatusTooManyRequests)
	resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusTooManyRequests)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "refused with 429") {
		t.Errorf("body = %s, want refused message", body)
	}
}

func TestRefuseZeroRestoresNormalReplies(t *testing.T) {
	s := New(t, "restored")
	s.Refuse(500)
	s.Refuse(0)
	resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "restored") {
		t.Errorf("body missing reply after Refuse(0)")
	}
}

func TestInvalidBodyReturns400(t *testing.T) {
	s := New(t, "ok")
	resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader("not json")) //nolint:noctx
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestEventsReturnsCorrectStructure(t *testing.T) {
	evs := Events("hello world")
	if len(evs) != 7 {
		t.Fatalf("got %d events, want 7", len(evs))
	}

	wantTypes := []string{
		"message_start",
		"content_block_start",
		"ping",
		"content_block_delta",
		"content_block_stop",
		"message_delta",
		"message_stop",
	}
	for i, want := range wantTypes {
		if evs[i][0] != want {
			t.Errorf("event %d type = %q, want %q", i, evs[i][0], want)
		}
	}
}

func TestEventsContainsText(t *testing.T) {
	evs := Events("test reply")
	delta := evs[3] // content_block_delta
	var d struct {
		Delta struct {
			Text string `json:"text"`
		} `json:"delta"`
	}
	if err := json.Unmarshal([]byte(delta[1]), &d); err != nil {
		t.Fatalf("unmarshal delta: %v", err)
	}
	if d.Delta.Text != "test reply" {
		t.Errorf("delta text = %q, want %q", d.Delta.Text, "test reply")
	}
}

func TestEventsEscapesSpecialCharacters(t *testing.T) {
	text := `line "one" & 'two'` + "\nnewline"
	evs := Events(text)
	var d struct {
		Delta struct {
			Text string `json:"text"`
		} `json:"delta"`
	}
	if err := json.Unmarshal([]byte(evs[3][1]), &d); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if d.Delta.Text != text {
		t.Errorf("text = %q, want %q", d.Delta.Text, text)
	}
}

func TestRequestsReturnsCopy(t *testing.T) {
	s := New(t, "ok")
	resp, _ := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
	resp.Body.Close()
	r1 := s.Requests()
	r2 := s.Requests()
	if len(r1) != 1 || len(r2) != 1 {
		t.Fatalf("expected 1 request each, got %d and %d", len(r1), len(r2))
	}
	r1[0].Path = "mutated"
	if r2[0].Path == "mutated" {
		t.Error("Requests() returned same slice, expected a copy")
	}
}

func TestServerNoReplies(t *testing.T) {
	s := New(t)
	resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(`{}`)) //nolint:noctx
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	// With no replies configured the server should still respond OK with
	// event-stream content (just no text delta content).
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestConcurrentRequests(t *testing.T) {
	s := New(t, "concurrent")
	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func(n int) {
			resp, err := http.Post(s.URL+"/x", "application/json", strings.NewReader(fmt.Sprintf(`{"n":%d}`, n))) //nolint:noctx
			if err != nil {
				done <- err
				return
			}
			resp.Body.Close()
			done <- nil
		}(i)
	}
	for i := 0; i < 10; i++ {
		if err := <-done; err != nil {
			t.Errorf("concurrent request failed: %v", err)
		}
	}
	if got := len(s.Requests()); got != 10 {
		t.Errorf("got %d requests, want 10", got)
	}
}
