package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/ui/reader"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
	"github.com/therealsiege/tuilaoshi/mobile"
)

// check opens every course dialogue as the readers do, the phone's
// (mobile) and the Mac's, and prints counts: what opened, with audio,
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
	var opened, withAudio, lines, words, noPinyin, noEnglish, wordsNoPinyin int
	for _, it := range items {
		if !strings.HasPrefix(it.Tag, courseName) {
			continue
		}
		data, err := core.Reading(it.ID)
		if err != nil {
			return err
		}
		var r struct {
			Audio string
			Lines []struct {
				English, Pinyin string
				EndMs           int64
				Tokens          []struct {
					Word   bool
					Pinyin string
				}
			}
		}
		if err := json.Unmarshal([]byte(data), &r); err != nil {
			return err
		}
		opened++
		if _, err := os.Stat(r.Audio); err == nil && r.Audio != "" {
			withAudio++
		}
		for _, l := range r.Lines {
			lines++
			if l.Pinyin == "" {
				noPinyin++
			}
			if l.English == "" {
				noEnglish++
			}
			for _, t := range l.Tokens {
				if t.Word {
					words++
					if t.Pinyin == "" {
						wordsNoPinyin++
					}
				}
			}
		}
	}
	fmt.Printf("phone: %d course dialogues opened, %d with audio; lines %d (no pinyin %d, no English %d); words %d (no pinyin %d)\n",
		opened, withAudio, lines, noPinyin, noEnglish, words, wordsNoPinyin)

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
	fmt.Printf("mac: %d course dialogues, %d open with their audio\n", len(eps), macAudio)
	return nil
}
