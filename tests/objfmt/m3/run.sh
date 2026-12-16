#!/bin/bash
# M3 gate: emit, link (ld.lld + musl crt1), run, compare the exit status.
# Where llc is available the same module is built with llc and the two exits are
# compared: one instruction selector agreeing with another on the same text.
# No clang, opt or llc runs in the mxc-llc path itself.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"
fail=0
CASES="arith:44 args:1 loop:55 mem:42 gep:42 call:42 divshift:92 width:42 select:42 sixargs:21 recursion:120 mix:42 branches:42 neggep:42 narrowcmp:42"
build_and_run() { # binary-object producer, name, output binary
	local producer="$1" name="$2" bin="$3"
	if [ "$producer" = "mxc" ]; then
		"$MXC" "$HERE/$name.ll" -o "$OUT/$name.mxc.o" >"$OUT/$name.emit" 2>&1 || {
			echo "m3/$name: EMIT FAIL"; grep -v '^codec:\|^  from:' "$OUT/$name.emit" | head -2; return 1; }
		ld.lld -o "$bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/$name.mxc.o" "$ROOT/sysroot/musl/lib.a" 2>"$OUT/$name.link" || {
			echo "m3/$name: LINK FAIL"; head -3 "$OUT/$name.link"; return 1; }
	else
		llc -O0 -filetype=obj "$HERE/$name.ll" -o "$OUT/$name.llc.o" 2>/dev/null || return 1
		ld.lld -o "$bin" "$ROOT/sysroot/musl/crt1.o" "$OUT/$name.llc.o" "$ROOT/sysroot/musl/lib.a" 2>/dev/null || return 1
	fi
}
for c in $CASES; do
	name="${c%%:*}"; want="${c##*:}"
	if ! build_and_run mxc "$name" "$OUT/$name.bin"; then fail=1; continue; fi
	set +e; "$OUT/$name.bin"; got=$?; set -e
	if [ "$got" -ne "$want" ]; then echo "m3/$name: want exit $want, got $got"; fail=1; continue; fi
	if command -v llc >/dev/null 2>&1 && build_and_run llc "$name" "$OUT/$name.llc.bin"; then
		set +e; "$OUT/$name.llc.bin"; lg=$?; set -e
		if [ "$lg" -ne "$got" ]; then echo "m3/$name: llc=$lg mxc=$got DIFF"; fail=1; continue; fi
		echo "m3/$name: exit $got ok (llc agrees)"
	else
		echo "m3/$name: exit $got ok"
	fi
done
exit "$fail"
