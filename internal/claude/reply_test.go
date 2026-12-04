package claude

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// A blank reply is a failed call: kept in a talk it would be an empty
// message, and judged as an idiom it would be a wrong one.
func TestABlankReplyIsAnError(t *testing.T) {
	for _, blank := range []string{"", " \n"} {
		c := NewServer(claudetest.New(t, blank).URL, "token", nil)
		if _, err := c.ChatAs(t.Context(), "system", nil, "你好"); !errors.Is(err, ErrNoReply) {
			t.Errorf("chat %q: %v", blank, err)
		}
		if _, err := c.Explain(t.Context(), "把"); !errors.Is(err, ErrNoReply) {
			t.Errorf("explain %q: %v", blank, err)
		}
		if _, err := c.IdiomMove(t.Context(), "悟空", []string{"一心一意"}, "意气风发", false); !errors.Is(err, ErrNoReply) {
			t.Errorf("idiom %q: %v", blank, err)
		}
	}
}

// A reply stopped partway is never kept as a whole chapter, gazette or
// character's parts; its tokens are still counted. A chat's is shown.
func TestAReplyStoppedPartwayIsNotKept(t *testing.T) {
	for _, stop := range []string{"max_tokens", "refusal", "model_context_window_exceeded", "end_turn"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, ev := range claudetest.Events("TITLE: 石猴\nTEXT: 从前有一块石头。\nENGLISH: A stone.\n河 氵 可") {
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev[0], strings.Replace(ev[1], "end_turn", stop, 1)) //nolint:errcheck // a test server's reply
			}
		}))
		c := NewServer(srv.URL, "token", nil)
		meter := &countingMeter{}
		c.Meter = meter
		want := stop != "end_turn"
		if ch, err := c.TellChapter(t.Context(), 1, nil); errors.Is(err, ErrNotWhole) != want || (ch.Text == "") != want {
			t.Errorf("%s: chapter %+v, %v", stop, ch, err)
		}
		if zh, _, err := c.WriteGazette(t.Context(), "facts"); errors.Is(err, ErrNotWhole) != want || (zh == "") != want {
			t.Errorf("%s: gazette %q, %v", stop, zh, err)
		}
		if parts, err := c.DecomposeCharacters(t.Context(), []string{"河"}); errors.Is(err, ErrNotWhole) != want || (len(parts) == 0) != want {
			t.Errorf("%s: parts %v, %v", stop, parts, err)
		}
		if _, err := c.ChatAs(t.Context(), "system", nil, "你好"); err != nil || meter.calls != 4 {
			t.Errorf("%s: chat %v, %d calls", stop, err, meter.calls)
		}
		srv.Close()
	}
}
