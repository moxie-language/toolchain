#!/bin/bash
# Build the transpiler with the patched GOROOT.
#
# The front end is the compiler's own loader, and that loader requires the
# go/types universe the compiler is built against: push, put, resize, pop,
# spawn, shutdown and the Edge/Sender/Receiver types are predeclared there.
# A stock toolchain reports "undefined: push" in the first dependency.
set -e

here=$(cd "$(dirname "$0")" && pwd)
legacy=$(cd "$here/../.." && pwd)
root=$(cd "$legacy/.." && pwd)
goroot=${MOXIE_GOROOT_CACHE:-/tmp/moxie-goroot}
out=${1:-$HOME/mxc-builds/mxtogo}

if [ ! -f "$goroot/.stamp" ]; then
    echo "mxtogo: patched GOROOT missing at $goroot" >&2
    echo "mxtogo: run $legacy/build.sh once to create it" >&2
    exit 1
fi

cd "$legacy"
GOROOT=$goroot "$root/scripts/moxbox.sh" "$goroot/bin/go" build -mod=vendor \
    -ldflags "-X main.patchedGOROOT=$goroot" -o "$out" ./cmd/mxtogo
echo "$out"
