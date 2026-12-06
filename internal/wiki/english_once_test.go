package wiki

import "testing"

// A bilingual subtitle already gives a line its English: a separate
// English file timed with it doesn't add the same translation again.
func TestABilingualLineKeepsItsOwnEnglish(t *testing.T) {
	ep := ParseSubtitles("x.srt", []byte("1\n00:00:01,000 --> 00:00:03,000\n你好\nHello\n\n2\n00:00:04,000 --> 00:00:06,000\n再见\n"))
	matchEnglish(ep.Lines, parseCues([]byte("1\n00:00:01,000 --> 00:00:03,000\nHello\n\n2\n00:00:04,000 --> 00:00:05,000\nGood\n\n3\n00:00:05,000 --> 00:00:06,000\nbye\n")))
	if len(ep.Lines) != 2 {
		t.Fatalf("%d lines", len(ep.Lines))
	}
	if got := ep.Lines[0].English; got != "Hello" {
		t.Errorf("bilingual line's English %q, want it once", got)
	}
	if got := ep.Lines[1].English; got != "Good bye" {
		t.Errorf("a line with two English cues reads %q, want both joined", got)
	}
}
