#!/usr/bin/env bash
# Copies the game's portraits (assets/images: demons, soldiers, spirits;
# 320px) into the iOS app's asset catalog as Portraits/portrait-NAME, the
# names the mobile engine's battles give (mobile/battle.go). Run it again
# after painting new portraits.
set -euo pipefail
cd "$(dirname "$0")/.."

out=ios/App/Assets.xcassets/Portraits
rm -rf "$out"
mkdir -p "$out"
printf '{\n  "info" : { "author" : "xcode", "version" : 1 }\n}\n' > "$out/Contents.json"
for f in assets/images/demons/*.png assets/images/soldiers/*.png assets/images/spirits/*.png; do
  name=$(basename "$f" .png)
  set="$out/portrait-$name.imageset"
  mkdir -p "$set"
  cp "$f" "$set/$name.png"
  printf '{\n  "images" : [\n    { "filename" : "%s.png", "idiom" : "universal" }\n  ],\n  "info" : { "author" : "xcode", "version" : 1 }\n}\n' "$name" > "$set/Contents.json"
done
echo "$(ls "$out" | grep -c imageset) portraits in $out"
