#!/bin/bash
# Run a Moxie package's own tests (its _test.mx files) through the transpiler.
#
#   tests/mxtogo/unit.sh crypto/siphash crypto/bip39 ...
#   tests/mxtogo/unit.sh            every stdlib package that has _test.mx files
#
# The loader merges the test files into the package and this emits the package
# under moxieout/testedpkg plus a runner that calls every Test function through
# testing.Main, so the output is the package's real test result.
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
GOROOTPATH=${MOXIE_GOROOT_PATH:-$HOME/mxc-builds/moxie-goroot}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22}
WORK=${WORK:-$HOME/mxc-builds/mxtogo-unit}
RUN_TO=${MXC_RUN_TIMEOUT:-60}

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
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$ROOT/tests/mxtogo/moxiepath "$MTO" emit -test -o "$out/mod" "$dir" >"$out/emit.log" 2>&1; then
        echo "FAIL $pkg (emit)"; fail=$((fail + 1)); continue
    fi
    if ! (cd "$out/mod" && "$ROOT/scripts/moxbox.sh" "$GOROOTPATH"/bin/go build -o "$out/prog" . >"$out/build.log" 2>&1); then
        echo "FAIL $pkg (build)"; fail=$((fail + 1)); continue
    fi
    timeout -k 5 "$RUN_TO" "$out/prog" >"$out/got" 2>&1
    rc=$?
    if [ "$rc" -eq 0 ] && grep -q '^PASS:' "$out/got"; then
        pass=$((pass + 1))
    else
        echo "FAIL $pkg (run rc $rc)"; fail=$((fail + 1))
    fi
done
echo "unit pass $pass fail $fail"
[ "$fail" -eq 0 ]
