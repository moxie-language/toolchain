#!/bin/bash
# M5 gate: globals, constant materialisation, TLS, floats and the lowered
# intrinsics.
#
#   gload/gstore   a scalar global, loaded and stored through PC32
#   gstr           a c"..." string constant in .rodata
#   garr           an array constant with an element offset
#   sliceconst     an aggregate constant passed by value
#   tls            a thread_local global through %fs and TPOFF32
#   memset/memcpy  llvm.memset.p0.i64 / llvm.memcpy.p0.p0.i64 lowered inline
#   f*             double and float arithmetic, compare, conversions, fneg,
#                  and the sqrt/fabs intrinsics
#   alias/fma      an alias symbol and llvm.fma via libc
#   defer          the inline-asm defer-frame template
#   fab-*          a double argument and return across an object boundary, in
#                  all four pairings of mxc-llc and llc
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"
fail=0
CASES="zeroarg:42 aggstore:42 phizero:42 sretcall:42 slicearg:42 gload:7 gstore:42 gstr:104 garr:30 sliceconst:5 tls:42 memset:42 memcpy:42 farith:12 fcmp:42 fconv:42 fdiv:42 f32:42 fneg:42 fsqrt:42 ffabs:42 fround:42 uconv:42 uhi:42 calloc:42 fmin:42 garg:42 aggsel:42 initall:6 alias:42 fma:42 defer:42"
for c in $CASES; do
	name="${c%%:*}"; want="${c##*:}"
	"$MXC" "$HERE/$name.ll" -o "$OUT/m5-$name.o" >"$OUT/m5-$name.log" 2>&1 || {
		echo "m5/$name: EMIT FAIL"; grep -v '^codec:\|^  from:' "$OUT/m5-$name.log" | head -2; fail=1; continue; }
	ld.lld -o "$OUT/m5-$name.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-$name.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/m5-$name.link" || {
		echo "m5/$name: LINK FAIL"; head -2 "$OUT/m5-$name.link"; fail=1; continue; }
	set +e; "$OUT/m5-$name.bin"; got=$?; set -e
	if [ "$got" -ne "$want" ]; then echo "m5/$name: want $want, got $got"; fail=1; continue; fi
	if command -v llc >/dev/null 2>&1; then
		llc -O0 -filetype=obj "$HERE/$name.ll" -o "$OUT/m5-llc-$name.o" 2>/dev/null && \
		ld.lld -o "$OUT/m5-llc-$name.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-llc-$name.o" "$ROOT/sysroot/musl/lib.a" 2>/dev/null && {
			set +e; "$OUT/m5-llc-$name.bin"; lg=$?; set -e
			if [ "$lg" -ne "$got" ]; then echo "m5/$name: llc=$lg mxc=$got DIFF"; fail=1; continue; fi
			echo "m5/$name: exit $got ok (llc agrees)"
			continue
		}
	fi
	echo "m5/$name: exit $got ok"
done
# llvm.used must be emitted with SHF_GNU_RETAIN so --gc-sections keeps it.
"$MXC" "$HERE/retain.ll" -o "$OUT/m5-retain.o" >"$OUT/m5-retain.log" 2>&1 || {
	echo "m5/retain: EMIT FAIL"; fail=1; }
if [ -f "$OUT/m5-retain.o" ]; then
	if readelf -SW "$OUT/m5-retain.o" | grep -q '\.data\.llvm\.used .*WAo'; then
		echo "m5/retain: SHF_GNU_RETAIN set ok"
	else
		echo "m5/retain: SHF_GNU_RETAIN missing"; fail=1
	fi
fi
# A linkonce_odr global gets a COMDAT group, and two objects that define the
# same one link into a program that runs.
"$MXC" "$HERE/comdat-a.ll" -o "$OUT/m5-ca.o" >"$OUT/m5-ca.log" 2>&1 && "$MXC" "$HERE/comdat-b.ll" -o "$OUT/m5-cb.o" >>"$OUT/m5-ca.log" 2>&1 && "$MXC" "$HERE/comdat-main.ll" -o "$OUT/m5-cm.o" >>"$OUT/m5-ca.log" 2>&1 || {
	echo "m5/comdat: EMIT FAIL"; fail=1; }
if [ -f "$OUT/m5-cm.o" ]; then
	if llvm-readobj-22 --sections "$OUT/m5-ca.o" 2>/dev/null | grep -q 'SHT_GROUP'; then
		echo "m5/comdat: SHT_GROUP emitted ok"
	else
		echo "m5/comdat: no SHT_GROUP"; fail=1
	fi
	if ld.lld --gc-sections -o "$OUT/m5-comdat.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-cm.o" "$OUT/m5-ca.o" "$OUT/m5-cb.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/m5-comdat.link"; then
		set +e; "$OUT/m5-comdat.bin"; got=$?; set -e
		if [ "$got" -eq 42 ]; then echo "m5/comdat: duplicate link ok (exit 42)"; else echo "m5/comdat: want 42, got $got"; fail=1; fi
	else
		echo "m5/comdat: LINK FAIL"; head -2 "$OUT/m5-comdat.link"; fail=1
	fi
fi
# Two objects that each define the same internal helper, a global defined in one
# and declared external in the other, and a duplicated @llvm.used: all three
# link together and the program runs.
# A return operand that does not match the function's result type is invalid
# IR. llc rejects it; this backend must reject it too, because emitting it
# returns a pointer where the caller reads a boolean.
if "$MXC" "$HERE/retmismatch.ll" -o "$OUT/m5-rm.o" >"$OUT/m5-rm.log" 2>&1; then
	echo "m5/retmismatch: ACCEPTED INVALID IR"; fail=1
elif llc -O0 -filetype=obj "$HERE/retmismatch.ll" -o "$OUT/m5-rm-llc.o" 2>/dev/null; then
	echo "m5/retmismatch: llc accepted what we rejected"; fail=1
else
	echo "m5/retmismatch: both reject ok"
fi
# The driver's own objCmd line must be accepted and must change nothing.
"$MXC" "$HERE/aggsel.ll" -o "$OUT/m5-flag-plain.o" >"$OUT/m5-flag.log" 2>&1 && \
"$MXC" -O2 -filetype=obj -mtriple=x86_64-unknown-linux-musleabihf \
	-relocation-model=static -function-sections -data-sections \
	"$HERE/aggsel.ll" -o "$OUT/m5-flag-driver.o" >>"$OUT/m5-flag.log" 2>&1 || {
	echo "m5/driverflags: EMIT FAIL"; head -2 "$OUT/m5-flag.log"; fail=1; }
if cmp -s "$OUT/m5-flag-plain.o" "$OUT/m5-flag-driver.o"; then
	echo "m5/driverflags: identical bytes ok"
else
	echo "m5/driverflags: OBJECTS DIFFER"; fail=1
fi
"$MXC" "$HERE/link-a.ll" -o "$OUT/m5-la.o" >"$OUT/m5-link.log" 2>&1 && "$MXC" "$HERE/link-b.ll" -o "$OUT/m5-lb.o" >>"$OUT/m5-link.log" 2>&1 && "$MXC" "$HERE/link-main.ll" -o "$OUT/m5-lm.o" >>"$OUT/m5-link.log" 2>&1 || {
	echo "m5/link: EMIT FAIL"; head -2 "$OUT/m5-link.log"; fail=1; }
if [ -f "$OUT/m5-lm.o" ]; then
	if ld.lld -r -o "$OUT/m5-lall.o" "$OUT/m5-la.o" "$OUT/m5-lb.o" "$OUT/m5-lm.o" 2>"$OUT/m5-link.rel"; then
		echo "m5/link: relocatable link of 3 objects ok"
	else
		echo "m5/link: RELOCATABLE LINK FAIL"; head -3 "$OUT/m5-link.rel"; fail=1
	fi
	if ld.lld -o "$OUT/m5-link.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-lm.o" "$OUT/m5-la.o" "$OUT/m5-lb.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/m5-link.exe"; then
		set +e; "$OUT/m5-link.bin"; got=$?; set -e
		if [ "$got" -eq 42 ]; then echo "m5/link: duplicate definitions link ok (exit 42)"; else echo "m5/link: want 42, got $got"; fail=1; fi
	else
		echo "m5/link: EXE LINK FAIL"; head -2 "$OUT/m5-link.exe"; fail=1
	fi
fi
# The prebuilt runtime, built by llc, boots with an object this backend
# produced: crt1 -> runtime main -> domain setup -> main.main -> runtime.
"$MXC" "$HERE/rtcall.ll" -o "$OUT/m5-rtcall.o" >"$OUT/m5-rtcall.log" 2>&1 || {
	echo "m5/rtcall: EMIT FAIL"; fail=1; }
if [ -f "$OUT/m5-rtcall.o" ]; then
	if ld.lld --gc-sections -e _start -o "$OUT/m5-rtcall.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-rtcall.o" "$ROOT/sysroot/runtime_go.bc.o" "$ROOT/sysroot/obj/asm_amd64.o" "$ROOT/sysroot/compiler-rt/lib.a" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/m5-rtcall.link"; then
		set +e; "$OUT/m5-rtcall.bin"; got=$?; set -e
		if [ "$got" -eq 42 ]; then
			echo "m5/rtcall: prebuilt runtime boot ok (exit 42)"
		else
			echo "m5/rtcall: want 42, got $got"; fail=1
		fi
	else
		echo "m5/rtcall: LINK FAIL"; head -3 "$OUT/m5-rtcall.link"; fail=1
	fi
fi
# The float ABI, across the object boundary in both directions.
for cp in mxc llc; do
	for kp in mxc llc; do
		tag="fab-c$cp-k$kp"
		if [ "$cp" = mxc ]; then
			"$MXC" "$HERE/fab-callee.ll" -o "$OUT/$tag-c.o" >"$OUT/$tag.log" 2>&1 || { echo "$tag: callee EMIT FAIL"; fail=1; continue; }
		else
			llc -O0 -filetype=obj "$HERE/fab-callee.ll" -o "$OUT/$tag-c.o" 2>/dev/null || { echo "$tag: llc callee FAIL"; fail=1; continue; }
		fi
		if [ "$kp" = mxc ]; then
			"$MXC" "$HERE/fab-caller.ll" -o "$OUT/$tag-k.o" >>"$OUT/$tag.log" 2>&1 || { echo "$tag: caller EMIT FAIL"; fail=1; continue; }
		else
			llc -O0 -filetype=obj "$HERE/fab-caller.ll" -o "$OUT/$tag-k.o" 2>/dev/null || { echo "$tag: llc caller FAIL"; fail=1; continue; }
		fi
		ld.lld -o "$OUT/$tag.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/$tag-k.o" "$OUT/$tag-c.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/$tag.link" || { echo "$tag: LINK FAIL"; head -2 "$OUT/$tag.link"; fail=1; continue; }
		set +e; "$OUT/$tag.bin"; got=$?; set -e
		if [ "$got" -ne 5 ]; then echo "$tag: want 5, got $got"; fail=1; continue; fi
		echo "$tag: exit 5 ok"
	done
done
# Cross-module thread_local: the reading module only DECLARES the global, so the
# symbol is undefined here and its link-time value is an offset within .tdata.
# Addressing it RIP-relative dereferences that offset; it must go through %fs.
"$MXC" "$HERE/tlsx-def.ll" -o "$OUT/m5-td.o" >"$OUT/m5-tlsx.log" 2>&1 \
	&& "$MXC" "$HERE/tlsx-main.ll" -o "$OUT/m5-tm.o" >>"$OUT/m5-tlsx.log" 2>&1 || {
	echo "m5/tlsx: EMIT FAIL"; head -2 "$OUT/m5-tlsx.log"; fail=1; }
if [ -f "$OUT/m5-tm.o" ]; then
	if ld.lld -o "$OUT/m5-tlsx.bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/m5-tm.o" "$OUT/m5-td.o" \
		"$ROOT/sysroot/musl/lib.a" 2>"$OUT/m5-tlsx.link"; then
		set +e; "$OUT/m5-tlsx.bin"; got=$?; set -e
		if [ "$got" -eq 42 ]; then echo "m5/tlsx: exit 42 ok (cross-module TLS)"; else echo "m5/tlsx: want 42, got $got"; fail=1; fi
	else
		echo "m5/tlsx: LINK FAIL"; head -2 "$OUT/m5-tlsx.link"; fail=1
	fi
fi

exit "$fail"
