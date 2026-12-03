#!/usr/bin/env bash
# Runs the iOS tests on a private simulator of its own, so agents running at
# the same time never kill each other's apps ("signal kill") and never pick
# one of the several simulators named "iPhone 17 Pro". Silent: it never
# runs `make ios`, and the tests launch the app with -fresh-progress -quiet.
#
#   scripts/sim-test.sh [--only TestBundle[/TestClass[/testMethod]]]... [--tz Zone]
#                       [--screenshot NAME] [--device "iPhone 17 Pro"] [--no-core]
#
# --only        passes -only-testing (repeatable), e.g. TuiLaoShiUITests/TownUITests
# --tz          the time zone for the simulator, the app and the test runner
#               (SIMCTL_CHILD_TZ at boot, TEST_RUNNER_TZ for xcodebuild)
# --screenshot  copies the tests' kept screenshot attachments whose names start
#               with NAME into ios/build/screenshots/
# --no-core     skips `make ios-core` (reuse ios/build/TuiLaoShiCore.xcframework)
# --no-lock     runs without waiting for another suite on this Mac
#
# One suite runs at a time on a Mac: two at once starve each other and UI
# tests time out (#155). The lock is a directory every run on this Mac
# shares, so its path is fixed on purpose, unlike scratch files; it holds
# the owner's PID, and a lock whose owner is gone is cleared.
#
# The log and result bundle stay in a mktemp directory (printed); the simulator
# is deleted on exit. Exits with xcodebuild's code (or the step that failed).
set -uo pipefail
cd "$(dirname "$0")/.."

only=()
tz=""
shot=""
device="iPhone 17 Pro"
core=1
lock=1
while [ $# -gt 0 ]; do
  case "$1" in
    --only) only+=("-only-testing:${2:?--only needs a test}"); shift 2 ;;
    --tz) tz="${2:?--tz needs a zone, e.g. America/Los_Angeles}"; shift 2 ;;
    --screenshot) shot="${2:?--screenshot needs a name}"; shift 2 ;;
    --device) device="${2:?--device needs a device type name}"; shift 2 ;;
    --no-core) core=0; shift ;;
    --no-lock) lock=0; shift ;;
    -h|--help) sed -n 2,24p "$0"; exit 0 ;;
    *) echo "sim-test: unknown argument $1" >&2; exit 2 ;;
  esac
done
if [ -n "$tz" ] && [ ! -e "/usr/share/zoneinfo/$tz" ]; then
  echo "sim-test: unknown time zone $tz" >&2; exit 2
fi

D=$(mktemp -d -t sim-test)
log="$D/xcodebuild.log"
result="$D/result.xcresult"
udid=""
lockdir="/tmp/tuilaoshi-sim-test-$(id -u).lock"
locked=0
cleanup() {
  if [ "$locked" = 1 ]; then rm -rf "$lockdir"; fi
  if [ -n "$udid" ]; then
    xcrun simctl shutdown "$udid" >/dev/null 2>&1
    xcrun simctl delete "$udid" >/dev/null 2>&1 && echo "sim-test: deleted simulator $udid"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT TERM

if [ "$core" = 1 ]; then
  echo "sim-test: building the Go core (make ios-core)"
  make ios-core >"$D/core.log" 2>&1; rc=$?
  if [ "$rc" -ne 0 ]; then
    echo "sim-test: make ios-core failed ($rc); see $D/core.log" >&2; tail -20 "$D/core.log" >&2; exit "$rc"
  fi
elif [ ! -d ios/build/TuiLaoShiCore.xcframework ]; then
  echo "sim-test: --no-core but ios/build/TuiLaoShiCore.xcframework is missing" >&2; exit 1
fi

if [ "$lock" = 1 ]; then
  said=0
  until mkdir "$lockdir" 2>/dev/null; do
    owner=$(cat "$lockdir/pid" 2>/dev/null)
    if [ -n "$owner" ] && ! kill -0 "$owner" 2>/dev/null; then
      echo "sim-test: clearing a lock left by $owner, which has ended"; rm -rf "$lockdir"; continue
    fi
    if [ "$said" = 0 ]; then echo "sim-test: another suite is running (pid ${owner:-?}); waiting for it"; said=1; fi
    sleep 15
  done
  echo $$ >"$lockdir/pid"
  locked=1
fi

dtype=$(xcrun simctl list devicetypes -j | jq -r --arg n "$device" '.devicetypes[] | select(.name == $n) | .identifier' | head -1)
# The newest runtime that runs this device: a device-specific runtime
# (e.g. one for a single new iPhone) refuses the others.
runtime=$(xcrun simctl list runtimes -j | jq -r --arg t "$dtype" '[.runtimes[] | select(.platform == "iOS" and .isAvailable
  and (.supportedDeviceTypes | any(.identifier == $t)))] | last | .identifier // empty')
if [ -z "$runtime" ] || [ -z "$dtype" ]; then
  echo "sim-test: no iOS runtime or no device type named \"$device\"" >&2; exit 1
fi
name="tuilaoshi-test-${D##*.}"
udid=$(xcrun simctl create "$name" "$dtype" "$runtime") || { echo "sim-test: simctl create failed" >&2; udid=""; exit 1; }
echo "sim-test: simulator $name ($udid)${tz:+, TZ=$tz}"
if [ -n "$tz" ]; then
  SIMCTL_CHILD_TZ="$tz" xcrun simctl boot "$udid" || exit 1
else
  xcrun simctl boot "$udid" || exit 1
fi
xcrun simctl bootstatus "$udid" >/dev/null || exit 1

(cd ios && xcodegen generate --quiet) >"$D/xcodegen.log" 2>&1 || {
  rc=$?; echo "sim-test: xcodegen failed ($rc)" >&2; cat "$D/xcodegen.log" >&2; exit "$rc"; }

echo "sim-test: xcodebuild test ${only[*]+${only[*]}} (log: $log)"
env ${tz:+TEST_RUNNER_TZ="$tz"} xcodebuild test -project ios/TuiLaoShi.xcodeproj -scheme TuiLaoShi \
  -destination "id=$udid" -derivedDataPath ios/DerivedData -resultBundlePath "$result" \
  ${only[@]+"${only[@]}"} >"$log" 2>&1
rc=$?

echo "---- summary (xcodebuild exit $rc) ----"
if [ -d "$result" ] && xcrun xcresulttool get test-results summary --path "$result" >"$D/summary.json" 2>/dev/null; then
  jq -r '"result: \(.result)  executed: \(.totalTestCount)  passed: \(.passedTests)  failed: \(.failedTests)  skipped: \(.skippedTests)"' "$D/summary.json"
  jq -r '.testFailures[]? | "FAILED \(.targetName)/\(.testIdentifierString // .testName): \(.failureText)"' "$D/summary.json" | head -20
else
  echo "no test results (the build likely failed)"
fi
if [ "$rc" -ne 0 ]; then
  echo "first errors:"
  grep -E 'error:|\*\* (BUILD|TEST) FAILED|Testing failed|signal kill|Restarting after unexpected exit' "$log" | head -15
fi

if [ -n "$shot" ] && [ -d "$result" ]; then
  out="ios/build/screenshots"
  mkdir -p "$out" "$D/attachments"
  xcrun xcresulttool export attachments --path "$result" --output-path "$D/attachments" >/dev/null 2>&1
  n=0
  if [ -f "$D/attachments/manifest.json" ]; then
    while IFS=$'\t' read -r file human; do
      [ -n "$file" ] || continue
      command cp -f "$D/attachments/$file" "$out/${human:-$file}" && n=$((n + 1)) && echo "screenshot: $out/${human:-$file}"
    done < <(jq -r --arg s "$shot" '.[].attachments[] | ((.suggestedHumanReadableName // "") | sub("_[0-9]+_[0-9A-F-]{36}(?<e>\\.[a-z]+)$"; "\(.e)")) as $h | select($h | startswith($s)) | [.exportedFileName, $h] | @tsv' "$D/attachments/manifest.json")
  fi
  [ "$n" -gt 0 ] || echo "screenshot: no attachment named $shot* (save one with XCTAttachment, lifetime .keepAlways)"
fi

echo "sim-test: log and results in $D"
exit "$rc"
