#!/bin/bash
# The nano-Moxie burn-down in one command.
#
#   scripts/census.sh            print both numbers
#   scripts/census.sh -v         per-file table for the compiler
#   scripts/census.sh -gate      exit 1 unless the compiler's total is zero
#
# Two numbers, both from cmd/mxcore (a token scan, not an AST walk: at the base
# commit the parser cannot hand a tree back through the return protocol without
# losing pointees, and a token scan is exact for these four constructs):
#
#   compiler   _mxc_stage4 alone - the number the old burn-down used
#   closure    the compiler's own files PLUS the files of every package its
#              import closure reaches, measured over each package's own files.
#              Passing a package DIRECTORY to mxcore recurses into its
#              subpackages, so `src/math` would pull `src/math/big` in even when
#              nothing imports it; the file list is resolved here instead.
#
# The gate is the compiler's number; the closure's is the surface that has to be
# rewritten for "the compiler has no dependencies of its own" to be true.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2
export MOXIEROOT="$ROOT"

# CENSUS_COMPILER overrides the compiler used to build the checker. Without it
# the script finds one, in this order:
#
#   1. ./moxie                       the installed self-hosted stage4
#   2. tmp/census/compiler           built here by legacy/moxie, the bootstrap
#
# and if neither can build cmd/mxcore it fails with the build log rather than
# reporting a number from a stale instrument. The gate must run from the tree it
# describes: a census that needs a compiler only one host has is not a gate.
#
# The output names the tree and the compiler, because a count without them is
# not a measurement (the same tree census'd by two different compilers is two
# different surfaces when the compiler is what is being rewritten).
COMPILER="${CENSUS_COMPILER:-$ROOT/moxie}"
OUT="$ROOT/tmp/census"
MXCORE="$OUT/mxcore"
mkdir -p "$OUT" || exit 2

try_build() {
	local c="$1"
	[ -x "$c" ] || return 1
	scripts/moxbox.sh "$c" build -o "$MXCORE" ./cmd/mxcore >"$OUT/build.log" 2>&1 && return 0
	cp "$OUT/build.log" "$OUT/build.$(basename "$c").log" 2>/dev/null
	return 1
}

# A checker built by a compiler that cannot compile this tree is a stale
# instrument: ./moxie in a checkout that has moved on fails on mxutil/SSA. So
# the fallback is a compiler built from the tree itself.
if ! try_build "$COMPILER"; then
	if [ -x "$ROOT/legacy/moxie" ]; then
		echo "census: $COMPILER cannot build cmd/mxcore; bootstrapping one with legacy/moxie" >&2
		COMPILER="$OUT/compiler"
		if [ ! -x "$COMPILER" ] || [ "$ROOT/_mxc_stage4/main.mx" -nt "$COMPILER" ]; then
			"$ROOT/legacy/moxie" build -a -no-main-arena -o "$COMPILER" "$ROOT/_mxc_stage4" \
				>"$OUT/bootstrap.log" 2>&1 || {
				echo "census: bootstrapping a compiler with legacy/moxie failed:" >&2
				tail -5 "$OUT/bootstrap.log" >&2
				exit 2
			}
		fi
		try_build "$COMPILER" || {
			echo "census: the bootstrapped compiler cannot build cmd/mxcore:" >&2
			tail -5 "$OUT/build.log" >&2
			exit 2
		}
	else
		echo "census: no compiler that can build cmd/mxcore (set CENSUS_COMPILER)" >&2
		tail -5 "$OUT/build.log" >&2
		exit 2
	fi
fi

tree="$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo unknown)"
dirty=""
[ -n "$(git -C "$ROOT" status --porcelain --untracked-files=no 2>/dev/null)" ] && dirty="+dirty"
chash="$(sha256sum "$COMPILER" | cut -c1-12)"
echo "tree     $tree$dirty"
echo "compiler $chash  $(basename "$COMPILER")  $COMPILER"

VERBOSE=0
GATE=0
for a in "$@"; do
	case "$a" in
	-v) VERBOSE=1 ;;
	-gate) GATE=1 ;;
	*) echo "usage: scripts/census.sh [-v] [-gate]" >&2; exit 2 ;;
	esac
done

echo "compiler $("$MXCORE" _mxc_stage4 2>/dev/null | grep -E '^TOTAL' | tail -1)"
if [ "$VERBOSE" = 1 ]; then
	"$MXCORE" _mxc_stage4
fi

# Resolve the closure to files, then census exactly those files.
files=$(python3 - "$ROOT" <<'PY'
import os, re, sys
root = sys.argv[1]
def resolve(p):
    return p[len('moxielang.dev/'):] if p.startswith('moxielang.dev/') else p
def dir_for(p):
    q = resolve(p)
    cands = [os.path.join(root, q)]
    if not p.startswith('moxielang.dev/'):
        cands.insert(0, os.path.join(root, 'src', p))
    for c in cands:
        if os.path.isdir(c) and any(f.endswith('.mx') for f in os.listdir(c)):
            return c
    return None
seen, queue = {}, [(os.path.join(root, '_mxc_stage4'), '_mxc_stage4')]
while queue:
    name, d = queue.pop()
    if name in seen: continue
    seen[name] = d
    for f in sorted(x for x in os.listdir(d) if x.endswith('.mx') and not x.endswith('_test.mx')):
        txt = open(os.path.join(d, f)).read()
        paths = []
        for m in re.finditer(r'import\s*\(([^)]*)\)', txt, re.S):
            for line in m.group(1).splitlines():
                mm = re.match(r'\s*(?:[A-Za-z_][A-Za-z0-9_]*\s+)?"([^"]+)"', line)
                if mm: paths.append(mm.group(1))
        for mm in re.finditer(r'^import\s+"([^"]+)"', txt, re.M):
            paths.append(mm.group(1))
        for p in paths:
            if p in seen: continue
            sub = dir_for(p)
            if sub: queue.append((p, sub))
out = []
for name, d in sorted(seen.items()):
    for f in sorted(x for x in os.listdir(d) if x.endswith('.mx') and not x.endswith('_test.mx')):
        out.append(os.path.join(d, f))
print('\n'.join(out))
PY
)
if [ -z "$files" ]; then
	echo "census: closure resolution produced no files" >&2
	exit 2
fi
echo "closure  $("$MXCORE" $(echo "$files" | tr '\n' ' ') 2>/dev/null | grep -E '^TOTAL' | tail -1)"

if [ "$GATE" = 1 ]; then
	"$MXCORE" -gate _mxc_stage4 >/dev/null 2>&1 || exit 1
fi
