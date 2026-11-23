#!/bin/bash
# Node-position probe.
#
#   tests/positions/short_decl_pos.sh [compiler]     default ./moxie
#
# Every diagnostic that names an AST node must name the line and column where
# that node starts. The `:=` rejection is the only such diagnostic the parser
# produces for a wide range of expression kinds, so it is the instrument:
#
#   non-name <Kind> on left side of :=   at  <statement start>
#
# One case proves one path, not the rule - so this probes a selector, a
# dereference, a call, a chained index, a map index, an expression spanning two
# lines, and the block-first case. It also pins a syntax error, whose line is
# already correct and must stay so.
#
# Exit 0 when every case reports its expected position; 1 otherwise, printing
# observed vs expected. Red today: node positions are one line early and one
# column late (docs/plan-nano-moxie.md §9.10), and SSAValue's 304 sites wait on
# this being green.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT" || exit 2
export MOXIEROOT="$ROOT"
COMPILER="${1:-$ROOT/moxie}"
[ -x "$COMPILER" ] || { echo "no compiler at $COMPILER" >&2; exit 2; }

# probe <name> <expected line:col|-> <grep pattern> <body>
probe() {
	local name="$1" want="$2" pattern="$3" body="$4"
	local dir="$ROOT/tmp/pos/$name"
	mkdir -p "$dir" || return 2
	printf 'package main\n\nfunc pair() (x int32, y int32) {\n\treturn 7, 9\n}\n\ntype T struct {\n\tf int32\n}\n\nfunc main() {\n\tb := []int32{:4}\n\tm := map[string]int32{}\n\ts := T{}\n\tp := &b[0]\n\tz := int32(1)\n%s\n\tprintln(b[0], m["k"], s.f, *p, z)\n}\n' "$body" > "$dir/main.mx"
	scripts/moxbox.sh "$COMPILER" build -o "$dir/bin" "$dir" > "$dir/log" 2>&1
	local line got
	line="$(strings "$dir/log" | grep -a "$pattern" | head -1)"
	got="$(echo "$line" | sed 's/.*main\.mx:\([0-9]*:[0-9]*\).*/\1/')"
	[ -z "$line" ] && got="none"
	if [ "$want" = "-" ]; then
		# a case that must NOT be rejected: only the compiler's exit code matters
		if [ -x "$dir/bin" ]; then echo "ok   $name (not rejected)"; return 0; fi
		echo "FAIL $name expected no rejection, log: $(echo "$line" | cut -c1-60)"; return 1
	fi
	if [ "$got" = "$want" ]; then
		echo "ok   $name $got"
		return 0
	fi
	echo "FAIL $name got '$got' want '$want'"
	return 1
}

rc=0
# The probe body is line 17 of the file, and its LHS starts at column 2 (one
# tab) there. The expected pair is the STATEMENT's position, not the position of
# the `[`, `.` or `(` the old parser stored.
probe index      "17:2" "non-name"        '	b[2], z := pair()'                                   || rc=1
probe selector   "17:2" "non-name"        '	s.f, z := pair()'                                    || rc=1
probe deref      "17:2" "non-name"        '	*p, z := pair()'                                     || rc=1
probe call       "17:2" "non-name"        '	pair(), z := pair()'                                 || rc=1
probe chain      "17:2" "non-name"        '	b[0][0], z := pair()'                                || rc=1
probe mapindex   "17:2" "non-name"        '	m["k"], z := pair()'                                 || rc=1
probe twoline    "17:2" "non-name"        '	b[
		0], z := pair()'                                 || rc=1
probe firststmt  "18:2" "non-name"        '	x, y := pair()
	b[1], x := pair()'                                  || rc=1
# A syntax error's line is correct today and must stay correct: the `}` on line
# 13 is two lines below the dangling initializer on line 11.
mkdir -p "$ROOT/tmp/pos/syntax"
printf 'package main\n\nfunc main() {\n\tx := \n}\n' > "$ROOT/tmp/pos/syntax/main.mx"
scripts/moxbox.sh "$COMPILER" build -o "$ROOT/tmp/pos/syntax/bin" "$ROOT/tmp/pos/syntax" > "$ROOT/tmp/pos/syntax/log" 2>&1
sline="$(strings "$ROOT/tmp/pos/syntax/log" | grep -a 'syntax error' | head -1 | sed 's/.*main\.mx:\([0-9]*\):.*/\1/')"
if [ "$sline" = "5" ]; then echo "ok   syntax-error line 5"; else echo "FAIL syntax-error got line '${sline:-none}' want 5"; rc=1; fi
exit "$rc"
