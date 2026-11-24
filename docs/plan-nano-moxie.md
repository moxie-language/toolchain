# nano-Moxie — the stage4 rewrite plan

Status: M1, M1.6, M1.5 and M2 complete; M3 started (one of the compiler's four
interface sites converted); M0 in flight on the workhorse build host - s3 is
still emitting, see §8. Revised 2026-11-23 with the dependency closure: the
compiler's own source is no longer the whole target.

**Read this together with `plan-nano-burndown.md` §3.0 (2026-11-24).** The
baselines in §1 below are from the `nano-moxie` branch at `287accaf`/`9fe81ac1`
(15 min self-build legacy-built, 6 h 07 min stage4-built). The mainline tree has
moved a long way since: at `bd94d137` a COLD self-build is 159 s, the fixpoint
`s2 == s3` is byte-identical at 6,409,096 bytes, and a stage4-built generation
takes under 260 s - so the loop this plan describes is now cheap enough to run
per file, and `plan-nano-burndown.md` §3.0 carries the measured inventory (409
maps, 19 interfaces, 699 `push`, 618 fixed arrays, 4 generics in the compiler's
closure) and the order. The design sections here (§3's SSAInstruction and
SSAValue tagged-struct decisions, §4 burn-down, §5 core checker) are still the
design of record for the work.

## 0. Premise

nano-Moxie is the core: structs, tagged unions, slices and buffers, pointers,
integers and floats, functions and function values, arenas,
channels/spawn/select. No generics, no interfaces, no maps, no fixed arrays.
Everything else is surface sugar, lowered by the staged rewriter.

Two consequences of the core that the first revision left implicit:

- **Slices do not resize.** A core slice is a view with a fixed capacity; a
  grow is a new buffer, a copy, and the old one marked dead. The user-side
  language keeps Go-like `push`; the core does not.
- **The compiler has no dependencies of its own.** "Written in nano-Moxie"
  applies to every package in `_mxc_stage4`'s import closure, not only to
  `_mxc_stage4`. The closure is part of the target and is measured in §3.

The goal is a stage4 written in that core, building under the legacy bootstrap
at every step, that can then be pruned to it.

## 1. Starting point

`287accaf` is the recorded fixpoint ("emit interface-key map ops (fix nil SSA
operand at fixpoint)"), `s2 == s3 == 2d6101b2…`. The branch `nano-moxie` is
based there; the checker, the M0 driver and the notes sit on top.

Recorded baseline, from `9fe81ac1`:

| fact | recorded |
| --- | --- |
| stage4 source | 49,657 lines / 26 files (measured here: 48,592 lines / 25 `.mx` files + `host.c`) |
| self-build, legacy-built compiler | ~15 min |
| self-build, stage4-built compiler | 6 h 07 min (24.6× slower) |
| fixpoint RSS | ~457 MB |
| interface sites | 3 IR interfaces, 45 `copySSA*`, 251 call sites |
| map sites | 367 (text count; 351 code sites, §4) |
| channels / select / spawn | 45 / 66 / 15 |
| defer / closures | 28 / 24 |

M0 status (workhorse, tip `40cf97c0`): `s1` 129 s, `s2` 8,063 s / 1G box peak,
and `s3` had been emitting for **5 h 54 m at nf=766 of main's 1,352 functions**,
906 MB of the 2G box, ~25 s/function and flat. There is no failing signature and
no divergence: the stage4-built compiler is simply ~3x slower per function than
the compiler that built it, which is the 24.6x slowdown of §9.1 arriving at
self-host scale. s3's ETA is hours, not minutes, so M0 cannot be concluded in
this session; a watcher holds `tmux wait-for m0done3` and will report
sha256(s2) == sha256(s3) or the failure. The runtime bake is excluded (see
§9.1).

## 2. The loop

- **Fast step (minutes):** legacy compiles stage4; that stage4 compiles the
  corpus and the differential tests.
- **Slow gate (hours):** the stage4-built self-build, `s2 == s3`. Run at
  milestones only, on workhorse, never blocking the fast loop.
- Every step is one commit, one feature, one measurement. A step that breaks
  the legacy build is reverted, not fixed forward.
- One compiler invocation at a time. Heavy runs go to workhorse
  (`ssh root@workhorse`, checkout `/root/nano-moxie`); the laptop runs the
  checker, the corpus and the reads.

## 3. The dependency surface — used declarations, not whole packages

Stage4 has no dependencies of its own, but the target is **only what is
actually used**, and what those used things depend on. A package that stage4
touches for one helper does not enter the rewrite whole: the helper is rewritten
or inlined, and the package leaves the surface.

The first estimate resolved `moxielang.dev/pkg/*` wrongly and counted only
`src/*` edges; the corrected import closure of `_mxc_stage4` was **47 packages,
420 non-test `.mx` files, 143,719 lines**. Two edge cuts (§3.1) took it to
**41 packages, 370 files, 121,411 lines** — 2.5× the compiler. That is the
ceiling, not the work list. Measure it over the closure packages' own files:
passing a package directory to `mxcore` recurses into its subpackages, so
`src/math` pulls in `src/math/big` and for a while the census said the cut had
not happened.

### The ceiling

| construct | compiler | import closure | total |
| --- | ---: | ---: | ---: |
| type parameters | 0 | 0 | 0 |
| interfaces | 3 | 67 | 70 |
| maps | 351 | 45 | 396 |
| fixed arrays | 2 | 110 | 112 |
| **total** | **356** | **222** | **578** |

Largest contributors outside the compiler: `src/runtime` 70 (66 arrays),
`src/syscall` 35, `pkg/types` 30 (24 maps), `src/io` 22 (all interfaces),
`src/time` 16, `src/io/fs` 13, `src/math` 10, `pkg/mxutil` 8, `pkg/syntax` 7,
`src/os` 6, `src/errors` 5.

The generics number is the cut edge's payoff: 80 of the old 110 were
`src/slices`, reached only through `math/big`, and `math/big` reached the
compiler only through the constant folder. `fmt`, `math/rand`, `unicode`,
`bytes`, `iter` and `slices` left with it.

### What is actually used

The compiler links with `ld.lld --gc-sections`, so the final binary's symbol
table is the reachable function set, not the package list. With the dot imports
gone every symbol maps to a declaration by name (generic instantiations
collapsed, `$invoke`/`$typeassert` stripped):

| package | declared | linked | lines | linked lines |
| --- | ---: | ---: | ---: | ---: |
| `main` (the compiler) | 1,352 | 1,295 | 46,910 | 46,142 |
| `runtime` | 1,036 | 539 | 17,725 | 11,502 |
| `math/big` | 343 | 328 | 8,830 | 8,672 |
| `time` | 233 | 190 | 5,038 | 4,416 |
| `pkg/syntax` | 181 | 176 | 4,261 | 4,225 |
| `strconv` | 111 | 81 | 4,939 | 3,720 |
| `pkg/types` | 218 | 205 | 3,488 | 3,302 |
| `syscall` | 726 | 240 | 7,909 | 2,135 |
| `os` | 238 | 158 | 2,510 | 1,695 |
| `bytes` | 153 | 80 | 2,872 | 1,424 |
| `fmt` | 81 | 67 | 1,585 | 1,422 |
| `math/rand` | 65 | 62 | 1,026 | 991 |
| `pkg/mxutil` | 67 | 45 | 823 | 576 |
| `io` | 59 | 43 | 724 | 544 |
| `pkg/mxregexp` | 20 | 20 | 502 | 502 |
| `io/fs` | 42 | 37 | 588 | 460 |
| `unicode` | 536 | 26 | 3,797 | 313 |
| `math` | 125 | 22 | 3,818 | 241 |

A method-name match counts every declaration with that name, so the table is an
upper bound, and two effects pull it in opposite directions:

- **Interface dispatch inflates it.** `math/rand` and `fmt` are linked only
  through `math/big`'s method tables and `String` methods; removing interfaces
  (M3) drops those methods and the packages behind them. `--gc-sections`
  cannot delete a method an itab keeps alive.
- **Inlining deflates it.** A body inlined into a reachable caller has no
  symbol; its sites are counted in the caller, not here.

What it settles: `pkg/types` and `pkg/syntax` are almost entirely used (205/218
and 176/181 functions), so they are rewritten, not sampled. `math/big` is
328/343 — the constant folder genuinely exercises nearly all of it, which is
exactly why the cheap move is to remove the *edge* (25 call sites in one file),
not to rewrite the package. `syscall` (27% of lines) and `unicode` (8%) are the
places where only a used subset matters.

### The two edges, cut (M1.5, 2026-11-23)

| edge | was | now |
| --- | --- | --- |
| `pkg/types` → `math/big` | 25 call sites in `tc_const.mx` | `pkg/mxexact`, 1,096 lines, no imports but `math/bits` and `unsafe` |
| `pkg/syntax`/`pkg/types` → `bytes` | `Buffer`, `HasPrefix`, `LastIndexByte` | in-package `strbuf` and two parser helpers |

`pkg/mxexact` is exact integer and rational arithmetic written in the core
language - limb slices, sign-magnitude, two's complement bitwise ops, binary
gcd, and a float64 conversion rounded once at the target precision. It is not a
port of `math/big`: the folder needs add, sub, mul, quo, rem, and/or/xor/andnot,
shifts, compare, decimal and hex parse/format, and rationals from decimal text
and from float64. Go's semantics are what it reproduces, because the folder is
what decides whether `0.1+0.2 == 0.3` is true and whether `2.5 > 1<<129` is
false.

Verification is the fixture `tests/regressions/should_compile/exact_arith.mx`:
545 vectors whose expected values came from Go's `math/big`, plus the folding
cases the old code's comments name. The differential run was 0 differences; the
fixture holds a curated subset of those vectors permanently.

M2 took the type parameters out of the surface, and the gate is met: **0
tparam** across the closure. In order: the compiler's one generic
(`mergeAllocs`, now keyed by SSAValue so one function serves both maps); the ten
`[]byte`-constrained functions in `time` and `bytealg`; `strconv`'s two-width
`bsearch`; `mxutil`'s four generic slice helpers, whose `Ensure` alone had 1,179
call sites reserving capacity the next `push` reserved again; `array.Array[T]`
as a non-generic `View` whose `Ptr` returns the raw pointer the caller casts
(thirteen call sites in the runtime, asn1 and the map group); and the two
compiler-implemented markers `abi.Escape` and `runtime.AddCleanup`.

One consequence worth recording: a source edit in `src/runtime`, `src/array` or
`src/internal/abi` is compiled and checked by every build that includes the
runtime package (which is every compiler build - `main.mx` compiles the runtime
from source when the app closure contains it), but a *user program* links
`sysroot/runtime_go.bc` and would keep the old runtime until the bake is
regenerated. The bake is the artifact to refresh once the runtime's own emission
is fast enough (§9.1); it is not a blocker for the source census.

Two defects surfaced while building the fixture, neither of them the folder's:

1. `r[i], c2 := bits.Add64(...)` compiles and silently drops the indexed store.
   `var c2 uint64; r[i], c2 = ...` is correct. This is a compiler defect that
   produces wrong arithmetic with no diagnostic, and it belongs in the
   restrictions suite until it is fixed.
2. A stage4 compiler built by an earlier stage4 (a legacy-built one) emitted
   `sext {slice,bool} to i64` for the combined fixture and refused the object,
   while the legacy-built compiler from the same source compiled and ran it.
   That is the s1 != s2 settling the bootstrap chain already has; the fixture is
   green under every generation from s2 on.

### SSAInstruction: the encoding decision (measured 2026-11-23)

`SSAInstruction` is the next compiler interface after `SSAMember`. It is not four
variants: **36 concrete kinds** embed the instruction header (counted from the
`toInstr` builders, one per kind; the first draft said 37), and their payloads
are heterogeneous, so the union cannot repeat SSAMember's "one field per variant"
shape. The sizes, printed by a temporary probe through `unsafe.Sizeof` (the only
thing that knows the layout):

| kind | bytes | | kind | bytes |
| --- | ---: | --- | --- | ---: |
| `SSASelect` | **144** | | `SSAMakeEdge` | 120 |
| `SSAInvoke` | 128 | | `SSASlice` | 120 |
| `SSAPhi`, `SSACall`, `SSABinOp`, `SSAMakeSlice` | 104 | | `SSARange`, `SSAChangeType`, `SSAConvert`, `SSAMakeMap`, `SSATypeDesc`, `SSARootLoad` | 72 |
| `SSAMakeClosure`, `SSAIndexAddr`, `SSALookup`, `SSATypeAssert` | 96 | | `SSAAlloc`, `SSAUnOp`, `SSAMakeInterface`, `SSAMakeChan` | 88 |
| `SSAFieldAddr`, `SSANext`, `SSAExtract` | 80 | | `SSAConstMemCpy`, `SSADefer`, `SSAMapUpdate` | 64 |
| `SSASend`, `SSAStore` | 48 | | `SSAReturn` | 40 |
| `SSAJump`, `SSAPanic` | 32 | | `SSAIf` | 24 |
| `SSACoverHit` | 16 | | `SSARunDefers` | 8 |

Headers: `ssaInstr` 8, `ssaRegister` (the value/register header every instruction
embeds) 56. `SSAMember` in its current shape is 40.

Three encodings were considered:

- **(a) tag + one pointer, 16 bytes** - the pointer is the instruction that
  already exists in the arena, so no new allocation and no copy. Chosen.
- **(b) a union primitive** - overlapping fields. Clean, but it is a language
  addition in a feature-removal phase, and the core has no unions.
- **(c) a bounded byte blob** - 152 bytes inline (tag + the largest payload) for
  every instruction, ten times the interface it replaces, and the blob is
  fragile exactly where instructions are not: a slice field at a fixed offset.

**Decision: (a).** `SSAInstruction` becomes `{kind int32; ptr unsafe.Pointer}`,
16 bytes, the same size as the interface pair it replaces. The proof obligation
at each cast site is the *tag*, and the tag is the proof because of five
rules that are text-enforceable (scripts/ssa_union_gate.sh runs all of them):

1. Only the constructors write `ptr`, and each writes one kind's pointer with
   that kind's tag - `grep -n '\.ptr =' _mxc_stage4 | grep -v 'func new'` must
   be empty.
2. No site casts `ptr` directly: every read goes through `asBinOp`, `asCall`,
   ... which return nil unless the tag matches - `grep -n 'unsafe.Pointer.*ptr'
   _mxc_stage4` outside the accessors must be empty.
3. The tag is never recomputed from the payload; a kind with two tag values is a
   separate constructor.
4. The payload is never a frame allocation (§ "What the return protocol does").
5. A cast of an accessor's result names the type the accessor checked -
   `(*SSAUnOp)(asUnOp(x))` - so the tag test and the cast cannot drift apart.
   The accessor returns `unsafe.Pointer`, not `*T`, for the measured reason
   below.

#### What the return protocol does with `{kind, ptr}`

Read out of `src/runtime/codec.mx`, because the answer decides the union's whole
lifetime rule. `unsafe.Pointer` is a **basic** kind in both halves of the
protocol:

- `codecEncodeValue` answers `isBasicKind(k)` first and writes `typ.Size()` raw
  bytes (`codecWriteRaw`). An `unsafe.Pointer` field is eight bytes on the wire;
  the descriptor carries no element type and nothing walks it.
- `codecRetStableInner` has arms for `KindPointer`, `Bytes`, `Slice`,
  `Interface`, `Struct` and `Array`. `KindUnsafePointer` is not one of them, so
  it falls through to `return isBasicKind(...)` - **true**. A struct whose only
  reference-shaped field is an unsafe pointer is declared *stable*: the return is
  ALIASED, the 16-byte header is copied by value and `retPointeeDies` never runs
  for it, because only the pointer/interface/struct/array arms call it.

**The deep copy copies the pointer, never the pointee it cannot type.** It does
so on the fast path without a graph walk, and on the slow path it still writes
the eight bytes raw and reads them back unchanged - the address is never
relocated. So the union is sound only while the pointee already lives somewhere
the return does not release:

- the payload is allocated in the arena the builder owns (`fb`/`fn`), never in a
  constructor's frame;
- the header is copied by value and lands in arena-backed storage at its first
  store (`Instrs` is an arena slice, `push` copies the header into it);
- the codec never follows `ptr`, and no code may depend on it doing so.

The failing shape is therefore the A1 shape one level up: a builder that returns
a header whose pointer names its own frame's memory. `toInstr` is a method that
takes its receiver - the caller's arena allocation - and writes only the tag and
the pointer; the fourth rule above is `unsafe.Pointer(&` absent from every
builder and `.ptr = unsafe.Pointer(<ident>)` as the only payload store.

#### The accessor must return the raw pointer, not `*T` (measured)

The first conversion had `asAlloc(i) (x *SSAAlloc)` and a caller-side no-op: the
accessor returned the payload typed, and that return is a pointer-bearing
result. The payload lives in the builder's **sovereign data arena**, and the
return protocol classifies every pointer into a sovereign data arena as
transient (`codec.mx`, `codecIsStableArenaAddr`: `if sovInSovereignDataArena(p)
{ return false }`), so `codecRetStableInner` answers false and the emitter
deep-copies the pointee - the instruction, and through its `SSAValue` operands
the operand graph. The compiler then died two ways on the same input: SIGSEGV
once, and a 2 GB cgroup OOM the next time (anon-rss 2,092,756 kB), inside the
first package's SSA build.

Measured on a 24-byte node with one interface field, 300k calls:
**96 bytes per call** (28.8 MB total) for the `*T` accessor, **0 bytes** for the
same accessor returning `unsafe.Pointer` and a caller-side
`(*Node)(asRaw(u))` cast.

So the accessors return `unsafe.Pointer` - a BASIC codec kind, copied as one
word and never followed - and the caller casts under the tag the accessor just
checked: `(*SSAUnOp)(asUnOp(instr))`. That is rule 5 in the gate: the cast names
the type the accessor checked, so the tag test and the cast cannot drift apart.
This is the same trap `SSAValue` will meet (§ every accessor), and it is why
"return a pointer" is not a neutral act in this compiler. It also sets up the
boundary rule (§3, mechanism 3): the same opaque pointer that must not be
deep-copied *within* a domain must not cross out of one at all.

`SSAMember` stays as it is: four variants fit inline in 40 bytes and a pointer
would add an indirection for nothing. The rule is payload count, not symmetry.

### SSAValue: the last interface (design, measured 2026-11-23)

The compiler's last interface, and the largest conversion of the three even
though the union is the smallest. `SSAValue` has five methods (`SSAName`,
`String`, `SSAType`, `SSAParent`, `SSAPos`) and the same `{kind int32; ptr
unsafe.Pointer}` shape as `SSAInstruction`: sixteen bytes, two basic fields, one
raw word at the codec. The kinds are eight constants - a zero value and seven
classes, not forty-two types - because every register instruction shares
`ssaRegister`'s method set:

    valNone | valRegister | valConst | valBuiltin | valParam | valGlobal | valFreeVar | valFunc

`valRegister` is any instruction payload (its first field is `ssaRegister`), so
`SSAName`/`SSAType`/`SSAPos`/`SSAParent`/`String` cast to `*ssaRegister` and call
the methods that already exist. The other six are one cast each.

Measured surface:

| what | count |
| --- | ---: |
| `SSAValue` mentions (fields, params, returns, slice and map elements) | 304 |
| `.SSAType()` call sites | 496 |
| `.SSAName()` call sites | 75 |
| `.SSAParent()` / `.SSAPos()` call sites | 0 / 0 |
| nil comparisons on value-typed expressions | **108** |
| type assertions `.(*SSA…)` on value expressions | **141** |
| functions in `ssa_builder.mx` returning `SSAValue` | 39 |

Because the type *name* does not change, nothing forces a declaration to move -
which is exactly why the 108 nil comparisons are the work. They stop compiling
the moment the type becomes a struct, and each one is a decision: the zero value
is a meaningful `valNone`, `valNone(v)` is the only nil test, and `SSAValue{}`
is the only nil assignment. The 141 assertions become `as<Kind>(v)` accessors
that return `unsafe.Pointer` (the §3.1 rule: a `*T` result is re-encoded and
deep-copies a sovereign-arena payload) and the caller casts under the tag just
checked. The 39 returners are fine: a 16-byte struct of two basic fields is one
raw word to the codec, no deep copy.

Gate for the step: `scripts/ssa_union_gate.sh` extended with the valNone rule
(no nil comparison on an `SSAValue`, no direct field access, casts only through
accessors), the census with compiler interfaces 1 -> 0, and the 13 green
fixtures (14 with the one known-broken).

### Where the numbers come from (one command)

`scripts/census.sh` builds `cmd/mxcore` from the tree and prints both numbers -
`compiler` (the `_mxc_stage4` total) and `closure` (the compiler's files plus
every package its import closure reaches, resolved to that package's own files
because mxcore recurses into a directory's subpackages). `-v` prints the
per-file table, `-gate` exits non-zero unless the compiler's total is zero. The
checker is rebuilt on every run so the number always describes this tree.

The fixture denominator is **13 green + 1 known-broken = 14**: the quickcheck
set is 14 units and `tls_handshake` panics in `crypto/hmac` at `93865fb9` too
(bisected by building the fixture from a worktree of that commit). A report that
says "13/13" and a report that says "13/14" are the same measurement; the
denominator to quote is 14 with one known-broken.

### No dot imports (removed 2026-11-23)

The used-declaration search attributes a name to a package by its qualifier. A
dot import hides that: an unqualified `Type` or `String` may be the dependency's
declaration, a local, or a field, and resolving it needs the type checker. Stage4
currently has **21 dot imports, all `. "moxielang.dev/pkg/types"`** (no other
package in the surface has one), with about **3,528 candidate references** across
those files.

The rule from here: **no dot imports in the compiler or in any package of its
surface.** A package is imported by name and its declarations are written
`types.X`.

Removal is not a rename. `Type`, `String`, `Pointer`, `Slice`, `Array`, `Named`
and `Basic` are also locals, parameters and field names, so a text pass would
corrupt the tree. The safe procedure (used here) is per file:

1. replace the dot spec with a named import (`types "moxielang.dev/pkg/types"`,
   or the package's own name);
2. build; the compiler reports each unqualified reference to the package as an
   undefined identifier — qualify exactly those with `types.`;
3. repeat until green; one commit per file, all 21 before the gate can be zero.

The compiler is the oracle for which references move, so the rewrite cannot
silently change meaning; the compiler's columns are unreliable inside `[]T{:…}`
allocation literals, so each reported name is anchored on the line by token,
not by column. This was M1.6 and it is done; the used-surface census at symbol
granularity now sees qualified names.

### The trusted base, and the three mechanisms that enforce it (2026-11-23)

The compiler stands on four things and nothing else: **the compiler**
(`_mxc_stage4`, nano-Moxie itself), **the runtime** (`src/runtime`, Moxie source
too), **`unsafe`** (a declarations-only package whose semantics the compiler
supplies) and **the syscalls** (the host ABI). [trusted-base.md](trusted-base.md)
is the one-page statement of that surface.

Two things this plan got wrong before, and now memoises:

- **`unsafe` is not refactored, it is specified.** There is no implementation of
  it in Moxie to write; what can be kept small is its *surface*, and what can be
  counted is its *use*. `runtime` is the opposite: it is Moxie source and it is
  inside the closure, so it must be rewritten like everything else. The census
  therefore reports three rows - `compiler`, `runtime`, `closure` - because a
  feature can only be pruned when both the compiler **and** the runtime are clean
  of it; otherwise the compiler keeps the feature alive solely to compile the
  runtime, and the burn-down stalls at the last package that still needs it.
- **`unsafe` and `runtime` are permissible anywhere** - stdlib and user code -
  for *implementation*, never for circumvention of isolation, declaration or
  closure. The rule is therefore not a location and cannot be grepped as one
  (an earlier draft tried, and it was wrong: the compiler's own tagged-union IR
  is unsafe-bearing and is not the runtime). What is enforced is *what a use
  does*, by the three mechanisms that implement the axioms:

  1. **Tag.** A cast is justified by the tag just checked - the accessor rule,
     already a grep in `scripts/ssa_union_gate.sh` (rule 5).
  2. **Arena.** A pointer must name an arena whose lifetime outlives the use -
     the frame-escape class, enforced by the allocator and the return protocol.
  3. **Boundary.** A value whose type carries an `unsafe.Pointer` (or any
     pointer the codec treats as opaque) is refused where it would cross a
     domain boundary: a channel element, a spawn value parameter, an export.
     `unsafe.Pointer` is a BASIC kind to the codec - it copies the address and
     never follows it - so across a boundary the receiver would alias the
     sender's arena. Inside one domain that is exactly the behaviour the union
     needs; across domains it is the isolation axiom broken by the escape hatch
     itself.

The concrete test of (3) is the instruction case from §3.1: returning
`unsafe.Pointer` from an accessor is correct inside the builder's domain, and
**sending that same instruction over a channel must fail to compile**.

The census counts `unsafe.` and `runtime.` sites and reports them per package as
a **tracked metric, not a gate**: flat or falling is healthy, a jump is a design
event worth reading. The gate stays on the three mechanisms, because those are
the axioms; the count is the narrative.

## 4. Burn-down

Mandatory cuts, counted over the reachable surface (the ceiling is in §3; after
the edge cuts the target is the reachable set):

| # | cut | compiler | ceiling | total | replacement |
| --- | --- | ---: | ---: | ---: | --- |
| 1 | generics | 0 | 0 | 0 | done (M2a-e): 80 of the old 111 left with the `math/big` edge, the rest are monomorphic now |
| 1b | the fourth interface | -- | -- | -- | measured: the compiler's four sites are `SSAValue`, `SSAInstruction`, `SSAMember` (ssa_types.mx:101/110/116) and the anonymous `interface{ node() *ssaInstr }` at :385. `Type` and `ConstVal` are in `pkg/types`, i.e. inside the closure's 70, not the compiler's 3 |
| 2 | interfaces | 4 | 67 | 71 | tagged union + `switch`; `error`/`io` shape first (§9.5) |
| 3 | maps | 351 | 45 | 396 | `Map` library type, open addressing, arena-backed |
| 4 | fixed arrays | 2 | 110 | 112 | M5, not M2.5: a fixed array is a *layout* claim, and 66 of the 110 are the runtime's own ABI (`hashmapBucket.tophash [8]uint8`, `[64]unsafe.Pointer` bucket arrays) read at a fixed width by emitted code. The replacement is per case: pure tables (math, time, strconv) become presized slices, and the ABI ones become fixed-width byte blocks addressed through `array.View`/`unsafe.Add`, which is how the runtime already reads them. Correcting them before the layout pass would trade a census number for an ABI change |
| | **total** | **358** | **243** | **601** |

The compiler's 351 map sites are still the bulk of the raw count, but the
closure's 77 interfaces and 125 arrays are the design work: `error` is an
interface every package returns, `io`/`io/fs` are the file API `os` is written
against, and 106 of the 125 arrays are runtime/syscall layout that an ABI reads
at a fixed width.

The original optional cuts stand: methods stay as sugar (lowered at the C
stage), multiple returns stay in the core, defer/panic stay and lower at the C
stage.

## 5. The core checker

`cmd/mxcore` is the instrument: a token scan (comments and strings skipped)
that counts type parameters, interface types, map types and fixed array types
per file. `-gate` exits 1 while the total is non-zero; `-md` regenerates the
table. It is not an AST walk because at the base commit the parser cannot hand
a tree out through the return protocol without losing pointees (the A1 defect),
and a token scan is exact for these four constructs.

Baseline: `_mxc_stage4` 358 (1 / 4 / 351 / 2), recorded in
[core-census.md](core-census.md). The closure adds 243 (22 / 71 / 396 / 112 in
total, §3); it has not moved on the compiler since M1.

**M1.5:** `mxused` — build the compiler, read the retained symbols from the
`--gc-sections` link, map them back to declarations (package/function, method,
generic instantiations collapsed to their declaration), and run the four
construct counts over exactly those bodies. The import closure stays as the
ceiling and as the cut list (§3); the gate is the used surface. Inlining is the
caveat: a body inlined into a reachable caller has no symbol, so its sites are
attributed to the caller — the count is a lower bound on sites, an upper bound
on code.

## 6. Concurrency and targets

Unchanged from the first revision:

- **Linux:** one SPSC ring per channel direction, one reader and one writer, so
  no CAS on the indices. The futex word is the index; publish with a release
  store, consume with an acquire load, the close flag the same way. Blocked
  threads park on futexes, so the kernel is the run queue and there is no
  user-space scheduler (1:1 domains).
- **Primitive required:** a load/store the optimizer may not move or elide,
  with acquire/release semantics — `ldar`/`stlr` on ARM64, plain moves plus a
  compiler barrier on x86, a fence intrinsic in the language.
- **select:** the wait strategy is still open (§9.3): one shared "changed" word
  per park, or a poll-and-retry over N channels.
- **wasm:** single-threaded by construction. No futex, no atomics. Channels are
  host imports (`chan_send`, `chan_recv`, `spawn_worker`); stdout/stderr are
  host calls; `select` is a host-side wait. A target runtime, not a language
  change.

## 7. The rewriter

[docs/staged_rewriter_plan.md](staged_rewriter_plan.md) is the chain
G → I → M → S → D → R → T → U → A → P → C. nano-Moxie is the fixed point of
the first three stages; the later stages are the route to a single C
translation unit compiled by chibicc (x86-64) or clang (ARM64, wasm32).

`cmd/mxcgen` (2,726 lines, stage G) is committed but **does not build at the
base commit**: four errors — `h` redeclared (`main.mx:546-547`),
`*syntax.DeclStmt` is not a `SimpleStmt` (`1209`), and two calls to
`syntax.ParseBytesArenaInto` (`1438`, `2381`) that arrive later on
`jubilee-step2-wip`. It was written against a later tree. That is a
prerequisite of the generics cut (§4, #1), not a side quest.

Order of adoption: make stage4 (and then the closure) nano-clean, then make
`mxcgen` nano-clean, then the rewriter joins the self-hosting chain.

## 8. Milestones

| M | deliverable | gate |
| --- | --- | --- |
| M0 | branch + fixpoint reproduced | `s2 == s3` on workhorse; hash and time recorded |
| M1 | checker + compiler census | done: 358 sites committed |
| M1.5 | used-surface census + the two edge cuts | done: `bytes` and `math/big` out of the surface, `pkg/mxexact` in its place, closure 41 packages / 601 sites, legacy build green, 545-vector differential at 0. `mxused` (symbol-granular counting) is deferred to M6: the ceiling is now small enough to work from |
| M1.6 | no dot imports | done: 21 files converted, 0 dot imports, stripped binary identical |
| M2 | generics gone | **done**: 0 tparam across the closure (579 total, 71 iface / 396 map / 112 array); legacy build green; fixture + time/quote/slices programs unchanged |
| M3 | interfaces gone | **in progress**: compiler 4 -> 3 (M3a, `SSAMember`), then 3 -> 1 (M3b, `SSAInstruction` as `{kind int32; ptr unsafe.Pointer}`; the anonymous `node()` assertion went with it). Census: compiler 356 (0/3/351/2) -> **354 (0/1/351/2)**, closure 578 -> **576 (0/68/396/112)**. The conversion: 36 kinds, ~200 construction sites through `toInstr`, 9 instruction type switches, 43 assertions, 126 accessor casts. **The accessors return `unsafe.Pointer`, not `*T`**: a `*T` result is re-encoded because the payload lives in a sovereign data arena - measured 96 bytes per call, 2 GB inside one package's SSA build - while `unsafe.Pointer` is a BASIC codec kind. Next `SSAValue` (304), which meets the same rule. Gate per step: closure census + the 13 quickcheck fixtures (14 with the one known-broken). The stdlib's 67 follow, starting with `error`/`io` (§9.5). 70 sites in total: `src/io` 22, `src/io/fs` 12, `src/syscall` 6, `src/errors` 5, the rest thin |
| M3c | the boundary rule | **done**: opacity, not boundability - a type carrying `unsafe.Pointer` is a compile error at a channel element, an edge endpoint and a spawn value parameter, in both compilers (legacy first). Fixtures: `reject_chan_opaque_pointer.mx` (red before, refused now, naming `raw.unsafe.Pointer`) and `should_compile/opaque_pointer_accessor.mx` (the in-domain half: an accessor returning `unsafe.Pointer` compiles and runs). No exemption list; the compiler's own source does not trip it. The export path (`//:wasmexport`) forwards ABI scalars to JS with no codec in the way, so no codec-opaque value crosses there today; `opaquePointerPath` is the predicate to reuse the day one does |
| M4 | maps gone | 0 map across the closure |
| M5 | fixed arrays gone | 0 array across the closure; runtime/syscall layout preserved |
| M6 | the surface passes the checker | `mxused -gate` exits 0 over the reachable declarations; legacy → stage4 self-build succeeds |
| M7 | slow fixpoint | `s2 == s3` with the stage4-built compiler on workhorse |
| M8 | compiler pruned | interface/map/generic support deleted from stage4; `mxcgen` builds and is nano-clean |
| M9 | rewriter chain | G..P, endpoint C, chibicc/clang |

Each cut's gate includes the corpus and the differential tests; a cut is not
"done" because the checker is zero but the corpus is red.

### M7 measurement of record (2026-11-23)

Two fixpoint runs of the same chain on the same host, different trees and
different caps:

| run | tree | box | s1 | s2 | s3 | s2 peak (rss / arena net) | s3 peak |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| M0 | `40cf97c0a` | 2G | 129 s | 8,063 s | 33,261 s | 910 / 924 MB | 913 / 989 MB |
| 1G | `b8e3da57` | 1G | 117 s | **188 s** | this run | **704 / 615 MB** | — |

s2 is 43x faster and 200 MB lighter on the second tree. **The cause is not
isolated, and this is a measurement, not a claim.** The trees differ by M3a
(`SSAMember` union) and M3b (`SSAInstruction` union), so the candidates are:

- **interface method dispatch** in the builder and emitter - every
  `.SSAName()` / `.SSAType()` on an interface value is an indirect call, and
  `SSAType()` alone has 496 static call sites;
- **the codec walking interface returns** - a `SSAValue` or `SSAInstruction`
  returned from a function used to be an interface whose dynamic payload the
  return protocol could deep-copy, while the union's `{kind, ptr}` header is two
  basic fields and one raw word (the accessor finding in §3.1 is the same
  mechanism at a finer grain).

The cap cannot explain a speedup: a tighter cap can only slow a run. Chasing
the cause is M7 work, not this round - the point of recording both data points
is that the 43x is an observation with two named candidates and no winner yet.

## 9. Open decisions

1. **The 24.6× slowdown.** New data: the runtime bake is superlinear *per
   function* (6 ms, 7, 7, 24, 117, 1070, 8379, 43273, 192766, 766311 ms; SSA net
   1645 MB by the tenth function), which is the same family as the 24.6×
   self-build. The bake is excluded from M0; the fixpoint self-build is the
   measurement that matters (M7). Understand it before M7: every milestone
   after M7 costs a working day per full bootstrap.
2. **`mxcgen`'s bootstrap role.** Host tool or in-tree? It uses maps and
   interfaces today, so it cannot join the nano chain until those are cut, and
   it does not currently build (§7).
3. **select's wait strategy.** The only concurrency decision that changes the
   runtime ABI.
4. **Source maps.** Eleven stages of text transforms will otherwise lose every
   diagnostic position.
5. **What `error` is without interfaces.** The closure makes this urgent: every
   package in §3 returns errors. A builtin tagged union (message + optional
   code) is the smallest core shape; arbitrary user error types need a witness
   design first.
6. **What a fixed array becomes.** A presized buffer with a capacity word is
   the obvious replacement, but the runtime's hashmap buckets and the syscall
   structs are read at a fixed width by emitted code and by the kernel. The
   buffer must be layout-compatible where the ABI is, and a slice where it is
   not.
7. **Cut the edge, or rewrite the package.** Decided and applied for the two
   edges (§3.1): a dependency used for a handful of helpers is replaced by those
   helpers written in the compiler, not rewritten whole. A package stays in the
   surface only when the used part is the shared substrate (`runtime`, `os`,
   `syscall`, `time`, `io`). The decision per package is recorded with its used
   declaration list.
8. **The constant folder without `math/big`.** Settled: unbounded limbs with no
   precision cap, because the folder's precision is the folder's policy, not the
   arithmetic's - `intFoldBig` keeps refusing shifts past 512 bits and the
   arithmetic itself does not. The expected-shape note in the first revision was
   right about the rational and wrong about the width.
9. **A construct that compiles and miscompiles.** Fixed: the parser rejects a
   `:=` whose left side is not a name (§3.1), and
   `tests/restrictions/reject_short_decl_non_name.mx` pins it.
10. **Node positions are one line early and one column late.** Measured on the
    first diagnostic that reports a *node* position: a `:=` statement at 9:2 is
    reported at 8:3 when the previous statement is on line 8, and at 7:18 when
    the previous statement shares the line (three variants, same offset). Syntax
    errors report their line correctly, so the offset is in expression-node
    attribution, not in the scanner's line counter. It is the instrument for
    M3's remaining conversions (SSAValue alone is 304 sites), so it must be
    fixed before SSAValue; `reject_short_decl_non_name.mx` currently asserts
    only the message.
11. **The cache is already atomic, and the phantom was concurrency.** Every
    cache publish goes through `cacheWrite` (write `path.tmp<pid>`, then
    `os.Rename`) and every read through `mxhValid`, which rejects a 0-byte
    entry; the comment on `cacheWrite` records the 51-of-187-empty-file incident
    that motivated it. Measured: a `build` SIGKILLed after 25 s into a fresh
    cache leaves 28 `.mxh` files, 0 temp files and 0 empty files, and the next
    build reaches `link` from them. The identity is in the directory too
    (`mxc-<version>-<sourceHash>-<binaryHash>-<target>`), so two compilers never
    share one. What is still missing is a lock for two *live* invocations in one
    directory (legacy locks per package); the failure I chased was my own two
    builds plus a `clean` run under one of them.

## 10. Discipline

Every step: commit, build exit code, corpus result, checker counts (and after
M1.5, the closure count), frontier line. No feature removal without a
differential test. Three attempts per step, then park with the log and restore
the green binary. Heavy builds run on workhorse under tmux, one at a time; the
laptop keeps the checker and the reads.
