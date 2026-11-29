package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// run runs a command, returning its output, or an error with its stderr.
func run(name string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// lessonText reads an RTF lesson as plain text in simplified characters,
// its pinyin in standard tone marks. tmp is a scratch folder.
func lessonText(rtf, tmp string) (string, error) {
	txt := filepath.Join(tmp, "lesson.txt")
	if _, err := run("textutil", "-convert", "txt", "-output", txt, rtf); err != nil {
		return "", err
	}
	text, err := simplify(txt, tmp)
	if err != nil {
		return "", err
	}
	if legacyFont(text) {
		text = decodeLegacy(text)
	}
	return text, nil
}

// simplify converts a text file's traditional characters to simplified.
func simplify(path, tmp string) (string, error) {
	out := filepath.Join(tmp, "simplified.txt")
	if _, err := run("opencc", "-c", "t2s.json", "-i", path, "-o", out); err != nil {
		return "", err
	}
	data, err := os.ReadFile(out)
	return string(data), err
}

// simplifyStrings converts strings to simplified characters in one call.
func simplifyStrings(ss []string, tmp string) ([]string, error) {
	in := filepath.Join(tmp, "strings.txt")
	joined := strings.Join(ss, "\n")
	if err := os.WriteFile(in, []byte(joined), 0600); err != nil {
		return nil, err
	}
	text, err := simplify(in, tmp)
	if err != nil {
		return nil, err
	}
	out := strings.Split(text, "\n")
	if len(out) != len(ss) {
		return nil, fmt.Errorf("opencc returned %d lines for %d", len(out), len(ss))
	}
	return out, nil
}

// Some lessons were typed in an old pinyin font: each vowel's four tones
// are four accented Latin letters (à á â ã for ā á ǎ à). Such a file has
// those letters and none of the real tone marks.
var legacyTones = map[rune]rune{
	'à': 'ā', 'â': 'ǎ', 'ã': 'à',
	'è': 'ē', 'ê': 'ě', 'ë': 'è',
	'ì': 'ī', 'î': 'ǐ', 'ï': 'ì',
	'ò': 'ō', 'ô': 'ǒ', 'õ': 'ò',
	'ù': 'ū', 'û': 'ǔ', 'ö': 'ǔ', 'ø': 'ù', 'ü': 'ù',
}

func legacyFont(text string) bool {
	return strings.ContainsAny(text, "ãëïõ") && !strings.ContainsAny(text, "āǎēěīǐōǒūǔ")
}

func decodeLegacy(text string) string {
	return strings.Map(func(r rune) rune {
		if t, ok := legacyTones[r]; ok {
			return t
		}
		return r
	}, text)
}

// evict gives an iCloud file's download back, keeping it in the cloud.
// Files outside iCloud (a recording taken out of an archive into scratch)
// are left alone.
func evict(path string) {
	if !strings.Contains(path, "/Documents/") {
		return
	}
	if _, err := run("brctl", "evict", path); err != nil {
		fmt.Fprintln(os.Stderr, "ingest: evict:", err)
	}
}
