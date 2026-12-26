---
name: paint
description: Paint new TuiLaoShi art with cmd/artgen end to end (bible entry, prompt review, paint, audit, targeted fixes, contact sheet, iOS asset catalogue). Use when asked to paint, draw, repaint or fix a portrait, scene, cut scene, model sheet, vista, map or town, or to add a character or scene to the art bible.
---

# Paint

`cmd/artgen` composes every prompt from `cmd/artgen/bible.yaml` (world rules, the
never-list, character sheets, scenes) plus the game's content, and paints with Gemini.
Run from the repo root. Each paint or edit is one paid Gemini call: review with
`-print` first, paint only what was asked. Keys come from the file named by
`TUILAOSHI_ART_ENV` in `~/.config/tuilaoshi/env`; never print them.

Pictures live outside git in `OUT="$HOME/TuiLaoShi art"`: `clean/<kind>/NAME.png` with
its prompt in `NAME.txt`; approved designs in `refs/NAME.png`; model sheets in
`clean/sheet/`; approved parts in `clean/part/`. Direction `clean` is Clint's pick.

## Approved cast: do not repaint

The refs and sheets of 唐僧 孙悟空 猪八戒 沙悟净 白龙马 are approved by Clint. Never
`-force` them; artgen attaches them to every picture they are in. Two details Gemini
keeps getting wrong: Pigsy's rake has exactly nine teeth (one rake only); Sandy's staff
is perfectly straight (no flared or bone ends).

## 1. Bible entry (new character or scene)

In `cmd/artgen/bible.yaml`:
- `characters:` key is the Chinese name, value one paragraph: who, where met, face,
  build, every costume piece with colours, the weapon exactly (shape, ends, bands, count).
- `scenes:` add `- id: kebab-name`, `stage: N` (tribulation; its region is the place),
  `cast: [中文名, ...]` (each needs a sheet in `characters:`), optional `tall: true` (9:16, fills the phone; the
  lowest third stays quiet for the game's words), optional `place:` (away
  from the stage's region), optional `frame: entrance|story|move` (default: battle),
  `text:` chapter, place, who does what with which weapon, the moment, and what anyone
  wears that differs from their sheet at this point in the story.

Then `go test ./cmd/artgen` (the bible is checked against the content).

## 2. Review the prompt

```bash
go run ./cmd/artgen -kind scene -only NEW-ID -print
```

Read it whole: cast details right, nothing the never-list forbids asked for, attached
designs listed. Kinds: `portrait vista map town scene sheet` (`-kind ref -edit` for refs).

## 3. Paint

```bash
go run ./cmd/artgen -kind scene -only NEW-ID
```

Writes `$OUT/clean/scene/NEW-ID.png` and `.txt`. An existing picture is kept; to paint it
again keep the current one first, then force:
`command cp -f "$OUT/clean/scene/ID.png" "$OUT/clean/scene/ID.try1.png" && go run ./cmd/artgen -kind scene -only ID -force`

## 4. Audit

Use the `art-audit` skill on every new picture: overview sheet, close-ups of every
weapon and head, the cast checklist, the never-list (torii, samurai, kimono/geisha looks,
Ming/Qing dress, text and seals). Record the verdicts in AUDIT.md.

## 5. Fix with targeted edits, not repaints

A whole repaint usually breaks what was right. Edit only the miss; the original is kept
once as `NAME.before.png` and every fix is logged in `NAME.fixes.txt`.

```bash
# whole-picture edit, with the sheets of who the fix is about
go run ./cmd/artgen -kind scene -edit ID -with 唐僧 -fix "Remove the crown from Tang Sanzang's head: bare shaven head. Change nothing else." -print
go run ./cmd/artgen -kind scene -edit ID -with 唐僧 -fix "..."
# a small detail: send only that region, close up, blended back over -feather px
go run ./cmd/artgen -kind scene -edit ID -with 沙悟净 -region 1800,500,500,300 -feather 40 -fix "Make the staff perfectly straight, plain round ends."
# a second attempt: keep the current picture as ID.try2.png instead of losing it
go run ./cmd/artgen -kind scene -edit ID -before try2 -region ... -fix "..."
```

Find `x,y,w,h` by cropping and viewing (art-audit step 2). Be precise in `-fix`: which
figure, where, the exact count and shape, and "change nothing else".

When Gemini keeps a detail wrong (the rake came back with 6, 7, 8 or 10 teeth through
several edits), stop asking it and paste an approved part:
1. The part: a clean, counted picture of it on a plain background in `$OUT/clean/part/`
   (the rake head is `clean/part/猪八戒-rake-head.png`, nine teeth). Cut new parts from an
   approved sheet with `sips -c H W --cropOffset Y X SHEET --out PART`, checked by eye.
2. Remove the wrong part: `-edit ID -region x,y,w,h -fix "Remove the rake head; the handle ends in its socket. Change nothing else."`
3. Lay the part on with Go code, no painter: corners are where its top-left, top-right and
   bottom-left go, so it is turned and slanted to the picture:
   `go run ./cmd/artgen -kind scene -edit ID -before try3 -paste "$OUT/clean/part/猪八戒-rake-head.png" -at x1,y1,x2,y2,x3,y3 -fix "Paste the approved rake head."`
4. `-paste EARLIER.png -region x,y,w,h` blends that region of a same-size picture (an
   earlier try, the before) back in: the way to undo damage outside the fix.

Audit again after every fix. Stop after about three attempts on one picture and report
it still off rather than spending more.

## 6. Log and show

Append the round to `$OUT/clean/scene/AUDIT.md` in the art-audit format (`Now ok (n):` /
`Still off (n):` bullets; animate reads it). Make before/after pages for Clint:

```bash
D=$(mktemp -d); trap 'rm -rf "$D"' EXIT
go run ./cmd/contactsheet -out "$D/pairs.jpg" -pairs -cols 2 -cell 380 -page 10 "$OUT"/clean/scene/{ID1,ID2}.png
```

## 7. Put it in the app

```bash
scripts/ios-art.sh portraits   # or maps, vistas, towns, chapters, all
```

It shrinks `$OUT/clean/{portrait,map,vista,town}` into `ios/App/Assets.xcassets`
(drafts and `rejected/` skipped) and warns about pictures nothing uses. Scenes and sheets
are not in the catalogue: scenes become clips with the `animate` skill. Review
`git status ios/App/Assets.xcassets`, build with `make ios`, and commit the catalogue in a
PR; the paintings themselves never go in git.
