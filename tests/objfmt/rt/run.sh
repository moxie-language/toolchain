#!/bin/bash
# Real package code, compiled by this backend, running inside the prebuilt
# runtime. `internal/itoa.ll` is the front end's own output for that package;
# this backend compiles itoa and byteorder, the llc-built runtime boots the process, calls
# main.main, and main.main calls internal/itoa.Itoa(42).
#
# The count of the returned string is 2, so 2*21 is the exit status. The same
# main is linked against llc's build of the same IR as the differential.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"
fail=0
"$MXC" "$HERE/main.ll" -o "$OUT/rt-main.o" >"$OUT/rt.log" 2>&1 || { echo "rt: main EMIT FAIL"; head -2 "$OUT/rt.log"; exit 1; }
for p in mxc llc; do
	if [ "$p" = mxc ]; then
		"$MXC" "$HERE/itoa.ll" -o "$OUT/rt-itoa-$p.o" >>"$OUT/rt.log" 2>&1 || { echo "rt: itoa EMIT FAIL"; fail=1; continue; }
	else
		llc -O0 -filetype=obj "$HERE/itoa.ll" -o "$OUT/rt-itoa-$p.o" 2>/dev/null || { echo "rt: llc build FAIL"; fail=1; continue; }
	fi
	ld.lld --gc-sections -e _start -o "$OUT/rt-$p.bin" \
		"$ROOT/sysroot/musl/crt1.o" "$OUT/rt-main.o" "$OUT/rt-itoa-$p.o" \
		"$ROOT/sysroot/runtime_go.bc.o" "$ROOT/sysroot/obj/asm_amd64.o" \
		"$ROOT/sysroot/compiler-rt/lib.a" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/rt-$p.link" || {
		echo "rt: $p LINK FAIL"; head -3 "$OUT/rt-$p.link"; fail=1; continue; }
	set +e; "$OUT/rt-$p.bin"; got=$?; set -e
	echo "rt/$p: exit $got"
	if [ "$got" -ne 42 ]; then echo "rt/$p: want 42, got $got"; fail=1; fi
done
# `internal/byteorder`'s helpers are all internal and unused inside their own
# package, so llc -O0 drops them from its object; only this backend keeps every
# defined function. The second check therefore runs on the mxc build alone.
"$MXC" "$HERE/main2.ll" -o "$OUT/rt-main2.o" >"$OUT/rt2.log" 2>&1 && \
"$MXC" "$HERE/byteorder.ll" -o "$OUT/rt-byteorder.o" >>"$OUT/rt2.log" 2>&1 && \
ld.lld --gc-sections -e _start -o "$OUT/rt2.bin" \
	"$ROOT/sysroot/musl/crt1.o" "$OUT/rt-main2.o" "$OUT/rt-itoa-mxc.o" "$OUT/rt-byteorder.o" \
	"$ROOT/sysroot/runtime_go.bc.o" "$ROOT/sysroot/obj/asm_amd64.o" \
	"$ROOT/sysroot/compiler-rt/lib.a" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/rt2.link" || {
	echo "rt/byteorder: BUILD FAIL"; head -3 "$OUT/rt2.link"; exit 1; }
set +e; "$OUT/rt2.bin"; got=$?; set -e
echo "rt/byteorder: exit $got"
if [ "$got" -ne 42 ]; then echo "rt/byteorder: want 42, got $got"; fail=1; fi
exit "$fail"
