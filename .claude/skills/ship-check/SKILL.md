---
name: ship-check
description: Use before committing, pushing or opening a pull request in this repo - the exact checks to run for Go, the iPhone app and the web server, and how to chain the commit on them so a failure can't slip through.
---

# Before a commit or PR

Run what the change touches; every step must exit 0. Never pipe `make` or
`xcodebuild` into `tail`/`grep` (the pipe's status hides the failure); if you
want less output, redirect to a file and check `$?`.

| Changed | Run |
|---|---|
| anything Go (cmd, internal, mobile) | `make check && make lint` |
| mobile/ or internal/ used by mobile | + `make ios-core` |
| ios/ or mobile/ | + `scripts/sim-test.sh` (full suite) |
| web/ | + `cd web && npm ci && npm test && npm run lint && npm run build` |
| internal/ui goldens | + read the golden diff (`golden` skill) |

`make check` is what CI runs: gofmt, `scripts/check-file-length.sh` (500-line
limit, baseline in scripts/file-length-baseline.txt), `go vet`, `go build`,
`go test ./...`. `make lint` is golangci-lint v2.14.0.

## The commit, chained on the checks

```bash
make check && make lint && git add <files> && git commit -m "$(cat <<'EOF'
<Sentence-case summary of what changes for the player or developer>

<Why, and what was checked.>

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
)"
```

iOS too:

```bash
make check && make lint && make ios-core && scripts/sim-test.sh --no-core && git commit ...
```

Web too (in a subshell so the cwd comes back):

```bash
make check && make lint && (cd web && npm ci && npm test && npm run lint && npm run build) && git commit ...
```

Never `make ios` (sound, shared simulator). Never `--no-verify`.

## Before the PR

- `git fetch origin && git merge origin/master` (or rebase a private branch),
  then the checks again.
- `git status` clean: no ios/*.xcodeproj, ios/build, wiki/progress.db,
  wiki/private, .env (the repo is public).
- Branch from origin/master; PR to master; merge commits only (`merge-stack`).
- PR body: what changed, how it was checked (commands and results), the
  screenshot for UI work, `Refs #N` / `Fixes #N`, and end with
  `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.

```bash
gh pr create --base master --head <branch> --title "<summary>" --body-file "$D/body.md"
gh pr checks <N> --watch      # CI runs make check and make lint on ubuntu
```

(`D=$(mktemp -d); trap 'rm -rf "$D"' EXIT` for the body file; no fixed /tmp paths.)
