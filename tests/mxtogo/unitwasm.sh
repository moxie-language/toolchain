#!/bin/bash
# Run a Moxie package's own tests through the transpiler inside a browser.
#
#   tests/mxtogo/unitwasm.sh crypto/siphash crypto/bip39 ...
#   tests/mxtogo/unitwasm.sh           every stdlib package that has _test.mx files
#
# Same test main as unit.sh, but emitted for wasm, built with TinyGo and run by
# the Playwright driver. A package passes when the driver's output contains the
# testing package's PASS line.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
GO126=${GO126:-$HOME/mxc-builds/go1.26}
TINYROOT=${TINYROOT:-$HOME/mxc-builds/tinygo-0.45}
TINYGO=${TINYGO:-$TINYROOT/bin/tinygo}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
EXEC=$TINYROOT/targets/wasm_exec.js
WORK=${WORK:-$HOME/mxc-builds/mxtogo-unitwasm}

if [ $# -eq 0 ]; then
    set -- $(cd "$SNAPSHOT/src" && find . -name '*_test.mx' -printf '%h\n' | sed 's|^\./||' | sort -u)
fi

pass=0; fail=0
for pkg in "$@"; do
    dir=$SNAPSHOT/src/$pkg
    [ -d "$dir" ] || { echo "SKIP $pkg (no directory)"; continue; }
    name=$(echo "$pkg" | tr '/' '_')
    out=$WORK/$name
    rm -rf "$out"; mkdir -p "$out"
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$ROOT/tests/mxtogo/moxiepath "$MTO" emit -test -target wasm -o "$out/mod" "$dir" >"$out/emit.log" 2>&1; then
        echo "FAIL $pkg (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$out/mod" && PATH="$GO126/bin:$TINYROOT/bin:$PATH" "$TINYGO" build -target wasm -opt=z -no-debug -o "$out/app.wasm" . >"$out/build.log" 2>&1); then
        echo "FAIL $pkg (tinygo)"; fail=$((fail + 1)); continue
    fi
    timeout 120 "$ROOT/tests/mxtogo/pw.sh" run "$out/app.wasm" "$EXEC" "" >"$out/got" 2>"$out/err"
    if grep -q '^PASS:' "$out/got"; then
        pass=$((pass + 1))
    else
        echo "FAIL $pkg (run)"; fail=$((fail + 1))
    fi
done
echo "unitwasm pass $pass fail $fail"
[ "$fail" -eq 0 ]
