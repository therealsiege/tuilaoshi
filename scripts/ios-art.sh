#!/usr/bin/env bash
# Builds the iOS app's artwork into its asset catalog from the clean
# paintings kept outside git (ART, default "$HOME/TuiLaoShi art/clean"),
# shrunk for the phone and saved as JPEG with macOS's sips:
#
#   portraits  Portraits/portrait-NAME, 1200 px, one for each picture the
#              game's battles name (assets/images: demons, soldiers,
#              spirits; mobile/battle.go). A foe with no clean painting
#              keeps its 320 px picture from assets/images.
#   maps       Maps/map-REGION, 2048 px, painted to the region's tile map
#   vistas     Vistas/vista-REGION, 1400 px, the region's title card
#   towns      Towns/town-TOWN, 1600 px, the town's scene (9:16)
#   chapters   Chapters/chapter-SCENE, 1600 px, the full-screen (9:16) scenes
#              of the story's chapters, and Chapters/cast-NAME, 1200 px, their
#              people. These are painted in a folder of their own (CHAPTERS,
#              default "$HOME/TuiLaoShi art/episode-1/ghibli").
#
# Usage: scripts/ios-art.sh [portraits|maps|vistas|towns|chapters|all ...] (default all).
# Drafts (*.before.png, *.tryN.png, *.flared.png) and rejected/ are skipped.
# The paintings themselves are only read.
set -euo pipefail
cd "$(dirname "$0")/.."

art=${ART:-"$HOME/TuiLaoShi art/clean"}
chapters=${CHAPTERS:-"$HOME/TuiLaoShi art/episode-1/ghibli"}
catalog=ios/App/Assets.xcassets
quality=80

folder() { # folder DIR: an empty asset-catalog folder at DIR
  rm -rf "$1"
  mkdir -p "$1"
  printf '{\n  "info" : { "author" : "xcode", "version" : 1 }\n}\n' > "$1/Contents.json"
}

imageset() { # imageset SET FILE: an imageset holding FILE alone
  mkdir -p "$1"
  printf '{\n  "images" : [\n    { "filename" : "%s", "idiom" : "universal" }\n  ],\n  "info" : { "author" : "xcode", "version" : 1 }\n}\n' "$2" > "$1/Contents.json"
}

shrink() { # shrink SRC SET NAME PX: SRC as SET/NAME.jpg, at most PX on its longest side
  imageset "$2" "$3.jpg"
  sips -s format jpeg -s formatOptions "$quality" -Z "$4" "$1" --out "$2/$3.jpg" > /dev/null
}

paintings() { # paintings KIND [FOLDER]: the kind's finished paintings, one per line
  find "${2:-$art}/$1" -maxdepth 1 -type f -name '*.png' \
    ! -name '*.before.png' ! -name '*.try[0-9]*.png' ! -name '*.flared.png' | LC_ALL=C sort
}

portraits() {
  local out=$catalog/Portraits used n=0 old=0 f name src
  folder "$out"
  used=$(mktemp)
  for f in assets/images/demons/*.png assets/images/soldiers/*.png assets/images/spirits/*.png; do
    name=$(basename "$f" .png)
    src="$art/portrait/$name.png"
    if [ -f "$src" ]; then
      shrink "$src" "$out/portrait-$name.imageset" "$name" 1200
      echo "$name" >> "$used"
      n=$((n + 1))
    else
      imageset "$out/portrait-$name.imageset" "$name.png"
      command cp -f "$f" "$out/portrait-$name.imageset/$name.png"
      echo "portraits: no clean painting of $name; kept its 320 px picture" >&2
      old=$((old + 1))
    fi
  done
  while IFS= read -r f; do
    name=$(basename "$f" .png)
    grep -qxF "$name" "$used" || echo "portraits: $name is painted but no battle shows it" >&2
  done < <(paintings portrait)
  rm -f "$used"
  echo "portraits: $n clean, $old old, in $out"
}

regions() { # regions KIND DIR PREFIX PX: one imageset per region's painting
  local out=$catalog/$2 n=0 f id
  folder "$out"
  while IFS= read -r f; do
    id=$(basename "$f" .png)
    grep -q "{id: $id," internal/journey/content/regions.yaml ||
      { echo "$1: $id is not a region; skipped" >&2; continue; }
    shrink "$f" "$out/$3-$id.imageset" "$id" "$4"
    n=$((n + 1))
  done < <(paintings "$1")
  echo "$1: $n in $out"
}

towns() {
  local out=$catalog/Towns n=0 f id
  folder "$out"
  while IFS= read -r f; do
    id=$(basename "$f" .png)
    grep -qx -- "- id: $id" internal/journey/content/towns.yaml ||
      { echo "towns: $id is not a town; skipped" >&2; continue; }
    shrink "$f" "$out/town-$id.imageset" "$id" 1600
    n=$((n + 1))
  done < <(paintings town)
  echo "towns: $n in $out"
}

chapters() {
  local out=$catalog/Chapters scenes=0 cast=0 f id
  [ -d "$chapters/scene" ] && [ -d "$chapters/portrait" ] ||
    { echo "chapters: no paintings at $chapters (set CHAPTERS); left as they are" >&2; return 0; }
  folder "$out"
  while IFS= read -r f; do
    id=$(basename "$f" .png)
    shrink "$f" "$out/chapter-$id.imageset" "$id" 1600
    scenes=$((scenes + 1))
  done < <(paintings scene "$chapters")
  while IFS= read -r f; do
    id=$(basename "$f" .png)
    shrink "$f" "$out/cast-$id.imageset" "$id" 1200
    cast=$((cast + 1))
  done < <(paintings portrait "$chapters")
  echo "chapters: $scenes scenes and $cast people in $out"
}

[ -d "$art" ] || [ "$*" = chapters ] || { echo "no paintings at $art (set ART)" >&2; exit 1; }
[ $# -gt 0 ] || set -- all
for kind in "$@"; do
  case $kind in
    portraits) portraits ;;
    maps) regions map Maps map 2048 ;;
    vistas) regions vista Vistas vista 1400 ;;
    towns) towns ;;
    chapters) chapters ;;
    all) portraits; regions map Maps map 2048; regions vista Vistas vista 1400; towns; chapters ;;
    *) echo "usage: $0 [portraits|maps|vistas|towns|chapters|all ...]" >&2; exit 2 ;;
  esac
done
du -sh "$catalog"
