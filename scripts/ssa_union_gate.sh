#!/bin/bash
# The SSAInstruction union's proof obligation, as a gate rather than a review.
#
#   scripts/ssa_union_gate.sh
#
# The encoding is `{kind int32; ptr unsafe.Pointer}` (docs/plan-nano-moxie.md
# §3.1): the pointer is the instruction that already exists in the arena, and
# the TAG is the only thing that says which concrete type it points at. That is
# sound exactly when five rules hold, and each is a grep:
#
#   1. only a builder writes `ptr`   (`func new...` or a `toInstr` method)
#   2. only a builder writes `kind`  (the tag is never recomputed from the
#                                     payload)
#   3. the payload pointer is read only by an accessor (`func as...`), which
#      returns it raw and nil unless the tag matches. It must NOT return *T:
#      the payload lives in a sovereign data arena, which the return protocol
#      calls transient, so a *T result deep-copies the instruction - and through
#      its SSAValue operands, the operand graph. Measured: 96 bytes per call,
#      28.8 MB per 300k; 2 GB inside one package's SSA build.
#   4. the payload is never a frame allocation. `unsafe.Pointer` is a BASIC
#      codec kind, so the return protocol copies the pointer word and never
#      follows it: codecEncodeValue writes it raw (isBasicKind), and
#      codecRetStableInner answers true for it without calling retPointeeDies.
#      A payload in the constructor's own frame would dangle silently, so a
#      builder takes its payload from the caller's arena - no `&T{` in a
#      builder's body, and `.ptr =` is exactly `unsafe.Pointer(<ident>)`.
#   5. a cast of an accessor's result names the type the accessor checked -
#      `(*SSAUnOp)(asUnOp(x))` - so the tag test and the cast cannot drift
#      apart.
#
# Run it with the census and the 13 green fixtures as the step's gate.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT" || exit 2

fail=0

report() {
	local what="$1" hits="$2"
	if [ -n "$hits" ]; then
		echo "FAIL $what"
		echo "$hits" | sed 's/^/  /'
		fail=1
	else
		echo "ok   $what"
	fi
}

rules="$(awk '
	function name_of(line) {
		if (line ~ /^func \(/) {
			sub(/^func \([^)]*\)[ \t]*/, "", line)
			sub(/\(.*$/, "", line)
			return line
		}
		sub(/^func[ \t]+/, "", line)
		sub(/\(.*$/, "", line)
		return line
	}
	function isBuilder(n) { return n ~ /^new/ || n == "toInstr" }
	/^func / { fn = name_of($0) }
	$0 ~ /\.ptr[ \t]*=[^=]/ && !isBuilder(fn) {
		printf "1 %s:%d: %s\n", FILENAME, FNR, $0
	}
	$0 ~ /\.kind[ \t]*=[^=]/ && !isBuilder(fn) {
		printf "2 %s:%d: %s\n", FILENAME, FNR, $0
	}
	$0 ~ /\.ptr([^A-Za-z0-9_]|$)/ && !isBuilder(fn) && fn !~ /^as/ {
		printf "3 %s:%d: %s\n", FILENAME, FNR, $0
	}
	$0 ~ /\.ptr[ \t]*=[^=]/ {
		rhs = $0
		sub(/^.*\.ptr[ \t]*=[ \t]*/, "", rhs)
		sub(/[ \t]*$/, "", rhs)
		if (rhs ~ /^unsafe\.Pointer\([A-Za-z_][A-Za-z0-9_]*\)$/) next
		printf "4b %s:%d: payload is not a caller-owned pointer: %s\n", FILENAME, FNR, $0
	}
	match($0, /\(\*SSA[A-Za-z0-9_]+\)\(as[A-Za-z0-9_]+\(/) {
		s = substr($0, RSTART, RLENGTH)
		sub(/^\(\*SSA/, "", s)
		sub(/\).*$/, "", s)
		cast = s
		s = substr($0, RSTART, RLENGTH)
		sub(/^\(\*SSA[A-Za-z0-9_]+\)\(as/, "", s)
		sub(/\($/, "", s)
		if (cast != s) {
			printf "5 %s:%d: cast %s does not match accessor as%s: %s\n", FILENAME, FNR, cast, s, $0
		}
	}
' _mxc_stage4/*.mx)"

# 4a: a function that stores a payload pointer is a builder, and a builder must
# not also be an allocator. newSSAParameter and newSSAGlobal allocate their own
# objects and store no `.ptr`, so they are not builders and are not checked.
framealloc=""
for f in _mxc_stage4/*.mx; do
	ptrfns="$(awk '
		function name_of(line) {
			if (line ~ /^func \(/) {
				sub(/^func \([^)]*\)[ \t]*/, "", line)
				sub(/\(.*$/, "", line)
				return line
			}
			sub(/^func[ \t]+/, "", line)
			sub(/\(.*$/, "", line)
			return line
		}
		/^func / { fn = name_of($0) }
		$0 ~ /\.ptr[ \t]*=[^=]/ { print fn }
	' "$f" | sort -u | tr '\n' ' ')"
	[ -z "$ptrfns" ] && continue
	framealloc="$framealloc$(awk -v fns=" $ptrfns " '
		function name_of(line) {
			if (line ~ /^func \(/) {
				sub(/^func \([^)]*\)[ \t]*/, "", line)
				sub(/\(.*$/, "", line)
				return line
			}
			sub(/^func[ \t]+/, "", line)
			sub(/\(.*$/, "", line)
			return line
		}
		/^func / { fn = name_of($0) }
		index(fns, " " fn " ") == 0 { next }
		$0 ~ /&[A-Za-z_][A-Za-z0-9_]*[ \t]*\{/ {
			printf "4a %s:%d: builder allocates a payload: %s\n", FILENAME, FNR, $0
		}
	' "$f")"
done

report "ptr is written only by builders"    "$(printf '%s\n' "$rules" | grep '^1 ' || true)"
report "kind is written only by builders"   "$(printf '%s\n' "$rules" | grep '^2 ' || true)"
report "ptr is read only by accessors"      "$(printf '%s\n' "$rules" | grep '^3 ' || true)"
report "the payload is never a frame allocation" "$(printf '%s\n%s\n' "$framealloc" "$(printf '%s\n' "$rules" | grep '^4b ')" | sed '/^$/d')"
report "a cast names the accessor's type"   "$(printf '%s\n' "$rules" | grep '^5 ' || true)"

# The header's shape is the codec rule: two BASIC fields, so a return copies the
# header by value and has nothing reference-shaped to follow. A third field (a
# slice, a string, another pointer) would change both the size and what a deep
# copy walks, so the encoding is not allowed to drift.
shape="$(awk '
	/^type SSAInstruction struct \{/ { inb = 1; next }
	inb && /^\}/ { inb = 0; next }
	inb {
		l = $0
		sub(/^[ \t]+/, "", l)
		if (l == "" || l ~ /^\/\//) next
		n++
		f[n] = l
	}
	END {
		if (n != 2 || f[1] !~ /^kind[ \t]+int32$/ || f[2] !~ /^ptr[ \t]+unsafe\.Pointer$/) {
			printf "SSAInstruction is not {kind int32; ptr unsafe.Pointer} (%d field lines)\n", n
			for (i = 1; i <= n; i++) printf "  %s\n", f[i]
		}
	}
' _mxc_stage4/ssa_types.mx)"
report "the header is two basic fields" "$shape"

# setInstrBlock writes the block link through the payload's first word, so every
# union payload must embed the instruction header FIRST. This is the layout
# proof for that write, and it is derived from the toInstr builders themselves:
# every type that builds a union value is checked.
layout="$(awk '
	/^type [A-Za-z_][A-Za-z0-9_]* struct \{/ { cur = $2; inf = 1; next }
	inf && /^\}/ { inf = 0; next }
	inf {
		l = $0
		sub(/^[ \t]+/, "", l)
		if (l == "" || l ~ /^\/\//) next
		if (!(cur in first)) first[cur] = l
		next
	}
	/^func \(v \*[A-Za-z_][A-Za-z0-9_]*\) toInstr\(\) \(out SSAInstruction\)/ {
		t = $0
		sub(/^func \(v \*/, "", t)
		sub(/\).*$/, "", t)
		want[t] = 1
	}
	END {
		n = 0
		for (t in want) {
			n++
			if (first[t] != "ssaRegister" && first[t] != "ssaInstr")
				printf "%s starts with %s\n", t, (first[t] == "" ? "<nothing>" : first[t])
		}
		if (n == 0) printf "no toInstr builders found\n"
	}
' _mxc_stage4/ssa_types.mx)"
report "every payload starts with the header" "$layout"

echo ""
echo "census:"
CENSUS_COMPILER="${CENSUS_COMPILER:-}" bash scripts/census.sh 2>&1 | grep -E '^(tree|compiler|closure)' || exit 2
exit "$fail"
