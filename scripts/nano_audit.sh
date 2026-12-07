#!/bin/sh
# nano_audit - the §3.0 inventory, measured from the source.
#
# Counts the five nano features the compiler's import closure must stop using:
# maps, interfaces, push, literal fixed arrays, and generic parameter lists.
# Prints one row per package and the total, in the shape of the table in
# docs/plan-nano-burndown.md §3.0.
#
#   scripts/nano_audit.sh            # the closure as the plan counts it
#   scripts/nano_audit.sh pkg/types  # one package
#
# The closure is `_mxc_stage4` plus the packages it imports from this tree:
# the nine moxielang.dev/pkg/* that the plan names, and runtime/os/... are
# counted by passing them explicitly (see `--all`).
set -u
cd "$(dirname "$0")/.." || exit 1

# The nine pkg/* packages in the compiler's closure.
PKGS=${*:-"_mxc_stage4 pkg/types pkg/syntax pkg/mxcover pkg/mxutil pkg/mxsrc pkg/typeapi pkg/token pkg/mxregexp pkg/mxexact"}


# code_only drops comment lines before counting: an inventory of what the
# compiler's source USES must not be inflated by prose that mentions the
# construct. Only whole-line comments are dropped, so a trailing comment on a
# code line still counts its code; that errs towards over-counting, which is
# the safe direction for a burndown.
code_only() { grep -rh --include=*.mx -e '' "$@" 2>/dev/null | grep -vE '^[[:space:]]*//'; }

# A map TYPE, not the text "map[" inside a string literal: the type-name
# renderers emit `"map[" | ... | "]"`, and counting the text over-reported by
# four at the end of the map phase.
count_maps() { code_only "$@" | grep -v '"map\[' | grep -o "map\[" | wc -l; }
count_push() { code_only "$@" | grep -o "push(" | wc -l; }
# An ARRAY TYPE, not an index expression. The old pattern was `\[[0-9]+\]`,
# which counts every `x[0]` in the tree: 587 reported against 4 real array-type
# declarations in the closure (measured 2026-11-26). An array type's `[` follows
# whitespace, `(`, `,`, `*`, `]` or the start of a line - never an identifier,
# `)` or `]` - and is followed by an element type.
count_arrays() { code_only "$@" | grep -oE "(^|[[:space:](,*])[[]([0-9]+)[]][A-Za-z_*([]" | wc -l; }
count_ifaces() {
	# A declaration is a line that names a type and the interface keyword:
	# `type X interface {`, `X interface {` (inside a type block) and the
	# alias form `X = interface{ ... }`.
	grep -rhE "(^|[[:space:]])[A-Za-z_][A-Za-z0-9_]* (= )?interface[[:space:]]*\{" --include=*.mx "$@" 2>/dev/null \
		| grep -vE "^[[:space:]]*//" | wc -l
}
count_generics() {
	# A generic declaration carries a bracketed type-parameter list right
	# after the function or type name: `func F[T ...]`, `type T[P ...]`.
	grep -rhE "^(func|type) [A-Za-z_][A-Za-z0-9_]*\[" --include=*.mx "$@" 2>/dev/null | wc -l
}

printf '%-34s %6s %11s %6s %13s %9s\n' package maps interfaces push arrays generics
tm=0; ti=0; tp=0; ta=0; tg=0
for p in $PKGS; do
	[ -d "$p" ] || continue
	m=$(count_maps "$p"); i=$(count_ifaces "$p"); u=$(count_push "$p"); a=$(count_arrays "$p"); g=$(count_generics "$p")
	tm=$((tm + m)); ti=$((ti + i)); tp=$((tp + u)); ta=$((ta + a)); tg=$((tg + g))
	printf '%-34s %6s %11s %6s %13s %9s\n' "$p" "$m" "$i" "$u" "$a" "$g"
done
printf '%-34s %6s %11s %6s %13s %9s\n' TOTAL "$tm" "$ti" "$tp" "$ta" "$tg"
