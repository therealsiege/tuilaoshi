package wiki

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	xunicode "golang.org/x/text/encoding/unicode"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// PrivateEpisodesDir holds subtitle files the learner adds from shows they
// own. It is git-ignored: the files stay on the learner's machine. A file
// is an episode; so is a folder holding Chinese subtitles, optionally
// English subtitles and the episode's audio.
const PrivateEpisodesDir = "private/episodes"

// PrivateCoursesDir holds courses the learner owns, each a folder with
// its pages and an episodes folder of dialogues (see readEpisodeDir). It
// is git-ignored too.
const PrivateCoursesDir = "private/courses"

var audioExts = map[string]bool{".mp3": true, ".m4a": true, ".wav": true, ".aac": true, ".ogg": true}

// PrivateEpisodes reads the learner's episodes, sorted by name. A missing
// folder means none.
func (s *Store) PrivateEpisodes() ([]model.Episode, error) {
	dir := filepath.Join(s.Dir, PrivateEpisodesDir)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return s.CourseEpisodes()
	}
	if err != nil {
		return nil, fmt.Errorf("read private episodes: %w", err)
	}
	var episodes []model.Episode
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue // hidden: backups, system files
		}
		path := filepath.Join(dir, e.Name())
		var ep model.Episode
		switch ext := strings.ToLower(filepath.Ext(e.Name())); {
		case e.IsDir():
			ep, err = readEpisodeDir(path)
		case ext == ".srt" || ext == ".txt":
			var data []byte
			data, err = readText(path)
			ep = ParseSubtitles(e.Name(), data)
		default:
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read episode %s: %w", e.Name(), err)
		}
		if len(ep.Lines) > 0 {
			episodes = append(episodes, ep)
		}
	}
	sort.Slice(episodes, func(i, j int) bool { return episodes[i].Source < episodes[j].Source })
	courses, err := s.CourseEpisodes()
	return append(episodes, courses...), err
}

// CourseEpisodes reads the dialogues of the learner's courses, in course
// and then folder order (folders are named to sort by lesson). A course
// downloaded into Content is read from there, in place of the wiki's copy.
func (s *Store) CourseEpisodes() ([]model.Episode, error) {
	courses := map[string]string{} // course folder name -> the folder read
	for _, root := range []string{s.Content, s.Dir} {
		if root == "" {
			continue
		}
		found, err := subfolders(filepath.Join(root, PrivateCoursesDir))
		if err != nil {
			return nil, err
		}
		for _, c := range found {
			if _, seen := courses[filepath.Base(c)]; !seen {
				courses[filepath.Base(c)] = c
			}
		}
	}
	names := make([]string, 0, len(courses))
	for name := range courses {
		names = append(names, name)
	}
	sort.Strings(names)
	var episodes []model.Episode
	for _, name := range names {
		dirs, err := subfolders(filepath.Join(courses[name], "episodes"))
		if err != nil {
			return nil, err
		}
		for _, dir := range dirs {
			ep, err := readEpisodeDir(dir)
			if err != nil {
				return nil, fmt.Errorf("read course episode %s: %w", filepath.Base(dir), err)
			}
			if len(ep.Lines) > 0 {
				episodes = append(episodes, ep)
			}
		}
	}
	return episodes, nil
}

// subfolders lists the folders in dir that aren't hidden, by name, following
// links. A missing dir has none. It lists rather than globs, so a [ or ] in
// a name is only a name.
func subfolders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", dir, err)
	}
	var out []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			out = append(out, path)
		}
	}
	return out, nil
}

// Files of an episode folder with a meaning of their own: the pinyin of
// each line (timed like the dialogue), and the title with the course name.
const (
	pinyinSubs = "pinyin.srt"
	titleFile  = "title.txt"
)

// readMeta reads an episode folder's title file: its title, then the
// course it belongs to.
func readMeta(data []byte) (title, course string) {
	lines := strings.SplitN(strings.TrimSpace(string(data)), "\n", 3)
	title = strings.TrimSpace(lines[0])
	if len(lines) > 1 {
		course = strings.TrimSpace(lines[1])
	}
	return title, course
}

// matchPinyin gives each line the pinyin cue that starts with it (the
// pinyin file is timed with the dialogue, cue for cue). A cue holding two
// speakers' lines gives each its own line of pinyin when the counts match;
// otherwise the cue's pinyin goes, joined, to the first.
func matchPinyin(lines []model.DialogueLine, cues []cue) {
	for _, c := range cues {
		var same []int // lines of this cue still without pinyin
		for i := range lines {
			if lines[i].Start == c.start && lines[i].Pinyin == "" {
				same = append(same, i)
			}
		}
		switch {
		case len(same) == 0:
		case len(same) > 1 && len(same) == len(c.lines):
			for k, i := range same {
				lines[i].Pinyin = c.lines[k]
			}
		default:
			lines[same[0]].Pinyin = strings.Join(c.lines, " ")
		}
	}
}

// readEpisodeDir builds one episode from a folder: the subtitle file with
// the most Chinese is the dialogue, another subtitle file supplies English
// by timing, and an audio file plays each line.
func readEpisodeDir(dir string) (model.Episode, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return model.Episode{}, err
	}
	type subs struct {
		name     string
		data     []byte
		han, all int // Chinese characters, and letters of any script
	}
	var files []subs
	var pinyinData []byte
	audio, title, course := "", filepath.Base(dir), ""
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if e.Name() == titleFile || e.Name() == pinyinSubs {
			data, err := readText(path)
			if err != nil {
				return model.Episode{}, err
			}
			if e.Name() == pinyinSubs {
				pinyinData = data
			} else if t, c := readMeta(data); t != "" {
				title, course = t, c
			}
			continue
		}
		if audioExts[strings.ToLower(filepath.Ext(e.Name()))] {
			audio = path
			continue
		}
		data, err := readText(path)
		if err != nil {
			return model.Episode{}, err
		}
		if cueTiming.Match(data) { // any subtitle file, whatever its extension ("x.srt copy")
			files = append(files, subs{e.Name(), data, hanCount(string(data)), letterCount(string(data))})
		}
	}
	if len(files) == 0 {
		return model.Episode{}, nil
	}
	sort.Slice(files, func(i, j int) bool { return files[i].han > files[j].han })
	ep := ParseSubtitles(filepath.Base(dir), files[0].data)
	ep.Title, ep.Source, ep.Audio, ep.Course = title, filepath.Base(dir), audio, course
	for _, f := range files[1:] {
		// English subtitles: Chinese is at most a sprinkling (a name in a note).
		if f.han*20 <= f.all {
			matchEnglish(ep.Lines, parseCues(f.data))
		}
	}
	if pinyinData != nil {
		matchPinyin(ep.Lines, parseCues(pinyinData))
	}
	return ep, nil
}

// readText reads a subtitle or title file as UTF-8 text, whatever it was
// saved as: UTF-16 with a byte order mark, UTF-8, or else GB18030 (which
// reads GBK and GB2312 too), as Chinese subtitles often are.
func readText(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return decodeText(data), nil
}

// decodeText turns text in any of readText's encodings into UTF-8; text it
// can't decode is returned as it is.
func decodeText(data []byte) []byte {
	var out []byte
	var err error
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}) || bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		out, err = xunicode.UTF16(xunicode.LittleEndian, xunicode.ExpectBOM).NewDecoder().Bytes(data)
	case utf8.Valid(data):
		return data
	default:
		out, err = simplifiedchinese.GB18030.NewDecoder().Bytes(data)
	}
	if err != nil {
		return data
	}
	return out
}

var (
	cueTiming  = regexp.MustCompile(`-->`)
	timing     = regexp.MustCompile(`(\d+):(\d+):(\d+)[,.](\d+)\s*-->\s*(\d+):(\d+):(\d+)[,.](\d+)`)
	markupTags = regexp.MustCompile(`<[^>]*>|\{[^}]*\}|\(Transcribed by [^)]*\)`)
)

// cue is one subtitle: when it shows and its text lines.
type cue struct {
	start, end time.Duration
	lines      []string
}

// parseCues reads the cues of an .srt file.
func parseCues(data []byte) []cue {
	var cues []cue
	var cur *cue
	for _, raw := range strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(markupTags.ReplaceAllString(raw, ""))
		if m := timing.FindStringSubmatch(line); m != nil {
			cues = append(cues, cue{start: clockTime(m[1:5]), end: clockTime(m[5:9])})
			cur = &cues[len(cues)-1]
			continue
		}
		if line == "" {
			cur = nil
			continue
		}
		if cur != nil { // text after a timing line (cue numbers come before it)
			cur.lines = append(cur.lines, line)
		}
	}
	return cues
}

// clockTime reads [hours minutes seconds milliseconds] from a subtitle
// timing; the timing pattern guarantees they are digits.
func clockTime(hmsMs []string) time.Duration {
	units := []time.Duration{time.Hour, time.Minute, time.Second, time.Millisecond}
	var d time.Duration
	for i, s := range hmsMs {
		if n, err := strconv.Atoi(s); err == nil {
			d += time.Duration(n) * units[i]
		}
	}
	return d
}

// ParseSubtitles reads an .srt file (or a .txt with one line per line) into
// an episode. Lines with Chinese become spoken lines, timed by their
// subtitle; a line without Chinese right after one, in the same subtitle,
// is taken as its English (bilingual subtitles). A "Speaker：line" prefix
// names the speaker.
func ParseSubtitles(name string, data []byte) model.Episode {
	ep := model.Episode{Title: strings.TrimSuffix(name, filepath.Ext(name)), Source: name}
	cues := parseCues(data)
	if len(cues) == 0 { // plain text: one cue per paragraph
		for _, para := range strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"), "\n\n") {
			var c cue
			for _, l := range strings.Split(para, "\n") {
				if l = strings.TrimSpace(markupTags.ReplaceAllString(l, "")); l != "" {
					c.lines = append(c.lines, l)
				}
			}
			cues = append(cues, c)
		}
	}
	for _, c := range cues {
		translatable := false // the previous line was Chinese in this subtitle
		for _, line := range c.lines {
			if !hasHan(line) {
				if translatable {
					ep.Lines[len(ep.Lines)-1].English = line
				}
				translatable = false
				continue
			}
			translatable = true
			dl := model.DialogueLine{Chinese: line, Start: c.start, End: c.end}
			if who, said, ok := strings.Cut(line, "："); ok && len([]rune(who)) <= 6 && hasHan(said) {
				dl.Speaker, dl.Chinese = strings.TrimSpace(who), strings.TrimSpace(said)
			}
			ep.Lines = append(ep.Lines, dl)
		}
	}
	return ep
}

// matchEnglish gives each English subtitle to the Chinese line it overlaps
// most in time (the two files are timed separately), or the nearest line.
// A line a bilingual subtitle already translated keeps its own English.
func matchEnglish(lines []model.DialogueLine, english []cue) {
	if len(lines) == 0 {
		return
	}
	own := make([]bool, len(lines))
	for i, l := range lines {
		own[i] = l.English != ""
	}
	for _, en := range english {
		text := strings.Join(en.lines, " ")
		if text == "" {
			continue
		}
		best, bestScore := 0, time.Duration(-1<<62)
		for i, l := range lines {
			score := min(l.End, en.end) - max(l.Start, en.start) // overlap; negative is the gap
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		if bestScore < -2*time.Second {
			continue // nothing near it
		}
		switch {
		case own[best]: // its own cue translated it
		case lines[best].English == "":
			lines[best].English = text
		default:
			lines[best].English += " " + text
		}
	}
}

func hasHan(s string) bool { return hanCount(s) > 0 }

func letterCount(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

func hanCount(s string) int {
	n := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			n++
		}
	}
	return n
}
