# Nanoize: the remaining open issues

Revision 3, 2026-12-11. Working plan, executed. The feature work it follows is
[plan-non-nano-features.md](plan-non-nano-features.md), whose acceptance was
**82 of 82 feature fixtures on the pair** (A built by legacy, B built by A) and
**81 of 81 restriction fixtures**; this plan's changes moved both numbers and the
tree now measures **85 of 85** and **79 of 79** (two restriction fixtures were
retired as testing rules that do not exist). The defect record is
[decisions.md](decisions.md); the rules are [type-rules.md](type-rules.md).

All six defects this plan named are closed. R34, R33, R35, R37 and R22 as
decisions or fixes; **R59 was reproduced, root-caused and fixed** on the last
run, and R44 stays closed as not reproducible. The pair is green on the final
tree: **85 of 85 features, 79 of 79 restrictions**. What is left is the cold
sweep (A7). Section 2 says what each one turned out to be.

## 0. What "remaining" means

The feature fixtures prove the language works on the programs the plan wrote. They
cannot prove three things, and those are this plan's subject:

1. **A defect that needs a rarer input.** R59 needs one build in eight. R44 needs a
   cold build in a state nobody has characterised. A suite that passes does not
   exercise them.
2. **A rule with no fixture.** R33 (zero-tail equality), R35 (what may cross a spawn
   boundary) and R37 (returned values sharing a graph) are each a stated or assumed
   rule that no test pins, so "green" says nothing about them.
3. **A measurement that was sampled.** A7 (cold `-a`) is nine cases, one per tier.
   The full 83 has never run cold.

And there is a fourth, bookkeeping: **`decisions.md` has OPEN markers on rows that
were fixed later under a different row number.** A reader cannot tell which are
real. Reconciling them is the first task because every later task depends on
knowing what is actually open.

## 1. Method

The rules that produced the current state, which this plan inherits:

- **Every build and run goes through `scripts/moxbox.sh`.** It names the scope
  the compiler looks for; since 2026-12-05 it sets NO memory limit and NO cpuset,
  and the compiler's `nproc-1` heuristic therefore runs three workers on this
  four-CPU machine. The 1 GB cap and the two-thread pin described in this plan's
  first revision are history: a cold three-worker build of the stdlib closure
  peaks over a gigabyte, so the cap would have killed a build that was working
  as designed. Peak RSS is still recorded, as a measurement rather than a
  constraint: the largest single worker sits at ~460 MB and the whole three-way
  tree at ~1.27 GB including clang and ld.
  The box is not a gate on builds any more, and it is still the instrument for a
  PROGRAM that uses a lot of memory: box the feature run, read the peak, profile
  what grew. That is the owner's rule from 2026-12-11 and it is in
  `scripts/moxbox.sh`.
- **One compiler invocation at a time.** Two builds at once share
  `mxbuild.scope`, and the second stops the first. The worker count is not a
  flag: the compiler asks `nproc` and picks `nproc-1`, which is three on this
  machine. `-j 1` was the rule while the box was pinned to two threads; it is not
  the default now, and a run that means to test the pool says so.
- **Measurement before mechanism.** This session refuted four mechanisms for R59 by
  measuring them (non-atomic cache writes, a missing `.mxh`, lazily materialised
  providers, dead reporter paths). Each refutation cost less than the fix would
  have.
- **A green run is a run, not a property.** `iface/stringer` passed and failed on
  the same binary in this session. Never close an intermittent defect on one green
  run; close it on a rate.
- **The pair is only a pair while B is newer than the compiler source.** Any change
  under `_mxc_stage4/`, `pkg/` or `src/runtime/` invalidates `mxc-feat-b`, and the
  runner reports the resulting failure as a build error on side B, which reads like
  a fixture regression (R70).
- **Wood law.** A compiler change lands in `legacy/` first and `_mxc_stage4/`
  second, in the same commit or adjacent ones.

## 2. Inventory

### 2.1 Stale markers - one measurement each, cheapest first

Each row was fixed later under a different number, or its symptom is gone. Closing
them is a measurement, not a fix.

| row | what it claimed | how to close |
|---|---|---|
| R27 | a map sent on a channel that never crossed a spawn is aliased | superseded by R53 (FIXED); `maps/codec` prints `copy 4 4 3`. Confirm and mark superseded |
| R39, R40 | an untyped integer binding takes `int32`; a package exporting constants above 2^31 mis-exports | superseded by R51 (FIXED): the unspelled binding is a declaration-site error. `f7/const_overflow` pins it |
| R41 | the compiler segfaults emitting `math/rand` | `f7/rand` builds and runs; confirm on a cold build |
| R42 | `compress/flate` round trip fails with a codec arena escape | `f7/flate` passes on the pair; confirm and close |
| R45, R50 | interface dispatch finds no implementation | fixed by R50's prepass change; `iface/*` and `f7/flate` pass. Confirm |
| R46 | warm and cold builds of the same source differ | fixed by R50; re-measure with the 8-build determinism check |
| R48 | invalid LLVM IR: a value does not dominate all uses | fixed by R48's `recvEntryName`; B builds the compiler cleanly. Confirm |
| R49, R55 | B emits `ret ptr` where the result is `i1`, so B miscompiles the compiler | B now compiles and runs every fixture. The CAUSE was never root-caused, only stopped reproducing - so this closes as "not reproducible", not as "fixed", and stays on the watch list |
| R52 | `sext void` for a struct-typed binding | fixed by R52's `varInitType`; `f7/*` green. Confirm |

**Acceptance for 2.1**: every row carries either "FIXED (evidence)" or "not
reproducible (measurements)" or a new reproduction. No row stays ambiguous.

**DONE 2026-12-11.** All twelve rows were reconciled with a measurement and the
status column now says what each one is; the evidence is in
[decisions.md](decisions.md). Two of them were not stale in the way the table
expected: R59 and R44 closed as "not reproducible over 18 builds" rather than as
fixed, and R45/R50's fix is recorded under R50. The noise this section existed to
remove is gone: the only OPEN rows left are the ones this plan names.

### 2.2 Genuine defects

All six are closed on 2026-12-11. The measurements are in
[decisions.md](decisions.md); this is what each one turned out to be.

**R59 - an interface chain with too few arms. REPRODUCED, FIXED.** The
reproduction was not the first build after a compiler rebuild: it was the full
feature suite, where `iface/stringer` printed `?` where `(2,3)` belongs on both
compilers, with the same binary hash and `fmt.(*pp).handleMethods` at `0x1039`
against `0x10a0` for the correct build - the 103-byte shortfall the row
described, measured on a bad build for the first time. The mechanism is the build
prepass, which skipped the typecheck of any package with a valid `.mxh`; the arm
scan reads SSA members, so a cached provider contributed no arms and every chain
in that build was short. R50 removed that skip from the dispatch-index prepass
and this second prepass kept it. The fix typechecks unconditionally, and the
suite that reproduced it now passes 85 of 85. The cost is that a warm build
typechecks every package: the run went from 60m41s to 66m21s.

**R44 - the `errors`/`mxutil.strHash` segfault. NOT REPRODUCIBLE** in the same 18
builds, every one of which compiles `errors` and `pkg/mxutil`.

**R22 - `build-runtime`. FIXED.** The bake regenerates:
`mxc-feat-a build-runtime` exits 0 and writes `sysroot/runtime_go.bc` (2400500
bytes), and a build that uses the regenerated bake links and runs. The fix was
R41's emitter-table lifetimes, not a R22 change. The acceptance's second half
cannot be run as written - the bake is not tracked by git, so there is no
checked-in one to compare against - and 41 `BUG: unknown SSAValue type in
safeSSAName` lines remain, with a safe fallback and an unidentified value.

**R33 - zero-tail equality. DECIDED: equality is length-sensitive.** The
alternative rule makes every zero-filled buffer equal to `""`, and the compiler's
own lookups use `== ""` to mean "absent" - it was implemented once and the
compiler could not build itself. [language.md](language.md) §Slice Equality now
states the decision for text as well as slices, and
`tests/features/push/equality` pins it (`"ab" == z[:2]`, `"ab" == z`,
`z[:2] == z` -> `true false false`).

**R35 - the crossing rule. CLOSED: it is opacity, not pointerhood.** A typed `*T`
names what it points at, so the structural codec follows it and relocates the
pointee; only `unsafe.Pointer` cannot cross. The five fixtures that claimed
otherwise are gone, and the three that state the rule as implemented
(`reject_chan_opaque_pointer`, `reject_edge_copy`, `reject_edge_two_spawns`) are
rejected by both compilers with their named texts. [type-rules.md](type-rules.md)
states the distinction.

**R37 - two results do not share their graph. DECIDED: that is the contract.**
Each result is a message; sharing within one result survives because that is what
makes a cycle representable. `tests/features/combo/cyclic` pins both halves
(`head.Next.Next.Next == head`, `index["n0"] == head` false), and
[memory.md](memory.md) §3 states it.

**R34 - a nil receiver traps unnamed. FIXED.** Both compilers emit
`runtime.nilReceiverPanic(recv, msg)` in the callee's prologue, so a direct call,
an interface dispatch and a deferred replay all reach it, and the fault reads
`panic: runtime error at 0x...: nil receiver: main.(*Sq).Area called on nil`.
Two carve-outs are stated in the code: a named slice or map receiver is a header
(nil is legitimate), and a pointer to a zero-size object carries no address
information (`os.unixFilesystem` is the empty handle in this tree). The guard
found a real bug on its first build - `sigMatchesIfaceMethod` called
`Results.Type()` on a nil tuple - fixed upstream by canonicalising in
`types.NewSignature`. Fixture: `tests/features/iface/nil_receiver`.

### 2.3 Verification gaps

**A7 - the cold sweep. DONE 2026-12-11: 85 of 85, 380m08s.** Every tier, every
case, `-a` on every build: zero failures. The worst per-case peak is 473 MB
(`f7/gzip`), the tree peak 1.42 GB at three workers, and 90 of the 96 measured
case directories are under 300 MB. The fixtures for the three rules this session
changed - `iface/nil_receiver` (R34), `iface/stringer` (R59) and `push/equality`
(R33) - all pass cold as well as warm. It was the last measurement this plan
asked for.

**The full pair run.** The 82/0 pair figure describes the compiler of that
moment. The compiler has changed since (R34, and the tuple canonicalisation that
came with it), so the pair is being re-measured; the number to publish is the one
from the current tree.

**Closed since this plan was written (2026-12-10):** the codec's deep copy of
pointer-bearing slices - `[]*T`, `[]struct{*T}`, `struct{[]*T}`, `map[string][]*T`,
`[]map[K]V`, pointer identity within a message, and `[]*T` across a spawn boundary
- was checked and is pinned by `tests/features/combo/slice_of_ptr` (R71).

**Harness hardening - DONE 2026-12-11.** Both traps this plan named are closed:
- `run.sh --case <typo>` names the missing case and exits non-zero (it already
  exited non-zero; the message now says `no such case`, which is what a grep
  pipeline needed).
- `scripts/pair_guard.sh` refuses a pair whose B is older than the newest `.mx`
  under `_mxc_stage4/`, `pkg/` or `src/runtime/`, and says which file is newer.
  It is sourced by both `tests/features/run.sh` and
  `scripts/restrictions_pair.sh`; `--allow-stale` exists for the runs where the
  staleness is the measurement.

## 3. Order

Executed 2026-12-11 in this order, with one deviation: the harness hardening came
first because the measurements needed it.

1. **Reconcile 2.1.** Done; twelve rows, one measurement each.
2. **Harness hardening (2.3).** Done; the pair guard and the case typo.
3. **R59, with R44.** Reproduced by the suite, root-caused to the prepass's
   `.mxh` skip, fixed, and re-verified. R44 stays not reproducible.
4. **R33, R35, R37.** Decided, stated in the spec, and pinned by fixtures.
5. **R34.** Fixed in both compilers, with the fixture and the upstream bug it
   found.
6. **R22.** Fixed by R41's work; the bake regenerates and works.
7. **A7 and the full pair run.** The remaining measurement.

## 4. What is out of scope

- **The `src/` array sweep.** 289 `[N]T` sites remain, all in packages with no
  fixture. It is a language-cleanup goal from `CLAUDE.md`, not a defect in the
  compiler, and converting a site without a fixture is an unverified change.
- **Stdlib coverage for its own sake.** The feature fixtures are the acceptance;
  `f7/*` exists to witness a feature, not to test the standard library.
- **The census.** Closed: 2 rows implemented, 20 are rules stated on purpose, 1
  needed no work. See [type-rules.md](type-rules.md).

## 5. Standing risks

- **An intermittent defect is invisible to a green suite, and a green suite is
  how R59 was caught.** Eighteen builds had been measured correct; the nineteenth
  run, the full suite, printed `?`. The lesson is not that a rate is useless but
  that the suite's own sequence is a condition worth reproducing: the defect
  needed the cache state the suite creates as it goes.
- **B is a snapshot.** Every compiler change makes the pair evidence stale until B
  is rebuilt, and a stale B looks exactly like a fixture regression. The runners
  now refuse to start on a stale B (`scripts/pair_guard.sh`), so the trap is
  loud rather than silent.
- **A rule with no fixture is not a rule.** R33, R35 and R37 were the examples;
  each now has a decision in the spec and a fixture that pins it, and
  `combo/slice_of_ptr` closed the same gap for pointer-bearing slices.
- **A guard that names a fault will find one.** The nil-receiver check found a
  real compiler bug (`Results.Type()` on a nil tuple) on its first build, and it
  found a pre-existing nil-receiver call in the compiler built by A. Expect the
  next fail-loud guard to do the same, and budget for the fix it uncovers.
