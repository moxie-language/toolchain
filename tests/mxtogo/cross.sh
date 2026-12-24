#!/bin/bash
# Cross-compile the emitted native backend for another OS/arch. TinyGo 0.44
# and 0.45 ship no linux-arm64 target file, so the emitted Go is built with the
# Go toolchain; the runtime and the stdio domain transport are target neutral.
#
#   tests/mxtogo/cross.sh <dir> [os/arch...]
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-cross}
src=${1:?usage: cross.sh <dir> [os/arch...]}
shift
targets=("$@")
[ ${#targets[@]} -eq 0 ] && targets=(linux/arm64 darwin/arm64)

overlay=$WORK/moxiepath
mkdir -p "$overlay/moxielang.dev"
ln -sfn "$ROOT/tests" "$overlay/moxielang.dev/tests"

name=$(basename "$src")
rc=0
for t in "${targets[@]}"; do
    os=${t%/*}; arch=${t#*/}
    dir=$WORK/$name-$os-$arch
    rm -rf "$dir"; mkdir -p "$dir"
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$overlay "$MTO" emit -goos "$os" -goarch "$arch" -target native -o "$dir/out" "$src" >"$dir/emit.log" 2>&1; then
        echo "FAIL $name ($t, emit)"; head -2 "$dir/emit.log"; rc=1; continue
    fi
    if ! (cd "$dir/out" && GOOS=$os GOARCH=$arch "$ROOT/scripts/moxbox.sh" go build -o "$dir/prog" . >"$dir/build.log" 2>&1); then
        echo "FAIL $name ($t, build)"; head -3 "$dir/build.log"; rc=1; continue
    fi
    echo "ok $t $(stat -c%s "$dir/prog")"
done
exit $rc
