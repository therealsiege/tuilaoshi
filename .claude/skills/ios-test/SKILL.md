---
name: ios-test
description: Use when running the iPhone app's tests (ios/Tests unit tests, ios/UITests UI tests) or taking a simulator screenshot, in this repo. Runs them on a private simulator with scripts/sim-test.sh so parallel agents never kill each other's apps, and covers time-zone pinning and launch arguments.
---

# iOS tests on a private simulator

Always `scripts/sim-test.sh`. Never `make ios` (it opens the app with sound on
the shared "iPhone 17 Pro") and avoid `make ios-test` (shared simulator by name).

Why: agents sharing one simulator killed each other's apps mid-test
("signal kill", "Restarting after unexpected exit"), and two simulators are both
named "iPhone 17 Pro", so `name=` destinations pick either one.

One suite at a time per Mac: two suites at once starve each other and UI tests
time out. The script takes a lock shared by every run on the Mac and waits,
saying so, while another suite runs; a lock whose owner has ended is cleared.
Don't start a second suite with `--no-lock` to get ahead of the queue.

## Run

```bash
scripts/sim-test.sh                                    # full suite: make ios-core, xcodegen, all tests
scripts/sim-test.sh --only TuiLaoShiTests              # unit tests only (fast)
scripts/sim-test.sh --only TuiLaoShiUITests/TownUITests
scripts/sim-test.sh --only TuiLaoShiTests/CoreTests/testTheEngineReviewsACardOnIOS --no-core
scripts/sim-test.sh --tz Asia/Shanghai --only TuiLaoShiTests
scripts/sim-test.sh --only TuiLaoShiUITests/ScreenshotTests --screenshot 1-camp
```

What it does: creates `tuilaoshi-test-<random>` (iPhone 17 Pro, newest iOS
runtime), boots it, `make ios-core` (skip with `--no-core` when mobile/ and
internal/ are unchanged since the last build), `xcodegen generate`,
`xcodebuild test -destination id=<udid>` into a log and result bundle under a
`mktemp -d` directory, prints a summary, deletes the simulator on exit (trap),
and **exits with xcodebuild's code**. `--only` repeats.

Read the summary, not just the exit code:

```
---- summary (xcodebuild exit 0) ----
result: Passed  executed: 45  passed: 45  failed: 0  skipped: 0
sim-test: log and results in /var/folders/.../sim-test.XXXX
```

On failure it lists `FAILED target/test: message` and the first `error:` lines;
the full log is `<dir>/xcodebuild.log`, results `<dir>/result.xcresult`
(`open` it in Xcode, or `xcrun xcresulttool get test-results summary --path`).

Never pipe `xcodebuild -quiet ... | tail`: the pipe's status hides the failure.
If you must call xcodebuild yourself, redirect to a file and check `$?`.

## Launch arguments (ios/App)

UI tests set `app.launchArguments`; every test starts with
`["-fresh-progress", "-quiet"]` (new pilgrim, no voices or cues). Others:

| Argument | Effect (where) |
|---|---|
| `-fresh-progress` | deletes Application Support progress (Engine.swift) |
| `-quiet` | no speech, no sound cues (Engine.swift, Speech.swift) |
| `-reach-stage N` | with -fresh-progress, starts at stage N, e.g. 12 for towns, 20 (Engine.swift) |
| `-force-encounter` | a soldier on every wild step (Engine.swift) |
| `-open-tribulation` | opens the tribulation at camp (BaiguView.swift) |
| `-forge-sample` | the forge with sample items (Party.swift) |
| `-signed-out` | starts signed out of the server (Account) |
| `-boss-first` | every stage battle opens on its demon, past the soldiers; with -reach-stage 8 -open-tribulation, a boss's written question (mobile Core.BossFirst) |
| `-cut-off-sample` | a fixture screen for the cut-off check (CutOffSample.swift) |

`grep -rn 'arguments.contains' ios/App` lists the current set.

## Cut-off buttons (large text)

`isHittable` passes a button whose label reads "A…" or that hangs off a
sheet or the screen. Assert `XCTAssertNil(button.cutOff(in: app))`
(ios/UITests/CutOff.swift): the frame must lie inside the window, and the
text Vision reads in it must spell the whole label. Large text:
`-UIPreferredContentSizeCategoryName UICTContentSizeCategoryAccessibilityXXXL`.

## Time zones

Go on iOS used UTC until `mobile.SetTimeZone` (PR #92, mobile/timezone.go):
a diary test failed every evening in Chicago. To pin a zone:

- `scripts/sim-test.sh --tz America/Chicago` boots the simulator with
  `SIMCTL_CHILD_TZ` (the app and every process on it) and passes
  `TEST_RUNNER_TZ` to xcodebuild (the test runner).
- Check an evening-only bug from the afternoon with a zone where it is
  already evening, e.g. `--tz Asia/Tokyo`, and once with `--tz UTC`.
- By hand: `SIMCTL_CHILD_TZ=Asia/Shanghai xcrun simctl boot <udid>`.

## Screenshots

From a test (preferred, it navigates there): save a kept attachment, then
`--screenshot NAME` copies attachments named `NAME*` to `ios/build/screenshots/<name>.png`.

```swift
let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot(), quality: .original)
a.name = "town-inn"; a.lifetime = .keepAlways; add(a)
```

By hand, on your own simulator only (never the shared "iPhone 17 Pro"):

```bash
D=$(mktemp -d); trap 'xcrun simctl delete "$U"; rm -rf "$D"' EXIT
U=$(xcrun simctl create "shot-$(basename "$D")" "iPhone 17 Pro")
xcrun simctl boot "$U" && xcrun simctl bootstatus "$U"
scripts/sim-test.sh --only TuiLaoShiTests     # builds ios/DerivedData first, if needed
xcrun simctl install "$U" ios/DerivedData/Build/Products/Debug-iphonesimulator/TuiLaoShi.app
xcrun simctl launch "$U" com.therealsiege.tuilaoshi -fresh-progress -quiet
xcrun simctl io "$U" screenshot "$D/camp.png"   # then Read the PNG to look at it
```

App Store screenshots: ScreenshotTests on `--device "iPhone 17 Pro Max"`
(the 6.9" size), into ios/AppStore/screenshots/6.9 (see its doc comment).
