#!/bin/bash
# The transition snapshot: what the tree and the instrument look like right now.
#
#   scripts/snapshot.sh            print it
#   scripts/snapshot.sh -d         print it, diffed against the last run
#
# Run this at the TOP of a stint and BEFORE every commit, and diff the output
# against the previous run rather than remembering it. Attention is the resource
# that decays; the diff is what replaces it.
#
# Four facts, because those are the four that go wrong:
#
#   head      the commit the tree claims to be
#   dirty     every modified tracked file, by name - the one invariant no gate
#             can check for you is the FILE LIST (a stray file in a feature
#             commit is the failure mode)
#   compiler  the build id pair (source hash, binary digest); the source hash is
#             the TREE's, so two binaries from one tree share it and only the
#             digest distinguishes a rebuild
#   escapes   the codec escape count from the last build - now a gate, so this
#             line is a witness that the gate held, not a thing to watch
#
# Untracked files are listed separately and by name, because they are the noise
# floor: a build artifact is .gitignore, scratch is deleted, and real work is
# its own commit. It must never ride along with a feature commit.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2

DIFF=0
[ "${1:-}" = "-d" ] && DIFF=1
SNAP="$ROOT/tmp/snapshot.last"
OUT="$(mktemp)"

{
	printf 'head      %s%s\n' "$(git rev-parse --short HEAD 2>/dev/null || echo unknown)" \
		"$([ -n "$(git status --porcelain --untracked-files=no 2>/dev/null)" ] && echo '+dirty')"

	printf 'dirty'
	n=0
	while IFS= read -r f; do
		[ -z "$f" ] && continue
		n=$((n + 1))
		printf '\n  %s' "$f"
	done < <(git diff --name-only 2>/dev/null)
	[ "$n" = 0 ] && printf ' (none)'
	printf '\n'

	printf 'untracked'
	n=0
	while IFS= read -r f; do
		[ -z "$f" ] && continue
		n=$((n + 1))
		printf '\n  %s' "$f"
	done < <(git ls-files --others --exclude-standard 2>/dev/null)
	[ "$n" = 0 ] && printf ' (none)'
	printf '\n'

	# The binary's own identity. Absent when ./moxie has not been installed.
	if [ -x "$ROOT/moxie" ]; then
		src="$(scripts/moxbox.sh "$ROOT/moxie" version 2>/dev/null | grep -m1 -E '^mxc ' | sed -E 's/.*\(([0-9a-f]+)\)$/\1/' || true)"
		printf 'compiler  src=%s bin=%s\n' "${src:-?}" "$(sha256sum "$ROOT/moxie" | cut -c1-12)"
	else
		printf 'compiler  (no ./moxie)\n'
	fi

	# The escape count from the last build that recorded one.
	if [ -f "$ROOT/tmp/escape.count" ]; then
		printf 'escapes   %s (last build)\n' "$(cat "$ROOT/tmp/escape.count")"
	else
		printf 'escapes   (no build recorded)\n'
	fi
} > "$OUT"

if [ "$DIFF" = 1 ] && [ -f "$SNAP" ]; then
	if diff -q "$SNAP" "$OUT" >/dev/null 2>&1; then
		echo "snapshot: unchanged"
	else
		echo "snapshot: CHANGED since the last run"
		diff -u "$SNAP" "$OUT" | tail -n +3
	fi
else
	cat "$OUT"
fi
cp "$OUT" "$SNAP"
rm -f "$OUT"
