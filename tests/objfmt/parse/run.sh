#!/bin/bash
# M1 gate: the parser accepts the raw-shape fixture, and llc agrees the same
# file is valid IR. A development runner: the full gate is every module of a
# build, run inside the build scope.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../../.." && pwd)"
MXC="${MXC:-$ROOT/mxc-llc}"
OUT="${OUT:-${XDG_CACHE_HOME:-$HOME/.cache}/moxie-objfmt}"
mkdir -p "$OUT"

"$MXC" --check "$HERE/all.ll"
llc -O0 -filetype=obj "$HERE/all.ll" -o "$OUT/all-llc.o"
echo "parse: mxc-llc and llc both accept all.ll"
