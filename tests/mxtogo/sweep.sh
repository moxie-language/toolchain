#!/bin/bash
# Emit and build every stdlib package through the transpiler.
#
#   tests/mxtogo/sweep.sh            all packages under the snapshot's src/ and pkg/
#
# Each package gets a blank import in a generated main, is emitted with -all so
# the emitter does not restrict itself to the runtime whitelist, and must build
# with the Go toolchain. Packages that declare package main are skipped: Go
# cannot import them.
set -u

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MTO=${MTO:-$HOME/mxc-builds/mxtogo}
SWEEP_GOOS=${SWEEP_GOOS:-linux}
SWEEP_GOARCH=${SWEEP_GOARCH:-amd64}
SNAPSHOT=${MOXIE_SNAPSHOT:-$HOME/mxc-builds/moxie-snapshot-2026-12-22b}
WORK=${SWEEP_WORK:-$HOME/mxc-builds/mxtogo-sweep}
if [ ! -d "$SNAPSHOT/src" ]; then
    echo "sweep: stdlib snapshot missing at $SNAPSHOT" >&2
    exit 2
fi
rm -rf "$WORK"
mkdir -p "$WORK"

pass=0
fail=0
failed=()

for dir in $(find "$SNAPSHOT/src" "$SNAPSHOT/pkg" -name '*.mx' -printf '%h\n' 2>/dev/null | sort -u); do
    rel=${dir#"$SNAPSHOT"/}
    case "$rel" in
    src/*) imp=${rel#src/} ;;
    pkg/*) imp=moxielang.dev/pkg/${rel#pkg/} ;;
    *) continue ;;
    esac
    if grep -l '^package main' "$dir"/*.mx >/dev/null 2>&1; then
        continue
    fi
    case "$imp" in
    x/*|web/*|golang.org/*|*/internal/*|builtin|unsafe|syscall/js) continue ;;
    # Go's internal rule forbids the generated main (at module root) from
    # importing these, regardless of whether the source transpiles.
    internal/*|*/internal/*|*/internal|net/http/internal) continue ;;
    esac
    # Moxie has no blank imports. Reference one exported top-level FUNCTION,
    # VAR or CONST so the import is used and the package graph loads. Types are
    # not used: a generic type or a constraint interface cannot be named without
    # instantiation, and those failures say nothing about the transpiler.
    kind= name=
    for f in "$dir"/*.mx; do
        case "$f" in
        *_test.mx) continue ;;
        esac
        while read -r kw nm; do
            # A generic declaration cannot be named without instantiation.
            case "$nm" in
            *"["*) continue ;;
            esac
            if grep -qE "^(func|var|const) ${nm}\\[" "$f" 2>/dev/null; then
                continue
            fi
            kind=$kw
            name=$nm
            break
        done < <(grep -oE '^(func|var|const) [A-Z][A-Za-z0-9_]*' "$f" 2>/dev/null)
        [ -n "$name" ] && break
    done
    if [ -z "$name" ]; then
        continue
    fi
    pkgname=$(grep -m1 -oE '^package [A-Za-z0-9_]+' "$dir"/*.mx | head -1 | awk '{print $2}')
    if [ -z "$pkgname" ]; then
        continue
    fi
    outid=$(printf '%s' "$imp" | tr '/' '_')
    out=$WORK/$outid
    mkdir -p "$out"
    # Moxie's package-scope declaration form is a bare binding: `Name = Expr`.
    # `var` is a function-scope keyword.
    use="sweepref = ${pkgname}.${name}"
    printf 'package main\n\nimport "%s"\n\n%s\n\nfunc main() {\n\tselect {\n\tcase <-shutdown:\n\t\treturn\n\tdefault:\n\t}\n}\n' "$imp" "$use" >"$out/main.mx"
    if ! MOXIEROOT=$SNAPSHOT MOXIEPATH=$ROOT/tests/mxtogo/moxiepath "$MTO" emit -all \
        -goos="${SWEEP_GOOS:-linux}" -goarch="${SWEEP_GOARCH:-amd64}" \
        -o "$out/mod" "$out" >"$out/emit.log" 2>&1; then
        fail=$((fail + 1))
        failed+=("$imp (emit)")
        continue
    fi
    if ! (cd "$out/mod" && GOOS="$SWEEP_GOOS" GOARCH="$SWEEP_GOARCH" "$ROOT/scripts/moxbox.sh" go build -o /dev/null . >"$out/build.log" 2>&1); then
        fail=$((fail + 1))
        failed+=("$imp (build)")
        continue
    fi
    pass=$((pass + 1))
done

echo "sweep pass $pass fail $fail"
for f in "${failed[@]:-}"; do
    [ -n "$f" ] && echo "  FAIL $f"
done
