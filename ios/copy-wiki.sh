#!/bin/zsh
# Copies the repo's wiki into the app bundle at build time: content only.
# The app goes only to its learner (TestFlight), so it carries the courses
# and episodes he owns from wiki/private (courses/, episodes/); the rest of
# the private folder (the frequency list, pages the game writes), his
# progress, backups, saves and crash log never go into the app.
set -eu
SRC="${SRCROOT}/../wiki/"
DEST="${TARGET_BUILD_DIR}/${UNLOCALIZED_RESOURCES_FOLDER_PATH}/wiki/"
mkdir -p "$DEST"
/usr/bin/rsync -a --delete --delete-excluded \
  --exclude '.DS_Store' --exclude 'progress.db*' --exclude 'backups/' \
  --exclude '*.imported' --exclude '*.adopted' --exclude 'saves/' --exclude 'sessions/' \
  --exclude 'crash.log' --exclude 'images/' \
  --include '/private/' --include '/private/courses/***' --include '/private/episodes/***' --exclude '/private/**' \
  --exclude '/journey.yaml' --exclude '/study.yaml' --exclude '/word-schedule.yaml' \
  --exclude '/settings.yaml' --exclude '/forge.yaml' \
  "$SRC" "$DEST"
