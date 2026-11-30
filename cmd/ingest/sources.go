package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// A source is one book the command can read: how its lessons are read
// (typed text or scanned pages), where each lesson's recordings are, and
// the course its pages are written as.
type source struct {
	course  course
	books   string // the default folder its files are under, in the library
	lessons string // its lessons, the default -lessons
	read    func(o options, tmp string) ([]Lesson, error)
	// audio gives the recordings a lesson's texts are among, and a group
	// naming them, so lessons sharing recordings hear them once.
	audio func(o options, l Lesson, tmp string) (group string, recs []recording, err error)
}

// recording is an mp3 to transcribe, with the name its transcript is
// cached under.
type recording struct{ path, key string }

func library(rel string) string {
	home, _ := os.UserHomeDir() //nolint:errcheck // a default only
	return filepath.Join(home, "Documents/Personal/Kaizen/chinese", rel)
}

var sources = map[string]source{
	"integrated-chinese": {
		course: integratedChinese(1), books: library("I/Integrated Chinese"), lessons: "1-23",
		read: readIC1, audio: ic1Audio,
	},
	"integrated-chinese-2": {
		course: integratedChinese(2), books: library("I/Integrated Chinese"), lessons: "1-20",
		read: readIC2, audio: ic2Audio,
	},
	"bridge": {
		course: bridge, books: library("II"), lessons: "1-15",
		read: readBridge, audio: bridgeAudio,
	},
}

func sourceNames() []string {
	var names []string
	for n := range sources {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ic1Audio: Level 1's CDs, those of the lesson's part (1 to 11, 12 on).
func ic1Audio(o options, l Lesson, _ string) (string, []recording, error) {
	part := 1
	if l.Number > 11 {
		part = 2
	}
	paths, err := partTracks(o.books, part)
	return "part " + strconv.Itoa(part), plainRecordings(paths), err
}

// ic2Audio: Level 2's recordings, two lessons a file.
func ic2Audio(o options, _ Lesson, _ string) (string, []recording, error) {
	paths, err := filepath.Glob(filepath.Join(o.books, "Level 2", "Textbook Audio", "*.mp3"))
	if err == nil && len(paths) == 0 {
		err = fmt.Errorf("no Level 2 recordings under %s", o.books)
	}
	return "level 2", plainRecordings(paths), err
}

func plainRecordings(paths []string) []recording {
	out := make([]recording, len(paths))
	for i, p := range paths {
		out[i] = recording{p, p}
	}
	return out
}

// placeAudio transcribes the recordings of the lessons' texts and finds
// each text's recording among them.
func placeAudio(o options, src source, lessons []Lesson, tmp string) error {
	tracks := map[string][]track{}
	for li := range lessons {
		group, recs, err := src.audio(o, lessons[li], tmp)
		if err != nil {
			return err
		}
		if _, done := tracks[group]; !done {
			tracks[group] = []track{}
			for i, r := range recs {
				tr, err := transcribe(r.path, r.key, o, tmp)
				if err != nil {
					return fmt.Errorf("transcribe %s: %w", filepath.Base(r.path), err)
				}
				tracks[group] = append(tracks[group], tr)
				debugf("  %s: heard %d of %d\n", group, i+1, len(recs))
			}
		}
		for ti := range lessons[li].Texts {
			findAudio(&lessons[li].Texts[ti], tracks[group])
		}
	}
	return nil
}
