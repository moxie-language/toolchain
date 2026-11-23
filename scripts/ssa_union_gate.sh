#!/bin/bash
# The SSAInstruction union's proof obligation, as a gate rather than a review.
#
#   scripts/ssa_union_gate.sh
#
# The encoding is `{kind int32; ptr unsafe.Pointer}` (docs/plan-nano-moxie.md
# §3.1): the pointer is the instruction that already exists in the arena, and
# the TAG is the only thing that says which concrete type it points at. That is
# sound exactly when three rules hold, and each is a grep:
#
#   1. no write to `ptr` outside a constructor   (`func new...`)
#   2. no cast of `ptr` outside an accessor      (`func as...`)
#   3. no write to `kind` outside a constructor  (the tag is never recomputed
#      from the payload)
#
# Run it with the census and the 13 green fixtures as the step's gate.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2

fail=0
check() {
	local what="$1" pattern="$2" allowed="$3"
	local hits
	hits="$(grep -rnE "$pattern" _mxc_stage4/*.mx 2>/dev/null | grep -vE "$allowed" || true)"
	if [ -n "$hits" ]; then
		echo "FAIL $what"
		echo "$hits" | sed 's/^/  /'
		fail=1
	else
		echo "ok   $what"
	fi
}

# A write to .ptr or .kind may only appear in a constructor, which is a plain
# function whose name starts with `new` (methods take a receiver, so their $2 is
# the receiver and never matches). awk tracks the enclosing function per file.
check_ctx() {
	local what="$1" field="$2"
	local bad
	bad="$(awk -v f="$field" '
		/^func / { fn = $2 }
		$0 ~ ("\\." f "[[:space:]]*=[^=]") || $0 ~ ("\\." f "[[:space:]]*=[[:space:]]*$") {
			if (fn !~ /^new/) printf "  %s: %s   (in %s)\n", FILENAME, $0, (fn == "" ? "<top level>" : fn)
		}
	' _mxc_stage4/*.mx)"
	if [ -n "$bad" ]; then
		echo "FAIL $what"; echo "$bad"; fail=1
	else
		echo "ok   $what"
	fi
}

check_ctx "ptr is written only by constructors" ptr
check_ctx "kind is written only by constructors" kind
check      "ptr is cast only by accessors" '\((\*[A-Za-z_][A-Za-z0-9_]*|unsafe\.Pointer)\)\([a-zA-Z_.]*\.ptr\)' 'func as'

echo ""
echo "census:"
CENSUS_COMPILER="${CENSUS_COMPILER:-}" bash scripts/census.sh 2>&1 | grep -E '^(tree|compiler|closure)' || exit 2
exit "$fail"
