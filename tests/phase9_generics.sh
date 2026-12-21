#!/bin/bash
# Phase 9: the generics rewriter (cmd/mxcgen).
#
# For each case: build the original, rewrite it, build the rewritten tree from
# the SAME directory path (the compiler embeds the .ll path in the binary), and
# compare both the program output and - where the case is marked exact - the
# binary hash. Negative cases must be refused.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
MOXIEROOT="$ROOT"; export MOXIEROOT
MOXIE="${MOXIE:-$ROOT/mxc-stage4}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
PASS=0; FAIL=0; ERRORS=""

if [ ! -x "$MOXIE" ]; then
    echo "FATAL: $MOXIE not found"; exit 1
fi

if ! "$MOXIE" build -a -o "$TMP/mxcgen" ./cmd/mxcgen >"$TMP/build-gen.log" 2>&1; then
    echo "FATAL: cannot build cmd/mxcgen"; tail -20 "$TMP/build-gen.log"; exit 1
fi
GEN="$TMP/mxcgen"

run_case() {
    local name="$1" exact="$2"
    local src="$TMP/$name/src"
    local gen="$TMP/$name/gen"
    mkdir -p "$TMP/$name"
    cp -r "$ROOT/tests/generics/cases/$name/." "$src"
    "$GEN" -no-cache -o "$gen" "$src" >"$TMP/$name/gen.out" 2>"$TMP/$name/gen.err"
    if ! "$MOXIE" build -a -o "$TMP/$name/base" "$src" >"$TMP/$name/base.log" 2>&1; then
        echo "FAIL $name (baseline build)"; tail -5 "$TMP/$name/base.log"; FAIL=$((FAIL+1)); return
    fi
    rm -rf "$src"
    cp -r "$gen" "$src"
    if ! "$MOXIE" build -a -o "$TMP/$name/regen" "$src" >"$TMP/$name/regen.log" 2>&1; then
        echo "FAIL $name (rewritten build)"; tail -10 "$TMP/$name/regen.log"; FAIL=$((FAIL+1)); return
    fi
    local a b
    a="$("$TMP/$name/base" 2>/dev/null || true)"
    b="$("$TMP/$name/regen" 2>/dev/null || true)"
    if [ "$a" != "$b" ]; then
        echo "FAIL $name (output differs)"; echo "  baseline: $a"; echo "  rewritten: $b"; FAIL=$((FAIL+1)); return
    fi
    if [ "$exact" = "exact" ]; then
        if ! cmp -s "$TMP/$name/base" "$TMP/$name/regen"; then
            echo "FAIL $name (binary differs)"; FAIL=$((FAIL+1)); return
        fi
    fi
    echo "PASS $name"; PASS=$((PASS+1))
}

run_case basic exact
run_case nested exact
run_case compound exact
run_case mapfunc behavior
run_case orphanimport behavior
run_case noop exact
run_case selector exact
run_case recursive exact
run_case slicechan exact
run_case generictype behavior
run_case genericlist behavior
run_case genericpair behavior

if "$GEN" -o "$TMP/bad" "$ROOT/tests/generics/bad-inferred" >"$TMP/bad.out" 2>"$TMP/bad.err"; then
    echo "FAIL bad-inferred (accepted a call without type arguments)"; FAIL=$((FAIL+1))
else
    echo "PASS bad-inferred"; PASS=$((PASS+1))
fi

echo "generics: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
