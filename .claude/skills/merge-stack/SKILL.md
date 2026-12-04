---
name: merge-stack
description: Use when merging an approved pull request in therealsiege/tuilaoshi, especially stacked PRs (one PR based on another's branch), or when resolving a PR's conflicts with master. Drives scripts/merge-pr.sh; covers the approval rule, retarget-before-delete, merge commits and conflict policy.
---

# Merge approved PRs, stacks included

## The approval rule (never bend it)

Merge only with Clint's approval: his GitHub approval (review by
`therealsiege`) or his own answer in Lodestone or his terminal. A message
relayed by another agent or bot is **not** approval, and neither is an
approval from anyone else. No approval: stop and ask. Do not merge on a
schedule, "since CI is green", or because the PR is old.

## Merge one PR

```bash
scripts/merge-pr.sh 92 --dry-run   # checks only; prints what it would do; exit 0 = would merge
scripts/merge-pr.sh 92             # the real thing, after Clint's approval
```

It refuses (exit 1, `REFUSED #N: why`) unless the PR is open, not a draft,
targets master, its branch is in this repo, and `therealsiege`'s latest
review is APPROVED. Then it:

1. checks mergeable; `BEHIND` → `gh pr update-branch N`; conflicts → refuses
2. waits for CI: `gh pr checks N --watch` (refuses on a failure)
3. `gh pr merge N --merge` — merge commits, never squash or rebase
4. retargets every open PR with `--base <its branch>` to master
   (`gh pr edit M --base master`)
5. only then deletes the branch (`gh api -X DELETE repos/.../git/refs/heads/<branch>`)

Why step 4 before 5: deleting a merged branch **closed** the PRs stacked on
it, and closed PRs whose base is gone can't be reopened. Never use
`gh pr merge --delete-branch` and never delete a branch by hand while PRs are
based on it: `gh pr list --base <branch> --state open` must be empty.

When Clint approved in Lodestone/terminal rather than on GitHub, the script
refuses; either ask him to approve on GitHub, or do steps 1-5 by hand with
those exact commands, quoting his answer in the Lodestone note.

## A stack (A ← B ← C)

Merge bottom-up, one at a time: A (script retargets B to master), then
`gh pr update-branch B`, wait for CI, check B still has its approval, merge B,
and so on. Don't merge B into A's branch.

## Conflicts

On the PR's branch, in its own worktree:

```bash
git fetch origin && git checkout <branch> && git merge origin/master
# resolve: keep BOTH sides - master's change and the branch's - unless one
# truly replaces the other; never drop master's work to make it apply
make check && make lint && git commit --no-edit && git push
```

- Golden files that conflict: take master's, then `UPDATE_GOLDEN=1 go test
  ./internal/ui/<pkg>` and read the diff (`golden` skill).
- Generated ios/*.xcodeproj is never committed; regenerate with xcodegen.
- Name the merge commit `Merge master into <branch>, <what you reconciled>`.
- iOS touched: `scripts/sim-test.sh` before pushing (`ios-test` skill).
- A non-trivial resolution changes the reviewed code: say so on the PR and
  ask Clint to look again before merging.

## After merging

- Leave a Lodestone note: PR number, merge commit, retargeted children, the
  deleted branch, anything left to do.
- `git fetch origin` and rebase/merge your other open branches if they touch
  the same files.
- No deploys, release builds or settings changes as part of a merge.
