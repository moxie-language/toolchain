#!/bin/bash
# Run the fixture corpus on the host backend, the native TinyGo backend and the
# wasm/Playwright backend, one backend at a time (Rule 1), and report.
#
#   tests/mxtogo/matrix.sh [fixture dirs...]
#
# With no arguments every directory under tests/features and tests/mxtogo/cases
# that has an expect file is included.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=${WORK:-$HOME/mxc-builds/mxtogo-matrix}
mkdir -p "$WORK"

if [ "$#" -gt 0 ]; then
    dirs=("$@")
else
    dirs=()
    while IFS= read -r d; do dirs+=("$d"); done < <(find "$ROOT/tests/features" "$ROOT/tests/mxtogo/cases" -name expect -print0 | xargs -0 -n1 dirname | sort)
fi

rc=0
for backend in host native wasm; do
    log=$WORK/$backend.log
    case $backend in
    host)   "$ROOT/tests/mxtogo/run.sh" "${dirs[@]}" >"$log" 2>&1 ;;
    native) "$ROOT/tests/mxtogo/native.sh" "${dirs[@]}" >"$log" 2>&1 ;;
    wasm)   "$ROOT/tests/mxtogo/wasm.sh" "${dirs[@]}" >"$log" 2>&1 ;;
    esac
    status=$?
    tail -1 "$log"
    if [ $status -ne 0 ]; then
        rc=1
        grep '^FAIL' "$log" | head -20
    fi
done
exit $rc
