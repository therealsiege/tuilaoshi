#!/bin/zsh
# Copies the repo's wiki into the app bundle at build time: content only.
# The bundle is the App Store's binary, so nothing from wiki/private goes
# in: the courses come from the game's server to accounts allowed them,
# after signing in (Settings, Download the course). Nor do the learner's
# progress, backups, saves or crash log.
set -eu
SRC="${SRCROOT}/../wiki/"
DEST="${TARGET_BUILD_DIR}/${UNLOCALIZED_RESOURCES_FOLDER_PATH}/wiki/"
mkdir -p "$DEST"
/usr/bin/rsync -a --delete --delete-excluded \
  --exclude '.DS_Store' --exclude 'progress.db*' --exclude 'backups/' \
  --exclude '*.imported' --exclude '*.adopted' --exclude 'saves/' --exclude 'sessions/' \
  --exclude 'crash.log' --exclude 'images/' \
  --exclude '/private/' \
  --exclude '/journey.yaml' --exclude '/study.yaml' --exclude '/word-schedule.yaml' \
  --exclude '/settings.yaml' --exclude '/forge.yaml' \
  "$SRC" "$DEST"
