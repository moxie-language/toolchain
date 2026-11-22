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

## 3. The dependency closure — added 2026-11-23

`_mxc_stage4` imports `pkg/types`, `pkg/mxutil`, `pkg/token`, `pkg/syntax`,
`pkg/mxsrc`, `pkg/mxcover`, `runtime`, `os`, `time`, `math` and `unsafe`.
Closing over those, the compiler depends on **31 packages, 336 non-test `.mx`
files, 108,241 lines** — 2.2× the compiler's own line count. The closure is
part of the rewrite target: a package that still uses interfaces, maps or
generics is a dependency stage4 cannot have.

The census (mxcore over each package's non-test files, all build tags; §5):

| package | files | tparam | iface | map | array | total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| _mxc_stage4 | 25 | 1 | 4 | 351 | 2 | 358 |
| src/runtime | 82 | 1 | 3 | 0 | 66 | 70 |
| src/syscall | 53 | 0 | 6 | 12 | 17 | 35 |
| src/io | 3 | 0 | 22 | 0 | 0 | 22 |
| src/time | 12 | 6 | 1 | 2 | 7 | 16 |
| src/io/fs | 9 | 0 | 12 | 0 | 1 | 13 |
| src/math | 46 | 0 | 0 | 0 | 10 | 10 |
| src/os | 34 | 0 | 5 | 0 | 1 | 6 |
| src/errors | 3 | 0 | 5 | 0 | 0 | 5 |
| src/internal/bytealg | 1 | 4 | 0 | 0 | 0 | 4 |
| src/array | 1 | 4 | 0 | 0 | 0 | 4 |
| src/strconv | 15 | 1 | 0 | 0 | 1 | 2 |
| src/internal/runtime/syscall | 4 | 0 | 0 | 0 | 2 | 2 |
| src/moxie | 3 | 0 | 1 | 0 | 0 | 1 |
| src/internal/testlog | 2 | 0 | 1 | 0 | 0 | 1 |
| src/internal/cpu | 7 | 0 | 0 | 0 | 1 | 1 |
| src/internal/abi | 4 | 1 | 0 | 0 | 0 | 1 |
| src/unicode/utf8 | 3 | 0 | 0 | 0 | 0 | 0 |
| src/runtime/interrupt | 2 | 0 | 0 | 0 | 0 | 0 |
| src/path | 2 | 0 | 0 | 0 | 0 | 0 |
| src/math/bits | 3 | 0 | 0 | 0 | 0 | 0 |
| src/internal/task | 3 | 0 | 0 | 0 | 0 | 0 |
| src/internal/stringslite | 1 | 0 | 0 | 0 | 0 | 0 |
| src/internal/race | 3 | 0 | 0 | 0 | 0 | 0 |
| src/internal/oserror | 1 | 0 | 0 | 0 | 0 | 0 |
| src/internal/msan | 2 | 0 | 0 | 0 | 0 | 0 |
| src/internal/itoa | 1 | 0 | 0 | 0 | 0 | 0 |
| src/internal/goarch | 7 | 0 | 0 | 0 | 0 | 0 |
| src/internal/byteorder | 1 | 0 | 0 | 0 | 0 | 0 |
| src/internal/binary | 1 | 0 | 0 | 0 | 0 | 0 |
| src/internal/asan | 2 | 0 | 0 | 0 | 0 | 0 |
| **total** | **336** | **18** | **60** | **365** | **108** | **551** |

The count understates the work: three of the closure's dependencies are
*language-API* packages, and their rewrites change every caller.

- **`error`.** Every recoverable failure in the tree is an interface value.
  Removing interfaces forces a shape for `error` (a builtin tagged union?
  a message plus a code?) and rewrites every `if err != nil` and every error
  return in the closure. This is a design decision, not a mechanical cut.
- **`io` and `io/fs`.** 34 interface sites in two packages that `os` and the
  compiler's `ReadFile` path are written against. They become tagged unions and
  the callers become switches.
- **Fixed arrays in the runtime and syscall.** 106 of the 108 array sites are
  outside the compiler: hashmap buckets (`[8]uint8`), syscall structs
  (`[16]byte`, `[8]uint64`), math tables. A buffer that the ABI reads at a
  fixed width is not the same object as a resizable slice; the replacement must
  preserve the layout where a syscall or an emitted descriptor reads it.

**No new dependencies in the closure.** A package the closure does not already
contain may not be added to make a rewrite easier; the closure only shrinks.

## 4. Burn-down

Mandatory cuts, in dependency order, now counted over the whole closure:

| # | cut | compiler | closure | total | replacement |
| --- | --- | ---: | ---: | ---: | --- |
| 1 | generics | 1 | 17 | 18 | `mxcgen` monomorphisation |
| 2 | interfaces | 4 | 56 | 60 | tagged union + `switch` |
| 3 | maps | 351 | 14 | 365 | `Map` library type, open addressing, arena-backed |
| 4 | fixed arrays | 2 | 106 | 108 | presized buffers; no resize |
| | **total** | **358** | **193** | **551** | |

The compiler's 351 map sites are still the bulk of the raw count, but the
closure's 106 array sites and 34 `io`/`io/fs` interface sites are the design
work. Cut order is by construct, not by package: a cut is done only when the
whole closure is zero for it, because the callers and the dependency share the
same feature (an interface in `io` is used by `os`, which the compiler uses).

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

**M1.5:** add `-closure` to mxcore — resolve imports from the token stream
(`moxielang.dev/…` to `pkg/…`, stdlib to `src/…`), scan the closure, and make
the gate's default root the closure rather than `_mxc_stage4`. Until then the
closure census is a manual file list; the numbers in §3 are the baseline it
must reproduce.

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
| M1.5 | `mxcore -closure` + closure census committed | the §3 table reproduces exactly |
| M2 | generics gone | 0 tparam across the closure; legacy build green |
| M3 | interfaces gone | 0 iface across the closure; `error`/`io` shape decided and applied |
| M4 | maps gone | 0 map across the closure |
| M5 | fixed arrays gone | 0 array across the closure; runtime/syscall layout preserved |
| M6 | closure passes the checker | `mxcore -gate -closure` exits 0; legacy → stage4 self-build succeeds |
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
7. **Package strategy for the closure.** Rewrite the 30 packages in place, or
   fold the needed parts into the compiler? "No dependencies" is satisfied only
   when the closure is nano; folding is a later simplification, not a
   substitute for the rewrite.

## 10. Discipline

Every step: commit, build exit code, corpus result, checker counts (and after
M1.5, the closure count), frontier line. No feature removal without a
differential test. Three attempts per step, then park with the log and restore
the green binary. Heavy builds run on workhorse under tmux, one at a time; the
laptop keeps the checker and the reads.
