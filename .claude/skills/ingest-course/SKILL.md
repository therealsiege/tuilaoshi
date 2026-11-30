---
name: ingest-course
description: Use when bringing a new textbook or course from Clint's Kaizen library (~/Documents/Personal/Kaizen/chinese) into the game, or re-running, checking, proofreading or publishing one already ingested with cmd/ingest. Covers picking the book, iCloud download/evict, text layer vs OCR, audio, writing a new cmd/ingest source, -check counts, -proofread and -publish to the phone.
---

# Ingest a course

## Hard rules (copyrighted material)

- The library is copyrighted and private. Its text goes ONLY under `wiki/private/` (git-ignored). Never commit it, never paste it into a PR, issue, test fixture, log or chat reply.
- Never print or quote library text in tool output. Validate by **counts** only (`wc -l`, `wc -m`, the tool's own counts). No `cat`, `head`, `pdftotext … -` to the terminal, no OCR text shown, no `wiki/private/proofread-report.txt` lines quoted.
- It reaches the phone only through the server: `go run ./cmd/ingest -publish` uploads `wiki/private/courses` to `/api/content`, served to allow-listed accounts only. App Store builds are public: library content is never bundled into the iOS app.
- Tests use synthetic lines written for the test (see `cmd/ingest/bridge_test.go`), never lines from a book.
- Scratch goes in `D=$(mktemp -d); trap 'rm -rf "$D"' EXIT`, never a fixed `/tmp` name.

## 1. Pick the book

```bash
LIB=~/Documents/Personal/Kaizen/chinese
ls "$LIB"            # I/ (beginner) II/ (intermediate+) Books/ (readers) Grammar/ Vocab/ Extras/ Writing/
ls "$LIB/II"         # names only; a trailing * in ls -F is an iCloud placeholder
```

Prefer a course with recordings (a `… Audio.rar` beside it, or an audio folder) at Clint's frontier, HSK3-5 (`II/`). Existing sources: `integrated-chinese` (I/, RTF + CDs), `integrated-chinese-2` (I/, scanned PDF), `bridge` (II/, DjVu + RAR). Grammar/ books are for citing (proofread-chinese), not ingesting.

## 2. Download, then evict when done

The files are iCloud placeholders (0 blocks on disk until downloaded):

```bash
F="$LIB/II/Some Book.pdf"
brctl download "$F"
until [ "$(stat -f %b "$F")" -gt 0 ]; do sleep 5; done   # run in the background or a Monitor loop
# ... read it ...
brctl evict "$F"
```

cmd/ingest evicts each file it reads (`evict` in `cmd/ingest/extract.go`); evict by hand anything you downloaded only to inspect.

## 3. Text layer or OCR

Counts only:

```bash
pdfinfo "$F" | grep Pages
pdftotext -f 10 -l 12 "$F" - | wc -m        # a few hundred+ per page: a text layer
pdftotext -f 10 -l 12 "$F" - | perl -CSD -ne '$n++ while /\p{Han}/g; END{print $n+0,"\n"}'   # Han count
djvutxt --page=10 "$B.djvu" | wc -m           # DjVu: 0 means scanned images only
```

- Text layer (or RTF/DOCX): read it (`textutil`, `pdftotext`), simplify with `opencc -c t2s.json` (see `simplify` in `extract.go`).
- No text layer: OCR. `scanned{path, tool, cache}` renders pages (`pdftoppm -r 300 -gray`, or `ddjvu -format=tiff`) and reads them with macOS Vision (`ocr.swift`, compiled once into `~/Library/Caches/tuilaoshi/ingest`); pages are cached, so a book is read once. `scannedLines` gives positioned lines; `spellCourse` adds pinyin.

## 4. Audio

- `.rar`: `unar -q -D -o "$D/audio" "$RAR"` into scratch (see `bridgeAudio` in `bridge.go`), then evict the archive.
- mp3 folders: glob them (see `ic2Audio` in `sources.go`).
- whisper transcribes each recording once (model `~/.local/share/whisper/ggml-large-v3-turbo-q5_0.bin`, cache under `~/Library/Caches/tuilaoshi/ingest`); `align.go` times each line; ffmpeg cuts the clips.

## 5. Add a source (how the existing ones are written)

1. `cmd/ingest/write.go`: a `course{dir, name, title, id, hsk, start}`, e.g. `var bridge = course{dir: "bridge", name: "Bridge 1", …, id: "br1", hsk: func(Lesson) string { return "HSK4" }, start: 1}`. `id` prefixes pages and episode folders; `name` is the reader's course tag ("Name · Lesson N: …").
2. `cmd/ingest/sources.go`: an entry in `sources` with `books: library("II")`, `lessons: "1-15"`, `read`, `audio`.
3. A new file `cmd/ingest/<book>.go` (+ `<book>parse.go`): `read<Book>(o options, tmp string) ([]Lesson, error)` filling `Lesson{Number, Title, TitleZh, TitlePin, Texts[{Title, Narrative, Lines, Vocab}], Grammar}` (`course.go`), filtering `o.from..o.to`, and calling `evict`. And `<book>Audio(o, l, tmp) (group, []recording, error)`.
4. To run proofreading on it, add it to `proofSources` in `proofread.go` (scanned courses only).
5. Tests: `<book>_test.go` with synthetic lines laid out as the book lays them (copy the shape of `TestParseBridge`), never real lines. Keep files under 500 lines (`scripts/check-file-length.sh`).
6. Update the package comment in `main.go` with the new source.

## 6. Run, check, proofread

```bash
go run ./cmd/ingest -source NAME -lessons 1-2 -dry      # parse only, counts per lesson
INGEST_DEBUG=1 go run ./cmd/ingest -source NAME -lessons 1-2 -dry   # progress lines, still counts
go run ./cmd/ingest -source NAME                        # writes wiki/private/courses/<dir>
go run ./cmd/ingest -check                              # opens every text in the phone's and the Mac's reader
go run ./cmd/ingest -proofread -source NAME -dry        # scanned courses: OCR vs whisper, counts only
go run ./cmd/ingest -proofread -source NAME [-claude]   # write the fixes; -claude judges what is left flagged
```

`-translate` (default on) has Claude write English the book lacks; `-audio=false` skips audio while parsing is tuned.

### Counts template (put this in the PR or report; numbers only)

```
Course: <name> (<source>), lessons <a>-<b>, <text layer|OCR>, audio <rar|mp3|none>
-dry:    lessons <n>; texts <n>; lines <n> (noPin <n>, noEn <n>); vocab <n>; grammar <n>, ex <n>; ocr <n> low <n>
-check:  phone <n> texts opened, <n> with audio; lines <n> (no pinyin <n>, no English <n>); words <n> (no pinyin <n>)
         mac <n> course texts, <n> open with their audio
-proof:  episodes <n> reproduced <n>; lines compared <n> agree <n>; fixed <n> lines / <n> chars; flagged <n>
publish: <n> uploaded, <n> unchanged, <n> deleted, <n> skipped
evicted: <n> of <n> downloaded files (stat -f %b back to 0)
```

Targets: every text opens; no pinyin = 0; with audio = texts that have a recording; low OCR lines are what proofreading looks at.

## 7. Publish and evict

```bash
go run ./cmd/ingest -publish            # changed files only; needs the Mac paired (tuilaoshi -pair CODE)
go run ./cmd/ingest -publish -prune     # also delete server files gone here
for f in <files you downloaded>; do brctl evict "$f"; done
```

Then commit only the code (source, parser, tests): `git status` must show nothing under `wiki/private`. Gate the commit: `make check && make lint && git commit …`.
