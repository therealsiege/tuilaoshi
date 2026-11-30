package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// applyFixes writes the corrected lines: their episodes' Chinese and
// pinyin subtitles, and the vocabulary examples quoting them. With
// -claude, Claude first judges the flagged characters.
func applyFixes(o options, crs course, eps []*proofEpisode, items []*proofLineItem, tool string, c *proofCounts) error {
	if o.claude {
		n, err := claudeProof(items)
		if err != nil {
			return err
		}
		c.claudeFixed = n
	}
	var changed []*proofLineItem
	var zh []string
	for _, it := range items {
		if string(it.fixedHan) == string(it.han) {
			continue
		}
		changed = append(changed, it)
		zh = append(zh, withHan(it.ep.lines[it.i].Chinese, it.fixedHan))
	}
	pin, err := respell(tool, zh)
	if err != nil {
		return err
	}
	var swaps []string
	for n, it := range changed {
		l := &it.ep.lines[it.i]
		swaps = append(swaps, exampleLead(l.Chinese, l.Pinyin), exampleLead(zh[n], pin[n]))
		l.Chinese, l.Pinyin = zh[n], pin[n]
		it.ep.changed = true
	}
	for _, ep := range eps {
		if ep.changed {
			if err := writeEpisode(ep); err != nil {
				return err
			}
		}
	}
	if len(swaps) == 0 {
		return nil
	}
	n, err := fixExamples(filepath.Join(o.wiki, crs.courseDir(), "vocabulary"), swaps)
	c.examples = n
	return err
}

// exampleLead is how a vocabulary page quotes a line, before its English.
func exampleLead(zh, pin string) string { return cell(zh) + " (" + cell(pin) + ")" }

// fixExamples puts the corrected lines into the vocabulary pages'
// examples, reporting how many it changed.
func fixExamples(dir string, swaps []string) (int, error) {
	pages, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return 0, err
	}
	total := 0
	for _, p := range pages {
		data, err := os.ReadFile(p)
		if err != nil {
			return total, err
		}
		s := string(data)
		n := 0
		for i := 0; i+1 < len(swaps); i += 2 {
			n += strings.Count(s, swaps[i])
			s = strings.ReplaceAll(s, swaps[i], swaps[i+1])
		}
		if n == 0 {
			continue
		}
		if err := os.WriteFile(p, []byte(s), 0644); err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

// printProof prints a course's counts.
func printProof(name string, c proofCounts) {
	fmt.Printf("proofread %s: episodes %d (timing reproduced %d, no transcript %d), lines %d, timed lines compared %d\n",
		name, c.episodes, c.reproduced, c.noTranscript, c.lines, c.compared)
	fmt.Printf("  agreeing %d, differing only by whisper homophones %d, only where whisper misheard %d, only by characters unheard %d\n",
		c.agree, c.homophones, c.misheard, c.unheard)
	fmt.Printf("  fixed %d lines (%d characters), flagged %d lines (%d characters), vocabulary examples updated %d",
		c.fixedLines, c.fixedChars, c.flaggedLines, c.flaggedChars, c.examples)
	if c.claudeFixed > 0 {
		fmt.Printf(", fixed by Claude %d", c.claudeFixed)
	}
	fmt.Println()
}

// writeProofReport writes a course's counts and its fixed and flagged
// lines into the report (under wiki/private: it quotes the book).
func writeProofReport(b *strings.Builder, name string, c proofCounts, items []*proofLineItem) {
	fmt.Fprintf(b, "# %s\n\nepisodes %d, timing reproduced %d, no transcript %d; lines %d, compared %d, agreeing %d; homophones only %d, misheard only %d, unheard only %d\n",
		name, c.episodes, c.reproduced, c.noTranscript, c.lines, c.compared, c.agree, c.homophones, c.misheard, c.unheard)
	fmt.Fprintf(b, "fixed %d lines (%d characters), flagged %d lines (%d characters), examples updated %d, by Claude %d\n\n",
		c.fixedLines, c.fixedChars, c.flaggedLines, c.flaggedChars, c.examples, c.claudeFixed)
	for _, it := range items {
		var notes []string
		for _, f := range it.findings {
			if f.Kind != fixed && f.Kind != flagged {
				continue
			}
			why := []string{}
			if f.Visual {
				why = append(why, "looks alike")
			}
			if f.Low {
				why = append(why, "low confidence")
			}
			if f.BothWords {
				why = append(why, "both make words")
			}
			kind := "flagged"
			if f.Kind == fixed {
				kind = "fixed"
			}
			notes = append(notes, fmt.Sprintf("%s char %d: scan %c, heard %c (%s)", kind, f.At+1, f.OCR, f.Heard, strings.Join(why, ", ")))
		}
		if len(notes) == 0 {
			continue
		}
		fmt.Fprintf(b, "%s cue %d\n  scan:  %s\n  heard: %s\n", filepath.Base(it.ep.dir), it.i+1, string(it.han), string(it.heard))
		for _, n := range notes {
			fmt.Fprintf(b, "  %s\n", n)
		}
		b.WriteString("\n")
	}
}
