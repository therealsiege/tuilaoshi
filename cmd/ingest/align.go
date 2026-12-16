package main

import (
	"math"
	"strings"
	"time"
)

// alignEnglish gives each Chinese line its English. When the book breaks
// the two into the same number of units they pair one to one; otherwise
// they are aligned by length (as sentence aligners do), joining two or
// three units on either side (more when one side has over three times the
// other's), so that every line has English. Lines joined
// are spoken by one speaker.
func alignEnglish(lines []Line, en []string) []Line {
	if len(en) == 0 || len(lines) == 0 {
		return lines
	}
	if len(en) == len(lines) {
		for i := range lines {
			lines[i].English = en[i]
		}
		return lines
	}
	totH, totE := 0.0, 0.0
	for _, l := range lines {
		totH += float64(max(hanOf(l.Chinese), 1))
	}
	for _, e := range en {
		totE += float64(max(latinOf(e), 1))
	}
	share := func(n int, tot float64) float64 { return float64(max(n, 1)) / tot }
	n, m := len(lines), len(en)
	moves := [][2]int{{1, 1}, {1, 2}, {2, 1}, {1, 3}, {3, 1}, {2, 2}}
	// Past three to one, joins as wide as the counts need, so there is
	// always a path and no text is left without English.
	for k := 4; k <= (m+n-1)/n; k++ {
		moves = append(moves, [2]int{1, k})
	}
	for k := 4; k <= (n+m-1)/m; k++ {
		moves = append(moves, [2]int{k, 1})
	}
	inf := math.Inf(1)
	cost := make([][]float64, n+1)
	back := make([][][2]int, n+1)
	for i := range cost {
		cost[i] = make([]float64, m+1)
		back[i] = make([][2]int, m+1)
		for j := range cost[i] {
			cost[i][j] = inf
		}
	}
	cost[0][0] = 0
	for i := 0; i <= n; i++ {
		for j := 0; j <= m; j++ {
			if math.IsInf(cost[i][j], 1) {
				continue
			}
			for _, mv := range moves {
				ni, nj := i+mv[0], j+mv[1]
				if ni > n || nj > m {
					continue
				}
				h, e := 0, 0
				speakers := map[string]bool{}
				for _, l := range lines[i:ni] {
					h += hanOf(l.Chinese)
					speakers[l.Speaker] = true
				}
				for _, s := range en[j:nj] {
					e += latinOf(s)
				}
				c := math.Abs(math.Log(share(e, totE) / share(h, totH)))
				if mv != [2]int{1, 1} {
					c += 0.4
				}
				if len(speakers) > 1 {
					c += 5
				}
				if cost[i][j]+c < cost[ni][nj] {
					cost[ni][nj], back[ni][nj] = cost[i][j]+c, mv
				}
			}
		}
	}
	if math.IsInf(cost[n][m], 1) {
		return lines
	}
	var out []Line
	for i, j := n, m; i > 0; {
		mv := back[i][j]
		joined := lines[i-mv[0]]
		for _, l := range lines[i-mv[0]+1 : i] {
			joined.Chinese += l.Chinese
			joined.Pinyin = trim(joined.Pinyin + " " + l.Pinyin)
		}
		joined.English = strings.Join(en[j-mv[1]:j], " ")
		out = append([]Line{joined}, out...)
		i, j = i-mv[0], j-mv[1]
	}
	return out
}

// timedChar is a character of a transcript and when it was heard.
type timedChar struct {
	r          rune
	start, end time.Duration
}

// localAlign finds where text is read in a transcript (Smith-Waterman on
// characters): for each character of text, the index of the transcript
// character it matched, or -1. It also reports how many matched.
func localAlign(text []rune, heard []timedChar) ([]int, int) {
	n, m := len(text), len(heard)
	const match, miss, gap = 3, -1, -1
	score := make([][]int32, n+1)
	for i := range score {
		score[i] = make([]int32, m+1)
	}
	bi, bj, best := 0, 0, int32(0)
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			d := score[i-1][j-1] + miss
			if text[i-1] == heard[j-1].r {
				d = score[i-1][j-1] + match
			}
			s := max(0, d, score[i-1][j]+gap, score[i][j-1]+gap)
			score[i][j] = s
			if s > best {
				bi, bj, best = i, j, s
			}
		}
	}
	at := make([]int, n)
	for i := range at {
		at[i] = -1
	}
	matched := 0
	for i, j := bi, bj; i > 0 && j > 0 && score[i][j] > 0; {
		s := score[i][j]
		switch {
		case text[i-1] == heard[j-1].r && s == score[i-1][j-1]+match:
			at[i-1] = j - 1
			matched++
			i, j = i-1, j-1
		case s == score[i-1][j-1]+miss:
			i, j = i-1, j-1
		case s == score[i-1][j]+gap:
			i--
		default:
			j--
		}
	}
	return at, matched
}

// timeLines times each line from the transcript characters its own
// characters matched, relative to clip start; a line with too few
// matches is timed between its neighbours by its length. It returns the
// clip (the span of the matched speech) within the recording.
func timeLines(lines []Line, heard []timedChar) (clipStart, clipEnd time.Duration, ok bool) {
	var text []rune
	owner := []int{}
	for i, l := range lines {
		for _, r := range hanOnly(l.Chinese) {
			text = append(text, r)
			owner = append(owner, i)
		}
	}
	at, matched := localAlign(text, heard)
	if len(text) == 0 || matched*2 < len(text) {
		return 0, 0, false
	}
	first, last := -1, -1
	type span struct {
		start, end time.Duration
		n, total   int
	}
	spans := make([]span, len(lines))
	for c, j := range at {
		spans[owner[c]].total++
		if j < 0 {
			continue
		}
		if first < 0 {
			first = j
		}
		last = j
		s := &spans[owner[c]]
		if s.n == 0 {
			s.start = heard[j].start
		}
		s.end = heard[j].end
		s.n++
	}
	clipStart = max(0, heard[first].start-400*time.Millisecond)
	clipEnd = heard[last].end + 700*time.Millisecond
	for i := range lines {
		s := spans[i]
		if s.n > 0 && s.n*10 >= s.total*3 && s.end > s.start {
			lines[i].Start, lines[i].End, lines[i].Timed = s.start-clipStart, s.end-clipStart, true
		}
	}
	fillUntimed(lines, clipEnd-clipStart)
	return clipStart, clipEnd, true
}

// fillUntimed times the untimed lines in each gap between timed ones,
// sharing the gap by their characters, and keeps every start after the
// one before (so cues stay in order).
func fillUntimed(lines []Line, length time.Duration) {
	for i := 0; i < len(lines); {
		if lines[i].Timed {
			i++
			continue
		}
		j := i
		for j < len(lines) && !lines[j].Timed {
			j++
		}
		from, to := time.Duration(0), length
		if i > 0 {
			from = lines[i-1].End
		}
		if j < len(lines) {
			to = lines[j].Start
		}
		if to < from {
			to = from
		}
		total := 0
		for _, l := range lines[i:j] {
			total += max(hanOf(l.Chinese), 1)
		}
		at := from
		for k := i; k < j; k++ {
			d := (to - from) * time.Duration(max(hanOf(lines[k].Chinese), 1)) / time.Duration(total)
			lines[k].Start, lines[k].End = at, at+d
			at += d
		}
		i = j
	}
	for i := range lines {
		if i > 0 && lines[i].Start <= lines[i-1].Start {
			lines[i].Start = lines[i-1].Start + time.Millisecond
		}
		if lines[i].End <= lines[i].Start {
			lines[i].End = lines[i].Start + 500*time.Millisecond
		}
	}
}
