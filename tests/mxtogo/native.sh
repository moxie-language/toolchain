#!/bin/bash
# Transpile fixtures to a native TinyGo binary and run them.
#
#   tests/mxtogo/native.sh tests/mxtogo/cases/process_spawn ...
#
# TinyGo's default target is the host (linux/amd64 here). A spawn fixture
# re-executes the same binary with --moxie-entry.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
GO126=${GO126:-$HOME/mxc-builds/go1.26}
TINYROOT=${TINYROOT:-$HOME/mxc-builds/tinygo-0.45}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
RUN_TO=${MXC_RUN_TIMEOUT:-20}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-native}
TINYGO="$TINYROOT/bin/tinygo"
# Moxie's spawn is a thread per domain. TinyGo's default scheduler is
# cooperative; -scheduler=threads backs each goroutine with an OS thread, so a
# spawned domain really runs in parallel with its parent.
SCHED=${MXC_TINYGO_SCHEDULER:--scheduler=threads}

overlay=$WORK/moxiepath
mkdir -p "$overlay/moxielang.dev"
ln -sfn "$ROOT/tests" "$overlay/moxielang.dev/tests"

pass=0; fail=0
for src in "$@"; do
    [ -d "$src" ] || continue
    [ -f "$src/expect" ] || continue
    name=$(echo "${src#$ROOT/}" | tr '/' '_')
    dir=$WORK/$name
    rm -rf "$dir"; mkdir -p "$dir"
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$overlay "$MTO" emit -target native -o "$dir/out" "$src" >"$dir/emit.log" 2>&1; then
        echo "FAIL $name (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$dir/out" && PATH="$GO126/bin:$TINYROOT/bin:$PATH" "$TINYGO" build $SCHED -o "$dir/prog" . >"$dir/build.log" 2>&1); then
        echo "FAIL $name (tinygo)"; fail=$((fail + 1)); continue
    fi
    if [ -f "$src/stdin" ]; then
        timeout -k 5 "$RUN_TO" "$dir/prog" <"$src/stdin" >"$dir/got" 2>&1
    else
        timeout -k 5 "$RUN_TO" "$dir/prog" >"$dir/got" 2>&1
    fi
    rc=$?
    # A spawn target's children are the same binary; a timed-out run leaves them
    # behind, so the whole path is reaped before the next case.
    pkill -9 -f "$dir/prog" >/dev/null 2>&1 || true
    if ! diff -u "$src/expect" "$dir/got" >"$dir/diff"; then
        echo "FAIL $name (output)"; fail=$((fail + 1)); continue
    fi
    if [ -f "$src/expect-panic" ] && [ "$rc" -eq 0 ]; then
        echo "FAIL $name (expected panic)"; fail=$((fail + 1)); continue
    fi
    pass=$((pass + 1))
done
echo "native pass $pass fail $fail"
[ "$fail" -eq 0 ]
