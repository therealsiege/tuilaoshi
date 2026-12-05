#!/bin/bash
# The checks local-ci (~/.local/bin/local-ci) runs on this Mac before a PR
# is marked ready: the same as `make check` and `make lint`. local-ci already
# runs this through test-slot, so it doesn't call test-slot itself.
set -euo pipefail
cd "$(dirname "$0")/.."
make check
make lint
