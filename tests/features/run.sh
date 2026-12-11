#!/bin/bash
# Feature fixtures: the features the bootstrap no longer runs.
#
#   tests/features/run.sh                        every case, in tier order
#   tests/features/run.sh --feature put          one feature
#   tests/features/run.sh --case put/ok          one case
#   tests/features/run.sh --feature put --record rewrite expect from compiler A
#   tests/features/run.sh --allow-stale          measure a B older than the source
#
# Every case is compiled by BOTH compilers, run twice, and held to four
# comparisons: run 1 against the `expect` file, run 2 against run 1 (map order,
# uninitialised memory), compiler A against compiler B, and, where the case says
# so, a named rejection or a named panic.
#
# The compilers come from FEAT_A and FEAT_B (default ./mxc-feat-a and
# ./mxc-feat-b, built by scripts/feature_pair.sh). A is the legacy-built
# compiler, B is stage4's own; a case that passes under one says nothing about
# the other.
#
# Fixtures are copied OUT of the checkout before building: an in-tree package is
# not user code, so the language restrictions do not fire there.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
cd "$ROOT" || exit 1

# One box, one tree. The compiler refuses to run outside it, so re-exec there
# rather than let every case fail with the same message.
if ! grep -q mxbuild /proc/self/cgroup 2>/dev/null; then
	exec "$ROOT/scripts/moxbox.sh" "$0" "$@"
fi

FEAT_A="${FEAT_A:-$ROOT/mxc-feat-a}"
FEAT_B="${FEAT_B:-$ROOT/mxc-feat-b}"
WORKROOT="${FEAT_WORKROOT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-features}"
export MOXIEROOT="$ROOT"

FEATURE=""
CASE=""
RECORD=0
COLD=0
LIST=0
PAIR=""
ALLOW_STALE=0
while [ $# -gt 0 ]; do
	case "$1" in
	--feature) FEATURE="${2:-}"; shift 2 ;;
	--case) CASE="${2:-}"; shift 2 ;;
	--record) RECORD=1; shift ;;
	--cold) COLD=1; shift ;;
	--list) LIST=1; shift ;;
	--unit) CASE="${2:-}"; shift 2 ;;
	--pair) PAIR="${2:-}"; shift 2 ;;
	--allow-stale) ALLOW_STALE=1; shift ;;
	-h | --help) sed -n '2,26p' "$0"; exit 0 ;;
	*) echo "unknown argument: $1" >&2; exit 2 ;;
	esac
done
if [ -n "$PAIR" ]; then
	FEAT_A="${PAIR%%:*}"
	FEAT_B="${PAIR##*:}"
fi

if [ "$RECORD" = 1 ] && [ -z "$FEATURE" ] && [ -z "$CASE" ]; then
	echo "--record needs --feature or --case: recording the whole set at once" >&2
	echo "would bless every diff in one commit" >&2
	exit 2
fi
for c in "$FEAT_A" "$FEAT_B"; do
	if [ ! -x "$c" ]; then
		echo "missing compiler: $c" >&2
		echo "build the pair with scripts/feature_pair.sh" >&2
		exit 2
	fi
done
. "$ROOT/scripts/pair_guard.sh"
pair_guard "$FEAT_B" "$ALLOW_STALE" || exit 2

first_error() {
	grep -v '^\[mem\]' "$1" 2>/dev/null | grep -v '^# ' | grep -v '^codec: raw block' | grep -v '^  from:' | head -1
}

# run_build COMPILER SRC OUT LOG -> 0 on success
run_build() {
	local c="$1" src="$2" out="$3" log="$4"
	# A warm build reuses the COMPILER's object cache, and that cache is keyed by
	# source, not by the compiler that produced the objects: after a pair rebuild
	# the suite silently reported the previous compiler's behaviour (iface/stringer
	# printed "?" warm and the correct "(2,3)" cold). So a build is cold whenever
	# the compiler binary differs from the one the cache was built with.
	local cold=""
	[ "$COLD" = 1 ] && cold="-a"
	# A build that FAILS leaves the previous run's output in place, and comparing
	# against it reported a difference that no compiler produced: iface/stringer
	# "printed ?" for three rounds because a failed build's stale run-A.1 was
	# diffed against a fresh expect (2026-12-09). Remove them before building.
	rm -f "$dir"/run-*.1 "$dir"/run-*.2
	MOXIEROOT="$ROOT" "$c" build $cold -o "$out" "$src" >"$log" 2>&1
}

# run_twice BIN OUTPREFIX -> 0 when both runs agree on output and status; sets
# RUN_RC to that status. Agreement alone is not success: a program that dies the
# same way twice is deterministic and wrong, and an earlier version of this
# runner recorded such a death as the expected output.
run_twice() {
	local bin="$1" pfx="$2"
	"$bin" >"$pfx.1" 2>&1
	local rc1=$?
	"$bin" >"$pfx.2" 2>&1
	local rc2=$?
	RUN_RC=$rc1
	if [ "$rc1" != "$rc2" ]; then
		echo "exit codes differ between runs: $rc1 then $rc2"
		return 1
	fi
	if ! cmp -s "$pfx.1" "$pfx.2"; then
		echo "output differs between two runs of the same binary"
		diff -u "$pfx.1" "$pfx.2" | head -20
		return 1
	fi
	return 0
}

PASS=0
FAIL=0
FAILED=()

# verdict CASE TEXT -> record the one-line outcome the plan's runbook reads
verdict() {
	printf '%s\n' "$2" > "tmp/features/$1/verdict"
}

# keep CASE SRC -> copy the build logs and run outputs next to the verdict, so a
# failed case can be read without re-running it
keep() {
	local name="$1" src="$2"
	mkdir -p "tmp/features/$name"
	cp -f "$src"/*.log "tmp/features/$name/" 2>/dev/null
	cp -f "$src"/run-* "tmp/features/$name/" 2>/dev/null
	cp -f "$src"/expect "tmp/features/$name/" 2>/dev/null
}

run_case() {
	local dir="$1" name="$2"
	local src="$WORKROOT/$name"
	rm -rf "$src"
	mkdir -p "$(dirname "$src")"
	mkdir -p "tmp/features/$name"
	cp -r "$dir" "$src" || { echo "FAIL $name (copy)"; FAIL=$((FAIL+1)); FAILED+=("$name"); verdict "$name" "FAIL copy"; return; }
	rm -rf "$src/tmp"

	local main="$src/main.mx"
	local panic_text=""
	panic_text="$(sed -n 's|^//:expect-panic ||p' "$main" 2>/dev/null | head -1)"
	local reject_text=""
	[ -f "$src/reject" ] && reject_text="$(head -1 "$src/reject")"

	# A rejection: both compilers must refuse, with the named text.
	if [ -n "$reject_text" ]; then
		local who bad=0
		for who in A B; do
			local c="$FEAT_A" log="$src/reject-$who.log"
			[ "$who" = B ] && c="$FEAT_B"
			if run_build "$c" "$src" "$src/reject-$who.bin" "$log"; then
				echo "FAIL $name (compiler $who accepted what must be rejected)"
				bad=1
				continue
			fi
			if ! grep -qF "$reject_text" "$log"; then
				echo "FAIL $name (compiler $who rejected without the named text: $(first_error "$log"))"
				bad=1
			fi
		done
		keep "$name" "$src"
		[ "$bad" = 1 ] && { FAIL=$((FAIL+1)); FAILED+=("$name"); verdict "$name" "FAIL reject"; return; }
		echo "PASS $name (rejected by both)"
		PASS=$((PASS+1))
		verdict "$name" "PASS rejected by both"
		return
	fi

	local who bad=0
	for who in A B; do
		local c="$FEAT_A" bin="$src/bin-$who" log="$src/build-$who.log"
		[ "$who" = B ] && c="$FEAT_B"
		if ! run_build "$c" "$src" "$bin" "$log"; then
			echo "FAIL $name (build $who: $(first_error "$log"))"
			bad=1
			continue
		fi
		if ! run_twice "$bin" "$src/run-$who"; then
			echo "FAIL $name (run $who)"
			bad=1
			continue
		fi
		if [ -n "$panic_text" ]; then
			# A panic is a named death: no expect file, and the text must be
			# there. A zero status means the program survived what must kill it.
			if [ "$RUN_RC" = 0 ]; then
				echo "FAIL $name (run $who: exited 0, expected a panic naming: $panic_text)"
				bad=1
				continue
			fi
			if grep -qF "$panic_text" "$src/run-$who.1"; then
				:
			else
				echo "FAIL $name (run $who: panic text missing: $(head -1 "$src/run-$who.1"))"
				bad=1
			fi
			continue
		fi
		# Everything that is not a declared panic must exit 0. Recording a
		# nonzero exit as `expect` is how a death became a contract.
		if [ "$RUN_RC" != 0 ]; then
			echo "FAIL $name (run $who: exit $RUN_RC: $(head -1 "$src/run-$who.1"))"
			bad=1
			continue
		fi
		if [ "$RECORD" = 1 ] && [ "$who" = A ]; then
			cp "$src/run-$who.1" "$dir/expect"
			# The copy the build ran in was made before this write, so B (and
			# any later case) must see the new file too.
			cp "$src/run-$who.1" "$src/expect"
			echo "recorded $name/expect"
			continue
		fi
		if ! cmp -s "$src/run-$who.1" "$src/expect"; then
			echo "FAIL $name (output $who differs from expect)"
			diff -u "$src/expect" "$src/run-$who.1" | head -20
			bad=1
		fi
	done
	keep "$name" "$src"
	[ "$bad" = 1 ] && { FAIL=$((FAIL+1)); FAILED+=("$name"); verdict "$name" "FAIL build or run"; return; }

	# A and B must agree with each other, not merely with the expect file: an
	# expect file that was recorded from A would hide a B divergence.
	if [ -z "$panic_text" ] && ! cmp -s "$src/run-A.1" "$src/run-B.1"; then
		echo "FAIL $name (compilers disagree)"
		diff -u "$src/run-A.1" "$src/run-B.1" | head -20
		FAIL=$((FAIL+1)); FAILED+=("$name"); verdict "$name" "FAIL compilers disagree"
		return
	fi
	echo "PASS $name"
	PASS=$((PASS+1))
	verdict "$name" "PASS"
	if [ -n "$panic_text" ]; then
		verdict "$name" "PASS panic: $panic_text"
	fi
}

mkdir -p "$WORKROOT"
NAMES=()
DIRS=()
for main in "$SCRIPT_DIR"/*/*/main.mx; do
	[ -f "$main" ] || continue
	dir="$(dirname "$main")"
	feat="$(basename "$(dirname "$dir")")"
	cas="$(basename "$dir")"
	name="$feat/$cas"
	[ -n "$FEATURE" ] && [ "$FEATURE" != "$feat" ] && continue
	[ -n "$CASE" ] && [ "$CASE" != "$name" ] && continue
	NAMES+=("$name")
	DIRS+=("$dir")
done
if [ "$LIST" = 1 ]; then
	if [ "${#NAMES[@]}" -gt 0 ]; then
		printf '%s\n' "${NAMES[@]}"
	fi
	exit 0
fi
if [ "${#NAMES[@]}" -eq 0 ]; then
	# A typo used to print nothing and read as a pass in a grep pipeline: name
	# the thing that does not exist, and exit non-zero.
	if [ -n "$CASE" ]; then
		echo "no such case: $CASE" >&2
	else
		echo "no such feature: $FEATURE" >&2
	fi
	echo "list the cases with --list" >&2
	exit 1
fi
for k in "${!NAMES[@]}"; do
	run_case "${DIRS[$k]}" "${NAMES[$k]}"
done

echo ""
echo "=== features: $PASS passed, $FAIL failed ==="
if [ "$FAIL" -gt 0 ]; then
	printf '  %s\n' "${FAILED[@]}"
	exit 1
fi
exit 0
