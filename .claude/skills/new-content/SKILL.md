---
name: new-content
description: Use when adding or changing game content - a riddle, a trail event, a town or town request (quest), a tribulation's lines or scene, a grammar gate, dialogue, an episode - in internal/journey/content/*.yaml, or a wiki page (grammar, vocabulary, character) under wiki/. Gives where each lives, the conventions (pinyin, English, frontmatter, HSK level) and how to validate with make contentcheck and the tests.
---

# Add game content

Content is data: `internal/journey/content/*.yaml` is embedded in the binary (`content.go`, one Go struct per file); `wiki/` pages are read at run time. Read the file's header comment and two neighbouring entries before writing: they state each file's rules.

## Where things go

| Content | File | Struct (Go) | Shape to copy |
|---|---|---|---|
| Riddle (字谜) | `riddles.yaml` | `Riddle` (`riddles.go`) | `riddle`, `answer` (one character), `pinyin` (of the answer), `english`, `explain` |
| Trail event | `events.yaml` | `Event` (`events.go`) | `id`, `terrains`, `text`/`english`, `choices[{text, english, needs?, outcome, result, result_english}]` |
| Town, request | `towns.yaml` | `Town`, `SideQuest` (`towns.go`) | town `id,name,english,stage,desc,desc_english`; quest `id` (unique across all towns: `QuestByID`), `giver/giver_english`, `title`, `text/english`, `question/question_english`, `choices` + `english_choices` (right answer first) |
| Tribulation | `tribulations.yaml` (+ its scene in `scenes.yaml`) | `Tribulation`, `Scene` | exactly 81, numbered in order; 1-4 tell the Monkey King's story, the rest take their names from the ch. 99 list |
| Grammar gate | `grammar_gates.yaml` | `GrammarGate` (`grammargates.go`) | one per region: `region,pattern,pinyin,explain,markers,tail,examples[{chinese,english}],sentences[{words,english,also?}]` |
| Dialogue line | `dialogue.yaml` | `Dialogue` | `speaker`, `english` (speaker's name), `line`, `pinyin`, `translation`, `trigger` |
| Episode | `episodes.yaml` | `episodeBook` | `lines[{speaker, zh, en}]`; `original: true` only for verbatim novel lines; speakers must be companions, demons or in `cast` |
| Errand | `errands.yaml` | `Errand` | `points[{id, zh, en, listen}]` (point ids unique within the errand) |

Ids are kebab-case ASCII (`changan-baker`), unique in their file.

## Writing conventions

- **Simplified only**, graded HSK3-4 on the road (HSK2-3 for episodes and scenes); Clint is HSK3 active, HSK5 passive.
- Every Chinese line has its English beside it: `K` gets `K_english`, list items the `english` their siblings have, `choices` an `english_choices` of the same length and order.
- **Pinyin**: diacritics in display text (`nǐ hǎo`), numbers only in file names and data keys (`ni3-hao3`, `pinyin.Slug`). Tone marks are precomposed carons (ǎ, not ă). 一 and 不 in citation tones: `yī gè`, `bù yòng`, `yī…jiù`.
- In flow mappings quote any value holding `, ` or `: `: `{chinese: 煮, pinyin: zhǔ, meaning: "to boil, to cook"}` (unquoted, YAML splits it into a new key and the meaning is lost; contentcheck reports it as `schema`).
- Original text is written for TuiLaoShi around the novel; quotations from the novel come from Wikisource (public domain). Never paste library (Kaizen) or other copyrighted text into content: the repo is public and App Store builds are public.
- Facts (names, numbers, places) follow 西遊記; check them as in the `proofread-chinese` skill.

## Wiki pages (CLAUDE.md conventions)

- Path: numbered-pinyin file names, `wiki/grammar/ba3-construction.md`, `wiki/characters/ai4-love.md`, `wiki/vocabulary/<topic>.md`.
- Frontmatter, content only (no review dates: review state lives in `wiki/progress.db`; `introduced/review_interval/next_review` is only a card's starting schedule):

```yaml
---
type: grammar          # grammar | vocabulary | character | reading | session | reference
level: HSK3            # HSK1-HSK6 | advanced
status: active         # draft | active | review-needed
tags: [HSK3, disposal]
---
```

- Chinese with pinyin on first use: `把 (bǎ)`; examples as `请把门关上。(Qǐng bǎ mén guān shàng.) — Please close the door.`
- Grammar: pattern, structure, explanation, examples, common errors, related patterns. Vocabulary: a table `| Word | Pinyin | Meaning |` plus example sentences and usage notes. Character: character, pinyin, meaning, radical, stroke count, compounds, examples.
- Add the page to `wiki/index.md` under its section and a line to `wiki/log.md` (`## [YYYY-MM-DD] add | <title>`).
- A grammar gate's `examples` should come from the matching wiki grammar page where there is one.

## Validate

```bash
make contentcheck                       # must print 0 findings
go test ./internal/journey/... ./internal/wiki/...
go test ./internal/ui/...               # golden screens; if a screen you meant to change differs: make golden, review git diff -- '*.golden'
make check && make lint && git commit … # chained, never piped
```

`make contentcheck` (`cmd/contentcheck`) reads every file the game loads, strictly, and prints `file:line: kind: message`:

| kind | means | fix |
|---|---|---|
| `schema` | a key the struct has no field for | typo, misplaced field, or an unquoted `, ` in a flow mapping |
| `english` / `pinyin` | a line without the English or pinyin its siblings give; parallel lists of unequal length | add it |
| `traditional` | 這→这 etc. | use the simplified form |
| `pinyin` | tone number in display text, breve/combining mark, not pinyin, mark on the wrong vowel, syllables not pairing with the characters, 一/不 not in citation tone | rewrite the pinyin |
| `id` | duplicate id | rename |

The journey tests (`internal/journey/*_test.go`) check the rest: 81 tribulations, bosses resolving, regions, gates per region, towns' stages.
