#!/bin/bash
# The checks local-ci (~/.local/bin/local-ci) runs on this Mac, on the
# shared toolkit's stages (scripts/toolkit/lib/ci-local.sh; settings in
# .toolkit.env). A PR gets the light ones: Go's format, vet, build, tests
# and lint, and the server's lint, types and tests when it touches web/.
# A release train (CI_LOCAL_ALL=1) adds the iPhone's unit and UI tests on a
# private simulator. local-ci runs this through test-slot already.
. "$HOME/ComSci/Workspace/scripts/toolkit/lib/ci-local.sh"
ci_init
stage check 'make check'
stage lint 'make lint'
scoped_stage web '^web/' 'cd web && { [ -f node_modules/.package-lock.json ] && [ ! package-lock.json -nt node_modules/.package-lock.json ] || npm ci --no-audit --no-fund; } && npm run lint && npx tsc --noEmit && npm test'
heavy_stage ios 'sim-test'
ci_summary
