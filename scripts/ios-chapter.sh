#!/usr/bin/env bash
# Puts the playable 3D chapter's files in ios/chapter, for the app to carry.
# They stay out of git. With three.js beside the page it plays offline.
#
#   scripts/ios-chapter.sh PATH_TO_SITE
set -euo pipefail
src=${1:?usage: scripts/ios-chapter.sh PATH_TO_SITE}
cd "$(dirname "$0")/.."
out=ios/chapter
three=0.187.0

[ -f "$src/index.html" ] || { echo "$src has no index.html"; exit 1; }
grep -q "https://cdn.jsdelivr.net/npm/three@$three/build/three.module.js" "$src/index.html" || {
  echo "The page doesn't ask for three.js $three from the CDN; update this script to match it."; exit 1; }

tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
(cd "$tmp" && npm pack --silent "three@$three" >/dev/null && tar -xzf "three-$three.tgz")

rm -rf "$out" && mkdir -p "$out/three"
cp -R "$src/." "$out/"
cp "$tmp/package/build/three.module.js" "$tmp/package/build/three.core.js" "$tmp/package/LICENSE" "$out/three/"
perl -pi -e "s#https://cdn.jsdelivr.net/npm/three\@$three/build/three.module.js#./three/three.module.js#" "$out/index.html"

if grep -rEl "(src|href|from|import)[ =(:]*[\"']https?://" "$out" --include='*.html' --include='*.js' --exclude-dir=three; then
  echo "These files still load something from the network."; exit 1
fi
du -sh "$out"
