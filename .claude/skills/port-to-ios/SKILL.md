---
name: port-to-ios
description: Use when bringing a Mac terminal feature (internal/ui/*) to the iPhone app (ios/), or adding any iPhone screen that needs game rules from Go. The runbook used for road, battles, towns, camp, party, forge, collection, checks and chat - rules in a UI-free Go package, a JSON facade in mobile/, a SwiftUI screen, tests and a screenshot.
---

# Port a Mac feature to the iPhone

One feature per PR. Order matters: Go rules first, Mac unchanged, then the
facade, then Swift.

## 1. Move the rules out of the Mac UI

- Find the rules inside `internal/ui/<pkg>` (Bubble Tea models mix rules with
  rendering). Move the rules to a UI-free `internal/<pkg>` (examples:
  `internal/town`, `internal/fight`, `internal/road`, `internal/camp`,
  `internal/forge`, `internal/collection`). No lipgloss/bubbletea imports there.
- Make the Mac UI call the new package. **Mac golden tests must not change**:
  `go test ./internal/ui/...` passes without `UPDATE_GOLDEN` (see the `golden`
  skill). A golden diff here means the move changed behaviour; fix the move.
- Unit-test the new package in Go (`internal/<pkg>/*_test.go`), clocks pinned
  with `time.Date(..., time.UTC)`.

## 2. A JSON facade in mobile/

gomobile only passes simple types, so each call returns a JSON string.
Models: `mobile/town.go` (state kept in the Core between calls: the `visit`
struct), `mobile/battle.go` (`StartEncounter`, `BattleState`, `BattleChoose`).

- `func (c *Core) Thing(args) (string, error)` returning `json.Marshal` of a
  small struct with `json:"..."` tags; keep under-way state on `Core`.
- Chinese for display goes out glossed: use `c.glosser` (mobile/reading.go)
  so each word carries its pinyin and meaning. One glosser for every screen;
  don't build pinyin another way.
- English alongside Chinese for early learners (an `english` field), as the
  other facades do.
- Claude goes through the game's server only: `claude.NewServer`
  (internal/claude/server.go). Map its errors to a reason the screen shows:
  `ErrSignedOut` (sign in again), `ErrServerCap` (today's limit),
  `ErrInvitedOnly` (invited accounts), `ErrOffline` (no connection, nothing
  spent). Use `errors.Is`.
- Go test in `mobile/<thing>_test.go` (see `mobile/battle_test.go`,
  `mobile/town_test.go`): open a Core on a temp wiki, call the facade, decode.
- Keep files under 500 lines (`scripts/check-file-length.sh` runs in `make check`).

## 3. SwiftUI screen in ios/App

- Decode the JSON into `Decodable` structs (see `ios/App/Battle.swift`,
  `Town.swift`, `Party.swift`); call the core off the main actor the way
  `Engine.call { try $0.core... }` does (ios/App/Engine.swift).
- Style with `Theme` (ios/App/Theme.swift: `Theme.jade` etc.), not ad-hoc colours.
- Chinese with pinyin over it: `ChineseText` (ios/App/Town.swift) and
  ios/App/Pinyin.swift; English under it for early learners.
- **One door** in camp: a `case` in `enum Door` (ios/App/CampView.swift) with
  title (`"谈 Talk with Claude"` style), subtitle and SF Symbol, and its view in
  the `navigationDestination` switch. Identifier is `door.<rawValue>`.
- Accessibility identifiers on everything a UI test taps (`road.west`,
  `camp.due`).
- If the screen needs a test-only start, add a launch argument read with
  `ProcessInfo.processInfo.arguments.contains("-my-arg")` and list it in the
  `ios-test` skill.
- xcodegen picks new files up from `ios/App`; never commit `ios/*.xcodeproj`.

## 4. Tests and a screenshot

- Go: `go test ./internal/<pkg> ./mobile`.
- iOS core test in `ios/Tests/<Feature>Tests.swift`: `MobileOpen(wiki, progress)`
  on the bundled wiki, call the facade from Swift, decode (model:
  `ios/Tests/PartyForgeTests.swift`).
- UI test in `ios/UITests/<Feature>UITests.swift`: launch with
  `["-fresh-progress", "-quiet"]` (+ `-reach-stage N`, `-force-encounter`,
  `-signed-out`, `-forge-sample` as needed), tap `door.<x>`, assert the screen,
  and save ONE kept screenshot attachment named for the feature.
- Run (see `ios-test` skill):

```bash
make ios-core
scripts/sim-test.sh --only TuiLaoShiTests/<Feature>Tests --no-core
scripts/sim-test.sh --only TuiLaoShiUITests/<Feature>UITests --no-core --screenshot <feature>
```

Read the screenshot PNG it copies to `ios/build/screenshots/` and check
pinyin sits over the Chinese and nothing is clipped. Put it in the PR body
(drag into the GitHub description, or describe what it shows).

## 5. Before the PR

Run the `ship-check` skill: `make check && make lint`, `make ios-core`, the
full `scripts/sim-test.sh`. Commit only after they pass, chained with `&&`.
