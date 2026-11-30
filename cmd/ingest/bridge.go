package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// Bridge, volume 1: a scanned DjVu book, its recordings an mp3 a lesson
// ("12 урок.mp3", in a folder of each CD) in a RAR archive beside it.
const (
	bridgeBook = "Bridge A Practical Intermediate Chinese Course I.djvu"
	bridgeRAR  = "Bridge A Practical Intermediate Chinese Course I Audio.rar"
)

// bridgeAudio takes the lesson's recording out of the archive (all of
// them, once, into scratch) and gives it.
func bridgeAudio(o options, l Lesson, tmp string) (string, []recording, error) {
	rar := filepath.Join(o.books, bridgeRAR)
	dir := filepath.Join(tmp, "bridge-audio")
	if _, err := os.Stat(dir); err != nil {
		if _, err := run("unar", "-q", "-D", "-o", dir, rar); err != nil {
			return "", nil, err
		}
		evict(rar)
	}
	name := strconv.Itoa(l.Number) + " урок.mp3"
	found := ""
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == name {
			found = path
		}
		return err
	})
	if err != nil {
		return "", nil, err
	}
	if found == "" {
		return "", nil, fmt.Errorf("lesson %d: no recording %q in the archive", l.Number, name)
	}
	return "lesson " + strconv.Itoa(l.Number), []recording{{found, rar + "#" + name}}, nil
}
