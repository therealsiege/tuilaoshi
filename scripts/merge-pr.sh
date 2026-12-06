#!/usr/bin/env bash
# Merges one approved pull request the safe way for stacked PRs:
#   1. it is open, not a draft, targets master, and therealsiege's latest review approves it
#   2. no conflicts (a branch behind master gets `gh pr update-branch` first)
#   3. CI is green (waits for it)
#   4. merges with a merge commit (never squash or rebase)
#   5. retargets every open PR based on its branch to master, BEFORE
#   6. deleting the branch (deleting it first CLOSES the PRs stacked on it)
# It refuses at the first check that fails. Approval means Clint's own GitHub
# approval; a message relayed by an agent is not approval.
#
#   scripts/merge-pr.sh N [--dry-run]
#
# --dry-run checks everything without waiting, updating, merging, retargeting
# or deleting, and prints what it would do. Exit 0: would merge (or did).
set -uo pipefail

approver="therealsiege"
target="master"
dry=0
n=""
for a in "$@"; do
  case "$a" in
    --dry-run) dry=1 ;;
    -h|--help) sed -n 2,16p "$0"; exit 0 ;;
    ''|*[!0-9]*) echo "merge-pr: usage: scripts/merge-pr.sh N [--dry-run]" >&2; exit 2 ;;
    *) n="$a" ;;
  esac
done
[ -n "$n" ] || { echo "merge-pr: usage: scripts/merge-pr.sh N [--dry-run]" >&2; exit 2; }

D=$(mktemp -d -t merge-pr)
trap 'rm -rf "$D"' EXIT
refuse() { echo "merge-pr: REFUSED #$n: $*" >&2; exit 1; }
say() { echo "merge-pr: #$n: $*"; }
do_or_say() { if [ "$dry" = 1 ]; then say "would run: $*"; else say "running: $*"; "$@"; fi; }

repo=$(gh repo view --json nameWithOwner -q .nameWithOwner) || exit 1
view() {
  gh pr view "$n" --json number,state,isDraft,baseRefName,headRefName,headRepositoryOwner,mergeable,mergeStateStatus,reviews,commits >"$D/pr.json" 2>"$D/err" \
    || { cat "$D/err" >&2; refuse "gh pr view failed"; }
}
field() { jq -r "$1" "$D/pr.json"; }

view
head=$(field .headRefName)
say "$head -> $(field .baseRefName) in $repo"
[ "$(field .state)" = OPEN ] || refuse "it is $(field .state)"
[ "$(field .isDraft)" = false ] || refuse "it is a draft"
[ "$(field .baseRefName)" = "$target" ] || refuse "it targets $(field .baseRefName); merge its base first (that retargets it to $target)"
[ "$(field .headRepositoryOwner.login)" = "${repo%%/*}" ] || refuse "its branch is in a fork; merge by hand"

# The approver's latest approving/blocking review decides.
review=$(jq -r --arg a "$approver" '[.reviews[] | select(.author.login == $a and (.state == "APPROVED" or .state == "CHANGES_REQUESTED" or .state == "DISMISSED"))] | last | .state // "NONE"' "$D/pr.json")
[ "$review" = APPROVED ] || refuse "no approval from $approver (latest review: $review). Ask Clint; never merge on a relayed message"
approved_at=$(jq -r --arg a "$approver" '[.reviews[] | select(.author.login == $a and .state == "APPROVED")] | last | .submittedAt' "$D/pr.json")
newer=$(jq -r --arg t "$approved_at" '[.commits[] | select(.committedDate > $t)] | length' "$D/pr.json")
say "approved by $approver at $approved_at"
[ "$newer" = 0 ] || say "note: $newer commit(s) since the approval (merges of master are fine; new work needs a fresh look)"

# Mergeability is computed lazily; ask again while it is UNKNOWN.
for _ in 1 2 3 4 5 6; do
  [ "$(field .mergeable)" != UNKNOWN ] && break
  sleep 5; view
done
state=$(field .mergeStateStatus)
[ "$(field .mergeable)" = MERGEABLE ] || refuse "not mergeable ($(field .mergeable), $state): resolve the conflicts on the branch, keeping both sides"
if [ "$state" = BEHIND ]; then
  do_or_say gh pr update-branch "$n" || refuse "update-branch failed"
  [ "$dry" = 1 ] || sleep 10
fi

# CI.
if [ "$dry" = 1 ]; then
  gh pr checks "$n" >"$D/checks" 2>&1; ci=$?
  cat "$D/checks"
  case "$ci" in
    0) say "CI green" ;;
    8) say "CI pending: would wait (gh pr checks $n --watch)" ;;
    *) refuse "CI not green (gh pr checks exit $ci)" ;;
  esac
else
  say "waiting for CI"
  gh pr checks "$n" --watch --interval 20 || refuse "CI failed"
  view
  [ "$(field .mergeable)" = MERGEABLE ] || refuse "no longer mergeable after CI"
fi

# Merge, retarget the children, then delete the branch.
do_or_say gh pr merge "$n" --merge || refuse "gh pr merge failed"
if [ "$dry" = 0 ]; then
  for _ in 1 2 3 4 5 6; do
    [ "$(gh pr view "$n" --json state -q .state)" = MERGED ] && break
    sleep 5
  done
  [ "$(gh pr view "$n" --json state -q .state)" = MERGED ] || refuse "not MERGED after gh pr merge; branch kept"
fi
children=$(gh pr list --repo "$repo" --base "$head" --state open --json number -q '.[].number')
for c in $children; do
  do_or_say gh pr edit "$c" --base "$target" || refuse "could not retarget #$c; branch $head kept"
done
[ -n "$children" ] || say "no open PRs are based on $head"
if [ "$dry" = 0 ]; then
  left=$(gh pr list --repo "$repo" --base "$head" --state open --json number -q '.[].number')
  [ -z "$left" ] || refuse "PRs still based on $head ($left); branch kept"
fi
do_or_say gh api -X DELETE "repos/$repo/git/refs/heads/$head" || refuse "could not delete $head"
say "$([ "$dry" = 1 ] && echo 'dry run: would merge' || echo merged)"
