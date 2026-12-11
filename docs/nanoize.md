# Nanoize: the remaining open issues

Revision 1, 2026-12-11. Working plan. The feature work it follows is
[plan-non-nano-features.md](plan-non-nano-features.md), whose acceptance is met:
**82 of 82 feature fixtures pass on the pair** (A built by legacy, B built by A) and
**81 of 81 restriction fixtures pass on the pair**. The defect record is
[decisions.md](decisions.md); the rules are [type-rules.md](type-rules.md).

This plan is what is left: the defects that survive a green suite, the verification
that has only been sampled, and the stale bookkeeping that makes the first two hard
to see.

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

- **Every build and run goes through `scripts/moxbox.sh`.** The 1 GB cap is the
  diagnostic, not a budget; a kill at 1 GB is a finding.
- **One compiler invocation at a time, `-j 1` unless parallelism is the subject.**
  Two builds at once share `mxbuild.scope`, and the second stops the first.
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

### 2.2 Genuine defects

Ordered by blast radius: what a defect corrupts, not how hard it is.

**R59 - an interface chain with too few arms (highest priority).**
`fmt.(*pp).handleMethods` is emitted 103 bytes smaller in one build in eight,
one arm short, and `?` appears where `(2,3)` belongs. Three occurrences, always on
the first build after a compiler rebuild, always gone on a re-run. Four mechanisms
have been refuted. The evidence that remains: the existing binary is deterministic
over 20 runs; eight builds produced seven identical binaries and one different one;
the two differ in exactly one function.
*Next instrument, and it has not been tried*: the arm COUNT was measured once
(`ARMS String 80`) on a good build and never on a bad one, because the failure
could not be provoked on demand. The way to provoke it is to make the build that
matters cold: delete the cache entry for `fmt` only
(`~/.cache/moxie/pkg-<hash>.bc`), rebuild, and compare the arm count and the binary
hash against a warm build. If the cold-for-`fmt` build reproduces, the defect is in
what `fmt`'s own emission depends on; if not, it is in what the LINK depends on.
*Acceptance*: a reproduction on demand, then a rate of zero over 20 cold builds.

**R22 - `moxie build-runtime` segfaults, so the runtime bake cannot be regenerated.**
Every compiler tried dies in the same place. Not touched this session. This blocks
regenerating the sysroot bake, which is a bootstrap dependency rather than a
feature path - which is why it has been survivable and why it must not stay.
*First step*: run it under the box with the exact command in
`docs/building.md` and record where it dies; it is a `BUG: unknown ...` message,
so the failure names its own site.
*Acceptance*: the bake regenerates, and a build using the regenerated bake matches
one using the checked-in bake.

**R44 - the compiler intermittently segfaults compiling `errors`, in
`mxutil.strHash`.**
Seen twice, both on cold builds, not seen since. Same class as R59: intermittent,
cold-only, unreproduced. It shares the instrumentation strategy, so it is scheduled
with R59 rather than separately.
*Acceptance*: a rate over 20 cold builds, and a stack when it fires.

**R33 - the zero-tail rule is specified but not implemented.**
A longer buffer whose whole tail is zero bytes should equal the shorter one, for
slices and for strings, because a zero tail means those bytes were never written.
The rule was implemented and then reverted; the record says "the rule was
implemented in `sliceEqual` and `stringEqual` and the ..." - read the full row for
why it came out.
*First step*: read R33's full text and the revert, then decide: implement, or
change the spec to say equality is length-sensitive. Either answer is acceptable;
leaving the two out of step is not.
*Acceptance*: a fixture that pins whichever answer, and the spec and the code agree.

**R35 - the text-crossing rule is not implemented by either compiler.**
The only crossing rule in the tree is about `unsafe.Pointer`
(`opaquePointerPath`, `legacy/compiler/channel.go:333`), and the fixtures that
claim to test a text rule declare `chan *byte`, which that rule does not match. So
five fixtures pass while testing nothing.
*First step*: decide what the rule IS - the plan's own note says it is "sharper than
it looked" - then either implement it or delete the fixtures that pretend to.
*Acceptance*: no fixture passes for a rule that is not enforced.

**R34 - a method call on a nil receiver dies with SIGTRAP and no message.**
Exit 133 with empty stderr. A named fault is the difference between a language
that fails loudly and one that appears to hang. The comma-ok assertion correctly
yields `(nil, false)`; the next statement traps.
*First step*: find where the trap is emitted and give it a panic message naming the
method and the nil receiver.
*Acceptance*: a fixture asserting the message, in both compilers.

**R37 - two values returned from one function do not share their graph.**
May be a documented property rather than a defect: the caller gets two independent
copies even when the callee had one graph. `combo/cyclic` builds a ring plus a map
to it and returns both.
*First step*: decide whether sharing across the return boundary is required. If it
is not, say so in [memory.md](memory.md) and add a fixture that pins the
independence, so the behaviour is a decision rather than an accident.

### 2.3 Verification gaps

**A7 - the cold sweep.** Nine cases, one per tier, all pass. The full 83 has never
run cold, at about five minutes a case. Schedule it as its own session: `--cold`
over every tier, and record the wall time and the peak RSS per case (the logs
already carry `rss=` samples).

**The full pair run.** The 82/0 pair figure describes the compiler of that moment.
Since then the compiler changed (R68), so the current tree's pair evidence is that
run plus two targeted cases. A fresh full pair run is about three hours at 1.9
minutes a case, and it is the number to publish.

**Closed since this plan was written (2026-12-10):** the codec's deep copy of
pointer-bearing slices - `[]*T`, `[]struct{*T}`, `struct{[]*T}`, `map[string][]*T`,
`[]map[K]V`, pointer identity within a message, and `[]*T` across a spawn boundary -
was checked and is pinned by `tests/features/combo/slice_of_ptr` (R71). It had no
fixture before, which is the same gap class as R33/R35/R37 below.

**Harness hardening, both learned the hard way:**
- `run.sh --case <typo>` prints no PASS/FAIL line at all, which reads as a pass in
  a grep pipeline. It should exit non-zero and say the case does not exist.
- The runner should refuse to run the pair when `mxc-feat-b` is older than the
  newest file under `_mxc_stage4/`, `pkg/` or `src/runtime/`, and say so (R70).

## 3. Order

1. **Reconcile 2.1.** One measurement per row, and it removes the noise that makes
   the rest hard to read. Nothing else starts first.
2. **Harness hardening (2.3).** Two small changes that stop the two traps that cost
   this session the most time: a typo reading as a pass, and a stale B reading as a
   fixture regression.
3. **R59, with R44.** The only defect that produces a wrong binary silently. Cold-for-
   `fmt` is the first experiment.
4. **R33, R35, R37.** Rules with no fixture. Each is a decision first and a fix
   second, and the decision is the valuable part.
5. **R34.** Small, self-contained, and improves every future failure message.
6. **R22.** Bootstrap infrastructure, not a feature path; it goes last because
   nothing in the feature work depends on it, but it must not be forgotten.
7. **A7 and the full pair run.** The measurements that turn the current claims into
   published numbers.

## 4. What is out of scope

- **The `src/` array sweep.** 289 `[N]T` sites remain, all in packages with no
  fixture. It is a language-cleanup goal from `CLAUDE.md`, not a defect in the
  compiler, and converting a site without a fixture is an unverified change.
- **Stdlib coverage for its own sake.** The feature fixtures are the acceptance;
  `f7/*` exists to witness a feature, not to test the standard library.
- **The census.** Closed: 2 rows implemented, 20 are rules stated on purpose, 1
  needed no work. See [type-rules.md](type-rules.md).

## 5. Standing risks

- **An intermittent defect is invisible to a green suite.** R59 has now survived
  four hypotheses and one goal-completion. Any claim that the compiler is correct
  must say what rate it was measured at, or it is a claim about one run.
- **B is a snapshot.** Every compiler change makes the pair evidence stale until B
  is rebuilt, and a stale B looks exactly like a fixture regression.
- **A rule with no fixture is not a rule.** R33, R35 and R37 are the current
  examples; the fix is a decision recorded in the spec plus a fixture that pins it.
