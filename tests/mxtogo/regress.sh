#!/bin/bash
# Compile-only sweep over the regression corpus.
#
#   tests/mxtogo/regress.sh [dir-or-mx ...]
#
# A single .mx is staged as its own package. Directories are copied whole.
# A case passes when it emits and the Go build succeeds. Cases that ask for
# linkdata, embed or a non-linux target are reported as skipped, not passed.
set -u

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-regress}
GOROOTPATH=${MOXIE_GOROOT_PATH:-$HOME/mxc-builds/moxie-goroot}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
LIMIT=${LIMIT:-0}

if [ $# -gt 0 ]; then
    CASES=("$@")
else
    CASES=("$ROOT"/tests/regressions/should_compile/*)
fi

overlay=$WORK/moxiepath
mkdir -p "$overlay/moxielang.dev"
ln -sfn "$ROOT/tests" "$overlay/moxielang.dev/tests"

pass=0; fail=0; skip=0; n=0
for src in "${CASES[@]}"; do
    [ -e "$src" ] || continue
    n=$((n + 1))
    if [ "$LIMIT" -gt 0 ] && [ "$n" -gt "$LIMIT" ]; then break; fi
    base=$(basename "$src"); base=${base%.mx}
    dir=$WORK/$base
    rm -rf "$dir"; mkdir -p "$dir"
    if [ -d "$src" ]; then
        cp -a "$src"/. "$dir"/
    else
        cp "$src" "$dir/main.mx"
    fi
    if grep -qE '//:(linkdata|embed|build .*(wasm|darwin|windows))' "$dir"/*.mx 2>/dev/null; then
        echo "SKIP $base (linkdata/embed/target)"; skip=$((skip + 1)); continue
    fi
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$overlay "$MTO" emit -o "$dir/out" "$dir" >"$dir/emit.log" 2>&1; then
        echo "FAIL $base (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$dir/out" && "$ROOT"/scripts/moxbox.sh "$GOROOTPATH"/bin/go build ./... >"$dir/build.log" 2>&1); then
        echo "FAIL $base (build)"; fail=$((fail + 1)); continue
    fi
    pass=$((pass + 1))
done
echo "pass $pass fail $fail skip $skip"
[ "$fail" -eq 0 ]
