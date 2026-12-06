---
name: lesson-session
description: Use when Clint asks for a Mandarin tutoring session, a drill, a review of what is due, or a level check in chat - the wiki's Session/Drill/Assess workflows from CLAUDE.md. Points at the wiki files to read and update and the wiki/progress.db queries for what is due and what keeps slipping.
---

# Tutoring session / drill

Clint: 4 years of university Mandarin, simplified, rusty. Active about HSK3, passive up to HSK5; work that frontier. Recognition before production (read before write, listen before speak), context-rich sentences, connect new items to known ones (shared radical, pattern, semantic field), more Chinese-only as it comes back.

## 1. Before: what is due, what slips, what was weak

Review state lives in `wiki/progress.db` (SQLite, git-ignored), not in frontmatter. Read it, never write to it by hand:

```bash
DB=wiki/progress.db
sqlite3 "$DB" "select card_id, next_review from schedules where next_review <> '' and next_review <= date('now') order by next_review limit 20"
sqlite3 "$DB" "select card_id, lapses from schedules where lapses > 0 order by lapses desc limit 20"
sqlite3 "$DB" "select card_id, count(*) from reviews where rating = 0 and at >= date('now','-14 day') group by card_id order by 2 desc limit 15"
sqlite3 "$DB" "select substr(card_id,1,instr(card_id,'/')-1) kind, count(*) from schedules where next_review <> '' and next_review <= date('now') group by kind"
```

- `card_id` is a page path (`characters/zhong1.md`, `grammar/ba3-construction.md`) or `path#word` for a vocabulary row (`vocabulary/hsk4-adjectives.md#复杂`): open that page under `wiki/`.
- `reviews.rating`: 0 again, 1 hard, 2 good, 3 easy. `lapses` = times answered "again".
- Readable dump if needed: `D=$(mktemp -d); trap 'rm -rf "$D"' EXIT; go run ./cmd/mandarin -export "$D"` (the installed app: `tuilaoshi -export DIR`).

Also read: `wiki/overview.md` (level and roadmap), the last entries of `wiki/log.md`, and recent tutoring pages in `wiki/sessions/` (git-ignored; the game writes its own drill files there too).

## 2. Session flow (CLAUDE.md "Session")

1. **Review weak spots**: 3-6 items from the lapses / "again" queries and the last session's weak spots.
2. **Reactivate or introduce** target material: one grammar pattern (`wiki/grammar/`), a vocabulary group (`wiki/vocabulary/`), a few characters (`wiki/characters/`). Mix old material resurfacing with new.
3. **Practise**: reading a short passage, translation both ways, fill-in-the-blank, sentence building, a short conversation. At least one "use it in a sentence" exercise per new item.
4. **Assess**: note what came quickly, slowly, or not at all.
5. **Log**: a session page and a `wiki/log.md` line (below).
6. **Update pages**: add the example sentences and common errors that came up to the grammar/vocabulary/character pages; create a page for any item that lacks one (conventions in the `new-content` skill).
7. **Spaced review**: list the items to review next in the session page. Reviews are recorded by drilling them in the game (Study / review screens), which writes `progress.db`.

Never write `last_reviewed`, `next_review` or `review_interval` into page frontmatter after a session; that is the game's job (CLAUDE.md "Spaced Review Tracking").

## 3. Drill (CLAUDE.md "Drill")

Pick items from the due query (or the weak spots), present one at a time, wait for Clint's answer, then mark it:

- character recognition: show 汉字, ask pinyin + meaning;
- fill-in-the-blank from the page's example sentences;
- translation EN→ZH of a context sentence;
- sentence construction with a pattern (把, 被, 越…越…, 虽然…可是…).

Give pinyin with diacritics in display (`nǐ hǎo`); correct tones explicitly. Tally right/hard/wrong per item and log it.

## 4. Assess (CLAUDE.md "Assess")

Test characters, vocabulary, grammar and reading comprehension separately, a few items per HSK level from 3 to 5; calibrate a level per category; update the assessment in `wiki/overview.md` and name the priority areas for the next sessions.

## 5. Session page and log

`wiki/sessions/YYYY-MM-DD-<topic>.md` (do not use the game's results table header `| Card | Answer | Result | Difficulty |`, which its stats read):

```markdown
---
type: session
level: HSK3
status: active
tags: [session, <topics>]
---
# Session YYYY-MM-DD: <topic>
- **Topics covered**:
- **New items**: 把 (bǎ) …, with links [[grammar/ba3-construction]]
- **Reviewed**: <card ids> — right / hard / wrong
- **Weak spots**:
- **Homework**:
- **Review next**: <card ids>
```

Append to `wiki/log.md`: `## [YYYY-MM-DD] session | <topic>` with 2-4 bullets. Commit only the shared wiki pages you changed (grammar, vocabulary, characters, index, log, overview); `wiki/sessions/` and `progress.db` stay local (git-ignored). Gate: `make check && make lint && git commit …`.
