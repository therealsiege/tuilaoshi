// Command ingest brings a course the learner owns into the private wiki.
// Its sources:
//
//   - integrated-chinese: Integrated Chinese Level 1 (Parts 1 and 2), read
//     from its RTF lessons and audio CDs;
//   - integrated-chinese-2: Integrated Chinese Level 2, scanned lessons
//     (PDF) read by OCR, and its recordings;
//   - bridge: Bridge, A Practical Intermediate Chinese Course 1, a scanned
//     DjVu book read by OCR, and its recordings in a RAR archive.
//
// Per lesson it writes the texts as episodes the reader plays (Chinese,
// pinyin and English subtitles timed to the recording, and the audio cut
// from it), a vocabulary page whose words become cards, grammar pages (or
// links to the wiki's own), and a course index. Everything goes under
// wiki/private/courses, which is git-ignored: the courses are copyrighted.
//
//	go run ./cmd/ingest -source NAME [-books DIR] [-wiki wiki] [-lessons 1-23] [-dry]
//	go run ./cmd/ingest -check [-wiki wiki]
//	go run ./cmd/ingest -proofread [-source NAME] [-wiki wiki] [-dry] [-claude]
//	go run ./cmd/ingest -publish [-prune] [-wiki wiki]
//
// It needs textutil, opencc, ffmpeg and whisper-cli; scanned books also
// pdftoppm or ddjvu, unar and swiftc (see ocr.go). It gives each iCloud
// file back (brctl evict) once read, and prints counts only. -publish
// uploads the written courses to the game's server, for allow-listed
// accounts only, with the Mac's pairing (tuilaoshi -pair); the phone
// downloads them from there.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/remote"
)

// options are the command's settings.
type options struct {
	books, wiki, cache, model string
	from, to                  int
	dry, audio, translate     bool
	claude                    bool // with -proofread, Claude judges the flagged lines
}

func main() {
	home, _ := os.UserHomeDir() //nolint:errcheck // a default only
	var o options
	source := flag.String("source", "", "the course to ingest: "+strings.Join(sourceNames(), ", "))
	flag.StringVar(&o.books, "books", "", "the course's folder (default: its folder in the library)")
	flag.StringVar(&o.wiki, "wiki", "wiki", "the wiki directory")
	flag.StringVar(&o.cache, "cache", filepath.Join(home, "Library/Caches/tuilaoshi/ingest"), "where transcripts of the recordings are kept")
	flag.StringVar(&o.model, "model", filepath.Join(home, ".local/share/whisper/ggml-large-v3-turbo-q5_0.bin"), "the whisper model")
	lessons := flag.String("lessons", "", "the lessons, e.g. 1-11 or 5 (default: all)")
	flag.BoolVar(&o.dry, "dry", false, "read the lessons and print counts, writing nothing")
	flag.BoolVar(&o.audio, "audio", true, "cut and time the audio")
	flag.BoolVar(&o.translate, "translate", true, "have Claude write English the book doesn't give")
	checkOnly := flag.Bool("check", false, "open the written course in the readers and print counts")
	proof := flag.Bool("proofread", false, "check the scanned courses' timed lines against their recordings' transcripts and fix the scan's misreadings")
	flag.BoolVar(&o.claude, "claude", false, "with -proofread, have Claude judge the lines left flagged")
	publishOnly := flag.Bool("publish", false, "upload the written courses to the game's server for the phone, only changed files")
	prune := flag.Bool("prune", false, "with -publish, also delete files from the server that are gone here")
	flag.Parse()
	if *proof {
		if err := proofread(o, *source); err != nil {
			fmt.Fprintln(os.Stderr, "ingest:", err)
			os.Exit(1)
		}
		return
	}
	if *publishOnly {
		path, err := remote.SavedPath()
		if err == nil {
			err = publish(o.wiki, *prune, path)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "ingest:", err)
			os.Exit(1)
		}
		return
	}
	if *checkOnly {
		if err := check(o.wiki); err != nil {
			fmt.Fprintln(os.Stderr, "ingest:", err)
			os.Exit(1)
		}
		return
	}
	src, ok := sources[*source]
	if !ok {
		fmt.Fprintln(os.Stderr, "ingest: give -source", strings.Join(sourceNames(), " or "))
		os.Exit(2)
	}
	if o.books == "" {
		o.books = src.books
	}
	if *lessons == "" {
		*lessons = src.lessons
	}
	var err error
	if o.from, o.to, err = lessonRange(*lessons); err == nil {
		err = ingest(o, src)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ingest:", err)
		os.Exit(1)
	}
}

func lessonRange(s string) (from, to int, err error) {
	a, b, found := strings.Cut(s, "-")
	if from, err = strconv.Atoi(a); err != nil {
		return 0, 0, fmt.Errorf("lessons %q: %w", s, err)
	}
	to = from
	if found {
		if to, err = strconv.Atoi(b); err != nil {
			return 0, 0, fmt.Errorf("lessons %q: %w", s, err)
		}
	}
	return from, to, nil
}

var digits = regexp.MustCompile(`\d+`)

// lessonFiles finds Level 1's RTF lessons by number. The RTFs are the
// edition typed in traditional characters; they are read in simplified.
func lessonFiles(books string) (map[int]string, error) {
	files := map[int]string{}
	for _, part := range []string{"Part 1", "Part 2"} {
		matches, err := filepath.Glob(filepath.Join(books, "Level1", part, "Textbook", "*", "*.rtf"))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			if n, err := strconv.Atoi(digits.FindString(filepath.Base(m))); err == nil && n > 0 {
				files[n] = m
			}
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no RTF lessons under %s", books)
	}
	return files, nil
}

func ingest(o options, src source) error {
	tmp, err := os.MkdirTemp("", "ingest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // scratch
	lessons, err := src.read(o, tmp)
	if err != nil {
		return err
	}
	if o.dry {
		for _, l := range lessons {
			printCounts(l)
		}
		return nil
	}
	return build(o, src, lessons, tmp)
}

// readIC1 reads Level 1's lessons from their RTF files.
func readIC1(o options, tmp string) ([]Lesson, error) {
	files, err := lessonFiles(o.books)
	if err != nil {
		return nil, err
	}
	var numbers []int
	for n := range files {
		if n >= o.from && n <= o.to {
			numbers = append(numbers, n)
		}
	}
	sort.Ints(numbers)
	var lessons []Lesson
	for _, n := range numbers {
		text, err := lessonText(files[n], tmp)
		evict(files[n])
		if err != nil {
			return nil, fmt.Errorf("lesson %d: %w", n, err)
		}
		debugf("L%02d\n", n)
		lessons = append(lessons, parseLesson(text, 1, n))
	}
	return lessons, nil
}

// printCounts reports a lesson's parse in numbers only.
func printCounts(l Lesson) {
	fmt.Printf("L%02d title=%t zh=%t pin=%t texts=%d grammar=%d", l.Number, l.Title != "", l.TitleZh != "", l.TitlePin != "", len(l.Texts), len(l.Grammar))
	for _, t := range l.Texts {
		noPin, noEn := 0, 0
		for _, line := range t.Lines {
			if line.Pinyin == "" {
				noPin++
			}
			if line.English == "" {
				noEn++
			}
		}
		fmt.Printf(" | lines=%d narr=%t vocab=%d noPin=%d noEn=%d", len(t.Lines), t.Narrative, len(t.Vocab), noPin, noEn)
	}
	ex, exNoPin, exNoEn := 0, 0, 0
	for _, g := range l.Grammar {
		for _, e := range g.Examples {
			ex++
			if e.Pinyin == "" {
				exNoPin++
			}
			if e.English == "" {
				exNoEn++
			}
		}
	}
	fmt.Printf(" | ex=%d exNoPin=%d exNoEn=%d", ex, exNoPin, exNoEn)
	if l.OCR.lines > 0 {
		fmt.Printf(" | ocr=%d low=%d", l.OCR.lines, l.OCR.low)
	}
	fmt.Println()
}
