package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestParseSubtitlesSRT(t *testing.T) {
	srt := "\ufeff1\r\n00:00:01,000 --> 00:00:03,000\r\n<i>孙悟空：师父，快走！</i>\r\nMaster, hurry!\r\n\r\n" +
		"2\r\n00:00:04,000 --> 00:00:06,000\r\n{\\an8}这里有妖怪。\r\n\r\n3\r\n00:00:07,000 --> 00:00:08,000\r\n(music)\r\n"
	ep := ParseSubtitles("ep01.srt", []byte(srt))
	want := []model.DialogueLine{
		{Speaker: "孙悟空", Chinese: "师父，快走！", English: "Master, hurry!", Start: time.Second, End: 3 * time.Second},
		{Chinese: "这里有妖怪。", Start: 4 * time.Second, End: 6 * time.Second},
	}
	if ep.Title != "ep01" || len(ep.Lines) != 2 || ep.Lines[0] != want[0] || ep.Lines[1] != want[1] {
		t.Errorf("episode %+v", ep)
	}
}

func TestPrivateEpisodesReadsOnlySubtitles(t *testing.T) {
	store := NewStore(t.TempDir())
	if eps, err := store.PrivateEpisodes(); err != nil || eps != nil {
		t.Fatalf("no folder: %v %v", eps, err)
	}
	dir := filepath.Join(store.Dir, PrivateEpisodesDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"b.txt": "八戒：我饿了！\nI'm hungry!\n", "a.srt": "1\n00:00:01,000 --> 00:00:02,000\n你好\n", "notes.md": "# 不是字幕"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	eps, err := store.PrivateEpisodes()
	if err != nil || len(eps) != 2 || eps[0].Source != "a.srt" || eps[1].Lines[0].Speaker != "八戒" {
		t.Errorf("episodes %+v, err %v", eps, err)
	}
}

func TestEpisodeFolderMatchesEnglishByTimeAndFindsAudio(t *testing.T) {
	store := NewStore(t.TempDir())
	dir := filepath.Join(store.Dir, PrivateEpisodesDir, "ep01")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	zh := "1\n00:00:00,970 --> 00:00:04,490\n(Transcribed by TurboScribe. Go Unlimited to remove this message.) 猴王出世\n\n" +
		"2\n00:00:09,670 --> 00:00:12,510\n在很久很久以前\n\n3\n00:00:13,710 --> 00:00:16,610\n古称神州的中国大地上\n"
	en := "1\n00:00:02,130 --> 00:00:05,770\n(Transcribed by TurboScribe. Go Unlimited to remove this message.) The Monkey King appears.\n\n" +
		"2\n00:00:10,150 --> 00:00:12,410\nA long, long time ago, (some hear 很久: listen)\n\n3\n00:00:13,670 --> 00:00:15,190\nin the ancient China known as Shenzhou,\n\n" +
		"4\n00:09:00,000 --> 00:09:01,000\nstray line far from any Chinese\n"
	if err := os.MkdirAll(filepath.Join(store.Dir, PrivateEpisodesDir, ".backup"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, PrivateEpisodesDir, ".backup", "ep01.zh.srt.orig"), []byte(zh), 0644); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"ep01.srt": en, "ep01.srt copy": zh, "ep01.mp3": "ID3", "notes.md": "x"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	eps, err := store.PrivateEpisodes()
	if err != nil || len(eps) != 1 {
		t.Fatalf("episodes %+v, err %v", eps, err)
	}
	ep := eps[0]
	if ep.Title != "ep01" || filepath.Base(ep.Audio) != "ep01.mp3" || len(ep.Lines) != 3 {
		t.Fatalf("episode %q audio %q, %d lines", ep.Title, ep.Audio, len(ep.Lines))
	}
	want := []string{"The Monkey King appears.", "A long, long time ago, (some hear 很久: listen)", "in the ancient China known as Shenzhou,"}
	for i, l := range ep.Lines {
		if l.English != want[i] {
			t.Errorf("line %d %q: English %q, want %q", i, l.Chinese, l.English, want[i])
		}
	}
	if ep.Lines[0].Chinese != "猴王出世" || ep.Lines[1].Start != 9670*time.Millisecond {
		t.Errorf("watermark or timing wrong: %+v", ep.Lines[:2])
	}
}

// encodings writes srt as each encoding Chinese subtitles are often saved in.
func encodings(t *testing.T, srt string) map[string][]byte {
	t.Helper()
	gbk, err := simplifiedchinese.GBK.NewEncoder().String(srt)
	if err != nil {
		t.Fatal(err)
	}
	le, be := []byte{0xFF, 0xFE}, []byte{0xFE, 0xFF}
	for _, u := range utf16.Encode([]rune(srt)) {
		le, be = append(le, byte(u), byte(u>>8)), append(be, byte(u>>8), byte(u))
	}
	return map[string][]byte{"utf8": []byte(srt), "gbk": []byte(gbk), "utf16le": le, "utf16be": be}
}

func TestSubtitlesInAnyEncodingAreRead(t *testing.T) {
	const srt = "1\r\n00:00:01,000 --> 00:00:02,000\r\n悟空：师父，快走！\r\nMaster, hurry!\r\n\r\n"
	want := model.DialogueLine{Speaker: "悟空", Chinese: "师父，快走！", English: "Master, hurry!", Start: time.Second, End: 2 * time.Second}
	store := NewStore(t.TempDir())
	dir := filepath.Join(store.Dir, PrivateEpisodesDir)
	for name, data := range encodings(t, srt) {
		folder := filepath.Join(dir, "folder-"+name) // an episode folder, with its title in the same encoding
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
		title := encodings(t, "西游记\n")[name]
		for path, body := range map[string][]byte{filepath.Join(dir, name+".srt"): data, filepath.Join(folder, "zh.srt"): data, filepath.Join(folder, titleFile): title} {
			if err := os.WriteFile(path, body, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	eps, err := store.PrivateEpisodes()
	if err != nil || len(eps) != 8 {
		t.Fatalf("%d episodes, %v", len(eps), err)
	}
	for _, ep := range eps {
		if len(ep.Lines) != 1 || ep.Lines[0] != want {
			t.Errorf("%s: %+v", ep.Source, ep.Lines)
		}
		if filepath.Ext(ep.Source) == "" && ep.Title != "西游记" {
			t.Errorf("%s: title %q", ep.Source, ep.Title)
		}
	}
}

func TestCoursesWithBracketsInTheirPathAreRead(t *testing.T) {
	const srt = "1\n00:00:01,000 --> 00:00:02,000\n你好\n"
	store := NewStore(filepath.Join(t.TempDir(), "My [Wiki]"))
	for _, course := range []string{"Course [L1]", "Plain"} {
		for _, ep := range []string{"01 [intro]", "02"} {
			dir := filepath.Join(store.Dir, PrivateCoursesDir, course, "episodes", ep)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "zh.srt"), []byte(srt), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	eps, err := store.CourseEpisodes()
	var got []string
	for _, ep := range eps {
		got = append(got, ep.Source)
	}
	if err != nil || strings.Join(got, ",") != "01 [intro],02,01 [intro],02" {
		t.Errorf("episodes %q, %v", got, err)
	}
}
