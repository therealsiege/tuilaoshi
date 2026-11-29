package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/ui/reader"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
	"github.com/therealsiege/tuilaoshi/mobile"
)

// readerCounts are what one course's texts show in the phone's reader.
type readerCounts struct {
	opened, withAudio, lines, noPinyin, noEnglish, words, wordsNoPinyin int
}

// courseOf is the course of a reading's tag, "Bridge 1 · Lesson 3: ..."
// giving "Bridge 1"; "" for readings that are not a course's.
func courseOf(tag string) string {
	name, rest, ok := strings.Cut(tag, " · ")
	if !ok || !strings.HasPrefix(rest, "Lesson ") {
		return ""
	}
	return name
}

// check opens every course text as the readers do, the phone's (mobile)
// and the Mac's, and prints counts per course: what opened, with audio,
// and what lacks pinyin or English. It writes no progress to the wiki.
func check(wikiDir string) error {
	progress, err := os.MkdirTemp("", "ingest-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(progress) //nolint:errcheck // scratch
	core, err := mobile.Open(wikiDir, progress)
	if err != nil {
		return err
	}
	defer core.Close() //nolint:errcheck // read-only use
	list, err := core.Readings()
	if err != nil {
		return err
	}
	var items []struct{ ID, Tag string }
	if err := json.Unmarshal([]byte(list), &items); err != nil {
		return err
	}
	courses := map[string]*readerCounts{}
	for _, it := range items {
		name := courseOf(it.Tag)
		if name == "" {
			continue
		}
		if courses[name] == nil {
			courses[name] = &readerCounts{}
		}
		if err := countReading(core, it.ID, courses[name]); err != nil {
			return err
		}
	}
	names := make([]string, 0, len(courses))
	for n := range courses {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := courses[n]
		fmt.Printf("phone, %s: %d texts opened, %d with audio; lines %d (no pinyin %d, no English %d); words %d (no pinyin %d)\n",
			n, c.opened, c.withAudio, c.lines, c.noPinyin, c.noEnglish, c.words, c.wordsNoPinyin)
	}

	store := wiki.NewStore(wikiDir)
	store.Progress = progress
	eps, err := store.CourseEpisodes()
	if err != nil {
		return err
	}
	m := reader.New(store).SetSize(100, 40).Refresh()
	macAudio := 0
	for _, ep := range eps {
		if v := m.OpenEpisode(ep).View(); strings.Contains(v, "p: hear this line") {
			macAudio++
		}
	}
	fmt.Printf("mac: %d course texts, %d open with their audio\n", len(eps), macAudio)
	return nil
}

// countReading opens one reading in the phone's reader and counts it.
func countReading(core *mobile.Core, id string, c *readerCounts) error {
	data, err := core.Reading(id)
	if err != nil {
		return err
	}
	var r struct {
		Audio string
		Lines []struct {
			English, Pinyin string
			Tokens          []struct {
				Word   bool
				Pinyin string
			}
		}
	}
	if err := json.Unmarshal([]byte(data), &r); err != nil {
		return err
	}
	c.opened++
	if _, err := os.Stat(r.Audio); err == nil && r.Audio != "" {
		c.withAudio++
	}
	for _, l := range r.Lines {
		c.lines++
		if l.Pinyin == "" {
			c.noPinyin++
		}
		if l.English == "" {
			c.noEnglish++
		}
		for _, t := range l.Tokens {
			if t.Word {
				c.words++
				if t.Pinyin == "" {
					c.wordsNoPinyin++
				}
			}
		}
	}
	return nil
}
