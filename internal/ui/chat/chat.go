package chat

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
)

type chatState int

const (
	stateReady   chatState = iota
	stateWaiting           // waiting for Claude response
)

// Message is a single chat message.
type Message struct {
	Role    string // "user" or "assistant"
	Content string
	Time    time.Time
}

// Model is the chat view model.
type Model struct {
	claude   *claude.Client
	tts      *audio.Client
	ttsErr   error // why the last speech failed
	callErr  error // why the last call to Claude failed
	messages []Message
	input    input.Model
	viewport viewport.Model
	state    chatState
	width    int
	height   int
	gkeys    ui.GlobalKeys
}

// New creates a new chat model.
func New(claudeClient *claude.Client, tts *audio.Client, dict *input.Dict) Model {
	ti := input.NewWithDict(dict)
	ti.SetPlaceholder("Type a message in Chinese or English...")
	ti.SetCharLimit(camp.ChatLimit)
	ti.SetWidth(60)

	vp := viewport.New(80, 20)

	return Model{
		claude:   claudeClient,
		tts:      tts,
		input:    ti,
		viewport: vp,
		gkeys:    ui.DefaultGlobalKeys(),
	}
}

type initChatMsg struct{}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return initChatMsg{} }
}

type chatResponseMsg struct {
	content string
	err     error
}

// ReplyTo makes the answer a ui.Reply: it reaches a chat that was left.
func (chatResponseMsg) ReplyTo() ui.View { return ui.ViewChat }

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	m, cmd := m.update(msg)
	m.fit() // a warning or the input's state may change the room for messages
	return m, cmd
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case initChatMsg:
		cmd := m.input.Focus()
		return m, tea.Batch(cmd, textinput.Blink)

	case chatResponseMsg:
		m.state = stateReady
		var spokenText string
		if msg.err != nil {
			// The message goes back in the box to send again; the error is
			// no part of the talk, which Claude is sent on each call.
			last := len(m.messages) - 1
			m.input.SetValue(m.messages[last].Content)
			m.messages = m.messages[:last]
			m.callErr = msg.err
		} else {
			m.messages = append(m.messages, Message{
				Role:    "assistant",
				Content: msg.content,
				Time:    time.Now(),
			})
			spokenText = msg.content
		}
		m.refreshViewport()
		focusCmd := m.input.Focus()

		var cmds []tea.Cmd
		cmds = append(cmds, focusCmd, textinput.Blink)
		if spokenText != "" {
			cmds = append(cmds, ui.SpeakCmd(m.tts, camp.SpokenChinese(spokenText), "zh"))
		}
		return m, tea.Batch(cmds...)

	case ui.SpeechDoneMsg:
		m.ttsErr = msg.Err
		return m, nil

	case tea.KeyMsg:
		// Let input handle Ctrl+Space for mode toggle
		if msg.Type == tea.KeyCtrlAt {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		switch msg.Type {
		case tea.KeyEnter:
			if m.input.Composing() {
				break // the input picks the syllable's character; the next enter sends
			}
			if m.state == stateWaiting {
				return m, nil
			}
			text, err := camp.ChatText(m.input.Value())
			if err != nil || !m.claude.Ready() {
				return m, nil
			}
			m.messages = append(m.messages, Message{
				Role:    "user",
				Content: text,
				Time:    time.Now(),
			})
			m.input.Reset()
			m.callErr = nil
			m.state = stateWaiting
			m.refreshViewport()

			// Build history for Claude
			history := make([]claude.ChatMessage, len(m.messages)-1)
			for i, msg := range m.messages[:len(m.messages)-1] {
				history[i] = claude.ChatMessage{
					Role:    msg.Role,
					Content: msg.Content,
				}
			}
			userMsg := m.messages[len(m.messages)-1].Content

			return m, func() tea.Msg {
				resp, err := m.claude.Chat(context.Background(), history, userMsg)
				return chatResponseMsg{content: resp, err: err}
			}

		case tea.KeyPgUp:
			m.viewport.HalfPageUp()
			return m, nil
		case tea.KeyPgDown:
			m.viewport.HalfPageDown()
			return m, nil
		}

		if m.state == stateReady {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m Model) View() string {
	head, tail, w, h := m.layout()
	m.viewport.Width, m.viewport.Height = w, h // as fit leaves them; set here too for a model never updated
	box := ui.BorderStyle.Width(w)
	return head + box.Render(m.viewport.View()) + "\n" + tail
}

// fit sizes the messages' viewport to the room the window leaves them,
// staying at the bottom if it was there, so scrolling and GotoBottom work
// on the rows that are drawn.
func (m *Model) fit() {
	_, _, w, h := m.layout()
	if w == m.viewport.Width && h == m.viewport.Height {
		return
	}
	bottom := m.viewport.AtBottom()
	m.viewport.Width, m.viewport.Height = w, h
	if bottom {
		m.viewport.GotoBottom()
	} else {
		m.viewport.SetYOffset(m.viewport.YOffset) // clamped to the new height
	}
}

// layout is the screen around the messages, and the width and height left
// for them.
func (m Model) layout() (head, tail string, contentWidth, contentHeight int) {
	var hb strings.Builder
	hb.WriteString(ui.TitleStyle.Render("Chat 对话"))
	hb.WriteString("\n\n")
	if !m.claude.Ready() {
		hb.WriteString(ui.WarningStyle.Render(ui.WrapIndent("Chat with the tutor "+claude.NeedsKey+". Reviews and flashcards still work, checked without Claude.", m.width)) + "\n\n")
	}
	hb.WriteString(ui.AudioError(m.ttsErr))
	if m.callErr != nil {
		hb.WriteString(ui.WarningStyle.Render(ui.WrapIndent(fmt.Sprintf("Claude couldn't answer: %v. Press enter to send it again.", m.callErr), m.width)) + "\n\n")
	}

	contentWidth = fitWidth(m.width, 4, 60)
	var tb strings.Builder
	if m.state == stateWaiting {
		tb.WriteString(ui.MutedStyle.Render("  Claude is thinking..."))
	} else {
		tb.WriteString("  " + m.input.View())
	}
	tb.WriteString("\n")
	tb.WriteString(ui.HelpStyle.Width(max(m.width, 0)).Render("  enter send · ctrl+space toggle input · pgup/pgdn scroll · esc back"))

	// The messages fill what the title, the box's border and the input
	// leave of the window.
	box := ui.BorderStyle.Width(contentWidth)
	chrome := lipgloss.Height(box.Render("")) - 1
	contentHeight = m.height - lipgloss.Height(hb.String()) - lipgloss.Height(tb.String()) - chrome
	switch {
	case m.height <= 0:
		contentHeight = 10
	case contentHeight < 3:
		contentHeight = 3
	}
	return hb.String(), tb.String(), contentWidth, contentHeight
}

func (m *Model) refreshViewport() {
	bubbleWidth := fitWidth(m.width, 20, 48)

	var lines []string
	for _, msg := range m.messages {
		timestamp := ui.ChatTimestampStyle.Render(msg.Time.Format("15:04"))

		if msg.Role == "user" {
			// Right-aligned user bubble
			bubble := ui.ChatBubbleUserStyle.Width(bubbleWidth).Render(msg.Content)
			lines = append(lines, fmt.Sprintf("%s  %s", timestamp, ui.SubtitleStyle.Render("You")))
			lines = append(lines, "    "+bubble)
		} else {
			// Left-aligned assistant bubble
			bubble := ui.ChatBubbleAssistStyle.Width(bubbleWidth).Render(msg.Content)
			lines = append(lines, fmt.Sprintf("%s  %s", timestamp, ui.ChineseStyle.Render("Tutor 老师")))
			lines = append(lines, "    "+bubble)
		}
		lines = append(lines, "")
	}
	if m.state == stateWaiting {
		lines = append(lines, ui.MutedStyle.Render("  ..."))
	}
	m.viewport.SetContent(strings.Join(lines, "\n"))
	m.fit()
	m.viewport.GotoBottom()
}

// InputComposing reports whether the input is in Chinese composition mode.
func (m Model) InputComposing() bool {
	return m.state == stateReady && m.input.Composing()
}

// fitWidth is what's left of a window w columns wide after its margin, or
// the width before the window's size is known; never under 10 columns.
func fitWidth(w, margin, before int) int {
	if w <= 0 {
		return before
	}
	return max(w-margin, 10)
}

// SetSize updates terminal dimensions, redrawing the messages for a new
// width (their bubbles are drawn to it).
func (m Model) SetSize(w, h int) Model {
	resized := w != m.width
	m.width = w
	m.height = h
	// The input scrolls by its stored width, so it's set here on the model
	// and the line refitted, not on layout's copy (#640).
	m.input.SetWidth(fitWidth(w, 4, 60) - 8)
	in := m.input.Inner()
	in.SetCursor(in.Position())
	if resized {
		m.refreshViewport()
	} else {
		m.fit()
	}
	return m
}
