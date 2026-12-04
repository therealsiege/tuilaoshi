package claude

import "testing"

func TestParseComponents(t *testing.T) {
	got := ParseComponents("河 氵 可\n想 相 心\n人 人\nnoise\n猫 犭 苗", []string{"河", "想", "人"})
	if len(got) != 3 || len(got["河"]) != 2 || got["河"][0] != "氵" || len(got["人"]) != 1 || got["猫"] != nil {
		t.Errorf("parsed %v", got)
	}
}

// A one-part character answered as just itself is kept, so the forge
// doesn't ask about it again every round.
func TestParseComponentsKeepsAOnePartCharacter(t *testing.T) {
	got := ParseComponents("人\n水 水\n河 氵 可\n猫", []string{"人", "水", "河"})
	if len(got) != 3 || len(got["人"]) != 1 || got["人"][0] != "人" || len(got["水"]) != 1 || got["猫"] != nil {
		t.Errorf("parsed %v", got)
	}
}

func TestParseIdiomTurn(t *testing.T) {
	got, _, _ := parseIdiomTurn("VALID: yes\nNOTE: Chains on 天.\nPLAYED: 天长地久 | tiān cháng dì jiǔ | everlasting\nREPLY: 久别重逢 | jiǔ bié chóng féng | to meet after a long parting\n")
	if !got.Valid || got.Played.Text != "天长地久" || got.Reply.Text != "久别重逢" || got.Reply.Meaning == "" || got.Note == "" {
		t.Errorf("parsed %+v", got)
	}
	if got, _, _ := parseIdiomTurn("VALID: no\nNOTE: Not an idiom.\nPLAYED: none\nREPLY: none"); got.Valid || got.Reply.Text != "" || got.Played.Text != "" {
		t.Errorf("parsed %+v", got)
	}
}
