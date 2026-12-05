package wiki

import (
	"os"
	"path/filepath"
	"testing"
)

// A subtitle with two speakers in one cue gives each of them their own
// line of pinyin, not both on the first.
func TestTwoSpeakersInOneCueEachKeepTheirPinyin(t *testing.T) {
	dir := t.TempDir()
	cue := "1\n00:00:01,000 --> 00:00:03,000\n"
	for name, body := range map[string]string{
		"zh.srt":     cue + "王：你好。\n李：你好吗？\n",
		"pinyin.srt": cue + "Nǐ hǎo.\nNǐ hǎo ma?\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ep, err := readEpisodeDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ep.Lines) != 2 {
		t.Fatalf("lines %+v; want two", ep.Lines)
	}
	if got := ep.Lines[0].Pinyin; got != "Nǐ hǎo." {
		t.Errorf("first speaker's pinyin %q; want %q", got, "Nǐ hǎo.")
	}
	if got := ep.Lines[1].Pinyin; got != "Nǐ hǎo ma?" {
		t.Errorf("second speaker's pinyin %q; want %q", got, "Nǐ hǎo ma?")
	}
}
