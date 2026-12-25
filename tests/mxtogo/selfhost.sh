#!/bin/bash
# The transpiler is the legacy implementation: emit the compiler with mxtogo,
# build the emitted Go, then make that compiler build a program and check the
# program's output.
#
#   tests/mxtogo/selfhost.sh
#
# This is the bootstrap gate for the transpiler path. It fails if the compiler
# stops being expressible in Go, if the emitted compiler stops running, or if
# the compiler it produces stops producing correct binaries - which are the
# three ways "the transpiler is the legacy implementation" can become false.
#
# The compiler is also asked to build ITSELF at the end. That step is reported,
# not enforced: it is the next milestone (docs/plan-mxtogo-finish.md), and a
# gate that fails on the milestone it is meant to measure stops being run.
set -u

root=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
GOROOTDIR=${GOROOTDIR:-$HOME/mxc-builds/moxie-goroot}
WORK=${WORK:-$HOME/mxc-builds/selfhost}
OUT=$WORK/compiler
FIXTURE=${FIXTURE:-tests/features/push/storeback}
RUN_TO=${MXC_RUN_TIMEOUT:-60}

if [ ! -x "$MTO" ]; then echo "selfhost: no transpiler at $MTO" >&2; exit 2; fi
if [ ! -x "$GOROOTDIR/bin/go" ]; then echo "selfhost: no Go at $GOROOTDIR" >&2; exit 2; fi
export GOROOT=$GOROOTDIR
export PATH=$GOROOTDIR/bin:$PATH

mkdir -p "$WORK"
rm -rf "$OUT"

echo "== emit the compiler with mxtogo"
if ! MOXIEROOT=$root MOXIE_SNAPSHOT=$root MOXIEPATH=$root/tests/mxtogo/moxiepath \
	"$MTO" emit -o "$OUT" "$root/_mxc_stage4" > "$WORK/emit.log" 2>&1; then
	echo "selfhost: emit failed; see $WORK/emit.log" >&2
	tail -5 "$WORK/emit.log" >&2
	exit 1
fi
echo "   ok"

echo "== build the emitted compiler"
if ! ( cd "$OUT" && go build -o "$WORK/mxc-togo" . ) > "$WORK/go.log" 2>&1; then
	echo "selfhost: the emitted compiler did not build; see $WORK/go.log" >&2
	head -20 "$WORK/go.log" >&2
	exit 1
fi
echo "   ok"

echo "== the emitted compiler builds $FIXTURE"
rm -f "$WORK/prog"
if ! MOXIEROOT=$root "$root/scripts/moxbox.sh" "$WORK/mxc-togo" build -o "$WORK/prog" "$root/$FIXTURE" \
	> "$WORK/build.log" 2>&1; then
	echo "selfhost: the emitted compiler could not build $FIXTURE; see $WORK/build.log" >&2
	tail -20 "$WORK/build.log" >&2
	exit 1
fi
if [ ! -x "$WORK/prog" ]; then
	echo "selfhost: the emitted compiler reported success and wrote no binary" >&2
	exit 1
fi
got=$(cd "$root" && timeout "$RUN_TO" "$WORK/prog" 2>&1)
want=$(cat "$root/$FIXTURE/expect")
if [ "$got" != "$want" ]; then
	echo "selfhost: $FIXTURE output differs" >&2
	printf 'want:\n%s\ngot:\n%s\n' "$want" "$got" >&2
	exit 1
fi
echo "   ok (output matches $FIXTURE/expect)"

echo "== the emitted compiler builds itself (milestone, not enforced)"
if MOXIEROOT=$root "$root/scripts/moxbox.sh" "$WORK/mxc-togo" build -o "$WORK/mxc-self" "$root/_mxc_stage4" \
	> "$WORK/self.log" 2>&1 && [ -x "$WORK/mxc-self" ]; then
	echo "   ok, $WORK/mxc-self"
else
	echo "   not yet: $(grep -m1 -E 'fatal error|panic:|SIGSEGV' "$WORK/self.log" || echo "see $WORK/self.log")"
fi

echo "selfhost: pass"
