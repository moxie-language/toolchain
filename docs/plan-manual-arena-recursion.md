# Plan: eliminate manual arenas, convert recursion to iteration/goto

Status: EXECUTING. Review corrections applied (nine-name literal identifier
list, real R2 names, the `SetCurrentArena`/`ManualArenaEnter` bug split, the
asn1 "90%" claim removed, `evEnter`/`evExit` + `SovereignMarkScratch` in the
deletion inventory, §0.1 stop rule, §5 baseline, 124-row Appendix A).

**Invariant 1 is now enforced, not remembered (2026-12-24).**
`tests/restrictions/no-manual-arena.sh` greps the tree (source, scripts, shim
templates) for the nine identifiers and fails if any reappears, excluding
`docs/` where the mode is described on purpose. Verified both ways: it passes on
the tree and fails with the offending path and line when one call is pasted back
in. That closes plan item 7.

**Measured cost of the mechanical conversion (2026-12-24).** A compiler built by
`legacy/moxie` (native LLVM, real Moxie arenas) now dies at the first package of
the dispatch pre-pass with `nil pointer dereference` in `typeCheckPkg`, where the
`cctx` read faults. A compiler built by `mxtogo` (Go host, arena shim that never
reclaims) runs the whole pipeline and links a program. The difference is exactly
Effect A: a `SetCurrentArena` phase redirects its own frame, and everything its
helpers build is released when those helpers return, so package state dangles.
That is what the `ArenaAlloc` threading below has to close; nothing else on the
native path can be measured until it is closed.

**The name deletion is done (2026-12-24).** None of the nine identifiers appears
in the tree outside `docs/`, the runtime no longer has the mode, and
`_mxc_stage4` builds with `legacy/moxie` and transpiles with `mxtogo`. What is
NOT done is the replacement of Effect A: a phase that used to make every nested
helper allocate into its arena now only redirects its own frame, so the state
those helpers build is released at their return. The call sites were converted
to `SetCurrentArena` save/restore pairs (the working shape §1.1 already recorded)
and to arena-identity tests where a scope tag used to answer the question; the
permanent fix is the `ArenaAlloc` threading of buckets 2 and 3 below, and the
self-host gate is what measures it.

## 0. Invariants this plan obeys

1. **No manual mode, under any name.** The nine identifiers to delete are
   `ManualArenaEnter`, `ManualArenaExit`, `manualArena`, `manualFrame`,
   `manualStack`, `manualTop`, `codecInManualArena`, `codecInManualFrame`,
   `ManualFrameDepth`. ("pinned", "phase", "durable", "compile arena" are all
   the same lie under another name.) No `SetCurrentArena` retargeting to claim
   a lifetime.
2. **Automatic features only**: per-function frame arena, spawn/main arena,
   sovereign arena (borrow + stable registration), and explicit
   `ArenaAlloc`/`ArenaOwning` threading for cross-frame objects.
3. **Recursion is either a loop or a stack.** A tail call is spelled `goto`
   (reassign the loop variables, jump back). Everything else gets an explicit
   work stack/queue and one dispatch loop.
4. **A loop body shares one frame arena.** Per-iteration scratch must be
   *reused*, not re-allocated: re-zero the same buffer, reset the cursor, or
   use a small scratch arena that is released each pass. Only *results*
   accumulate, and they are written into the destination arena (explicit
   `ArenaAlloc`), never into the loop's own frame. The compiler enforces this
   for self-mutating methods: `':=' of a slice literal inside a loop in a
   self-mutating method allocates in the receiver's sovereign arena on every
   iteration` is a hard error (see P0's `ssa_builder.mx:479` fix).
5. **Wood law**: any runtime/ABI/codegen change lands legacy-first,
   stage4-second, in the same or immediately adjacent commit.
6. **Box discipline**: every build/run through `scripts/moxbox.sh`, `-j 1`,
   read the exit code (137 OOM / 139 SIGSEGV / 134 panic).

### 0.1 Stop rule and per-phase exit criteria

A phase is done only when **all** of these hold, in this order:

1. `scripts/moxbox.sh mxc build -c <the phase's packages>` exits 0;
2. the boxed self-build `stage4 build -a -no-main-arena ./_mxc_stage4` exits 0
   (compiler/runtime phases only), and the q-chain reaches a fixpoint
   (`sha256sum stageN stageN+1` matches, or the documented `s2 == s3 == s4`
   arrival);
3. no step of the phase was a 1 GB kill.

A phase that fails criterion 1 or 2 in **three** attempts is **parked**: restore
the last green q-binary, append the failing command, exit code (137/139/134)
and the log path to `region.md`, and move to the next lower phase. The tree must
never be left unbootstrappable between phases — P0 is the standing proof that a
tree which only a stale binary can build is a tree one `-a` away from dead.

A 1 GB kill is a finding, not an inconvenience: record the command, the input,
`MemoryPeak` (`systemctl --user show mxbuild.scope -p MemoryPeak` while it
throttles) and which process died (`journalctl -k | grep -i oom`). Do not raise
the cap.

### 0.2 The gate is blocked by a REGRESSION INTRODUCED BY P0 (measured)

CORRECTION (2026-11-19): an earlier draft of this section claimed the blow-up
was pre-existing and that `mxc-r140` reproduced it. That is **false and is
retracted**. The control is now measured and the opposite is true:

- `mxc-r140 build -a -c ./src/encoding/asn1` → **exit 0, 103 s**, `math/bits`
  `LeadingZeros32` at `cau=2MB`, `build=2ms`, `blocks=2`.
- `mxc-q1` (the P0-rewritten compiler) on the *identical* command → stalls,
  `LeadingZeros32` at `cau=121MB`, `build=262006ms`, `blocks=0`.

No compiler/runtime/pkg file changed between r140's build point (b74f4b3e) and
HEAD except P0 itself, so the regression is P0's dot-import qualification
(`e6a163e2`). The symptoms that earlier draft attributed to a sovereign-lifetime
defect — the compile arena doubling per function and the ~5× per-function wall
time — are the *consequence* of the SSA body build failing (`blocks=0`): the
lowering never produces a body, so the scratch it allocated is orphaned in the
sovereign arena and never reclaimed. This is a miscompilation, not an
arena-policy question, and it must be found and fixed before any §0.1 gate can
pass.

The sovereign-lifetime observation stands as a *separate* hypothesis about
`ssaFuncBuilder` (the authoring-rule violation this plan exists to enforce).
As of 2026-11-19, after reverting P0 (`e6a163e2`) and fixing the LLVM blocker
(`61e61584`), the gate is blocked by a non-deterministic `nil SSA operand` (see
§0.3): the failing member changes on every run, across packages, even compiling
`mxutil` in isolation. That is the signature of the sovereign-lifetime /
use-after-free defect — now measured as the live blocker, not a hypothesis.

**Sanctioned divert (user directive 2026-11-19).** The proper fix is to move the
SSA builder's scratch into free helpers (a freed-at-return frame arena) and
write only the product back. That is large and cannot be verified incrementally
while the gate is down. If a *segmented building mechanism* makes a build
produce objects successfully instead — relax the cache so a new compiler binary
reuses a prior binary's warm objects (`moxieCacheDir()` keys on
`compilerHash`/`compilerBuildID`, so every rebuild is cold), or build one
member/package per process so the sovereign arena is bounded and reclaimed at
segment exit — divert there. Such a build is explicitly allowed to **break
other things** (cache soundness, incremental invalidation) as a temporary
unblock: get a working self-built stage4 first, then restore correctness and
come back to the real arena fix. Record whichever route works in `region.md`.

### 0.3 Dot imports: toolchain-internal, user code must name imports

STRONG NOTE (user directive 2026-11-19). The dot-import removal of `8d9a6a3e`
was based on the false premise "neither is used anywhere in the tree"; the
compiler's own 21 files of `_mxc_stage4` import `. "moxielang.dev/pkg/types"`.
The qualification rewrite that replaced them (P0, `e6a163e2`) was reverted: it
compiled but produced a stage4 binary that miscompiled its own SSA lowering
(empty bodies, `blocks=0`), and the mechanical qualification was too large to
prove correct. Dot imports are therefore **re-enabled as a toolchain-internal
convenience** — the compiler and stdlib are too large to qualify every
reference by hand.

The restriction, enforced in stage4 (`toolchainPackage`, ir_scope.mx) and
relaxed-but-unchecked in the legacy bootstrap loader:

- **Blank imports (`_ "pkg")** remain rejected everywhere (axiom 1: no hidden
  state).
- **Dot imports (`. "pkg")** are allowed only for toolchain packages —
  `main` (the compiler), `moxielang.dev/*`, `golang.org/x/*` (vendored), and
  stdlib packages whose path carries no dot (`fmt`, `os`, `math/bits`).
  External user repos (`git.smesh.lol/*`, `github.com/*`) are rejected with
  `dot imports are not supported in user code`.

**Migration out is required, not optional.** The toolchain's dot imports must
be qualified one file at a time and each verified by a self-build before the
next, so the regression class P0 hit (a mechanical rewrite that miscompiles)
cannot recur. When `_mxc_stage4` is dot-import-free again, delete
`toolchainPackage`, the dot-import machinery re-enabled here, and re-apply the
blank-import-only rejection.

**LLVM blocker FIXED (2026-11-19, commit `61e61584`).** The vendored
`tinygo.org/x/go-llvm` purego binding called `LLVMConstExtractValue`, which LLVM
15 removed from the C API (LLVM 22 exposes only the instruction form
`LLVMBuildExtractValue`); `MergeAppendingGlobals` (llvmutil/llvm.go) panicked
`purego: fn is nil` when a link produced stray suffixed appending globals. The
fix binds the opaque-pointer replacement `LLVMGetAggregateElement` (still
exported by LLVM 22) and reads each `[N x ptr]` element through it. Verified:
legacy self-builds `_mxc_stage4` to `mxc-q1` (exit 0, 149 s unboxed — the legacy
Go bootstrap compiler is the one box exception, and its in-process link thrashes
Go's GC against `MemoryMax=2G` if boxed), and `mxc-q1` self-builds to `mxc-q2`
(exit 0, 264 s, peak 517 MB).

**Next blocker (measured): non-deterministic nil SSA operand from a
deterministic codegen divergence.** The second self-build (`mxc-q2 → mxc-q3`)
panics in `ssaFuncBuilder.failNilOperand`: `nil SSA operand in <member> at
emitLoad/emitStore`. The member changes on every run — full build: `atanh`
(emitStore); `mxc-q2 build -a -c ./src/math` three runs: `SimpleItoa`,
`Ensure__byte`, `Ensure__ImportSeg`; `mxc-q2 build -a -c ./pkg/mxutil` three runs:
`SovReleaseDead`, `Ensure__string`, `(*joinError).Error`. It fails even compiling
`mxutil` in isolation, and crosses packages (`errors`, `mxutil`, `math`).

Two measurements pin the cause:
- `mxc-q1 build -a -c ./pkg/mxutil` ×5 → **exit 0 every time** (35 s). `mxc-q1` is
  correct; `mxc-q2` is broken.
- `mxc-q1 build -a -no-main-arena -o mxc-q2 ./_mxc_stage4` twice →
  **identical sha256 (`04682894…`)**. `mxc-q1`'s output is deterministic.

So `mxc-q1` *deterministically* miscompiles some construct, producing an `mxc-q2`
that reads **uninitialized memory** (the garbage varies with ASLR, hence a
different failing member each run). The whole `_mxc_stage4` diff against the
known-good `f7be4192` is 163 added lines, all of them correct (dot-import
machinery byte-identical to the pre-removal `312e469e`; the `one[0]=f` check
reuse is safe — the checks are readers). The divergence is a latent
miscompilation in `mxc-q1`'s codegen that compiling the dot-imported compiler
source first exercises.

**ROOT CAUSE FOUND (2026-11-19): the return relocation of an interface-keyed map.**
A minimal repro compiles to `BAD` on `mxc-q1` and `OK` on legacy:

    type K interface{ Key() (s string) }
    type KK struct{ n string }
    func (k *KK) Key() (s string) { return k.n }
    type H struct{ m map[K]int32 }
    func mk(k K) (h *H) { h = &H{m: map[K]int32{}}; h.m[k] = 7; return h }
    func main() { k := &KK{n:"kk"}; h := mk(k); if h.m[k] == 7 { "OK" } else { "BAD" } }

Scope, each compiled and run on both compilers:
- `map[string]int32` returned in a struct → `OK` on both (plain map return fine);
- `map[string]V` (string key, interface *value*) returned → `OK` on both;
- `map[K]int32` (interface *key*, int value) returned → **`BAD` on mxc-q1**, `OK` on legacy.

So `mxc-q1` miscompiles the **return-protocol deep-copy of a map whose KEY is an
interface**: the entry is lost after the return. That is exactly
`fb.vars map[Object]SSAValue` (interface key) built by `newSSAFuncBuilder`; the
corrupt map then yields the `nil SSA operand` in `buildIdent` (`dbg=key`/`dbg=data`
captured by instrumenting `failNilOperand`).

**Refined by instrumentation (2026-11-20).** Temporary debug prints in
`src/runtime/codec.mx` proved the codec and type descriptor are *identical and
correct* in both compilers for `map[K]int32`: `keySize=16`, `valSz=4`,
`alg=2` (interface), and the key slot's `{typecode,data}` pointers are both
non-null at encode time. So the defect is NOT the codec's raw-copy of the
interface key (its pointers are stable across the return). The divergence is
deeper, in the **compiler-emitted** map/interface codegen — map creation,
`hashmapInsert`, `hashmapLookup`, or the `*KK → K` interface boxing — where
stage4 emits something legacy does not. Next step: diff stage4 vs legacy
emitted IR for the minimal repro's map insert/lookup/boxing.

The repro harness lives at `~/mxc-builds/retifif-test/` (interface→interface map)
and `~/mxc-builds/scopeA/` (`map[K]int32`, the minimal case). Next step: find where
stage4's return/map relocation emits the interface-key deep-copy and compare with
legacy — the divergence is the missing key relocation. The re-bootstrap stops at
`mxc-q2`; fixpoint is not reached.

## 1. What the manual mode actually did (two effects)

`ManualArenaEnter(a)` did exactly two things. Each gets a *replacement*, not a
rename.

- **Effect A — "helpers allocate into the phase arena".** It set a global so
  `FnArenaPush`/`FnArenaPop` became no-ops; every nested helper's `&T{}` /
  `[]T{}` / map literal therefore landed in `a` instead of a transient frame.
  *Replacement:* **explicit arena threading**. Constructors that build
  cross-frame objects (`NewTypeName`, `NewNamed`, `NewScope`, `NewTCFunc`,
  `NewTypeParam`, `Scope.Insert`, map creation, string copies) take the
  destination `*Arena` and allocate through `runtime.ArenaAlloc(a, size)` +
  manual init — exactly the pattern already landed in
  `src/encoding/asn1/typeinfo.mx` (`makeZero`/`arenaBytes`/`makeSliceOf`).

- **Effect B — "phase-arena pointers are stable (alias, don't copy)".**
  `codecInManualArena`/`codecInManualFrame` made the return protocol alias
  pointers into the phase arena. *Replacement depends on the arena:*
  - **Root arena**: the codec already aliases root pointers
    (`codecIsStableArenaAddr` root check, codec.mx:227). Nothing to do — the
    manual-arena codec effect was redundant for root phases.
  - **Sovereign-owned data**: already aliased by the sovereign machinery
    (`SovereignRegStable`, `codecSovDataAlias`).
  - **Scratch/probe arenas** (probe parse, check arena, per-request arenas):
    these must *not* be stable — they must die. Build in scratch, copy the
    result into the destination, free the scratch. No stability needed.

### 1.1 The two experiments that failed were different bugs

- `measureDispFingerprint` (main.mx:7765) uses `SetCurrentArena` and **that is
  the working shape**: save → `SetCurrentArena(scratch)` → build → copy result
  out → restore → `ArenaFree`. The earlier attempt wrapped the same body in
  `ManualArenaEnter`/`Exit`; `ManualArenaExit` set the global `manualArena` to
  nil when there had been none, leaving later passes with no arena at all. That
  is a manual-mode defect, not evidence against `SetCurrentArena`.
- The type-graph retarget (`SetCurrentArena(graphArena)` across package
  boundaries) failed for a different reason: map keys pointed into a released
  frame. That is an Effect-A threading problem, solved by allocating the graph
  in a persistent arena, not by the arena-switch mechanism.

## 2. Manual-arena call-site inventory (10 files, 124 references)

Per-file counts (verified against the tree):

| file | refs | bucket |
| --- | --- | --- |
| `src/runtime/alloc.mx` | 50 | 1: delete |
| `src/runtime/codec.mx` | 20 | 1: collapse to root + sovereign checks |
| `_mxc_stage4/ir_typecheck.mx` | 20 | 2: explicit `ArenaAlloc` |
| `_mxc_stage4/ssa_builder.mx` | 13 | 3: scratch + copy-out |
| `_mxc_stage4/ir_emit.mx` | 6 | 3: thread `fnArena` explicitly |
| `src/net/http/chanpool.mx` | 4 | 3: per-request scratch + copy-out |
| `_mxc_stage4/main.mx` | 4 | 2: explicit `ArenaAlloc` |
| `pkg/types/tc_universe.mx` | 3 | 2: explicit `ArenaAlloc` |
| `src/net/http/chanpath.mx` | 2 | 3: per-request scratch + copy-out |
| `_mxc_stage4/ir_deepcopy.mx` | 2 | 3: scratch + copy-out |

Appendix A lists all 124 sites with their disposition.

**Bucket 1 deletion inventory is nine names plus three mechanisms that are not
names.** Besides the identifiers, deleting the mode must also handle:

- `evEnter`/`evExit` (alloc.mx:657–658) and their `curEvNote` calls
  (alloc.mx:4975, 5015): the debug ring's kind encoding. Renumber the remaining
  kinds deliberately, or leave the two values as documented holes.
- `SovereignMarkScratch`'s guard `if domainRoot == nil || manualArena != nil {
  return }` (alloc.mx:548). Removing the mode makes scratch marking
  **unconditional**. That is a semantic change, not a deletion: it changes
  which frames the codec treats as transient during a store-back. It needs its
  own verification, not a mechanical edit.
- `manualFrame` is currently set by `SovereignSetArena` (alloc.mx:4376) as well
  as by `ManualArenaEnter`. That marking folds into `fnBorrow`, which is the
  real "this slot is a borrow" signal.

## 3. Recursion inventory and conversion strategy

**R1 — the parser** (`pkg/syntax/`, 4840 lines) is the flagship: mutually
recursive descent — `expr → binaryExpr → unaryExpr → operand → pexpr →
complitexpr`, `type_ ↔ typeOrNil ↔ typeInstance`, `stmtList → stmtOrNil`, the
whole `parse_*.mx` family. Convert to an **explicit parse-frame stack + one
dispatch loop** (a trampoline). Each `Parser` method becomes a pushed frame
{kind, node, sub-cursor, continuation}; the loop pops and steps until the stack
drains. Precedence-climbing `binaryExpr` is already a loop; only the *descent*
becomes explicit. Node allocation already goes through `p.Arena`
(`nodeAlloc`), so results land in the parse arena directly — no change there.

**R2 — type walks** (`pkg/types/tc_*.mx`, `_mxc_stage4/ir_typecheck.mx`). The
names are: `Assignable` (`pkg/types/tc_assign.mx:214`), `untypedAssignable`
(tc_assign.mx:336), the per-type `Underlying()` methods plus `SafeUnderlying`
(tc_types.mx:602), `ObjectType` (tc_object.mx:20), `isStructType`
(tc_expr.mx:7). `type1`, `isAssignableTo` and a function named `resolve` do not
exist anywhere in the tree; they were go/types vocabulary, not this compiler.
Bounded structural descent over a type descriptor (depth = type depth, not
input) stays as a loop; descent over *expression trees* (unbounded) becomes an
explicit stack.

**R3 — SSA + IR emit** (`ssa_builder.mx` 12 124 lines, `ir_emit.mx` 4841,
`ir_deepcopy.mx`, `ir_scope.mx`, `ir_iface.mx`): expression/statement lowering
recurses over the AST. Convert to explicit work stacks, one frame per lowering
pass, scratch reused. `ir_deepcopy` (encode/decode graph walk) becomes an
explicit stack with a seen-set (it already has one for cycles).

**Memory rule for every converted loop** (the shared-frame hazard): a `goto`
loop cannot give each "iteration" its own scope the way recursion did. So the
body reuses scratch: one cursor buffer re-zeroed each pass, one element buffer
reused, results appended into the destination arena only. Growth inside the
loop goes through a *free function* (its own frame arena dies each call) or is
pre-sized, per the buffer-growth discipline. The loop frame's arena stays flat;
only the result structure grows.

## 4. Sequencing and current state

**P0 — restore the bootstrap (done, prerequisite).** Commit `8d9a6a3e`
("remove dot and blank import support") asserted neither was used anywhere in
the tree. That was false: 21 files of `_mxc_stage4` imported
`. "moxielang.dev/pkg/types"`, and the compiler's own typechecker rejected them.
At HEAD no stage4 could build the compiler (`; dot and blank imports are not
supported: import moxielang.dev/pkg/types` followed by hundreds of
`; undefined: Type|Scope|TCPackage|...`; exit 1), and only a pre-`8d9a6a3e`
`legacy/moxie` could produce a binary at all. Fixed by qualifying all 3 042
references to the 198 exported `pkg/types` names (21 files, +2359/−2355 lines),
adding the ordinary `"moxielang.dev/pkg/types"` import, and repairing two
scanner misses (`ssa_types.mx:103` interface method `String()`, and a
loop-body slice literal at `ssa_builder.mx:479` that the sovereign-scratch rule
rejects). Verified: `legacy/moxie build -a ./_mxc_stage4` exits 0 in 144 s and
produces `mxc-q1`; the full q-chain is §5.

1. **Finish the asn1 parser — DONE (`f882323a`).** `parseFieldUnsafe` is now a
   dispatch loop over an explicit `parseFrame` stack; `parseFrameInit` does one
   value up to its first descent; `parseSeqSetup` is the non-recursive body of
   the old `parseSequenceOfUnsafe`. No `ManualArenaEnter/Exit` remains in the
   package. Verified through `legacy/moxie build -a ./src/encoding/asn1`
   (typechecks and compiles to the link stage; only the expected `no main.main`
   for a library). The stage4 `-c` gate is blocked by §0.2.
2. **Parser (R1)** → iterative descent. Verify the compiler still compiles
   itself (legacy build), then round-trips real sources.
3. **Type graph (Bucket 2 + R2)** → explicit `ArenaAlloc` + iterative walks.
   This unblocks manual-arena removal for the compiler (the previous
   retarget-only attempt crashed here: map keys pointed into a released frame).
4. **Emit/SSA/deepcopy (Bucket 3 + R3) — BLOCKS THE GATE, do first.** The
   `ssaFuncBuilder` sovereign-arena accumulation of §0.2. Either the proper
   scratch-in-free-helpers fix, or the §0.2 segmented-build / cache-relaxation
   divert. This phase must land before any stage4 `-c` gate can pass.
5. **net/http (Bucket 3)** → scratch + copy-out, keeping no-accumulation.
6. **Delete the runtime machinery (Bucket 1) + collapse the codec checks.**
   Last: it can only compile once every caller is converted.
7. **Forbid the vocabulary**: a build-time check (`tests/restrictions/`) that
   greps the tree for the nine identifiers and fails if any reappear. The word
   `arena` itself stays — it names the automatic features
   `ArenaAlloc`/`ArenaNew`/`ArenaOwning` and the sovereign arena.
8. **Re-bootstrap + verify**: legacy → stage4 → fixpoint
   (`stageN == stageN+1`), bake runtime, rebuild morly + smesh wasm, load-test.
   Measure peak RSS and arena accounting — the point is to *see* the
   allocator's real behaviour without manual mode and recursion masking it.

Each phase repeats the wood-law check before it is called done: "does
`legacy/compiler/compiler.go` implement the same behaviour?" For P0 the answer
is yes by construction (the legacy loader already rejects dot imports, and
qualification is source-level).

## 5. Baseline (pre-change, measured 2026-11-19)

Recorded so §6's numbers have a scale. `mxc-r140` is the last stage4 built
before this work.

**Box cap caveat.** `scripts/moxbox.sh` currently sets `MemoryMax=2G` /
`MemoryHigh=1900M`, a recorded temporary exception for app builds (the emitter's
per-fragment scratch, region.md 0.3v). The plan's "1 GB kill" is therefore a
**2 GB** kill today. The self-build belongs at 1 GB: when this plan's emit work
lands, restore `MEM=1G`/`HIGH=900M` and re-measure, because a self-build that
only fits in 2 GB is a finding about the emitter, not a baseline.

| measurement | value |
| --- | --- |
| `mxc-r140 build -c ./src/encoding/asn1` (boxed) | exit 0, 448 s cold, 41 packages / 48 objects, RSS 265 MB at `built`, root 81/97 MB |
| `mxc-r140 build -a -no-main-arena ./_mxc_stage4` (boxed) | **exit 1**, `dot and blank imports are not supported` + N × `undefined:`; the pre-P0 tree could not self-build |
| `legacy/moxie build -a -o mxc-q1 ./_mxc_stage4` (unboxed, the bootstrap exception) | exit 0, 144 s, 12 154 752-byte binary |
| stage4 self-build `mxc-q1 build -a -no-main-arena -o mxc-q2` (boxed) | see the q-chain log; fixpoint is the gate |
| relay under load (morly, region.md 0.3ai) | ~110 MB RSS, `/proxy/` HTTP 200 sustained |

There is no older self-build number to compare against: the last tree that
self-built predates `8d9a6a3e`, so "the compiler used to take X minutes/RSS"
would be recollection, not measurement.

## 6. Verification gates (Reporting Completion)

- Each phase: `scripts/moxbox.sh mxc build -c <pkg>` exits 0; runtime/compiler
  phases additionally pass the boxed self-build.
- Bootstrap fixpoint: `sha256sum mxc-stage4-N mxc-stage4-N+1` matches (or the
  documented `s2 == s3 == s4` arrival).
- morly + smesh build and run; relay load test; record `MemoryPeak` and the
  arena totals **against §5**, not against a feeling.
- A 1 GB kill is a finding (which arena grew), not an excuse to raise the cap.
- The vocabulary gate of §4.7 exits non-zero if any of the nine identifiers
  reappears.

## Appendix A — per-site disposition (124 sites)

`delete` = Bucket 1 runtime machinery; `thread (ArenaAlloc)` = Effect-A
replacement by explicit arena parameter; `thread fnArena` = the arena is
already explicit at the call site and only the mode switch goes away;
`scratch+copy-out` = build in a scratch arena, copy the result into the
destination, free the scratch.

| site | source line | disposition |
| --- | --- | --- |
| `_mxc_stage4/ir_deepcopy.mx:261` | runtime.ManualArenaEnter(cctx.recvClassArena) | scratch+copy-out |
| `_mxc_stage4/ir_deepcopy.mx:269` | runtime.ManualArenaExit(cctx.recvClassArena) | scratch+copy-out |
| `_mxc_stage4/ir_emit.mx:1022` | runtime.ManualArenaEnter(fnArena) | thread fnArena |
| `_mxc_stage4/ir_emit.mx:1024` | runtime.ManualArenaExit(fnArena) | thread fnArena |
| `_mxc_stage4/ir_emit.mx:1056` | runtime.ManualArenaEnter(fnArena) | thread fnArena |
| `_mxc_stage4/ir_emit.mx:1069` | m0 := runtime.ManualFrameDepth() | thread fnArena |
| `_mxc_stage4/ir_emit.mx:1086` | m1 := runtime.ManualFrameDepth() | thread fnArena |
| `_mxc_stage4/ir_emit.mx:1221` | runtime.ManualArenaExit(fnArena) | thread fnArena |
| `_mxc_stage4/ir_typecheck.mx:1216` | // ManualArenaEnter, not SetCurrentArena: FnArenaPush ignores the current | comment: delete or reword |
| `_mxc_stage4/ir_typecheck.mx:1218` | runtime.ManualArenaEnter(runtime.RootArena()) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1220` | runtime.ManualArenaExit(runtime.RootArena()) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1269` | runtime.ManualArenaEnter(scan) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1272` | runtime.ManualArenaExit(scan) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1291` | runtime.ManualArenaEnter(cctx.genericArena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1292` | defer runtime.ManualArenaExit(cctx.genericArena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1611` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1618` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1649` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1745` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1775` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1785` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1788` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1806` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1840` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1857` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1859` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1885` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/ir_typecheck.mx:1901` | runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/main.mx:5378` | runtime.ManualArenaEnter(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/main.mx:5379` | defer runtime.ManualArenaExit(arena) | thread (ArenaAlloc) |
| `_mxc_stage4/main.mx:7786` | // attempt used ManualArenaEnter/Exit, and ManualArenaExit sets the global | comment: delete or reword |
| `_mxc_stage4/main.mx:7787` | // manualArena to nil when there was none before, leaving later passes with | comment: delete or reword |
| `_mxc_stage4/ssa_builder.mx:224` | // member's slot, the member's own ManualArenaExit found a different arena ... | comment: delete or reword |
| `_mxc_stage4/ssa_builder.mx:279` | runtime.ManualArenaEnter(cctx.compileArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:314` | runtime.ManualArenaExit(cctx.compileArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:365` | runtime.ManualArenaExit(a) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:367` | runtime.ManualArenaEnter(a) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:372` | // the ManualArenaEnter immediately before each check: one frame per check, so | comment: delete or reword |
| `_mxc_stage4/ssa_builder.mx:377` | runtime.ManualArenaExit(a) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:484` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:487` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:490` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:493` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:496` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `_mxc_stage4/ssa_builder.mx:508` | runtime.ManualArenaEnter(checkArena) | scratch+copy-out |
| `src/net/http/chanpath.mx:436` | runtime.ManualArenaEnter(arena) | scratch+copy-out |
| `src/net/http/chanpath.mx:438` | runtime.ManualArenaExit(arena) | scratch+copy-out |
| `src/net/http/chanpool.mx:283` | runtime.ManualArenaEnter(arena) | scratch+copy-out |
| `src/net/http/chanpool.mx:289` | runtime.ManualArenaExit(arena) | scratch+copy-out |
| `src/net/http/chanpool.mx:296` | runtime.ManualArenaExit(arena) | scratch+copy-out |
| `src/net/http/chanpool.mx:319` | runtime.ManualArenaExit(arena) | scratch+copy-out |
| `src/runtime/alloc.mx:53` | // manualFrame has bit i set when fnStack[i] was pushed by ManualArenaEnter, | comment: delete or reword |
| `src/runtime/alloc.mx:55` | // rather than through the single `manualArena` global. The two can disagree | comment: delete or reword |
| `src/runtime/alloc.mx:57` | // manualArena != fnStack[fnTop]), and when they do, every pointer into the | comment: delete or reword |
| `src/runtime/alloc.mx:59` | manualFrame []uint64 | delete |
| `src/runtime/alloc.mx:67` | manualStack []*Arena // stack of previous manual arenas for nested manual p... | delete |
| `src/runtime/alloc.mx:68` | manualTop int32 | delete |
| `src/runtime/alloc.mx:354` | // manualArena is the current manual compile arena (set by ManualArenaEnter, | comment: delete or reword |
| `src/runtime/alloc.mx:360` | var manualArena *Arena | delete |
| `src/runtime/alloc.mx:445` | dr.manualFrame = rawSliceU64(p, (fnStackMax+63)/64) | delete |
| `src/runtime/alloc.mx:449` | dr.manualStack = rawSliceArena(p, fnStackMax) | delete |
| `src/runtime/alloc.mx:505` | if manualArena != nil { | delete |
| `src/runtime/alloc.mx:506` | return manualArena | delete |
| `src/runtime/alloc.mx:524` | if manualArena != nil { | delete |
| `src/runtime/alloc.mx:528` | // ManualArenaExit or SovereignRestoreArena. Popping one here means the | comment: delete or reword |
| `src/runtime/alloc.mx:533` | if domainRoot.manualFrame[domainRoot.fnTop>>6]&(1<<(domainRoot.fnTop&63)) !... | delete |
| `src/runtime/alloc.mx:548` | if domainRoot == nil | delete |
| `src/runtime/alloc.mx:597` | // FnStackDepth reports the function arena stack's depth, and ManualFrameDepth | comment: delete or reword |
| `src/runtime/alloc.mx:628` | func ManualFrameDepth() (n int32) { | delete |
| `src/runtime/alloc.mx:632` | return domainRoot.manualTop | delete |
| `src/runtime/alloc.mx:657` | evEnter = 1 // ManualArenaEnter: manual frame pushed | delete |
| `src/runtime/alloc.mx:658` | evExit = 2 // ManualArenaExit: manual frame popped | delete |
| `src/runtime/alloc.mx:1407` | if manualArena == a { | delete |
| `src/runtime/alloc.mx:3007` | for i := int32(0); i < domainRoot.manualTop; i++ { | delete |
| `src/runtime/alloc.mx:3008` | if codecArenaContains(domainRoot.manualStack[i], p) { | delete |
| `src/runtime/alloc.mx:3012` | if codecArenaContains(manualArena, p) { | delete |
| `src/runtime/alloc.mx:3921` | if manualArena == oldData { | delete |
| `src/runtime/alloc.mx:3922` | manualArena = nd | delete |
| `src/runtime/alloc.mx:3924` | for i := int32(0); i < domainRoot.manualTop; i++ { | delete |
| `src/runtime/alloc.mx:3925` | if domainRoot.manualStack[i] == oldData { | delete |
| `src/runtime/alloc.mx:3926` | domainRoot.manualStack[i] = nd | delete |
| `src/runtime/alloc.mx:4376` | domainRoot.manualFrame[i>>6] | delete |
| `src/runtime/alloc.mx:4399` | domainRoot.manualFrame[i>>6] &^= 1 << (i & 63) | delete |
| `src/runtime/alloc.mx:4961` | // ManualArenaEnter routes an entire phase (including nested helper calls) ... | comment: delete or reword |
| `src/runtime/alloc.mx:4966` | func ManualArenaEnter(a *Arena) { | delete |
| `src/runtime/alloc.mx:4977` | // Mark the slot: manualFrame is "this slot was pushed by ManualArenaEnter", | comment: delete or reword |
| `src/runtime/alloc.mx:4978` | // and codecInManualFrame answers stability from it. Without the bit a phase | comment: delete or reword |
| `src/runtime/alloc.mx:4984` | domainRoot.manualFrame[i>>6] | delete |
| `src/runtime/alloc.mx:4985` | if domainRoot.manualTop < int32(len(domainRoot.manualStack)) { | delete |
| `src/runtime/alloc.mx:4986` | domainRoot.manualStack[domainRoot.manualTop] = manualArena | delete |
| `src/runtime/alloc.mx:4987` | domainRoot.manualTop++ | delete |
| `src/runtime/alloc.mx:4989` | manualArena = a | delete |
| `src/runtime/alloc.mx:4992` | // ManualArenaExit leaves manual-arena mode and pops the phase frame. | comment: delete or reword |
| `src/runtime/alloc.mx:4993` | func ManualArenaExit(a *Arena) { | delete |
| `src/runtime/alloc.mx:5006` | if domainRoot.manualFrame[i>>6]&(1<<(i&63)) == 0 | delete |
| `src/runtime/alloc.mx:5009` | // Every ManualArenaExit caller passes the arena it entered, so a different | comment: delete or reword |
| `src/runtime/alloc.mx:5017` | domainRoot.manualFrame[i>>6] &^= 1 << (i & 63) | delete |
| `src/runtime/alloc.mx:5019` | if domainRoot.manualTop > 0 { | delete |
| `src/runtime/alloc.mx:5020` | domainRoot.manualTop-- | delete |
| `src/runtime/alloc.mx:5021` | manualArena = domainRoot.manualStack[domainRoot.manualTop] | delete |
| `src/runtime/alloc.mx:5023` | manualArena = nil | delete |
| `src/runtime/codec.mx:163` | // codecInManualArena reports whether p lives in the arena `manualArena` na... | comment: delete or reword |
| `src/runtime/codec.mx:164` | func codecInManualArena(p uintptr) (ok bool) { | delete |
| `src/runtime/codec.mx:165` | if domainRoot == nil | delete |
| `src/runtime/codec.mx:168` | return codecArenaContains(manualArena, p) | delete |
| `src/runtime/codec.mx:171` | // codecInManualFrame reports whether p lives in any frame that ManualArena... | comment: delete or reword |
| `src/runtime/codec.mx:173` | // phase because ManualArenaExit releases it and that is not a return. Such an | comment: delete or reword |
| `src/runtime/codec.mx:177` | // This is a property of the SLOT, not of the `manualArena` global. The two... | comment: delete or reword |
| `src/runtime/codec.mx:179` | // printed manualArena != fnStack[fnTop] on 137 of 137 encodes, so pointers... | comment: delete or reword |
| `src/runtime/codec.mx:190` | func codecInManualFrame(p uintptr) (ok bool) { | delete |
| `src/runtime/codec.mx:191` | if domainRoot == nil | delete |
| `src/runtime/codec.mx:195` | if domainRoot.manualFrame[i>>6]&(1<<(i&63)) == 0 { | delete |
| `src/runtime/codec.mx:230` | if codecInManualFrame(p) { | delete |
| `src/runtime/codec.mx:597` | if !codecIsStableAddr(uintptr(p)) && !codecInManualArena(uintptr(p)) { | delete |
| `src/runtime/codec.mx:600` | return codecInManualArena(uintptr(p)) | delete |
| `src/runtime/codec.mx:665` | if !codecIsStableAddr(uintptr(it.value)) && !codecInManualArena(uintptr(it.... | delete |
| `src/runtime/codec.mx:668` | if codecInManualArena(uintptr(it.value)) { | delete |
| `src/runtime/codec.mx:1196` | // return inside the phase releases it (ManualArenaExit does, and that is | comment: delete or reword |
| `src/runtime/codec.mx:1203` | !(sl.length > 0 && !codecInManualFrame(uintptr(unsafe.Pointer(sl.ptr))) && | delete |
| `src/runtime/codec.mx:1250` | // the whole phase arena lives until ManualArenaExit, which is not a | comment: delete or reword |
| `src/runtime/codec.mx:1254` | if codecInManualArena(uintptr(p)) | delete |
| `pkg/types/tc_universe.mx:145` | // first package that reached IR emit. ManualArenaEnter is the mechanism, | comment: delete or reword |
| `pkg/types/tc_universe.mx:148` | runtime.ManualArenaEnter(runtime.RootArena()) | thread (ArenaAlloc) |
| `pkg/types/tc_universe.mx:150` | runtime.ManualArenaExit(runtime.RootArena()) | thread (ArenaAlloc) |
