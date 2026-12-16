package input

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestIsValidSyllable(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"ni3", true},
		{"zhong1", true}, // two-letter initial
		{"shi4", true},
		{"lv4", true},
		{"a", true}, // no initial
		{"ang4", true},
		{"er2", true},
		{"xue2", true},
		{"yue4", true},
		{"bue4", false},
		{"zh", false}, // initial only
		{"x", false},
		{"qq", false},
		{"3", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsValidSyllable(tt.in); got != tt.want {
			t.Errorf("IsValidSyllable(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestComposingHidesPlaceholder(t *testing.T) {
	m := NewWithDict(NewDict())
	m.SetPlaceholder("type here")
	m.SetMode(ModeChinese)
	m.Focus()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if v := m.View(); strings.Contains(v, "type here") {
		t.Errorf("placeholder shown while composing: %q", v)
	}
}

func typeKeys(m Model, keys ...tea.KeyMsg) Model {
	for _, k := range keys {
		m, _ = m.Update(k)
	}
	return m
}

func TestPinyinModeMarksXueAndYue(t *testing.T) {
	m := New()
	m.SetMode(ModePinyin)
	m.Focus()
	for _, w := range []string{"xue2", "yue4", "jue2", "que4"} {
		m = typeKeys(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(w)}, tea.KeyMsg{Type: tea.KeySpace})
	}
	if got, want := m.Value(), "xué yuè jué què "; got != want {
		t.Errorf("value %q, want %q", got, want)
	}
}

func TestASpaceGoesInAtTheCursor(t *testing.T) {
	m := New()
	m.SetMode(ModePinyin)
	m.Focus()
	m.SetValue("ni3hao3")
	m.Inner().SetCursor(3)
	m = typeKeys(m, tea.KeyMsg{Type: tea.KeySpace})
	// The box as typed; Value() would mark the last syllable too (#813).
	if m.Inner().Value() != "nǐ hao3" || m.Cursor() != 3 {
		t.Errorf("box %q, cursor %d; want the space after nǐ", m.Inner().Value(), m.Cursor())
	}
	m = typeKeys(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.Value() != "nǐ hǎo" {
		t.Errorf("value %q after enter, want nǐ hǎo", m.Value())
	}
}

func TestACharacterGoesInAtTheCursor(t *testing.T) {
	dict := NewDict()
	dict.add("a", Candidate{Char: "阿"})
	m := NewWithDict(dict)
	m.SetMode(ModeChinese)
	m.Focus()
	m.SetValue("你好")
	m.Inner().SetCursor(1)
	m = typeKeys(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}, tea.KeyMsg{Type: tea.KeySpace})
	if m.Value() != "你阿好" || m.Cursor() != 2 {
		t.Errorf("value %q, cursor %d; want 你阿好 with the cursor after 阿", m.Value(), m.Cursor())
	}
}

func TestCandidatePages(t *testing.T) {
	dict := NewDict()
	chars := []rune("一二三四五六七八九十")
	for i, c := range chars {
		if i < candidatesPerPage {
			dict.add("a", Candidate{Char: string(c)}) // a full page and no more
		}
		dict.add("b", Candidate{Char: string(c)})
	}
	right := tea.KeyMsg{Type: tea.KeyRight}
	for _, tt := range []struct {
		letter, want string
		pick         tea.KeyType
	}{
		{"a", "一", tea.KeySpace},
		{"b", "十", tea.KeySpace},
		{"b", "十", tea.KeyEnter},
	} {
		m := NewWithDict(dict)
		m.SetMode(ModeChinese)
		m.Focus()
		m = typeKeys(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.letter)}, right)
		if !strings.Contains(m.View(), "1."+tt.want) {
			t.Errorf("%s: the page after → doesn't start with %s: %q", tt.letter, tt.want, m.View())
		}
		if m = typeKeys(m, tea.KeyMsg{Type: tt.pick}); m.Value() != tt.want {
			t.Errorf("%s: picked %q, want %s", tt.letter, m.Value(), tt.want)
		}
	}
}
