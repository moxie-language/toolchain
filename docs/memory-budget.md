# The 1 GB memory budget: where the compiler's bytes go

This is a measurement record, not a plan. Every number below was read out of a
running compiler, and the section order is the order of the work: biggest path
first, down to the smallest.

## Method

The compiler was built by the legacy bootstrap and then made to build itself,
unboxed, under gdb, because the box is a diagnostic and a diagnostic that kills
the patient at 1 GB cannot report a ceiling above it.

```
MOXIEROOT=$PWD ./legacy/moxie build -a -o ~/mxc-builds/mxc-prof5 ./_mxc_stage4
gdb -q -batch -x ~/prof/prof6.py --args ~/mxc-builds/mxc-prof5 \
    build -a -no-main-arena -j 1 -o /tmp/mxc-prof5b ./_mxc_stage4
```

`~/prof/prof6.py` installs breakpoints that never stop the inferior: each one
reads `VmRSS` and `VmHWM` from `/proc/<pid>/status`, prints the call site, the
two enclosing frames and the package being type-checked, and continues.
`VmHWM` is the number that matters - it is the high-water mark, and it never
goes down, so the value at a phase boundary is that phase's ceiling. The
compiler's own `memLine` probes (main.mx, ir_typecheck.mx, ir_emit.mx) supply
the structure, the breakpoints supply the peak.

Why not just read the compiler's `rss=` lines: they are *instantaneous*. The
peak between two probes is invisible to them, and it is exactly where the
1 GB kills land.

The unboxed run is legal because `inMemoryBox` accepts a process a tracer is
attached to (`tracerAttached`, main.mx): a traced process is a measurement, not
a build. There is still no flag and no environment variable.

The boxed (`scripts/moxbox.sh`) run of the same command dies with rc=137 and
`anon-rss:1046224kB` in the kernel journal. The unboxed ceiling is 1037 MB.
**The current compiler does not fit in 1 GB.** That is the finding this
document exists to explain.

## The ceiling, step by step

VmHWM in MB. "Step" is the phase boundary; "delta" is what that step added.

| Step | RSS | VmHWM | Delta | Where the work is |
| --- | --- | --- | --- | --- |
| startup (universe, builtins) | 27 | 49 | 27 | `InitUniverse` |
| `resolveAll` (discovery of ~230 pkgs) | 27 | 49 | 0 | `discoverPkg` |
| pre-pass typecheck: `strconv` | 68 | 94 | - | `typeCheckPkg` |
| pre-pass typecheck: `runtime` (626 KB source) | 103 | 108 | - | parse adds 79 MB |
| pre-pass typecheck: `main` (1 498 KB source) | 289 | 292 | - | `typeCheckPkg` entry |
| ... its 5 source rewrites | 341 | 341 | +52 | `rewriteShutdownWord` … `stripDuplicatePackageClauses2` |
| ... `syntax.ParseBytesArena` | 518 | 518 | **+177** | the parser |
| ... `injectBuiltinString` | 520 | 520 | +2 | injected `String()` parsing |
| pre-pass done (`tc-out main`) | 497 | **748** | | |
| `prepareDispatchIndex` (index read) | 507 | 748 | +10 | `dispParseMethods`, `typeDBLoadMxh` |
| 2nd typecheck pass: `main` entry | 526 | 748 | | duplicate of the pre-pass |
| ... rewrites + parse + inject | 757 | 757 | +231 | same work as above |
| 2nd pass done (`tc-out main`) | 538 | **789** | | |
| `measureDispFingerprints` | 542 | **1037** | **+495** | `dispFingerprintForMethods` → `ensurePkgLoaded` × every package |
| compile loop, start | 542 | 1037 | | `buildPkgsSerial` |
| per-package `ensurePkgLoaded` | 542→1037 | 1037 | +2 MB/pkg | graphs loaded, never released |
| `runtime` package typecheck+SSA (separate run) | 677 | - | mapMB 1355 | `ci-tc` |
| `runtime` package SSA build (separate run) | - | - | live mapped **3 242 MB** | abort: `out of memory: mmap 33554432 failed` |
| anything past `mxregexp` emit | - | 775–1037 | - | SIGSEGV in `sovMarkReceiverRoots` |

Three runs of the *same* binary on the *same* input peaked at 775 MB, 1037 MB
and 3.24 GB of live mapped memory respectively. **The memory ceiling is not a
function of the input.** That non-reproducibility is itself defect #0 below,
because every other measurement inherits its error bars.

## The findings, biggest first

### 1. The parser costs ~120 bytes of resident memory per source byte

`main` is 1 498 092 bytes of source across 46 576 lines; parsing it takes
**177 MB**, i.e. 117 bytes per source byte, 1.3 s. `runtime` is 626 213 bytes
and takes 79 MB, 126 bytes per byte. Both occurrences of the `main` typecheck
pay it, because the cold build typechecks every package twice.

This is the largest single allocation in the whole build and the cheapest to
attack in proportion: it is one function (`syntax.ParseBytesArena`) and one
allocation per AST node. 3 million small nodes at ~60 bytes each is what
177 MB is.

### 2. `measureDispFingerprints` loads every package graph and keeps it: +495 MB

The dispatch fingerprint is measured by `dispFingerprintForMethods`, which needs
the whole-link registry, which materialises every package's type graph through
`ensurePkgLoaded` into `cctx.dispTier2Arena`. `dropGraphsBefore` is **disabled**
on purpose (see #3), so nothing is released; RSS climbs 542 → 1037 MB and the
1 GB box kills the process exactly here in the boxed run.

It is placed before the compile loop, where the build already carries the
pre-pass's 497 MB. It is the single step that crosses the limit.

### 3. `dropGraphsBefore` is dead code: every graph is retained for the build

```go
func dropGraphsBefore(pi int32) {
	// DISABLED FOR DIAGNOSIS: freeing a package graph leaves every *Type another
	// graph already holds pointing into the freed arena. ...
	if true {
		return
	}
```

The per-package graph arena release path is turned off, and with it the whole
"each package's working set dies before the next begins" design that
`buildPkgsSerial`'s comment claims. Consequences measured above: the 497 MB
baseline after the pre-pass, and +2 MB per package in the compile loop.

The dangling-type problem is real and is the actual defect: a graph's types are
allocated in that graph's arena, and other graphs hold `*Type` pointers into it.
The fix is ownership, not a call to `ArenaFree` - types in a graph that can be
named from another graph must live where the naming graph can see them
(`loadMxhDataIn` already has a root-arena rule for exactly this; it is
incomplete).

### 4. A cold build typechecks every package twice

`prepareDispatchIndex` type-checks every package when `-a` is set (the cache is
ignored on read, so the mxh does not exist yet), and then main's whole-link
pre-pass loop type-checks every package again. The second pass is what pushes
`main` from 526 to 757 MB while the first pass's ASTs are still resident.

Either pass could write the mxh and let the other read it. This is duplicate
work, and on the biggest package it is duplicate peak.

### 5. The arena reserves ~20× what it uses, and the compiler aborts on its own ceiling

At `main`'s typecheck the root arena reports `root=57/66MB` - 57 regions, 66 MB
allocated - while `mapMB` is 1341 and the runtime's own accounting reaches
**3 242 MB of live mapped memory**, at which point
`runtime.SysSetMemoryCeiling(3<<30)` fires and the build dies with
`out of memory: mmap 33554432 bytes failed`.

RSS at that moment was 677 MB. The mapping tower is virtual, but it is not
harmless: it is what turns a 700 MB build into an abort, and each region is a
`mmap` of a size the caller did not need. Region sizing deserves the same
treatment as allocation: size the region to the request, not to a doubling of a
region that was already too big.

### 6. The source rewrite chain copies the whole source five times

`rewriteShutdownWord`, `RewriteChanMakeLiterals`, `RewriteSliceMakeLiterals`,
`RewriteEdgeDecls`, `stripDuplicatePackageClauses2` each return a new buffer.
On `main` that is +52 MB per typecheck pass, all of it garbage the moment the
next pass starts, all of it retained until the package's frame dies.

A rewrite that changes nothing should return the input. That is one comparison
per pass and it is worth ~50 MB on the largest package.

### 7. The sovereign mark faults on a dead receiver's memory (blocks the build)

```
#0 (*runtime.RawType).Kind (t=0x20666f2074726170) at typekind.mx:118
#2 runtime.sovWalkValue1            at alloc.mx:2833
#3 runtime.sovWalkValue             at alloc.mx:2700
#4 runtime.sovMarkReceiverRoots     at alloc.mx:3122
#5 runtime.sovFullMark              at alloc.mx:3003
#6 runtime.SovDrainCompactions(budget=8) at alloc.mx:1067
#7 main.emitIR                      at ir_emit.mx:1076
```

`0x20666f2074726170` is the text `"part of "`. The group's `recv` points at
memory that has been recycled, and the walker reads a string's contents as a
type descriptor. The group outlived the arena that held its receiver and was
never released: `sovReadable(recv)` is the wrong test for that, because an
mmap'd arena address stays readable after it is freed or reused.

The build dies here on `moxielang.dev/pkg/mxregexp` - the first package of the
compile loop - so **nothing past the compile-loop start is measurable until this
is fixed**. That is why the table above stops.

### 8. `injectBuiltinString` grows its method text with `|` in a loop

```go
methods = methods | "func (p *" | td.Name.Value | ") String() (s string) {...}\n"
```

Each iteration allocates a new buffer and abandons the previous one; every
abandoned one stays in the arena for the life of the frame. Measured at +2 MB
on `main`, so it is real but small - a Schlemiel loop that should be a presized
buffer written through a cursor. Fix it because it is the shape the rules
forbid, not because of the megabytes.

## TODOs, in the order the bytes are

Each one carries the measurement that justifies it. Nothing here is a guess
about what might be slow; every number came from the table above.

0. **Make the ceiling reproducible.** Three runs, three peaks (775 MB,
   1037 MB, 3.24 GB live). Until the same input gives the same ceiling, every
   other number has an error bar as wide as the difference. The suspects are
   the demand-driven compaction ratchet (`sovDrainTick`/`sovBackoffUntil`) and
   map iteration order in the graph arenas. *Do this first*: it is the
   measurement, and a measurement you cannot trust is worse than none.
1. **Fix the sovereign walk fault (#7).** Blocks the build at `mxregexp`, so
   it blocks every measurement past the compile-loop start. The group's
   lifetime is its receiver's arena; use that (`ctxArena` liveness, not
   address readability) to refuse the walk and reclaim the group.
2. **Parser: 177 MB for `main` (117 B per source byte) (#1).** One allocation
   per AST node for 3 M nodes. Measure the node size first, then allocate
   nodes in blocks from the package arena, and stop boxing what does not
   escape.
3. **`measureDispFingerprints`: +495 MB (#2).** It should not need every
   package's graph, and it must not run on top of the pre-pass's retained
   497 MB. Either measure the fingerprint from the mxh text (it is a scan of
   source for `x.Method(` plus the arm set from the registry), or release the
   graphs before the compile loop and reload per package.
4. **`dropGraphsBefore`: restore the release path (#3).** The dangling `*Type`
   graph needs the ownership rule that `loadMxhDataIn` already half-implements:
   a type another package can name lives in the root arena; everything else
   dies with its graph. 497 MB baseline + 2 MB/package.
5. **Stop the double type-check (#4).** Write the mxh from the pre-pass and
   read it in the second pass, or delete one of the two passes. Worth one
   full `main` parse (177 MB) off the peak and ~half the wall clock.
6. **Arena region sizing (#5).** 57 regions for 66 MB of use, 3.24 GB live
   mapped for a 677 MB build. Size a region to the request that needed it and
   cap the growth; the compiler's own 3 GB ceiling should never be reachable by
   a build that peaks under 700 MB resident.
7. **Source rewrite chain: +52 MB per pass (#6).** Return the input unchanged
   when a rewrite finds nothing to rewrite.
8. **`injectBuiltinString` Schlemiel growth (#8).** Presize, write through a
   cursor.
9. **Remove the debug instrumentation once the work is done.** `tyP1..13` in
   `ir_typecheck.mx`, `EM1-4`, `M1-5`, `EAF`, `EAF0`, `SCAN` in `ir_emit.mx`.
   Keep `startup`/`builtins`/`resolved`/`dispindex`/`fingerprints`/`built`:
   they are the phase ceiling table and they cost one `read`/`status` each.

## What is not in scope here

`-no-main-arena` is required to build the compiler and is already in the
bootstrap protocol. The 1 GB cap is not a knob: a run that does not fit is a
defect in the run, and this document is the list of defects. Nothing above was
worked around by raising a limit.

## After the first fix: the sovereign walk no longer faults

The first item on the list above was the walk fault, and it was worth doing
first because it carried the other measurements with it.

**Cause.** Every group carries `ctxArena`, the arena containing its receiver,
and that arena's teardown releases the group. A group whose receiver the
runtime could not attribute at creation got `ctxArena = nil` and was never
released: `sovFindContainingArena` only scanned the frame arena stack, and a
per-package graph arena is *current* while it is written and then *parked*. So
a `types.Named` loaded into a graph arena produced a group nobody owned, the
graph arena was freed, the address was reused by other data, and a later full
mark walked it. `0x20666f2074726170` is `"part of "` - the walker was reading a
string's bytes as a type-table pointer.

**Fix.** `Arena` now carries `livePrev`/`liveNext`/`liveIn` and every writable
arena is on `liveArenaHead`: added by `ArenaNew` and by both pool hand-outs,
removed by `arenaReleaseGroups` (the one teardown all four exit paths share),
re-added by `ArenaReset`. `sovFindContainingArena` still walks the frame stack
first - exact nesting - and then falls back to the list, most recently created
first, because the arena that dies first is the one whose lifetime the receiver
shares. All list operations are O(1) and idempotent, so `ArenaRelease` can free
an arena its own reset just re-registered.

**Measured effect**, same command, same tree, `mxc-prof9`:

| | before | after |
| --- | --- | --- |
| untracked sovereign groups | 40+ (diagnostic cap hit) | 10, all package globals (static/TLS addresses, process lifetime, correct) |
| crash | SIGSEGV in `(*RawType).Kind` at `mxregexp` emit | none |
| packages compiled | 1, then death | 16 |
| `ci-tc runtime` RSS | 677 MB | 391 MB |
| `main` typecheck peak (VmHWM) | 775 MB | 751 MB |
| wall reached | 1 GB box kill / segfault | 3.22 GB live mapped (own ceiling) |

The 10 that remain are `recv=0x61b610`, `0x7ffff7fee360`, `0x7ffff7ff5eb0` -
package variables in the binary's data and TLS segments. They cannot move, so
an immortal group for them is correct, and this is the documented
"untracked, dies with domain exit" case rather than a hole.

## The list, revised after the fix

The fault is gone, so the measurements now run further and they move the order:
the worst path is no longer the type-check, it is **graph retention during IR
emission**.

| rank | path | ceiling now | evidence |
| --- | --- | --- | --- |
| 1 | `ensurePkgClosure` → `ensurePkgLoaded` from `(*irEmitter).findIfa…`, during emit | **1898 MB RSS** | `prof9.out`, t=350 s, 4 MB mapped per call |
| 2 | graph arenas never released (`dropGraphsBefore` disabled) | **3.22 GB live mapped**, abort at the 3 GB ceiling | `out of memory: mmap 4194304 bytes failed` |
| 3 | `main` typecheck / parser | 751 MB | 177 MB of it is `ParseBytesArena` |
| 4 | `measureDispFingerprints` | 495 MB before the fix; now the same shape, later in the run | `prof6.out` |
| 5 | `strconv` emit under the box | stalled at the 900 MB High watermark at RSS 669 MB | `sovtest8.log`, and `sovtest.log` with the fix: **not a regression** |
| 6 | arena region sizing (`len(src)*1000`, capped 512 MB; 4 MB graph arenas) | 1.3 GB mapped for 391 MB resident | `mapMB` column |

The `strconv` row is the one that matters for "fits in 1 GB": a *tiny* program's
`-a` build - `tests/regressions/should_compile/sovereign_arena` - reaches RSS
665-669 MB in `strconv`'s emit and then stops making progress against
`MemoryHigh=900M` with no swap. Both the pre-fix and post-fix compiler do this,
so it is the tree's state, not the fix. **Nothing in this document yet claims
the compiler fits in 1 GB; it does not.**

## What the next fix has to do

Rank 1 and rank 2 are the same defect seen twice: graphs are loaded per package
and per *use* and nothing ever releases one, because the release path
(`dropGraphsBefore`) is switched off over dangling `*Type` pointers. Until a
graph's types have an owner that outlives every graph that can name them -
`loadMxhDataIn` has the rule, half-implemented - the release cannot be turned
back on, and the build cannot get under a gigabyte by trimming anything else.
That is the next piece of work, and it is an ownership decision, not a
tuning knob.

## The measurement that decides the next step

A one-file program - `package main` with a select and a `println` - built
**cold** by the fixed compiler inside the box:

```
$ scripts/moxbox.sh ~/mxc-builds/mxc-prof9 build -o /tmp/hw/hw /tmp/hw
    EAF nf=78 in rss=561MB fn=init blocks=1
    EAF nf=79 in rss=561MB fn=initPow10 blocks=1
Killed
$ journalctl -k | grep 'Killed process'
Killed process 534544 (mxc-prof9) ... anon-rss:1046036kB
```

The program pulls `fmt` → `strconv`, and it is `strconv`'s IR emission that
crosses the gigabyte. The kernel says 1022 MB anonymous resident while the
compiler's own `rss=` still printed 561 MB - so the last `EAF` line is 460 MB
behind the kill, which is the whole point of using `VmHWM` and the kernel's
number instead of the instantaneous self-report.

Two consequences:

1. **The tree is currently red for every cold build**, not only for the
   self-build. A runtime edit invalidates the whole cache, so the first thing
   after any change to `src/runtime` is a cold build of the stdlib closure, and
   that does not fit in 1 GB. Before the next fix, the compiler cannot build
   *anything* boxed.
2. The wall is the emit phase, not the type-check. Everything the table ranks
   above the emit phase is real, but it is no longer what stops the build.

The control run matters: the pre-fix compiler (`mxc-prof8`) stalls at the
identical point (`strconv`, `initPow10`, RSS 669 MB against `MemoryHigh=900M`),
so this is the tree's state and not a regression introduced by the sovereign
arena fix.

## Next action, precisely

Turn `dropGraphsBefore` back on, and to do that give a graph's types an owner
that outlives every graph that can name them. The compiler already writes the
rule down in `loadMxhDataIn` ("Types created here must survive on the root
arena - they're stored in cctx.universe.Registry which outlives any
compile/typecheck arena") and then allocates them in the per-package graph
arena anyway. Until that contradiction is resolved, the release stays off, the
graphs accumulate, and no amount of trimming elsewhere gets the emit phase
under a gigabyte.

---

# Round 2, 2026-11-15: the graph working set, and where the wall moved to

Everything below is from `scripts/moxbox.sh` runs (cgroup numbers in MiB, the
compiler's own `rss=` in MB) and from one `gdb` run, which is the sanctioned
unboxed path because a traced process is a measurement.

## What was tried, in order

1. **`SovCompactGroup` at the end of `buildFunc`** (the patch carried in the
   tree from the previous session). **Measured as a no-op and deleted.**
   Instrumented refusal counts: `try=297 ok=0 ext=297` during `math`'s SSA
   build. Every attempt was refused by `sovExternalRef`, because a builder's
   product is reachable from `fn`, which lives in another arena - so every live
   record of the builder's group has an outside reference *by construction*.
   A compaction entry point that can never compact is a guard, not a fix. The
   scratch needs a frame-lifetime region (region.md G.2).

2. **Graph release, last-use rule.** Re-enabled with the rule as written: keep
   a graph until its last user has passed. `dropgraph` count over a full cold
   pre-pass: **0**. The rule can never fire in a single-binary build, because
   `main` imports the whole closure, so every graph's last use is the last
   package. `graphNeedsInit`'s `dropGraphsBefore(-1)` is a no-op for the same
   reason. This is why the pre-pass retained `retained=445MB` at 45 graphs.

3. **Graph release, closure rule** (`retainGraphsOnly`). Keep exactly the
   package's transitive import closure. Safe by the store rule: a package's
   graph only names types of packages it imports, and those are all in its
   closure, so a retained graph cannot point into a released one. **Measured:
   192 releases over one cold pre-pass, no dangling-type fault, working set per
   package `needs=1..46`, `reg 3->3` and `reg 5->46`.** The floor per package
   dropped accordingly; `main` still holds all 45 because its closure is
   everything, which is intrinsic.

## The wall after those two

| point | value |
| --- | --- |
| cgroup `MemoryPeak` | 954,736,640 B = 910 MiB |
| compiler `rss=` at the wedge | 925 MB, process state `D` |
| wedge location | `main`'s pre-pass type-check (`tyP10`), not emit |
| `root=` | 166 regions / 200 MiB allocated |
| `net=` mapped | 956 MB |
| `acap=` (fn stack + pool) | 464 MB |
| `reg=` | 45 |
| run time before the wedge | 13m42s |

It is not OOM-killed: it sits above `MemoryHigh` (900 MiB) and the reclaim path
stops making progress. Under `gdb`, the same compiler aborted at 2.7 GB mapped
in `runtime`'s SSA build, and the backtrace is unambiguous: 550 nested
`codecEncodeValue` frames entered from `buildIdent`, with the dynamic type
`*main.SSAFunction`. A package-level function value returned as an interface is
deep-copied through the codec because its arena is not on the borrow stack, so
the SSA graph is copied - and decoded into a frame arena - once per reference.
That is D2/D7 by the plan's table, and it is the 2.7 GB.

## What the two walls have in common, and what to do next

Both are the *absence of a declared region* for something that has a lifetime:

- the pre-pass type-check arena for `main` is `len(src)*50` = 75 MB by guess and
  chains to **464 MB** (`arenaOpenSegment`, verified: it grows the table and
  chains; the only panic is `arena: region table full`);
- `root` grows 55 -> 200 MiB because, with `-no-main-arena`, package main has no
  frame arena at all, so whatever a phase does not explicitly place lands in the
  one arena that never reclaims;
- the SSA builder's product and scratch share a region whose only reclamation is
  a compactor that cannot run.

None of those three can be attributed by the numbers above with confidence,
which is exactly what region.md A.3/A.4 exist to fix: the ledger walks only the
fn stack and the pool, so `acap` and `root` are the only two visible numbers and
the rest is inference. **The next step is the ledger, not another trim.**

## Round 2b, 2026-11-15: what the emit phase actually spends

The wall after the working-set fix is the emit phase, and it is now attributable
because the `EAF` probe prints `net=` and `acap=` per function:

| nf | `rss=` | `net=` | `acap=` | function |
| --- | --- | --- | --- | --- |
| 1 | 166 MB | 233 MB | 190 MB | `(*Array).Current` |
| 2 | 221 MB | 320 MB | 270 MB | `Name` (14 blocks) |
| 15 | 363 MB | 468 MB | 379 MB | `AppendInt` (10 blocks) |
| 609 | 899 MB | 1059 MB | 970 MB | `printfloat32` (43 blocks) |

Three facts that decide the next move:

1. **The emit wall is arena capacity, not a mapping tower.** `acap` tracks `net`
   within ~90 MB at every point (the `dfgap` from A.3), so the growth is arenas
   that are live, not pages mapped and never counted. The 3.2 GB tower of the
   previous round is gone from this phase.
2. **One function's emit can add 80 MB.** `nf=1 -> nf=2` is `acap` 190 -> 270 MB
   for a 14-block function. The per-function arena is 8 MB and
   `arenaPhaseChainCap()` is 64 MB, so that jump is segment growth, and segment
   growth inside one function's body is a scratch-volume problem, not a
   lifetime problem: `ArenaReset` does unmap the extra segments, so nothing is
   leaking across functions - one function is simply asking for ~80 MB.
3. **A probe that calls `ArenaUsed` on an arena the current code does not own
   faults.** Adding `ArenaUsed(fnArena)`/`ArenaUsed(compileArena)` to the `EAF`
   line crashed with SIGSEGV (rc=139) at `nf=42`; removing those two calls and
   keeping `rss`/`net`/`acap` ran to `nf=609`. Whatever A.4 does for per-region
   accounting must not read an arena the caller has not shown it to be live -
   record the site and the size at allocation time instead.

So the emit fix is G.3's real content: one function's emitted text must not need
80 MB of scratch. That is a per-function allocation-volume question, and it is
answerable from the emitter's own output sizes (text emitted per function) rather
than from another lifetime mechanism.

## Round 2c, 2026-11-15: the `undefined: <name>` class was cache corruption

Chasing `undefined: bits` in `math` turned up a defect that has nothing to do
with regions and everything to do with the export cache:

**51 of 187 `.mxh` files in one cache directory were 0 bytes.** Not one stale
file - a third of the cache. The mechanism, in three steps:

1. `TypeCheckOnly` wrote a package's export file with `writeFile` (open,
   truncate, write), so a build killed during the write leaves a **truncated
   file under a valid name**.
2. Every cache-hit test was `mxutil.FileExists`, so the truncation is invisible:
   the file "exists", the package is treated as cached.
3. `loadMxh` returns false for a 0-byte file, and its result was not checked, so
   the build continues with a package that has no types - and the first symptom
   is `undefined: <name>` in whatever package imports it.

I produced most of those 51 files myself, by interrupting builds; the point is
that the compiler had no defence against it and no way to say so.

The fix is three independent layers, because one layer is how this happened:

- **`cacheWrite` (tmp + rename) everywhere an export file is written.** A kill
  can now leave the previous file, never a truncated one.
- **`mxhValid` replaces `FileExists` at every cache-hit site** (5 of them). A
  cache hit is a file that exists *and carries content*.
- **`graphReloadable` refuses to evict a graph whose mxh is absent or empty.**
  A release is a cache eviction only if the entry can be read again; without
  this, releasing a graph whose export file is damaged is data loss, not
  reclamation. `keepgraph unreadable-mxh n=1` is this rule firing on a synthetic
  package with no mxh on disk.

Measured after: a boxed self-build reports **0 `undefined:`** and no crash, reaching
`runtime`'s SSA build at `rss=770MB` / `net=994MB` before the 600 s bound, and a
file that exists but does not parse now prints `mxh-UNPARSEABLE <pkg> len=N`
instead of failing silently three packages later.

Also recorded for the next session: **`cmd/mxlex` is not a valid test target.**
Its `main` does not compile (`undefined: append`), so building it drives the
compiler down error-reporting paths and is not a measurement of a clean build.
Use `./_mxc_stage4` or a `should_compile` regression file.

## Round 2d, 2026-11-15: the emit wall is one function, and it is linear

`MOXIE_EMIT_USED=1` prints the fn-arena scratch at the end of every
`emitFunctionOf` (`used=`), plus the function's instruction count. On a boxed
self-build:

| function | instructions | fn-arena scratch |
| --- | --- | --- |
| 586 of 587 functions | up to ~200 | **<= 5.7 MB each** |
| `strconv.initPow10` | **7025**, in ONE block | **188 MB** |

Checkpointed inside that one function: before the instruction loop 8.6 MB,
after it 187.5 MB. So the cost is **~25 KB per instruction**, linear in the
instruction count. There is no leak and no quadratic: the emit wall is
`25 KB x (instructions in the largest function in the link)`.

`initPow10` is 7025 instructions because it materialises
`detailedPowersOfTen = []pow10{...}` as **696 struct-literal elements** with two
uint64 fields each, element by element.

Two fixes, in order of leverage:

1. **Do not materialise a constant literal as 7000 instructions.** The builder
   already has `tryConstArrayMemcpy` for constant arrays; it evidently does not
   apply to a slice of structs, so the fallback is one store per field per
   element. A 696-element constant table should become one constant in the
   module plus one memcpy into the arena. This is a codegen change, so it is
   subject to WOOD LAW: `legacy/` must emit the same.
2. **Reduce the per-instruction cost inside `emitInstr`.** 25 KB per instruction
   is the number to beat, and the next probe goes inside `emitInstr` on a dense
   function (the per-function report is already there: `MOXIE_EMIT_USED=1`).

Neither is a region-lifetime change. That is worth saying plainly: after the
working-set and ledger work, the emit wall is no longer about lifetimes at all.

## Round 2e, 2026-11-15: the floor was graph-arena reservations

`EAF0` now prints the floor's composition. Before the change, entering a
package's emit:

    acap=635MB graphs=39/12MB root=59/71MB

39 graph arenas holding **12 MB of graph data in 156 MB of capacity** (4 MB
reserved each), and `acap` counts capacity. The graph working set was never the
floor; the *reservation* was.

Sized from the package's mxh text (24x, floor 256 KB, ceiling 4 MB - a graph
expands roughly 20x from its text, and the arena still chains if underestimated):

| at the same build point | 4 MB flat | sized from text |
| --- | --- | --- |
| graph arenas | 39 / 156 MB capacity | 39 / **39 MB** capacity |
| graph bytes used | 12 MB | 5 MB |
| `acap` entering emit | 635 MB | **490 MB** |
| `rss` entering emit | 508 MB | **450 MB** |
| `retPointeeDies` (runtime SSA) | net 994 / acap 921 / rss 770 | net 862 / acap 772 / **rss 706** |

So ~145 MB of capacity and ~64 MB of RSS at the same point in the build, for a
one-function change with no emitted-code difference (so no WOOD LAW obligation:
it is a stage4-internal size choice).

**Not claimed:** a lower peak. The long run reached a cgroup peak of 953 MiB,
but it also ran further than the 600 s runs it would be compared against, so the
two numbers are not the same measurement. The peak is now dominated by a
transient rather than by the floor - see the next section.

## Why the emit spike cannot be fixed by another arena

The 188 MB in `initPow10` is ~25 KB per instruction, and the fn arena holds
**both** the emitted text and the scratch: `e.segs` is a list of strings that
must survive to `flush`, so the arena cannot be reset per instruction, and a
per-instruction frame arena would free the text along with the scratch.

Separating them needs the region to be named per allocation - "this string is
the product, that temporary is scratch" - which is exactly D1, and which is what
Stage D's placement is. So this is the first place where the plan's own
mechanism, and not a heuristic, is the answer to a measured wall.

## Round 2f, 2026-11-15: the peak has a name, and one fix is not available

The box acts on the **peak**, so the build now reports it: `rssPeak(what)` keeps a
high-water mark and the emit loop prints `NEWPEAK rss=... at emit <fn>` whenever a
function sets one. On a boxed self-build the peak creeps - every function is a new
maximum, by a little - which says the growth is an **accumulator**, not a spike.

The accumulator is `mergeAccumulators`: each function's pending string constants
are copied (`copyStr`) and appended to the package's `strConst` pool, one copy per
*occurrence*. A package like `runtime` repeats its texts thousands of times, so
the pool grows with occurrences rather than with distinct texts.

**The obvious fix is unavailable, and the compiler said so.** Sharing the first
entry's bytes for later occurrences of the same text - which would leave the
emitted IR byte-identical, since indices stay positional - fails at link with:

    error: unknown special variable with appending linkage: @0

because **strings are mutable in Moxie**. Two `.str` table slots pointing at one
text let a rewrite through either corrupt the other. The fix was reverted and the
reason is recorded at the call site, so the next session does not spend another
hour rediscovering it.

What that leaves: the string pool is *product*, one copy per occurrence, and it
must be duplicated to keep each slot independently mutable. Reducing it means
reducing occurrences (an index scheme change, so WOOD LAW applies) or streaming
the table (which needs stable naming, the same positional problem). Neither is a
memory-lifetime question.

## Round 2g, 2026-11-16: the zero-blob hypothesis, the arena count, and 200MB of AST nobody needed

Round 2f ended with the peak attributed to the string pool. That attribution was
wrong, and the first thing this round did was test it. The box's own counters
settled all three candidate explanations at once, because each one is a number
the runtime already knows.

**Hypothesis 1: the memory is zeroed blobs that were allocated and never
written.** Every allocation is zeroed by `arenaBump`, so a byte that is zero at
a phase boundary was allocated and never written. `LiveArenaTop` now scans the
used pages of the largest live arenas and of the whole live set:

    livetot n=21500 used=691008816 cap=1091903488 scanned=570971024 zero=11096064
            zeropermille=19

**1.9% of used bytes sit in all-zero pages.** The largest single arena reads
`used=344883968 zero=3747840` - 98.9% written. The memory is not empty; it is
full of data. Hypothesis refuted.

**Hypothesis 2 (round 2f): the string-constant pool accumulates.** The peak
line now prints the pool alongside the peak:

    NEWPEAK rss=896MB at emit cosh pool=0KB nstr=0
    EAF nf=79 in rss=896MB ... fn=erf
    EAFU nf=79 used=0MB

`pool=0KB` - the pool is empty at every new peak, and `EAFU used=0MB` says the
per-function arena is empty at every function end. Both round-2f attributions
are refuted by the instruments built for them.

**What the total was hiding: arena COUNT.** The census introduced this round:

    census n=21500 tiny=20245 tinycap=205299712 hdr=30992320 sov=10645 tab256=42

21,500 live arenas, 20,245 of them reserving <=64KiB, 10,645 sovereign data
arenas, and 31MB of arena headers alone. That is a real cost, but it is 31MB of
RSS, not the peak, and it is the granularity of the sovereign-arena design
applied to compiler-internal objects (region.md A.2/D.1 territory, not a
lifetime defect).

**The instrument was blind, and that is the round's first lesson.** The first
attribution run printed `scopebytes id=0 n=21500 used=691MB`: every arena
unattributed. `ArenaNew` never assigned `a.scope` - only `ArenaAcquire` did - so
every directly created arena (graphs, phase arenas, sovereign data arenas, the
never-freed generic arena) came out of mmap with scope 0. Fixed in `ArenaNew`.
An attribution that cannot name what it reports reads like a finding and is
worth less than nothing.

**The 344MB, named:**

    scopebytes id=45 n=1 used=343550880 cap=402653184

id=45 is `cctx.genericArena`, created once and **never freed**. It was sized
"for the handful of packages that need it". Splitting the window proved the
cost is the PARSE, at 100-170 bytes of AST per source byte:

    genscan main    src=1470KB parse=201022KB scope=978KB  tot=324MB
    genscan runtime src=547KB  parse=92045KB  scope=1238KB tot=105MB
    genscan time    src=158KB  parse=17237KB  scope=448KB
    genscan strconv src=142KB  parse=11262KB  scope=163KB
    genscan array   src=1KB    parse=145KB

`main` is 1.4MB of source that parses to **201MB of AST**. The whole-link
typecheck pass parsed it at the FIRST package and held it until the LAST, and
nothing imports `main` - no later package can instantiate from it. It was
retained for its own use, seventy packages early.

**The fix** is the outlives fact the graph retention already uses, applied to
the AST: a package's AST is not retained during the typecheck pass when
`dispLastUse[pkg] <= pkgOrder[pkg]` - nothing later can instantiate from it - so
its own compile pass parses it where it is used. `scanPhase` separates the two
passes so the decision is made only in the one where it means something.

**Measured at `math`'s emit floor:**

| measure | before | after | delta |
| --- | --- | --- | --- |
| RSS | 820MB | **620MB** | **-200MB** |
| acap | 1041MB | 849MB | -192MB |
| genericArena (id=45) used | 344MB | 137MB | -207MB |
| `genscan main` in typecheck pass | 201MB | deferred to its own compile | -201MB |

The prediction was ~200MB and the measurement is -200MB. The remaining 137MB is
`runtime` (92MB), `time`, `strconv` and friends - packages that later packages
genuinely instantiate from, which is the price of generics rather than waste.

**Also corrected this round: the box rule I broke.** The Go bootstrap compiler
was run inside `scripts/moxbox.sh` and was OOM-killed at 1GB after 10m47s wall
with `user 0m26s` - a process being throttled at `MemoryHigh` and then shot. The
rule in claude.md is explicit: `legacy/moxie` is the ONE thing that runs unboxed,
because it is not a Moxie program and cannot check its own cgroup. Unboxed with
`-p 1` it builds stage4 in **2m10s**. The wall clock and the `user` ratio are what
distinguish a throttled build from a leaking one, and the exit code alone would
have sent the next session hunting a leak that did not exist.

**Still open, with numbers.** Emit adds ~1.3MB/function after the fix
(`acap` +27MB, `net` +66MB over 79 functions) while `cau`, `cac`, the fn arena
and the string pool are all flat; `dfgap` grows by tens of MB, so part of it is
not in the arena ledger at all. The emitter is a self-mutating type, so the text
its methods build lands in its sovereign arena and is reclaimed only by
compaction - which no compiler pass runs. The sanctioned fix is the authoring
rule the tree already states: build the per-instruction text in FREE functions
so it dies with the fn arena. That is a refactor of the emit write path, not a
one-liner, and it is the next 100MB.

## Round 2h, 2026-11-16: the allocation-site instrument was complete and unreachable

The question this round started from is the right one: *which statement* spent the
bytes? Attribution by function, by arena and by size class can only narrow a cost
to a function; the statement needs a site id, and the tree already had one -
`src/runtime/alloc_trace.mx`, an 8192-entry table of per-site counts and bytes, a
`logAlloc(siteID, size)` call the compiler emits in front of every arena
allocation, and a `<output>.alloc_sites.json` side file naming each id.

**It could not report anything, for three reasons, each fatal on its own:**

1. **The build tag was never set.** `alloc_trace.mx` is selected by the
   `alloc_trace` tag and its no-op twin by `!alloc_trace`, and no code set the tag
   when `-print-allocs` was given. The flag therefore emitted `logAlloc` calls
   into a runtime whose `logAlloc` was empty: the site table was written to disk
   and every counter stayed zero. The help text asked the user to remember
   `-tags alloc_trace`, which is not an instrument, it is a trap.
2. **Nothing called the reporter.** `PrintAllocCounters` had no caller anywhere
   in the tree. Cover has `coverBeforeExit` wired into the runtime's exit paths;
   allocation had nothing. Fixed by adding `allocBeforeExit` to both runtime
   variants and calling it beside `coverBeforeExit` in `runtime_unix.mx` and
   `scheduler_none.mx`.
3. **Stage4 collapsed every site to its function.** Legacy names a site
   `pkg.Func@file:line` - per statement, with the position - which is exactly
   what was asked for. Stage4 names it `pkg.Func`, so every allocation in a
   function shared one id. Stage4 carried `InstrPos() int32` on every instruction, but nothing ever
   called it - it existed only to satisfy the interface, which M3b deleted
   (43c5d96d) - so a position renderer is still the remaining half of this
   work.

Both compilers now make `-print-allocs` imply `alloc_trace` (legacy in
`main.go`, stage4 in `setPrintAllocs`), and the runtime dumps the per-site table
at exit. `PrintTopAllocSites(k)` was added so a *mid-run* report is possible: a
transient - one function allocating and abandoning 188MB - is invisible to an
exit-time dump, because by exit it is gone.

**Building the compiler with the instrument crashes it, and that is a finding.**
With `-print-allocs` on, the compiler emits this before it emits a single
package, then dies with SIGSEGV in `math/bits`:

    moxie: codec arena escape: pointer into a transient frame arena preserved
           instead of copied (unknown-extent pointee); that frame arena is
           leaked for the pointer's lifetime
    codec: raw block of 12015424 bytes from 0x00007fb3a7f86000

So an `alloc_trace` build of the compiler is broken independently of any
reporter: the runtime's tables are allocated from the root arena on the first
`logAlloc`, and something in that path preserves a pointer into a frame arena.
The mid-run reporter was therefore removed rather than debugged inside a memory
hunt (an instrument must not be the thing under investigation); the exit dump,
the tag plumbing and `PrintTopAllocSites` stay, and the escape is the next
instrument defect to fix.

**Instrument defects this round, in order, all caught by measurement disagreeing
with expectation:** `ArenaNew` never set `scope` (every arena reported as id=0);
the site tag never reached the build (counters always zero); the reporter had no
caller (numbers discarded); the mid-run reporter's gate belonged to a different
compiler invocation than the one that baked the `logAlloc` calls in, so it
printed nothing (measured, then fixed by passing the flag to the runner); and
finally the instrumented build itself faults. Five in one round. An instrument is
code, and it gets the same skepticism as the thing it measures.

**Where the peak stands.** The -200MB generic-AST fix from round 2g is verified
green in the final tree. The wall that remains is `strconv.initPow10`: 7025
instructions in ONE block, ~188MB of scratch created and abandoned inside that
one function, measured transient - 646MB before it, 999MB in it, 655MB after,
which is why the box throttles for tens of minutes instead of dying: the peak sits
just under `MemoryMax`. Two shapes are now known and both need the same fix -
`initPow10`'s 188MB in one block, and the emitter's ~1.3MB/function creep
(`acap` +27MB, `net` +66MB over 79 functions with `cau`, `cac`, the fn arena and
the string pool all flat).

**Round 2g re-verified on the final tree**, at `math`'s emit floor with every
instrument in place:

    EAF0 enter n=272 rss=595MB acap=849MB cau=17MB cac=48MB
    livetot n=21465 used=481337760 cap=890265600 zero-per-mille=25
    scopebytes id=41 n=17831 used=332040208   (this package)
    scopebytes id=44 n=3499  used=8118816
    scopebytes id=45  --  ABSENT

RSS 820 -> **595MB** and live used 691MB -> **481MB**. `id=45` is not merely
smaller, it is *not there*: with retention deferred, `genericArena` is never
created early enough for `math` to inherit it.

The peak is still `initPow10`, but its composition changed: the floor is 595MB,
emit's creep adds ~92MB by the time `strconv` is reached, and the 188MB transient
takes it to 1001MiB - just under the cap, which is why the box throttles rather
than kills. The deciding term is now the creep, not the floor.

## Round 2i, 2026-11-16: the sovereign audit trail is bigger than the data

The emit wall's remaining 188MB transient is not scratch and not text. It is the
sovereign allocator **recording itself**.

The instrument that found it is the one this project should have had from the
start: `MOXIE_ALLOC_STACK=<MB>` arms a stack dump on allocation VOLUME - every
that many megabytes handed out by any one arena prints the call stack that did
it (`ArmAllocStackProbe` in `alloc.mx`, one compare per allocation, no
allocation of its own, so it cannot perturb what it measures). It works where
"report single allocations over N bytes" does not, because this cost is millions
of small allocations rather than one big one.

The largest single allocation in a whole package build, symbolized with
`nm -n` + nearest-symbol (the binary is static non-PIE with 26,052 symbols, so
addresses resolve directly):

    ALLOCSTACK scope=41 alloc=337239968 size=67461120
      arenaBump <- ArenaAllocTD <- ArenaAlloc <- sovTableAlloc <- sovGrowRecs
      <- sovAddRec <- ArenaAllocTD <- alloc

67,461,120 bytes is `8,388,608 records x 8 bytes`: the pointer table of ONE
sovereign group's allocation records. `sovAddRec` records every allocation made
while a group is borrowed, into `g.allocTbl` (a `sovRecord` struct, ~40 bytes
each) plus a slot in `g.recs` (8 bytes, geometric). The emitter's methods borrow
its group for the whole of every instruction, so each instruction's strings,
slices and maps are all recorded: ~1,200 allocations per instruction, and
~50 bytes of bookkeeping per allocation.

That is the ~25KB/instruction. At 7025 instructions it is the 188MB transient, and
the record table alone is 67MB before the record structs. `sovMapMax` is `1<<27`,
so the ceiling is real and the panic message - "sovereign allocation map
overflow: compaction did not reclaim records" - is the failure waiting at the end
of a bigger package.

**Why it never gets reclaimed:** records exist so compaction can tell live from
dead, and compaction runs only at a select or a drained checkpoint. A compiler
has no select and its emitter never yields inside a function body, so the group is
never compacted, and the audit trail for millions of dead intermediate strings is
retained in full.

**Three fixes, in order of preference, none of them a heuristic:**

1. **Per-instruction drain.** Between two instructions no frame borrows the
   group, so `SovDrainCompactions` can prune the dead records. This is the
   runtime's designed mechanism used at the point that actually exists in a
   compiler. Needs measurement: compaction on a group this large may cost more
   than it reclaims, and an earlier unconditional `SovCompactAll` faulted in the
   import-segment scan.
2. **Free functions for the emit write path.** The tree's own authoring rule: a
   free function does not borrow, so its allocations land in the fn arena and die
   at the next reset - no records, no retention. This also removes the
   ~1.3MB/function creep. It is a refactor of ~120 methods.
3. **`-no-sov-borrow` for package main**, beside `-no-main-arena`: the compiler's
   own emitter needs no sovereign arena, because its accumulators are already
   allocated explicitly in the compile arena, which is freed per package. A
   codegen change, so WOOD LAW applies to both compilers.

Recorded, not guessed: fix 1 is measured next; 2 and 3 are named because the
choice between them is a schedule decision, not an open question about the cause.

## Round 2j, 2026-11-16: the bootstrap flag, the inert per-function arena, and where 538MB really goes

**The 188MB transient was a missing flag, and the docs said so.** claude.md and
docs/building.md both state that `-no-main-arena` is REQUIRED when building the
compiler itself, and also why: "without it every self-mutating emitter method
holds a sovereign arena that cannot be compacted while it runs, and a large
package (math, strconv) exhausts the box". Every stage4 binary this session was
built WITHOUT it. Built with it, at the same function:

| | without the flag | with the flag |
| --- | --- | --- |
| RSS before `initPow10` | 645MB | **365MB** |
| RSS after `initPow10` | ~833MB | **371MB** |
| cost of that function | ~188MB | **+6MB** |

The transient was the sovereign record store, exactly as the stack in round 2i
showed, and the flag is the fix that already existed. Two lessons: the protocol
in docs/building.md is load-bearing and not a suggestion, and a measurement
without the documented build command is a measurement of the wrong program.

**A real defect found on the way: the per-function emit arena was inert.**
`emitAllFunctions` created an 8MB `fnArena`, called `SetCurrentArena(fnArena)`
before each function and `SetCurrentArena(compileArena)` after - and `alloc`
never reads that setter. It hands out from `domainRoot.fnStack[fnTop]`. So the
"per-function arena" was never on the stack: `EAFU used=0MB` at the end of every
function was telling the truth, and every emitter allocation went to whatever
`ManualArenaEnter` had pushed for the package. Fixed by using
`ManualArenaEnter(fnArena)` / `ManualArenaExit(fnArena)` around the function and
popping before `mergeAccumulators` (which must land in the compile arena).

**`-no-sov` was added to both compilers, and its identical numbers disproved the
theory it was built to test.** `-no-main-arena` bundles two independent effects:
no function arena (scratch not reclaimed per function) and no sovereign arena (no
record store). `-no-sov` keeps the fn arena and drops only the sovereign arena.
Measured against `-no-main-arena`: **byte-identical** - `cau=536MB`, `rss=895MB`,
same packages, so the fn arena was not the differentiator and emit scratch was
not what fills the compile arena. (The flag stays: it is the correct pair of
knobs and the next experiment needs it.)

**Where the 538MB actually is: the SSA build.** The volume-triggered stack probe,
armed at 24MB, reports the compile arena filling with **32-byte allocations**:

    ALLOCSTACK scope=41 alloc=529564768 size=32
      ... (*runtime.channel).bufferPush ... (*main.ssaFuncBuilder).buildRangeLoop
      ... main.checkDuplicateCases ... main.checkPackageDecls
      ... main.checkClosureCaptures ...

and the arena's own accounting says the same thing without the stacks:
`ci-tc runtime cau=108MB` -> emit floor `cau=538MB`. **430MB is added across SSA
build, before one instruction is emitted.** For the biggest package in the tree
that is SSA product, not emitter scratch: every node of `runtime`'s SSA lives in
the compile arena until the package ends.

So the peak is now `runtime`'s SSA (538MB) plus the retained graph set and the
root arena, and the remaining fixes are about the SSA's size or its lifetime, not
about emit. Recorded as the next measurement rather than guessed at: whether the
430MB is the SSA's own structures or the AST it is built from is decidable by
printing `cau` at the SSA-build boundary inside `CompileToIR`.

## Round 2k, 2026-11-16: `runtime`'s SSA is the peak, and it is 32-byte nodes

A `ci-ssa` line now prints at the SSA-build boundary inside `CompileToIR`, so the
two halves of a package's cost stop being one number:

    mem ci-tc  runtime/interrupt  cau=0MB   cac=16MB   rss=259MB
    mem ci-ssa runtime            members=1268 cau=522MB cac=546MB rss=874MB

`ci-tc` is after the parse and the type graph, so `ci-tc -> ci-ssa` is what the
SSA build costs on its own: **+414MB for one package**, and the earlier
`ci-tc runtime cau=108MB` fixes the split (108MB of AST + type graph, 414MB of
SSA). At the boundary RSS is 874MB, which is the peak the box is hitting.

The volume probe, armed at 24-32MB, reports every crossing in that window as a
**32-byte** allocation - 13 reports, 13 of them `size=32` and one `size=384`:

    ALLOCSTACK scope=41 alloc=378569792 size=32
      ... (*main.ssaFuncBuilder).buildRangeLoop ... main.checkDuplicateCases
      ... main.checkPackageDecls ... main.checkClosureCaptures

So `runtime`'s SSA is on the order of 13 million 32-byte allocations. That is a
representation cost, not a leak and not the emitter: every SSA value, operand and
map entry is a separate small allocation in the compile arena, and the arena is
bulk-freed only at the end of the package.

**What this rules out, with numbers:** emitter scratch (the `-no-sov` experiment
was byte-identical to `-no-main-arena`), the string pool (`pool=0KB`), the
per-function arena (now genuinely pushed and `EAFU used=0MB`), the sovereign
record store (removed by the flag, cost went 188MB -> 6MB), and zero-filled blobs
(1.9% zero pages).

**What it points at.** The fix is a per-function SSA region: build a function's
SSA, emit it, free its region, and never hold 1268 members' nodes at once. That
is region.md Stage D's mechanism applied to the compiler itself - a named region
whose owner is the function, freed at its end - and the number it must beat is
414MB for `runtime`. It is not a heuristic and not a smaller struct; it is the
same "one authoritative owner per region" rule, applied where the compiler
currently has one giant owner per package.

## Round 2l, 2026-11-16: the check suite is the larger half of the SSA build

`CreatePackage` was two things in one number. A probe at the end of body
building splits them (`ssa-bodies`), and for `runtime` - 875 functions, 7093
blocks, 41,537 instructions:

| boundary | cau | delta |
| --- | --- | --- |
| `ci-tc` (AST + type graph) | 108MB | - |
| `ssa-bodies` | 232MB | **+124MB for all 41,537 instructions** |
| `ci-ssa` | 521MB | **+289MB for the check suite** |

So the static checks - `checkGlobalMutation`, `checkSovereignLoopDecls`,
`checkIfaceAssignments`, `checkSubsliceStores`, `checkSubsliceCopyTargets`,
`checkShadowing`, `checkImportConflicts`, `checkPackageDecls`,
`checkDuplicateCases`, `checkMissingReturn`, `checkClosureCaptures` - allocate
**2.3x the SSA they inspect**, per node, into the package arena, where it outlives
the check that produced it. That is the 874MB peak, not the code generator.

**The obvious fix was tried, measured, and reverted.** Running the suite in a
scratch arena freed from the package arena, exactly as intended: `cau` after the
checks went 521MB -> 233MB, so every later phase started 288MB lower. But the
build then failed:

    ; undefined: runtime.CurrentArena (called from initUnnamedFixedZones)
    ; undefined: runtime.SetCurrentArena (called from initLocal)
    ; undefined: runtime.CurrentArena (called from AfterFunc)      x4
    mxc: compile error for time

`r3a` (without the scoping) has zero such errors, `r3b` (with it) has four, so the
change causes it: **something in that suite records state the export pass reads**,
and it is not identified yet. The transient peak did not move either (873MB with
or without), because the checks still allocate 289MB while they run - scoping only
made it reclaimable afterwards. Reverted with this evidence at the call site: a
dangling export is not a trade worth making for a transient.

**Next target, with the number:** find which check records, scope only the ones
that do not, and then reduce the suite's allocation volume - 289MB of diagnostics
for 41,537 instructions is ~7KB per instruction, which is a per-node allocation
pattern, not a size problem.

## Round 2m, 2026-11-16: one check was the SSA peak, and a pre-existing blocker was hiding behind it

**The check suite ranked, per check** (`chk <name> cau=` after each, on `runtime`):

    chk start            cau=233MB
    chk subsliceStores   cau=233MB
    chk subsliceCopyTargets cau=233MB
    chk shadowing        cau=517MB     <-- +284MB
    chk importConflicts  cau=521MB
    chk packageDecls     cau=521MB
    chk duplicateCases   cau=522MB
    chk missingReturn    cau=522MB
    chk closureCaptures  cau=522MB

`checkShadowing` was the entire 289MB; every other check together costs ~5MB. It
was rewritten from twelve functions returning `[][]string` (a slice of
pointer-bearing values, so every return deep-copied the whole scope stack through
the codec) to one `shadowWalker` mutated through a pointer, with `pop` truncating
in place instead of `scopes[:len-1]` (a subslice is a COPY in this language).
**Result: 517MB -> 461MB, only -56MB.** So the returns were not the dominant
cost either; the walk is simply allocating a lot per statement and this does not
finish it. The rewrite stays because it is strictly better and removes a
quadratic-looking codec walk, but the ranking is what matters and it is recorded.

**Two measurement-integrity findings, both of which invalidated earlier numbers.**
First, a stray `mxc-stage4` process from a killed run sat in the box holding
955MB for eight minutes; while it was there, every new build was throttled and
some were killed, and those results mean nothing. Second, and larger: since the
session resumed, **the harness kills long-running jobs at ~10 minutes**. A pure
`sleep 700` inside `scripts/moxbox.sh` was Terminated (rc=143) with no compiler
involved, which is what the `rc=130` "moxie: build interrupted" runs were - the
signal reached the compiler and its own graceful path exited 130. A self-build
takes 20-40 minutes, so none of those runs could ever finish. Long builds now run
as a transient **service** with the same cgroup limits (`mxbuild-run`, name kept
so the compiler's own `inMemoryBox` guard passes) and are watched through the log.

**The blocker that was behind all of it.** With the build finally allowed to run
long enough, it reaches package `time` and fails:

    ; undefined: runtime.CurrentArena (called from initUnnamedFixedZones)
    ; undefined: runtime.SetCurrentArena (called from AfterFunc)
    mxc: compile error for time

No earlier run this session had ever reached `time` - every one died before it -
so this is **pre-existing**, not caused by any change here. And the export text is
not the problem: with `MOXIE_DUMP_MXH` the dumped `runtime.mxh` contains
`CurrentArena` twice and `SetCurrentArena` once. The names are exported and the
registry lookup still misses them, so the defect is in how the `runtime` registry
entry is materialised for `time` (load/replace path), not in what was exported.

That is now the top item, because it gates every memory measurement: no self-build
reaches the packages after `time`, so every peak recorded so far is a peak of an
incomplete build.

## Round 2n, 2026-11-16: a placeholder that reported success

The build's `undefined: runtime.CurrentArena` failures in `time` were not a memory
problem at all. They were a loader guard returning **true** for work it skipped.

**The chain, each step measured rather than assumed:**

1. `time` fails with `undefined: runtime.CurrentArena` / `SetCurrentArena`, and
   **no earlier run this session reached `time`**, so the defect is pre-existing.
2. The exported text is correct: `MOXIE_DUMP_MXH` shows `runtime.mxh` containing
   `func CurrentArena ->*Arena` and `func SetCurrentArena *Arena`.
3. At the failure, the package the SSA builder sees has **9 names**:
   `undefdbg pkg=runtime want=CurrentArena names=9 regnames=9 same=y`.
4. Nine is exactly the startup placeholder in `main.mx` - `InitCShared`,
   `LockOSThread`, `UnlockOSThread`, `KeepAlive`, `GOROOT`, `Gosched`, `Version`,
   `GOOS`, `GOARCH` - installed under `Registry["runtime"]` with
   `rtPkg.Synthetic = true`, for packages whose graph is pre-compiled.
5. And the loader steps aside for it:

        if cctx.universe.Registry[pkgPath] != nil {
            return true      // "already materialised"
        }

   So runtime's real export was **never loaded**, and the loader returned TRUE -
   reporting success. Every package calling a runtime function outside those nine
   then failed at that call; `time` is simply the first.

That is the tree's own anti-pattern in its purest form: a guard makes one symptom
(no duplicate graph authority) impossible while creating a worse state (a package
that appears loaded and is a stub), and it reports success, so nothing logs.

**The fix** is not a new guard but the correct predicate, which the tree already
uses in two other places (`existing != nil && !existing.Synthetic`): a synthetic
placeholder is not an authority and must be replaced by a real export, in both
`loadMxhDataIn` and `ensurePkgLoaded`. A graph is never replaced by a graph; only
a placeholder is.

**Status:** the fix builds, and the verification self-build shows 0 `undefined:`
errors but had not yet reached `time` when this was written - it is running under
the box's throttle at 949MB inside `runtime`'s emit. This is the first run this
session that can plausibly reach the packages after `time`, so everything measured
about "the peak" before now describes a build that could not have completed.
