# Plan: breaking `_mxc_stage4` into packages

Status: proposal. Derived from the timestamped `-j 1` profile of `mxc-fix1`
(`~/ngwork/tmp/prof.log`, 1482.1s wall, 4723 members). Every number below is
either measured from that log or computed from it by removing edges from the
import graph and recomputing the longest path; the computed ones are labelled.

## 1. The build is chain-bound, not worker-bound

Package work totals 1394s. The dependency chain through those packages is
1247.7s. That is 89% of the work, so the pool is bounded by the chain, not by
the worker count: two workers give 1247.7s against 1394s serial, a 10% gain,
and a third worker gives nothing at all. The chain has to come down before the
pool is worth running.

The chain, from the bottom:

```
runtime 196.5 -> strconv 128.9 -> mxutil 32.8 -> mxregexp 3.4
        -> syscall 12.1 -> time 13.5 -> io/fs 29.3 -> os 94.9
        -> pkg/syntax 138.4 -> pkg/types 61.3 -> main 536.8
```

`main` is 43% of it. The other 57% is the ten packages below it, most of which
are on the chain because of a handful of call sites.

Two of those call sites are dead weight:

- `pkg/syntax/syntax.mx:61` `ParseFile` opens a file with `os.Open`. It has no
  callers anywhere in the tree; the compiler calls `ParseBytesArena` with bytes
  it read itself. That one function drags `os`, `io/fs`, `time` and `syscall`
  (149.7s) into the chain.
- `src/runtime/numfmt.mx:84,88` calls `strconv.FormatFloat` for the builtin
  `float64.String()`. Two calls pull the whole 128.9s `strconv` package in
  front of the runtime.

Cutting both: chain 1247.7 -> 1000.9s (computed, -246.8s).

Splitting `main` into the five packages in section 4: 1000.9 -> 807.7s
(computed, -193.2s).

Both together: 807.7s. At that point the work bound is 1394/2 = 697s, so two
workers and the chain are roughly equal and three workers buy the difference.

## 2. Why `main` is one package

All 26 `.mx` files form a single strongly connected component. There is no
file-level cut. The cycle is held together by ~40 back-edges, almost all of
them small: a single symbol, or a diagnostics helper, or a type declaration in
the wrong file.

The binding constraint is the language, not the file layout: **a method cannot
be declared on a type from another package.** Verified, not assumed - a probe
declared `func (t *zzmt_a.Thing) Bump()` in a second package; the second package
compiled cleanly and the method never attached (`Bump undefined (type
...Thing has no field or method Bump)`).

Consequence: `irEmitter` is declared in `ir_emit.mx` and carries 259 methods
across 15 files (116.0s). Those 15 files cannot be split across packages while
`irEmitter` is one type. Splitting the type itself is a rewrite of ~12k lines
for at most 90s of chain; it is not in this plan.

`main`'s 532.3s splits by declaring file as:

| area | files | member time |
| --- | --- | --- |
| driver | `main.mx` 104.1, `compile_exports.mx` 2.8, `cstate.mx` 0.1 | 107.0 |
| pass (type resolution + SSA build) | `ir_typecheck.mx` 67.1, `ssa_builder.mx` 72.3, `ir_scope.mx` 19.6, `ir_rewrite.mx` 13.5 | 172.5 |
| emit | `ir_emit.mx` 45.5, `ir_call.mx` 27.1, `ir_binop.mx` 17.8, `ir_deepcopy.mx` 15.9, `ir_descriptors.mx` 15.0, `ir_iface.mx` 8.8, `ir_chan.mx` 8.5, `ir_defer.mx` 3.4, `ir_types.mx` 3.1, `ir_map.mx` 2.1, `ir_wasmspawn.mx` 2.0, `ir_iter.mx` 1.3, `ir_closure.mx` 0.4, `ir_alloc.mx` 0.1 | 151.0 |
| core | `type_db.mx` 38.8, `ssa_types.mx` 18.3, `ir_util.mx` 3.2, `edgeaffine.mx` 3.2, `ssa_tab.mx` 0.6 | 64.1 |

The remaining ~38s is spread over small members the log's names did not resolve
to a file (`stripDuplicatePackageClauses2`, `typeFromTailInner`, and similar).

## 3. Part A: cut the chain first (4 changes, ~60 lines)

These come first because they are cheap and larger than the split. Each is a
full `-a` build and fixpoint gate.

**A1. Delete `ParseFile` from `pkg/syntax`.** -149.7s (computed). Twelve lines
at `syntax.mx:60-72`, and `os.Open` at line 61 is the only `os` use in the
package. `ParseFile` has no callers: the compiler, `cmd/mxcgen` and the tests
all call `ParseBytesArena*`. Deleting it removes `os`, `io/fs`, `time` and
`syscall` from `syntax`'s closure. `Parse` (the `io.Reader` entry point) is
then also unreachable but costs nothing on the chain, so removing the reader
path - `Source`, `Scanner.Init`, `Parser.init` - is left to the pending
field-held builder work, where it belongs.

**A2. Remove `strconv` from `src/runtime`.** -97.1s alone, -246.8s combined
with A1 (computed). `numfmt.mx` is the only user, for `FormatFloat` in the
builtin `float64.String()`/`float32.String()`. Options, in order of preference:
implement shortest-round-trip float formatting in `runtime` (Ryu, ~500 lines,
no dependency); or drop the float stringers and require `strconv` at the call
site (a language change, needs the owner's decision). Do not move `numfmt` to a
higher package: the builtin stringer is reachable from anywhere, so the runtime
is where it has to live.

**A3. Check `strconv -> mxutil`.** `src/strconv/decimal.mx` uses
`mxutil.CopyAt` for four slice copies. Once A2 lands, `strconv` is off the
chain, so this is no longer urgent; do it when `strconv` is next touched.
Replace with a local copy loop; there is no reason for stdlib to import the
module's util package.

**A4. Re-measure.** The chain after A1+A2 is 1000.9s (computed). Confirm
against a timestamped run before starting Part B, because Part B's value
depends on the chain having moved.

## 4. Part B: split `main` into five packages

Target, with the edges that must not exist:

```
mxhost        diagnostics, env, fnv, cover hooks            (leaf, small)
ircore        ssa_types, ir_types, ssa_tab, ir_util,
              type_db, edgeaffine, shared type helpers      64.1s
iremit        ir_emit + the 14 construct files              151.0s
irpass        ir_typecheck, ir_scope, ssa_builder, ir_rewrite 172.5s
main          main.mx, compile_exports.mx, cstate.mx        107.0s
```

`iremit` and `irpass` are siblings: both depend on `ircore`, neither on the
other. That sibling relation is the entire 193.2s saving, and it exists only if
the back-edges in section 5 are cut. Without them the five packages are a
serial chain and the split buys nothing.

### 4.1 Cut the cycles in place, then move files

Do every cut inside the existing single package first, one commit each, each
with a full build. Then the package split is a mechanical file move with a
package clause, an import block and a qualifier per reference - nothing else.
Moxie does not enforce case-based export: `mxutil.itoa32` is lowercase and
crosses a package boundary today, so no renaming is needed.

### 4.2 The cut list

Ordered by how many edges each removes. Symbol counts are references in the
stripped sources; the file in brackets is where the symbol lives now.

**Cut 1 - diagnostics and process glue to `mxhost`.**
`memLine`, `nl`, `rssKB`, `rssPeak`, `getenv`, `hex`, `fnvState` (+ methods),
`fnvBegin`, `interruptNow`, `concatLineToFile`, `emitLogAlloc`, `regTrace`,
`regRestoreLive`, `srcSpan`, `cacheWrite`, `buildTagTrue`, `rootCopyString`,
and the cover hooks (`coverPkg`, `coverModPrefix`, `coverReportFile`,
`addCoverSite`, `writeCoverSites`, `resetCover`, `addCover`) [main.mx].
Removes the upward edges `ir_emit -> main` (25), `ir_typecheck -> main` (48),
`ir_iface -> main` (8), `ssa_builder -> main` (11), `cstate -> main` (2).

**Cut 2 - compile errors and the generated registry to `mxhost`.**
`reportCompileError` [ir_typecheck], `addCompileError` [ssa_builder],
`recordGen` and `compileErrorCount` [ir_typecheck]. Removes
`ir_scope -> ssa_builder` (8), `ir_call -> ir_typecheck` (9), and the
`ssa_builder <-> ir_typecheck` half of (39/12).

**Cut 3 - the type-resolution helpers the builder calls.**
`tcEvalConstExpr`, `typeExprName`, `tcResolveFuncInline`, `tcResolveNameInline`,
`reportUndefinedSignatureTypes` [ir_typecheck] are used by `ssa_builder` (39
refs). They are type resolution, not the pass: move them into `ircore` and
leave `ir_typecheck` as the pass that drives them. This is the only cut with a
design decision in it, and it is what makes `irpass` one package instead of
two. If the helpers cannot be separated from the pass state, the fallback is to
keep `ir_typecheck` and `ssa_builder` together (already the plan) and accept
that `irpass` stays 172.5s.

**Cut 4 - SSA instantiation out of `ssa_types`.**
`ssa_types -> ssa_builder` (19) via `instantiatedUnder`, `durableBegin`,
`durableEnd`, `ssaPkgBuilder`, `buildBody` [ssa_builder]. Move the
generic-instantiation registry and the durable-marker state into `ircore`; the
type layer must not know the builder exists.

**Cut 5 - the builder's emit calls.**
`ssa_builder -> ir_emit` (4) and `ssa_builder -> ir_call` (3) via `emitUnOp`,
`emitSpawnWrappers`, `emitCall`, `isSpawnTargetSig`, `isOwnershipType`,
`emitIR`. The builder currently calls the emitter mid-build. Record the request
on the SSA node and let the emit pass act on it. This is the edge that decides
whether `iremit` and `irpass` are siblings, so it is the load-bearing cut.

**Cut 6 - shared types down to `ircore`.**
`wasmSpawnTarget`, `linkDataInfo`, `embedInfo` [ir_typecheck];
`ssaGlobalRoot`, `isInitFuncName`, `restrictPath`, `isUserPackagePath`,
`ssaIsSovereignNamedType`, `recvWritesReceiver` [ir_scope];
`strPair` [ir_rewrite]; `recvWalkItem` [ir_deepcopy]; `substTypeIn`,
`ssaExtractConst` [ssa_builder]; `typeDeclName` [ssa_builder];
`normalizePkgPath` [ir_iface]. Removes `ir_emit -> ir_typecheck` (2),
`ir_emit -> ir_scope` (4), `ir_deepcopy -> ir_scope` (5),
`ir_rewrite -> ir_typecheck` (4), `ir_types -> ssa_builder` (2),
`ir_iface -> ssa_builder` (1), `ir_descriptors -> ir_iface` (2).

**Cut 7 - the mxh line parser into `type_db`.**
`mxhNextWord`, `mxhHasPrefix`, `mxhNextLine` [main.mx] are used by `type_db`
(16). They parse the `.mxh` format, so they belong with the type database, not
the driver.

**Cut 8 - the leftovers.** `factHash` [type_db] is used by `ir_util` (11):
either move it down or move the caller. `has` and `bytesBuf` [ir_util] are used
by `ssa_types` (2). One-symbol edges, each a rename or a move.

### 4.3 Then move the files

One commit per package, in dependency order: `mxhost`, `ircore`, `iremit`,
`irpass`, `main`. Each commit is a package clause, an import block, and a
qualifier on every cross-package reference. Build after each.

## 5. Sequencing and gates

0. Prove the package count is safe. A previous attempt crashed the compiler
   (SIGSEGV at member 3 of `errors`) when the discovery set grew from 39 to 42
   packages. This plan adds five. Add one trivial package to the closure and
   start a build: if it crashes at member 3 it is cheap to see (seconds), and
   the defect has to be found before anything else here is worth doing. Kill
   the build once it is past the first package.
1. A1, A2, A4. Gate: fixpoint (`s2 == s3`).
2. Cuts 1-8 in place, one commit each. Gate: fixpoint after each.
3. File moves, one package per commit. Gate: fixpoint after each.
4. Measure: timestamped `-j 1` run, then `-j 2` and `-j 3`, compare the chain
   against the 807.7s projection.

No legacy mirror is required for any of this. The wood-law scope is emitted
code and runtime ABI; package layout inside stage4 changes neither. A1 does
change `pkg/syntax`'s public surface, and `pkg/syntax` is shared with
`cmd/mxcgen` and the tests, so it needs its callers updated and a fixpoint.

## 6. What this does not fix

- The emitter's 259 methods stay in one package. Splitting `irEmitter` into a
  core plus per-construct types would take `iremit` from 151.0s to ~73s
  (computed) at the cost of rewriting every `e.field` in 12k lines. Not now.
- `pkg/types` (61.3s) and `pkg/syntax` (138.4s) remain on the chain between
  `runtime` and `main`. Neither can move below `runtime`, and neither can be
  split usefully because a chain does not shorten when its links are cut in
  half. The only lever there is making those packages compile faster, which is
  a different problem (member cost, not package layout).
- The member loop is 1349.9s over 4723 members with a median of 0.02s and no
  member above 1.4% of the build. Package splitting cannot touch it; only
  member-level parallelism can, and that is a separate mechanism (each member
  emitted into its own module fragment and linked). That is the next lever
  after this plan, not part of it. It is mapped in
  [plan-member-parallel.md](plan-member-parallel.md).
