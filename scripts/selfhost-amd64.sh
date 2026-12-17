#!/bin/bash
# Self-host chain on the direct AMD64 backend: the compiler compiled by the
# compiler compiled by the backend, until two generations agree.
#
#   scripts/selfhost-amd64.sh <driver> <outdir>
#
# <driver> is a stage4 binary that knows -codegen=mxc (built from the tree you
# want to bootstrap). Every stage runs inside scripts/moxbox.sh, so each is
# capped at 1 GB and two CPUs, and every IR->object step is mxc-llc: no clang,
# no opt, no llc. -no-sov is on every stage because the sovereign-arena codegen
# miscompiles the compiler (see docs/plan-amd64-backend.md, round 91); a
# fixpoint reached with it says nothing about the sov build, and the plan says
# so rather than pretending the flag is cosmetic.
#
# The fixpoint test is byte equality of s2 and s3. s1 is the driver's child and
# may differ from s2 for legitimate reasons (a different emitter compiling the
# emitter), so the chain converges one generation later than the naive test.
set -eu
DRIVER="${1:?usage: selfhost-amd64.sh <driver> <outdir>}"
OUT="${2:?usage: selfhost-amd64.sh <driver> <outdir>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
MXC="${MOXIE_MXC_LLC:-mxc-llc}"
UNIT="${MXBOX_UNIT:-mxbuild-selfhost}"

mkdir -p "$OUT"
cd "$ROOT"

stage() {
	local bin="$1" name="$2"
	echo "== $name: $bin builds ./_mxc_stage4"
	MXBOX_UNIT="$UNIT" MOXIEROOT="$ROOT" MOXIE_MXC_LLC="$MXC" \
		"$ROOT/scripts/moxbox.sh" sh -c \
		"cd '$ROOT' && '$bin' build -codegen=mxc -no-sov -o '$OUT/$name' ./_mxc_stage4" \
		>"$OUT/$name.log" 2>&1
	local rc=$?
	if [ $rc -ne 0 ] || [ ! -s "$OUT/$name" ]; then
		echo "   FAILED rc=$rc, log: $OUT/$name.log"
		tail -5 "$OUT/$name.log" | sed 's/^/   /'
		exit 1
	fi
	echo "   $(stat -c %s "$OUT/$name") bytes"
}

stage "$DRIVER" s1
stage "$OUT/s1" s2
stage "$OUT/s2" s3

if cmp -s "$OUT/s2" "$OUT/s3"; then
	echo "fixpoint: s2 == s3 ($(sha256sum "$OUT/s2" | cut -d' ' -f1))"
else
	echo "DIVERGED: s2 and s3 differ"
	sha256sum "$OUT/s2" "$OUT/s3"
	exit 1
fi
