---
name: animate
description: Turn approved TuiLaoShi cut-scene stills into 10-second clips with Higgsfield Seedance 2.5 image-to-video (cmd/animate), and review the clips. Use when asked to animate, make video or clips of cut scenes, or check which stills still need clips. Spends Higgsfield credits; ask Clint first.
---

# Animate

`cmd/animate` makes `NAME-seedance10.mp4` clips from the stills in
`"$HOME/TuiLaoShi art/clean/scene"`. Run from the repo root.

## Hold rule: ask before spending

Every clip costs Higgsfield credits, and Clint has animation ON HOLD. Run nothing but
`-dry-run` until Clint has said yes in this conversation, for these stills; show him the
dry run first (how many clips, which). `-upload-only` spends no credits but publishes
stills to a public store, so it needs his yes too. The live Blob and Higgsfield calls are
tested only against a fake server (`go test ./cmd/animate`); watch the first real run.

## What it does

- Takes every finished still (`*.before.png`, `*.tryN.png`, `*.flared.png` are drafts)
  whose LAST verdict in `clean/scene/AUDIT.md` is ok. Still off (goldhorn-entrance) or
  not audited at all: skipped, with the reason printed. Audit first with `art-audit`.
- Skips any still that already has `clean/video/NAME-seedance10.mp4`. To redo a clip,
  move the old one aside (`command mv` it to `NAME-seedance10.old.mp4`), never delete it unasked.
- Shrinks each still to a 1920 px JPEG and uploads it to the public Vercel Blob store
  (tuilaoshi-media) as `cut-<random>/NAME.jpg`. The `BLOB_READ_WRITE_TOKEN` is pulled at
  run time with `vercel env pull` from the linked `web/` of the main checkout (or
  `-vercel-dir DIR`) into a temporary file that is deleted at once; it is never printed.
- Asks `bytedance/seedance-2.5/image-to-video` for `-duration 10` seconds with the
  prompt = the `Scene:` line of `NAME.txt` + a style suffix keeping the clean cel-shaded
  style and the same faces, costumes, weapons and colours. Keys `HIGGSFIELD_API_ID` and
  `HIGGSFIELD_API_KEY` come from `~/.config/tuilaoshi/env` (or the file its
  `TUILAOSHI_ART_ENV` names).
- Six at a time (`-jobs 6`), polling every 15 s, up to 40 min a clip; saves through a
  `.part` file so a broken download never looks finished.
- On "credit balance is too low" it starts no more clips, lets running ones finish,
  prints the `-only` list left undone, and exits 1. Top up, then rerun with that list.

## Runbook

```bash
go run ./cmd/animate -dry-run                          # what would be animated, and why the rest are not
go run ./cmd/animate -dry-run -only baigu-entrance     # one still, with its full prompt
```

Read every prompt in the dry run: the `Scene:` line must describe the picture as painted
(after fixes the text may name things the still no longer shows; then fix `NAME.txt`'s
Scene line by hand rather than repainting). Then, only after Clint says yes:

```bash
go run ./cmd/animate -only NAME1,NAME2                 # or no -only for every approved still
go run ./cmd/animate -upload-only -only NAME           # upload only and print the URL; no credits
```

## Review the clips

Clips go to `"$HOME/TuiLaoShi art/clean/video/"`, outside git. Watch each one
(`open "$HOME/TuiLaoShi art/clean/video/NAME-seedance10.mp4"`), and check frames as
images with a frame strip (ffmpeg is installed), one frame every 2 s:

```bash
D=$(mktemp -d); trap 'rm -rf "$D"' EXIT
V="$HOME/TuiLaoShi art/clean/video"; NAME=bajie-victory
ffprobe -v error -show_entries format=duration -of csv=p=0 "$V/$NAME-seedance10.mp4"   # ~10.04
ffmpeg -v error -i "$V/$NAME-seedance10.mp4" -vf fps=1/2 "$D/$NAME-%02d.png"
go run ./cmd/contactsheet -out "$D/$NAME-frames.jpg" -cols 5 -cell 380 -label "$D/$NAME"-*.png
```

Read the strip, and crop single frames (`art-audit` step 2) where props matter. Check
what `art-audit` step 3 lists, plus motion faults: faces morphing, weapons changing
shape or count across frames (rake teeth, staff ends), extra limbs, costumes swapping,
text appearing, the action leaving the frame. Note each verdict in
`clean/video/REVIEW.md` (`- NAME: ok` or `- NAME: off: what, at which second`). A clip
that is off is redone only with Clint's yes: fix the Scene line or the still first,
move the old clip aside, rerun with `-only NAME`.
