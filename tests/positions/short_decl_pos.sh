#!/bin/bash
# Node-position probe: the diagnostic a `:=` rejection prints must name the line
# and column where the offending statement starts.
#
#   tests/positions/short_decl_pos.sh [compiler]     default ./moxie
#
# Exit 0 when every variant reports its expected position, 1 otherwise, printing
# observed vs expected. It is a GATE FOR THE FIX, and it is red today: node
# positions are one line early and one column late (see
# docs/plan-nano-moxie.md §9.10), which is why SSAValue's 304 sites must wait.
#
# The three variants differ only in where the previous statement ends, so a
# stale-position bug shows up as a different (wrong) pair in each:
#   A  previous statement on the line before      expect 9:2
#   B  previous statement on the same line        expect 8:2
#   C  no previous statement in the block         expect 4:2
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 2
export MOXIEROOT="$ROOT"
COMPILER="${1:-$ROOT/moxie}"
[ -x "$COMPILER" ] || { echo "no compiler at $COMPILER" >&2; exit 2; }

run_variant() {
	local name="$1" body="$2" want="$3" dir="$4"
	mkdir -p "$dir" || return 2
	printf 'package main\n\nfunc pair() (x int32, y int32) {\n\treturn 7, 9\n}\n\nfunc main() {\n%s\n\tprintln(1)\n}\n' "$body" > "$dir/main.mx"
	scripts/moxbox.sh "$COMPILER" build -o "$dir/bin" "$dir" > "$dir/log" 2>&1
	local got
	got="$(strings "$dir/log" | grep -a 'non-name' | head -1 | sed 's/.*main\.mx:\([0-9]*:[0-9]*\).*/\1/')"
	if [ "$got" = "$want" ]; then
		echo "ok   $name $got"
		return 0
	fi
	echo "FAIL $name got '${got:-none}' want '$want'"
	return 1
}

rc=0
run_variant "A previous-line" '	z := int32(1)
	b[2], z := pair()' 9:2 "$ROOT/tmp/pos/A" || rc=1
run_variant "B same-line" '	z := int32(1); b[2], z := pair()' 8:2 "$ROOT/tmp/pos/B" || rc=1
run_variant "C first-stmt" '	b := []int32{:4}
	b[2], q := pair()' 9:2 "$ROOT/tmp/pos/C" || rc=1
exit "$rc"
