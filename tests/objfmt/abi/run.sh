#!/bin/bash
# M0/M4 ABI corpus: every aggregate shape whose register assignment §4.2 of
# docs/plan-amd64-backend.md records. M0's check is that llc still produces the
# layout the table describes; M4's check is that an object from mxc-llc and an
# object from llc pass values to each other. This runner does the first part and
# dumps the oracle so a change in LLVM is visible.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"
OBJDUMP="${OBJDUMP:-llvm-objdump}"
command -v "$OBJDUMP" >/dev/null 2>&1 || OBJDUMP=llvm-objdump-22
for f in "$HERE"/abi*.ll; do
	b="$(basename "$f" .ll)"
	llc -O0 -filetype=obj "$f" -o "$OUT/$b.o"
	"$OBJDUMP" -d --no-show-raw-insn "$OUT/$b.o" >"$OUT/$b.dis"
done
echo "abi: $(ls "$HERE"/abi*.ll | wc -l) probes compiled; disassembly in $OUT"
