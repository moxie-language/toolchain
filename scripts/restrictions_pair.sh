#!/bin/bash
# F0.2: the restriction corpus under BOTH compilers.
#
#   scripts/restrictions_pair.sh            warm cache
#   scripts/restrictions_pair.sh --cold     -a on every build
#   scripts/restrictions_pair.sh --unit NAME
#   scripts/restrictions_pair.sh --allow-stale   measure a B older than the source
#
# tests/restrictions/run.sh runs the corpus under ONE compiler, which is how
# stage4 lost the shutdown rule without a red unit (R20) and how it accepted a
# func map key that legacy refused (R26). Every fixture here must be rejected by
# BOTH compilers, with the text in its `// expected:` header, and the verdict is
# the pair: a fixture rejected by one side only is a failure even though each
# side's own run would call one of them a pass.
#
# Fixtures are copied OUT of the checkout before building. An in-tree package is
# not user code, so the restrictions do not fire there.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT" || exit 1

# The compiler refuses to run outside the box, so re-exec there once rather
# than let every fixture fail with the same message.
if ! grep -q mxbuild /proc/self/cgroup 2>/dev/null; then
	exec "$ROOT/scripts/moxbox.sh" "$0" "$@"
fi

FEAT_A="${FEAT_A:-$ROOT/mxc-feat-a}"
FEAT_B="${FEAT_B:-$ROOT/mxc-feat-b}"
WORK="${PAIR_WORKROOT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-restrictions-pair}"
export MOXIEROOT="$ROOT"

COLD=0
UNIT=""
ALLOW_STALE=0
while [ $# -gt 0 ]; do
	case "$1" in
	--cold) COLD=1; shift ;;
	--unit) UNIT="${2:-}"; shift 2 ;;
	--allow-stale) ALLOW_STALE=1; shift ;;
	-h | --help) sed -n '2,23p' "$0"; exit 0 ;;
	*) echo "unknown argument: $1" >&2; exit 2 ;;
	esac
done

for c in "$FEAT_A" "$FEAT_B"; do
	if [ ! -x "$c" ]; then
		echo "missing compiler: $c" >&2
		echo "build the pair with scripts/feature_pair.sh" >&2
		exit 2
	fi
done
. "$ROOT/scripts/pair_guard.sh"
pair_guard "$FEAT_B" "$ALLOW_STALE" || exit 2

rm -rf "$WORK"
mkdir -p "$WORK"

# first_error drops the memory accounting and the source listing, so a failure
# names one diagnostic instead of a page of numbers.
first_error() {
	grep -v '^\[mem\]' "$1" 2>/dev/null | grep -v '^# ' | grep -v '^codec: raw block' |
		grep -v '^  from:' | grep -v '^  ' | head -1
}

PASS=0
FAIL=0
FAILED=()

# run_fixture DIR|FILE NAME -> 0 when both compilers reject with the named text
run_fixture() {
	local fixture="$1" name="$2"
	local hdr="$fixture"
	[ -d "$fixture" ] && hdr="$fixture/main.mx"

	local expected
	expected="$(grep '^// expected:' "$hdr" 2>/dev/null | head -1 | sed 's|^// expected: *||')"
	if [ -z "$expected" ]; then
		echo "FAIL $name (no '// expected:' header)"
		FAIL=$((FAIL + 1))
		FAILED+=("$name")
		return
	fi

	local dir="$WORK/$name"
	rm -rf "$dir"
	mkdir -p "$dir/pkg"
	if [ -d "$fixture" ]; then
		cp "$fixture"/*.mx "$dir/pkg/" 2>/dev/null
	else
		cp "$fixture" "$dir/pkg/main.mx"
	fi

	local who bad=0
	for who in A B; do
		local c="$FEAT_A"
		[ "$who" = B ] && c="$FEAT_B"
		local log="$dir/$who.log" cold=""
		[ "$COLD" = 1 ] && cold="-a"
		local rc=0
		MOXIEROOT="$ROOT" "$c" build $cold -o /dev/null "$dir/pkg" >"$log" 2>&1 || rc=$?
		if [ "$rc" -eq 0 ]; then
			echo "FAIL $name (compiler $who accepted it; expected '$expected')"
			bad=1
			continue
		fi
		if grep -qE 'panic:|caught signal|nil pointer dereference' "$log" 2>/dev/null; then
			echo "FAIL $name (compiler $who crashed instead of reporting)"
			bad=1
			continue
		fi
		if ! grep -qiF "$expected" "$log" 2>/dev/null; then
			echo "FAIL $name (compiler $who: expected '$expected'; got: $(first_error "$log"))"
			bad=1
		fi
	done
	if [ "$bad" = 1 ]; then
		FAIL=$((FAIL + 1))
		FAILED+=("$name")
		return
	fi
	echo "PASS $name"
	PASS=$((PASS + 1))
}

NAMES=()
PATHS=()
for f in "$ROOT"/tests/restrictions/*.mx; do
	[ -f "$f" ] || continue
	n="$(basename "$f" .mx)"
	[ -n "$UNIT" ] && [ "$UNIT" != "$n" ] && continue
	NAMES+=("$n")
	PATHS+=("$f")
done
for d in "$ROOT"/tests/restrictions/*/; do
	[ -f "$d/main.mx" ] || continue
	n="$(basename "$d")"
	[ -n "$UNIT" ] && [ "$UNIT" != "$n" ] && continue
	NAMES+=("$n")
	PATHS+=("${d%/}")
done

if [ "${#NAMES[@]}" -eq 0 ]; then
	echo "no restriction fixtures matched${UNIT:+ unit=$UNIT}" >&2
	exit 1
fi

for k in "${!NAMES[@]}"; do
	run_fixture "${PATHS[$k]}" "${NAMES[$k]}"
done

echo ""
echo "=== restrictions pair: $PASS passed, $FAIL failed ==="
if [ "$FAIL" -gt 0 ]; then
	printf '  %s\n' "${FAILED[@]}"
	exit 1
fi
exit 0
