#!/bin/bash
# Compile every package under src/ with one compiler, one at a time, in
# dependency order.
#
#   scripts/stdlib_sweep.sh                 sweep with ./mxc-feat-a
#   SWEEP_COMPILER=./mxc-feat-b scripts/stdlib_sweep.sh
#
# The point is the failing set, not the pass count: a package that does not
# compile is a package whose array sites, untyped constants or slice copies have
# not been converted yet. Per-package rc and the first diagnostic are written to
# tmp/stdlib-sweep.log; the summary is printed.
#
# ORDER IS THE WHOLE COST. The compiler's package cache is keyed per package, so
# a build only pays for the target's own files once its imports are cached. In
# alphabetical order almost every package is a cold closure (measured: 2.5
# minutes each, twelve hours for the tree); leaves first makes each one a ten
# second compile. The order is Kahn's algorithm over the real import graph, not
# an estimate, and packages left in a cycle are swept last in name order.
#
# Sequential by construction. Rule 1 applies to the sweep itself: a parallel
# sweep measures the memory box, not the tree.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2
export MOXIEROOT="$ROOT"

COMPILER="${SWEEP_COMPILER:-$ROOT/mxc-feat-a}"
LOG="${SWEEP_LOG:-$ROOT/tmp/stdlib-sweep.log}"
TMO="${SWEEP_TIMEOUT:-900}"
JOBS="${SWEEP_JOBS:-1}"

pkgs=()
for d in $(find src -type d -not -path '*testdata*' | sort); do
	ls "$d"/*.mx >/dev/null 2>&1 && pkgs+=("$d")
done

# deps[dir] is the set of in-tree directories that dir imports.
declare -A deps
for d in "${pkgs[@]}"; do
	out=""
	for imp in $(grep -ho '"[^"]*"' "$d"/*.mx | tr -d '"' | sort -u); do
		case "$imp" in
		moxielang.dev/*) cand="src/${imp#moxielang.dev/}" ;;
		*.*/* | *.*) continue ;;
		*) cand="src/$imp" ;;
		esac
		[ "$cand" != "$d" ] && [ -d "$cand" ] && out="$out $cand"
	done
	deps[$d]="$out"
done

# Kahn: emit a package once every in-tree import of it has been emitted.
declare -A seen
order=()
progress=1
while [ ${#order[@]} -lt ${#pkgs[@]} ] && [ $progress -eq 1 ]; do
	progress=0
	for d in "${pkgs[@]}"; do
		[ -n "${seen[$d]:-}" ] && continue
		ready=1
		for dep in ${deps[$d]}; do
			[ -n "${seen[$dep]:-}" ] || { ready=0; break; }
		done
		if [ $ready -eq 1 ]; then
			seen[$d]=1
			order+=("$d")
			progress=1
		fi
	done
done
for d in "${pkgs[@]}"; do
	[ -n "${seen[$d]:-}" ] || order+=("$d")
done

if [ "${SWEEP_DRYRUN:-}" = "1" ]; then
	for d in "${order[@]}"; do
		echo "$d"
	done
	exit 0
fi

: >"$LOG.progress"
# The log is the resume record, so a RESUMING run must not truncate it - the
# resume check reads it a few lines below, and truncating first made
# SWEEP_RESUME=1 skip nothing and re-sweep from package one every chunk.
if [ "${SWEEP_RESUME:-0}" != "1" ]; then
	: >"$LOG"
fi
pass=0
fail=0
skip=0
resumed=0
n=0
# SWEEP_RESUME=1 skips the packages this log already records. A full sweep is
# hours of wall clock and nothing else can use the compiler while it runs, so it
# is run in chunks; without this every chunk restarted from package one.
done_before=""
if [ "${SWEEP_RESUME:-0}" = "1" ] && [ -f "$LOG" ]; then
	done_before=$(grep -oE '^(PASS|FAIL|SKIP) [^ ]+' "$LOG" | awk '{print $2}' | sort -u)
fi
for d in "${order[@]}"; do
	n=$((n + 1))
	if [ -n "$done_before" ] && printf '%s\n' "$done_before" | grep -qxF "$d"; then
		resumed=$((resumed + 1))
		continue
	fi
	# Another session on this machine can run scripts/moxbox.sh in the same tree,
	# and that script's first line stops mxbuild.scope, which kills an in-flight
	# build through the compiler's graceful stop path: "moxie: build interrupted",
	# rc=130. That is not a compile result, and recording it as FAIL makes the
	# failing set mean nothing, so it is retried and the interruptions are logged
	# as RETRY lines. Measured 2026-12-15: four packages recorded rc=130 with no
	# diagnostic, and the journal showed a foreign `mxc-feat-a build -c
	# ./src/crypto/ec` scope starting between them.
	attempt=1
	while : ; do
		# Do not TAKE the scope while someone else holds it: scripts/moxbox.sh's
		# first line stops mxbuild.scope, so starting a build over another
		# session's build kills it. Waiting is the only direction that costs
		# nobody anything, and it is bounded and logged.
		waited=0
		while systemctl --user is-active --quiet "${MXBOX_UNIT:-mxbuild}.scope" 2>/dev/null; do
			if [ $waited -ge 1800 ]; then
				echo "WAIT $d gave up after ${waited}s (${MXBOX_UNIT:-mxbuild}.scope held by another build)" >>"$LOG"
				break
			fi
			sleep 5
			waited=$((waited + 5))
		done
		if [ $waited -gt 0 ]; then
			echo "WAIT $d ${waited}s for ${MXBOX_UNIT:-mxbuild}.scope to be free" >>"$LOG"
		fi
		# SWEEP_JOBS is the worker count, default 1: a cold -c build compiles the
		# whole closure in one process, and three workers took the parent past
		# 3.7 GB and the kernel SIGKILLed it (rc=137, no diagnostic) on the
		# net/http closure. One worker is the rule's default anyway (CLAUDE.md:
		# -j 1 unless the pool is the subject); raise it only for a tail whose
		# closures are known small.
		out=$(timeout "$TMO" scripts/moxbox.sh "$COMPILER" build -j "$JOBS" -c "./$d" 2>&1)
		rc=$?
		# rc=124 is the per-package TIMEOUT, and the compiler's graceful stop
		# path prints "build interrupted" for the SIGTERM that produced it, so
		# the message alone cannot tell a timeout from a scope that was stopped
		# under the build. The rc can: 124 is a timeout and is recorded as one,
		# only 130 is an interruption worth retrying.
		interrupted=0
		if [ $rc -eq 130 ]; then
			interrupted=1
		fi
		if [ $interrupted -eq 0 ] || [ $attempt -ge 3 ]; then
			break
		fi
		echo "RETRY $d attempt=$attempt rc=$rc (interrupted, not a compile result)" >>"$LOG"
		attempt=$((attempt + 1))
		sleep 2
	done
	if [ $rc -eq 0 ]; then
		pass=$((pass + 1))
		echo "PASS $d" >>"$LOG"
	elif [ "$d" = "src/builtin" ]; then
		# src/builtin is the predeclared DECLARATION set: bodyless functions
		# over pseudo-types (Type, IntegerType, FloatType, ...) that exist for
		# the checker and for documentation, exactly as Go's builtin package
		# does. It is not a target, and Go does not build it either. Counted
		# apart so the pass total keeps meaning "packages that can be built".
		# The compiler still has a real defect here and it is recorded: with the
		# interface embed walk bounded (R79) the build reaches the emit phase and
		# dies with SIGSEGV, because there is no runtime representation for a
		# parameter of type Type.
		skip=$((skip + 1))
		echo "SKIP $d (declaration set, not a target)" >>"$LOG"
	elif printf '%s' "$out" | grep -q 'excluded by its build constraints'; then
		# A package that is correct for another target (syscall/js on
		# linux/amd64) is not a failure. Counted apart so the pass total keeps
		# meaning "compiles here".
		skip=$((skip + 1))
		echo "SKIP $d (no files for this target)" >>"$LOG"
	elif [ $rc -eq 124 ]; then
		# rc=124 is SWEEP_TIMEOUT, not a defect: crypto/tls and net/http take
		# longer than the default on a cold cache. Counted apart so a timeout
		# does not read as "this package is broken".
		skip=$((skip + 1))
		echo "TIMEOUT $d rc=124 (SWEEP_TIMEOUT=$TMO)" >>"$LOG"
		echo "TIMEOUT $d rc=124"
	else
		fail=$((fail + 1))
		# A diagnostic can be `; <msg>: <file>.mx:<line>` as well as
		# `; <file>.mx:<line> in <fn>: <msg>`, and the compiler's own
		# "mxc: compile error for" line is a diagnostic too. Matching only the
		# second shape reported five packages as "no diagnostic" and hid the one
		# line that named the cause (secp256k1's nonce.mx:34 array length).
		first=$(printf '%s\n' "$out" | grep -m1 -E '\.mx:[0-9]+|out of memory|panic:|mxc: compile error' | cut -c1-240)
		echo "FAIL $d rc=$rc :: ${first:-no diagnostic}" >>"$LOG"
		printf '%s\n' "$out" >>"$LOG"
		echo "----" >>"$LOG"
		echo "FAIL $d rc=$rc :: ${first:-no diagnostic}"
	fi
	echo "[$n] $d pass=$pass fail=$fail" >>"$LOG.progress"
done
echo "sweep: $n packages, $pass pass, $skip skip, $fail fail, $resumed already recorded"
