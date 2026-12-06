---
name: golden
description: Use when a Mac terminal UI golden test (internal/ui/**/testdata/*.golden) fails, when a UI change needs its snapshots rewritten, or when writing a test whose screen depends on the date or time. Covers UPDATE_GOLDEN, reviewing the diff, and pinning time to UTC.
---

# Golden tests for the Mac UI

Screens rendered in tests are compared with `testdata/<name>.golden` by
`uitest.Golden` (internal/ui/uitest/golden.go), colours and trailing spaces
stripped.

## A golden test failed

1. Read the failure: it prints the diff between the golden and the screen.
2. Decide which side is wrong. Intended UI change → update. Anything else
   (a port that should not change the Mac, a merge) → fix the code.
3. Update only the package that changed, then read every changed line:

```bash
UPDATE_GOLDEN=1 go test ./internal/ui/<pkg>
git diff --stat -- internal/ui/<pkg>/testdata
git diff -- internal/ui/<pkg>/testdata      # read it; each change must be one you meant
go test ./internal/ui/<pkg>                 # passes without UPDATE_GOLDEN
```

`make golden` rewrites all of internal/ui/...; use it only for a deliberate
change everywhere (a theme, a shared header), and still read the whole diff.

Never update a golden to make CI pass without knowing why it differs.
Unexpected content (another riddle, another mystery, a date) usually means a
test that depends on the clock or the machine's time zone.

## Time-dependent tests: pin UTC

CI runs in UTC; Clint's Mac is in Chicago. A fixed day in local time drew a
different seeded puzzle on each (the Fiery Eyes failure, PR #88). Always:

```go
day := time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC) // never time.Local, never time.Now()
```

Pass the clock in (a `now func() time.Time` field, or a `clockAt` struct as
in internal/ui/assessment/mock_test.go); don't call `time.Now()` in code a
golden test renders.

Prove it holds in other zones before committing:

```bash
TZ=UTC go test ./internal/ui/<pkg>
TZ=America/Chicago go test ./internal/ui/<pkg>
TZ=Asia/Shanghai go test ./internal/ui/<pkg>
```

All three pass, or the test still reads the local zone somewhere.

## Then

`make check && make lint` before committing (`ship-check` skill). Mention
regenerated goldens in the PR body with one line on why they changed.
