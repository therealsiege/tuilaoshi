package mnemonic

import (
	"strings"
	"testing"
)

// parts lists a character's components as written, in order.
func parts(t *testing.T, char string) []string {
	t.Helper()
	d, ok := Lookup(char)
	if !ok {
		t.Fatalf("no decomposition for %s", char)
	}
	var ps []string
	for _, c := range d.Components {
		ps = append(ps, c.Part)
	}
	return ps
}

// 骂 is two mouths over a horse, not two horses over a mouth (#899).
func TestScoldIsTwoMouthsOverAHorse(t *testing.T) {
	if got := strings.Join(parts(t, "骂"), " "); got != "口 口 马" {
		t.Errorf("骂 parts = %s, want 口 口 马", got)
	}
	d, _ := Lookup("骂")
	if strings.Contains(d.Story, "horses") {
		t.Errorf("骂 story still has two horses: %q", d.Story)
	}
}

// 经's right side is 又 over 工, not 圣 (#900).
func TestJingRightSideIsHandOverWork(t *testing.T) {
	if got := strings.Join(parts(t, "经"), " "); got != "纟 又 工" {
		t.Errorf("经 parts = %s, want 纟 又 工", got)
	}
	d, _ := Lookup("经")
	if strings.Contains(strings.ToLower(d.Story), "holy") {
		t.Errorf("经 story still says holy: %q", d.Story)
	}
}

// Every entry is keyed by its own character and has parts and a story.
func TestEntriesAreWellFormed(t *testing.T) {
	for k, d := range All() {
		if d.Character != k {
			t.Errorf("key %s holds %s", k, d.Character)
		}
		if len(d.Components) == 0 || d.Story == "" {
			t.Errorf("%s has no parts or no story", k)
		}
	}
}
