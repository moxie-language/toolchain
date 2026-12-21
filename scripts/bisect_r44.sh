#!/bin/sh
# One VALID bisect step for R44 (docs/decisions.md): build the candidate's own
# legacy compiler, then its s2, then run s2's self-build and classify.
#
# A worktree is used because a paths-based checkout leaves files that were added
# after the candidate in place; that hybrid failed `legacy/build.sh` at Dec 1
# (`b.tailPhis` undefined) and pollutes the tree with untracked sources.
#
# Classification: 139 = RED (the SIGSEGV, deterministic by ~60s); 124/137 or 0 =
# GREEN (survived the window / completed). Any other code is OTHER and needs
# reading, and LEGACY-FAIL / S2-FAIL mean the candidate cannot be classified on
# this host at all (e.g. 9aa54f14's legacy: missing symbol MoxieCreateCompileUnit).
#
# Set MXBOX_UNIT before running if another workstream is building on this
# machine: scripts/moxbox.sh stops the default `mxbuild` scope, so two runs with
# the same unit name kill each other.
set -u
sha="$1"
MAIN=/home/mleku/moxie/git.smesh.lol/moxie
WT=/tmp/wt-$sha
cd "$MAIN" || exit 9
rm -rf "$WT"
git worktree add -q --detach "$WT" "$sha" || { echo "$sha WORKTREE-FAIL"; exit 8; }
ln -sfn "$MAIN/sysroot" "$WT/sysroot"
if ! (cd "$WT/legacy" && ./build.sh > "/tmp/lg-$sha.log" 2>&1); then
	echo "$sha LEGACY-FAIL"; git worktree remove --force "$WT"
	exit 7
fi
if ! MOXIEROOT="$WT" scripts/moxbox.sh "$WT/legacy/moxie" build -a -o "/tmp/s2-$sha" "$WT/_mxc_stage4" > "/tmp/s2-$sha.log" 2>&1; then
	echo "$sha S2-FAIL"; git worktree remove --force "$WT"
	exit 6
fi
MOXIEROOT="$WT" scripts/moxbox.sh timeout -s KILL 150 "/tmp/s2-$sha" build -a -o "/tmp/o-$sha" "$WT/_mxc_stage4" > "/tmp/run-$sha.log" 2>&1
rc=$?
git worktree remove --force "$WT"
case $rc in
	139) echo "$sha RED";;
	124|137) echo "$sha GREEN (survived 150s)";;
	0)   echo "$sha GREEN (completed)";;
	*)   echo "$sha OTHER rc=$rc";;
esac
