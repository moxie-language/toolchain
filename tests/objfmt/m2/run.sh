#!/bin/bash
# M2 gate: LLVM IR text -> ELF object -> link -> run, with no LLVM tool in the
# Moxie module's path. ld.lld is the linker and stays.
#
#   MXC=/path/to/mxc-llc tests/objfmt/m2/run.sh
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"

"$MXC" "$HERE/m2.ll" -o "$OUT/m2.o"
readelf -SW "$OUT/m2.o" | grep -q '\.text\.main'
readelf -SW "$OUT/m2.o" | grep -q '\.note\.GNU-stack'
readelf -sW "$OUT/m2.o" | grep -q 'FUNC    GLOBAL'
ld.lld -o "$OUT/m2.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m2.o" "$ROOT/sysroot/musl/lib.a"
set +e
"$OUT/m2.bin"
rc=$?
set -e
if [ "$rc" -ne 7 ]; then
	echo "m2: expected exit 7, got $rc" >&2
	exit 1
fi
echo "m2: object, link and exit 7 ok"
