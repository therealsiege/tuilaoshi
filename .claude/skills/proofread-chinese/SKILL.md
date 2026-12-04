---
name: proofread-chinese
description: Use when checking the game's Chinese (internal/journey/content/*.yaml) or an ingested course's Chinese without a native speaker - a full proofread, a review of new lines, or a doubt about one line. Gives the per-line checklist, the sources and how to cite them, the docs/proofread-*.md report format, and how to fix and regenerate golden screens.
---

# Proofread Chinese (no native speaker)

The model is `docs/proofread-2026-11.md`: read it first. Every claim needs a source or is marked "editor's judgment"; anything you cannot settle goes in "Doubtful, left unchanged", not into the content.

## 1. Get the lines

```bash
make contentcheck                                  # mechanical errors first: fix these before reading
make proofsheet OUT="$D/proofsheet.md"             # D=$(mktemp -d); every Chinese line, with pinyin and English
grep -c '^| [0-9]' "$D/proofsheet.md"              # row count for the report
```

The sheet has a row per Chinese line (`Where` is the YAML path), including scene `text:` lists (English on the first row), grammar-gate tile sentences (words joined), and titles that start in Chinese. Read the YAML too for context (who speaks, which stage).

Course text (wiki/private/courses) is copyrighted: check it with `go run ./cmd/ingest -proofread [-source NAME] [-dry] [-claude]` (OCR lines vs whisper transcripts) and report **counts only**, never its lines.

## 2. Per-line checks

For every row:

1. **Grammar**: word order, aspect (了/过/着), complements, 把/被, 是…的, 的/地/得.
2. **Naturalness**: would a speaker say it? Collocations (还清 goes with debts, not 错; 经历 hardships, not 经过).
3. **Measure words**: 一匹马, 一条龙, 一位老人; no 一个 before a superlative.
4. **Register**: graded HSK2-4 for the road; 俺老孙 for Wukong; polite forms (您, 施主, 贫僧) where the scene needs them.
5. **Simplified**: no traditional forms (contentcheck catches most); 著 for the particle *zhe* must be 着 (contentcheck can't tell, read by eye).
6. **Pinyin**: matches the characters syllable for syllable; diacritics in display, numbers only in file names (ni3-hao3); neutral tones as CC-CEDICT gives them (行李 xíngli). **Citation-tone convention**: the game writes 一 and 不 in citation tones, *yī gè*, *bù yòng*, *bùduì*, *yī…jiù*, never *yí/yì/bú* (contentcheck flags these).
7. **English match**: the English says what the Chinese says (no added or lost facts, numbers, names); parallel lists (`choices`/`english_choices`) in the same order.
8. **Fidelity to the novel**: names, numbers, places and events match 西遊記 (八万水兵, not 十万; 五年前大旱). Lines marked `original: true` in `episodes.yaml` must match the Wikisource text ignoring punctuation. The 81 tribulation names follow the ch. 99 list.

## 3. Sources and how to cite

| Question | Source | Cite as |
|---|---|---|
| Novel text | Wikisource 西遊記, `https://zh.wikisource.org/wiki/西遊記/第NNN回`, converted with `opencc -c t2s.json` | `ch. 29: <short quote> ([Wikisource](url))` |
| Word meaning, pinyin, neutral tone | MDBG / CC-CEDICT, `https://www.mdbg.net/chinese/dictionary?page=worddict&wdqb=<word>` | `[MDBG 行李](url)` |
| Grammar | Clint's grammar books in `~/Documents/Personal/Kaizen/chinese/Grammar/` (e.g. *Chinese: A Comprehensive Grammar*, Routledge) | `*Title* (author), §22.3.5, pp. 338–339`: section and page, no quotation beyond a few words |
| Characters | 通用规范汉字表 | `通用规范汉字表` |
| None | your reasoning | `editor's judgment` |

The grammar books are iCloud placeholders and copyrighted: `brctl download "$F"`, wait until `stat -f %b "$F"` is above 0, search with `pdftotext "$F" - | grep -c PATTERN` to find pages (counts, no printing of passages), read the page, cite section and page, then `brctl evict "$F"`. A scanned PDF has no text layer (`pdftotext … | wc -m` near 0); say so in Sources. Some books with a text layer still extract no Han characters (the Routledge grammar: thousands of characters a page, 0 Han), so search them by English term or pinyin.

## 4. Report: `docs/proofread-YYYY-MM.md`

Same sections as the November report:

```markdown
# Proofread of <what>, <Month YYYY>
<one paragraph: what was read, the eight checks, how the sheet was made>
## Counts
| Category | Lines |          <- rows on the sheet, fine, fixed, doubtful, checked off-sheet
| Kind of fix | Edits |       <- Chinese text, pinyin only, English only, total
### Pinyin convention         <- only if it changed
## Changes
| File | Before | After | Reason | Source |
## Doubtful, left unchanged
| File | Line | Question |
<bullets: lines that looked doubtful but checked out, with the source>
## Sources
```

File names a location in brackets: `towns.yaml (wuji desc)`. Keep Before/After short (the changed phrase, with the English change in brackets).

## 5. Fix, then regenerate screens

1. Edit the YAML; where the Chinese changes, update its `pinyin` and English too.
2. `make contentcheck` (0 findings) and `go test ./internal/journey/...`.
3. Screens that show the line: `go test ./internal/ui/...` fails on a golden mismatch. Then `make golden`, and `git diff -- '*.golden'` must show only your text change; name the regenerated goldens in the report.
4. `make check && make lint && git commit …` (chained, never piped). PR with the report.
