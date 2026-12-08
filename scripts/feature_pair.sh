#!/bin/bash
# Build the compiler pair the feature fixtures are held to.
#
#   scripts/feature_pair.sh
#
# A = the legacy compiler's build of stage4 (the Go bootstrap path).
# B = A's own build of stage4 (stage4's own emitter, with -a so nothing is
#     reused from a compiler built by the other side).
#
# The fixtures are run against both because the two compilers emit the same
# feature independently; a case that passes under one says nothing about the
# other. Hashes are printed so a run can be tied to a pair.
#
# A build killed mid-write leaves the package cache inconsistent - the next run
# dies with "failed to load bitcode file: read ... No such file or directory",
# naming a pkg-*.bc that is gone. The fix is to clear it, not to rebuild around
# it: rm -rf ~/.cache/moxie (or $MOXIEPATH). It is a cache, so the only cost is
# a cold build.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 1
export MOXIEROOT="$ROOT"

A="$ROOT/mxc-feat-a"
B="$ROOT/mxc-feat-b"

# The Go compiler is the root of the pair, so it is rebuilt here: a pair built
# by a stale legacy/moxie silently tests a compiler nobody changed.
echo "=== legacy: go build"
if ! (cd legacy && ../scripts/moxbox.sh ./build.sh) >"$ROOT/tmp/feature_pair-legacy.log" 2>&1; then
	echo "FAIL: legacy did not build; see tmp/feature_pair-legacy.log" >&2
	exit 1
fi
echo "legacy: $(sha256sum legacy/moxie | cut -c1-16)"

echo "=== A: legacy -> stage4"
# -a: every bootstrap step is cold, so a package object from an earlier build
# cannot hide a rule that has since been added to the compiler. A warm A build
# reported no arrays in pkg/syntax and stage4 then rejected the package.
if ! ./legacy/moxie build -a -no-sov -o "$A" ./_mxc_stage4 >"$ROOT/tmp/feature_pair-a.log" 2>&1; then
	echo "FAIL: legacy could not build stage4; see tmp/feature_pair-a.log" >&2
	exit 1
fi
echo "A: $(sha256sum "$A" | cut -c1-16)"

echo "=== B: A -> stage4 (-a)"
if ! scripts/moxbox.sh env MOXIEROOT="$ROOT" "$A" build -a -no-sov -o "$B" ./_mxc_stage4 >"$ROOT/tmp/feature_pair-b.log" 2>&1; then
	echo "FAIL: A could not build stage4; see tmp/feature_pair-b.log" >&2
	exit 1
fi
echo "B: $(sha256sum "$B" | cut -c1-16)"
echo "pair ready: FEAT_A=$A FEAT_B=$B"
