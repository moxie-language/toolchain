# nano-Moxie — the stage4 rewrite plan

Status: M1 complete (checker + compiler census), M0 in flight on the workhorse
build host. Revised 2026-11-23 with the dependency closure: the compiler's own
source is no longer the whole target.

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

M0 status: `s1` reproduced on the laptop twice with the identical sha256
(`be849241…`, 108 s and 114 s), and on workhorse in 147 s; `s2`/`s3` are
running there now. The runtime bake is excluded from M0 (see §9.1).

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
`src/*` edges; the corrected import closure of `_mxc_stage4` is **47 packages,
420 non-test `.mx` files, 143,719 lines** — 3.0× the compiler. That is the
ceiling, not the work list.

### The ceiling

| construct | compiler | import closure | total |
| --- | ---: | ---: | ---: |
| type parameters | 1 | 110 | 111 |
| interfaces | 4 | 77 | 81 |
| maps | 351 | 57 | 408 |
| fixed arrays | 2 | 125 | 127 |
| **total** | **358** | **369** | **727** |

Largest contributors outside the compiler: `pkg/types` 30 sites (24 maps),
`src/syscall` 35, `src/unicode` 19 (12 maps), `src/time` 16, `src/io/fs` 13,
`src/math` 10, `src/fmt` 8, `pkg/syntax` 7, `src/os` 6, `src/slices` 80
(type parameters), `src/runtime` 70, `src/math/big` 3.

### What is actually used

The compiler links with `ld.lld --gc-sections`, so the final binary's symbol
table is the reachable set, not the package list. s1 defines 8,956 functions:

| group | functions | group | functions |
| --- | ---: | --- | ---: |
| compiler (`main` + anon) | ~5,100 | `src/runtime` | 523 |
| `pkg/syntax` | 682 | `src/math/big` | 515 |
| `pkg/types` | 329 | `src/time` | 283 |
| `pkg/mxutil` | 94 | `src/os` | 209 |
| `pkg/token` | 53 | `src/syscall` | 174 |
| `pkg/mxregexp` | 32 | `src/bytes` | 134 |
| `pkg/mxsrc` | 26 | `src/fmt` | 117 |
| `pkg/mxcover` | 23 | `src/strconv` | 94 |
| interface dispatch | 88 | `src/io` | 86 |
| | | `src/array` | 82 |
| | | `src/math/rand` | 79 |
| | | `src/io/fs` | 60 |
| | | `src/unicode` + utf8 | 72 |

The symbol table still overstates the work: interface dispatch keeps methods
alive through keep lists, and a kept method pulls its callees. The instrument
for the real count is a post-link pass (M1.5) that maps retained symbols back
to declarations and counts constructs only in those bodies.

### Two edges carry most of the surface

The closure's size is not spread evenly. Two import edges drag in branches that
stage4 barely uses:

- **`pkg/types → math/big`.** 25 uses in one file (`tc_const.mx`): exact
  constant folding with `big.Int` and `big.Rat`. `math/big` (24 files, 10,086
  lines) imports `fmt`, `bytes`, `math/rand`, `slices` and `iter`, so one file
  pulls in ~22,000 lines and **81 of the closure's 110 type parameters**
  (`src/slices` is 80 of them).
- **`pkg/syntax → bytes` and `pkg/types → bytes`.** Six `bytes.HasPrefix` /
  `LastIndexByte` calls in the parser and five `bytes.Buffer` uses in
  `tc_types.mx`'s `String()` methods. `bytes` imports `iter` and `unicode`
  (12 maps, 6 arrays).

Cutting these two edges — inline the six byte helpers, replace the five buffers
with a presized slice and a cursor, and give the constant folder a fixed-width
exact path (int64/uint64, with a tiny rational only if the tests demand it) —
removes `math/big`, `fmt`, `bytes`, `math/rand`, `slices`, `iter`, `unicode`
and `unicode/utf8` from the surface without rewriting any of them. The ceiling
falls by about 22,000 lines and ~117 sites, including 81 of the 111 type
parameters:

| construct | ceiling | after the two edge cuts |
| --- | ---: | ---: |
| type parameters | 111 | ~30 |
| interfaces | 81 | ~72 |
| maps | 408 | ~396 |
| fixed arrays | 127 | ~112 |

The remaining large surfaces are the ones that are genuinely shared:
`src/runtime` (the arena, hashmaps, codec, string ops the compiler itself runs
on), `src/syscall` and `src/os` (the files the compiler reads and writes),
`src/time` (timing), and `src/io`/`io/fs` (the `os` file API). Those are
rewritten, not cut.

**No new dependencies in the surface.** A package the surface does not already
contain may not be added to make a rewrite easier; it only shrinks, and an edge
that can be cut is cut before its package is counted.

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

## 4. Burn-down

Mandatory cuts, counted over the reachable surface (the ceiling is in §3; after
the edge cuts the target is the reachable set):

| # | cut | compiler | ceiling | total | replacement |
| --- | --- | ---: | ---: | ---: | --- |
| 1 | generics | 1 | 110 | 111 | `mxcgen` monomorphisation; most of the closure count is `src/slices`, removed by the big edge |
| 2 | interfaces | 4 | 77 | 81 | tagged union + `switch`; `error`/`io` shape first (§9.5) |
| 3 | maps | 351 | 57 | 408 | `Map` library type, open addressing, arena-backed |
| 4 | fixed arrays | 2 | 125 | 127 | presized buffers; no resize |
| | **total** | **358** | **369** | **727** |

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
[core-census.md](core-census.md). The closure's 551 is the table in §3.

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
| M1.5 | used-surface census + the two edge cuts | `mxused` (post-link symbol map) counts only reachable declarations; `pkg/types` no longer imports `math/big`, `pkg/syntax`/`pkg/types` no longer import `bytes`; legacy build green |
| M1.6 | no dot imports | done: 21 files converted, 0 dot imports, stripped binary identical |
| M2 | generics gone | 0 tparam across the closure; legacy build green |
| M3 | interfaces gone | 0 iface across the closure; `error`/`io` shape decided and applied |
| M4 | maps gone | 0 map across the closure |
| M5 | fixed arrays gone | 0 array across the closure; runtime/syscall layout preserved |
| M6 | the surface passes the checker | `mxused -gate` exits 0 over the reachable declarations; legacy → stage4 self-build succeeds |
| M7 | slow fixpoint | `s2 == s3` with the stage4-built compiler on workhorse |
| M8 | compiler pruned | interface/map/generic support deleted from stage4; `mxcgen` builds and is nano-clean |
| M9 | rewriter chain | G..P, endpoint C, chibicc/clang |

Each cut's gate includes the corpus and the differential tests; a cut is not
"done" because the checker is zero but the corpus is red.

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
7. **Cut the edge, or rewrite the package.** The default is cut: a dependency
   used for a handful of helpers is replaced by those helpers written in the
   compiler (§3's two edges), not rewritten whole. A package stays in the
   surface only when the used part is the shared substrate (`runtime`, `os`,
   `syscall`, `time`, `io`). The decision per package is recorded with its used
   declaration list.
8. **The constant folder without `math/big`.** `tc_const.mx` folds untyped
   constants exactly (`1 << 129`, rational floats). Before replacing it, the
   compiler's own tests must say which precisions are actually required; a
   fixed-width path plus a small rational is the expected shape.

## 10. Discipline

Every step: commit, build exit code, corpus result, checker counts (and after
M1.5, the closure count), frontier line. No feature removal without a
differential test. Three attempts per step, then park with the log and restore
the green binary. Heavy builds run on workhorse under tmux, one at a time; the
laptop keeps the checker and the reads.
