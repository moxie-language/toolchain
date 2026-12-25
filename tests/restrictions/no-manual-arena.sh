#!/bin/bash
# The manual-arena vocabulary is gone and must not come back.
#
#   tests/restrictions/no-manual-arena.sh
#
# docs/plan-manual-arena-recursion.md invariant 1 names the identifiers that
# implemented manual allocation mode. They were deleted from the runtime and
# every caller was converted; this check is what keeps a future edit from
# reintroducing the mode under the old name, which is exactly how it survived
# two previous attempts to remove it.
#
# Documentation may still describe the mode (that is how the reason it was
# removed stays readable), so the search covers source and scripts only, and
# skips this file, which necessarily contains the names it looks for.
set -u

root=$(cd "$(dirname "$0")/../.." && pwd)
cd "$root" || exit 2

names='ManualArenaEnter|ManualArenaExit|manualArena|manualFrame|manualStack|manualTop|codecInManualArena|codecInManualFrame|ManualFrameDepth'

hits=$(grep -rnE "\b($names)\b" \
	--include='*.mx' --include='*.go' --include='*.sh' --include='*.txt' \
	--exclude-dir=docs --exclude-dir=.git --exclude-dir=.fmt-gate \
	--exclude=no-manual-arena.sh . 2>/dev/null)

if [ -n "$hits" ]; then
	echo "no-manual-arena: the manual allocation mode is back:" >&2
	echo "$hits" >&2
	echo "no-manual-arena: see docs/plan-manual-arena-recursion.md invariant 1" >&2
	exit 1
fi

echo "no-manual-arena: pass (no manual-arena identifier in the tree)"
