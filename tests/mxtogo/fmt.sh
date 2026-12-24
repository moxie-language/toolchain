#!/bin/bash
# moxiefmt gate: format a package, emit before and after, and require the two
# generated Go programs to be the same program.
#
#   tests/mxtogo/fmt.sh [package-dir...]
#
# The comparison is on the emitted Go with all whitespace removed and a trailing
# comma before a closing brace or bracket dropped: the emitter's layout follows
# the source (a literal written across lines gets a trailing comma, a collapsed
# one does not), and neither is part of the program. Anything else that differs
# is the formatter changing meaning and the run fails.
#
# Why the emitted Go: it is a function of the AST, so equal output means the
# formatter produced the same tree. Comparing the formatted source to the
# original would only say the text changed, which it is supposed to.
set -u

root=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
FMT=${FMT:-$HOME/mxc-builds/moxiefmt-bin}
# The work tree lives inside the module on purpose: the loader derives the module
# directory from the emitting package's location, so a copy under $HOME resolves
# `moxielang.dev/...` imports against whatever tree it finds there instead of this
# one. Inside the module the copy's dependencies are the tree under test.
WORK=${WORK:-$root/.fmt-gate}
pkglist=${MOXIEPATH:-$root/tests/mxtogo/moxiepath}

if [ ! -x "$MTO" ]; then echo "fmt: no transpiler at $MTO" >&2; exit 2; fi
if [ ! -x "$FMT" ]; then echo "fmt: no formatter at $FMT" >&2; exit 2; fi

pkgs=("$@")
if [ ${#pkgs[@]} -eq 0 ]; then
    pkgs=(pkg/token src/bytes src/io src/fmt src/unicode src/net)
fi

mkdir -p "$WORK"
fails=0
for pkg in "${pkgs[@]}"; do
    name=$(echo "$pkg" | tr '/' '_')
    d="$WORK/$name"
    rm -rf "$d"
    mkdir -p "$d"
    if ! cp -r "$root/$pkg" "$d/p" 2>/dev/null; then
        echo "FAIL $pkg (cannot copy)"
        fails=$((fails + 1))
        continue
    fi
    shopt -s nullglob
    files=("$d"/p/*.mx)
    shopt -u nullglob
    if [ ${#files[@]} -eq 0 ]; then
        echo "skip $pkg (no .mx files at the top level)"
        continue
    fi
    if ! MOXIEROOT=$root timeout 900 "$MTO" emit -o "$d/o1" "$d/p" >"$d/emit1.log" 2>&1; then
        # A package that cannot be emitted on its own says nothing about the
        # formatter, so it is skipped rather than counted as a failure.
        echo "skip $pkg (cannot emit standalone: $(head -1 "$d/emit1.log"))"
        continue
    fi
    fmtbad=0
    for f in "$d"/p/*.mx; do
        if ! "$FMT" -w "$f"; then
            echo "FAIL $pkg (format $(basename "$f"))"
            fmtbad=$((fmtbad + 1))
        fi
    done
    if [ "$fmtbad" -ne 0 ]; then
        fails=$((fails + 1))
        continue
    fi
    if ! MOXIEROOT=$root timeout 900 "$MTO" emit -o "$d/o2" "$d/p" >"$d/emit2.log" 2>&1; then
        echo "FAIL $pkg (emit after: $(head -1 "$d/emit2.log"))"
        fails=$((fails + 1))
        continue
    fi
    bad=0
    for f in "$d"/o1/*.go; do
        [ -f "$f" ] || continue
        n=$(basename "$f")
        # Whitespace and statement separators go: the emitter writes `;` between
        # statements it puts on one line and a newline when the source had them
        # on separate lines, and both are the same program.
        a=$(tr -d '[:space:];' <"$f" | sed 's/,}/}/g;s/,]/]/g;s/,)/)/g')
        b=$(tr -d '[:space:];' <"$d/o2/$n" 2>/dev/null | sed 's/,}/}/g;s/,]/]/g;s/,)/)/g')
        if [ "$a" != "$b" ]; then
            bad=$((bad + 1))
            echo "  differs: $n"
        fi
    done
    if [ "$bad" -ne 0 ]; then
        echo "FAIL $pkg ($bad file(s) changed meaning)"
        fails=$((fails + 1))
    else
        echo "pass $pkg"
    fi
done

echo "fmt gate: $fails package(s) failed"
[ "$fails" -eq 0 ]
