// Command contentcheck checks the game's content files (the YAML in
// internal/journey/content) the way a proofreader without a native
// speaker would start: it reads every file the game loads, strictly, and
// reports
//
//   - keys the game has no field for (typos, misplaced fields);
//   - Chinese lines missing the English or pinyin that their siblings
//     give (a K beside K_english, a list item without the english or
//     pinyin the other items have), and parallel lists of unequal length;
//   - traditional characters (the game is in simplified);
//   - pinyin format errors: tone numbers in display text, look-alike or
//     combining marks, words that aren't pinyin, a mark on the wrong
//     vowel, syllables that don't pair with the Chinese, and 一/不
//     written in their changed tones (the repo writes yī and bù);
//   - duplicate ids.
//
// It prints one finding a line, file:line: kind: message, and exits 1 if
// there are any.
//
//	go run ./cmd/contentcheck [-content internal/journey/content]
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"gopkg.in/yaml.v3"
)

func main() {
	dir := flag.String("content", "internal/journey/content", "the content folder")
	flag.Parse()
	findings, err := checkDir(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "contentcheck:", err)
		os.Exit(2)
	}
	for _, f := range findings {
		fmt.Println(f)
	}
	fmt.Fprintf(os.Stderr, "contentcheck: %d files, %d findings\n", len(journey.ContentFileNames()), len(findings))
	if len(findings) > 0 {
		os.Exit(1)
	}
}

// finding is one problem at a line of a file.
type finding struct {
	file string
	line int
	kind string
	msg  string
}

func (f finding) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", f.file, f.line, f.kind, f.msg)
}

// checkDir checks every content file the game loads, read from dir.
func checkDir(dir string) ([]finding, error) {
	var out []finding
	for _, name := range journey.ContentFileNames() {
		file := name + ".yaml"
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return nil, err
		}
		out = append(out, checkFile(file, name, data)...)
	}
	return out, nil
}

// checkFile checks one file's text.
func checkFile(file, name string, data []byte) []finding {
	var out []finding
	if err := journey.DecodeContentFile(name, data); err != nil {
		out = append(out, schemaFindings(file, err)...)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return append(out, finding{file, 0, "yaml", err.Error()})
	}
	c := &checker{file: file, groups: map[string][]*yaml.Node{}, parent: map[*yaml.Node]int{}}
	c.walk(&root, "")
	c.checkGroups()
	out = append(out, c.out...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].line < out[j].line })
	return out
}

var yamlLine = regexp.MustCompile(`^\s*line (\d+): (.*)$`)

// schemaFindings turns a strict decode's error into one finding a line:
// "field X not found" is a key the game ignores, often a colon left
// unquoted in a flow mapping ({meaning: to boil, to cook}).
func schemaFindings(file string, err error) []finding {
	var te *yaml.TypeError
	if !errors.As(err, &te) {
		return []finding{{file, 0, "schema", err.Error()}}
	}
	var out []finding
	for _, e := range te.Errors {
		line, msg := 0, e
		if m := yamlLine.FindStringSubmatch(e); m != nil {
			line, _ = strconv.Atoi(m[1]) //nolint:errcheck // the regexp matched digits
			msg = m[2]
		}
		out = append(out, finding{file, line, "schema", msg + " (a key the game has no field for; quote a value holding \": \" or \", \" in a flow mapping)"})
	}
	return out
}
