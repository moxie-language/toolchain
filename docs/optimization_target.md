# Optimization targets: what the compiler's own build spends its arena on

Status: done 2026-12-03. Descriptor collection went from 278MB to 5MB and the
compiler's build arena from 508MB to 228MB (§6). The first version of this
document measured the wrong thing; §2 says how, and that is the part worth
keeping. §8 is what is left.

## 1. The question

The stage4 compiler building itself grows its per-package compile arena to 508MB
across 39 packages. That arena is retained for the life of each package, so it is
the compiler's memory floor and the reason a 1GB box is tight. This document
answers where the 508MB went and which part of it was a defect.

## 2. The measurement that was wrong

The first version of this document claimed a receiver store-back codec cost of
297MB, 57% of the `_mxc_stage4` package, attributable to 42 `.ssa()` methods. That
was a misreading of the `PH4` line, and the trap it fell into is worth recording
because it is easy to fall into again.

`PH4 nf=N fn=NAME sel=XKB` prints `sel` as the compile arena's growth since the
**previous member**. Every member builds in its own arena, which is dropped before
the next `PH4` line, so the compile arena does not grow during a member body at
all. Measured over a whole build: **every non-first member in the log has
`sel=0KB`**. The entire 508MB appears on the `nf=1` line of each package, which
absorbs the package's whole front end - parse, typecheck, SSA, emitter setup.

Consequently `sel` can rank **packages** and nothing else. The pre-fix log showed
`(*SSAAlloc).ssa sel=304724KB` only because that member happened to be `nf=1`;
after the `.ssa()` conversion the same 295MB moved to `(*SSAAlloc).toInstr`, the
member that became `nf=1`. The conversion changed the build total from 518MB to
509MB, which is the `nf=1` delta and nothing more. It removed 42 methods and cost
nothing, but it did not remove a codec, because there was no per-method codec cost
to remove: the return and store-back paths emit a **call** to
`runtime.codecEncodeValue` with a descriptor global, and descriptor globals are
deduped per package by `emittedTails`.

## 3. How to measure, correctly

The package compile already prints the three marks that matter, and they are the
instrument to use:

    ci-ssa <pkg> ... cau=NMB     compile arena after typecheck + SSA
    EAF0 enter ... cau=NMB       compile arena at the top of emitAllFunctions
    PH4 nf=1 ... sel=NKB         compile arena after emitIR's prologue

`cau` is `runtime.ArenaUsed(compileArena)`. The three marks split a package into

    ci-ssa              typecheck + SSA
    EAF0 - ci-ssa       emitIR's prologue (members, named types, descriptors)
    PH4 nf=1 - EAF0     the member loop's own start-up

and `EM1..EM4` inside the prologue narrow it further: `EM4 descs n=K` follows the
type-descriptor collection loop, and the RSS jump from `EM3 named types` to
`EM4 descs` is that loop's cost.

Never rank individual members from `PH4`. Sum per package, or use the `ci-ssa` /
`EAF0` / `nf=1` triple.

## 4. Where the arena goes

From the build log before the fix, per package, in MB of compile arena:

    package                       ssa   eaf0    nf1   prologue
    main (_mxc_stage4)             95    288    288        193
    runtime                        29     51     51         22
    syscall                        11     32     32         21
    moxielang.dev/pkg/syntax        7     24     24         17
    moxielang.dev/pkg/types         7     16     16          9
    time                            8     17     17          9
    strconv                         5      8      8          3
    os                              4     11     11          7
    math                            4      9      9          5
    moxielang.dev/pkg/mxexact       1      3      3          2
    moxielang.dev/pkg/token         1      2      2          1
    everything else                 7     26     26         19
    TOTAL                         179    487    487        308

Three facts follow.

**`main` is 59% of the build's arena and 63% of the prologue.** Nothing else is
within a factor of eight. Optimising anything below `syscall` is noise.

**The prologue is bigger than the front end.** 308MB of the 487MB in this table
is spent after SSA, in `emitIR`'s set-up, before a single body is built. That is
not the cost of representing the program; it is the cost of preparing to emit it.

(The table totals 487MB because it keeps one row per package and some packages are
compiled twice - once by the dependency pre-pass, once for real. The direct sum
over every `nf=1` line is 508MB, and that is the number §6 uses.)

**Inside the prologue, descriptor collection is the whole of it.** For `main`:

    EM3 named types   rss=395MB
    EM4 descs n=442   rss=581MB     +186MB, for 442 descriptors

and `EAF0 enter cau=288MB` against `ci-ssa cau=95MB`, a 193MB prologue. The
186MB and the 193MB are the same number seen from two sides.

## 5. The defect: descriptor collection is quadratic in type size

`emitIR`'s prologue collects a type descriptor for every type reachable from every
member's signature, receiver and global:

    for _, m := range e.members {
        seen := newStrSet(runtime.CurrentArena(), 512)     // per result, per member
        e.collectAllTypeDescs(fn.Signature.Results.At(i).Typ, &seen)
        ...
    }

`collectAllTypeDescs` calls `typeDescName(t)`, which builds the descriptor's name
tail by **recursive string concatenation**:

    out = "struct:{"
    for i := 0; i < st.NumFields(); i++ {
        out = out | f.Name | ":" | e.typeDescName(f.Typ)
    }
    return out | "}"

In Moxie `|` allocates. A struct of N fields therefore allocates N intermediate
strings whose lengths sum to O(N^2) bytes, and the recursion multiplies that by
the depth of the type graph. A struct with 40 fields and 200-byte field tails
builds an 8KB name out of roughly 160KB of garbage.

There are two multipliers on top:

- the tail is recomputed for every member that mentions the type, with no cache;
- a fresh 8.5KB `strSet(512)` is allocated per result and per receiver, per member
  - about 3,000 of them for `main`.

`joinStrs` in `ir_rewrite.mx` already exists for exactly this, and its comment
says so: "Replaces Schlemiel x = x | y loops." `typeDescName` was never converted.

**The fix, in four parts:**

1. Convert every `|` chain inside a loop in `typeDescNameInner` (struct fields,
   interface methods, signature parameters, signature results) to a presized
   `[]string` written through a cursor plus one `joinStrs`. Linear allocation per
   name instead of quadratic.
2. Drop the per-member `seen` set from `collectAllTypeDescs`. It held exactly the
   same keys as `pendTypeDescs` and answered a question the map already answers;
   dedupe is now the map lookup itself.
3. `joinStrs` copies through `mxutil.CopyAt` (eight bytes at a time through a
   uint64) instead of a byte loop. Measured on 200 segments of 200 bytes, 300
   iterations: the `x = x | y` chain 1247ms, the byte-loop join 76ms, the CopyAt
   join 32ms.
4. Memoise `typeDescName` by `types.Type` identity, inserting only while the
   compile arena is current. Parts 1-3 make each build linear; this stops the
   442 distinct names from being built ~3,000 times.

### 5.1 The same pattern elsewhere

Every `x = x | y` inside a loop over a collection is the same defect. Scanned over
`_mxc_stage4`, ranked by how hot the containing function is:

    function                        file                  sites   hot?
    serializePkgMeta                main.mx                  24    yes - once per package export
    emitArenaPrologue               ir_deepcopy.mx            3    per function
    markReturnEscapes               ir_scope.mx               3    per function
    emitCall                        ir_call.mx                2    per call instruction
    emitFuncDecl                    ir_emit.mx                2    per function
    collectIfaceMethodInfo          ir_iface.mx               2    per interface
    emitIfaceChain                  ir_iface.mx               2    per dispatch
    injectFieldsText                ir_typecheck.mx           2    per generic field list
    mangleGenericName               ssa_builder.mx            2    per instantiation
    llvmStructType                  ir_types.mx               1    cached by typeCache, once per type
    funcRetType                     ir_types.mx               1    per function return
    ~22 others                      various                   1    cold

`typeDescNameInner` was the second entry, at 8 sites, and is converted. Its
remaining siblings are cold by comparison: each runs once per function, per call
or per instantiation rather than once per descriptor reference.

`llvmTypeInner` and `llvmStructType` are already memoised by `e.typeCache`, so
their quadratic term is paid once per distinct type and they are not targets.
`funcRetType` is not cached but a function has few results.

`serializePkgMeta` is the largest single cluster and is not part of the arena
question this document answers - it runs once per package and its garbage dies
with the package. It belongs in a separate change.

## 6. Result

Measured on the same protocol, three stages, each a separate commit:

    metric                                 baseline   linear    +memo
    total compile-arena growth, 39 pkgs       508MB     415MB    228MB
    descriptor collection, all packages       278MB     190MB      5MB
    descriptor collection, main               186MB     113MB      1MB
    main's compile arena at first member      288MB     210MB     98MB
    descriptors emitted, main                   442       442      442
    members, main                              1767      1767     1767

- **linear** - every collection branch of `typeDescNameInner` writes a presized
  `[]string` through a cursor and joins once; `joinStrs` copies through
  `mxutil.CopyAt`; `collectAllTypeDescs` drops its per-member `strSet`.
- **+memo** - `typeDescName` memoises by `types.Type` identity, but only while the
  compile arena is current.

The descriptor and member counts are identical at every stage, which is the
evidence that this removed allocation and nothing else.

The memo is where the remaining cost was, and it is worth stating why in one
number: 442 distinct descriptors were being built about 3,000 times, because
`collectAllTypeDescs` returns early on a known type only *after* building its
name, and every rebuild recursed through every child. Making construction linear
halved the cost of each build; not repeating the build removed 98% of them.

## 7. Wall clock on this machine is not a usable signal

The same build measured 37, 45, 60 and 136 minutes across runs. Two of those, 45
and 136, were the same source with the same compiler binary. The build is not
hermetic - each run rewrites the `pkg/**/*.mxh` type exports, which are inputs to
the next run - and the box is shared with a `dsh` server and a `bitcoind`, so a
run-to-run factor of two is ordinary. Do not attribute a wall-clock change to a
compiler change without several runs. Prefer the `ci-ssa` / `EAF0` / `EM4` arena
numbers, which are deterministic: the same source measured twice gives the same MB.

## 8. What is left

The build's compile-arena growth is now 228MB, down from 508MB. What remains is
spread thin:

    main (_mxc_stage4)     98MB   front end, mostly the SSA graph itself
    runtime                36MB
    syscall                15MB
    moxielang.dev/pkg/syntax  9MB
    time                    9MB
    everything else        ~61MB

`main`'s 98MB is `ci-ssa` (91MB) - the typecheck and SSA construction of 1767
members. That is the representation of the program, not overhead around it, and it
is not a target for the same kind of fix: the graph has to exist.

The Schlemiel loops listed in §5.1 are the remaining cheap work, and
`serializePkgMeta` (24 sites, once per package export) is the largest of them.

## 9. What this plan does not claim

- The memo assumes a compile-arena `types.Type` address is never reused before the
  arena dies. That holds because the compile arena is freed whole at the end of
  the package and the cache lives in it. A fn-arena type is looked up but never
  inserted, so the transient pointers `emitTypeDesc` warns about cannot poison it.
- The 42 `.ssa()` methods were converted to free functions because they existed
  only to write one field, not for the codec cost this document used to claim.
- No runtime performance claim is made. This is compile-time allocation.
