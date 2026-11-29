package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// episodeDir names a text's episode folder so they sort by lesson.
func (w writer) episodeDir(l Lesson, k int) string {
	if w.c.dir == "integrated-chinese" {
		return fmt.Sprintf("episodes/ic%d-l%02d-%d", l.Level, l.Number, k+1)
	}
	return fmt.Sprintf("episodes/%s-l%02d-%d", w.c.id, l.Number, k+1)
}

func srtTime(d time.Duration) string {
	ms := d.Milliseconds()
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

// srt writes one subtitle file: a cue a line, its text from text(line).
func srt(lines []Line, text func(Line) string) string {
	var b strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, srtTime(l.Start), srtTime(l.End), strings.ReplaceAll(text(l), "\n", " "))
	}
	return b.String()
}

// untimed spaces out the lines of a text with no recording, at a slow
// reading pace, so the files still read as subtitles.
func untimed(lines []Line) {
	at := time.Duration(0)
	for i := range lines {
		d := time.Duration(max(hanOf(lines[i].Chinese), 2)) * 350 * time.Millisecond
		lines[i].Start, lines[i].End, lines[i].Timed = at, at+d, false
		at += d + 300*time.Millisecond
	}
}

// episode writes a text as an episode folder the reader opens: Chinese,
// English and pinyin subtitles timed alike, a title file and the audio.
func (w writer) episode(l Lesson, k int) error {
	t := l.Texts[k]
	dir := w.path(w.episodeDir(l, k))
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if t.Audio == nil {
		untimed(t.Lines)
	} else if err := cutClip(t.Audio, filepath.Join(dir, "audio.mp3")); err != nil {
		return err
	}
	files := map[string]string{
		"zh.srt": srt(t.Lines, func(x Line) string {
			if x.Speaker != "" {
				return x.Speaker + "：" + x.Chinese
			}
			return x.Chinese
		}),
		"en.srt":     srt(t.Lines, func(x Line) string { return x.English }),
		"pinyin.srt": srt(t.Lines, func(x Line) string { return x.Pinyin }),
		"title.txt": fmt.Sprintf("Lesson %d · %s\n%s · Lesson %d: %s\n",
			l.Number, t.Title, w.c.name, l.Number, l.Title),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}
