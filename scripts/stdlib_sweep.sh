#!/bin/bash
# Compile every package under src/ with one compiler, one at a time.
#
#   scripts/stdlib_sweep.sh                 sweep with ./mxc-feat-a
#   SWEEP_COMPILER=./mxc-feat-b scripts/stdlib_sweep.sh
#
# The point is the failing set, not the pass count: a package that does not
# compile is a package whose array sites, untyped constants or slice copies have
# not been converted yet. Per-package rc and the first diagnostic are written to
# tmp/stdlib-sweep.log; the summary is printed.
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
: > "$LOG"
: > "$LOG.progress"

pass=0
fail=0
n=0
for d in $(find src -type d -not -path '*testdata*' | sort); do
	ls "$d"/*.mx >/dev/null 2>&1 || continue
	n=$((n + 1))
	out=$(timeout "$TMO" scripts/moxbox.sh "$COMPILER" build -c "./$d" 2>&1)
	rc=$?
	if [ $rc -eq 0 ]; then
		pass=$((pass + 1))
		echo "PASS $d" >>"$LOG"
	else
		fail=$((fail + 1))
		first=$(printf '%s\n' "$out" | grep -m1 -E 'error|undefined|cannot use|invalid operation|not a type|out of memory|panic' | cut -c1-240)
		echo "FAIL $d rc=$rc :: ${first:-no diagnostic}" >>"$LOG"
		printf '%s\n' "$out" >>"$LOG"
		echo "----" >>"$LOG"
		echo "FAIL $d rc=$rc :: ${first:-no diagnostic}"
	fi
	echo "[$n] $d pass=$pass fail=$fail" >>"$LOG.progress"
done
echo "sweep: $n packages, $pass pass, $fail fail"
