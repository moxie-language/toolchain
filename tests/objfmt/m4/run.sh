#!/bin/bash
# M4 gate: the leaf calling convention across an object boundary.
#
# For each shape, the callee and the caller are each built once by mxc-llc and
# once by llc, and all four pairings are linked and run. A pair that agrees only
# with itself proves nothing; the cross pairs are the gate.
#
#   abi1  {i64,i64,i64} argument, i64 argument, three-leaf return
#   abi2  four-leaf argument and MEMORY return (sret in RDI shifts the args)
#   abi3  six-leaf argument plus a stack argument
#   abi4  three doubles back in XMM0, XMM1 and ST0
#   abi5  four doubles back in XMM0, XMM1, ST0 and ST1
#   abi6  nine doubles: eight in XMM0-7, the ninth on the stack
#   abi7  i8, i16, i32 and i64 leaves in RDI..RCX
#   abi8  a {i32, ptr} argument: the leaf offsets skip the pad
#   abi9  a {i64, i32, i64} identity through a call: field 2 is at offset 16,
#         not 12, because the i64 field is aligned
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"
fail=0
for n in 1 2 3 4 5 6 7 8 9 10; do
	case "$n" in 1) want=47 ;; 2) want=45 ;; 3) want=42 ;; 4) want=42 ;; 5) want=42 ;; 6) want=45 ;; 7) want=42 ;; 8) want=42 ;; 9) want=81 ;; 10) want=94 ;; esac
	for cp in mxc llc; do
		for kp in mxc llc; do
			tag="abi$n-c$cp-k$kp"
			if [ "$cp" = mxc ]; then
				"$MXC" "$HERE/abi$n-callee.ll" -o "$OUT/$tag-c.o" >"$OUT/$tag.log" 2>&1 || { echo "$tag: callee EMIT FAIL"; fail=1; continue; }
			else
				llc -O0 -filetype=obj "$HERE/abi$n-callee.ll" -o "$OUT/$tag-c.o" 2>/dev/null || { echo "$tag: llc callee FAIL"; fail=1; continue; }
			fi
			if [ "$kp" = mxc ]; then
				"$MXC" "$HERE/abi$n-caller.ll" -o "$OUT/$tag-k.o" >>"$OUT/$tag.log" 2>&1 || { echo "$tag: caller EMIT FAIL"; grep -v '^codec:\|^  from:' "$OUT/$tag.log" | head -2; fail=1; continue; }
			else
				llc -O0 -filetype=obj "$HERE/abi$n-caller.ll" -o "$OUT/$tag-k.o" 2>/dev/null || { echo "$tag: llc caller FAIL"; fail=1; continue; }
			fi
			ld.lld -o "$OUT/$tag.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/$tag-k.o" "$OUT/$tag-c.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/$tag.link" || { echo "$tag: LINK FAIL"; head -2 "$OUT/$tag.link"; fail=1; continue; }
			set +e; "$OUT/$tag.bin"; got=$?; set -e
			if [ "$got" -ne "$want" ]; then echo "$tag: want $want, got $got"; fail=1; continue; fi
			echo "$tag: exit $got ok"
		done
	done
done
exit "$fail"
