#!/bin/bash
# Transpile fixtures, build them for wasm with TinyGo, run them under Node and
# compare combined output with the fixture's expect file.
#
#   tests/mxtogo/wasm.sh tests/mxtogo/cases/int_default ...
set -u

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
GO126=${GO126:-$HOME/mxc-builds/go1.26}
TINYROOT=${TINYROOT:-$HOME/mxc-builds/tinygo-0.45}
TINYGO=${TINYGO:-$TINYROOT/bin/tinygo}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-wasm}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
EXEC=$TINYROOT/targets/wasm_exec.js

if [ ! -x "$TINYGO" ]; then echo "mxtogo wasm: tinygo not found at $TINYGO" >&2; exit 2; fi

overlay=$WORK/moxiepath
mkdir -p "$overlay/moxielang.dev"
ln -sfn "$ROOT/tests" "$overlay/moxielang.dev/tests"

pass=0; fail=0
max_size=0; max_name=""
for src in "$@"; do
    [ -d "$src" ] || continue
    name=$(echo "${src#$ROOT/}" | tr '/' '_')
    if [ ! -f "$src/expect" ]; then
        continue
    fi
    if grep -rq '//:linkdata' "$src" 2>/dev/null; then
        echo "SKIP $name (linkdata)"; continue
    fi
    if grep -rq '//:native-only' "$src" 2>/dev/null; then
        echo "SKIP $name (native only)"; continue
    fi
    dir=$WORK/$name
    rm -rf "$dir"; mkdir -p "$dir"
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$overlay "$MTO" emit -target wasm -o "$dir/out" "$src" >"$dir/emit.log" 2>&1; then
        echo "FAIL $name (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$dir/out" && PATH="$GO126/bin:$TINYROOT/bin:$PATH" "$TINYGO" build -target wasm -opt=z -no-debug -o "$dir/app.wasm" . >"$dir/build.log" 2>&1); then
        echo "FAIL $name (tinygo)"; fail=$((fail + 1)); continue
    fi
    stdin_arg=""
    if [ -f "$src/stdin" ]; then stdin_arg="$src/stdin"; fi
    timeout 60 "$ROOT/tests/mxtogo/pw.sh" run "$dir/app.wasm" "$EXEC" "$stdin_arg" >"$dir/got" 2>"$dir/err"
    rc=$?
    if [ -f "$src/expect" ]; then
        if ! diff -u "$src/expect" "$dir/got" >"$dir/diff"; then
            echo "FAIL $name (output)"; fail=$((fail + 1)); continue
        fi
    fi
    if [ -f "$src/expect-panic" ] && [ "$rc" -eq 0 ]; then
        echo "FAIL $name (expected panic)"; fail=$((fail + 1)); continue
    fi
    pass=$((pass + 1))
    sz=$(stat -c%s "$dir/app.wasm" 2>/dev/null || echo 0)
    if [ "$sz" -gt "$max_size" ]; then max_size=$sz; max_name=$name; fi
done
echo "wasm pass $pass fail $fail  largest app.wasm ${max_size} bytes ($max_name)"
[ "$fail" -eq 0 ]
