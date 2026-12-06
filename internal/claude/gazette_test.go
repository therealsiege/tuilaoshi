package claude

import "testing"

func TestParseGazette(t *testing.T) {
	zh, en, err := ParseGazette("TEXT: 本报讯：圣僧一行抵达宝象国。\n\n据悉，国王亲自盖印。\nENGLISH: Our report: the holy monk reached Baoxiang.\nWe hear the king stamped the papers himself.\n")
	if err != nil || zh != "本报讯：圣僧一行抵达宝象国。\n据悉，国王亲自盖印。" || en != "Our report: the holy monk reached Baoxiang.\nWe hear the king stamped the papers himself." {
		t.Errorf("%q %q %v", zh, en, err)
	}
	if _, _, err := ParseGazette("ENGLISH: nothing"); err == nil {
		t.Error("an issue without TEXT should fail")
	}
}

// Labels written bold, as headings or with a full-width colon read the
// same as bare ones; a colon in the report itself is no label.
func TestParseGazetteReadsLabelsHoweverWritten(t *testing.T) {
	for _, reply := range []string{
		"**TEXT:** 本报讯：圣僧一行抵达宝象国。\n**ENGLISH:** Our report: the monk arrived.",
		"TEXT：本报讯：圣僧一行抵达宝象国。\nENGLISH：Our report: the monk arrived.",
		"## TEXT:\n本报讯：圣僧一行抵达宝象国。\n## English:\nOur report: the monk arrived.",
	} {
		zh, en, err := ParseGazette(reply)
		if err != nil || zh != "本报讯：圣僧一行抵达宝象国。" || en != "Our report: the monk arrived." {
			t.Errorf("%q: got %q %q %v", reply, zh, en, err)
		}
	}
}
