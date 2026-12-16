package chat

import (
	"errors"
	"strings"
	"testing"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

// A failed call gives the message back to send again, and the error never
// joins the talk that is sent to Claude.
func TestAFailedCallGivesTheMessageBack(t *testing.T) {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil)
	m.width, m.height = 100, 40
	m.messages = []Message{{Role: "user", Content: "你好"}, {Role: "assistant", Content: "你好！"}}

	m.input.SetValue("我想学习")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state != stateWaiting || len(m.messages) != 3 {
		t.Fatalf("not sent: state %v, %d messages", m.state, len(m.messages))
	}

	m, _ = m.Update(chatResponseMsg{err: errors.New("no connection")})
	if len(m.messages) != 2 || m.input.Value() != "我想学习" || m.state != stateReady {
		t.Errorf("messages %v, input %q", m.messages, m.input.Value())
	}
	if !strings.Contains(m.View(), "no connection") {
		t.Error("the screen doesn't say why")
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.messages) != 3 || m.callErr != nil {
		t.Errorf("sent again: %v, err %v", m.messages, m.callErr)
	}
}

// chatView draws a chat window w columns wide holding the messages, all
// of them in view.
func chatView(w int, messages ...Message) string {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil).SetSize(w, 60)
	m.messages = messages
	m.viewport.Height = 200 // unscrolled
	m.refreshViewport()
	return m.View()
}

// A narrow window keeps the chat inside it: the box, the bubbles and the
// input fit, rather than drawing for a 60-column window.
func TestANarrowWindowKeepsTheChatInside(t *testing.T) {
	for _, w := range []int{30, 43} {
		view := chatView(w, Message{Role: "user", Content: "我想学点菜。"}, Message{Role: "assistant", Content: "好主意！先学：请给我菜单。"})
		for _, line := range strings.Split(view, "\n") {
			if lipgloss.Width(line) > w {
				t.Errorf("width %d: a line %d wide: %q", w, lipgloss.Width(line), line)
				break
			}
		}
		if shown := hanShown(view); !strings.Contains(shown, "我想学点菜。") || !strings.Contains(shown, "好主意！先学：请给我菜单。") {
			t.Errorf("width %d: the messages aren't all shown:\n%s", w, view)
		}
	}
}

// A long Chinese reply, with no spaces to break at, wraps in its bubble
// rather than running out of the box.
func TestALongChineseReplyWraps(t *testing.T) {
	reply := "好主意！我们先学几个常用的句子：我要一碗面，请给我菜单，买单。然后我们练习怎么问价钱，怎么说太贵了，能不能便宜一点。"
	if view := chatView(100, Message{Role: "assistant", Content: reply}); !strings.Contains(hanShown(view), reply) {
		t.Errorf("the reply isn't all shown:\n%s", view)
	}
}

// hanShown is the Chinese characters and punctuation on the screen, in order.
func hanShown(view string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Han, r) || unicode.IsPunct(r) && r > 0x2000 {
			return r
		}
		return -1
	}, ansi.Strip(view))
}

// In an ordinary window the newest reply is shown to its end, and the box
// holds no more rows than the window has room for.
func TestTheNewestReplyIsShownToItsEnd(t *testing.T) {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil).SetSize(80, 24)
	for i := 0; i < 4; i++ {
		m.messages = append(m.messages, Message{Role: "user", Content: "我想学点菜。"}, Message{Role: "assistant", Content: "好主意！先学：请给我菜单。"})
	}
	m.input.SetValue("最后一个问题")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(chatResponseMsg{content: "这是最后的回答。"})
	view := m.View()
	if !strings.HasSuffix(hanShown(view), "这是最后的回答。") {
		t.Errorf("the end of the newest reply isn't shown:\n%s", view)
	}
	if h := lipgloss.Height(view); h > 24 {
		t.Errorf("the chat is %d rows in a 24-row window", h)
	}
}

// A long message being typed scrolls within a narrow window's input
// line, rather than at a 60-column width that runs past its edge (#640).
func TestALongMessageBeingTypedStaysInANarrowWindow(t *testing.T) {
	const w = 40
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil).SetSize(w, 30)
	m.input.SetValue(strings.Repeat("hello ", 20))
	for _, line := range strings.Split(m.View(), "\n") {
		if lipgloss.Width(line) > w {
			t.Errorf("a line %d wide in a %d-column window: %q", lipgloss.Width(line), w, line)
		}
	}
}

// A window made narrower redraws the bubbles already shown to fit it,
// not only the next message (#646).
func TestAResizedWindowRedrawsTheBubbles(t *testing.T) {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil).SetSize(100, 60)
	m.messages = []Message{{Role: "user", Content: "我想学点菜。"}, {Role: "assistant", Content: "好主意！先学：请给我菜单。"}}
	m.refreshViewport()
	m = m.SetSize(30, 60)
	m.viewport.Height = 200 // unscrolled
	view := m.View()
	for _, line := range strings.Split(view, "\n") {
		if lipgloss.Width(line) > 30 {
			t.Fatalf("a line %d wide in a 30-column window: %q", lipgloss.Width(line), line)
		}
	}
	if shown := hanShown(view); !strings.Contains(shown, "我想学点菜。") || !strings.Contains(shown, "好主意！先学：请给我菜单。") {
		t.Errorf("the messages aren't all shown after the resize:\n%s", view)
	}
}
