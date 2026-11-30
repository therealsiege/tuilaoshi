---
name: art-audit
description: Audit TuiLaoShi paintings (scenes, portraits, sheets, vistas, maps, towns) against the art bible and the approved character designs, and record the verdicts in AUDIT.md. Use after every artgen paint or edit, before animating a still, before ios-art.sh, or whenever asked to check, review or audit art.
---

# Art audit

Every painting is checked by eye before it is used. Gemini misses small props
(rake teeth, staff ends, crowns) and drifts into Japanese or Ming/Qing looks, so
look at full size where props are, not only at thumbnails. Run from the repo root.
Pictures live outside git in `"$HOME/TuiLaoShi art"` (`ART=$HOME/TuiLaoShi art/clean` below).

## 1. Overview sheets: 5 wide, 380 px cells

```bash
D=$(mktemp -d); trap 'rm -rf "$D"' EXIT
ART="$HOME/TuiLaoShi art/clean"
go build -o "$D/contactsheet" ./cmd/contactsheet
"$D/contactsheet" -out "$D/scenes.jpg" -cols 5 -cell 380 -label -page 20 "$ART"/scene/*.png
```

Drafts (`*.before.png`, `*.tryN.png`, `*.flared.png`) are left out; `-page 20` writes
`scenes-1.jpg`, `scenes-2.jpg`, ... Read each page as an image. List only the new
pictures (`"$ART"/scene/{a,b,c}.png`) when auditing one batch. After edits, view
originals beside fixes:

```bash
"$D/contactsheet" -out "$D/pairs.jpg" -pairs -cols 2 -cell 380 -page 10 "$ART"/scene/{bajie-hit,tiger-defeat}.png
```

## 2. Close-ups where small props are

A 380 px cell cannot show nine rake teeth. For every weapon, head and hand that
matters, crop the full-size PNG (sizes: `sips -g pixelWidth -g pixelHeight FILE`) and Read it:

```bash
sips -s format jpeg -c 500 700 --cropOffset 300 1500 "$ART/scene/bajie-hit.png" --out "$D/zoom.jpg"
```

`-c H W --cropOffset Y X` (height, width, then top, left: note the order). The same x/y
are what `artgen -region x,y,w,h` takes for a fix.

## 3. What to check

Against `cmd/artgen/bible.yaml` (`characters:`, `world:`, `never:`), the approved
`"$HOME/TuiLaoShi art/refs/NAME.png"` and the model sheets `"$ART/sheet/NAME.png"`
(approved: 唐僧 孙悟空 猪八戒 沙悟净 白龙马):

- 孙悟空 Wukong: gold fillet (none in scenes before he joins, e.g. erlang-havoc, havoc,
  tiger-defeat), thin red rim round the eyes only (no red mask), off-white tunic over one
  shoulder, tiger-skin kilt, rope belt, bare furred legs (no trousers), grey-beige boots,
  black iron staff of even thickness with one gold band at each end.
- 唐僧 Tang: shaven bare head (no Vairocana crown unless the scene names it), crimson
  patchwork kasaya, nine-ringed staff with a pointed gourd-shaped head, prayer beads; never fights.
- 猪八戒 Pigsy: pig head on a man's body, dark blue-black robe; exactly ONE rake, long
  handle, exactly NINE straight teeth in one row; count them in a close-up (6, 7, 8 and 10 all happened).
- 沙悟净 Sandy: blue face and hands, flame-red hair and beard always showing (not bald,
  no cap), nine small skulls, ochre robe; staff perfectly straight, pale wood, gold bands
  at ends and middle, no flared/bone ends, no blade; luggage on a shoulder pole, never a backpack.
- 白龙马 the horse: white, two small pale-gold horns, muzzle tendrils, pearly scales, flat
  Tang saddle with NO horn, red-green saddle cloth, brown bridle with gold fittings.
- Never-list: any text, letters, characters, seals, signatures, banners with writing,
  borders; torii (two posts, curved lintel, no roof); Japanese pagodas or shrines; samurai
  armour; kimono, tabi, geisha looks (white-painted face, obi); Ming/Qing dress (queue,
  mandarin squares); Western horned saddle; guns; blood or gore; modern objects.
- World: Tang architecture (gentle eave upturn, red columns, pailou gateways with a tiled
  roof), adult proportions (no chibi, no anime eyes), the scene's own text (who is
  where, holding what), duplicated props (a second rake or staff), extra limbs or hands.
- Kind rules: sheets have four views, plain background, no labels; towns leave the lower
  third plain; maps follow their layout with no people.

## 4. Record verdicts in AUDIT.md

Scenes: append to `"$ART/scene/AUDIT.md"` (other kinds: an `AUDIT.md` in their own
folder). It is a log; the last verdict on a name wins, and `cmd/animate` animates only
stills whose last verdict is ok, so keep exactly this shape:

```markdown
# <what was done>, <YYYY-MM-DD> (<branch or tool>)

Now ok (2):
- bajie-hit: nine teeth (pasted)
- tiger-defeat: crown and fillet removed

Still off (1):
- goldhorn-entrance: Tang crowned; Sandy off-model
```

Single lines `- NAME: ok ...` or `- NAME: repainted, still off: ...` also count. Name
each miss precisely (what is wrong, where), so the fix can be targeted. Then fix with
the `paint` skill's step 5 and audit again. Show Clint the pages of anything new or still off.
