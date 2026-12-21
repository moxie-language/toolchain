#!/bin/bash
# Freeze the Moxie stdlib source the transpiler reads.
#
#   tests/mxtogo/snapshot.sh [destination]
#
# Default: $HOME/mxc-builds/moxie-snapshot-<date>. src/ and pkg/ are copied
# without their tmp build directories; REVISION records the git commit.
set -e

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
if [ "${1:-}" = "--check" ]; then
    DEST=${2:-$HOME/mxc-builds/moxie-snapshot-2026-12-21b}
    diff -qr --exclude tmp "$ROOT/src" "$DEST/src" >/dev/null || echo "src differs from snapshot"
    diff -qr "$ROOT/pkg" "$DEST/pkg" >/dev/null || echo "pkg differs from snapshot"
    git -C "$ROOT" rev-parse HEAD
    cat "$DEST/REVISION"
    exit 0
fi
DEST=${1:-$HOME/mxc-builds/moxie-snapshot-$(date +%F)}

rm -rf "$DEST"
mkdir -p "$DEST"
rsync -a --exclude tmp "$ROOT/src" "$DEST/"
rsync -a "$ROOT/pkg" "$DEST/"
git -C "$ROOT" rev-parse HEAD >"$DEST/REVISION"
echo "$DEST"
