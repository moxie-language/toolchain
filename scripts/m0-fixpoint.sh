#!/bin/bash
# M0 - reproduce the nano-Moxie fixpoint on a build host.
#
#   legacy -> s1 -> s2 -> s3, assert sha256(s2) == sha256(s3)
#
# Every generation is built with -no-main-arena. The first generation needs it
# too: without it s1 carries the main arena, and its build of s2 was measured
# at 78 minutes before the 2G box killed it (task s1, anon-rss 2,092,564 kB).
# The flag is what keeps the self-mutating emitter methods from holding
# sovereign arenas that cannot be compacted while a large package is built.
#
# Run from a clean `nano-moxie` checkout on the workhorse build host
# (`ssh root@workhorse`, checkout /root/nano-moxie):
#
#   scripts/m0-fixpoint.sh [outdir]
#
# The runtime bake is not part of this chain. `build-runtime` at this commit is
# superlinear per function (43s -> 193s -> 766s by the tenth function of the
# runtime package, measured 2026-11-22) and the plan's M0 gate is s2 == s3, not
# the bake. All three generations therefore share the existing
# sysroot/runtime_go.bc.
#
# The legacy step runs unboxed, as claude.md says: it is the Go program that
# builds the boxed compiler and its LLVM objects are outside the Go heap, so it
# does not fit the box (OOM-killed at 2G with anon-rss 2,091,796 kB). s1, s2 and
# s3 run through scripts/moxbox.sh; the compiler refuses to run outside it.
set -u

root=$(git rev-parse --show-toplevel) || exit 2
cd "$root" || exit 2
out="${1:-$HOME/mxc-builds/nano-moxie/m0}"
mkdir -p "$out" || exit 2
export MOXIEROOT="$root"

if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	echo "m0: tracked files have uncommitted changes; commit or stash first" >&2
	exit 2
fi
if [ ! -x ./legacy/moxie ]; then
	echo "m0: legacy/moxie missing; run legacy/build.sh first" >&2
	exit 2
fi
tip=$(git rev-parse --short HEAD)
branch=$(git branch --show-current)
echo "m0: tip $tip ($branch)" > "$out/run.txt"

status() {
	printf '%s | %s | %s | %s | %s\n' "$1" "$2" "$3" "$4" "$5" > "$out/status.txt"
	printf 'm0: %s\n' "$(cat "$out/status.txt")"
}

peak() {
	# The stage log carries the compiler's own accounting: `mem ... rss=NNNMB`
	# lines and the SSA arena's `net=` bytes. The cgroup journal only rounds to
	# the child unit ("1G memory peak"), which cannot answer a 1G question.
	local log="$1" rss net
	rss=$(grep -ao 'rss=[0-9]*MB' "$log" 2>/dev/null | sed 's/rss=//;s/MB//' | sort -n | tail -1)
	net=$(grep -ao 'net=[0-9]*' "$log" 2>/dev/null | sed 's/net=//' | sort -n | tail -1)
	if [ -z "$rss" ] && [ -z "$net" ]; then
		printf 'n/a'
		return
	fi
	printf 'rss=%sMB arena_net=%sMB' "${rss:-?}" "$(( ${net:-0} / 1048576 ))"
}

run_stage() {
	name=$1
	boxed=$2
	shift 2
	log="$out/$name.log"
	start=$(date +%s)
	start_iso=$(date -Is)
	{
		echo "=== $name: $* ==="
		date -Is
	} > "$log"
	TIMEFORMAT='time elapsed=%3R user=%3U sys=%3S'
	{ time "$@"; } >> "$log" 2>&1
	rc=$?
	end=$(date +%s)
	if [ "$boxed" = 1 ]; then
		pk=$(peak "$log")
	else
		pk="n/a (unboxed)"
	fi
	printf '%s rc=%s wall=%ss peak=%s\n' "$name" "$rc" "$((end - start))" "$pk" >> "$out/run.txt"
	printf '%s\n' "$((end - start))" > "$out/$name.wall"
	[ "$rc" -eq 0 ]
}

status s1 pending none 0s "build s1 (legacy, unboxed)"
run_stage s1 0 ./legacy/moxie build -a -no-main-arena -o "$out/s1" ./_mxc_stage4 || { status s1 FAIL legacy 0s "see $out/s1.log"; exit 1; }
run_stage s1-version 1 ./scripts/moxbox.sh "$out/s1" version || { status s1 FAIL version 0s "see $out/s1-version.log"; exit 1; }

status s2 s1-ok none "$(cat "$out/s1.wall")s" "build s2 (s1, boxed)"
run_stage s2 1 ./scripts/moxbox.sh "$out/s1" build -a -no-main-arena -o "$out/s2" ./_mxc_stage4 || { status s2 FAIL s1 "$(cat "$out/s1.wall")s" "see $out/s2.log"; exit 1; }
run_stage s2-version 1 ./scripts/moxbox.sh "$out/s2" version || { status s2 FAIL version 0s "see $out/s2-version.log"; exit 1; }

status s3 s2-ok none "$(cat "$out/s1.wall")s+$(cat "$out/s2.wall")s" "build s3 (s2, boxed)"
run_stage s3 1 ./scripts/moxbox.sh "$out/s2" build -a -no-main-arena -o "$out/s3" ./_mxc_stage4 || { status s3 FAIL s2 "$(cat "$out/s1.wall")s+$(cat "$out/s2.wall")s" "see $out/s3.log"; exit 1; }

sha256sum "$out/s2" "$out/s3" | tee "$out/sha256.txt"
if cmp -s "$out/s2" "$out/s3"; then
	status M0 PASS "s2 == s3" "$(cat "$out/s1.wall")s+$(cat "$out/s2.wall")s+$(cat "$out/s3.wall")s" "M1 done; tag nano-1.0"
	exit 0
fi
status M0 FAIL "s2 != s3" "$(cat "$out/s1.wall")s+$(cat "$out/s2.wall")s+$(cat "$out/s3.wall")s" "read $out/s2.log and $out/s3.log; do not prune"
exit 1
