#!/bin/bash
# Differential run: build the same fixture with the Moxie compiler and with the
# Go transpiler, then compare stdout.
#
#   tests/mxtogo/diff.sh tests/features/push/storeback ...
#
# MXC is the Moxie compiler (default: the repository's stage4 binary). The
# harness is deliberately not part of run.sh: a Moxie build is much slower than
# the Go build and this is a spot check, not the acceptance suite.
set -u

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MXC=${MXC:-$ROOT/moxie}
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-diff}
GOROOTPATH=${MOXIE_GOROOT_PATH:-$HOME/mxc-builds/moxie-goroot}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}

pass=0; fail=0
for src in "$@"; do
    [ -d "$src" ] || continue
    name=$(basename "$src")
    dir=$WORK/$name
    rm -rf "$dir"; mkdir -p "$dir"
    if ! MOXIEROOT=$SNAPSHOT "$MXC" build -o "$dir/mxprog" "$src" >"$dir/mx-build.log" 2>&1; then
        echo "FAIL $name (moxie build)"; fail=$((fail + 1)); continue
    fi
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$WORK/moxiepath "$MTO" emit -o "$dir/go" "$src" >"$dir/go-emit.log" 2>&1; then
        echo "FAIL $name (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$dir/go" && "$ROOT"/scripts/moxbox.sh "$GOROOTPATH"/bin/go build -o "$dir/goprog" . >"$dir/go-build.log" 2>&1); then
        echo "FAIL $name (go build)"; fail=$((fail + 1)); continue
    fi
    "$dir/mxprog" >"$dir/mx.out" 2>&1
    "$dir/goprog" >"$dir/go.out" 2>&1
    if diff -u "$dir/mx.out" "$dir/go.out" >"$dir/diff"; then
        pass=$((pass + 1))
    else
        echo "FAIL $name (output)"; fail=$((fail + 1))
    fi
done
echo "pass $pass fail $fail"
[ "$fail" -eq 0 ]
