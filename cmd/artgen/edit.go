package main

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const editNote = "Edit the first attached picture; do not paint a new one. %s Change only that. Leave everything else in the picture exactly as it is: the same composition and framing, the same figures in the same poses, the same faces, costumes, colours, light, background and painting style."

const editRefNote = "The other attached pictures, in order, are the approved designs of %s, for reference only: make the part you change match them exactly, and copy nothing else from them into the picture."

// ratios are the aspect ratios Gemini paints.
var ratios = []string{"1:1", "2:3", "3:2", "3:4", "4:3", "4:5", "5:4", "9:16", "16:9", "21:9"}

// fix is a targeted edit: one picture, a narrow instruction saying what to
// change in it, and the characters whose approved designs show how the
// changed part should look.
type fix struct {
	Kind, Name, Text string
	With             []string         // Chinese names; empty is everyone the picture is kept to (no one, with a Part)
	Region           *image.Rectangle // only this part is sent and replaced; nil is the whole picture
	Before           string           // the old picture is kept as NAME.BEFORE.png
	Feather          int              // a region's edit fades in over this many pixels inside its edges
	Part             []byte           // an approved part to put in, attached after the picture
	Paste            []byte           // blend this in locally, with no painter: a same-size picture's Region, or a part at At
	At               *corners         // where a pasted part's corners go
}

// picturePath is where a picture of a kind lives: approved refs in
// OUT/refs, everything else in OUT/DIRECTION/KIND.
func picturePath(out, direction, kind, name string) string {
	if kind == "ref" {
		return filepath.Join(out, "refs", name+".png")
	}
	return filepath.Join(out, direction, kind, name+".png")
}

// ratioOf is the aspect ratio Gemini paints that is nearest a picture's own.
func ratioOf(img []byte) (string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		return "", err
	}
	name, _, _ := nearestRatio(cfg.Width, cfg.Height)
	return name, nil
}

// editPrompt is the instruction for a fix, the sheets of the characters it
// names, and the pictures to attach after the picture being edited: each
// character's model sheet if they have one, else their approved ref. The
// picture being edited is never attached twice.
func (p composer) editPrompt(f fix, out string) (string, [][]byte, error) {
	if _, ok := p.b.Kinds[f.Kind]; !ok && f.Kind != "ref" {
		return "", nil, fmt.Errorf("-edit needs -kind ref or a kind in bible.yaml, not %q", f.Kind)
	}
	if f.Name == "" || strings.ContainsAny(f.Name, `/\`) || strings.HasPrefix(f.Name, ".") {
		return "", nil, fmt.Errorf("bad picture name %q", f.Name)
	}
	with := f.With
	if len(with) == 0 && f.Part == nil { // an approved part is its own reference
		switch f.Kind {
		case "ref", "sheet":
			with = []string{f.Name}
		case "portrait": // soldiers, and layers cut from a portrait, have no sheet
			if _, ok := p.b.Characters[f.Name]; ok {
				with = []string{f.Name}
			}
		default:
			if j, err := p.job(f.Kind, f.Name); err == nil {
				for _, k := range j.Keep {
					with = append(with, k.Name)
				}
			}
		}
	}
	editing := picturePath(out, p.direction, f.Kind, f.Name)
	parts := []string{fmt.Sprintf(editNote, strings.TrimSpace(f.Text))}
	var refs [][]byte
	if f.Part != nil {
		parts = append(parts, partNote)
		refs = append(refs, f.Part)
	}
	var shown []string
	for _, n := range with {
		sheet, ok := p.b.Characters[n]
		if !ok {
			return "", nil, fmt.Errorf("no character sheet for %s", n)
		}
		parts = append(parts, "How "+p.english(n)+" always looks: "+strings.TrimSpace(sheet))
		for _, path := range []string{filepath.Join(out, p.direction, "sheet", n+".png"), filepath.Join(out, "refs", n+".png")} {
			if path == editing {
				continue
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			small, err := shrink(raw, sheetWidth)
			if err != nil {
				return "", nil, fmt.Errorf("%s: %w", path, err)
			}
			refs = append(refs, small)
			shown = append(shown, p.english(n))
			break
		}
	}
	if len(shown) > 0 {
		parts = append(parts, fmt.Sprintf(editRefNote, strings.Join(shown, ", ")))
	}
	return p.join(append(parts, p.b.Never)...), refs, nil
}

// edit repaints only what a fix names: it sends the picture with the
// instruction and the approved designs, keeps the old picture beside it as
// NAME.BEFORE.png (the first time only, so the original survives a second
// try), writes the new one in its place and logs the fix in NAME.fixes.txt.
func (p composer) edit(pt painter, f fix, out string) error {
	prompt, refs, err := p.editPrompt(f, out)
	if err != nil {
		return err
	}
	path := picturePath(out, p.direction, f.Kind, f.Name)
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	send, ratio := old, ""
	var full image.Image
	var r image.Rectangle
	if f.Region == nil {
		ratio, err = ratioOf(old)
	} else if full, _, err = image.Decode(bytes.NewReader(old)); err == nil {
		if r, ratio, err = fitRegion(*f.Region, full.Bounds()); err == nil {
			send, err = crop(full, r)
			prompt = regionNote + "\n\n" + prompt
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	start := time.Now()
	var img []byte
	switch {
	case f.Paste != nil:
		img, err = paste(old, f.Paste, f.Region, f.At, f.Feather)
	default:
		if img, err = pt.paint(prompt, ratio, append([][]byte{send}, refs...)); err == nil && f.Region != nil {
			img, err = pasteBack(full, img, r, f.Feather)
		}
	}
	if err != nil {
		return err
	}
	stem := strings.TrimSuffix(path, ".png")
	before := f.Before
	if before == "" {
		before = "before"
	}
	if _, err := os.Stat(stem + "." + before + ".png"); os.IsNotExist(err) {
		if err := os.WriteFile(stem+"."+before+".png", old, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, img, 0o644); err != nil {
		return err
	}
	lf, err := os.OpenFile(stem+".fixes.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(lf, "%s (with %s): %s\n", time.Now().Format("2006-01-02 15:04"), strings.Join(f.With, ","), strings.TrimSpace(f.Text))
	if cerr := lf.Close(); err == nil {
		err = cerr
	}
	fmt.Printf("%s: edited, %d KB in %s\n", f.Name, len(img)/1024, time.Since(start).Round(time.Second))
	return err
}
