#!/bin/bash
# Transpile the given fixture directories to Go, build them, run them and
# compare stdout with the fixture's expect file.
#
#   tests/mxtogo/run.sh tests/features/push/storeback ...
#
# MTO and WORK override the transpiler binary and the scratch root.
set -u

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-run}
# The Moxie stdlib moves. Transpile against a snapshot so a change in src/
# cannot move the input mid-run; MOXIE_SNAPSHOT overrides it.
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
if [ ! -d "$SNAPSHOT/src" ]; then
    echo "mxtogo: stdlib snapshot missing at $SNAPSHOT" >&2
    echo "mxtogo: create it with rsync -a --exclude tmp src pkg into that directory" >&2
    exit 2
fi

# Fixture libraries are imported by their layout path
# (moxielang.dev/tests/...); expose the repository's tests tree at that path
# so resolution does not depend on a global MOXIEPATH.
OVERLAY=$WORK/moxiepath
mkdir -p "$OVERLAY/moxielang.dev"
ln -sfn "$ROOT/tests" "$OVERLAY/moxielang.dev/tests"

pass=0
fail=0
failed=()

for d in "$@"; do
    d=${d%/}
    name=${d#"$ROOT"/}
    name=${name#tests/features/}
    out=$WORK/$name
    rm -rf "$out"
    mkdir -p "$out"

    if grep -q '//:linkdata' "$d"/*.mx 2>/dev/null; then
        echo "  SKIP $name (linkdata)"
        continue
    fi
    panic_text=""
    if [ ! -f "$d/expect" ]; then
        panic_text=$(grep -h -m1 '//:expect-panic ' "$d"/*.mx 2>/dev/null | sed 's|.*//:expect-panic ||')
        if [ -z "$panic_text" ]; then
            echo "  SKIP $name (no expect)"
            continue
        fi
    fi

    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$OVERLAY "$MTO" emit -o "$out" "$d" >"$out/emit.log" 2>&1; then
        fail=$((fail + 1))
        failed+=("$name (emit)")
        continue
    fi
    if ! (cd "$out" && "$ROOT/scripts/moxbox.sh" go build -o prog . >build.log 2>&1); then
        fail=$((fail + 1))
        failed+=("$name (build)")
        continue
    fi
    d_abs=$(cd "$d" && pwd)
    run_to=${MXC_RUN_TIMEOUT:-20}
    if [ -f "$d_abs/stdin" ]; then
        (cd "$out" && timeout -k 5 "$run_to" ./prog <"$d_abs/stdin" >got 2>&1)
    else
        (cd "$out" && timeout -k 5 "$run_to" ./prog >got 2>&1)
    fi
    rc=$?
    # A spawn target's children are the same binary; a timed-out run leaves them
    # behind, so they are reaped before the next case.
    pkill -9 -f "$out/prog" >/dev/null 2>&1 || true
    if [ -n "$panic_text" ]; then
        if [ "$rc" -ne 0 ] && grep -qF "$panic_text" "$out/got"; then
            pass=$((pass + 1))
        else
            fail=$((fail + 1))
            failed+=("$name (panic)")
        fi
    elif [ ! -f "$d/expect" ]; then
        echo "  SKIP $name (no expect)"
    elif diff -u "$d/expect" "$out/got" >"$out/diff" 2>&1; then
        pass=$((pass + 1))
    else
        fail=$((fail + 1))
        failed+=("$name (output)")
    fi
done

echo "pass $pass fail $fail"
for f in "${failed[@]:-}"; do
    [ -n "$f" ] && echo "  FAIL $f"
done

[ "$fail" -eq 0 ]
