# Core census

Status: M1. The nano-Moxie burn-down is measured by `cmd/mxcore`, a token
scanner that counts the four constructs the core removes: type parameters,
interface types, map types and fixed array types. This file is the baseline
table on the compiler's own source; every commit that changes a count updates
it, and the gate is zero before a feature is pruned from the compiler. The
compiler's dependency closure is part of the target: after the M1.5 edge cuts
(`bytes` and `math/big` out, `pkg/mxexact` in) it is 41 packages, 370 files, 576
sites including the compiler - 222 outside it - in
[plan-nano-moxie.md](plan-nano-moxie.md) §3.

## The instrument

```
mxcore [-gate] [-md] [path ...]
```

It scans source as a token stream rather than walking the parser's AST. The
reason is the base runtime: `pkg/syntax` returns a parsed tree through the
return protocol, and that copy loses pointees reachable through nested calls
(the A1 defect fixed later on `jubilee-step2-wip`). A token scan is exact for
these four constructs, needs nothing from the compiler, and builds under the
bootstrap at the fixpoint.

A path is a `.mx` file or a directory searched recursively (dot-directories and
`tmp` are skipped). `-gate` exits 1 while the total is non-zero; `-md` prints
the table in the form below. With no path it scans `_mxc_stage4`.

Two more columns are counted but are **not** part of `total()` and are never
gated by `-gate`: `unsafe` (qualified `unsafe.` references) and `runtime`
(qualified `runtime.` references). They are the trusted base made countable -
the static layout machine and the dynamic execution machine - and
[trusted-base.md](trusted-base.md) is the page that says what they are and how
they are audited. `scripts/census.sh` reports three rows (`compiler`, `runtime`,
`closure`), because a feature can only be pruned when both the compiler and the
runtime are clean of it, and ends with the unsafe audit surface: the listed
implementation units with their ceilings, then ordinary code. A listed unit's rise is printed as a design event worth reading - the count is a
metric, not a gate: the gate is the three mechanisms (tag, arena, boundary)
described in [trusted-base.md](trusted-base.md). Ordinary code is reported for
the narrative and is not judged.

| construct | counted when |
| --- | --- |
| `tparam` | a type or func declaration carrying a type-parameter list: `type Name[` or `func [receiver] Name[`, at brace depth zero on a line start. One site per declaration, not per parameter. A generic use (`List[T]`) is not a site. |
| `iface` | the `interface` keyword. It is reserved, so every occurrence is an interface literal or declaration. |
| `map` | the `map` keyword followed by its key bracket. The key bracket is excluded from the array count. |
| `array` | a bracket with a non-empty length whose close is followed, on the same line, by a type start (identifier or `*`). `[]T` is a slice. A following `[` counts only when the closed bracket held a numeric length, so `a[i][j]` is not an array while `[3][4]int` is. |

Comments and string/byte/rune literals are skipped; a construct in an emitter
string such as `"map["` is not a site.

Known limits, all below the resolution this census needs: a declaration whose
name does not start its line, a type declaration inside a function body, and a
multi-dimensional array with a non-numeric length are not recognised.

Regenerate with the bootstrap at the branch point:

```sh
MOXIEROOT=$PWD ./legacy/moxie build -o ~/mxc-builds/nano-moxie/mxcore ./cmd/mxcore
scripts/moxbox.sh ~/mxc-builds/nano-moxie/mxcore -md _mxc_stage4
```

## Baseline

- branch `nano-moxie`, based at `287accaf` (the recorded fixpoint,
  `s2 == s3`), census commit on top.
- source: `_mxc_stage4`, 25 `.mx` files, 48,592 lines (`wc -l`). The tree also
  carries `host.c`; the plan's 49,657-line figure counts a slightly different
  set.
- date: 2026-11-22.

| file | tparam | iface | map | array | total |
| --- | ---: | ---: | ---: | ---: | ---: |
| _mxc_stage4/compile_exports.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/cstate.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/edgeaffine.mx | 0 | 0 | 4 | 0 | 4 |
| _mxc_stage4/ir_alloc.mx | 0 | 0 | 2 | 0 | 2 |
| _mxc_stage4/ir_binop.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_call.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_chan.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_closure.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_deepcopy.mx | 0 | 0 | 12 | 0 | 12 |
| _mxc_stage4/ir_defer.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_descriptors.mx | 0 | 0 | 4 | 0 | 4 |
| _mxc_stage4/ir_emit.mx | 0 | 0 | 76 | 0 | 76 |
| _mxc_stage4/ir_iface.mx | 0 | 0 | 9 | 0 | 9 |
| _mxc_stage4/ir_iter.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_map.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_rewrite.mx | 0 | 0 | 10 | 0 | 10 |
| _mxc_stage4/ir_scope.mx | 1 | 0 | 10 | 0 | 11 |
| _mxc_stage4/ir_typecheck.mx | 0 | 0 | 43 | 2 | 45 |
| _mxc_stage4/ir_types.mx | 0 | 0 | 1 | 0 | 1 |
| _mxc_stage4/ir_util.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/ir_wasmspawn.mx | 0 | 0 | 0 | 0 | 0 |
| _mxc_stage4/main.mx | 0 | 0 | 87 | 0 | 87 |
| _mxc_stage4/ssa_builder.mx | 0 | 0 | 64 | 0 | 64 |
| _mxc_stage4/ssa_types.mx | 0 | 4 | 7 | 0 | 11 |
| _mxc_stage4/type_db.mx | 0 | 0 | 22 | 0 | 22 |
| **TOTAL** | 1 | 4 | 351 | 2 | 358 |

## Why these numbers

- **tparam = 1.** `mergeAllocs[K comparable]` in `ir_scope.mx:1539`. There is no
  generic type declaration in the compiler.
- **iface = 1.** `SSAValue`, and nothing else. The compiler once had four: the
  three named IR interfaces (`SSAValue`, `SSAInstruction`, `SSAMember`) plus the
  anonymous `interface{ node() *ssaInstr }`. M3a made `SSAMember` a four-field
  union; M3b (43c5d96d) made `SSAInstruction` `{kind int32; ptr unsafe.Pointer}`
  and folded the anonymous assertion into that tag, so the count is 4 -> 3 ->
  1. `SSAValue` (304 uses) is the last one.
- **map = 351.** The raw text count is 368; 17 are not code sites: 10 in `//`
  comments, 5 in emitter strings (`"map[" ...`), 2 in block comments.
- **array = 2.** `constErrPkg [8]string` and `constErrMsg [8]string`
  (`ir_typecheck.mx:72-73`). Every other `[N]T` in the tree is inside a comment
  or a string.

## Burn-down

| cut | sites | target | milestone |
| --- | ---: | ---: | --- |
| generics | 1 | 0 | M2 |
| interfaces | 4 | 0 | M3 |
| maps | 351 | 0 | M4 |
| arrays (core, no cut number) | 2 | 0 | M5 |
| **total** | **358** | **0** | **M5** |

Frontier: M2. The single generic declaration is `mergeAllocs`; the replacement
is `mxcgen` monomorphisation, and the map/slice types in its signature move
with the map and slice cuts rather than the generics cut.

## Known noise

Under the base runtime, `os.ReadFile` prints one diagnostic on stderr per call:

```
moxie: codec arena escape: pointer into a transient frame arena preserved
instead of copied (unknown-extent pointee); that frame arena is leaked ...
```

That is the A1 return-protocol defect in the runtime this branch is based on,
not a checker fault; the checker never returns a parsed tree, and the diagnostic
is not part of the table. It disappears when the runtime's return relocation is
fixed (the later A1 work), and it is recorded here so a future run is not read
as a regression.
