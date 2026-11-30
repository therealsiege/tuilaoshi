package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// -proofread checks the written episodes of the scanned courses against
// the recordings: every line timed from its recording is compared with
// what whisper heard in its stretch of it (see proofalign.go), from the
// transcripts cached when the course was ingested, so nothing is heard
// again. Each episode's recording and timing are found again exactly as
// ingest found them; an episode whose timing can't be reproduced is left.
// Fixes are written to its subtitles, with the changed lines' pinyin
// spelled anew, and to the vocabulary examples quoting them; the lines
// to look at go in a report under wiki/private. It prints counts only.

// proofSource is a scanned course -proofread reads.
type proofSource struct {
	name   string // its source
	prefix string // its episodes' folders' prefix
}

var proofSources = []proofSource{{"integrated-chinese-2", "ic2-"}, {"bridge", "br1-"}}

// proofReport is the report's file under the wiki: not a page (.md), so
// the game doesn't read it.
const proofReport = "private/proofread-report.txt"

// proofCounts are one course's counts.
type proofCounts struct {
	episodes, reproduced, noTranscript   int
	lines, compared, agree, homophones   int
	fixedLines, fixedChars, flaggedLines int
	flaggedChars, misheard, examples     int
	unheard                              int // only characters whisper heard nothing for
	claudeFixed                          int
}

// proofEpisode is one episode as read back from its subtitles.
type proofEpisode struct {
	dir         string
	zh, pin, en []cue
	lines       []Line
	changed     bool
}

// proofLineItem is one compared line and what was found in it.
type proofLineItem struct {
	ep       *proofEpisode
	i        int
	han      []rune
	heard    []rune
	low      []bool
	findings []finding
	fixedHan []rune
}

func proofread(o options, only string) error {
	if only != "" && !slices.ContainsFunc(proofSources, func(ps proofSource) bool { return ps.name == only }) {
		return fmt.Errorf("-proofread reads the scanned courses only: integrated-chinese-2 or bridge, not %q", only)
	}
	tmp, err := os.MkdirTemp("", "ingest-proof-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // scratch
	tool, err := ocrTool(o.cache)
	if err != nil {
		return err
	}
	conf, err := confIndex(o.cache, tmp)
	if err != nil {
		return err
	}
	k := proofKnow{known: knownWords(o.wiki), visual: lookalikes()}
	var report strings.Builder
	for _, ps := range proofSources {
		if only != "" && only != ps.name {
			continue
		}
		src := sources[ps.name]
		books := o.books
		if books == "" || only == "" {
			books = src.books
		}
		eps, items, c, err := compareCourse(o, ps, src, books, conf)
		if err != nil {
			return fmt.Errorf("%s: %w", ps.name, err)
		}
		if err := decide(o, items, &k, tool, &c); err != nil {
			return err
		}
		if !o.dry {
			if err := applyFixes(o, src.course, eps, items, tool, &c); err != nil {
				return err
			}
		}
		printProof(ps.name, c)
		writeProofReport(&report, ps.name, c, items)
	}
	if o.dry {
		return nil
	}
	p := filepath.Join(o.wiki, proofReport)
	return os.WriteFile(p, []byte(report.String()), 0600)
}

// compareCourse reads a course's episodes back and lines each timed line
// up with its stretch of transcript.
func compareCourse(o options, ps proofSource, src source, books string, conf map[string]float32) ([]*proofEpisode, []*proofLineItem, proofCounts, error) {
	var c proofCounts
	dirs, err := filepath.Glob(filepath.Join(o.wiki, src.course.courseDir(), "episodes", ps.prefix+"l*"))
	if err != nil {
		return nil, nil, c, err
	}
	sort.Strings(dirs)
	groups := map[string][]track{}
	var eps []*proofEpisode
	var items []*proofLineItem
	for _, dir := range dirs {
		if _, err := os.Stat(filepath.Join(dir, "audio.mp3")); err != nil {
			continue // no recording: no line is timed
		}
		ep, err := readEpisode(dir)
		if err != nil {
			return nil, nil, c, err
		}
		c.episodes++
		c.lines += len(ep.lines)
		lesson, _ := strconv.Atoi(digits.FindString(strings.TrimPrefix(filepath.Base(dir), ps.prefix))) //nolint:errcheck // 0 finds no recording
		group, recs := proofRecordings(ps.name, books, lesson)
		if _, done := groups[group]; !done {
			for _, r := range recs {
				if tr, ok := cachedTrack(o.cache, r); ok {
					groups[group] = append(groups[group], tr)
				}
			}
		}
		if len(groups[group]) == 0 {
			c.noTranscript++
			continue
		}
		tr, timed, ok := timedAgain(ep, groups[group])
		if !ok {
			continue
		}
		c.reproduced++
		eps = append(eps, ep)
		for i, w := range lineWindows(timed, tr.heard) {
			if !timed[i].Timed || w == nil {
				continue
			}
			han := hanOnly(ep.lines[i].Chinese)
			items = append(items, &proofLineItem{ep: ep, i: i, han: han, heard: w, low: lowChars(han, conf)})
		}
	}
	return eps, items, c, nil
}

// proofRecordings gives the recordings a lesson's texts were found among,
// as ingest gave them (bridgeAudio, ic2Audio), by their cache keys.
func proofRecordings(name, books string, lesson int) (string, []recording) {
	if name == "bridge" {
		n := strconv.Itoa(lesson) + " урок.mp3"
		return "lesson " + strconv.Itoa(lesson), []recording{{n, filepath.Join(books, bridgeRAR) + "#" + n}}
	}
	_, recs, _ := ic2Audio(options{books: books}, Lesson{}, "") //nolint:errcheck // none found is no transcript
	return "level 2", recs
}

// timedAgain finds the episode's recording and timing as ingest did: the
// track findAudio picks, else any whose timing gives the subtitles'
// to the millisecond. It returns the track and the lines timed in it.
func timedAgain(ep *proofEpisode, tracks []track) (track, []Line, bool) {
	same := func(lines []Line) bool {
		for i, l := range lines {
			if l.Start.Milliseconds() != ep.zh[i].start.Milliseconds() || l.End.Milliseconds() != ep.zh[i].end.Milliseconds() {
				return false
			}
		}
		return true
	}
	t := Text{Lines: append([]Line(nil), ep.lines...)}
	if findAudio(&t, tracks) && same(t.Lines) {
		for _, tr := range tracks {
			if tr.path == t.Audio.Source {
				return tr, t.Lines, true
			}
		}
	}
	for _, tr := range tracks {
		lines := append([]Line(nil), ep.lines...)
		if _, _, ok := timeLines(lines, tr.heard); ok && same(lines) {
			return tr, lines, true
		}
	}
	return track{}, nil, false
}

// lineWindows gives each line the stretch of transcript it was heard in:
// from after the last character matched in the lines before it to before
// the first matched in the lines after, no wider than its own matched
// characters and those it left unmatched at either end (and two more).
// A line with nothing matched has none.
func lineWindows(lines []Line, heard []timedChar) [][]rune {
	var text []rune
	var owner []int
	for i, l := range lines {
		for _, r := range hanOnly(l.Chinese) {
			text = append(text, r)
			owner = append(owner, i)
		}
	}
	at, _ := localAlign(text, heard)
	first := make([]int, len(lines))
	last := make([]int, len(lines))
	lead := make([]int, len(lines))
	trail := make([]int, len(lines))
	for i := range lines {
		first[i], last[i] = -1, -1
	}
	for c, j := range at {
		i := owner[c]
		switch {
		case j >= 0 && first[i] < 0:
			first[i], last[i] = j, j
		case j >= 0:
			last[i], trail[i] = j, 0
		case first[i] < 0:
			lead[i]++
		default:
			trail[i]++
		}
	}
	out := make([][]rune, len(lines))
	prevLast := -1
	for i := range lines {
		if first[i] < 0 {
			continue
		}
		nextFirst := len(heard)
		for n := i + 1; n < len(lines); n++ {
			if first[n] >= 0 {
				nextFirst = first[n]
				break
			}
		}
		lo := max(prevLast+1, first[i]-lead[i]-2, 0)
		hi := min(nextFirst-1, last[i]+trail[i]+2, len(heard)-1)
		for j := lo; j <= hi; j++ {
			out[i] = append(out[i], heard[j].r)
		}
		prevLast = last[i]
	}
	return out
}

// decide compares each line and sorts what differs; the characters'
// readings come from the wiki's and the system's pinyin.
func decide(o options, items []*proofLineItem, k *proofKnow, tool string, c *proofCounts) error {
	seen := map[rune]bool{}
	var chars []string
	for _, it := range items {
		for _, rs := range [][]rune{it.han, it.heard} {
			for _, r := range rs {
				if !seen[r] {
					seen[r] = true
					chars = append(chars, string(r))
				}
			}
		}
	}
	read := map[rune][]string{}
	if len(chars) > 0 {
		sys, err := systemPinyin(tool, chars)
		if err != nil {
			return err
		}
		d := courseDict(o.wiki, nil)
		for i, s := range chars {
			r := []rune(s)[0]
			read[r] = []string{toneless(sys[i]), toneless(d.Char(r))}
		}
	}
	k.readings = func(r rune) []string { return read[r] }
	for _, it := range items {
		var agree bool
		it.fixedHan, agree, it.findings = proofLine(it.han, it.heard, it.low, *k)
		c.compared++
		switch {
		case agree:
			c.agree++
		case len(it.findings) == 0:
			c.unheard++
		}
		countFindings(it, c)
	}
	return nil
}

func countFindings(it *proofLineItem, c *proofCounts) {
	kinds := map[findingKind]int{}
	for _, f := range it.findings {
		kinds[f.Kind]++
	}
	c.fixedChars += kinds[fixed]
	c.flaggedChars += kinds[flagged]
	if kinds[fixed] > 0 {
		c.fixedLines++
	}
	if kinds[flagged] > 0 {
		c.flaggedLines++
	}
	if len(it.findings) > 0 && kinds[homophone] == len(it.findings) {
		c.homophones++
	}
	if kinds[misheard] > 0 && kinds[fixed]+kinds[flagged] == 0 {
		c.misheard++
	}
}

// knownWords are the words of the wiki's pages (the courses' vocabulary
// among them) and of the frequency list.
func knownWords(wikiDir string) map[string]bool {
	known := map[string]bool{}
	_ = filepath.Walk(wikiDir, func(path string, info os.FileInfo, err error) error { //nolint:errcheck // best effort
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if p, err := wiki.ParsePage(path, data); err == nil {
			for _, c := range wiki.CardsFromPages([]wikiPage{p}) {
				known[string(hanOnly(c.Chinese))] = true
			}
		}
		return nil
	})
	if list, err := wiki.NewStore(wikiDir).Frequency(); err == nil {
		for _, w := range list {
			known[string(hanOnly(w.Word))] = true
		}
	}
	delete(known, "")
	return known
}

// respell gives lines their pinyin as ingest did (spellCourse).
func respell(tool string, zh []string) ([]string, error) {
	if len(zh) == 0 {
		return nil, nil
	}
	return systemPinyin(tool, zh)
}

// withHan puts a line's corrected Chinese characters back among its
// punctuation and other text.
func withHan(text string, han []rune) string {
	var b strings.Builder
	i := 0
	for _, r := range text {
		if isHan(r) && i < len(han) {
			r = han[i]
			i++
		}
		b.WriteRune(r)
	}
	return b.String()
}
