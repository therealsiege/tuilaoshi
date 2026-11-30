package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// What -proofread reads: the episodes' subtitles as written, the
// transcripts cached by transcribe, and the OCR cached by scanned.pages.

// cue is one subtitle.
type cue struct {
	start, end time.Duration
	text       string
}

// parseSRT reads subtitles as srt writes them: an index, the times, the
// text on one line (perhaps empty) and a blank line, a cue each.
func parseSRT(s string) ([]cue, error) {
	rows := strings.Split(s, "\n")
	var out []cue
	for i := 0; i+2 < len(rows); i += 4 {
		if n, err := strconv.Atoi(rows[i]); err != nil || n != len(out)+1 {
			return nil, fmt.Errorf("cue %d: no index", len(out)+1)
		}
		a, b, ok := strings.Cut(rows[i+1], " --> ")
		if !ok {
			return nil, fmt.Errorf("cue %d: no times", len(out)+1)
		}
		start, err1 := parseSRTTime(a)
		end, err2 := parseSRTTime(b)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("cue %d: bad times", len(out)+1)
		}
		out = append(out, cue{start, end, rows[i+2]})
	}
	return out, nil
}

// parseSRTTime reads "01:02:03,456".
func parseSRTTime(s string) (time.Duration, error) {
	var h, m, sec, ms int
	if _, err := fmt.Sscanf(s, "%d:%d:%d,%d", &h, &m, &sec, &ms); err != nil {
		return 0, err
	}
	return time.Duration(((h*60+m)*60+sec)*1000+ms) * time.Millisecond, nil
}

// splitSpeaker takes the speaker off a Chinese subtitle ("王朋：你好").
// The line's pinyin, a syllable a character of the line alone, tells a
// speaker from a colon of the text; failing that, a short name before
// the first colon is the speaker's.
func splitSpeaker(zh, pin string) (speaker, chinese string) {
	sp, rest, ok := strings.Cut(zh, "：")
	if !ok || sp == "" {
		return "", zh
	}
	n := len(pinyin.Syllables(pin))
	switch {
	case n == hanOf(rest) && n != hanOf(zh):
		return sp, rest
	case n == hanOf(zh):
		return "", zh
	case len([]rune(sp)) <= 4 && strings.IndexFunc(sp, func(r rune) bool { return !isHan(r) && r != '·' }) < 0:
		return sp, rest
	}
	return "", zh
}

// readEpisode reads an episode's subtitles back into lines.
func readEpisode(dir string) (*proofEpisode, error) {
	ep := &proofEpisode{dir: dir}
	for name, into := range map[string]*[]cue{"zh.srt": &ep.zh, "pinyin.srt": &ep.pin, "en.srt": &ep.en} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if *into, err = parseSRT(string(data)); err != nil {
			return nil, fmt.Errorf("%s/%s: %w", filepath.Base(dir), name, err)
		}
	}
	if len(ep.pin) != len(ep.zh) || len(ep.en) != len(ep.zh) {
		return nil, fmt.Errorf("%s: subtitles of different lengths", filepath.Base(dir))
	}
	for i, z := range ep.zh {
		sp, zh := splitSpeaker(z.text, ep.pin[i].text)
		ep.lines = append(ep.lines, Line{Speaker: sp, Chinese: zh, Pinyin: ep.pin[i].text, English: ep.en[i].text})
	}
	return ep, nil
}

// writeEpisode writes an episode's Chinese and pinyin subtitles again,
// as episode does, its times unchanged.
func writeEpisode(ep *proofEpisode) error {
	lines := make([]Line, len(ep.lines))
	for i, l := range ep.lines {
		l.Start, l.End = ep.zh[i].start, ep.zh[i].end
		lines[i] = l
	}
	files := map[string]string{
		"zh.srt": srt(lines, func(x Line) string {
			if x.Speaker != "" {
				return x.Speaker + "：" + x.Chinese
			}
			return x.Chinese
		}),
		"pinyin.srt": srt(lines, func(x Line) string { return x.Pinyin }),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(ep.dir, name), []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

// transcriptCache is where transcribe keeps a recording's transcript.
func transcriptCache(cache, key string) string {
	sum := sha1.Sum([]byte(key))
	return filepath.Join(cache, hex.EncodeToString(sum[:8])+".json")
}

// cachedTrack is a recording's transcript from the cache, if it is there;
// the track is named by its key.
func cachedTrack(cache string, r recording) (track, bool) {
	data, err := os.ReadFile(transcriptCache(cache, r.key))
	if err != nil {
		return track{}, false
	}
	var segs []segment
	if json.Unmarshal(data, &segs) != nil {
		return track{}, false
	}
	return newTrack(r.key, segs), true
}

// lowConf is below what Vision gives the pieces it is sure of; its
// accurate reader gives 0.3, 0.5 or 1.
const lowConf = 0.5

// confIndex reads every page the OCR cache holds and gives each run of
// three Chinese characters Vision read (in simplified characters) the
// highest confidence of the pieces it was read in; a piece of fewer
// characters is kept whole.
func confIndex(cache, tmp string) (map[string]float32, error) {
	pages, err := filepath.Glob(filepath.Join(cache, "ocr", "*", "p*.json"))
	if err != nil {
		return nil, err
	}
	var texts []string
	var confs []float32
	for _, p := range pages {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var page ocrPage
		if json.Unmarshal(data, &page) != nil {
			continue
		}
		for _, o := range page.Obs {
			if hanOf(o.T) > 0 {
				texts = append(texts, strings.ReplaceAll(o.T, "\n", " "))
				confs = append(confs, o.C)
			}
		}
	}
	idx := map[string]float32{}
	if len(texts) == 0 {
		return idx, nil
	}
	simple, err := simplifyStrings(texts, tmp)
	if err != nil {
		return nil, err
	}
	for i, t := range simple {
		for _, g := range trigrams(hanOnly(t)) {
			idx[g] = max(idx[g], confs[i])
		}
	}
	return idx, nil
}

// trigrams are a text's runs of three characters, or the text itself
// when it is shorter.
func trigrams(rs []rune) []string {
	if len(rs) < 3 {
		return []string{string(rs)}
	}
	out := make([]string, 0, len(rs)-2)
	for i := 0; i+3 <= len(rs); i++ {
		out = append(out, string(rs[i:i+3]))
	}
	return out
}

// lowChars marks the characters of a line Vision read with low
// confidence: those all of whose runs it read are low. A character in no
// run Vision read (a line joined across pieces) is not marked.
func lowChars(han []rune, idx map[string]float32) []bool {
	best := make([]float32, len(han))
	found := make([]bool, len(han))
	n := min(3, len(han))
	for s := 0; s+n <= len(han); s++ {
		c, ok := idx[string(han[s:s+n])]
		if !ok {
			continue
		}
		for k := s; k < s+n; k++ {
			best[k], found[k] = max(best[k], c), true
		}
	}
	low := make([]bool, len(han))
	for k := range han {
		low[k] = found[k] && best[k] < lowConf
	}
	return low
}
