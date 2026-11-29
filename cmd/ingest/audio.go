package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

// track is one recording of the CDs with what whisper heard in it.
type track struct {
	path     string
	duration time.Duration
	heard    []timedChar
}

// segment is a stretch of a transcript, as cached.
type segment struct {
	From, To int64 // milliseconds
	Text     string
}

// partTracks lists the recordings of a part of Level 1 (1 or 2).
func partTracks(books string, part int) ([]string, error) {
	return filepath.Glob(filepath.Join(books, "Level1", fmt.Sprintf("Part %d", part), "Audio CDs", "CD*", "*.mp3"))
}

// transcribe gives what whisper hears in a recording, from the cache when
// it has been heard before; key names the recording in the cache (its
// path, or for a recording taken out of an archive, the archive's path and
// its name in it). The recording is given back to iCloud after.
func transcribe(path, key string, o options, tmp string) (track, error) {
	sum := sha1.Sum([]byte(key))
	cached := filepath.Join(o.cache, hex.EncodeToString(sum[:8])+".json")
	var segs []segment
	if data, err := os.ReadFile(cached); err == nil && json.Unmarshal(data, &segs) == nil {
		return newTrack(path, segs), nil
	}
	wav := filepath.Join(tmp, "track.wav")
	if _, err := run("ffmpeg", "-v", "error", "-y", "-i", path, "-ar", "16000", "-ac", "1", wav); err != nil {
		return track{}, err
	}
	evict(path)
	base := filepath.Join(tmp, "track")
	if _, err := run("whisper-cli", "-np", "-m", o.model, "-l", "zh", "-oj", "-of", base, "-f", wav); err != nil {
		return track{}, err
	}
	data, err := os.ReadFile(base + ".json")
	if err != nil {
		return track{}, err
	}
	var out struct {
		Transcription []struct {
			Offsets struct{ From, To int64 } `json:"offsets"`
			Text    string                   `json:"text"`
		} `json:"transcription"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return track{}, fmt.Errorf("whisper output for %s: %w", filepath.Base(path), err)
	}
	texts := make([]string, len(out.Transcription))
	for i, s := range out.Transcription {
		texts[i] = trim(s.Text)
		segs = append(segs, segment{From: s.Offsets.From, To: s.Offsets.To})
	}
	if len(texts) > 0 {
		simple, err := simplifyStrings(texts, tmp)
		if err != nil {
			return track{}, err
		}
		for i := range segs {
			segs[i].Text = simple[i]
		}
	}
	if err := os.MkdirAll(o.cache, 0700); err != nil {
		return track{}, err
	}
	data, err = json.Marshal(segs)
	if err == nil {
		err = os.WriteFile(cached, data, 0600)
	}
	return newTrack(path, segs), err
}

// newTrack spreads each segment's time over its characters.
func newTrack(path string, segs []segment) track {
	t := track{path: path}
	for _, s := range segs {
		rs := hanOnly(s.Text)
		from, to := time.Duration(s.From)*time.Millisecond, time.Duration(s.To)*time.Millisecond
		t.duration = max(t.duration, to)
		for i, r := range rs {
			step := (to - from) / time.Duration(len(rs))
			t.heard = append(t.heard, timedChar{r, from + step*time.Duration(i), from + step*time.Duration(i+1)})
		}
	}
	return t
}

// findAudio picks the recording of a text and times its lines in it. A
// text is recorded more than once (at different speeds); of the tracks
// matching it nearly best, the one of middle length is taken, at the
// speed of the class.
func findAudio(t *Text, tracks []track) bool {
	var text []rune
	for _, l := range t.Lines {
		text = append(text, hanOnly(l.Chinese)...)
	}
	if len(text) == 0 {
		return false
	}
	type cand struct {
		i, matched int
	}
	var cands []cand
	best := 0
	for i, tr := range tracks {
		_, m := localAlign(text, tr.heard)
		cands = append(cands, cand{i, m})
		best = max(best, m)
	}
	if best*2 < len(text) {
		return false
	}
	var near []int
	for _, c := range cands {
		if c.matched*100 >= best*85 {
			near = append(near, c.i)
		}
	}
	sort.Slice(near, func(a, b int) bool { return tracks[near[a]].duration < tracks[near[b]].duration })
	tr := tracks[near[(len(near)-1)/2]]
	start, end, ok := timeLines(t.Lines, tr.heard)
	if ok {
		t.Audio = &Clip{Source: tr.path, Start: start, End: end}
	}
	return ok
}

// cutClip writes a text's stretch of its recording as an mp3.
func cutClip(c *Clip, out string) error {
	secs := func(d time.Duration) string { return strconv.FormatFloat(d.Seconds(), 'f', 3, 64) }
	_, err := run("ffmpeg", "-v", "error", "-y", "-ss", secs(c.Start), "-i", c.Source, "-t", secs(c.End-c.Start),
		"-ac", "1", "-c:a", "libmp3lame", "-q:a", "5", out)
	evict(c.Source)
	return err
}
