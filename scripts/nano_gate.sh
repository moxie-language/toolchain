#!/bin/sh
# nano_gate - the gate every nano commit must pass, on the build host.
#
# The rule (docs/plan-nano-burndown.md, Resume block): builds run on
# root@workhorse, never on the editing machine. So this script is run THERE:
#
#   ssh root@workhorse 'cd /root/nano-work && scripts/nano_gate.sh'
#
# It does what §3.0's gate says, in the order that makes a failure readable:
#
#   1. verify the tree it is about to measure (`git status`, the source hash of
#      the files that move most) - a parked WIP re-applied by a stash pop has
#      silently changed what a gate measured before;
#   2. MOXIEROOT is set to this tree, or the compiler compiles another
#      checkout's stdlib and the failure is nonsense;
#   3. cold build s1 with the installed `./moxie`, then s1 -> s2, s2 -> s3;
#   4. `cmp s2 s3`: the fixpoint is the verdict.
#
# Exit codes: 10 clean failed, 11/12/13 a generation failed, 14 no fixpoint,
# 9 wrong tree/state. Nothing here runs outside the memory box: the compiler
# itself refuses to, and every build goes through scripts/moxbox.sh.
set -u
REPO=${REPO:-/root/nano-work}
cd "$REPO" || exit 9
export MOXIEROOT="$REPO"

echo "== tree"
git log -1 --format='head %h %s'
dirty=$(git status --porcelain | grep -v '^??' | sed 's/^/  /')
echo "${dirty:-  (clean)}"
echo "  ssa_types.mx $(md5sum _mxc_stage4/ssa_types.mx | cut -d' ' -f1)"

C=${1:-./moxie}
# Work dir for the generations: /tmp holds root-owned artefacts from when the
# gate ran on the build host over ssh, so a run as a normal user cannot even
# overwrite them. NG_TMP puts them somewhere the caller owns.
W=${NG_TMP:-/tmp}
echo "== compiler $C ($(./scripts/moxbox.sh "$C" version 2>&1 | head -1))"
rm -f "$W/ng-s1" "$W/ng-s2" "$W/ng-s3"
./scripts/moxbox.sh "$C" clean || exit 10
./scripts/moxbox.sh "$C" build -a -no-main-arena -o "$W/ng-s1" ./_mxc_stage4 > "$W/ng-s1.log" 2>&1
rc=$?; echo "== s1 rc=$rc"
[ "$rc" -eq 0 ] || { echo S1-BUILD-FAILED; tail -40 "$W/ng-s1.log"; exit 11; }
./scripts/moxbox.sh "$W/ng-s1" build -a -no-main-arena -o "$W/ng-s2" ./_mxc_stage4 > "$W/ng-s2.log" 2>&1
rc=$?; echo "== s2 rc=$rc"
[ "$rc" -eq 0 ] || { echo S2-BUILD-FAILED; tail -40 "$W/ng-s2.log"; exit 12; }
./scripts/moxbox.sh "$W/ng-s2" build -a -no-main-arena -o "$W/ng-s3" ./_mxc_stage4 > "$W/ng-s3.log" 2>&1
rc=$?; echo "== s3 rc=$rc"
[ "$rc" -eq 0 ] || { echo S3-BUILD-FAILED; tail -40 "$W/ng-s3.log"; exit 13; }
if cmp "$W/ng-s2" "$W/ng-s3"; then
	echo "== FIXPOINT-OK $(wc -c < "$W/ng-s2") bytes"
else
	echo "== FIXPOINT-BROKEN"
	exit 14
fi
