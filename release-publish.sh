#!/bin/bash
# Build the tagged binary release in a disposable worktree and publish it to
# GitHub with gh. The worktree keeps the release tied to the tag even when the
# main checkout has uncommitted work.
#
# Usage: ./release-publish.sh [--tag TAG] [--no-publish] [--keep-worktree]
#
# Environment: GH_REPO (default moxie-language/toolchain), GH_TITLE (default
# "Moxie TAG"), RELEASE_NO_BAKE=1 to skip rebuilding the sysroot runtime bake.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
REPO="${GH_REPO:-moxie-language/toolchain}"
TAG=""
PUBLISH=1
KEEP=0

while [ $# -gt 0 ]; do
    case "$1" in
        --tag) TAG="$2"; shift 2 ;;
        --no-publish) PUBLISH=0; shift ;;
        --keep-worktree) KEEP=1; shift ;;
        -h|--help)
            sed -n '2,12p' "$0"; exit 0 ;;
        *) echo "error: unknown argument: $1" >&2; exit 2 ;;
    esac
done

cd "$ROOT"
if [ -z "$TAG" ]; then
    TAG="$(git describe --tags --abbrev=0)"
fi
if ! git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
    echo "error: tag not found locally: $TAG" >&2
    exit 1
fi
if [ "$PUBLISH" = 1 ]; then
    command -v gh >/dev/null 2>&1 || { echo "error: gh not installed" >&2; exit 1; }
    gh api user --jq .login >/dev/null 2>&1 || { echo "error: gh is not authenticated (gh api user failed)" >&2; exit 1; }
fi

ARCH="$(uname -m)"
case "$ARCH" in
    x86_64) ARCH=amd64 ;;
    aarch64) ARCH=arm64 ;;
    *) echo "error: unsupported arch $ARCH" >&2; exit 1 ;;
esac

WT="$(mktemp -d)/moxie-$TAG"
cleanup() {
    if [ "$KEEP" = 1 ]; then
        echo "worktree kept at $WT" >&2
        return
    fi
    git -C "$ROOT" worktree remove --force "$WT" >/dev/null 2>&1 || rm -rf "$WT"
    rmdir "$(dirname "$WT")" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "checking out $TAG into $WT ..." >&2
git worktree add --detach "$WT" "$TAG" >/dev/null

# The release build needs a bootstrap compiler and a populated sysroot; neither
# is tracked for every file. Seed them from the main checkout, then the build
# bakes the runtime with the compiler produced from the tag.
# Bootstrap from the legacy Go compiler: the stage4 binary in the main checkout
# may be newer than the tag's source and reject it. The legacy compiler is the
# bootstrap path the build protocol expects.
if [ -x "$ROOT/legacy/moxie" ]; then
    mkdir -p "$WT/legacy"
    cp "$ROOT/legacy/moxie" "$WT/legacy/moxie"
fi
if [ -d "$ROOT/sysroot" ]; then
    rm -rf "$WT/sysroot"
    cp -a "$ROOT/sysroot" "$WT/sysroot"
fi

echo "building $TAG (linux/$ARCH) ..." >&2
(
    cd "$WT"
    MOXIEROOT="$WT"
    export MOXIEROOT
    export LLVM_GLUE_PATH="$WT/llvm-glue/libmoxie-llvm-glue.so"
    RELEASE_NO_INSTALL=1 ./release.sh
)

TARBALL="/tmp/moxie-$TAG-linux-$ARCH.tar.gz"
if [ ! -f "$TARBALL" ]; then
    echo "error: expected tarball missing: $TARBALL" >&2
    exit 1
fi
SHAFILE="$TARBALL.sha256"
sha256sum "$TARBALL" > "$SHAFILE"
echo "tarball: $TARBALL" >&2
cat "$SHAFILE" >&2

if [ "$PUBLISH" = 0 ]; then
    echo "built only; not published (--no-publish)" >&2
    exit 0
fi

if gh release view "$TAG" --repo "$REPO" >/dev/null 2>&1; then
    echo "release $TAG exists; uploading assets with --clobber" >&2
    gh release upload "$TAG" "$TARBALL" "$SHAFILE" --repo "$REPO" --clobber
else
    TITLE="${GH_TITLE:-Moxie $TAG}"
    gh release create "$TAG" "$TARBALL" "$SHAFILE" \
        --repo "$REPO" \
        --title "$TITLE" \
        --generate-notes
fi

gh release view "$TAG" --repo "$REPO" --json url,assets \
    --jq '.url, (.assets[] | .name + " " + (.size|tostring))'
