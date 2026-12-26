package claudetest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestEventsReturnsSevenEvents(t *testing.T) {
	evs := Events("你好")
	if len(evs) != 7 {
		t.Fatalf("Events returned %d events, want 7", len(evs))
	}
	// First event is message_start, last is message_stop.
	if evs[0][0] != "message_start" {
		t.Errorf("first event type = %q, want message_start", evs[0][0])
	}
	if evs[len(evs)-1][0] != "message_stop" {
		t.Errorf("last event type = %q, want message_stop", evs[len(evs)-1][0])
	}
}

func TestEventsDeltaContainsText(t *testing.T) {
	evs := Events("hello world")
	// The content_block_delta event (index 3) should contain the text.
	delta := evs[3]
	if delta[0] != "content_block_delta" {
		t.Fatalf("event 3 type = %q, want content_block_delta", delta[0])
	}
	if !strings.Contains(delta[1], "hello world") {
		t.Errorf("delta data does not contain text: %s", delta[1])
	}
}

func TestEventsDataIsValidJSON(t *testing.T) {
	for _, ev := range Events("测试") {
		var v any
		if err := json.Unmarshal([]byte(ev[1]), &v); err != nil {
			t.Errorf("event %q data is not valid JSON: %v\ndata: %s", ev[0], err, ev[1])
		}
	}
}

func TestNewServesSSE(t *testing.T) {
	srv := New(t, "回答")
	resp, err := http.Post(srv.URL+"/api/claude", "application/json", strings.NewReader(`{"prompt":"test"}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer closeBody(t, resp)
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	body := readAll(t, resp)
	if !strings.Contains(string(body), "回答") {
		t.Error("response body does not contain reply text")
	}
}

func TestNewRecordsRequests(t *testing.T) {
	srv := New(t, "ok")
	req, err := http.NewRequest("POST", srv.URL+"/test", strings.NewReader(`{"key":"value"}`))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tok123")
	req.Header.Set("X-Api-Key", "sk-test")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	closeBody(t, resp)
	reqs := srv.Requests()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	if reqs[0].Path != "/test" {
		t.Errorf("path = %q, want /test", reqs[0].Path)
	}
	if reqs[0].Auth != "Bearer tok123" {
		t.Errorf("auth = %q, want Bearer tok123", reqs[0].Auth)
	}
	if reqs[0].APIKey != "sk-test" {
		t.Errorf("api key = %q, want sk-test", reqs[0].APIKey)
	}
	if reqs[0].Body["key"] != "value" {
		t.Errorf("body key = %v, want value", reqs[0].Body["key"])
	}
}

func TestRefuseReturnsErrorStatus(t *testing.T) {
	srv := New(t, "should not appear")
	srv.Refuse(http.StatusTooManyRequests)
	resp, err := http.Post(srv.URL+"/api/claude", "application/json", strings.NewReader(`{"prompt":"test"}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer closeBody(t, resp)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusTooManyRequests)
	}
	body := readAll(t, resp)
	if !strings.Contains(string(body), "refused") {
		t.Error("error body does not contain refused message")
	}
}

func TestRefuseZeroRestoresReplies(t *testing.T) {
	srv := New(t, "回来了")
	srv.Refuse(500)
	// First request should fail.
	resp, err := http.Post(srv.URL+"/x", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("first post: %v", err)
	}
	closeBody(t, resp)
	if resp.StatusCode != 500 {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
	// Restore normal replies.
	srv.Refuse(0)
	resp, err = http.Post(srv.URL+"/x", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("second post: %v", err)
	}
	defer closeBody(t, resp)
	if resp.StatusCode != 200 {
		t.Fatalf("after Refuse(0) status = %d, want 200", resp.StatusCode)
	}
	body := readAll(t, resp)
	if !strings.Contains(string(body), "回来了") {
		t.Error("response does not contain reply text after Refuse(0)")
	}
}

func TestMultipleRepliesAdvance(t *testing.T) {
	srv := New(t, "first", "second", "third")
	for i, want := range []string{"first", "second", "third", "third"} {
		resp, err := http.Post(srv.URL+"/api/claude", "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body := readAll(t, resp)
		closeBody(t, resp)
		if !strings.Contains(string(body), want) {
			t.Errorf("request %d: body does not contain %q", i, want)
		}
	}
	if n := len(srv.Requests()); n != 4 {
		t.Errorf("recorded %d requests, want 4", n)
	}
}

func TestInvalidBodyReturns400(t *testing.T) {
	srv := New(t, "ok")
	resp, err := http.Post(srv.URL+"/api/claude", "application/json", strings.NewReader(`not json`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	closeBody(t, resp)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

// closeBody closes a response body and fails the test if that errors.
func closeBody(t *testing.T, resp *http.Response) {
	t.Helper()
	if err := resp.Body.Close(); err != nil {
		t.Errorf("closing response body: %v", err)
	}
}

// readAll reads a whole response body and fails the test if that errors.
func readAll(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading response body: %v", err)
	}
	return body
}
