package input

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestBatchedLettersCompose(t *testing.T) {
	dict := NewDict()
	dict.add("xiang", Candidate{Char: "想", Pinyin: "xiǎng"})
	m := NewWithDict(dict)
	m.SetMode(ModeChinese)
	m.Focus()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("xiang")})
	if !m.Composing() || len(m.candidates) != 1 {
		t.Fatalf("composing %v with %d candidates; want xiang composed", m.Composing(), len(m.candidates))
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.Value() != "想" {
		t.Errorf("value %q, want 想", m.Value())
	}
}

// In pinyin mode the value read is marked to its last syllable: a screen
// reads it when enter is pressed, before the enter reaches the input, so
// ni3 hao3 used to be sent as nǐ hao3 and ma1 as ma1.
func TestPinyinValueMarksTheLastSyllable(t *testing.T) {
	for typed, want := range map[string]string{
		"ni3 hao3": "nǐ hǎo",
		"ma1":      "mā",
		"ni3 hao":  "nǐ hao", // no tone typed, none marked
		"hello":    "hello",
		"":         "",
	} {
		m := New()
		m.SetMode(ModePinyin)
		m.Focus()
		for _, r := range typed {
			if r == ' ' {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
			} else {
				m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
			}
		}
		if got := m.Value(); got != want {
			t.Errorf("typed %q: value %q, want %q", typed, got, want)
		}
	}
	m := New() // other modes are read as typed
	m.Focus()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ma1")})
	if m.Value() != "ma1" {
		t.Errorf("normal mode: value %q, want ma1", m.Value())
	}
}
