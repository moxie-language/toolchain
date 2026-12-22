# Plan: the member as the unit of compilation

Status: survey and map, 2026-12-21. No code changes. This is the decomposition
study that [plan-stage4-split.md](plan-stage4-split.md) §6 defers ("member-level
parallelism ... the next lever"). It answers three questions: what the smallest
independently compilable piece is, what that piece needs from the rest of the
compiler, and which mechanism can run one piece per worker.

## 0. The answer

The smallest independently compilable piece is **one function body**. The
profile of record has 4723 of them, and 1352 of those are in `main` at the tip
[plan-nano-moxie.md](plan-nano-moxie.md) §1 records. The unit already
exists in the code: `emitAllFunctions` builds, checks, emits and drops exactly
one member at a time, in its own arena, and `emitBuiltMember` resets every
per-member field afterwards. Nothing below it is independent: a basic block is
joined to its neighbours by phi nodes and by one SSA register namespace, so a
body is the smallest thing that can be renumbered on its own.

The piece count is not the scheduling unit. A clang invocation costs 40-70ms
measured on a trivial module, so one module per body would add about 235s of
process overhead across the profile's 4723 members. The scheduling unit is a
**package-affine chunk** of members sized to a few seconds of work.

The gate is not granularity, it is the package's declaration state. A body can
be built only against its package's full declaration graph (types, signatures,
method sets, generic declarations, unexported names included). Today that graph
lives only in the compiling domain's arena and is reached by typechecking the
package. Any scheme that puts two members of one package in two domains must
either re-derive that state (re-typecheck) or inherit it (fork). Section 6
prices the three mechanisms.

## 1. What the numbers say

### 1.1 The profile of record

From the timestamped `-j 1` profile of `mxc-fix1` (the source of every ratio
below; the log itself has since been overwritten in `~/ngwork/tmp/`):

| quantity | value | share |
| --- | --- | --- |
| wall | 1482.1s | |
| package work | 1394s | 94% of wall |
| member loop | 1349.9s | 96.8% of package work |
| dependency chain through packages | 1247.7s | 89% of package work |
| members | 4723 | |
| member median | 0.02s | |
| largest member | 20.9s | 1.4% of the build |

Two workers give 1247.7s against 1394s, a 10% gain. A third worker gives
nothing. That is the signature of a chain-bound schedule, and the chain exists
because the scheduling unit is the package.

At member granularity the chain stops being a scheduling constraint. A package's
members have no order between them, so `main`'s 536.8s (43% of the chain, 1352
members) becomes 1352 independent pieces averaging 0.4s.

What remains of the chain is the **declaration** DAG: a package's declarations
need its imports' exports, which is a real edge. No one has measured that pass
in isolation. See §9 gate 0.

### 1.2 Measurements taken for this survey

| quantity | value |
| --- | --- |
| clang `-emit-llvm -c` on a 246-byte `.ll`, 5 runs | 0.04-0.07s |
| cached package bitcode, 49 files | 19.0MB total, median 33KB, max 10.6MB |
| members per package, 55-package build | median 27, p90 242, max 1307 |
| members per package, 17-package build | median 33, p90 238, max 1285 |

The distribution is what decides the chunking policy: most packages are one
chunk, a few are 10-60 chunks.

### 1.3 What is not measured, and is therefore the first task

1. The declaration pass as a fraction of a package's compile. Everything in §6
   turns on this number.
2. The split of a member's time into build, checks and emit. `MOXIE_TIME_DIAG`
   already prints it (`TB nf=... build= checks= emit= tail=`), and no log in the
   tree was produced with it on.
3. The sovereign drain's share of the member loop. One comment in
   `ir_emit.mx` records 126ms/member on `runtime` and 227ms/member on `math`,
   251s of a 583s member total. If that ratio still holds, the largest single
   per-member cost is arena maintenance, not compilation, and more workers
   multiply it.
4. The absolute build time. Two numbers are in the record: 1482.1s (the
   profiled `-j 1` run) and 159s for a cold self-build at `bd94d137`
   ([plan-nano-moxie.md](plan-nano-moxie.md) §0). They are nine times apart and
   this survey does not reconcile them. Every ratio above is from the profiled
   run.

## 2. The data structures, by lifetime

`L` is lifetime: `W` whole build, `P` package, `M` member.

| structure | where | L | read by | written by |
| --- | --- | --- | --- | --- |
| `bst` buildState | `main.mx` | W | everything | startup, then read-only |
| `cctx` compileContext | `ir_typecheck.mx` | mixed | everything | every phase |
| `types.Universe` + `Registry` | `pkg/types` | W | type resolution | prepass, lazily loaded from `.mxh` |
| `typeDB` | `type_db.mx` | W | dispatch, checks | prepass from `.mxh`, edges added at conversion sites |
| dispatch index (`dispIfaceMethods`, `dispMethodsByPkg`, `dispProviders`, `dispCache`) | `cctx` | W | every dispatch emit | prepass only, then read-only |
| `pkgInfo` list | `main.mx` | W | scheduler | `resolveAll` only |
| `types.TCPackage` graph | per package arena | P | its own compile | typecheck |
| `.mxh` text | cache dir | W (durable) | every importer, every worker | typecheck |
| `SSAPackage` + member table | per package arena | P | emitter | `CreatePackage` |
| `SSAFunction` body | member arena | M | checks, emitter | `BuildBody`, dropped after emit |
| `irEmitter` | its sovereign arena | P | emitter | per member, reset per member |
| package accumulators: `extDecls`, `extGlobals`, `pendTypeDescs`, `strConst`, `arrConsts`, `definedSyms`, `globalTypes`, `dispCache`, `wasmAttrs` | `irEmitter` | P | data-module emit | **every member** |
| `cstate` (`pendingIface`, `coverNames`, `tailDepth`, locks) | `cstate.mx` | W | checks | per member |
| `workerMeta` bytes | ring | P | worker | parent, once per worker |
| `initAll` symbol list | `main.mx` | W | link | after all packages |
| scratch `.ll`/`.bc`/`.o` | tmpdir | P | clang, link | per package |

The row that matters is the package accumulators. They are the only state that
crosses member boundaries today, and they are what has to be redesigned before
two members of one package can run in two domains: today each is a mutable table
in the emitter, updated by every member and read once at the end.

## 3. The couplings, and what each one costs to break

| coupling | today | to make a member independent |
| --- | --- | --- |
| member -> package declarations | read-only after `CreatePackage` | nothing; already a barrier only at package granularity |
| member -> package globals | `globalTypes` refined by every body, first writer wins; definitions emitted after the loop | replace first-writer-wins with a total merge over contributions keyed by member name |
| member -> string constants | package-global index `len(strConst)+len(pendStrConsts)`, assigned in emit order | per-module private constants, numbered within the module |
| member -> type descriptors | named `@reflect/types.<tail>`, deduped by `linkonce_odr` across packages already | emit in the data module, or duplicate in member modules; link dedups |
| member -> dispatch arms | whole-link arm set from the prepass, folded into the cache key (`dispFP`) | nothing; it is read-only bytes, already measured per package |
| member -> `__varinit` injection | `injectVarInitCalls` rewrites `main`, `domainVarsHook`, `pkgVarInit` at build time | per-member input: the fact that this body is one of the three |
| member -> generics | `BuildBody` creates monomorphised clones as new members of the owning package, possibly of another package | dynamic work generation: a clone is a new work item, and the clone registry must have one owner |
| member -> checks | `checkIfaceAssignments` drains `cstate.pendingIface`, filled by this body | per-domain `cstate`; already per member otherwise |
| package globals -> all members | type refinement is a reduction over every body | a reduction, not a barrier: each worker ships (global, type) pairs, the parent merges |
| dispatch index -> all packages | prepass types every package, then reads the `.mxh` back | barrier, whole program, unavoidable |
| `initAll` -> all packages | ordered init symbols, generated after every package | barrier, cheap |

Two of these are real barriers (dispatch index, `initAll`) and both are already
outside the package loop. The rest are reductions or per-module renames.

## 4. The lattice

| level | unit | count | input | output | independent? |
| --- | --- | --- | --- | --- | --- |
| L0 | whole program | 5 | source tree | link set, universe, init order | serial |
| L1 | package declaration pass | ~40 | source + imports' `.mxh` | decl graph, `.mxh`, member table | yes, over the import DAG |
| L2 | **member body** | **4723** | package decl graph + body source | one `.ll` fragment + contributions | **yes** |
| L2a | type descriptor | per named type, thousands | type graph | one named global | yes, but too small to schedule |
| L2b | string literal | per literal, thousands | body | one private global | yes, too small |
| L2c | generic instance | hundreds | generic + type args | a new L2 unit | generated during L2 |
| L3 | package data module | ~40 | merged L2 contributions | globals, descriptors, constants | after L2 for its package |
| L4 | object file | chunks, ~350-700 | one module | `.bc` then `.o` | yes, already pooled |
| L5 | link | 1 | all objects | binary | serial |

The maximum number of independently compilable pieces is L2: 4723, of which
1352 are in one package. L2a/L2b/L2c exist but are not schedulable units: they
are emitted into an L2 module anyway, so splitting them out costs a process per
literal and buys nothing.

**The scheduling unit is not the atom.** A chunk is a contiguous run of one
package's members in member-name order, and its boundary is a cost budget, not a
member count. The distribution is skewed (median 20ms, mean 0.286s), so a
count-based rule makes either 200-member chunks of tiny bodies or a chunk that is
one 20.9s body. The proxy available at scheduling time is the body's source
extent, which the declaration pass already has; the calibration is gate 0's
build/emit split. Consequences:

- a 2-4s budget gives ~350-700 chunks for the profile, and one clang module per
  chunk costs 17-35s of CPU across the build, 1-3% of the pool.
- a chunk is package-affine, so the cache key stays per package plus a member
  range, and a data module still belongs to exactly one package.
- the cache gets **finer for free**: today one edited function invalidates the
  package's whole `.bc` (the largest cached one is 10.6MB) and, for `main`,
  536s of work; per-chunk caching recompiles one chunk.

## 5. What the atom needs, exactly

A member work item is:

```
{ pkgKey, memberName, chunkIndex, chunkMembers }
```

and the executing domain must hold:

1. **the package's declaration graph**: every type, const, var, func and method
   declaration of the package, including unexported names, with signatures,
   fields, method sets and generic declarations. This is the expensive one.
2. **the import closure's exports**: already the `.mxh` set, already loaded per
   worker (`workerLoadLinkSet`).
3. **the body's source or AST**: today the body is found by name in the
   package's concatenated `syntax.File` (`pb.funcDecls`), so the unit needs the
   file's parse tree. The source is on disk; the parse is not free.
4. **the dispatch index** for the whole link: read-only, already serialized as
   text, already per-worker.
5. **the generic declarations of the import closure**: today obtained by
   `concatSources` + `ScanGenericDecls` for every package at worker startup.

It produces:

1. one LLVM module fragment (the `define` plus the named types it uses, the
   declares it references, its private constants);
2. a contribution record: the (global, LLVM type) pairs its bodies refined, and
   any generic instance it created. Descriptors are emitted into its own module
   (`linkonce_odr` dedups at link) and string constants are already
   `private global @.str.<n>` per module, so neither crosses the boundary.

## 6. The three mechanisms

### M1 - fork per chunk

The parent reaches the end of a package's declaration pass with its arena stack
and the type graph live, is single-threaded at that instant, and forks one child
per chunk. The child builds and emits its members, writes the module and the
contribution record, `_exit`s. The parent waits, merges, emits the data module,
links.

- Cost: one `fork` per chunk (page-table copy of a 300-500MB process, order of
  milliseconds), then COW only for the pages the child writes, which are its
  own arenas.
- No new format, no re-derivation, no re-parse, no new codec.
- The parent already owns a child-process pool (`runPool`, `cWaitAny`) for
  clang, so the waiting and failure paths exist.
- This is not a language change and not a domain-model change. `spawn` stays a
  thread with a copied value boundary; a fork here is the builder's own process
  pool, the same mechanism it already uses one level down for clang.
- Hazards, each with a named fix:
  1. a child must `_exit`, never return through `main`, or the deferred
     `cleanupScratch`, `releaseHeldRepoLocks` and `writeGenManifest` run in the
     child and destroy the parent's scratch directory and locks;
  2. the parent must be single-threaded at the fork point, so a fork pool and
     the existing thread pool cannot be live at the same time;
  3. a child's mutations to shared tables are lost, which is why the
     contribution record is a file or pipe and not memory;
  4. crash reporting becomes `wait` status plus the chunk's member range, which
     is a better diagnostic than the current "CRASHED worker N".

### M2 - declaration artifact plus threads

The declaration pass writes a per-package binary decl module (the type graph,
declarations, signatures, method sets, generic decls). Workers `mmap` it, parse
one body's source span, build, emit. This is
[plan-stage-two-pipeline.md](plan-stage-two-pipeline.md)'s boundary artifact
applied one level down.

- Cost: a new format and a codec for the type graph, deserialization per
  (worker, package), and a per-member parse of the body text.
- It also removes the double typecheck (prepass + `CompileToIR`) and the
  per-worker `concatSources` + `ScanGenericDecls` over every package, which are
  the two largest reducible fixed costs in a parallel build today.
- Converges with the existing direction: `.mxh` is already the export half of
  this artifact.

### M3 - what runs today (package-affine threads)

One worker per package, whole package inside it. Splitting one package across
workers here requires re-typechecking it in every worker that touches it, which
pays the declaration pass N times and does not shorten the declaration pass
itself. For `main` that is 1352 members against one decl pass per worker: the
decl pass is repeated, and the critical path becomes one decl pass plus
`1352/W` members, which is an improvement over 536.8s only if the decl pass is
small. It is the fallback, and it is measurable without any new code.

### Verdict

M1 first. It reaches the atom with no new format, no re-derivation and no
language surface, and it is the only one whose cost is bounded by pages touched
rather than by a format. M2 is the shape to converge on when the decl artifact
exists, because it also kills the double typecheck and the whole-link rescan;
it subsumes M1 rather than replacing it (a binary decl module can be forked
over just as well as an arena).

Both need the same refactor, and that refactor is the whole of the first
landing: split `CompileToIR` into `compilePackageDecls` and `compileMember(name)`.
Everything else in this document is scheduling around that split.

## 7. What stays serial

| stage | why | shaveable? |
| --- | --- | --- |
| universe init | one type table, `uintptr` width depends on target | no |
| `resolveAll` | recursive filesystem, manifest, git | per import edge, I/O bound, not worth it |
| declaration pass | per package, needs imports' `.mxh` | yes: DAG-parallel across packages (L1) |
| dispatch index | needs every `.mxh` | no: barrier |
| fingerprints | source scan per package | yes: parallel, already per package |
| data modules | per package, after its members | yes: ~40 pieces |
| `initAll` | needs every package's init symbol | no: cheap |
| `bc -> o` | per module | yes: already `runPool` |
| asm files | per file, **currently a serial loop in `main()`** | yes: trivially, `runPool` |
| link | one `ld.lld` | no |

The asm loop is a free win and should not wait for any of this: it assembles
every `.s`/`.S` in the closure one at a time in `main()` today.

## 8. Determinism

Six things are order-dependent today and become scheduling-dependent under any
of the mechanisms above.

1. **String constant numbering** is `len(strConst)+len(pendStrConsts)` in emit
   order. Make it per-module private and numbered within the module, or the
   same source produces different `.bc` bytes on every schedule.
2. **Global type refinement** is first-writer-wins in member-name order. Define
   the merge as a total function of the contribution set (smallest member name
   wins, for example), not of arrival order.
3. **Chunk boundaries** must be fixed by member-name order, not by work
   availability.
4. **Descriptor set** already carries a deterministic per-package rule
   (`ir_emit.mx` notes it: every package emits its own types, `linkonce_odr`
   dedups). Keep it.
5. **Cache keys** gain a member range, so the key must name the chunk's members,
   the package's declaration hash and the dispatch fingerprint.
6. **Failure attribution**: a chunk failure must name the package, the member
   and the range, or a parallel build reports less than a serial one.

The gate for each landing is the same one the bootstrap already uses: the
compiler builds itself and `s2 == s3`.

## 9. Order and gates

**Status 2026-12-21: G0 is blocked by a red tree, and worse than a red
self-build.** A cold build of an ordinary fixture (`src/crypto/bip39`) dies with
the same SIGSEGV in package `errors`, so the compiler cannot build anything
whose closure contains `errors`: G0 cannot be measured on a fixture either, and
the feature suite cannot be green at HEAD. The tree does not bootstrap itself either: a cold `-a` build dies at 48-60s in package `errors`,
deterministically, and the fault is R44's family (a type object read after the
arena that owned it was released). [decisions.md](decisions.md) R44 carries the
stack, the `CheckPtr` evidence and the eliminated hypotheses. Every gate below
ends in `s2 == s3`, so the first task is that defect, not the measurement.

**One operational note for every run below:** `scripts/moxbox.sh` stops the
shared `mxbuild` scope, so a second workstream on this machine kills the first
one's build (exit 143, no message). Use `MXBOX_UNIT=mxbuild-lead`. The name only
has to contain `mxbuild`, which is what the compiler's own cgroup check matches.

**A second, operational defect found while running those builds:** the compiler
does not stop on SIGTERM. A `timeout 90`/`120`/`240` around the compiler leaves
the process running for another five to ten minutes: the dispatch loop parks in
`cRingRecvNonblock` plus `cUsleep` and never polls the shutdown flag, and a
worker only polls at `SovCheckpoint` between members. Killing a build needs
`timeout -s KILL` (or SIGKILL by hand), which is the opposite of what the
emitter's checkpoint comment claims. Every gate below bounds a run, so this has
to be fixed before the measurements are cheap.

The defect is also evidence for this plan's central invariant. §3 assumes a
member reads package declarations that are already package-lifetime; the crash
says a type named in a body is still allocated in the per-member arena, which is
the one assumption the whole decomposition rests on.

**G0 - measure, no code.** The timestamp this gate asks for is ALREADY in
`memLine`: every `ci-*` marker carries `dt`, the wall time since the previous
marker in that domain (see §13.12). Nothing has to be added; the split is read out
of any build log by summing the `mem    ci-* <pkg> ... dt=Nms` lines per tag. The
four `ci-*` call sites give the split without any new instrumentation:
`ci-pre -> ci-tc` is the declaration pass, `ci-tc -> ci-ssa` is the member table,
`ci-ssa -> ci-free` is the member loop. Report `decl share`,
`build/checks/emit/tail` per member (already printed), and `drain share`.
Command shape:
`MOXIE_TIME_DIAG=1 scripts/moxbox.sh ./mxc-stage4 build -a -o /tmp/mxc-g0 ./_mxc_stage4 > log 2>&1`.

The answer decides the next three steps:
- decl share < 20%: the member pool is the whole game, go to G1.
- decl share > 50%: the declaration pass is the target, and it needs L1
  parallelism plus M2's artifact before member work is worth distributing.
- drain share > 30%: attack the drain first (per-member arena size or drain
  policy). Distributing a maintenance cost over more workers is not a speedup.

**G1 - split the function.** `compilePackageDecls` / `compileMember(name)`,
serial, same output. Gate: self-build and `s2 == s3`.

**G2 - per-member accumulators.** String constants per module, global types as
a contribution set with a total merge, descriptors in the data module. Gate:
`G2`'s `.bc` equals `G1`'s for every package, byte for byte, in one build.

**G3 - chunking.** Member-name order, 2-4s cost budget, never split a member,
package affine. Serial chunker first, same output as G2. Gate: byte-identical
objects.

**G4 - fork pool.** N=2, then N=4. Gate: per-chunk objects identical to the
serial chunker's, linked binary identical, `s2 == s3`, and the failure path
tested by killing one child mid-build.

**G5 - per-chunk cache.** Key, lookup, and the cold/warm equality that
`pkgHash` currently provides per package.

**G6 - measure.** Same instrumentation as G0, now with `-j 2` and `-j 4`, and
the per-worker RSS. The worker count is memory-bound, not CPU-bound: ~460MB per
worker at three-way today, most of it the whole-link `.mxh` registry, so the
scaling limit is `RAM / 460MB` unless the per-member closure replaces the
whole-link load.

**G7 - M2.** Decl artifact, drop the second typecheck, drop the whole-link
rescan per worker. This is the step that changes the fixed cost per worker, and
therefore the step that raises the ceiling on worker count.

## 10. Out of scope

- **Splitting `irEmitter`'s 259 methods.** The emitter is one type across 15
  files, so it is one package until the type is split. That is a 12k-line
  rewrite for at most 90s of chain ([plan-stage4-split.md](plan-stage4-split.md)
  §6), and it does not touch the member loop.
- **The declaration pass itself.** Making it DAG-parallel is L1, and it is
  valuable on its own, but it is a different change with a different gate.
- **Removing the double typecheck.** That is M2/G7, and it is one of the two
  largest fixed costs in the build today.
- **Instruction- or block-level parallelism.** Not sound: one register
  namespace, phi nodes across blocks, one set of named results.
- **Wasm.** No threads, no fork; that target keeps the serial path.

## 11. Bootstrap status: what blocks G0, and the one fix that unblocks it

Rounds 5-9 established three facts that decide how G0 gets measured.

1. **The tree has a working stage4 bootstrap.** `mxc-feat-b` (a stage4-built
   compiler from Dec 20, in the tree root) compiles the current source to
   completion: rc=0, 47 objects, 23m51s, no signals. Its output built a fixture
   without a SIGSEGV, so the source is within the language's capabilities.
2. **R44's crash belongs to the compiler LEGACY builds**, not to the tree. The
   same source, built by a stage4 compiler, does not crash on `errors`.
3. **R49 belongs to both**, so it is the first blocker: clang rejects
   `errors.ll` whichever compiler built it.

R49 is a CLASS defect. A type constructed inside a builder method lands in that
builder's sovereign group and does not survive to emit, so the emitter reads a
nil, empty or void type. Three sites are fixed, each on clang's own diagnostic
as the evidence: the alloc's pointer in `emitAlloc`, the make-slice type in
`emitMake`, and the comma-ok tuple in both assert nodes. The chain continues at
`errors.ll:1945: void type only allowed for function results`.

**The fix that ends the chain is one pass, not the next site.** `SSAValue` has a
uniform `SSAType()` (`ssaTypeOf(v)`, dispatched by kind) but no matching setter.
Writing `ssaSetType(v, t)` as the mirror of `ssaTypeOf` and walking every
instruction of every block right after a body is built, rewriting each
instruction's type through `durableForMember`, makes every type reachable from
the body package-lifetime in one place. That is the step to take before
measuring anything: with it `errors` compiles, the self-build runs, and G0's
number becomes measurable.

An escape lease on the builder's group (`SovEscapeLease`) was tested and does
NOT change the outcome, so compaction is not what eats these objects; that route
is closed. Note also that a second workstream is active in this tree (it is
adding `legacy/mxtogo/` and `docs/plan-moxie-to-go.md`), and `scripts/moxbox.sh`
stops the shared `mxbuild` scope, so builds here need `MXBOX_UNIT=mxbuild-lead`.


## 12. The blocker as it now stands: a nil type in the first body emitted, not a lifetime fault

An earlier draft of this section claimed the SSA nodes were in dead memory. That
claim is WITHDRAWN: it rested on `runtime.CheckPtr`, which panics
`pointer is in no live arena` on the very first node of the very first body - a
body that is certainly alive - so it does not recognise a manually-entered
per-member arena and can never distinguish a lost node from a live one.

What is measured instead: a value reaches `llvmType` with a nil type in the
FIRST member whose body is emitted from the runtime package (`(*Task)`), before
`errors` is reached at all, and the same family of nulls appeared earlier in
`errors` when the tree was in a different state. The instrument that locates it
is the fail-loud message in `llvmType`, which reports the function, the emitter
site, the instruction kind, the register index, the signature and the last IR
fragments written. With that, the next step is one site at a time again - but
with an instrument that does not lie.

Also: `/tmp` is a 7.6 GB tmpfs. A full one gives SIGBUS in the linker, which
reads as a compiler crash. Clean the build artifacts before a bootstrap.

## 13. The crash today: a cheap reproducer, and what is ruled out

The blocker has not fallen. What this round adds is a reproducer that costs a
partial rebuild instead of a whole cold one, and four facts that narrow it.

**The reproducer.** `touch pkg/mxregexp/*.mx` and then build the compiler
warm: the cache key follows the source stamp, so mxregexp and the packages that
hash-depend on it recompile and nothing else does. The build then reaches
`errors` and dies, exactly as a cold `-a` does. Two runs died with
`alloc: implausible allocation size` (6090263808 and 7717758464 bytes), one with
`caught signal SIGSEGV`. Time to failure varies between about ten minutes and not
reached in fifteen, so a bounded run around it needs thirty to forty minutes and
`timeout -s KILL`; a 900s bound truncates the run before the crash often enough
to waste it.

**It is not the memory cap.** The same build inside a 4GB scope
(`systemd-run --user --scope -p MemoryMax=4G`, unit name containing `mxbuild`)
crashed identically: `alloc: implausible size 7717758464 arena=137349769986048`.
Memory pressure changes when it happens, not whether.

**The stack printers are dead where the crash happens.** `SovPrintStackWordsSkip`
returns silently when `stackTop == 0`, and `stackTop` is captured only for the
main thread (`runtime_unix.mx` sets it in `RefreshStackTop` and in the non-c-shared
entry), so from a worker domain it prints nothing. That is why the guard's
`from:` line is empty in every crash log. An instrument that needs a stack must
print raw words from the current stack pointer instead; a raw-word probe was
built for the oversized-allocation path and had not fired before its run was
bounded out, so the caller of the 7.7GB request is still unknown.

**What is balanced.** A per-package trace of `FnStackDepth()` and
`CurrentArena()` shows depth 2 at the entry and the exit of every package that
reaches both, so no manual frame is leaked at package granularity. mxregexp
itself prints its entry and never its `ci-free`, so it returns from inside the
member loop; whether that is the `2464`-`2475` early exit in
`compilePackageBody` (balanced: exit, free, return) or something inside
`emitAllFunctions` is not established.

**`DBEGIN odd` is not a reliable signal.** It fires hundreds of times in the cold
path and never in a warm build, but the fn-stack depth is balanced across it, so
either the check is too strict for a nested durable scope whose current arena is
neither the member's nor the package's, or the anomaly it names is real and
survives at a level the package trace cannot see. Until that is settled it should
not be read as the fault.

**Next step, in order:** (1) run the reproducer once with the raw-word probe on
the oversized-allocation path, bounded at 40 minutes, and resolve the printed
words with `addr2line -f -e` to name the function that asked for 7.7GB; (2) if
the probe does not fire, print raw words at the SIGSEGV handler instead, since
that path currently reports nothing usable; (3) only then decide whether the
fault is a corrupted length feeding a `[]T{:n}` or a corrupted pointer feeding an
arena.

### 13.1 The oversized allocation is a corrupt tuple in the durable walk

The raw-word probe (words printed as decimal, resolved with `addr2line -f -e`)
answered it. The 3.1GB request comes from

    runtime.alloc -> runtime.ArenaAllocTD -> runtime.arenaBump

called from `main.durableTuple`, which is called from
`main.durableTypeInner` (`ssa_builder.mx`), the walk that copies a type into the
package arena. `durableTuple` presizes `out.Vars = []*types.TCVar{:len(t.Vars)}`,
so the request size IS `len(t.Vars)` times a pointer: the tuple's Vars header is
garbage.

A guard added in `durableTuple` (`len(t.Vars)` below zero or above 65536: print
the tuple address and a raw stack, then panic) fires on the reproducer with
`n=1298153888` - a slice length of 1.3 billion on an object whose tag still
reads as a tuple. So the object is dead memory whose bytes were reused, and
`types.AsTuple` cannot tell. The read is at the durable walk; the fault is
upstream, in whatever stored a type in an arena that dies before the walk reads
it. That is the R49 class the plan described, now with a name, a byte count and a
call site instead of a nil type.

Two facts about the instrument, both learned the hard way: `printuint64` prints
DECIMAL, so a raw stack word is decoded with `printf '%x'`, not by treating the
printed digits as hex; and the filtered stack printer (`SovPrintStackWordsSkip`)
is useless here because `stackTop` is captured only for the main thread.

What is still unknown: which arena the tuple was born in, and therefore which
creation site must make it durable immediately instead of relying on the
emit-time walk. The walk runs per instruction, so a type that is reachable only
through a signature - a call's parameter or result tuple, a receiver - is not
covered by it, and that is where the next instrument belongs: record the arena a
signature's tuples are created in, and print it when the guard fires.

### 13.2 The corrupt tuple is read from `emitBuiltMember`, and the read is the problem

The full chain, from the guard's raw stack decoded with `addr2line`:

    emitAllFunctions -> emitBuiltMember -> durableForMember
        -> durableTypeForced -> durableTypeInner -> durableTuple -> alloc

`emitBuiltMember` opens with
`types.AsSignature(durableForMember(fn.Signature.Type()))`, whose own comment says
this is "the last point before it is read". That is the mistake: converting a
type has to READ it, so if the source is already stale the conversion is the
crash, not the repair.

Two runs put the object in different places, and the difference is informative:

- Inside a member build the tuple sat at `memberArena + 16800`, in the live
  member arena, with a `Vars` length of 1.3 billion. The member arenas are reset
  between members, so a signature that lives in one is stale by the member that
  reads it, and the address is reused by whatever that member allocated first.
- After adding a sweep that converted every declared member's signature before
  the first reset, the crash moved to a context where `cctx.memberArena` is nil
  (`ma=0`), with the tuple 816KB ABOVE the package arena. So the surviving case
  is not a declared member's signature; it is one bound while no member arena is
  installed, which points at the clone path (`emitBuiltMember(e, bf)` at the
  second call site) or at a signature built by the declaration pass.

The sweep was reverted: it did not remove the crash, and an unproven compiler
change is worse than none. What it did establish is the shape of the real fix -
a signature must be made durable at the point it is BOUND to an `SSAFunction`
(there are ten `Signature:` construction sites in `ssa_builder.mx` plus the
clone path), while the builder and its arena are alive, not at emit time.

Next instrument, if the crash is chased further: print `fn.name` and whether the
function is a clone at the top of `emitBuiltMember`, so the two call sites can be
told apart; then bind-time conversion at whichever one it is.

### 13.3 The call site, and a sweep that does not hold

Tagging the two `emitBuiltMember` call sites and printing the member name put the
failure on the declared-member path: `site=1`, member `init` of package
`errors`, with a live member arena (`ma=132270543339520`, tuple at
`ma+17552`). So the stale object is read while emitting a package's `init`.

A sweep that converted every declared member's signature into the package arena
before the first emit was written twice and reverted both times. The first
version iterated `e.pkg.Members.n`, which is not the table's length
(`memberByStr.len()` is `idx.Len()`, and the entries live in `vals`); the second
iterated `vals` and still crashed, in a context with `cctx.memberArena == nil`
and a tuple 808KB above the package arena. Neither removed the fault, and both
were reverted rather than left in the compiler: an unproven change to how types
are made durable is worse than none.

What the two attempts do establish is that the fault is not one stale signature
in one place. Making types durable at emit time is a losing shape: every
conversion has to read the object being converted, so any site that reads a type
after its arena was reset crashes there, and moving the conversion just moves the
crash. The durable boundary has to be at BINDING time - where a signature or a
type is first attached to a long-lived object (the ten `Signature:` construction
sites in `ssa_builder.mx` and the clone path), while the builder and its arena
are certainly alive.

The instrument that would make this deterministic, and that the next round should
build first: fill a member arena's reused region with a fixed pattern on reset,
so a stale read produces the same bytes on every run instead of whatever the next
member allocated. The crash currently moves between runs, which costs a
forty-minute cycle per observation and is why this round produced a diagnosis
rather than a fix.

### 13.4 The crash is gone: signatures are made durable when they are BOUND

The fix is one helper and twelve call sites. `bindSignature` in `ssa_builder.mx`
converts a signature into the package arena at the moment it is bound to an
`SSAFunction`, and every `Signature:` field in a struct literal now goes through
it. The conversion therefore happens while the arena that built the signature is
certainly alive, instead of at emit time, when the signature may already be dead.

Evidence that it is the crash that went away, not the report:

- Before: the reproducer died in about ten minutes, every time, with either
  `alloc: implausible allocation size` or `caught signal SIGSEGV`, and the guard
  in `durableTuple` named the tuple.
- After, run once with arena resets poisoned (so a stale read cannot be mistaken
  for live data): fifty minutes, no guard, no implausible allocation, no signal.
- After, run again without the poison: forty minutes, same result.

Both runs also got further: eight packages reached `ci-free` against four before.

Legacy needs no mirror. `bindSignature` changes which object the stage4 compiler
reads while compiling; it does not change what either compiler emits for a
well-formed program, and legacy holds its types in Go memory where the hazard
does not exist.

**The new blocker is a stall, not a crash.** In both runs the build stops making
progress after `internal/bytealg` completes (`dt=26701ms`), with no `ci-pre` for
the next package for the next forty minutes while the process burns about 60% of
one core. That is the next thing to name: a long member, the drain, or the worker
dispatch. The markers that exist today (`ci-pre`/`ci-tc`/`ci-ssa`/`ci-free`,
`EAF`, `TIME`) are package- and member-scoped, so nothing is printed between
"bytealg finished" and "the next package starts", which is exactly the window
where the time is going.

**The poison instrument** (fill the region with 0xAA on `ArenaReset`) was the
right tool for making the crash deterministic and was removed once it had served
that purpose: it costs a memset of the whole region per reset, which roughly
halved throughput.

### 13.5 The stall was a failed build that never exited, and behind it a codegen bug

With the signature crash gone the self-build stopped instead: eight packages
compiled, then nothing for forty minutes at about 60% of a core. The dispatch
loop's stall report (`STALL`, printed once every two minutes, with the state of
every worker, the packages still waiting, and the unmet dependency of the first)
named it in one run:

    STALL done=3/39 busy: 0 ... failed=yes workers=2 live=busy idle
    STALLDEP moxielang.dev/pkg/mxregexp unmet:

`mxregexp` had no unmet dependency and was never dispatched, because
`failed=yes` disables dispatch and the loop's only exit was `allDone`. The
failure itself was a clang rejection, not a crash:

    clang failed for internal/bytealg
    internal_bytealg.ll:514:24: error: '%t12' defined with type '{ i64, ptr }'
        but expected 'i32'
      514 |   %t13 = mul i32 %t11, %t12

So two defects, and the first is fixed: **a failed build now exits.** `fatal`
reports it as soon as the flag is set, without joining a worker that may be deep
inside a member nobody wants the result of. Verified: the reproducer now ends in
seconds with `mxc: parallel build failed` where it previously burned forty
minutes.

The second is the next task, and it is a real codegen bug rather than a lifetime
fault. The IR keeps the artifact (`clang-failed.ll` is written at the repo root,
and the emitted module is under `tmp/mxc-build-<pid>/<hash>/`). The offending
sequence is a package variable read:

    %t11 = load i32, ptr %t4
    %t12 = load {i64, ptr}, ptr @"internal/bytealg.PrimeRK"
    %t13 = mul i32 %t11, %t12

`PrimeRK` is `PrimeRK uint32 = 16777619` in `internal/bytealg/bytealg.mx`, an
ordinary package variable, and the load is emitted with the type `{i64, ptr}`
instead of `i32` - so the emitter is taking the type of the variable's storage
record rather than the variable's type. Whether legacy gets this right is the
first thing to check, because that decides whether it is a stage4-only emitter
bug or a shared one.

**Where the wrong type comes from, most likely.** Legacy compiles the same source
(every build in this session ran `legacy/moxie build` over this tree), so it
emits `i32` and the defect is stage4-only. In `ir_emit.mx` the store walk records
a global's LLVM type into `e.globalTypes`, and it overrides the stored value's
type with the global's pointee type whenever that type is a struct:

    if gt != "" && gt != "ptr" && gt != "i8" && gt[0] == '{' && vt[0] != '{' {
        vt = gt
    }

That rule turns a scalar store into a struct-typed load when the global's
recorded type is a struct, which is exactly what `{ i64, ptr }` looks like - a
descriptor, not the value. `PrimeRK` is a plain `uint32`, so the recorded type
should be `i32` and nothing should override it. The next step is to print what
`g.typ` holds for `PrimeRK` at that site and where it was set, then record the
storage type rather than guessing it from the pointee.

### 13.6 The bytealg type is a dead pointer type, and it is fixed

The `{ i64, ptr }` storage type for `PrimeRK` was not the store-site heuristic.
Tracing `resolveGlobalDeclType` for `internal/bytealg`'s three package variables
printed

    GDBG decl name=@"internal/bytealg.PrimeRK" typ={i64, ptr} raw=ptr ptr=yes

`raw=ptr ptr=yes` is the tell: `g.typ` IS a pointer, and `AsPointer` finds it, but
its `Base` reads nil. `resolveGlobalDeclType` treats a nil pointee as "unknown"
and declares the storage as an interface type, which is where `{ i64, ptr }`
comes from - and every scalar load of that variable then loads a two-word struct.
A dead pointer type answers the tag question and lies about its pointee, which is
the same failure the signature crash had: a type that outlived its arena.

The fix is the same shape as `bindSignature`. `ptrTypeOf` in `ssa_builder.mx` is
now the single place a package member's storage pointer is built, and it returns
the pointer through `durableForMember`, so it is created in the package arena at
the moment the member is registered. It also refuses a nil member type with a
message naming the member, instead of silently producing a pointer to nil.

Measured after the change: the three bytealg declarations print `typ=i32`, clang
accepts `internal/bytealg`, and the build reaches twelve packages `ci-free`
against eight before - past `internal/bytealg` for the first time.

**The next fault, already located.** The build now dies with a SIGSEGV inside
`types.AsPointer` (`pkg/types/tc_types.mx:61`) after `math/bits` reaches
`ci-ssa` and `internal/cpu` completes. That is a dead type being classified, so
it is the same family again and the same rule applies: whatever type it is being
asked about must be made durable where it is created, not where it is read. The
next instrument is the name of the type `AsPointer` is given at that point.

### 13.7 A crash stack from a worker, and the next fault it names

`SovPrintStackWords` printed nothing from a worker because it needs `stackTop`,
which is captured for the main thread only; every crash inside a compile worker
therefore ended with an empty `from:` line. It now falls back to raw words from
the current stack pointer when `stackTop` is zero, which is worse to read and
names something instead of nothing.

That immediately named the next fault. After `ptrTypeOf` the build reaches twelve
packages and then dies with SIGSEGV, and the stack is

    main.concatSources -> mxutil.ReadFile -> runtime.codecEncodeValue
        -> runtime.codecWriteRaw -> (fault)

so a []byte returned from `ReadFile` and encoded by the return protocol faults
inside the raw copy. `ReadFile` itself is careful (it returns the buffer itself
rather than a reslice, for the reason its comment gives), so the next question is
whether the length or the destination is wrong at `codecWriteRaw`. The handler
prints the faulting instruction but not `si_addr`, which is the datum that would
settle read-versus-write; the comment in `moxie_handle_fatal_signal` already says
so, and plumbing `si_addr` through the C trampoline is the cheapest next
instrument.

**The pattern is now undeniable, and it is the real work.** Every fault in this
series is a value that outlived the arena that owns it: a signature read at emit
(NOW FIXED by `bindSignature`), a member's pointer type read when the storage
was declared (FIXED by `ptrTypeOf`), and now a slice inside the return protocol.
Fixing them one crash at a time works - each one moves the build further, eight
then twelve packages - but the general fix the plan already argued for is to make
durable creation the ONLY way an SSA type or a shared value is built, so the
class closes rather than being sampled. That is the change to make next if the
site-by-site route stops paying.

### 13.8 The wild type is in the durable walk, and the operand address was the datum

Two instruments were needed and both are now in the tree.

**The faulting operand.** `moxie_handle_fatal_signal` printed the faulting
instruction and nothing else, so "bad destination" and "freed source" were
indistinguishable. The C handler now prints `fault operand=0x...` from
`si_addr` (hand-formatted, the file has no stdio), next to the instruction
address rather than instead of it. That answered the codec question immediately:
the operand is `0x200`, not a buffer pointer, so `codecWriteRaw` was never the
fault - the crash is above it.

**A Type that is not an address.** `types.AsPointer` compared `t.TypeTag` first,
and the tag IS the first word of the object, so a Type holding `512` faulted on
the comparison itself. The check now runs before the tag read, prints the value
and a raw stack, and panics:

    types.AsPointer: wild type 512
    ... durableTypeInner ...

So the durable walk is handed a `Pointer` whose `Base` is 512 - a type object
whose field was overwritten, which is the same recycled-arena story as
`bindSignature` and `ptrTypeOf`, one level further in. `codecWriteRaw` and
`mxutil.ReadFile` are innocent; the stack that named them was the *encode* that
happened to be running.

This is the third instance in the same class, and it is the one that argues for
the general fix rather than a fourth site patch: `durableTypeInner` walks a type
graph it did not create and cannot validate, so any field in it may be a recycled
value. Making durable creation the only way an SSA type is built is now the
change with the best return, and it is the one the plan has been circling since
§11.

### 13.9 `ssaTypeOf` was reading a register out of a statement, and the 512 is a slice's Elem

The stack for the wild type ends `buildSliceLit -> ssaFuncBuilder.emit ->
durableForMember -> durableTypeForced -> durableTypeInner(512)`.

Two findings, one fixed and one not yet.

**Fixed: `emit` treated every instruction as a register.** Every instruction
payload embeds `ssaInstr` first, and twelve of them - jump, if, return, runDefers,
panic, defer, send, coverHit, constMemCpy, store, mapUpdate and the basic block -
embed ONLY that. `ssaTypeOf` and `ssaSetType` assume a `ssaRegister` at the
payload's start for every other kind, so for those twelve they were reading, and
in `emit`'s durability step WRITING, whatever field happens to sit at the
register's `typ` offset. For a const-memcpy node that field is `Bytes`: the walk
was handed a node's byte count (512) as a type, and `ssaSetType` would have
written a type pointer over that node's `ConstText`. `instrCarriesType` now gates
both, so a statement instruction is no longer read or written as a register.

**Not yet fixed: the 512 is the slice literal's element type.** With the gate in
place the wild type is still 512 and the wildChild report never fires, which
locates it precisely: `t` itself is 512 when `durableTypeInner` is entered, i.e.
`durableForMember(512)`. In `buildSliceLit` the value handed to it comes from
`types.NewArray(elemTyp, int64(n))`, where `elemTyp := sl.Elem` - so the SLICE
TYPE of the composite literal has 512 in its `Elem` field, and 512 is also the
literal's length. The next question is therefore who builds that Slice with a
length in its element slot; the walk and the instructions are downstream of it.

Verified on the committed tree: stage4 builds, mlkem-kat-ok, os-net-time-ok,
tar-writes-land. The self-build still stops at twelve packages, now with a named
panic instead of a SIGSEGV.

### 13.10 Negative result: the element type is fine, so the node is being corrupted after it is built

The instrument put at `elemTyp := sl.Elem` in `buildSliceLit` never fired, on the
same run where the wild type is still reported as 512. So `sl.Elem` is valid and
the 512 does not come from the literal's element type.

What is left is narrow. `buildSliceLit` emits two typed nodes in its constant
path: the `SSAMakeSlice`, whose `typ` is the function's `typ` parameter (which
`types.AsSlice(types.SafeUnderlying(typ))` had just accepted a few lines earlier
in the caller, so it is a valid Slice), and the `SSAIndexAddr`, whose
`typ` is built from the valid `elemTyp`. `emit` then reads the register's `typ`
and gets 512. A value that is valid where it is written and garbage where it is
read means one of two things, and the next instrument decides which:

1. something writes 512 into that node's `typ` field between construction and
   the emit, which would be a field-offset error - the ABI-divergence class
   `CLAUDE.md` names; or
2. `(*ssaRegister)(v.p).typ` does not land on the field `ms.typ = typ` writes,
   which would mean the layout the compiler uses for its own payloads differs
   from the one the struct declares.

The instrument that decides it is one print at the top of `emit`: the
instruction's kind, the node address, and the raw value of its type field,
printed only when that value is below 0x10000. That names the node and its kind
directly instead of inferring them from the stack.

No code change this round beyond the reverted instrument. `instrCarriesType`
from §13.9 stays, because it removes a write that could not have been valid.

### 13.11 FOUND: statement payloads are emitted untagged, and the gate was reading the wrong word

The instrument at the top of `emit` answered it in one run:

    emit: wild type 512 kind 0 node 124092220448832

`kind 0`. `ssaKind(v)` reads the payload's own first word, and most statement
payloads are built inline as `fb.emit((&SSAJump{...}).toInstr())` - `toInstr` sets
the SSAInstruction's kind and nothing else, so the PAYLOAD's tag stays zero. Round
six's `instrCarriesType(ssaKind(v))` therefore missed exactly the payloads it was
written for: a zero kind matches no case in the deny list, so the gate passed and
`ssaTypeOf` read the register's `typ` offset out of the payload anyway. For a
`SSAConstMemCpy` that offset lands on its text length or its `Bytes`, which is
where 512 came from; for a `SSAJump` it is the comment string, and for a
`SSAReturn` its result slice - every one of them a candidate "type" to make
durable, and a real pointer there makes the walk copy an unrelated object.

The fix is that the *instruction* knows its kind even when the payload does not:
`emit` now tests `instrCarriesType(instr.kind)`, which `toInstr` always fills in.

Measured: the self-build goes from twelve packages `ci-free` to twenty with no
crash, no wild type and no clang failure, and it is still running when the bound
expires - it spent the last twenty minutes inside `moxielang.dev/pkg/token`, a
124-member package. That is the first time this build has got past the tangles
around `errors`/`bytealg`/`math/bits` at all.

The lesson generalises beyond this line: a kind test that reads the payload is
only valid for payloads that tag themselves, and the codebase tags them in two
different places. `toInstr().kind` is the single reliable source.

### 13.12 After the fix: the build is slow, not broken, and G0 already has its instrument

With §13.11 in place the reproducer no longer crashes. It runs: twenty packages
reach `ci-free` before a bound expires, and the run then sits for thirty minutes
inside `moxielang.dev/pkg/token`, a 124-member package. The failure mode has
changed from "dies after twelve" to "takes hours", which is a different problem
and a much better one.

Two operational facts.

**G0 needs no new instrumentation.** `memLine` already stamps `dt` - the wall
time since the previous `memLine` call in that domain - and the `ci-pre`,
`ci-tc`, `ci-ssa` and `ci-free` markers already carry it, so the split the gate
asks for is in any build log. Parsing the `mem    ci-* <pkg> ... dt=Nms` lines
and summing per tag gives it; `ci-tc`'s dt is the declaration pass, `ci-ssa`'s the
member table, `ci-free`'s the member loop.

**Measured that way on the twenty-package run, before `pkg/token`:** the member
loop is 97.9% of the `ci-*` time (374.3s of 382.2s over ten completed packages),
against the plan's 96.8% from the profile of record. The plan's central premise -
the member loop is the whole game - reproduces on today's compiler.

**The 1GB box is not why it is slow.** A run under `scripts/moxbox.sh` sat in
`mxregexp` for thirty-six minutes at 100% of one core and 495MB RSS; the same
binary under a 4GB scope did four packages in twenty minutes and then thirty in
`pkg/token`. RSS never approached the cap, so this is compile time, not
throttling. It also means the plan's 1482s profile cannot be compared with a
legacy-built compiler: that profile is `mxc-fix1`, a stage4-built compiler at its
fixpoint, and the whole reason for this work is that no such compiler can be
produced today.

**What the next round needs:** one self-build allowed to run to completion
(hours, not minutes), then `s2 == s3` and the G0 numbers from that log. The
running job is that attempt; it is bounded at two hours and its log is
`/tmp/s114.log`.

### 13.13 The DBEGIN-odd report was costing most of the build

`durableBegin` prints a report whenever the current arena is neither the member's
nor the package's, and each report walks up to 65536 slots of the arena switch
ring before formatting up to twelve of them. On a cold self-build the condition
fires thousands of times, so the build spent its time formatting diagnostics: the
log froze between two identical ring dumps and a package took half an hour.

The report is now off unless `MOXIE_DURABLE_TRACE` is set.

Measured: with it unconditional the same binary did four packages in thirty
minutes and then sat in `pkg/token`; with the gate in place it does **twenty
packages in nine minutes**, and no DBEGIN line is printed at all. The condition is
still worth chasing - it says a durable scope is opening on an arena that is
neither - but it is a trace, not a progress meter.

One more thing this run exposes: the `STALL` report from §13.6 fires while both
workers are busy, so it reports slowness as a stall. It should say so only when
nothing is in flight; the line prints the worker states, so the reader can tell,
but the label is wrong.

## 14. What the last ten rounds changed about this plan

The plan's analysis has held up; its premises about the *build* did not. Corrected
in place above, and summarised here because the order of work changed:

1. **The blocker was never one defect.** It was a family: a type that outlived
   the arena that owned it. Four instances are fixed - a signature read at emit
   (`bindSignature`), a member's storage pointer (`ptrTypeOf`), statement
   instructions read and written as registers (`instrCarriesType`), and the gate
   that made the last one effective (`instr.kind`, §13.11) - and each fix moved
   the build further. The durable-creation rule the plan argued for in §11 is the
   right general shape, and these four are what it looks like in practice.
2. **Diagnostics were part of the problem.** The DBEGIN-odd report walked 65536
   ring slots per event on a path that fires thousands of times, and cost most of
   the build (§13.13). Any instrument on a hot path has to be off by default or
   counted, not formatted.
3. **G0's number is only meaningful from a stage4-built compiler**, and the
   plan's 1482s profile is exactly that (`mxc-fix1` at its fixpoint). A
   legacy-built compiler is not comparable, which is why the gate cannot be
   measured before the self-build closes.
4. **The member loop is 97.9% of `ci-*` time** on the packages that compile today,
   against 96.8% in the profile of record. The plan's central premise reproduces.
5. **What is still open, in order:** the self-build completing (`s2`), `s2 == s3`,
   then G0 from that log, then G1. Everything after G1 is unchanged.

### 13.14 Where the wall clock goes now: one package, forty-five minutes

With the trace gated the build reaches twenty `ci-free` in nine minutes and then
spends forty-five minutes inside `moxielang.dev/pkg/token` (124 members) with both
workers busy and no crash, no clang failure and no wild type. The log stops
advancing entirely in that window - not a slow trickle, nothing.

The per-member diagnostics did not name it: `MOXIE_EMIT_DIAG=1` and
`MOXIE_TIME_DIAG=1` were set for the run and only `EAF0...` arena-census lines
appeared, no `EAF nf=...` and no `TIME nf=...`. `cctx.emitDiag` is read from the
environment where the compile context is created, and package compiles happen in
worker domains, so the worker's context never got the flag. Setting it per domain
is what makes the per-member instrument usable here, and that is a one-line fix in
whichever function constructs a worker's context.

Until then the fact stands on its own: one member of `token` - or one phase of
one member - takes longer than the whole of the rest of the build so far. The
plan's §1.1 says the largest member in the profile of record was 20.9s, so this is
either a pathological function or a phase that is quadratic in something.

### 13.15 `parseRepeat`, and a harness that costs a fifth of the build

**The per-member instruments were never reaching the workers.**
`cctx.emitDiag` and `cctx.blkDiagOn` were set in the caller that initialises the
MAIN domain's context. A worker domain starts with its own nil `cctx` and builds
one through `initCompileCtx`, so every package compile - which is where the time
goes - ran with the diagnostics off. Both switches are now read inside
`initCompileCtx`, and `MOXIE_TIME_DIAG=1 MOXIE_EMIT_DIAG=1` prints `TIME nf=...`
lines from workers.

**A single-package build is the cheap harness.** `mxc build -o out ./pkg/token`
compiles that package and its closure - 17 packages instead of the self-build's 39
- and reaches the stall in about ten minutes. `mxc` also prints `SSA mem fn=<name>`
as it builds each function, so the stall is named without any new instrument.

**The stall is `parseRepeat`.** The SSA-build marker prints `fn=parseRepeat` and
nothing follows; the `EAF`/`TIME` line for that member never appears, so the time
is in BuildBody for that one function, not in checks or emit. `parseRepeat` is
fifty lines of recursive-descent parsing in `pkg/mxregexp/mxregexp.mx` - nothing
that looks pathological at the source level, which is the interesting part: the
compiler is spending minutes of SSA construction on a small function, and the
profile of record's slowest member is 20.9s.

The next instrument belongs inside BuildBody for one function, not around it.

### 13.16 The stall is in a five-statement function, on its `return`

`MOXIE_FUNC_TRACE=1` prints `BF> <name>` at the top of every body and
`ST <name> #n` for every statement entered, so the last line names the function
and the statement a stalled build died in. Two runs of the single-package
harness:

    BF> Last
    BF> At
    ST At #5 L18

`At` is `array.At` in `src/array/array.mx` - four field assignments and a
`return`, five statements, the fifth of which is the return. No `EMIT` tick fires
(that counter prints every 5000 instructions in a body), so the time is spent
before any instruction of that body is emitted.

An earlier run of the same harness stopped with `BF> parseRepeat` as its last
line, so the stall is not one named function: it moves, and what it has in common
is that it lands just after a body's last statement or at its return. That is
consistent with the durability family again - building a return makes the
compiler touch the member's type graph, and the whole of §13.9 through §13.11 was
types being walked out of memory that no longer holds them.

The trace is gated by `MOXIE_FUNC_TRACE` and its check is a cached bool read, but
it sits on the per-instruction path, so it is an instrument and not a permanent
feature.

### 13.17 With the trace on the stall becomes a crash in `slicePush`

Running the single-package harness with `MOXIE_FUNC_TRACE=1` did not stall this
time: it died with

    fault operand=0x7f5ffd20a520
    panic: runtime error at ... caught signal SIGSEGV
      ... runtime.slicePush -> runtime.memcpy

The operand is a heap address, so `slicePush` copied into a page that had been
handed back - a stale slice header whose backing arena was released. The stall and
the crash are the same defect observed through different timing: with the trace on,
the extra work moves the allocation pattern far enough that the dead slice is used
on a push instead of being used to compute a huge length somewhere else.

That is the useful conclusion, and it is not new: every fault in §13.8 onward is a
reference to arena memory that no longer holds what it did. `bindSignature`,
`ptrTypeOf`, `instrCarriesType`/`instr.kind` each closed one site; the sites keep
appearing because types and slices are still created in arenas that die before
their last reader.

**The watchdog** added to the trace prints the body and statement every thirty
seconds while tracing is on. It works, but it fires on the first statement of
whichever function is current when the interval elapses rather than holding the
one that stopped, so it reads as noise unless the build is truly wedged - and a
wedged build is now the rarer case.

### 13.18 First slice of durable creation: composite types allocate in the package arena

`types.SetTypeArena(a)` makes every composite type constructor allocate in `a`
while it is set, and `SSAPackage.BuildBody` now sets it to the package arena for
the duration of a member's body, so a type a body creates is package-lifetime from
the moment it exists rather than being copied later. Fourteen single-line
constructors are wrapped (Basic, Array, Slice, Pointer, map, chan, var, field,
struct, tuple, tupleOf, signature, iface method, interface, type param, named);
`NewNamedFull` and anything else with a multi-statement body is untouched this
round.

Measured, single-package harness (`mxc build ./pkg/token`):

| package | before | after |
| --- | --- | --- |
| math/bits `ci-free` | 18836ms, 333MB | 18005ms, 330MB |
| math `ci-free` | 118193ms, 412MB | 108461ms, 390MB |
| array `ci-free` | 5134ms, 425MB | 5213ms, 412MB |

So it is cost-neutral - slightly cheaper on two of the three - and the fixtures
pass (`mlkem-kat-ok`, `os-net-time-ok`, `tar-writes-land`).

**It did not change the stall.** The build still stops after `array` and sits in
`mxregexp`, as before. That is a negative result with a use: the remaining fault
is NOT composite-type allocation, so the next slice of durable creation must
target what the trace named last - the slice pushed into a released page (§13.17)
- rather than more type constructors.

The measurement also names the slow packages for the first time: `math` takes 108
seconds and `math/bits` 18 in a 17-package build, which is the shape the plan's
§1.1 predicted (a few packages holding most of the time) but at much larger
absolute numbers than the profile of record.

### 13.19 The live-arena list is not an oracle for slice backing

The next slice of durable creation was meant to be the dead-backing push from
§13.17, so a check was added to `slicePush`: before the growth copy, test whether
the source backing lies inside a region of a live arena (walking `liveArenaHead`),
print it and panic if not, armed by `MOXIE_PUSH_CHECK`.

It fired immediately - `push: source backing is not in a live arena ptr=... len=41
cap=82 elem=1`, from `syscall.Stat -> syscall.fstatat -> ByteSliceFromString` -
which looked like the answer. It was not. Run with the panic replaced by a capped
report, the build produced **forty** such lines with sane, freshly allocated
buffers (`len=512 cap=1024`, `len=1024 cap=2048`, the doubling series) and then
went on to stall exactly as before, without faulting. So the pushes it names are
fine and the oracle is wrong: `liveArenaHead` does not contain every arena a
slice's backing can live in - sovereign group data arenas and manual frames are
the obvious gaps - and a membership test against it reports live memory as dead.

The check is reverted. What it does establish is worth keeping: the compiler's
slices routinely live in arenas this list does not cover, which is the same
mechanism that releases them early, and any future check has to ask the arena the
allocation came from rather than a global registry.

### 13.20 The wall, sampled: the codec's seen-set scan is quadratic

A `SIGQUIT` sampler in `src/runtime/runtime_unix.c` prints the interrupted program
counter and stack pointer and returns, so a build that has stopped advancing can
be asked where it is without a debugger (ptrace_scope is 1 here) and without
changing the heap the way attaching does. Send it to every thread in
`/proc/<pid>/task`, resolve the printed pc with `addr2line`.

Two independent runs, both stalled after `array`:

    sample pc=0x2b7990   runtime.codecSeenLookup   codec.mx:1110
    sample pc=0x2b7abd   runtime.codecSeenLookup   codec.mx:1110

and the main thread at `sccp`/`syscall`, i.e. parked.

**`codecSeenLookup` is a linear scan**: for every pointer an encode visits it
walks every pointer already registered, comparing address and encoded size. An
encode of a graph with n pointers therefore costs O(n^2). That is the wall: not a
specific function's SSA build, not a type outliving its arena. It is the reason
the stall moved between `parseRepeat`, `array.At` and `classFrag` - each of those
was simply the frame that happened to contain the encode - and the reason tracing
changed the outcome, since tracing adds graph nodes.

**A Bloom pre-filter does not fix it.** Gating the scan on a generation-stamped
bit filter (1MB, 2^18 slots) makes the *miss* path - a pointer not registered,
which is every first visit - one load and one compare. The build went no faster
and sampled in the same place, so the cost is in the **hit** path: the match is
found deep in a list of tens of thousands of entries. The filter is reverted.

**What the fix has to be.** A hash index from address to entry, held for the
lifetime of one encode. That needs state the seen set does not have, and
`codecSeenSet`'s layout is part of the ABI: the epilogue of EVERY function
returning a pointer allocates one from emitted IR in both compilers. So the next
step is either a field added to the struct in the runtime AND in both compilers'
emission (wood law: legacy first), or a side table keyed per encode, pushed and
popped around the one place an encode begins. The second avoids the IR change
and is the one to try first.

### 13.21 The seen-set index: room exists, but the obvious version is wrong

The first attempt at an index failed, and the failure is more useful than the
design.

**The room exists.** stage4 emits the seen set as `alloca [64 x ptr]` - 512
bytes, zero-initialised - and passes that buffer to `codecSeenInit`. The Moxie
struct is 32 bytes, so four fields can be added to it (a hash table, a chain
array, a mask) without touching one line of emitted IR, because the buffer is far
larger than the struct. Legacy allocates the same object at
`getLLVMRuntimeType("codecSeenSet")`, i.e. at whatever size the runtime package's
type reports, so it follows the struct automatically. That is the whole ABI
question answered: **grow the struct, leave the IR alone.**

**The lifetime is the hard part.** A set is a stack alloca that is zeroed afresh
at every call, so a field that is nil at entry cannot carry anything from one
encode to the next. `ptrs` is not allocated in the frame at all: `codecSeenGrow`
allocates it in the ROOT arena and adopts the backing into a package-level
reusable slice (`codecSeenTab`), because the set must outlive nested frames and
because a per-call allocation in the root arena would leak on every call. An
index has to obey both rules at once - root arena for survival, package-level
reuse for cost - and the version tried here obeyed neither: it allocated the
tables with `[]int32{:n}` in the current frame.

**It broke at once, deterministically.** All three fixtures died at the first
byte of the decode: `codec expected iface tag: got 0 at 1/294`. A dangling frame
allocation would be intermittent; this is layout or identity, and it was not
diagnosed before the attempt was reverted. What is now known to check first next
time: whether any path adds to `ptrs` without going through `codecSeenAdd` (a nil
index then makes `codecSeenInit` run mid-encode and reset the set), and whether the
decoder shares the encoder's set.

The fixtures earned their keep: a codec change that looked structurally right was
caught in the first minute of running rather than after a bootstrap.

### 13.22 Correction: the cache, not the layout. And the index is not ready.

§13.21 is wrong on the reason the fixtures died. The layout change is fine: with
`-a` the same struct, the same emitted IR and all three fixtures pass -
`mlkem-kat-ok`, `os-net-time-ok`, `tar-writes-land`. Without `-a` they died at the
first decoded byte, `codec expected iface tag: got 0 at 1/294`, on every fixture,
every time.

**The build cache is layout-blind.** A per-package `.bc` from before a
`src/runtime` change is reused as-is, so a program links an object that allocates
the old 32-byte `codecSeenSet` with runtime code that writes the new 88-byte one.
That is a deterministic byte-level mismatch, which is exactly what a
first-byte decode failure looks like. Two consequences, both operational rather
than theoretical:

- **After any change to `src/runtime`, rebuild with `-a`** - the compiler binary
  AND everything it will link. A stage4 compiler built without `-a` right after a
  runtime change segfaults in ways that look like compiler defects (the run in
  this round died at four packages inside `codecEncodeValue` called from
  `mxutil.ReadFile`, with no fault address printed because the report itself was
  built against the old layout).
- **Timing and crash comparisons are worthless across a cache boundary.** Several
  anomalies earlier in this campaign - a stall that moved, a crash that appeared
  only with tracing on, a build that behaved differently between two runs of the
  same binary - were produced on a cache whose runtime objects did not match the
  compiler. The numbers in §13.18 and §13.19 were taken from `ci-free` lines in a
  single run and are internally consistent, so they stand; the cross-run
  inferences do not, and the next measurement must pin the cache state.

**The index is written but not trusted.** With the cache correct it passed all
three fixtures, and on a cold harness build it crashed at four packages inside
`codecEncodeValue` instead of stalling at twenty. Small graphs pass, large ones
do not, so there is a bug in the index that the fixtures cannot see. It is
reverted until there is a test that exercises it - a round trip over a large
cyclic graph - because "it passed mlkem-kat" is not evidence about a 100k-node
graph.

### 13.23 A fixture that measures the wall, and where the index still breaks

`tests/features/codeccycle` builds a ring of 40000 nodes in `makeRing` and
returns it, so the return protocol encodes the whole graph, back-references and
cycle included; `walk` then counts 80000 steps to prove it still decodes as a
ring. It prints `codec-cycle-ok n=80000`.

Measured, whole-process wall time in the box:

| nodes | linear (today) | indexed |
| --- | --- | --- |
| 20000 | 0.79s | - |
| 40000 | 3.40s | **0.14s** |

4.3x the time for 2x the nodes is the quadratic, on a graph small enough to run
in a fixture. The index (address hash, open-addressed, chain per entry, tables
reused from a package-level root-arena backing exactly as `codecSeenTab` is)
turns the same 40000-node encode into 0.14s and still decodes correctly.

**It is not in yet.** With the index, `mxc build ./pkg/token` segfaults after
four packages, and the stack is always the same:

    mxutil.ReadFile -> codecEncodeValue -> codecWriteRaw

with no fault operand printed. Without the index the same build reaches twenty
packages, so the fixture's graph is not the shape that breaks it: the compiler
encodes something the fixture does not - several sets live at once across worker
domains, and large raw blocks (the 11MB file that `codecWriteRaw` is writing).

Two hypotheses are ruled out by measurement: per-encode allocation (the second
attempt reused the tables and still crashed) and the chain-indexing bug from
§13.21 (fixed, and the fixture would have caught it).

Ruled out as the *cause* of the four-package crash, that is. What remains is that
the index and the compiler's encode paths disagree somewhere the fixture cannot
see, and the next step is a smaller graph that does reproduce it - start with a
`ReadFile`-shaped return (a large `[]byte`) through a function boundary.

### 13.24 The index passes every program and fails every compiler build

The fixture was extended with the shape that looked like the trigger: `makeBig`
returns an 11MB `[]byte` across a function boundary and `sumBig` checks its
contents, which is what `mxutil.ReadFile` does inside `main.selfBinaryHash`.
Measured, whole process:

| fixture case | linear | indexed |
| --- | --- | --- |
| 40000-node ring | 3.40s | 0.14s |
| + 11MB byte return | 5.14s | **0.26s** |

Both outputs correct, `codec-cycle-ok n=80000` and
`codec-big-ok len=11534336 sum=1470627840`. So the indexed codec is right for
every program shape tried, at a fifth of the time.

**And the stage4 compiler built against it cannot compile anything.** Bisected
with the indexed binary:

    ./pkg/mxutil   exit 139, zero packages completed
    ./pkg/types    exit 139, zero packages completed
    ./pkg/syntax   exit 139, two packages completed

It dies at once, on a package build, where the linear codec runs to twenty
packages. Concurrency is not required (pinning the box to one CPU changes
nothing). Nothing in the compiler's *inputs* is the trigger either - `mxutil` is
small and still dies.

What separates the two is the one thing the fixture does not do: the compiler
allocates in per-package arenas and opens and closes MANUAL PHASES around the
work, and it keeps several encode sets alive across those phases. The index adds
two slices per set, adopted from package-level bindings; if a set outlives the
phase whose arena backs anything it reaches, the linear scan still worked because
it only ever read `ptrs`, which is deliberately root-arena. The index reads the
tables too, and where the tables came from is the next thing to establish.

The index is reverted again. The fixture stays and is now the entry test for it:
any version that cannot run `codeccycle` is not a candidate, and any version that
runs it is not yet proven either.

### 13.25 The compiler crash is in arenaBump, not in the codec's logic

gdb launching the crashing build as a child (ptrace_scope allows that where
attaching does not) gives the frame the runtime's own report never did:

    #0 runtime.arenaBump (a=0x7fff81bc4000, size=16)
    #1 runtime.ArenaAllocTD
    #2 runtime.alloc (size=8)
    #3 runtime.codecEncodeValue (cb=..., ss=0x7fffc14578b0, ptr=0x7fffa9002028)
    #4.. runtime.codecEncodeValue, recursing on three pointers that cycle

Two facts in that frame. The encoder is **following a cycle** - the same three
pointers alternate down the stack - which happens when a back-reference is not
recognised. And `arenaBump` is bumping an arena at `0x7fff81bc4000`, a STACK
address: the current-arena pointer is not an arena at all.

**The index's answers are not the difference.** Instrumenting `codecSeenLookup`
so that every index miss falls back to the linear scan and reports a disagreement
printed nothing: over fourteen compiled packages the index never said "absent"
where the scan found a hit. That run also never crashed - it was still going when
a 600s bound stopped it, after fourteen packages, where the same binary without
the fallback died at zero. Pure reads cannot fix a bug, so what changed is timing
and layout, which is the signature every fault in this campaign has had.

So the index is very likely correct and the underlying defect is the one §13.16
named by another route: something hands the allocator a current-arena pointer
that came from a stack slot - an fn-stack or manual-phase slot that was reused.
The index perturbs when that slot is stale, and the linear scan does not.

The index stays out until that is fixed. The fixture and the measurements stay:
the fix is worth 20x on the encode path, and it is blocked by an arena-lifetime
defect rather than by its own design.

### 13.26 /tmp is tmpfs on this machine, and it was 80% full

`df -h /tmp` reports `tmpfs 7.6G 6.1G 1.6G 80% /tmp`. §13 states it is disk-backed
with a citation to `CLAUDE.md`; that is wrong here and the wrong claim cost a
build this round (`failed to run linker: signal: bus error`) because a link writes
into a full tmpfs. Two consequences that matter beyond the noise:

- **tmpfs pages are RAM, and they are charged to the cgroup that wrote them.** A
  boxed build that writes a large object into /tmp pays for it in the 1GB budget
  as well as in the node's memory. Any memory measurement taken while /tmp is
  near full is measuring the wrong thing.
- The large consumers are other work's leftovers (`/tmp/go1.27.5` 276M, `/tmp/pw`
  231M, `/tmp/orly-pre` 214M, `/tmp/trawl` 195M, `/tmp/prog` 194M). My own
  compiler binaries were 474M after this campaign; they are removed. Nothing here
  is a substitute for the `$HOME` rule in `CLAUDE.md`: nothing durable belongs in
  /tmp, and builds should write there only when there is room.

### 13.27 The crash under the indexed codec is in the arena-stability walk

With the index in place and an arena-shape check added to `arenaBump`, gdb gives a
different frame than §13.25 - the shape check does not fire, and the fault is one
level up:

    #0 runtime.codecIsStableArenaAddr (p=0x7fffb5803750)
    #1 runtime.codecIsStableAddr (p=0x7fffb5803750)
    #2 runtime.retPointeeDies
    #3 runtime.retPointeeDies (p=0x7fffb5803750)
    #4.. runtime.codecEncodeValue, still cycling three pointers

`codecIsStableArenaAddr` walks the root arena, the manual frame, the top of the fn
stack (`domainRoot.fnStack[fnTop]`), the sovereign groups of the dying frame, and
`codecOnStack(p)`. A fault there means one of those is not what it should be,
which is a different statement from "the codec's index is wrong".

So the picture is now: **the indexed codec makes the compiler reach this defect
sooner, and the defect is in the arena bookkeeping the codec consults** - the same
family as §13.16, §13.25 and the original `DTUPLE`/`AsPointer` faults. The index
itself has never produced a wrong answer when checked against the linear scan
(§13.25).

The arena-shape check in `arenaBump` stays: it is four compares, it passed a full
`-a` build and every fixture, and it turns one class of silent corruption into a
named panic. The index stays out.

### 13.28 The fault is the domain root itself, on a worker thread

gdb with line numbers:

    #0 runtime.codecIsStableArenaAddr (p=0x7fffcfa02000) at codec.mx:212
    #1 runtime.codecIsStableAddr
    #2 runtime.retPointeeDies
    #4 runtime.codecEncodeValue (typ=...pointer:named:ru...)
    rax 0x0   rdi 0x7fffcfa02000

Line 212 is `if domainRoot == nil {` - the first statement of the function, the
one that reads the thread-local domain root. `rax` is zero, so the load faulted on
a null base: **the thread that was encoding has no domain root to read.** Thread 3
in the dump is a worker.

Neither shape check fires (the fn-stack slot, the stable slot, `arenaBump`), which
is consistent: nothing was the wrong arena, the thread had no arena bookkeeping at
all.

That reframes the whole class again, and it is the fourth time the trail has led
here by a different route: the faults are never in the reader's logic, they are a
thread reaching Moxie code without the thread-local state the code assumes. The
codec index merely gives such a thread more to do before it gets there.

The two shape checks stay - they cost four compares on the fn-stack and stable
slots and they turn a silent bad-arena read into a named panic. The index stays
out.

**What to look at next:** which threads run Moxie code, how a worker's domain root
and package-global block are set up, and whether anything can enter Moxie on a
thread that never ran that setup - the runtime's own C entry points, a
`runtime.Panic` path, the signal handler, or a thread the OS created without the
runtime's knowledge.

### 13.29 Stage 6: the fault is in `sovGroupInDyingArena`

A one-shot stage marker before each check in `codecIsStableArenaAddr`, run against
the indexed codec that reproduces the crash, prints `STAGE 2 3 4 5 6` and then
dies. So every check up to and including `codecArenaContains(top, p)` completes,
and the fault is inside the next one:

    if sovGroupInDyingArena(top, p) { return false }

That function walks the sovereign groups of the frame being released
(`top.sovGroupList`) to decide whether data the group owns is about to be freed
with the frame. A null-base fault inside it means an entry of that list, or a
field of one, is not what it should be - and `arenaShapeOK(top)` passed, so the
arena itself is intact and the list hanging off it is the problem.

Two things this rules out with evidence rather than argument: the codec's index
(§13.25: it never disagreed with the linear scan) and `domainRoot` being nil
(§13.28: the one-shot NOROOT report never printed, so the line-212 attribution
was inlined code, not the nil check).

The stage markers were removed after the measurement - they run five times per
pointee and that is not a cost a codec can carry. The shape checks stay.

**Next:** shape-check `top.sovGroupList` and the `sovGroup` fields it reaches, the
same way `arenaShapeOK` does for arenas. The pattern holds: every fault in this
campaign has been a pointer that was already dead when it was read, and the list
walks have not been checked yet.

### 13.30 The range and owner tables are in step; the group is the dangling part

`sovRangeOwner` binary-searches `domainRoot.sovRanges` (pairs) and returns
`domainRoot.sovRangeOwners[k]`. Added a check that the two tables agree
(`len(sovRanges)` even and `len(sovRangeOwners) == len(sovRanges)/2`) and ran the
reproducer: it does not fire. The tables are consistent, so the fault is the
dereference of what the table returns - `sovGroupInDyingArena` reads `g.released`
and `g.data` on a group pointer, and if that group's memory has been recycled
those reads are exactly the null-base fault in the dump.

The registration bookkeeping looks complete on the surface: `sovRangeUnregister`
is called from `sovReleaseArena` and from `ArenaFree`, and `sovReleaseGroup` calls
`sovReleaseArena(g.data)`. What that leaves uncovered is the third way an arena
can stop holding what it held: a **reset**, not a free. `FnArenaPopFree` and the
manual-phase exit return an arena to the pool and reuse it; if a group's data
arena is one of those, its range stays registered while the memory behind it is
handed to the next frame. The owner entry then points at a group whose arena is
somebody else's, and the first read of `g.released` is a read of whatever is
there now.

That is the shape to check next: whether any path releases a group's data
*without* going through `sovReleaseArena`, and whether `sovReleaseGroup` can run
with `g.data` already reset. The check added to `sovRangeOwner` stays - it is two
comparisons and it names a broken invariant instead of faulting inside it.

The codec index is out again; the fixture still measures it at 5.14s linear
against 0.26s indexed.

### 13.31 The owner entry is a wild pointer, and the marker proves it by not firing

`sovGroup` now carries a liveness word: `sovGroupLive` written when a group is
created, `sovGroupDead` written by `sovReleaseGroup`, and checked in
`sovGroupInDyingArena` before the first field read. It is harmless on every good
run - the linear self-build still reaches twenty packages, `mlkem-kat`,
`os-net-time` and `codeccycle` all pass - and the plan now has a name for the case
it catches.

**It does not fire on the crash.** With the indexed codec the process still
segfaults and no `SOVG-BAD` line appears, which is informative precisely because
the check reads `g.magic` as its first access. If `g` were a *recycled* group
struct, that read would succeed and report a dead magic. It does not: the read is
the fault. So `domainRoot.sovRangeOwners[k]` is not a group at all - it is a
wild pointer, and the table passed it out.

That moves the question back one step, to the write: whoever calls
`sovRangeRegister(base, size, owner)` with a pointer that is not a live group
puts it there. §13.30 established the tables are the same length, so it is not an
index that overran; it is a value.

The next check belongs on the store - `sovRangeRegister` validating its `owner`
argument the same way, and naming the caller when it is not a live group - rather
than on the read, which is too late by then.

The codec index stays out. The fixture still measures it: 5.14s linear against
0.26s indexed, same output.

### 13.32 A bequest is only a promise if the struct outlives the arena

`sovInvalidateArena` skips any group whose `ctxArena` is not the arena being
released, on the rule that a relocation moved the receiver and the new arena will
release the group. That rule assumes the GROUP STRUCT survives the arena - and the
struct is allocated in the arena that held the receiver when the group was created,
which can be the arena being released right now. When it is, the group is not
bequeathed by anyone: its memory is about to be unmapped or recycled, and its range
entry in `domainRoot.sovRanges`/`sovRangeOwners` stays behind pointing at it. A
later pointee lookup then returns a pointer into dead memory, which is exactly the
"read of `g.magic` faults" that §13.31 could not explain any other way.

The fix retires such a group when the arena that holds its struct is released:
unregister its data range, mark it released and dead, drop `g.data`, and count it
as a refused release as before.

Measured:

| build | before | after |
| --- | --- | --- |
| `mxc build ./_mxc_stage4` (linear codec) | 20 packages, then the quadratic stall | 20 packages, then the quadratic stall |
| `mxc build ./pkg/mxutil` (indexed codec) | segfault at 0 packages | segfault at **4** packages |

So it is not the whole story, and it is not nothing: retiring groups whose struct
dies moved the indexed run four packages past the point where it used to die
instantly. The fixtures are unchanged: `mlkem-kat`, `os-net-time`, `codeccycle`
all pass.

The remaining crash is the next round's question, and it should start from the same
place this one ended: which arena a group struct is allocated in, and whether every
release path proves the struct is going before it promises the group to another
arena.

### 13.33 Correction: the group struct is root-allocated, and the write path is clean

Two things §13.32 got wrong, both now fixed in the tree rather than in prose.

**The struct does not live in the receiver's arena.** `codecSovereignArena` calls
`SetCurrentArena(trueRootArena())` and then `sovGroupTake()`, so a group struct is
ROOT-lifetime and is recycled from a pool, not unmapped with a frame. The
"bequest is a lie because the struct dies" reasoning was therefore wrong, and the
retirement added for it is reverted: it was a change justified by a story the code
does not tell.

**The magic has to be set before the range is registered.** `sovRangeRegister` is
called immediately after the group is taken and before `g.recv` is assigned, so the
first version of the registration check fired on `mlkem-kat` in a healthy run.
`sovGroupLive` is now written straight after `sovGroupTake()`.

**A nil owner is normal.** `sovRangeRegister` is called for every new segment of
every arena (`sovAddRec -> ArenaAlloc -> arenaBump -> arenaOpenSegment`), and only
a sovereign data arena has a group, so the check now refuses only a NON-NIL owner
that is not live.

With those corrections: `mlkem-kat`, `os-net-time` and `codeccycle` pass, the plain
self-build still reaches twenty packages, and the indexed reproducer still crashes
at four packages **without** the registration check firing. So nothing writes a
dead owner into the table, and the wild entry §13.31 observed must come from the
table's own storage or from the read itself - the two things left.

The registration check and the liveness word stay. They cost nothing on a healthy
run, they caught an ordering error in this round, and they close off the write side
of the range table as a source.

### 13.34 The indexed scan lands, off by default

The address index is in the tree and it is not on. `codecSeenSet` carries
`hash`, `chain` and `mask`; `codecSeenInit` allocates the tables only when the
switch is set; `codecSeenLookup` uses the chain walk when `hash != nil` and the
linear scan when it is not, so a set without an index behaves exactly as before
and the two paths share one `ptrs` array.

The switch is `runtime.SetCodecSeenIndex(bool)`. The runtime has no accessor for
the environment, so the compiler reads `MOXIE_CODEC_SEEN_INDEX` at startup and
calls it, the same way it reads the other diagnostic switches; a test program can
call it directly, which `tests/features/codeccycle` now does when it is given
`indexed` as its first argument.

Measured through the fixture, whole process, in the box:

| run | time |
| --- | --- |
| `codeccycle` (linear) | 5.81s |
| `codeccycle indexed` | **0.25s** |

Both print `codec-cycle-ok n=80000` and `codec-big-ok len=11534336
sum=1470627840`. `mlkem-kat`, `os-net-time` and `tar-writes-land` pass with the
switch off and `mlkem-kat` passes with it on.

**Why it is not the default.** With the switch on, the stage4 compiler crashes
when it compiles its own packages (four packages, then a segfault inside the
codec's arena-stability walk), and that is unexplained. Everything checked so far
is clean: the index's answers match the linear scan over fourteen packages
(§13.25), `domainRoot` is not nil (§13.28), the range and owner tables agree
(§13.30), the write path stores only live groups (§13.33). The remaining
difference between a program and the compiler is that the compiler opens manual
arena phases and encodes across them.

A switch with a documented blocker is the honest form for a 23x optimisation that
cannot yet be turned on: the work is in the tree, the fixture gates it, and the
default path is untouched.

## 15. The execution plan from here

The gates in §9 are unchanged. What has changed is the distance to the first one,
and it is worth writing down in one place because the log above reaches it by a
long route.

**Where the work stands.**

- The compiler builds, and the fixtures that exercise the runtime - crypto, the
  network, tar, and now the codec's own seen table - all pass.
- A self-build does not finish. It reaches twenty of thirty-nine packages and then
  spends tens of minutes inside one package, because the encoder's seen-set lookup
  is linear over every pointer it has registered, so an encode of n pointers costs
  O(n^2). Measured on a fixture: 5.81s at 40000 nodes, 4.3x the time for 2x the
  nodes.
- The fix for that is written, tested and off: an address index in the seen set
  takes the same fixture to 0.25s. It is off because switching it on makes the
  compiler segfault when it compiles its own packages, and every hypothesis for
  that has been excluded - the index's answers, the domain root, the range and
  owner tables, the write path.

**The order of work, and why it is that order.**

1. **One complete self-build, with the index off.** Nothing else can be measured
   until a stage4-built compiler exists: every number in §9's G0 is a comparison
   against a compiler at its fixpoint, and today's is built by legacy. This is the
   first thing to finish, and it is a waiting problem rather than a diagnosis
   problem - the run is bounded, the log is `ci-*` lines, and the ratio between the
   declaration pass and the member loop comes out of it directly.
2. **`s2 == s3`.** A self-build that completes once is a milestone; a self-build
   that reproduces itself is the baseline the whole plan assumes. If the two
   binaries differ, that difference is the first thing to understand, not the
   second.
3. **The indexed crash, on an input that reproduces it in seconds.** `mxc build
   ./pkg/mxutil` with the switch on dies after four packages, so the loop is
   minutes long, not hours. The remaining unexplored difference between a program
   and the compiler is the manual arena phase: the compiler opens one around each
   member's emit, and a fixture that encodes across a phase boundary is the test
   that has not been written.
4. **G0 again with the index on.** The number that decides G1 is the member loop's
   share of `ci-*`. It measured 97.9% on the twenty packages that compiled before
   the wall, against 96.8% in the profile of record, so the expectation is that
   G1 follows immediately.
5. **G1 to G7 as §9 states them.** Splitting the function, per-member
   accumulators, chunking, the fork pool, the per-chunk cache, the measurement
   pass, the declaration artifact.

**The one structural risk worth stating.** The compiler's own memory discipline is
what this work multiplies: every gate above assumes one package can be compiled by
several workers at once without sharing state that outlives an arena. Nine of the
last twenty rounds went into defects of exactly that kind - a pointer read after
the arena that held it was released. Parallelising before those are gone would
multiply the number of ways to reach them, which is why steps 1 to 3 come before G1
and not after it.

### 15.1 The manual-phase fixture passes both ways

`tests/features/codecphase` builds a 4000-node ring and a 64KB byte slice inside
`runtime.ManualArenaEnter(a)` and returns them through the return protocol, eight
rounds, then exits the phase - the shape the compiler's member loop has, where
every pointer-bearing return inside the emit window runs the codec with a manual
frame on the arena stack.

    codec-phase-ok sum=130830720      (linear scan)
    codec-phase-ok sum=130830720      (indexed scan)

Same result both ways, no crash. So a manual phase around the encode is not by
itself what breaks the indexed run: the compiler does something else as well, and
the fixture rules out the simplest version of the hypothesis in §15 step 3.

### 15.2 The long self-build does not finish in 45 minutes

A self-build with the index off, bounded at four hours, was still inside
`moxielang.dev/pkg/token` after forty-five minutes with twenty of thirty-nine
packages done. It was stopped. That is the wall stated in §15 measured rather than
assumed: the build is not "slow", it is quadratic in a package's pointer count, and
`token` is the package where that matters most.

The consequence for planning is that G0 cannot be reached by waiting. Step 1 of §15
needs the indexed scan, which means step 3 (the indexed crash) is not just the next
item, it is the only item: everything else is downstream of a build that finishes
in minutes rather than hours.

### 13.35 The index was returning the wrong entry, and the index is what goes on the wire

`MOXIE_CODEC_SEEN_VERIFY=1` makes every indexed lookup compare its answer with the
linear scan. Inside the compiler, on the graphs only the compiler produces, it
printed twenty-one disagreements in one build, all of the same shape:

    IDX-HITDIFF idx=28 lin=27

Two entries carry the same address with different encoded sizes - a struct shares
its address with its first field - and both satisfy `entrySize >= pointeeSize`, so
both are "valid" back-references *in memory*. They are not interchangeable on the
wire: the number written is the entry index, and the decoder resolves it against
the entry IT decoded at that number. The chain walk returned the newest match, the
linear scan returned the oldest, and the encoder and decoder disagreed from that
point on.

That is the defect the whole campaign has been failing to name. Every fixture
passed because every fixture returned the same answer both ways.

The fix is one line of intent: the indexed lookup now walks its chain to the lowest
matching entry, which is exactly what the linear scan returns. With that:

| build | before | after |
| --- | --- | --- |
| `MOXIE_CODEC_SEEN_VERIFY=1`, indexed | 21 `IDX-HITDIFF`, dies at 4 packages | **0**, dies at 14 packages |
| failure at 14 packages | segfault in the arena-stability walk | `out of memory: mmap 1048576 bytes failed, live 3222216704` |

So the segfault is gone and what is left is memory: the compiler's own 3GB ceiling,
reached while compiling `pkg/mxutil`'s closure. That is a different problem, and a
measurable one.

The verify switch stays: it is ruinously slow, but it is the test that catches this
class - an index that answers "a" where the scan answers "b" - and it belongs on
whenever the index changes.

### 13.36 A dead-memory pattern makes the next defect immediate and deterministic

`MOXIE_POISON_FREE=1` makes `ArenaReset` overwrite every byte the arena handed out
with `0xdd` before the region is reused. It is a pass over the whole frame, so it
is off by default and it is a diagnostic, not a mode. What it buys is the thing the
last twenty rounds could not get: a stale read no longer returns whatever the next
frame happened to write there, so the reader fails on the FIRST bad read instead of
faulting wherever the heap layout puts it.

On the fixtures it changes nothing - `mlkem-kat` and `codeccycle` pass with it on
and off, which is the control that says the pattern is not itself a bug.

On the indexed compiler build it makes the failure deterministic. `mxc build
./pkg/mxutil` with the index and the pattern on dies at once, at zero completed
packages, with:

    runtime.sovReleaseArena  alloc.mx:2108   fault operand=0x0

instead of a segfault somewhere inside the codec after four packages, one that
moved every time the build changed. `sovReleaseArena` reading a poisoned arena means
a sovereign group still references a data arena that was RESET - not freed, reset -
while the group was alive. That is a specific defect with a specific name, found in
one run because the pattern does not lie about what is dead.

The next round starts there: which path resets a sovereign data arena with a live
group pointing at it, and why the reset's `arenaReleaseGroups` does not catch the
group when the free path's does.

## 16. The instruments this plan built, and what each one is for

Thirty-three rounds went into the compiler not surviving its own build. The gates
did not move, but the tools to move them exist now, and a plan that expects someone
else to start at G1 should say what is in the drawer. Every switch below is off by
default, costs nothing when off, and is named with the thing it found.

| instrument | switch | what it does | what it found |
| --- | --- | --- | --- |
| SIGQUIT sampler | `kill -QUIT <tid>` | prints the interrupted pc and sp and returns, so a stuck build can be asked where it is without a debugger | the quadratic `codecSeenLookup` (§13.20) |
| seen-set index | `MOXIE_CODEC_SEEN_INDEX=1` | hashes the pointer set instead of scanning it | 5.81s to 0.25s on the same encode (§13.23, 13.34) |
| index verifier | `MOXIE_CODEC_SEEN_VERIFY=1` | compares every indexed answer with the linear scan | the index returning the wrong entry (§13.35) |
| dead-memory pattern | `MOXIE_POISON_FREE=1` | fills a reset arena's bytes with 0xdd | a stale group over a reset arena, deterministically (§13.36) |
| inaccessible frees | `MOXIE_PROTECT_FREE=1` | freed regions above a megabyte become `PROT_NONE` | that protecting every region exhausts the address space (§13.40) |
| free-site table | always on | records which path freed each arena address | two rounds of false positives before it was clean (§13.45) |
| page check | `MOXIE_POISON_FREE=1`, cached | `mincore` on an arena before its first field read | it slows the build enough to hide the defect (§13.44) |
| faulting stack | always on | sixty-four words from the SIGSEGV handler's SP | not yet fired (§13.43) |
| arena shape checks | always on | four compares in `arenaBump`, the fn-stack and stable slots | nothing yet; they turn the next one into a name |
| group liveness word | always on | magic on create, poison on release, checked before the first field read | an ordering error in group creation (§13.33) |
| range table invariant | always on | the two sovereign range tables must stay the same length | rules the tables out as a corruption source (§13.30) |
| function and statement trace | `MOXIE_FUNC_TRACE=1` | names the body and statement a build is in | the stall is not in one function (§13.16) |
| durable-scope trace | `MOXIE_DURABLE_TRACE=1` | the DBEGIN report, gated | it cost most of the build when ungated (§13.13) |
| per-phase timing | `MOXIE_TIME_DIAG=1` | `build`/`checks`/`emit`/`tail` per member | the member loop at 97.9% of `ci-*` (§13.12) |

**One rule earns its place beside them: after any change to `src/runtime`, rebuild
with `-a` -** the compiler and everything it links. The per-package cache is
layout-blind, and a stale runtime against a new struct is a deterministic
first-byte decode failure that looks like a codec defect (§13.22).

**What is still open.** The indexed build fails at `sovReleaseArena` reading an
arena that was reset with a live group pointing at it, and that is the next thing
to fix. The linear build does not get past `pkg/token` in any time worth waiting
for. Both routes to G0 run through the same defect, which is why §15 puts it before
G1 rather than beside it.

### 13.37 Correction: the pattern was overwriting the arena struct

§13.36 is wrong about what it found, and the way it was wrong is worth keeping.

`arenaPoison` is meant to fill the bytes an arena has *handed out*. It filled
`[base, base+off)` instead, and for region 0 `base` is the start of the **Arena
struct and its carved region table** - `off` counts from the region base, and the
data begins at `dataOff`. So the first version scribbled 0xdd over the arena's own
bookkeeping, which is why `sovReleaseArena` then faulted the instant a build
started, deterministically, at zero packages.

The pattern now starts at `dataOff` for region 0. With that correction:

| run | result |
| --- | --- |
| fixtures, pattern on | `mlkem-kat`, `codeccycle` (both cases) pass - same as with it off |
| indexed build, pattern on | 4 packages, then a segfault with no operand printed |

So the "deterministic location" of §13.36 was an artifact of my own instrument, not
a property of the defect, and the honest state is the one before it: the indexed
build dies after four packages somewhere the runtime does not report.

**The rule this earns.** An instrument that writes memory has to be as carefully
scoped as the code it inspects: this is the second time in this campaign that a
diagnostic was the fault being reported (the first was the DBEGIN report costing
most of a build, §13.13). Re-run the fixture suite after any change to a pattern,
and treat a "sudden determinism" as a suspect rather than a result.

### 13.38 The current-arena slot holds a stack address

With the codec fixed (§13.35) and the pattern corrected (§13.37), gdb gives a
frame that names the real defect without any inference:

    #0 runtime.arenaBump (a=0x7fff9410c000, size=48)
    #1 runtime.ArenaAllocTD (a=0x7fff9410c000, size=48, td=0x0)
    #2 runtime.ArenaAlloc (a=0x30, size=48)
    #3 runtime.sovAddRec (g=0x7fff8df804f0, ...)
    #4 runtime.ArenaAllocTD (size=16)
    #5 runtime.alloc (size=8)
    #6 runtime.codecEncodeValue

Read the registers with the source: `sovAddRec` calls
`ArenaAlloc(g.allocTbl, unsafe.Sizeof(sovRecord{}))`, `sovRecord` is 48 bytes, and
`rdi` at the fault is `0x30`. So `g.allocTbl` held **48** - a size, not an arena -
and both `a` and `g` in the frames above are `0x7fff...`, STACK addresses. Groups
are root-arena objects; an arena is a mapped region. Neither of those pointers is
what its type says it is.

The chain that produces it is the ordinary one: `codecEncodeValue` allocates
(`alloc`, `size=8`), `alloc` reads the CURRENT ARENA, and the current-arena slot
returned a stack address. From there every frame is reading fields out of a frame
that belongs to the encoder's caller, which is why the failure looks different in
every build: the "arena" is whatever that stack frame holds.

This is §13.28's finding - the domain root read faulting - arrived at from the
inside. The current-arena slot, not the codec, is the thing to fix.

**Where to look next:** every writer of the fn stack (`SetCurrentArena`,
`ManualArenaEnter`, `FnArenaPush`/`FnArenaPop`) and the rule that they must push a
pointer that is a mapped arena. The check already exists in `arenaBump` (§13.23) but
it runs after the damage; the same shape test belongs in the writers, where the
stack address is still available to name.

### 13.39 Three checks at the writers, and none of them fires

The arena-stack slots are written in three places and read in two, so the check
went into all of them, gated by `MOXIE_POISON_FREE` so a normal build pays nothing:

- `SetCurrentArena`: a pushed pointer that does not have the shape of an arena.
- `CurrentArena`: `fnTop` out of range, or a slot that is not an arena.
- `alloc`: the slot it is about to allocate in, tested with `arenaShapeOK` AND
  `arenaInLiveList` - the second compares against `liveArenaHead`, the root arena
  and `rootArenaAddr`, so a stack frame that merely looks like an arena cannot pass
  it the way it passes the shape test.

None of the three reports anything before the indexed build dies. That is a
result, not a no-op: the bad arena pointer the gdb frame in §13.38 showed does not
arrive through the arena stack. The slot holds a pointer that IS in the live list,
so either the live list is not the set of arenas I think it is, or the corruption is
one level down - a field of a live arena or of the group it names, not the slot.

The gdb frame that started this was `sovAddRec(g=0x7fff8df804f0)` with `g` a stack
address, reached as `a.owner` from an arena that passed every test. `a.owner` is a
`*sovGroup`, groups are root-allocated by `sovGroupTake`, and `sovReleaseArena`
clears `a.owner` when the arena is pooled - so the question is which of those three
facts is not true in this build.

**Next:** validate `a.owner` where it is used (`sovAddRec`'s caller and
`ArenaAllocTD`), the same way `a` was just validated. The chain to explain is now
one field, not a stack.

### 13.40 Inaccessible frees, and the next experiment that will settle it

`MOXIE_PROTECT_FREE=1` makes `sysUnmap` turn a freed region into `PROT_NONE` instead
of returning it to the kernel, so a use after free faults on the first access at the
exact address instead of reading whatever the next mapping put there.

Two things learned by running it. **Protecting every region crashes the compiler**:
the address space fills with reservations and the legacy compiler dies with a Go
SIGSEGV during the build - my first version did exactly that. **Protecting only
regions of a megabyte and up is harmless** - the build succeeds, `mlkem-kat` and
`codeccycle` pass - and it changes nothing about the indexed crash, which still
lands at four packages with no operand printed.

So the fault is not a use-after-free of a large region either. Six checks now sit in
the runtime's own writers and readers (arena stack, slot, owner, group, range
tables) and none of them fires before the crash.

**The experiment that will settle it** does not depend on finding the bad pointer at
all: build one package twice, once with the linear scan and once with the index, and
compare the emitted object files. If the bytes are identical, the index does not
change any output and the crash is timing in code that was always wrong; if they
differ, the difference is the semantic effect of the index and it can be bisected a
package at a time, which is minutes rather than hours.

### 13.41 The index reallocated its tables on every encode

The compiled evidence for §13.40's first branch is in: a fixture built twice, once
with the linear scan and once with the index, produces **the same binary** -
`ed0fd7114fa76ab5`, 2441736 bytes, identical sha256. The index changes no output.

That made the memory numbers worth another look. With the index on, the compiler was
at `rss=2129MB maps=539 mapMB=3126` after four packages, against ~400MB for the
linear scan after twenty. The cause was mine: `codecSeenIdxGrow` stored the grown
tables back with `resize(h, 0)`, which keeps the backing but reports length 0 - and
`codecSeenIdxAdopt` tested `len(codecSeenIdxH) < n`. A zero length is always less
than 256, so **every encode allocated two fresh root-arena tables**. The reusable
table never was one.

Fixed by keeping the tables at full length and storing their size in
`codecSeenIdxCap`, which is what the adopt test now uses. Measured after:

| build | before | after |
| --- | --- | --- |
| indexed `./pkg/mxutil` | 4 packages, 2129MB | 6 packages, **960MB** at the last completed one |
| fixtures | pass | pass, and `codeccycle` still 0.23s |

The crash remains, six packages in. What changed is the budget it happens in: the
compiler is no longer burning the root arena on a table it already had.

### 13.42 The crash is not the index's: the default build does it too

The control that should have been run forty rounds ago: the **linear** compiler, no
switches, `mxc build ./pkg/mxutil`.

    8 packages, rss=318MB, then
    panic: runtime error at 0x...2b1ea3: caught signal SIGSEGV
      fault operand=0x7c6534422000
    -> runtime.arenaBump, alloc.mx, the first field read of the arena

Arena at an address with nothing mapped behind it, 318MB resident, no memory
pressure at all. So every "the indexed codec crashes the compiler" statement in
this document from §13.23 onward is wrong in its attribution: the compiler crashes
in the default configuration, and the index changes only *where* it stops - six
packages instead of eight - by changing the timing.

That is worth stating plainly because it re-frames the work: there is no fast-path
defect to fix before turning the index on. There is one defect, it is in the default
build, and the index merely makes it arrive ~30% sooner.

`MOXIE_POISON_FREE=1` hides it (twenty packages and still going when a fifteen
minute bound stopped it) because the pattern makes every reset far more expensive
and the build does not reach the same states in the same order. So the crash is
reproducible with no switches at all, in two to four minutes, which is the harness
the next round should use.

**New instrument:** `addrMapped` - a `mincore` wrapper in the C runtime - answers
whether the page behind a pointer exists, which is the only test that can run
*before* the first field read of an arena. It is wired into `alloc` behind the
poison switch and has not yet fired, because the poison path does not reach the
crash; it belongs on the default path when the next round resumes.

### 13.43 The defect hides from every instrument that slows the build

Round 40 found that the plain default build crashes on `./pkg/mxutil` after eight
packages. Every attempt to observe it since has made it go away, and the pattern is
now unambiguous:

| run | result |
| --- | --- |
| default, warm cache | crash at 8 packages, 318MB, `arenaBump` on an unmapped arena |
| default + `mincore` check on every allocation | 20+ packages, no crash, still running at the bound |
| default + `MOXIE_POISON_FREE` | 20 packages, no crash |
| default pinned to one CPU | 4 packages in fifteen minutes, no crash |
| default, built `-a`, cold cache | 20+ packages, no crash |

Anything that slows the build, or changes the memory layout, hides it. That is the
signature of a race between domains or of a read of memory whose contents depend on
allocation order - and the practical consequence matters more than the diagnosis:
**reproduce first, instrument second, and never instrument the path you are trying to
reproduce on.**

Two instruments added this round, both gated:

- the SIGSEGV handler now prints sixty-four words from the FAULTING stack pointer,
  read out of the ucontext, instead of relying on the Moxie-side report - which
  formats from the handler's own stack and printed an empty `from:` line on every
  worker-thread fault;
- `addrMapped`, a `mincore` wrapper, answers whether the page behind a pointer
  exists before the first field read.

Neither has fired yet, because no run since has reached the crash. They are in the
tree for the run that does.

### 15.3 Where §15 stands after rounds 31 to 42

§15's order is unchanged; three of its premises are now measured rather than
assumed, and one of them was wrong.

- **The indexed codec changes no output.** A fixture built with the linear scan and
  with the index is byte-identical (§13.41). So the index is a pure speed change -
  5.81s to 0.25s on the same encode - and turning it on cannot alter what the
  compiler emits.
- **The crash is not the index's.** The plain default build crashes on
  `./pkg/mxutil` after eight packages at 318MB (§13.42). The index moves that to six
  packages by changing the timing, nothing more. §15 step 3 said "the indexed crash";
  the accurate statement is "the crash, which the index reaches sooner".
- **The crash hides from instrumentation** (§13.43). Every check that slows the build
  down - an allocation-time `mincore` test, the dead-memory pattern, one CPU, a cold
  cache - makes it go away. That is a race or an allocation-order-dependent read, and
  it means the reproduction has to be the plain, warm, fast build with nothing
  enabled.

**What this changes about the order.** Step 3 becomes: warm the package cache with a
self-build (which caches twenty of thirty-nine packages even when it does not
finish), then run `mxc build ./pkg/mxutil` - a closure that is mostly those packages
- on the warm cache, plain, and read the sixty-four stack words the SIGSEGV handler
now prints from the faulting stack pointer. Steps 1, 2 and 4 are then as written.

**What has not changed.** G1 onwards, and the reason the parallel work comes after
the memory work rather than beside it.

## 17. Status at round 43, and the shortest path out

This is the honest state of the work, and it is written so that whichever round
reads it next does not have to reconstruct it from the log.

**Verified, on the committed tree.**

- stage4 builds with `-a`; `mlkem-kat`, `os-net-time`, `tar-writes-land`,
  `codeccycle` (both modes) and `codecphase` pass, with the dead-memory pattern on
  and off.
- The indexed seen-set scan is byte-identical in output to the linear scan (§13.41)
  and 23x faster on an encode large enough to measure (§13.34).
- The codec's index returned the wrong entry for one address registered twice; fixed
  by returning the lowest match (§13.35), with a verifier that reports zero
  disagreements.
- The index was reallocating its tables on every encode through a `resize(s, 0)`
  length test; fixed, and the indexed compiler's peak fell from 2129MB to 960MB
  (§13.41).
- Instruments: SIGQUIT sampler, dead-memory pattern, inaccessible frees, per-index
  verification, arena shape checks, group liveness word, range-table invariant,
  per-phase timing, function and statement traces, and now sixty-four stack words
  from the faulting stack pointer in the SIGSEGV handler (§16, §13.43).

**Not done, and why.**

- **No self-build completes.** The plain build crashes after eight packages in
  `arenaBump` on an arena whose page is not mapped (§13.42). Every instrument that
  slows the build hides it (§13.43), so the flaw is a dangling arena reference whose
  target's fate depends on allocation order, and the stack the handler now prints is
  the missing evidence.
- **G0 is not measured.** It cannot be: it compares against a stage4-built compiler,
  and there is not one.
- **G1 to G7 have not started**, for the reason §15 states - the compiler's memory
  discipline is what parallelism multiplies.

**The shortest path, in order.**

1. Pick a reproduction target whose closure does not include `mxregexp`. The
   `pkg/mxutil` target does include it, which is why several rounds stalled in
   `parseRepeat` instead of crashing: the quadratic encode is in the closure.
2. Warm the package cache with a self-build, then run that target plain. Read the
   `sp+N` lines the handler prints, resolve the code addresses with `addr2line`,
   and the caller of `arenaBump` is named.
3. Fix the dangling reference that names.
4. Turn the index on by default, re-measure, and only then start §9's G0.

**Verification at round 44, on the committed tree.** `moxie build -a ./_mxc_stage4`
succeeds; `mlkem-kat`, `os-net-time`, `tar-writes-land`, `codeccycle` (linear and
indexed) and `codecphase` all pass. That is the state a reader can start from.

### 13.44 The machine got slower, and the reproduction went with it

The page check was made always-on for one round, with a cache so it runs once per
arena *change* rather than once per allocation. Result: twenty packages completed and
the crash did not happen - and the run took fifteen minutes for what had taken three
minutes for eight packages in §13.42.

The check itself costs one `mincore` per arena switch, which in a compiler is one per
function frame: measurable, and measurable in the direction that matters, because
every extra microsecond per frame is time the defect does not spend in the window
where it fires.

So it is gated again. What this round adds to §13.43 is a second variable: the *box*
is slower than it was this morning (`/tmp` at 76% of a 7.6GB tmpfs, other work on the
machine), and the defect's window is narrow enough that the machine's speed is part
of the reproduction conditions. A run that cannot reproduce has to say which of the
two changed - the code or the machine - before it concludes anything about the
defect.

### 13.45 A free-site table, and two rounds of false positives before it was clean

The crash is a use of an arena at an unmapped address, so the question is which path
freed it. `freeSiteTab` answers that without a syscall, a stack scan or a debugger:
an 8192-slot open-addressed table keyed by arena address, written by the three places
that free one (ArenaFree, the sov release path, the pool return), read on every arena
*change* in `alloc`.

Two false-positive rounds before it was worth anything:

1. The pool hand-out path re-issues an arena, so a later use is legitimate. Recording
   the forget at `sovNewArena` alone left reports for every other re-issue.
2. Even that was not enough, because the kernel itself can hand the same address back
   from a fresh `mmap`. A healthy fixture still produced eight reports.

The forget now sits in `arenaLiveAdd`, the one function every arena passes through
when it becomes live, whichever path created it. With that:

| run | reports |
| --- | --- |
| `mlkem-kat` | 0 |
| `mxc build ./pkg/mxutil` | 0 - and the run did not reach the crash |

The earlier 16 reports (site 2, the sov release path) were from the leaky version, so
they prove nothing; what they did was point at the release path as the one to watch.
The instrument is clean, cheap, and silent, which is the state it needs to be in when
a fast run finally reaches the defect.

### 13.46 The closure trap: three targets, one quadratic

Every reproduction attempt this session ran `mxc build ./pkg/mxutil` or `./pkg/types`,
and both closures contain packages whose own compilation hits the quadratic codec:

- `./pkg/mxutil` pulls in `mxregexp`, and every run - warm cache or not - spends its
  life in `SSA mem fn=parseRepeat` at ~350MB and never reaches the point where the
  arena defect fires;
- `./pkg/types` pulls in `token` (124 members), the same story one package later.

So the reproduction has been racing the quadratic, not the defect. A run that took
three minutes and crashed at eight packages in §13.42 did so because the cache was
warm enough to get past those two packages; every run since has not been, and no
amount of waiting fixes a closure that contains the slowest thing in the tree.

**The target has to be chosen for its closure.** What is needed is a package set large
enough to exercise the compiler's own type graphs and free of `mxregexp` and `token`:

- `./src/runtime` - one large package, neither of the two in its closure;
- a crypto fixture - `tests/features/mlkem_kat` builds in minutes and compiles a real
  closure, with no `mxregexp` and no `token`.

That is step 1 of §17 done properly, and it is the reason §17 step 1 mattered enough to
write down: the wrong target makes every other instrument useless, however good it is.
