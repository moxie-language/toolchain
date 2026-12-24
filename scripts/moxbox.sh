#!/bin/sh
# moxbox - run a command inside the build scope.
#
# Every compiler build, every test, every soak, and every binary the compiler
# produced runs through this. The scope is a transient systemd scope named
# `mxbuild`; the compiler checks its own cgroup and refuses to run outside one.
#
# CONTAINMENT: NONE, since 2026-12-05 and confirmed by the owner on 2026-12-11.
# There is no MemoryMax, no MemoryHigh, no MemorySwapMax and no cpuset. The
# header used to describe a 1 GB cap on two hardware threads, and that is what
# the tree ran under until 2026-12-05; it is not what this file does now, and
# reading the old description as current makes every RSS number in the record
# mean something it does not.
#
# Why it went: a 1 GB cap on two threads is a diagnostic for a compiler that
# cannot fit its own work, and it was the right instrument while the emitter was
# leaking per-fragment scratch. It stopped being one when the cost moved into
# the worker pool: a cold build of the stdlib closure now runs three workers
# (`nproc` answers 4, so the compiler's nproc-1 heuristic picks 3) and their
# combined peak is over a gigabyte, so a 1 GB cap would kill a build that is
# working as designed and the "finding" would be the pool, not a defect.
#
# The discipline that produced that: the cap was in place while the emitter
# leaked per-fragment scratch, and every kill was a measurement that named a
# leak. Nano-ization removed the bloat, so the compiler now fits per process
# (~460 MB for the largest worker at 3-way parallelism; 1.27 GB for the whole
# tree including clang and ld). The cap measured a TREE, so a pool of three
# exceeds it while no single process does - which is why the gate came off.
#
# POLICY: the box is not a gate on builds. It IS the instrument for a PROGRAM
# that uses a lot of memory - a feature run, a relay, a soak. Box that, read the
# peak, and profile what grew; a kill there is still a finding.
#
# What the scope still buys:
#   - one unit name, so a run can be polled: systemctl --user show
#     mxbuild.scope -p MemoryCurrent,MemoryPeak
#   - a new run destroys ITS OWN unit first, so two runs of one workstream
#     cannot overlap by accident; a different MXBOX_UNIT is a different scope
#     and runs beside it, which is how two workstreams share the machine
#   - the compiler's own `inMemoryBox` check has a cgroup to find
#
# Exit codes, which decide how you read the result:
#   137  SIGKILL - `timeout -s KILL`, or the kernel OOM killer if the machine
#        itself ran out (the scope no longer protects against that; the machine
#        has 15 GB shared with a 4.7 GB bitcoind)
#   139  SIGSEGV - a fault in the program
#   134  SIGABRT - a panic or an assertion
#
# One compiler invocation at a time is still the rule WITHIN a workstream, and
# it is not enforced here: a second `moxbox` run with the same MXBOX_UNIT stops
# the first one's. Run builds in the foreground, or in one background job you
# are actually watching.
#
#   scripts/moxbox.sh <command...>   run a command in the scope
#   scripts/moxbox.sh                interactive shell already inside the scope
set -u
# MXBOX_UNIT names the scope. The default stays `mxbuild` because the compiler's
# inMemoryBox check looks for that substring in /proc/self/cgroup, and every
# existing caller depends on it. A second workstream on the same machine sets
# MXBOX_UNIT=mxbuild-<name> and gets its own scope: it does not stop the other
# one's unit, and `mxbuild-<name>` still satisfies the check because the match
# is a substring. Two builds then run side by side instead of killing each
# other, which is what the old single name forced.
UNIT="${MXBOX_UNIT:-mxbuild}"
systemctl --user stop "$UNIT.scope" 2>/dev/null
# Build scratch goes to disk, never /tmp: /tmp is tmpfs here, and a Go build's
# $WORK plus a linker's temporaries fill it.
TMPDIR="${MXC_TMPDIR:-$HOME/mxc-builds/tmp}"
mkdir -p "$TMPDIR" 2>/dev/null || true
export TMPDIR
if [ $# -eq 0 ]; then
	exec systemd-run --user --scope --quiet --collect --unit="$UNIT" -- "${SHELL:-/bin/sh}"
fi

exec systemd-run --user --scope --quiet --collect --unit="$UNIT" -- "$@"
