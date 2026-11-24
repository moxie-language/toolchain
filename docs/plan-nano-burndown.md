# nano-moxie burndown: the current plan

Revision 3, 2026-11-23. Replaces the position in `globals-push.md` rev 1; that
file is kept as the change-set detail and archived. This file is the state.

> **Resume here.** HEAD is the commit after `a8813ee7`/`89f385de` (the plan
> cannot name its own hash; read `git log -1`). Tree dirty in ONE file: the uncommitted
> universe-arena stopgap in `pkg/types/tc_universe.mx` (illegal manual mode; do
> not commit). The docs are committed.
>
> M7 IS FIXED, in two commits. The dispatch-fingerprint phase of a hello build
> was 169 s of a 200 s build because `newIREmitter` returned a pointer-bearing
> emitter and one field (`compileArena *runtime.Arena`) made the return protocol
> walk the live-arena linked list on every construction; the emitter is now
> filled at its destination (`89f385de`) and that phase is under a second, the
> whole build 30 s. `a8813ee7` taught the binding inference two more shapes
> (`^uintptr(0)`, `unsafe.Sizeof`) that the compiler's own syscall and os
> packages needed.
>
> **THE FIXPOINT IS REACHED, THE SELF-BUILD IS CLEAN, AND THE TREE COMPILES
> FROM SOURCE (re-measured 2026-11-24, round 18: cold 159 s, s2 == s3, 6.4 MB).** `legacy/moxie` ->
> s1 -> s2 in **132 s**, s2 -> s3 in **123 s**, and `cmp s2 s3` is **identical**
> (6,406,608 bytes each) - the M0 gate, measured on the current working tree
> (`3d72d82f`). The last defect was the sovereign batch: a VALUE return from a
> mutating method restored the arena and the stable register but never called
> `codecSovereignEndCall`, so the group stayed marked borrowed for the life of
> the process - un-compactable, and every drain marked every record the call
> ever made. Measured: 103 enter sites against 67 end-call sites in the
> compiler binary, 50 of 88 borrowing functions in one build with no end call at
> all; one hello build spent 41.5 s in drains under that binary against <1 ms
> under the legacy-built one, holding 14x the live sovereign records. Legacy
> already emitted it (`legacy/compiler/compiler.go:4778`); stage4 now does too.
>
> The three quadratic emission sites found before it are also closed:
> `inferAllocTypeFrom*` rescanning the member per call (`f8555896`) and
> `findIfaceImpls` per invoke at 6.3 s each (`ea50cb62`), plus the leftover
> diagnostics (`63f3ce14`, `e06818f6`). Together they took the self-build from
> "killed at 600 s" to 123-132 s per generation.
>
> **What still stands between this and a committed clean-tree gate:** the tree's
> only uncommitted file is the `ManualArenaEnter` stopgap in
> `pkg/types/tc_universe.mx`, and manual arenas are illegal (§1). The fixpoint
> above was measured WITH it in place.
>
> It is still REQUIRED - tested, not assumed. With the stopgap reverted (plain
> `SovereignSetArena(RootArena())` around `buildUniverse`), the compiler builds,
> but the FIRST self-build dies compiling `runtime`:
>
>     ; undefined: n
>     ; line:549 in (*uintptr).String: not enough arguments in call (want 1, have 0)
>
> That is the universe lifetime defect the stopgap's comment describes, not a
> consequence of the sovereign batch bug: the batch fix (`3d72d82f`) did not
> remove the need for it. So the cheap path is closed and §3.2 is what remains:
> either thread the arena through the ~280 constructor sites in 11 files, or
> find a legal way to make one call tree allocate into the root arena. The
> stopgap stays uncommitted until one of those lands.
The arena threading (§3.2) is still required in parallel because the fixpoint
> script refuses a dirty tree and the stopgap is still the dirty file. §3.1 is DONE and measured. The bisect answered itself: the tree
> was the problem, and it was worse than "10x" - the stage4 compiler could not
> compile ANY package, because the declaration-form migration left every
> package-scope binding with no type. That is `8bf0fdb5`, and with it the tree
> builds and runs a hello-world. `f6f45e5b` closed the constant-'+' hole in
> both compilers and repaired the four tree files the migration missed;
> `4013bdf5` added the four should-fail fixtures.
>
> Next is §3.2, and it is the whole gate: the stopgap must be replaced by
> explicit arena threading before the fixpoint can run (it refuses a dirty
> tree). The estimate is now measured, not guessed: `NewTypeName` (43),
> `NewTCFunc` (44), `NewTCVar` (67), `NewTuple` (41), `NewSignature` (22),
> `NewNamed` (15), `NewTCConst` (10), `NewScope` (10), `NewTCInterface` (20),
> `NewTypeParam` (8) call sites in 11 files under `pkg/types/` and
> `_mxc_stage4/`. Do the threading legacy-first, then stage4, one constructor
> per commit, and rebuild after each: a wrong arena shows up as a crash in
> `measureDispFingerprints`, not at the call site.
>
> Two facts for the next session. Stage4 is slow but not pathological: a
> fixture build with `-a` (the full runtime closure) is ~90-100 s, and a
> single package spent ~90 s in `dispindex` at 85 MB. And the compiler's
> error path is not settled: across the tree revisions of this session the
> same fixture segfaulted in the SSA build once, died in clang on a NUL byte
> in a type-descriptor name twice, and then ran clean three times in a row
> after the tree repairs (see §2.2 item 4). Same binary within each of those
> groups, so the variable is the tree, and the mechanism is the universe
> lifetime rather than the parse rules. Until §3.2 lands, a single green run
> is not a verdict. Update this block whenever work stops.

## 0. How this file is used

- `[ ]` not started, `[~]` in progress, `[x]` done, `[-]` blocked with a reason.
- `[x]` requires a measurement: sha, timing, count or exit code. Code that
  exists ungated is `[~]`.
- A session is bound to the revision it started with. Decisions accumulate into
  the next revision; they do not take effect mid-session.
- The log (§8) is append-only, one line per stop.

## 1. Invariants (the core; do not restate, do not infer)

- text is one mutable type, `string` and `[]byte` are the same; the subslice
  operator copies; safe code cannot alias.
- package scope: one declaration form, no keyword. `Name Type` (init may
  assign), `Name = Expr`, `Name Type = Expr`. `var` and `const` at package
  scope are errors.
- `enum ( ... )` is positional constants only; it must contain `iota`; text
  inside is an error. `enum` and `iota` are reserved.
- `+` on text is a type error everywhere. `|` concatenates. No module, vendor
  or toolchain exemption.
- nano: no generics, interfaces, maps, fixed arrays, `push`. Full moxie keeps
  them. `resize` and `pop` are in both.
- parameters are read; returns and receivers are written. `copy` is the one
  builtin with a declared output, from index zero.
- manual arenas are illegal. `ManualArenaEnter` / `ManualArenaExit` and the
  rest of the manual mode are being deleted; the 47 remaining uses in the
  compiler are the burndown inventory, not a precedent. The replacement is
  explicit arena threading: the constructor takes the destination `*Arena` and
  allocates through `runtime.ArenaAlloc` (`plan-manual-arena-recursion.md` §1).
- one build at a time; the build is the witness; no narrative without a diff.

## 2. State

| item | value |
| --- | --- |
| HEAD | docs commit after `884f5d12`; code: `8bf0fdb5` binding types, `f6f45e5b` '+', `4013bdf5` fixtures, `884f5d12` builtin/iota |
| change set | `80967429`, 800 files, +11568/-12833, ungated |
| form support in legacy | `2202df4e` |
| `const` / `var` at column 0 | 0 / 0 |
| `enum (` blocks | 137 |
| `push` in `_mxc_stage4` / `pkg/` | 580 / 117 |
| pointer channel elements | 6 |
| untracked | `tests/restrictions/reject_chan_pointer*.mx`, `reject_spawn_pointer_param.mx`, `scripts/snapshot.sh`, `tests/generics/`, `tests/phase9_generics.sh`, `release-publish.sh` |
| uncommitted | `pkg/types/tc_universe.mx` only (the stopgap). Untracked, pre-existing: `release-publish.sh`, `scripts/snapshot.sh`, `tests/generics/`, `tests/phase9_generics.sh`, three `reject_chan_/spawn_pointer` fixtures |
| uncommitted, code | `pkg/types/tc_universe.mx`: a stopgap that builds the universe under `ManualArenaEnter(RootArena())`. The lifetime bug is real (`addStringMethod`'s `stringFn` died with its frame while `rune.Methods` kept the pointer; `measureDispFingerprints` segfaulted in `retPointeeDies`), but manual arenas are illegal (§1). Do not commit this. |

### 2.1 The bisect (answered by §3.1's first build)

The bisect ran itself before the command below was needed: the tree could not
be compiled by the compiler the tree builds. Keep the command for the record -
it is still the way to time the new tree with a pre-change compiler, and the
1G numbers it produces are the M7 measurement - but it is no longer the way to
decide whether the tree is the cause. It was.

The pre-change binary must be the one built at `2202df4e` (it reads `enum` and
bare bindings; its own source is pre-migration). Then time the new tree with it:

```
REPO=/home/mleku/moxie/git.smesh.lol/moxie
git -C $REPO worktree add /tmp/wt-pre 2202df4e

# a pre-change stage4, built from the worktree's own source
cd /tmp/wt-pre && export MOXIEROOT=$(pwd)
scripts/moxbox.sh bash -c 'cd legacy && ./build.sh'
scripts/moxbox.sh bash -c "MOXIEROOT=$PWD $PWD/legacy/moxie build -a -no-main-arena -o /tmp/mxc-pre ./_mxc_stage4"

# the new tree, timed with that binary
cd $REPO && export MOXIEROOT=$(pwd)
time scripts/moxbox.sh /tmp/mxc-pre build -a -no-main-arena -o /tmp/s-new ./_mxc_stage4
```

If that is near 188 s, the tree is not the problem and the new compiler binary
is. If it is 30+ minutes, the new tree's shape is.

### 2.2 Defects found while executing this revision

Recorded here so a later pass can close them; none is a §3.1 item.

1. **stage4 could not compile any package** (fixed, `8bf0fdb5`). Package
   bindings were registered with a nil type unless the initializer happened to
   match `tcInferTypeFromExpr`. A hello-world build failed in `runtime` with
   `cannot resolve the type of maxCap in arenaOpenSegment`; with two of the
   three arms fixed the compiler produced binaries that died at start-up
   ("mmap 1048576 bytes failed, live 0") because the mmap flags are
   binding-to-binding (`flag_MAP_ANONYMOUS = linux_MAP_ANONYMOUS`).
2. **legacy had lost the `+` rule entirely** (fixed, `f6f45e5b`). The
   migration deleted `plusIsBanned`, `CheckPlusOnText` and the SSA ADD check
   instead of ungating them, so legacy compiled a concatenation for a program
   stage4 refuses. Both layers are back, neither gated by module.
3. **Four toolchain files kept `+` on text** (fixed, `f6f45e5b`):
   `src/os/tempfile.mx` (3), `src/net/url/url.mx:872`,
   `src/vendor/.../dnsmessage/message.mx` (5 `+=`). Found by compiling all 287
   `src/` directories with the restored legacy rule, not by grep.
4. **The compiler is unstable, and the split is now sharp** (open; §3.2). One
   fixture build in three segfaulted in the SSA build; two reached clang and
   died on `NUL character is not allowed in names` in a
   `reflect/types.type:struct:{...}` descriptor whose field names were NUL
   bytes. In the round that fixed M7, a hello build with `-a` succeeded and the
   SAME build without `-a` segfaulted in `M3 globals` - so the cold path is
   sound and the incremental path is not. This is the universe-lifetime bug the
   stopgap papers over, and it is why no gate verdict is trustworthy until §3.2
   lands.
5. **`reject_generic_assign_mismatch` is red** (open). stage4 identifies an
   instantiated generic by its origin only, so `Box[int32]` assigns to
   `Box[uint32]`; legacy (go/types) rejects it. A type-identity defect, after
   the gate.
6. **`moxie: sov orphan group: ...`** is printed on every failed compile
   (open, non-fatal). The compiler's own sovereign bookkeeping reports an
   orphan group at the end of a package that recorded an error.
7. **A legal replacement for the stopgap may be one line, not a threading**
   (lead, unverified, reverted). `SetCurrentArena(RootArena())` around
   `buildUniverse()` - letting the return protocol decode the graph into the
   root - is not manual mode: it built (`/tmp/mxc-exp`, 116 s), a hello-world
   built and ran, and a self-build reached `dispindex` on `main` with no
   segfault. It was NOT verified (the self-build never finished, because of
   item 4's slowness) and is not in the tree. If a later session can finish a
   self-build, try it again before committing to ~280 call sites of threading:
   a root-resident universe via the return codec would make the threading
   unnecessary for this graph.

## 3. Work, in order

### 3.1 Close the gaps in what landed

- [x] decided: `+` on constants FIRES. Narrowing R3 would have required
  rewriting the invariant, and a rule that excludes the spelling which differs
  only by where it sits is not the rule. `pkg/types.EvalBinaryLocal` no longer
  folds `Add` over `ConstStr`; the two constant evaluators that could hide the
  operator name it (`ssaFuncBuilder.evalLocalConstExpr`, and `tcEvalConstExpr`
  in the typecheck pass through the arena-free constErr table). Legacy got the
  rule back in two layers, neither gated by module:
  `mxtext.CheckPlusOnTextLiterals` before any rewrite (the rewrites turn a
  legal `\"a\" | \"b\"` into `+` for go/constant, so a post-rewrite check cannot
  tell the keyboard from the rewriter), and `mxtext.CheckPlusOnTextTyped`
  after the first type-check and before the pipe rewrites (which turn a text
  `+` into a `__moxie_concat` call SSA never sees). The tree then produced its
  own audit: `src/os/tempfile.mx` (3), `src/net/url/url.mx:872`, and
  `src/vendor/.../dnsmessage/message.mx` (5 `+=`). After the repair, all 287
  `src/` directories compile with no `+` on text. Gate: `f6f45e5b`.
- [x] `reject_enum_without_iota.mx` - PASS, 0b (re-run 3 times clean after the
  error-path instability in §2.2 was set aside).
- [x] `reject_const_anywhere.mx` - PASS, 0b.
- [x] `reject_enum_text.mx` - PASS, 0b.
- [x] `reject_plus_text_const.mx` - PASS, 0b; it is the fixture the plan asked
  for ("`+` over untyped string literals in a non-enum position, at package and
  function scope"). A local `const` cannot be part of it: R2 refuses the form,
  and its parse error masks the rule (measured on the first draft).
- [x] `iota` / `src/builtin/builtin.mx` contradiction: it is NEITHER a special
  parse nor a live binding - `src/builtin/builtin.mx` is a document that
  neither compiler reads (the universe is built in
  `pkg/types/tc_universe.mx` and in the patched go/types; no file under
  `pkg/`, `_mxc_stage4/` or `legacy/` names it). `iota` is genuinely reserved:
  `token.Iota`, emitted by the scanner and handled by the parser's `operand`.
  The stale `iota = 0` line is gone, the file now opens by saying it is a
  document, and `globals-push.md` 0.1 records the answer.

### 3.2 Bisect and gate

The bisect is answered (§2.1): the tree was the cause, and the specific cause
was the declaration form's type inference, fixed in `8bf0fdb5`. What remains
is the arena threading, then the gate.

- [ ] revert the `ManualArenaEnter` stopgap in `pkg/types/tc_universe.mx`, then
  fix the lifetime by threading `runtime.RootArena()` through `buildUniverse`
  and the constructors it reaches (`NewTCFunc`, `NewNamed`, `NewScope`,
  `NewTypeName`, and the slice and string copies), allocating with
  `runtime.ArenaAlloc(a, size)` as `src/encoding/asn1/typeinfo.mx` does.
  Gate: the compiler builds, and the `measureDispFingerprints` / `rune.Methods`
  segfault no longer reproduces. This is Effect A of
  `plan-manual-arena-recursion.md` §1, not a scope switch, and it comes first
  because the fixpoint refuses a dirty tree. Size measured: ~280 call sites of
  the ten constructors, in 11 files under `pkg/types/` and `_mxc_stage4/`.
  Counted again for the four core constructors alone (round 8):
  `NewTCFunc` 44, `NewTypeName` 43, `NewNamed` 15, `NewScope` 10 = **112 sites**;
  the other ~170 are the slice/string copies and the remaining constructors.
  The destination arena differs by caller - root for `InitUniverse`, the
  package's phase arena for compiler work - so each site passes its own, which
  is why this is threading and not a default argument.
  The runtime's own phase mechanism (`ManualArenaEnter`, used by the typecheck
  and compile phases) is the thing being deleted, so "use it here too" is not
  an option; it is the inventory, not a precedent (§1).
  Where they are (round 8 count, per file):
  `tc_universe.mx` 31 (NewTypeName 22, NewNamed 5, NewTCFunc 3, NewScope 1) -
  the universe build itself and its helpers; `main.mx` 42; `tc_object.mx`,
  `tc_types.mx`, `tc_scope.mx`, `tc_package.mx`, `tc_assign.mx` 6 (the
  constructors' own internal calls); `compile_exports.mx` 6,
  `ssa_builder.mx` 14, `ir_typecheck.mx` 11, `ir_util.mx` 1. Start with
  `tc_universe.mx` + the constructor bodies: that is the subtree whose
  allocations must outlive it, and the gate is the `rune.Methods` path.
  The idiom is `src/encoding/asn1/typeinfo.mx:283`: `p :=
  runtime.ArenaAlloc(a, sz); zeroBytes(p, sz)`, with `arenaBytes`/`arenaInts`
  for the copies.
  Ruled out this round: moving `InitUniverse` into an initialiser to get the
  root frame for free. It is called from `run`/`main` (`_mxc_stage4/main.mx:8075`,
  `:9528`), not from `init()`, so its frame is an ordinary one and the graph
  must be allocated into the root explicitly. There is no shortcut.
  Not started in this session; the stopgap is still the uncommitted change the
  compiler is built with.
- [ ] commit the docs as their own commit.
- [x] bisect per §2.1 - the tree was the cause; `8bf0fdb5` is the finding. The
  declaration-form candidate was the one that mattered; the subslice copy and
  the `+` to `|` migration inside `_mxc_stage4` were not implicated by any
  measurable behaviour.
- [x] 1G fixpoint, `s2 == s3` - REACHED, `3d72d82f`: s1 -> s2 132 s, s2 -> s3
  123 s, `cmp` identical (6,406,608 bytes). Measured with the stopgap in the
  tree; the clean-tree gate waits on §3.2 replacing it.
- [-] clean-tree fixpoint - MEASURED AND REFUSED for now: reverting the stopgap
  builds, but the first self-build dies on `runtime` with `undefined: n` /
  `not enough arguments in call` from a corrupted type graph. The stopgap is
  still required; §3.2 (arena threading or an equivalent) is the entry.
- [-] 15/15 - same block, same reasons.
- [-] census, with any rise explained

If the bisect lands on emitted code, this is the M7 defect and M7 moves ahead of
the fixpoint gate. Do not spend a day on a gate that times out.

### 3.3 Boundary: values, not addresses

Detail: `globals-push.md` part 2.

- [ ] `opaquePointerPath` reports `*types.Pointer`, not only `unsafe.Pointer`
- [ ] message updated, `unsafe.Pointer` removed from it
- [ ] legacy mirror in `legacy/compiler/channel.go`
- [ ] three fixtures committed; `reject_chan_opaque_pointer.mx` header updated
- [ ] six `chan *T` sites migrated
- [ ] gate: build, 15/15, fixpoint, census, no `chan *T`

### 3.4 Subslice hazard audit

Detail: `globals-push.md` part 4.

- [ ] enumerate `f(x[a:b])` where the callee writes its parameter; repair by
  owner, by offset, or by return
- [ ] confirm the 27 pointer-to-array sites index rather than slice, from IR
- [ ] three behaviour tests

### 3.5 `push` out of nano

Detail: `globals-push.md` part 3, with the corrected grow shape.

- [ ] decide `pkg/` in nano; record it
- [ ] `scripts/nano_audit.sh` prints 580
- [ ] convert one file per commit; count falls
- [ ] per-type grow helper: bound path first, else `runtime.alloc` +
  `unsafe.Slice` + `resize`, geometric
- [ ] wire the audit into the build and the fixpoint job
- [ ] gate: count 0, census rise equals the helper count

### 3.6 After this change set

From `plan-nano-moxie.md` and the earlier handoff, in dependency order:

- [ ] `SSAValue` conversion (304 mentions; 108 `valNone`; 141 assertions)
- [ ] the shadow rule (declaration colliding with a named return), both
  compilers, with a should-fail fixture
- [ ] 15/15 on a tree-built compiler
- [ ] `generic_aggregate_subst` SIGSEGV
- [ ] `spawn_closed_crosspkg` no output
- [~] M7: four of its sites are fixed and one remains. FIXED, `89f385de`: the
  fingerprint pass constructed one emitter per package by value, so the return
  protocol walked the live-arena graph through `compileArena *runtime.Arena`
  (~15 s per construction; phase 169 s -> <1 s, hello build 200 s -> 30 s).
  FIXED, `a8813ee7`: `^uintptr(0)` and `unsafe.Sizeof` initializers lost their
  type in a binding, which stopped the self-build at `syscall` and then `os`.
  FIXED, `f8555896`: three `inferAllocTypeFrom*` helpers walked every block
  and instruction of the member per call site (quadratic); they read the
  per-member index instead (devByAddr / retLoadIdx / mulByBase+calls), with
  hello-world's 17 package `.ll` files byte-identical before and after.
  FIXED, `ea50cb62`: `findIfaceImpls` per invoke (6.3 s each, 29 of them in one
  member) is memoised per member; the self-build completes in 133 s.
  REMAINING: the stage4-built s2 compiles the same tree far slower than the
  legacy-built s1, and the owner is measured: the sovereign compaction groom.
  In s2's build, 1088 drains cost 136.7 s (126 ms each); the same build under
  s1 has 6717 drains for 0.92 s (0.14 ms each) - ~900x per drain, same runtime
  code. Cause narrowed to arena routing: s2's SOVDOMAIN `glive=2427200` vs
  s1's `187296/151552`, 13-16x more live sovereign records, and marking is
  superlinear in them. Compare the emitted prologue/epilogue of one
  self-mutating emitter method between the two compilers next.

## 4. Decisions pending

1. ~~`+` on constant text: fire, or narrow R3.~~ RESOLVED 2026-11-24: fire.
   The invariant already says "everywhere, no module, vendor or toolchain
   exemption"; narrowing R3 would have meant rewriting that invariant to leave
   one spelling of the operator legal. Implemented in both compilers
   (`f6f45e5b`), fixture `reject_plus_text_const.mx` (`4013bdf5`).
2. Is `pkg/` nano? 117 `push` sites depend on the answer.
3. Is the 10x the M7 defect? Still open, but the shape changed: the tree's
   compiler could not compile at all until `8bf0fdb5`, and what is left is
   ~90-100 s per `-a` fixture build (full runtime closure) with a single
   package spending ~90 s in `dispindex` at 85 MB. There is no 30-minute
   self-build measurement on the fixed tree yet; the fixpoint in §3.2 is what
   produces one.

## 5. Traps

- `GOROOT=/opt/go1.25.3` for any local `go`; the default has no `src`.
- LLVM glue: `~/.local/share/moxie/llvm-glue/libmoxie-llvm-glue.so` must match
  the repo, or float constants die with a missing symbol.
- legacy runs unboxed; everything it produces runs in `scripts/moxbox.sh`.
- `tests/unitrun.sh` is not executable; run it with `bash`.
- adding a keyword means retuning both perfect-hash tables and the token name
  tables, and adding it to the scanner's nlsemi set if it can end a statement.
- legacy never sees `enum`: `RewriteDeclForms` rewrites it to `const (` and
  inserts `var` for the Go grammar. That pass is where R1-R3 live for the
  bootstrap.

## 6. Recorded numbers

2026-11-24, this session (compiler built by `legacy/moxie` from the tree,
`-a -no-main-arena`, unboxed legacy then boxed stage4):

- legacy -> stage4 `-a -no-main-arena`: rc=0 in 102, 105, 107, 125, 128, 133 s
  across the six builds made while fixing the binding types and the `+` rule
  (the spread is the box's other tenants, not a change in the input).
- before `8bf0fdb5`: stage4 produced no binary for any program. `moxie build`
  of a hello-world died in `runtime` with the three `arenaOpenSegment` errors
  quoted in §2.2.
- after `8bf0fdb5`: hello-world builds and prints; after the third arm
  (binding-to-binding) the same binary runs, which the two-arm build did not.
- phase 0b, six fixtures touching these rules: 6 PASS. One pre-existing red:
  `reject_generic_assign_mismatch` (§2.2 item 5).
- a `-a` fixture build (one package + the full runtime closure) is ~90-100 s;
  the longest single step seen is ~90 s in `dispindex` at 85 MB.
- tree audit for `+` on text: 287 `src/` directories compiled by the restored
  legacy rule, 4 files with sites, 0 after the repair.
- self-build of the committed tree (stopgap in place): `dispindex` on `main`
  for >600 s at 228 MB, killed. Pre-change record for comparison: 117 s and
  188 s per generation. That is M7, and it is the reason the fixpoint has no
  verdict.
- `SetCurrentArena(root)`-around-`buildUniverse` experiment (§2.2 item 7):
  legacy -> stage4 116 s, hello builds and runs, self-build reaches `dispindex`
  without a segfault, then the same M7 stall. Reverted, unverified. NOTE: that
  stall is now fixed, so this experiment can be judged on its own merits in the
  next round - if it holds, §3.2's ~280 call sites may be unnecessary.
- M7, fixed part: fingerprint phase 169 s -> <1 s; hello build at 1G 200 s ->
  30 s; six phase-0b rule fixtures in 86 s (seven took 678 s before).
- M7, remaining: pinned to one member. With the per-function diagnostics
  gated (`e06818f6`): 39 non-main packages in 14 s; `main` emits at ~28 ms per
  member except `(*irEmitter).emitBinOp` (736 blocks), which sat at 8192
  segments with no output for 268 s and had not finished at 400 s in a 1 G box
  at ~950 MB. The 111M allocations in the 16-32 byte bin did not move when the
  two diagnostics before it were removed.
- M7, indexed inference (`f8555896`): self-build advanced from 90k segments
  (killed, stalled in `emitBinOp`) to 139k segments in 451 s (still killed,
  still inside that member); per-kind inside the member, `instrUnOp` fell from
  ~30 ms to ~15 ms each and `instrBinOp` is now the top at ~114 ms each
  (57.7 s for 506 of them). IR equivalence: 17/17 hello-world packages
  byte-identical against the previous compiler.
- M7, invoke memo (`ea50cb62`): `findIfaceImpls` 6.3 s per invoke (29 invokes =
  183 s inside one member) -> memoised per member; legacy -> s1 -> s2 rc=0 in
  **133 s** (first completed self-build). s2 -> s3 exceeds 560 s (pre-change
  record 188 s); not a fixpoint verdict yet.
- M7, s2's slowdown, measured (`MOXIE_BLK_DIAG=1`):
  s2 build: `drains=1088 drainMs=136744` (126 ms/drain, first 18 packages);
  s1 build: `drains=6717 drainMs=916` (0.14 ms/drain). Warm hello builds are
  comparable (s1 25 s, s2 21 s), so this is not general codegen slowness - it
  is the sovereign drain under stage4-emitted code.
- A self-host build WITHOUT `-no-main-arena` timeouts at 400 s (rc=124),
  reconfirming the flag is required.
- M7, sovereign batch close (`3d72d82f`): value returns emitted no
  `codecSovereignEndCall`; a hello build under the resulting binary spent
  41.5 s in 1567 drains (26 ms each) and held 14x the live sovereign records,
  against <1 ms and 1x for the legacy-built binary. After the fix: 1 unclosed
  borrowing function in a hello build (the runtime's own
  `codecSovereignEnter`), and a stage4-built compiler reports drains=1567
  drainMs=0. **s1 -> s2 132 s, s2 -> s3 123 s, s2 == s3.**
- **THE CENSUS IS GREEN AND THE TREE COMPILES COLD (`bd94d137`).** All five
  units that were failing now pass: `arena_deep_nest`, `addr_of_composite_lit`,
  `generic_aggregate_subst`, `abi_arrays_pipe_times`, `jpeg_progressive_cmyk`.
  The last one was `nCodes [maxCodeLength]int32` in `image/jpeg/huffman.mx`: a
  non-constant length lowered the array to the slice header, `nCodes[i] = ...`
  wrote into the header's own fields, the DHT parser read every count as zero,
  and the decoder answered "Huffman table has zero length". With the literal
  length the progressive JPEG decodes to 37x29.
  Bigger than the unit: the .mxh export cache had been hiding these from BOTH
  compilers - legacy reports the same six `unicode` sites ("array length
  MaxLatin1 + 1 (value of type rune) must be constant") and nobody saw it
  because an export file answered for the package. With the array lengths fixed
  and the cache cleared (`./moxie clean`), the whole tree - compiler + stdlib -
  type-checks from source: **cold self-build 159 s, zero diagnostics**.
  **The fixpoint is re-established on this tree** (round 18): s2 -> s3
  rc=0 and `cmp s2 s3` is byte-identical, 6,409,096 bytes each, with the
  stage4-built compiler producing the third generation in under 260 s. The
  `3d72d82f` claim no longer had to be carried forward - it was measured again
  after the five commits of compiler and stdlib change, and it holds.
- **`syscall.Getenv` SEGFAULT, FIXED (`c442d257`).** Root cause: stage4's
  `scanExternGlobals` required `var name` on the declaration line, and the
  declaration form has no `var`, so every `//:extern` binding was missed and
  `environ` was emitted as a zeroed DEFINITION
  (`@runtime.environ = hidden thread_local(initialexec) global ptr
  zeroinitializer`) that shadowed libc's. The scanner accepts both spellings;
  `0a/abi_arrays_pipe_times` now PASSES (four of six), hello builds and runs,
  and the compiler self-builds in 145 s. Below is the original diagnosis,
  kept because the env-table defect it describes was real as well.
- **DEFECT (round 14): `syscall.Getenv` segfaults, and it is why
  0a/abi_arrays_pipe_times dies.** Minimal reproducer (10 lines, crashes
  under every compiler built this session, including the pre-change
  `/tmp/mxc-dc2`):

      import ("os"; "syscall")
      func main() { os.Stdout.WriteString("a\n"); v, _ := syscall.Getenv("X"); _ = v }

  printed "a" and died SIGSEGV. Cause, read from the source: `initCopyenv`
  (`src/syscall/env_unix.mx:35`) is a LAZY initialiser called from `Getenv`,
  and it stores freshly allocated state into package-scope variables from an
  ordinary function frame:

      envsHolder.env = map[string]int32{}     // map buckets in the CALLER'S frame
      envsHolder.envs[i] = ""                 // same for the slice it was built in

  Those allocations die when `initCopyenv` returns, and `Getenv` immediately
  dereferences them - a dangling read, hence the SIGSEGV rather than a wrong
  answer. This is the W10 class ("a callee that stores a pointer to its own
  frame through a parameter hands the caller a dangling pointer"), here through
  a PACKAGE variable.
  It also exposes an enforcement gap: "package-scoped variables are immutable
  outside init()" is a language rule, and this is exactly the write it forbids -
  but the checker did not reject it because the write is to a FIELD of the
  package variable, not to the variable itself.
  REFINED by measurement (`045c08bd`): moving those two allocations into
  methods on the self-mutating `envStore` (so they land in the borrowed
  sovereign arena) did NOT stop the crash. Symbolising the panic addresses with
  `addr2line` puts the fault INSIDE `syscall_runtime_envs`
  (`src/runtime/runtime_unix.mx:282`), which walks libc's `environ` with
  `array.At`/`strlen` and builds `[]string{:0:numEnvs}`. Nothing in the tree
  exercises it because the compiler reads its environment through
  `mxutil.Getenv` (libc), so this path was never run - `syscall.Getenv`,
  `os.Getenv`, `os.CreateTemp` (and therefore the abi census unit) all reach it
  and all segfault. The env-table change is kept as the removal of a second,
  latent W10-class failure on the same path, not as the fix.
  Two fixes, and they are separable: (1) the source - run `initCopyenv` from an
  `init()` so its allocations land in the root, which is what
  "the initialiser ran with the root as its allocation target" is for; (2) the
  rule - reject a store into a package-scope variable (including through a
  field) outside initialiser code. (2) is the one that prevents the next
  instance. Neither is applied yet.
- 15/15 census, `a2107f25`: TWO of the six now pass end to end.
  `0a/arena_deep_nest` (pointer-to-slice GEP, `d5e81696`) and
  `0a/addr_of_composite_lit` (a binding-length array: `&[bucketSize]event{}`).
  The second was not an emitter bug at all - stage4 accepted a non-constant
  array length where legacy refuses it, kept length -1, lowered the array to a
  slice header, and indexing it panicked "index out of range". Stage4 now says
  "array length is not a constant", the same meaning legacy gives; the fixture
  uses the literal. This is the fail-loud version of the guard the -1 fallback
  was, and the tree has no remaining var-length array: the compiler builds
  itself with the diagnostic active in 132 s.
  Still failing at the time of the a2107f25 measurement:
  `0a/jpeg_progressive_cmyk` (runtime "progressive decode error"),
  `0a/abi_arrays_pipe_times` (runtime SIGSEGV - ROOT-CAUSED in round 14:
  `syscall.Getenv`'s lazy init stores frame allocations into package variables;
  see the new defect entry), `0a/generic_aggregate_subst` (compiler SIGSEGV -
  actually a stale fixture calling the deleted `mxutil.Ensure`, fixed in
  `fd7e621a`, and it now PASSES: THREE of six).
- 15/15 census, BUILD side now 1 failure, not 6. All four units that used to
  stop in the compiler now type-check, emit, compile, link and RUN - their
  failures are runtime ones (round 10):
  `0a/jpeg_progressive_cmyk` prints `FAIL: progressive decode error` (the
  decoder's progressive path); `0a/addr_of_composite_lit` panics
  `index out of range`; `0a/abi_arrays_pipe_times` dies `caught signal SIGSEGV`.
  `0a/arena_deep_nest` passes end to end. Only `0a/generic_aggregate_subst`
  still dies inside the compiler (SIGSEGV), so the remaining census work is
  runtime correctness in three programs plus that compiler crash - which is
  where §3.3 (boundary) and §3.4 (subslice) begin to bite.
  One more source defect of the same family, measured and NOT the cause of the
  runtime failures: `UTFMax int32 = 4` is a typed package VARIABLE, so
  `[utf8.UTFMax]byte` has no compile-time length; the length stayed -1 and
  llvmType rendered the array as a slice header. Four sites (asn1, fmt x2,
  bytes) now say `[4]byte` (`e65f0cfd`). The three runtime failures did not
  move, so they are separate miscompiles.
  The general defect behind both source families: under the declaration form a
  literal binding is a VARIABLE, so it cannot be used where a constant is
  required (array length, byte-typed context). `const` gave untyped-constant
  promotion, R2 deleted `const` at package scope ("const is not a declaration
  ... a value is a binding", `legacy/mxtext/rewrite.go:518`), and the only
  constant form left is the positional `enum ( ... )` block, which cannot
  express ONE name with an arbitrary value. So the language currently has no
  way to write a named integer constant at package scope, and the array-length
  class (`[bucketSize]event` in 0a/addr_of_composite_lit, `[utf8.UTFMax]byte`
  in the stdlib) has nothing to resolve against. Both compilers accept such a
  length by falling back to -1 and lowering the array to a slice header; that
  symmetry is why the tree builds at all, and why the miscompile is silent.
  This is a LANGUAGE decision, not a patch, and it is now the census's root
  blocker. Two resolutions, both bilateral:
  (a) constant-valued bindings - record the value on the TCVar object (not the
      name-keyed `constValMap`, which collides across packages) and read it in
      `tcEvalConstExpr`'s Ident case; stage4 is a ~20-line change, legacy must
      mirror it in the go/types path;
  (b) restore `const Name = Value` at package scope - stage4 already implements
      `const` (it fills `constValMap`), legacy's rewrite only needs its R2 error
      removed, and the sources that need a constant say `const`.
  (b) is the smaller bilateral change and the one the evidence favours: the
  `const` machinery exists on both sides and is currently unreachable by
  source. Whichever is chosen belongs in docs/decisions.md first.
  The jpeg build failure was a SOURCE defect, not IR: its marker bindings
  (`rst0Marker = 0xd0`, ...) were inferred int32 variables, so every byte
  context was a type error; they are typed uint8 now (`9e200d37`).
- 15/15 census moved (`d5e81696`): indexing through a pointer to a slice
  (`r.buf[i]` on a struct field, or an array whose LLVM type is the slice
  layout) emitted `getelementptr {ptr,i64,i64}, ptr %fieldaddr, i32 0, i32 %i`,
  which LLVM refuses. Fixed in `emitIndexAddr` by loading the header first.
  `0a/arena_deep_nest` FAIL -> PASS. The other three units that shared the error
  now fail for their own reasons: `0a/jpeg_progressive_cmyk` at a type error
  (`(*decoder).processSOS:360`, `int32 as uint8`),
  `0a/abi_arrays_pipe_times` and `0a/addr_of_composite_lit` get past the IR and
  stop in the objects phase. `0a/generic_aggregate_subst` still SIGSEGVs.
- M7, s2 -> s3, 40-minute attempt (before the batch fix): killed at 2400 s in `main` member 174
  `(*irEmitter).emitBinOp`, 213k segments, 678 MB. The member's drains account
  for ~12 s of it, so s2 has another cost there (measure with `MOXIE_BLK_DIAG`,
  per kind). Same-member wall as the s1 run had before `ea50cb62`, but s1 no
  longer has it - so the memo helped s1 and the s2 binary keeps a different
  cost in the same place.
- M7, s2's drain, refined. Same hello build, both binaries: 1567 drains each;
  s1 `drainMs=0`, s2 `drainMs=41461`. Same package `io`: s1 `glive=45568
  comp=16 pend=1 toplive=2336 skipf=12001`; s2 `glive=654560 comp=0 pend=0
  toplive=237888 skipf=0`. Identical call counts, 14x the live records, 100x
  the top arena, no groups at all - the drain marks state that s1 does not
  have.
- 15/15 gap, measured (not from this round's changes - the same failures occur
  with the previous binary): `0a/abi_arrays_pipe_times`,
  `0a/addr_of_composite_lit`, `0a/arena_deep_nest`, `0a/jpeg_progressive_cmyk`
  fail in `fmt.ll` with `invalid getelementptr indices`;
  `0a/generic_aggregate_subst` SIGSEGVs. `0a/array_elem_addr` passes.

- M0 at 1G, pre-change: `s2 == s3 == 28983aad...`, 117 s and 188 s, 704/615 MB.
- this change set: legacy to stage4 `1m51s`, RSS under 250 MB, exit 0, three
  times.
- this change set: 1G self-build 30+ minutes at ~230 MB, killed in `main`.

## 7. Order

3.1, then the bisect, then the gate; then the boundary; then the subslice
audit; then `push`. Nothing after the gate is worth starting while the base is
unverified.

## 8. Session log

- 2026-11-23, head `73e81141`. Restated the position as revision 2. No build
  run. Open: §3.1, the bisect, everything in §3. Noted while drafting: the
  tree also carries an uncommitted universe-arena fix, ungated.
- 2026-11-23, revision 3. Manual arenas stated as illegal in the invariants;
  the uncommitted `tc_universe.mx` change reclassified as a stopgap that must
  not be committed; its replacement is arena threading (§3.2). No build run.
- 2026-11-24, twenty-third stop (goal round 18), head `bd94d137`. Re-measured
  the fixpoint rather than carrying the old claim: with the stdlib array
  lengths fixed and the cache cold, the installed compiler builds s2 in 159 s,
  s2 builds s3 in under 260 s, and `cmp s2 s3` is byte-identical (6,409,096
  bytes). Installed that binary; hello builds and runs on it. The tree now
  compiles cold, self-hosts, and reaches a fixpoint, with the 0a census green.
- 2026-11-24, twenty-second stop (goal round 17), head `bd94d137`. Closed the
  census: the last unit was the jpeg Huffman `nCodes [maxCodeLength]int32`. Not
  content with one unit, checked whether the tree really compiles from source -
  it did NOT: `./moxie clean` plus a build surfaced the same class in `unicode`
  (six sites) that the .mxh cache had been hiding, and legacy reports the same
  errors. Fixed those, made the diagnostic name its site
  (`genSiteString`), and a cold self-build now succeeds in 159 s with zero
  diagnostics. The fixpoint claim needs re-measuring on the newer tree: the
  second generation was killed at 400 s inside `main`'s emission.
- 2026-11-24, twenty-first stop (goal round 16), head `c442d257`. Fixed the
  Getenv crash. The emitter's IR gave it away in one line: `environ` was a
  zeroed local definition, not an external reference, because
  `scanExternGlobals` matched only `var name` and R2 removed `var` at package
  scope. Accepting the binding form makes `environ` a real extern. Reproducer
  now prints all its checkpoints; `0a/abi_arrays_pipe_times` PASSES (four of
  six census units); hello runs; the compiler self-builds in 145 s. Only
  `0a/jpeg_progressive_cmyk` (progressive decode) remains in the census.
- 2026-11-24, twentieth stop (goal round 15), head `045c08bd`. Tried to fix the
  Getenv crash at the env-table level (allocations moved into methods on the
  self-mutating envStore so they land in the sovereign arena). It did not stop
  the crash: `addr2line` against the test binary's panic addresses resolves the
  fault to `syscall_runtime_envs` in `src/runtime/runtime_unix.mx:282`, the
  libc-`environ` walk. That path is dead code in practice - the compiler reads
  env through `mxutil.Getenv` - which is why it rotted. Recorded; the next move
  is that function, not the table.
- 2026-11-24, nineteenth stop (goal round 14), head `fd7e621a`.
  `0a/generic_aggregate_subst` PASSES after removing the deleted
  `mxutil.Ensure` from the fixture (`fd7e621a`) - three of the six census units
  now pass. Chased the fourth (`abi_arrays_pipe_times`, SIGSEGV) down to a
  ten-line reproducer: `syscall.Getenv("X")` segfaults, and every compiler
  built this session crashes on it, including the pre-change binary. The cause
  is `initCopyenv`'s lazy initialisation writing frame-allocated map/slice
  state into package variables (`src/syscall/env_unix.mx:35`), a W10-class
  dangling write that also shows the package-variable immutability rule is not
  enforced for stores through a field. Both the source fix (run it from
  `init()`) and the enforcement fix are recorded as separate items; neither is
  applied.
- 2026-11-24, eighteenth stop (goal round 13), head `a2107f25`. Resolved the
  round-12 decision by MEASURING it instead of choosing: legacy rejects
  `[nn]byte` ("invalid array length nn") while stage4 accepted it and lowered
  the array to a slice header. So the -1 fallback was a stage4-only silent
  divergence, and restoring parity means failing loud, not adding a constant
  form. Implemented that (one diagnostic), fixed the fixture that relied on the
  invalid source, and `0a/addr_of_composite_lit` now PASSES. The tree has no
  remaining var-length array - the compiler self-builds in 132 s with the
  diagnostic active.
- 2026-11-24, seventeenth stop (goal round 12), head `cd519599`. Followed the
  array-length class to its root: the declaration form has NO named-constant
  spelling (R2 deleted `const`, and `enum` cannot express one arbitrary value),
  so `[bucketSize]event` and `[utf8.UTFMax]byte` have nothing to resolve
  against and both compilers silently lower the array to a slice header. That
  is why the failures are silent and why fixing the four stdlib sites did not
  move the runtime ones. Recorded the two bilateral resolutions and why (b)
  (restore package-scope `const`, already implemented on both sides) is
  smaller than (a) (constant-valued bindings). No code change: this is a
  language decision and belongs in docs/decisions.md before a patch.
- 2026-11-24, sixteenth stop (goal round 11), head `e65f0cfd`. Chased the three
  runtime census failures to their source instead of the emitter: array
  declarations sized by a package VARIABLE (`[utf8.UTFMax]byte`) keep no
  compile-time length, and the -1 fallback renders them as slice headers. Four
  such sites fixed to `[4]byte`; the runtime failures did NOT move (jpeg's
  decode error, abi's SIGSEGV), so they are separate miscompiles. Recorded the
  real underlying defect: a literal binding is a variable under the declaration
  form, so it cannot serve where a constant is required - the fix is a
  constant value on the TCVar object in both compilers.
- 2026-11-24, fifteenth stop (goal round 10), head `9e200d37`. Pushed the
  census on the three units left over from round 9. Two were the compiler's
  pointer-to-slice GEP (fixed in `d5e81696`); the third, jpeg, was source: its
  marker bindings are int32 variables under the declaration form, so every byte
  context is a type error. Typed them uint8. Result: all three now build, link
  and run; their failures are runtime (decode error, index out of range,
  SIGSEGV), so only `0a/generic_aggregate_subst` still fails inside the
  compiler.
- 2026-11-24, fourteenth stop (goal round 9), head `d5e81696`. Took the second
  half of the census instead of starting the threading with 200k tokens left:
  the four 0a failures that shared `fmt.ll: invalid getelementptr indices` were
  one emitter bug (pointer-to-slice indexing), now fixed; `arena_deep_nest`
  passes, and the other three moved to their own defects (a type error and the
  objects phase). hello and a 139 s self-build verify the wider codegen change.
- 2026-11-24, thirteenth stop (goal round 8), head `21329cc0`. Read the §3.2
  entry in full and the precedent it names (`src/encoding/asn1/typeinfo.mx`),
  then counted the threading surface exactly: the four core constructors carry
  112 call sites (`NewTCFunc` 44, `NewTypeName` 43, `NewNamed` 15, `NewScope`
  10); the plan's 280 includes the slice/string copies and the six other
  constructors. Confirmed the runtime's `ManualArenaEnter` is the mechanism the
  burndown is deleting (its own doc names the typecheck/compile phases as its
  users), so the universe build is inventory, not an exemption. No code change:
  the threading is the next round's work and needs the tree clean to start.
- 2026-11-24, twelfth stop (goal round 7), head `c335e71c`. Tested whether the
  sovereign batch fix made the `ManualArenaEnter` stopgap unnecessary: reverted
  it, built (rc=0), ran the first self-build - it dies compiling `runtime` with
  `undefined: n` / `line:549 in (*uintptr).String: not enough arguments in call
  (want 1, have 0)`, which is the universe lifetime corruption. The stopgap is
  still required, so the fixpoint stays a working-tree result until §3.2 lands.
  Stopgap restored; tree back to its single dirty file.
- 2026-11-24, eleventh stop (goal round 6), head `3d72d82f`. Found the last
  defect by counting call sites in the emitted IR rather than by profiling:
  every borrowing function that RETURNS A VALUE lacked
  `codecSovereignEndCall` (legacy has it at compiler.go:4778). One line in
  `emitSovereignEpilogue`, and the drain cost of a stage4-built compiler fell
  from 41.5 s to <1 ms on the same hello build. Then the fixpoint: 132 s and
  123 s generations, byte-identical. The remaining item is the stopgap in
  `pkg/types/tc_universe.mx` (manual arena, illegal) - the fixpoint above was
  measured with it present.
- 2026-11-24, tenth stop (goal round 5, continued), head `c82d4bca`. Gave s2
  compiling s3 a 2400 s budget to settle whether the fixpoint only needed
  patience: killed (rc=124) still in `main`, member 174
  `(*irEmitter).emitBinOp`, 213k segments, 678 MB. Patience is not the answer;
  the drain accounts for ~12 s of that member, so a second s2-only cost lives
  in it. Next: s2's build with MOXIE_BLK_DIAG started early enough to reach
  that member (~35 min), then read the per-kind table.
- 2026-11-24, ninth stop (goal round 5), head `c526a6c4`. Controlled the
  drain comparison: identical drain counts (1567) on the same hello build, s1
  0 ms total against s2 41.5 s, and for the same package (`io`) s2 holds 14x
  the live sovereign records and 100x the top arena with no completed/pending
  groups. Legacy does emit the sovereign trio, so the difference is in what
  the bookkeeping sees, not whether the calls exist. Next: diff the emitted
  prologue/arena slots of one self-mutating emitter method between the two
  compilers.
- 2026-11-24, eighth stop (goal round 4), head `3dcda82a`. Chased the s2
  slowdown. Warm hello builds are equal (25 s vs 21 s), so it is not general
  codegen; the per-member timers then put 136.7 s into 1088 sovereign drains
  in s2's build (126 ms each) against 0.92 s for 6717 drains under s1
  (0.14 ms each) - ~900x per drain on identical runtime source. Also
  reconfirmed that a self-host build without `-no-main-arena` times out at
  400 s. Next: count queued groups and records at the first drain in each
  binary. No code change this round beyond the timers already committed.
- 2026-11-24, seventh stop (goal round 3, continued), head `ea50cb62`.
  Followed the per-kind timers into the invoke path: `instrInvoke` cost 6.3 s
  each (29 = 183 s) because `findIfaceImpls` rescans the package and every
  provider per call. Memoised per member (emission only: the same cache in the
  fingerprint pass segfaulted it, because that pass frees its measurement arena
  per package). Result: the self-build completes, s1 -> s2 in 133 s. Fixpoint
  not reached: s2 -> s3 > 583 s. Next: measure s2's build with the same timers.
- 2026-11-24, sixth stop (goal round 3), head `f8555896`. Timed the emission
  per instruction kind (MOXIE_BLK_DIAG): inside `(*irEmitter).emitBinOp`,
  `instrUnOp` cost ~30 ms and `instrCall` ~20 ms each. Both are served by
  `inferAllocTypeFrom*` helpers that rescanned the whole member per call site
  (three of them, one doing two scans); they now use the per-member index the
  emitter already builds, with two fields added (retLoadIdx, calls). IR for
  hello's 17 packages byte-identical afterwards; the self-build gets past the
  old wall and is now limited by `instrBinOp` (~114 ms each). Also measured the
  15/15 gap: four 0a units fail in `fmt.ll` on invalid GEPs, one SIGSEGVs, all
  pre-existing.
- 2026-11-24, fifth stop (goal round 2), head `e06818f6`. Timestamped a
  self-build through a lean pipe (the earlier timing was distorted by a
  `date`-per-line reader): 39 packages in 14 s, `main` at ~28 ms per member,
  then ONE member - `(*irEmitter).emitBinOp`, 736 blocks - producing no output
  for 268 s after 8192 segments. Added the member name to PH4 and moved the
  per-function EAF block (LiveArenaCap walk, SysMapNet, rssKB, AllocHistogram,
  a huge string per function) behind MOXIE_EMIT_DIAG. Neither fixed the wall,
  but the wall now has a name and a number. Also tried the allocation stack
  probe (MOXIE_ALLOC_STACK): its words are not symbolizable in this PIE build,
  so it did not name the allocator.
- 2026-11-24, fourth stop (goal round 1, continued), head `63f3ce14`. Removed
  the "Diagnostic (remove before merge)" SSAType arm-list print, which fired on
  every binop of the compiler's own SSA code. It removed hundreds of thousands
  of stderr lines and did not change the allocation histogram, so the emitter's
  cost on `main` is per-segment work, not the print: the self-build is killed at
  608 s / ~950 MB / ~90k segments. Next: profile the emitter on `main`;
  hello still builds and runs, and §3.1's six rule fixtures still pass.
- 2026-11-24, third stop (goal round 1), head `89f385de`. M7 profiled by
  instrumenting the compiler rather than guessing: marks around
  `newIREmitter` showed the log's last line before each `main` package for
  seconds, and the mark inside the function body proved the time was in the
  RETURN - the emitter is pointer-bearing and `compileArena` made the codec
  walk the live-arena list. Emitter now filled at its destination; fingerprint
  phase 169 s -> <1 s and a hello build 200 s -> 30 s. Two more binding shapes
  (`^uintptr(0)`, `unsafe.Sizeof`) got types (`a8813ee7`). The self-build now
  reaches emission of `main` and stops at the 1G ceiling (928 MB, 111M
  allocations in the 16-32 byte bin). Also observed: `-a` build succeeds where
  the same build without `-a` segfaults in `M3 globals` (§2.2 item 4).
- 2026-11-24, second stop, head `9c4cb768` (docs; code `8bf0fdb5`,
  `f6f45e5b`, `4013bdf5`, `884f5d12`). Ran the self-build on the committed
  tree and killed it in `dispindex` after >600 s (`main`, 228 MB). Tried
  `SetCurrentArena(root)` around `buildUniverse` as a legal one-line
  replacement for the stopgap: builds, hello runs, self-build reaches
  `dispindex` with no segfault, then stalls the same way. Reverted, unverified,
  recorded as §2.2 item 7. Tree is back to the stopgap as its only dirty file.
- 2026-11-24, head `73e81141` -> `4013bdf5`. Ran §3.1. First build of the tree
  showed the compiler could not compile anything (bindings nil-typed);
  `8bf0fdb5` fixed it (legacy -> stage4 128 s; hello builds and runs). `+` on
  constants: decided FIRE, `pkg/types` fold removed and both constant
  evaluators report it; legacy's deleted rule restored in two AST layers plus
  an SSA backstop; the rule then found four toolchain files the migration had
  missed (`src/os/tempfile.mx`, `src/net/url/url.mx:872`, the vendored
  dnsmessage `+=` chain). `f6f45e5b`. Four fixtures, `4013bdf5`; 6/6 PASS on
  the rules they pin. Found and recorded, not fixed: the error-path
  instability (§2.2 item 4), the generic type-identity defect (item 5), the
  sovereign-orphan diagnostic (item 6). Stopped before §3.2: the arena
  threading is ~280 call sites and is the gate for every remaining number.
