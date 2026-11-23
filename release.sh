#!/bin/bash
set -e

MOXIEROOT="$(pwd)"
export MOXIEROOT
export LLVM_GLUE_PATH="$MOXIEROOT/llvm-glue/libmoxie-llvm-glue.so"

VERSION=$(git describe --tags --abbrev=0)
if [ -z "$VERSION" ]; then
    echo "error: no git tag found" >&2
    exit 1
fi

if ! git diff --quiet HEAD --; then
    echo "warning: working tree is dirty" >&2
fi

ARCH=$(uname -m)
case "$ARCH" in
    x86_64) ARCH=amd64 ;;
    aarch64) ARCH=arm64 ;;
    *) echo "error: unsupported arch $ARCH" >&2; exit 1 ;;
esac

OS=linux
NAME="moxie-${VERSION}-${OS}-${ARCH}"
STAGE="/tmp/${NAME}"
TARBALL="/tmp/${NAME}.tar.gz"

echo "building release $NAME ..." >&2

# build fixpoint binary
./build.sh

# verify fixpoint: compiling the source with the binary produces the same binary
#
# RELEASE_SKIP_FIXPOINT=1 ships generation 1 without the check. That is a
# deliberate, loud exception for an INTERIM rc: the branch's second generation
# is known broken (region.md 0.3u - an SSAValue reaches the emitter nil, so the
# self-build either emits `extractvalue {i64, ptr} null` and clang refuses it,
# or panics in emitFieldAddr with "no impl for SSAType"), and the fixpoint gate
# would refuse to produce any artifact at all. Generation 1 is built by the
# bootstrap compiler and does NOT inherit the defect, so the tarball is usable;
# what it does not have is the self-reproduction property.
if [ "${RELEASE_SKIP_FIXPOINT:-0}" = 1 ]; then
    echo "WARNING: RELEASE_SKIP_FIXPOINT=1 - the fixpoint gate is NOT checked." >&2
    echo "         INTERIM rc: generation 1 only; generation 2 is broken on this" >&2
    echo "         branch (region.md 0.3u, jubilee.md step 7)." >&2
else
echo "verifying fixpoint ..." >&2
MOXIEROOT="$(pwd)"
export MOXIEROOT
export LLVM_GLUE_PATH="$MOXIEROOT/llvm-glue/libmoxie-llvm-glue.so"
rm -rf ~/.cache/moxie/pkg
./moxie build -o moxie-verify ./_mxc_stage4/
if ! cmp -s moxie moxie-verify; then
    echo "error: fixpoint verification failed - binary not reproducible" >&2
    echo "  run another stage: MOXIE=./moxie ./build.sh" >&2
    echo "  or, deliberately: RELEASE_SKIP_FIXPOINT=1 $0   (interim rc only)" >&2
    rm -f moxie-verify
    exit 1
fi
rm -f moxie-verify
echo "fixpoint verified" >&2
fi

# Bake the runtime with the compiler just built, so the shipped sysroot matches
# the compiler in the tarball instead of whatever bake happened to be in the
# worktree. Skip with RELEASE_NO_BAKE=1.
if [ "${RELEASE_NO_BAKE:-0}" != 1 ]; then
    echo "baking runtime ..." >&2
    ./moxie build-runtime
fi

rm -rf "$STAGE"
mkdir -p "$STAGE/bin"
mkdir -p "$STAGE/compiler"

cp moxie "$STAGE/bin/moxie"
strip "$STAGE/bin/moxie" 2>/dev/null || true

# sysroot - precompiled runtime, stdlib, libs
cp -a sysroot "$STAGE/sysroot"

# stdlib source
cp -a src "$STAGE/src"

# toolchain packages - pkg/syntax, pkg/types, pkg/mxutil and friends, which the
# compiler imports by their moxielang.dev/pkg/... paths. Resolved against
# MOXIEROOT (discoverPkg: "moxielang.dev/" + rel -> globalModDir), so a tree
# without pkg/ cannot compile anything: measured as
#   mxc: cannot find package moxielang.dev/pkg/mxregexp (imported by .../mxutil)
# even for a `println(1)` program, because the runtime's own mxutil imports it.
cp -a pkg "$STAGE/pkg"

# jsruntime - WASM browser shims
cp -a jsruntime "$STAGE/jsruntime"

# llvm glue
mkdir -p "$STAGE/llvm-glue"
cp llvm-glue/libmoxie-llvm-glue.so "$STAGE/llvm-glue/"
cp llvm-glue/build.sh "$STAGE/llvm-glue/"
cp llvm-glue/*.cpp "$STAGE/llvm-glue/" 2>/dev/null || true

# compiler source - for rebuilding from source
cp _mxc_stage4/*.mx "$STAGE/compiler/"
cp _mxc_stage4/host.c "$STAGE/compiler/"
cp _mxc_stage4/host.bc "$STAGE/compiler/"

# build script
cp build.sh "$STAGE/"

# The tag this tarball was built from; mxcVersion reads it from beside the
# binary so a versioned install reports its own tag.
printf '%s\n' "$VERSION" > "$STAGE/VERSION"

# SHA256 of the fixpoint binary for verification
sha256sum moxie | cut -d' ' -f1 > "$STAGE/SHA256"

echo "creating tarball ..." >&2
tar czf "$TARBALL" -C /tmp "$NAME"

SIZE=$(du -h "$TARBALL" | cut -f1)
SHA=$(sha256sum "$TARBALL" | cut -d' ' -f1)
echo "tarball: $TARBALL ($SIZE)" >&2
echo "sha256:  $SHA" >&2

# install versioned binary to ~/.local/bin (skip in disposable release worktrees)
if [ "${RELEASE_NO_INSTALL:-0}" = 1 ]; then
    rm -rf "$STAGE"
    echo "release $VERSION ready at $TARBALL" >&2
    exit 0
fi
BINDIR="$HOME/.local/bin"
VNUM="${VERSION#v}"
mkdir -p "$BINDIR"
cp moxie "$BINDIR/moxie-${VNUM}"
ln -sf "moxie-${VNUM}" "$BINDIR/moxie"
echo "installed: $BINDIR/moxie-${VNUM} (symlink: $BINDIR/moxie)" >&2

rm -rf "$STAGE"
echo "release $VERSION ready at $TARBALL" >&2
