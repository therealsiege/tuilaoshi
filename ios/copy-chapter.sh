#!/bin/zsh
# Copies the playable chapter into the app bundle, when
# scripts/ios-chapter.sh has put one in ios/chapter.
set -eu
DEST="${TARGET_BUILD_DIR}/${UNLOCALIZED_RESOURCES_FOLDER_PATH}/chapter"
rm -rf "$DEST"
[ -f "${SRCROOT}/chapter/index.html" ] || { echo "No chapter to copy; the app opens at camp."; exit 0; }
mkdir -p "$DEST"
/usr/bin/rsync -a --exclude '.DS_Store' "${SRCROOT}/chapter/" "$DEST/"
