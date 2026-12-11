#!/bin/bash
# pair_guard.sh - refuse a pair whose B predates the compiler source (R70).
#
# Sourced by tests/features/run.sh and scripts/restrictions_pair.sh. B is built
# BY A from the same source, so a B older than that source is a snapshot of the
# previous compiler: the runner then compiles the fixtures with a binary that
# does not contain the change under test, and reports the difference as a
# fixture regression. That cost a full suite run to a B one commit behind (R70).
#
# The check is a measurement, not a policy. --allow-stale exists for the runs
# where the staleness IS the subject (measuring what a previous B does); it is
# named on the command line so the exception is in the transcript.
pair_guard() {
	local b="$1" allow="$2"
	[ -x "$b" ] || return 0
	[ "$allow" = 1 ] && return 0
	local newer
	newer="$(find _mxc_stage4 pkg src/runtime -name '*.mx' -newer "$b" -print -quit 2>/dev/null)"
	[ -n "$newer" ] || return 0
	echo "compiler B ($b) is older than $newer" >&2
	echo "B is the previous compiler; every result from this run describes it, not this tree" >&2
	echo "rebuild the pair (scripts/feature_pair.sh), or pass --allow-stale to measure the stale B" >&2
	return 1
}
