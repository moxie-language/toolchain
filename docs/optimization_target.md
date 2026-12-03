# Optimization targets: the receiver store-back codec

Status: plan, opened 2026-12-03. Nothing here is implemented except the worked
example that produced it.

## 1. The pattern

A **mutating method** - one whose body assigns to a field of its receiver - makes
the compiler emit a **receiver store-back codec** for that method. The codec
serialises the receiver at return so the caller's copy is updated. What it
serialises is not the receiver's own bytes: it walks the receiver's **reachable
type closure** through every pointer and slice field, and it emits a dispatch
arm per type it reaches.

The cost is therefore

    per method   O(reachable type closure of the receiver)
    per type     O(mutating methods) x O(closure)

and it is paid at **compile time of the compiler**, in generated IR, not at
runtime. A type that reaches a union - an SSA instruction, an AST node, a
member - reaches *every* variant of that union, so a modest-looking struct can
carry a closure of fifty types.

The fix is the one the codebase already documents twice: **a callee that needs
to mutate state for its caller does not have to be a method.** A free function
taking `*T` as its first parameter writes the same memory (a parameter points
into the caller's arena, so the write is visible), and it has **no receiver**,
so no store-back codec is emitted. `setInstrBlock` was converted for exactly
this reason and says so in a comment; the `.ssa()` family was converted in
step 55.

## 2. The worked example: `.ssa()`

42 methods of the shape

    func (v *SSAAlloc) ssa() (x SSAValue) {
        (*ssaInstr)(unsafe.Pointer(v)).kind = instrAlloc
        return SSAValue{p: unsafe.Pointer(v)}
    }

one per SSA instruction kind. Each writes the receiver (through a cast, which
the compiler still counts as a receiver write), so each emitted a store-back
codec over `SSAAlloc -> ssaRegister -> block *SSABasicBlock -> Instrs
[]SSAInstruction -> every instruction variant`.

**Measured, from the pre-fix build log** (`~/ngwork/tmp/tc2-s2.log`, the
`_mxc_stage4` package, `PH4` lines):

    total sel across all functions      530,370 KB   (518 MB)
    of which the 42 .ssa() methods      304,724 KB   (297 MB)   57%
    single largest: (*SSAAlloc).ssa     304,724 KB   (297 MB)   57%

After conversion to `ssaTag(p, kind)` free function:

    total sel, same package             222,873 KB   (218 MB)   -57%
    largest remaining single function    52,353 KB    (51 MB)

and the `.ssa()` family no longer appears at all. The build went from roughly
twenty minutes to reach member 237 to reaching member 530 in five.

The conversion was mechanical: 42 method definitions removed, 564 call sites
`x.ssa()` -> `ssaMake(unsafe.Pointer(x))`, 132 `ssaTag` calls added after the
struct literals that previously relied on the method to set `kind`. The `kind`
field cannot be set in a composite literal (it is promoted through two
embeddings), which is why the tagging is a separate call.

## 3. How to measure, and one trap

`PH4 nf=N fn=NAME sel=XKB mark=YKB fsel=ZKB enter=WKB` is printed by
`emitAllFunctions` **before** `e.pkg.BuildBody(name)`, and `sel` is the compile
arena's growth since the previous member.

**Trap: the first member of every package absorbs the whole package setup.**
`(*Cleanup).Stop` - an empty method on `type Cleanup struct{}` - shows 52,353 KB
for exactly this reason (`nf=1`). Ranking functions from `PH4` therefore
attributes setup cost to whoever happens to be first.

Use one of these instead:

- **sum `sel` per package**, which is offset-immune, and compare the same
  package before and after a change;
- **wall clock per package** from the `compile <pkg>` lines;
- **total generated IR size** for the package, if a cheap count exists.

Never rank individual members from `PH4`.

## 4. Candidates

Structural score = mutating methods x reachable type closure, computed over the
392 files the build actually compiles (`_mxc_stage4`, the nine `pkg/*`, and the
`src/*` stdlib the compiler imports). This is a *static* count and is the
reliable part; the measured numbers above are the only runtime evidence.

    type              mutating  closure   units   share of 4,805
    irEmitter               43       57    2451        51.0%
    ssaFuncBuilder          26       48    1248        26.0%
    ssaPkgBuilder            7       45     315         6.6%
    Parser                  13       11     143         3.0%
    Scanner                  8       11      88         1.8%
    Source                   7       11      77         1.6%
    SSAProgram               1       45      45         0.9%
    SSAPackage               1       45      45         0.9%
    Cmd                      4       11      44         0.9%
    Int                     29        1      29         0.6%
    compilerState            7        4      28         0.6%
    Float                   23        1      23         0.5%

**Three types are 80% of the total.** Everything below `Cmd` is noise and should
not be touched.

### 4.1 irEmitter - 51% of all codec units

Closure driver: `members []SSAMember` and `pkg *SSAPackage`. `SSAMember` is a
union over every member kind, so the closure covers the whole SSA surface.
263 method calls across `_mxc_stage4`.

Two levers, in order of value:

1. **Make `members` and `pkg` opaque to the codec.** The emitter reads them
   through accessors already; if the fields were `unsafe.Pointer` or an index
   into a table the emitter does not own, the closure collapses to the
   emitter's own scalars and every one of the 43 mutating methods gets cheap at
   once. This is one change, not 43. **This is the highest-value item in the
   plan.**
2. Convert the leaf mutating methods to free functions. Cheap ones first:
   `setRegType`, `regName`, `flush`, `flushDedup`, `dedupBuf`,
   `stringConstOperand`, `assembleSegs`, `mergeAccumulators`. Each is a few
   lines and is called from a bounded set of sites.

Do not convert all 43 blindly: `init`, `collectAllTypeDescs`, `emitTypeDesc`
and the `emit*` family are large and their call sites are spread across the
emitter's own files. Lever 1 makes them cheap without touching them.

### 4.2 ssaFuncBuilder - 26%

Closure driver: `fn *SSAFunction` (which reaches blocks, instructions, values,
types). 1568 `fb.` call sites - the largest refactor surface in the tree, so
lever 1 applies here too: if `fn` were held opaquely and reached through
accessors, the 26 mutating methods stop paying for the SSA graph.

### 4.3 ssaPkgBuilder - 6.6%

Same shape (`pkg *SSAPackage`), 7 mutating methods, 25 total. Low risk.

### 4.4 Parser / Scanner / Source - 6.4% combined

Closure 11 each. `Parser` reaches `Scanner` reaches `Source`. These are small
enough that converting the trivial mutators (`trace`, `traceEnd`,
`clearPragma`, `rewind`, `release`, `assignOp`, `SetLit`, `Init`, `InitBytes`)
to free functions would remove most of it. Optional.

### 4.5 The 76 trivial mutating methods

Bodies under 120 characters that write a receiver field. Full list is
reproducible with the script in §6. These are the direct `.ssa()` analogues and
are individually low risk. The ones on large-closure receivers matter; the ones
with closure 1-4 (`Int`, `Float`, `decimal`, `Iovec`, `Cmsghdr`) do not and
should be left alone - they are not the problem and churning them is pure risk.

## 5. Order of work

1. **irEmitter closure reduction** (§4.1 lever 1). One change, ~51% of the
   units. Measure per-package `sel` sum and wall clock before and after.
2. **ssaFuncBuilder closure reduction** (§4.2). ~26%.
3. **ssaPkgBuilder** (§4.3). ~6.6%.
4. Re-measure. If the top is now Parser/Scanner, decide then whether 6% is
   worth the churn.
5. Only if a specific method is still hot after the closure work, convert that
   method to a free function.

Rationale for that order: reducing a closure is one edit that fixes every
method on the type; converting methods is one edit per method and the call
sites multiply it. Do the multiplying change first.

## 6. Reproducing the analysis

The structural numbers in §4 come from a throwaway script: parse `type X struct`
for every file in the build closure, build a name -> referenced-types graph from
the field types, close it transitively (depth cap 12), then for every
`func (r *T) m(...)` whose body assigns `r.field`, record `len(closure(T))`.
Score = mutating methods x closure.

The package list to scan is the one the build compiles, not the whole tree:
`array errors io math os path runtime strconv syscall time unicode/utf8`,
`moxielang.dev/pkg/{mxcover,mxexact,mxregexp,mxsrc,mxutil,syntax,token,typeapi,types}`,
and `./_mxc_stage4`. Scanning all of `src/**` pulls in `h2_bundle.mx`, whose
types reach 195 types and are not in the compiler's build at all - they will
dominate a naive ranking and mean nothing.

## 7. What this plan does not claim

- The static score is a **proxy**. It assumes codec cost scales with closure
  size and method count. That is consistent with the `.ssa()` result but it has
  not been demonstrated on `irEmitter` or `ssaFuncBuilder`.
- The 57% / 297 MB figure is measured. The 51% / 26% / 6.6% shares are
  computed, not measured, and must be confirmed by the §3 protocol before and
  after each step.
- No runtime performance claim is made. This is compile-time code generation
  volume.
