# Staged Source Rewriter Plan — From Moxie to a C Subset

Status: working plan. Stage G (generics) is implemented and verified on the
fixture set, including per-package incremental reuse; stages I through P remain
designs. The stage-G record in §4.6 names what is done and what is still open.

## 0. The goal

Build a chain of source-to-source stages. Each stage removes exactly one
language feature and rewrites its uses into valid Moxie source that does not
use that feature:

```
original Moxie
  └─ G: generics        -> no type parameters
      └─ I: interfaces  -> no interface types
          └─ M: maps    -> no map types
              └─ S: slices/strings -> no slice types
                  └─ D: dispatch -> no channels/select/spawn syntax
                      └─ R: methods -> no receivers/method values
                          └─ T: tuples -> no multiple return values
                              └─ U: unwind -> no defer/panic
                                  └─ A: ABI -> no arenas/codec in user code
                                      └─ P: packages -> one C translation unit
                                          └─ C subset (cc only, no preprocessor)
```

| phase | removes | output form |
| --- | --- | --- |
| G | generics | monomorphic declarations |
| I | interfaces | `__iface` + tag dispatch |
| M | maps | hashmap handle + accessors |
| S | slices/strings/variadics | `__slice` + accessors |
| D | channels/select/spawn | runtime library calls |
| R | methods | free functions + explicit method values |
| T | multiple returns | result structs |
| U | defer/panic | explicit cleanup + terminal call |
| A | arenas/codec in user code | C ABI + explicit allocation |
| P | packages/imports | one C translation unit + header |

| stage | status |
| --- | --- |
| G | implemented: G0-G7 (compiler-side metadata pass open) |
| I | design only |
| M | design only |
| S | design only |
| D | design only |
| R | design only |
| T | design only |
| U | design only |
| A | design only |
| P | design only |

Every stage output compiles and behaves identically under the full compiler.
The full compiler remains the oracle. Later stages consume earlier output, not
the original source. The final compiler only has to understand the C subset.

The point is modularity and smallness, not reaching a small binary today:
each stage is a separate, comprehensible program with a bounded input and
output, and the final compiler drops the front-end feature machinery that the
stages have already removed. LLVM stays in the endpoint.

### 0.1 Ordering rationale

- **G first** because it duplicates declarations; every later stage should see
  concrete code only.
- **I before M/S** is the requested order and is kept only because I emits
  descriptor-mediated payload operations, not inlined slice/map layouts. If that
  rule is broken, I moves after S/M.
- **M before S** because map key/value layout must be final before S changes
  slice-containing values; map accessors can then be rewritten by S like any
  other source.
- **D after S** because channel elements and select arms need final element
  layouts and copy functions.
- **R after I/M/S** because interface dispatch is gone and named slice/map
  receivers have already become ordinary wrapper types.
- **T after R** so every method is already a function when tuple returns are
  rewritten to result structs.
- **U after T** so deferred cleanup sees the final single-result signatures;
  defer does not run on panic, so U has no unwinding relation to handle.
- **A after D, T and U** because channels have moved to the runtime library,
  functions are single-result, and defer/panic are explicit calls; only then can
  the user-code arena/codec be removed.
- **P last** because flattening is only meaningful once the ABI and allocator
  are explicit and every symbol has a C-visible name.

There is no garbage collector to remove. Moxie has no GC and no heap: it has
arenas and a codec return protocol. That is the already-hairless part, not a
stage in this chain. Stage A replaces the user-code arena/codec with explicit C
allocation; a collector never existed to strip.

This is the "preprocessor" framing: a feature is not implemented by the final
compiler at all. It is expanded by a stage into base-language code, the way a
macro expander turns a surface form into a simpler one. Generics, interfaces,
maps and slices become ordinary structs, functions, pointers, `unsafe` and
runtime calls before the final compiler ever reads them.

### Non-goals for this chain

- Removing LLVM before the C endpoint. The intermediate naked Moxie (after S)
  still emits LLVM; the final C subset can be handed to `cc`, or a small
  C-subset front end can keep LLVM if a compiler is wanted.
- Removing the runtime wholesale. Channels/spawn are lowered to a C-callable
  runtime library, and the arena/codec is removed from user code but may remain
  inside that library.
- Replacing the parser or checker. Stages reuse the compiler's packages and,
  where type information is needed, the compiler's own resolved results.
- Pretty-printing arbitrary source. Stages splice bytes and preserve comments,
  pragmas and formatting wherever the edit does not replace a declaration.

### Terms

- **Stage**: one source-to-source pass (`G`, `I`, `M`, `S`, `D`, `R`, `T`,
  `U`, `A`, `P`).
- **Staged cache**: a cache tree that mirrors the package tree with each
  stage's output and the metadata that stage produced.
- **Staged compiler**: the full compiler in a mode that resolves packages from
  the staged cache and regenerates per-package metadata for the cache.
- **Naked Moxie**: the source language after G, I, M and S. It has packages,
  functions, methods, structs, pointers, scalars, `unsafe`, constants, globals,
  `if`/`for`/integer `switch`, and (at this point) channels, spawn, defer and
  panic. It is an intermediate, not the endpoint.
- **C subset**: the endpoint after D, R, T, U, A and P. It is a subset of C
  compiled by `cc` (or a small front end), with no preprocessor required.
- **Metadata**: per-package `.mxh` export data, plus whole-link side tables
  (interface tags, dispatch arms, map/slice accessor lists, generated symbol
  names). Metadata is produced by the compiler, never hand-invented by a stage.

## 1. Invariants

1. **One feature family per stage.** A stage must not quietly lower a second
   independent feature. The declared families are: generics; interfaces; maps;
   slices/strings; dispatch (channels+select+spawn, one mechanism); methods;
   tuples; unwind (defer+panic); ABI (arena+codec); packages. If a rewrite needs
   another family removed, it fails and says which stage is missing.
2. **Output is valid source.** Through stage A it parses and compiles under the
   full compiler with all features. P's output is C and compiles with `cc`.
   Behaviour matches the baseline throughout.
3. **Behaviour is the gate.** Binary identity is a bonus, not a requirement.
4. **Original tree is immutable.** Stages only read it; output goes to the
   staged cache.
5. **Package-at-a-time, whole-link when required.** No stage loads the whole
   program AST. It walks a package closure, collects a whole-link side table
   where a feature needs one, then emits each package.
6. **Determinism.** Names, tags and output ordering are pure functions of the
   input, target and build tags. No counters, map iteration order or times.
7. **Fail loud.** A construct the stage cannot rewrite is an error naming the
   file, line and construct. It is never left behind for the next stage.
8. **Reuse, do not re-derive.** Inference, type checking, import resolution,
   build tags and descriptor generation come from the compiler. A rewriter must
   not grow a second type system.
9. **Only the previous stage.** Stage `N` reads stage `N-1` (or the original for
   `G`). It does not reach back to a feature already removed.
10. **Cache is disposable.** Deleting the staged cache must only cost time, never
    correctness.

## 2. The staged compiler cache

### 2.1 Layout

The cache is a special variant of the normal Moxie cache. It mirrors
`MOXIEPATH/src/<import-path>` so a package path means the same thing in every
stage:

```
$MOXIECACHE/staged/
  <chain-version>/
    generics/
      <stage-key>/
        src/<import-path>/*.mx
        meta/<import-path>.mxh
        link/tags.txt
        link/symbols.txt
        link/manifest
    interfaces/
      ...
    maps/
      ...
    slices/
      ...
    dispatch/
      ...
    methods/
      ...
    tuples/
      ...
    unwind/
      ...
    abi/
      ...
    packages/
      ...
```

- `chain-version`: bumped when any stage algorithm changes. It is part of every
  key, so an upgrade cannot mix old and new rewrites.
- `stage-key`: `hash(chain-version, stage-name, target-import-path, target-triple,
  build-tags, sorted(package-paths))`.
- `src/<import-path>`: rewritten source for that package. The package directory
  is exact; files keep their original names.
- `meta/<import-path>.mxh`: the compiler's export data for the rewritten
  package, regenerated by the staged compiler after the stage emits it.
- `link/tags.txt`: whole-link interface ordinal table (I) and any other
  whole-link identity table a stage needs.
- `link/manifest`: one line per package: path, source hash, dependency hashes,
  generated symbol list, stage metadata.
- `link/symbols.txt`: generated names with their defining package and kind
  (`G_`, `GT_`, `__iface_`, map accessors, slice accessors).

The layout is deliberately the same shape as `MOXIEPATH` so a stage can be
invoked with `-root <staged-tree>` and the existing resolver works unchanged.
A package absent from the stage tree is resolved from the previous stage or the
original tree in the prologue; a stage never emits a partially rewritten
package.

### 2.2 Lookup precedence

The staged compiler resolves imports in this order:

1. the current stage's `src/<import-path>`;
2. the previous stage's `src/<import-path>`;
3. the original `MOXIEPATH/src/<import-path>` (only for packages the stage did
   not need to touch and whose metadata still matches).

The current stage is always complete for the target closure: every package in
the closure has either a rewritten directory or an explicit "unchanged" entry in
`link/manifest`. The fallback exists for build tags and toolchain packages, not
for a package the stage forgot.

### 2.3 Atomic writes and invalidation

- A package is written to `src/.tmp-<pkg>-<pid>` and renamed into place. A
  failed stage leaves the previous stage tree untouched.
- `link/` is written last. If it is absent or older than any package in the
  closure, the stage output is incomplete and must be rebuilt.
- A package key is `hash(chain-version, stage, pkg-path, sorted(source files),
  sorted(import paths), compiler-metadata-hash)`. A change to a dependency's
  interface changes the importer's key.
- Whole-link stages (I, and generic placement in G) key on the whole closure;
  package-only stages (M, S) key per package and per dependency metadata.
- Cached output is never edited in place.

### 2.4 The staged compiler variant

Status: not implemented. `mxcgen` writes the tree and `link/`; the compiler
still resolves from `MOXIEPATH`, and `meta/` is a copy of the compiler's own
cache entry when one is named. The design below is the target.

This is a compiler mode, not a second compiler:

- `moxie build -staged=<cache-stage-dir> ...` (or `MOXIESTAGEDIR`) makes the
  resolver prefer the staged tree as described above.
- After a stage writes source, the same compiler runs a metadata pass over the
  closure and writes `meta/*.mxh` plus `link/*`. It uses the normal type
  checker, so the metadata is the checker's own answer, not a reconstruction.
- The metadata pass writes the compiler's own `.mxh` and layout facts for the
  emitted source. Semantic tables that only the stage knows (generic
  placement, interface tags and implementer lists) are stage output written to
  `link/`, not reconstructed by the compiler after the feature is gone.
- A `-staged-verify` mode builds the staged closure and runs the fixture set
  against the original binary.

The compiler itself is not modified per stage. The only new compiler surface is
the staged-cache root and the metadata dump. That keeps wood law intact: the
stages are tools, not compiler features.

## 3. Common rewriter mechanics

### 3.1 Source splicing, not printing

The rewriter is AST-driven and byte-spliced:

1. apply the compiler's source pre-rewrites (`pkg/mxsrc`);
2. parse with `pkg/syntax`;
3. collect declarations to instantiate or lower;
4. record edits `{start, end, replacement}` at token positions;
5. emit by copying the original byte range and applying edits;
6. re-parse the result under the full compiler as a gate.

There is no AST pretty-printer. This preserves comments, pragmas, line
directives, struct tags and formatting outside the replaced span. A future
printer is optional and would need its own byte-identity gate.

### 3.2 Whole-link planning then per-package emission

A stage runs in two phases:

1. **Plan.** Walk every package in the closure, collect declarations, use
   sites, import aliases and type metadata. Build the whole-link tables
   (instances, interface tags, implementers, accessor types).
2. **Emit.** For each package, apply the edits for its own declarations and use
   sites. A package can only reference a generated name that the plan assigned;
   the plan is written to `link/symbols.txt` before emission.

This is what lets a package-at-a-time write satisfy a whole-link feature like
interface dispatch or generic placement.

### 3.3 Placement and visibility

The plan distinguishes:

- **Declaring package placement**: an instance is emitted in the package that
  declares the generic generic/type. It can name unexported fields and methods,
  but a caller-local type argument may not be nameable there.
- **Caller placement**: emitted in the caller. It can name caller types, but
  cannot see the declaring package's unexported names.
- **Bridge placement**: an exported wrapper in the declaring package plus a
  caller-local alias, when both sides need visibility.

The stage must decide placement before emission and record it in
`link/symbols.txt`. A case where neither placement can name the type is a
fail-loud diagnostic; it is not silently moved.

### 3.4 Names

Generated symbols are exported and deterministic:

```
G<kind>_<human>_<16 hex>       kind F=function, T=type, M=method, A=accessor
```

The hash is over a canonical key: declaring package path, declaration name,
kind, canonical type arguments (normalized whitespace, fully qualified names),
and the stage. Collisions extend to 32 hex or fail. Names never depend on a
counter or discovery order.

Method names on a specialized type keep the original method name; the receiver
type is what distinguishes them.

### 3.5 Metadata is regenerated; semantic tables are stage output

A stage never edits an `.mxh`. After source emission it invokes the staged
compiler's metadata pass, which type-checks the emitted package and writes the
new `.mxh` and layout facts. This is how a later stage sees the types that
actually exist after the rewrite.

Semantic tables that only the stage can compute - generic instance placement,
interface tags, implementer lists - are computed during the stage's plan phase
and written to `link/`. They are not re-derived by the compiler after the
feature has been removed, because the compiler no longer sees the feature.
Descriptor *source* (pack/unpack/relocate functions, size queries) is ordinary
Moxie emitted by the stage; later stages rewrite that source like any other
code.

### 3.6 Diagnostics and memory

- Every edit carries the source file and line; a failure reports
  `file:line: construct: why`.
- The rewriter holds one package's AST and one whole-link plan at a time.
  It does not retain all ASTs. The plan contains only strings, symbol names and
  type identities, not type graphs.
- A stage's memory budget is part of its definition. The target is at most
  **128 MB RSS for the stage process, including its package working set**, excluding
  the external `clang`/`llc`/`ld.lld` processes that the compiler invokes. A
  stage that needs the whole AST, a whole-program type graph, or LLVM in-process
  has the wrong design. Measure peak RSS on the largest package in the closure,
  not on a toy.

## 4. Stage G — generics

Status: implemented.

### 4.1 Feature and target

Removed: type parameter lists, generic function/type/method declarations,
constraint syntax, all `F[T]`/`Box[T]` uses.

Output: monomorphic functions, types and methods with deterministic names;
no type parameter list anywhere in the closure.

### 4.2 What exists now

`cmd/mxcgen` is a working stage runner and rewriter:

- `mxcgen stage generics -root <MOXIE-ROOT> -target <import-path> -cache <dir>`
  writes `<cache>/1/generics/<stage-key>/{src,link,meta}`: rewritten `src/`, a
  `link/symbols.txt` (generated name, declaring package, kind), a
  `link/manifest` (package path, source hash, dependency list, symbols, stage),
  `link/tags.txt` (empty for G), and `meta/<path>.mxh` copied from the
  compiler's cache when `-mxh-cache` names it. `link/manifest` is written last;
  a tree without it is not a cache hit. The stage tree is written to a temporary
  sibling and renamed into place.
- closure loading from a queue: every file of every package is parsed, imports
  are unioned across the package's files, and the registry is keyed by
  `package|name`. A package is loaded once.
- declaring-package placement (§3.3): an instance is emitted in the package that
  declares the generic, so unexported fields and methods remain visible.
- explicit and inferred calls. Inference comes only from the compiler's
  `-manifest` (`-gen-manifest`); a call with no unique tuple fails loud.
- generic functions, generic struct and interface types, methods on generic
  receivers (pointer and value), multiple type parameters, generic types with
  pointer/slice/map/func/chan fields, recursion and mutual recursion,
  cross-package generic functions/types when the type arguments are basic.
- `//:inline` and other leading pragmas are preserved because the declaration
  span includes its comment block. Orphan imports are removed after emission.
- `-verify` re-parses the emitted files and fails on a remaining type parameter
  list or on an identifier followed by `[` that names a generic. It is the G6
  syntax gate.
- per-package incremental reuse (G7). A package is copied from a previous stage
  tree when its source hash, the hashes of its direct dependencies' sources and
  its own placed-instance symbol list all match; only changed packages are
  emitted. `link/manifest` records `stage=generics/2`, the source hash, the
  dependency hash and the symbol list; a reused line carries `reused=1`. The
  reuse count is printed, which is the warm-run measurement. The plan phase
  still runs over the whole closure.
- refusals are fail-loud: a method with its own type parameters, an array type,
  a nested generic type argument, a bodyless generic, or a cross-package type
  argument that the declaring package cannot name.

Measured: the suite passes 13 of 13 checks (12 cases plus the negative
inference case), including exact binary identity for the inlined cases; a
two-package closure (`lib.Max`, `lib.Pair`) rewrites, builds
and prints the same values as the original; mutual recursion (`Even`/`Odd`)
instantiates four functions and runs. Changing one package of a two-package
closure reuses the other (`reused 1 of 2 packages`) and the reused tree builds
and prints the same values; changing the dependency invalidates both.

Known gaps, stated so the next stage does not inherit a false assumption:

- caller placement is deliberately not implemented in G. A caller-local
  cross-package type argument is refused, not rewritten; bridge placement
  (§3.3) is the design, deferred until after I (see §18.3).
- `meta/` is a copy, not a metadata pass. The compiler has no `-staged` mode and
  no export-dump flag; the `.mxh` is the compiler's own cache entry when the
  caller points at it.
- interface satisfaction after specialization is decided by the compiler on the
  emitted tree, not by the rewriter.
- the whole closure's ASTs are retained in one arena for the run. That is
  what makes cross-package instantiation possible without re-parsing, but it
  breaks the §3.6 "one package's AST at a time" budget on a large closure; the
  128 MB gate is measured on the fixtures, not the whole stdlib.
- `-gen-manifest` exists in stage4 and has no legacy mirror. That is a
  wood-law gap in the compiler, not in the rewriter; it must be closed before
  the legacy bootstrap can drive G2.

### 4.3 Plan

1. **G0 — stage runner and cache. Done.** `mxcgen stage generics` writes
   `src/`, `link/symbols.txt`, `link/manifest`, `link/tags.txt`; `-mxh-cache`
   fills `meta/`. A warm run is a cache hit; a changed source changes the stage
   key. `-verify` validates the emitted tree.
2. **G1 — closure and placement. Decided.** Closure loading, the per-package
   registry and declaring placement are done. Caller/bridge placement for a
   caller-local cross-package type argument is deliberately refused with a
   diagnostic: the instance would have to name the declaring package's
   unexported symbols in the caller. The refusal is the G behaviour; caller
   placement is deferred to a revision after I, and the decision is recorded in
   §18.3.
3. **G2 — inference only from metadata. Done in the rewriter.** The manifest is
   consumed; the rewriter never infers. A call without a tuple fails loud.
4. **G3 — generic types and methods. Done for basic arguments.** Cross-package
   type identity, methods on imported generic types and embedded generic types
   work when the type arguments are nameable in the declaring package. A generic
   type argument that is caller-local is refused.
5. **G4 — recursive and mutual recursion. Done.** Instances are inserted before
   their bodies are walked, so a cycle is a planned edge, not a stack recursion.
   `Even`/`Odd` and `SumTo` are fixtures.
6. **G5 — constraints and edge types. Done as refusals.** Constraints disappear
   with the parameter list. A method with its own type parameters, an array, a
   nested generic argument and an unnameable cross-package argument all fail
   loud.
7. **G6 — metadata and verification. Done in the rewriter; compiler-side pass
   open.** `-verify` is the syntax gate and the 13/13 fixture suite passes. The
   metadata pass is the compiler's own build; the stage copies `.mxh` when given
   a compiler cache. Turning that copy into a real `-staged` pass, and exercising
   a broader stdlib subset, remain compiler-side work (§18.2).
8. **G7 — cache keys and incremental rerun. Done.** The whole-closure stage key
   still names the tree, and emission is per package: a package whose source
   hash, dependency hash and placed-instance set match a previous tree is
   copied instead of rewritten, and the reused count is printed. The manifest
   records the source hash, the dependency hash and the symbol list.

### 4.4 Edge cases that must have fixtures

Covered by `tests/phase9_generics.sh` (12 cases plus the negative inference
check) and the manual fixtures named below:

- explicit single/multi type arguments — `basic`, `compound`;
- inferred at one and multiple call sites — `manifest` path;
- generic function calling generic function, including recursion — `nested`,
  `recursive`, and the `Even`/`Odd` manual fixture;
- generic type with pointer/slice/map/func/chan fields — `genericlist`,
  `mapfunc`, `slicechan`;
- generic type with methods, pointer receivers — `generictype`, `genericlist`,
  `genericpair`;
- generic interface used as a constraint and as a value — same-package
  interface declarations are specialized; interface values as fields are the
  compiler's job after G;
- cross-package generic function/type, exported and unexported — the
  `lib.Max`/`lib.Pair` two-package fixture; unexported cross-package arguments
  are refused;
- caller-local type argument that forces caller placement — refused with
  `cross-package type argument not nameable in declaring package`;
- type argument that is itself a generic type — refused; the output never
  contains `Box[int32]`;
- same generic instantiated with two types in one package — `generictype`
  (`Box[int32]`, `Box[int64]`);
- `//:inline`, `//:build`, `//:linkname` on generic declarations — `recursive`
  keeps `//:inline`; `//:linkname`/`//:extern` are refused;
- no-generics package byte-identical through the stage — `noop`.

### 4.5 DoD

- `G` on the target closure emits a tree with zero generic declarations and
  zero generic use sites — `-verify` asserts this.
- The staged compiler builds the closure — the emitted tree builds with the full
  compiler; the two-package fixture builds from a temporary assembled root.
- The stdlib subset used by the target builds and its tests pass — the suite
  passes 13 of 13 checks; a broader stdlib subset is open.
- A warm cache hit returns the exact tree; a source change invalidates the stage
  key, and only packages whose source, dependency hash or placed-instance set
  changed are re-emitted (G7).
- No second inference implementation exists in the rewriter — inference is the
  compiler's manifest.

### 4.6 Implementation record

The stage exposed four defects that are worth recording because they will
otherwise be reintroduced:

1. **Scanner identifier literal (`pkg/syntax/scanner.mx`).** `Ident` copied
   `s.segmentCopy()` into a frame-local buffer and stored that in `s.Lit`.
   Every `Name.Value` in the AST pointed at a dead scanner frame, so
   `Max[T]`'s `T` printed as NUL bytes. `s.Lit = lit` uses the stable copy
   `segmentCopy` already made in the parser arena. This is a stdlib fix shared
   by both compilers, not a codegen change.
2. **AST lifetime (`cmd/mxcgen`).** The parser allocates node structs from its
   arena but builds declaration and body slices with `push`, which uses the
   function frame. Copying the AST with the return protocol relocated the slices
   but not the interface-typed pointees inside them; the frame was recycled and
   `walkFields` read a garbage `MethodList`. The tool now runs with a single arena for the whole
   process - a lifetime the gate no longer permits as written, so it must become an explicit
   destination arena - so parser nodes, slices and strings all live in the arena the model uses.
3. **A `gfunc` returned from the registry was copied.** The model maps were
   allocated in a frame, and `genericByName` returned a pointer the codec
   relocated into a frame copy. `instantiate` appended the second instance to
   the copy and `writePackage` emitted a slice with a nil element. The maps,
   records and `g.arena` now share one arena, so a registry lookup aliases the declaration.
4. **Generic receiver lookup used the unqualified name.** `collectMethods`
   found `g.gtypes["Box"]` while the registry key was `pkg|Box`, so no method
   instance was ever collected and the specialized type had no `Get`. The lookup
   now uses `genKey(fr.pkgPath, name)`.
5. **G7 reuse key.** A package's emitted bytes are a function of its own source,
   the instances placed in it (their names hash the arguments) and the names its
   direct dependencies export. The reuse key is those three, with the
   dependency's source hash standing in for the exported names because
   `link/manifest` is written before any later stage exists. Changing `main`
   reuses `lib`; changing `lib` changes `main`'s dependency hash and rewrites
   both. The plan phase still runs over the whole closure, so the saving is
   emission, not analysis.

## 5. Stage I — interfaces

### 5.1 Feature and target

Removed: interface type declarations as source-level types, interface
conversions, interface method calls, type assertions, type switches, `error`
and `Stringer` interface values, and the runtime's `moxie.Codec` interface
surface as source syntax.

Target representation (source-level, no interface keyword):

```moxie
type __iface struct {
    tag  int32          // whole-link ordinal, 0 = nil
    data unsafe.Pointer // payload in the current arena, described by tag
}
```

Each interface method becomes a generated dispatch function named for the
interface and the method, not just the method name:

```moxie
func __iface_<Iface>_String(i __iface) (s string)
func __iface_implements_<Iface>(tag int32) (ok bool)
```

with a `switch i.tag` over that interface's implementers. Naming by method
alone would collide when two interfaces share a method name with different
signatures or disjoint implementer sets. A concrete conversion becomes
`__iface{tag: T_Type, data: __iface_pack(p, size, descriptor)}`. An assertion
becomes a tag comparison and an unpack.

The payload is **opaque**. Generated code never hardcodes the size or layout of
a slice, map or struct in interface position; it asks the descriptor of `tag`.
Pack copies the value into the current arena through the descriptor's
pointer-aware copy; unpack copies it back. A raw memcpy is not enough for a
type containing slices, maps or pointers, because the payload may outlive the
source frame (return protocol, map value, channel).
That is what makes it safe to place I before M and S: descriptor source is
ordinary Moxie and is rewritten by M and S, so a slice header or map handle
inside interface position is lowered by those stages like any other value.

### 5.2 Whole-link work

1. Collect every interface declaration and every concrete type that implements
   it, including imported types and methods promoted through embedding.
2. Assign concrete-type tags as a deterministic whole-link ordinal (sort by
   canonical type key; 0 reserved for nil). Record, per concrete tag, the set of
   interface ordinals it implements; an assertion to `I` checks membership, not
   just a concrete tag. Write both to `link/tags.txt`.
3. For each interface and method, generate a dispatch function with one arm per
   implementer, calling the concrete method. The arm list is stable under later
   stages because method names and concrete type identities do not change under
   M/S.
4. Generate descriptor source for each type used in an interface: size,
   pointer-bearing fields, copy/relocate function. This source is ordinary
   Moxie, so M/S later rewrite its slice/map fields like any other source.
5. Interface declarations themselves are removed; a reference to an interface
   type becomes `__iface`. Interface method sets become generated dispatch
   prototypes.

### 5.3 Rewrites

| construct | output |
| --- | --- |
| `var x I` / `I` field / `[]I` | `__iface` |
| `I(concrete)` / assignment to `I` | tag + pack |
| `x.M(a)` | `__iface_<I>_M(x, a)` |
| `x.(I)` / `x.(T)` | `if __iface_implements_<I>(x.tag)` or `x.tag == T_tag`, then unpack else panic |
| `x.(T)` comma-ok | same with `ok` |
| `switch x := y.(type)` | integer switch on `y.tag`; each arm unpacks |
| `nil` interface | `__iface{}` with tag 0 |
| `error` | generated `__iface` with `Error() string` dispatch |
| `Stringer` | same; builtin stringers get tags |
| `moxie.Codec` | lowered to a codec handle struct (function pointers) with generated dispatchers; channel codec fields updated |

### 5.4 Ordering caveat, resolved

Putting I before M and S is only valid if I emits no payload layout. The plan
therefore makes every payload operation a descriptor call:

- `__iface_pack(tag, valuePtr)` copies via the descriptor's size/relocation;
- `__iface_unpack(dst, iface)` copies back;
- `__iface_assign(dst, src)` uses the descriptor;
- descriptor source lives in the stage tree and is rewritten by M and S; the
  compiler metadata pass only reports the `.mxh`/layout of the emitted types.

If a future implementation inlines a slice header or map handle into interface
code, the order must become G → M → S → I. That is an explicit decision point,
not an accident.

### 5.5 Edge cases

- typed nil vs nil interface;
- pointer vs value receiver method sets;
- embedded interfaces and promoted methods;
- interface implemented by a generic type after G;
- interface values in maps and slices (later stages see `__iface`);
- interface equality (tag + payload comparison rules);
- interface as a map key (M must hash `__iface` through descriptor);
- `error` wrapping and `errors.Is/As` (dispatch, not reflection);
- runtime `Codec` hook used by channels/select;
- unexported methods and cross-package implementers;
- duplicate method names across interfaces and tag churn.

### 5.6 DoD

- No `interface` keyword or interface type reference remains in the closure.
- Every interface call, assertion and switch is a generated dispatch.
- The runtime/channel codec boundary compiles without an interface type.
- Behaviour matches on interface-heavy fixtures and the stdlib subset.
- Tags are stable across a no-op rebuild and recorded in `link/tags.txt`.
- Descriptor source is rewritten by later stages without special cases.

## 6. Stage M — maps

### 6.1 Feature and target

Removed: `map[K]V` type syntax, map literals, indexing, two-result lookup,
assignment, `delete`, `len`, range, named map types and their methods, maps in
structs/returns/interfaces.

Target: an opaque handle plus generated accessors:

```moxie
type __map struct { h unsafe.Pointer }  // runtime *hashmap
func __map_get_<K>_<V>(m __map, k K) (v V, ok bool)
func __map_set_<K>_<V>(m __map, k K, v V)
func __map_del_<K>_<V>(m __map, k K)
func __map_len(m __map) int32
func __map_iter_<K>_<V>(m __map, it unsafe.Pointer) (k K, v V, ok bool)
```

The runtime already implements the byte-oriented hashmap
(`hashmapMake`, `hashmapSet`, `hashmapGet`, `hashmapLen`, iteration, key
hashing/equality function pointers). M supplies key/value sizes and the
hash/equal functions; it does not introduce a new hashmap.

### 6.2 Plan

1. **M0 — map type registry.** Collect every `map[K]V` instantiation in the
   closure. Canonicalize K/V after G and I. Generate one accessor set per pair,
   in a generated package, with key/value size and hash/equal functions.
2. **M1 — construction and literals.** `map[K]V{}` and `map[K]V{...}` become
   `__map_make_<K>_<V>(hint)` plus sets. An empty literal is a make with hint 0.
3. **M2 — access.** `m[k]`, `v, ok := m[k]`, `m[k] = v`, `delete`, `len`
   become accessor calls. Nil map reads/len/deletes follow the language
   semantics; nil writes panic.
4. **M3 — range.** `for k, v := range m` becomes an iterator loop with the
   runtime iterator. The iteration order remains unspecified; no sorting is
   introduced.
5. **M4 — named map types.** A named map becomes a struct/handle wrapper with
   the same methods; method bodies are rewritten to accessor calls. Receiver
   store-back is preserved.
6. **M5 — keys and values with features.** Keys may be `__iface`, structs,
   pointers, or named types. Use descriptor hash/equal; for `__iface` keys the
   hash/equal call the interface descriptor. Float keys follow the language's
   equality rules.
7. **M6 — boundaries and value ownership.** Maps returned through the
   codec/return protocol are handles, not graphs; the runtime hashmap owns its
   buckets. A map value in an interface has a descriptor; a map key that is an
   interface uses the tag. A setter for a pointer-bearing V must copy through
   the descriptor/relocation path, not raw memcpy, when the map can outlive the
   source frame. Test `map[K]V` where V contains a slice, map, interface or
   pointer, including returning the map from a function.
8. **M7 — metadata/cache.** Write map accessor symbols and sizes to
   `link/symbols.txt`; a key/value change invalidates the accessor and its
   callers.

### 6.3 Edge cases

- map of maps, map of slices, map of interfaces, interface as key;
- pointer keys and identity vs content equality;
- named key types with methods;
- zero-size values, pointer values, struct values with pointers;
- map growth/arena ownership across function boundaries;
- map in a return value (handle relocation);
- map in a channel/element (codec semantics);
- deletion during iteration (runtime semantics);
- deterministic naming for K/V pairs with package-qualified types;
- a map with a type argument that G removed.

### 6.4 DoD

- No `map[` in a type position, no map literal/index/range/delete remains.
- Accessors compile and run; iteration and len behave as before.
- Maps in interfaces/maps/slices work through descriptors/accessors.
- Stdlib map-heavy tests behave identically.
- Accessor symbols are in the link manifest and cached.

## 7. Stage S — slices and strings

### 7.1 Feature and target

Removed: `[]T` type syntax, strings as a distinct surface (they are `[]byte`),
indexing and slicing, `len`/`cap`, `push`/`pop`, `range`, `make`-style
`[]T{:n}`, composite literals, named slice types and methods, `|`
concatenation, slice equality.

Target: one header plus generated accessors:

```moxie
type __slice struct {
    data unsafe.Pointer
    len  uintptr
    cap  uintptr
}
func __slice_at_<T>(s __slice, i int32) *T
func __slice_set_<T>(s __slice, i int32, v T)
func __slice_slice_<T>(s __slice, lo, hi int32) __slice // alloc + copy
func __slice_push_<T>(s __slice, v T) __slice
func __slice_pop_<T>(s __slice, n int32) __slice
func __slice_copy_<T>(dst, src __slice) int32
func __slice_concat_<T>(a, b __slice) __slice
func __new_slice_<T>(n int32) __slice
```

The runtime already has `slicePush`, `sliceConcat`, `sliceCopy`; S supplies
element sizes and the source-level shape.

### 7.2 Plan

1. **S0 — element registry.** Collect every slice/string element type in the
   closure; generate accessors and size constants. `string` and `[]byte` share
   one element type (`byte`); text operations are slice operations.
2. **S1 — type references.** `[]T` becomes `__slice`; a named slice becomes a
   named struct wrapping `__slice` (or a defined `__slice` type) so its methods
   survive. Arrays are not a source type and must not appear; leftover array
   declarations are rewritten as blobs/fields (see the runtime cleanup).
3. **S2 — literals.** `[]T{...}` becomes a generated construction sequence;
   `[]T{:n}` already lowered by `pkg/mxsrc` to `__slicealloc`, then rewritten
   to `__new_slice_<T>(n)`; static byte blobs become compiler data objects or
   `//:linkdata`, never source arrays.
4. **S3 — access.** `s[i]`, `s[i] = v`, `s[a:b]`, `s[a:b:c]`, `len`, `cap`
   become accessor/field operations with the same bounds/panic messages.
   Subslice is a copy; there is no aliasing.
5. **S4 — mutation.** `push`, spread push, `pop`, `resize`, `copy`, `|`
   become accessor/runtime calls. `push` on a linkdata-bound slice must panic
   via the sentinel-cap check, not write external memory.
6. **S5 — range.** Range over a slice/string becomes an index loop with the
   range expression evaluated once. Range over an integer is already an integer
   loop.
7. **S6 — variadics.** A `...T` parameter is a slice in the body and a packing
   operation at the call site. S rewrites the signature to the explicit slice
   representation and each call to the packing sequence, so no variadic syntax
   survives to the C subset. A `...` spread argument is the same packing.
8. **S7 — strings.** String literals become byte blobs with `__slice` headers;
   `==`, `!=`, `<`, concatenation, indexing, slicing, `len` use byte accessors.
   A string constant is one object per occurrence; no interning by content.
9. **S8 — named slices and methods.** Methods keep their bodies with receiver
   `*__slice`/wrapper; preserve pointer/value receiver semantics. `append` does
   not exist; any leftover use is a hard error.
10. **S9 — runtime and boundary.** The runtime has many slices; S must rewrite
   the runtime source too. Static tables, linkdata, mapped buffers, and
   `unsafe.Add` are the only ways to name external memory. `moxie.Codec` and
   descriptor source that carries slices is rewritten by S like any other
   source.
11. **S10 — cache/metadata.** Slice accessor symbols and element sizes go to
    `link/symbols.txt`; element-type changes invalidate the accessor and its
    callers.

### 7.3 Edge cases

- slice of pointers/structs/interfaces/maps;
- zero-length slice with non-nil data;
- nil slice vs empty slice;
- cap growth and abandoned backing in arenas;
- subslice copy vs Go aliasing (must not preserve Go aliasing);
- slice as a map key? (slices are not comparable; string is);
- string mutation and literal identity;
- variadic parameter/call with zero arguments and with spread;
- linkdata/external cap sentinel;
- slice of linkdata; pushing to external memory panics;
- slices in returns and receiver store-back (codec relocation);
- arrays leftover in runtime (`[8]uint8`, `[256]byte`) rewritten as fields/blobs;
- named slice receivers and method sets;
- text constants in generated code (`__blobtext`/`__msgtext`).

### 7.4 DoD

- No `[]` type, slice literal, index, slice expression, range-over-slice,
  `len`/`cap` on a slice, `push`/`pop`, or `|` remains.
- Strings are `__slice`/`__text`; no string type syntax.
- The runtime compiles after S.
- Slice-heavy fixtures and stdlib tests behave identically.
- The output contains no array type; static data is blobs/linkdata.

## 8. Stage D — dispatch (channels, select, spawn)

### 8.1 Feature family

Removed: `chan T` types and literals, `<-` send/receive, `select`, `close`,
`len`/`cap` on channels, `spawn`, the predeclared `shutdown` and `closed`
channels, and the special spawn-return ABI.

This is one stage because they are one mechanism: a channel is the transport,
select is the multiplexer, and spawn is the thread plus its breaker. Splitting
them would leave half a runtime protocol in the source.

### 8.2 Target

Channels become opaque handles and calls into a C-callable runtime library:

```moxie
type __chan struct { h unsafe.Pointer }

func __chan_make(elemSize uintptr, depth int32, copyFn unsafe.Pointer) (c __chan)
func __chan_send(c __chan, value unsafe.Pointer) (ok bool)
func __chan_recv(c __chan, value unsafe.Pointer) (ok bool)
func __chan_close(c __chan)
func __chan_len(c __chan) int32
func __chan_cap(c __chan) int32

type __select_arm struct {
    ch    __chan
    value unsafe.Pointer
    op    int32   // send/recv
    copy  unsafe.Pointer
}
func __chan_select(arms unsafe.Pointer, n int32) (chosen int32)
```

The runtime library is the existing channel/ring implementation, exposed with a
C ABI. It may internally use the arena and codec; D happens before A, so those
still exist. A removes them from *user* code, not from the linked runtime.

Spawn:

```moxie
func __spawn(entry unsafe.Pointer, argFrame unsafe.Pointer, argSize uintptr,
             in __chan, out __chan) (closed __chan)
```

The generated entry trampoline receives the copied argument frame, builds the
target's parameter list, runs the target, and closes the breaker. The runtime
creates the domain thread (pthread) and the channels. `closed` and `shutdown`
become ordinary `__chan` values created by the runtime.

### 8.3 Rewrites

| construct | output |
| --- | --- |
| `chan T{}` / `chan T{:n}` | `__chan_make(sizeof(T), depth, copy_T)` |
| `ch <- v` | `__chan_send(ch, &v)` |
| `v := <-ch` / `v, ok := <-ch` | `__chan_recv(ch, &v)` |
| `select { case ... }` | arm array + `__chan_select` + chosen-arm switch |
| `close(ch)` | `__chan_close(ch)` |
| `len(ch)` / `cap(ch)` | runtime calls |
| `spawn(fn, a, b)` | `__spawn(fn_entry, arg_frame, size, chans...)` |
| `select { case <-shutdown: }` | `shutdown` is a runtime channel handle |
| `closed` return | runtime breaker handle |

The `copy_T` function is generated per element type: raw memcpy for a
pointer-free type, descriptor copy for a pointer-bearing type. This preserves
the existing "extent is the message" fast path, and keeps the codec in the
runtime for the pointer-bearing path.

### 8.4 Constraints and tests

- Channel depth semantics (`chan T{}` is one slot, `:0` rejected) must match.
- Select fairness/order and the losing-arm no-encode rule.
- Spawn value copying, channel sharing, breaker close, shutdown signal.
- Domain-local (intra-thread) and cross-domain channels use the same handle.
- A spawn target may not reach a channel through a package global.
- A channel in an interface/map/slice has already been lowered by I/M/S; D sees
  the container as a struct.

DoD: no `chan`, `<-`, `select`, `spawn`, `close` on channels, `shutdown` or
`closed` remains in user source; the runtime library links; channel/spawn
fixtures behave identically.

## 9. Stage R — methods

### 9.1 Feature

Removed: method declarations (`func (r *T) M(...)`), method calls
(`r.M(...)`), method values (`v := r.M`), method expressions (`T.M`),
promoted methods through embedding, and receiver syntax.

### 9.2 Rewrites

```moxie
func (r *T) M(a A) (x R)   ->   func T_M(r *T, a A) (x R)
r.M(a)                      ->   T_M(r, a)
T.M                         ->   T_M
```

Immediate calls are direct. Promoted methods get generated forwarding wrappers:

```moxie
func Outer_M(o *Outer, a A) R { return Inner_M(&o.inner, a) }
```

Names are package-qualified and collision-checked. Unexported methods keep
package visibility by being static in the flattened output later.

### 9.3 Method values

A bound method value is the hard case. The compiler currently builds `r.M` as a
generated wrapper with `r` as a free variable (`buildMethodValue`), and function
values carry code plus an environment. C function pointers carry no
environment.

R must choose one of:

1. **Explicit pair**: lower the method value to a generated struct
   `__mval{fn unsafe.Pointer; recv unsafe.Pointer}` and rewrite every call
   through a per-signature invoke helper. C can express this, but it is not a
   plain C function pointer.
2. **Restrict**: reject bound method values and method values passed across
   call boundaries; allow only immediate calls. This is a language reduction,
   and must be checked against stdlib usage.
3. **Keep env in base**: do not reach a C function-pointer ABI; this stops the
   C endpoint at a Moxie-like function value.

The plan recommends option 1 for semantics, with option 2 as the fallback if
the explicit pair cannot be made C-subset-clean. Method values are listed as a
release gate, not an afterthought.

### 9.4 Edge cases

- pointer vs value receivers (value receiver on struct is already illegal);
- nil receiver and method call dispatch;
- embedded fields and promoted methods at multiple depths;
- methods on named slice/map types (after S/M they are wrapper structs);
- deferred method calls (U will see plain calls after R);
- method values stored in structs/slices/maps (before S/M) or passed as
  function values;
- name collisions after flattening;
- generic methods are already gone by G.

DoD: no receiver syntax, method declaration, selector method call or method
value remains; all calls are free-function calls or explicit method-value
pairs; behaviour matches.

## 10. Stage T — multiple return values

### 10.1 Feature

Moxie functions can return several named results, and calls can destructure
them. C returns one value. T removes tuple returns.

### 10.2 Target

```moxie
func f(a A) (x X, y Y)   ->   type __ret_f struct { x X; y Y }
                              func f(a A) (r __ret_f)

x, y := f(a)             ->   r := f(a); x := r.x; y := r.y
return x, y              ->   return __ret_f{x: x, y: y}
```

- The result struct is generated per distinct result signature, not per call
  site. A hash over the canonical result types names it.
- Named results become fields; naked `return` becomes `return r`.
- Deferred functions that modify named results require the result variable to
  remain addressable; T runs before U and keeps a named result struct local.
- A function with one result is unchanged.
- A function with zero results is unchanged.
- A function used as a value has a function type with one result; method values
  and call sites are adjusted.
- Multi-value calls in `if`/`for` init or assignment are rewritten to a
  temporary result plus field reads.

### 10.3 C ABI

A single struct return is C-representable. Large structs follow the platform C
ABI (by value or hidden pointer as `cc` decides); T does not invent a second
convention. Exported foreign functions with multiple results are not exported
until wrapped in an explicit result struct by the author; the ABI manifest
records the mapping.

### 10.4 Edge cases

- named results assigned in the body and by `defer`;
- bare `return` in a function with named results;
- tuple result used as a call argument (`g(f())` is not legal Moxie unless
  spread semantics apply; refuse or rewrite explicitly);
- multiple results containing pointers/slices/interfaces/maps (T sees the
  post-S/M/I shapes);
- function values whose signature has multiple results;
- method results (R already converted methods to functions).

DoD: every function has zero or one result; every call destructures one value;
no tuple type remains; behaviour matches.

## 11. Stage U — defer and panic

### 11.1 Feature

Removed: `defer`, `panic`, and any deferred method call. `recover` does not
exist in Moxie, so there is no handler to preserve: panic is death, and deferred
calls do not run on the way out (the project rule). U only has to handle normal
returns.

### 11.2 Defer

A `defer call(args)` is lowered to an explicit cleanup record at the point of
the defer, with arguments and receiver evaluated there, and calls at each normal
return in LIFO order:

```moxie
defer f(a, b)
...
return          ->   __d := __defer_f{a, b}
                     ... body ...
                     __defer_f_run(__d)
                     return
```

- Arguments are evaluated at defer time, not at run time.
- The receiver of a deferred method call is an argument (R has already removed
  methods; U sees the function and receiver argument).
- Defer in a loop allocates a record per iteration; a record is a value in the
  current frame or an explicit list. The semantics is LIFO at function exit.
- Multiple returns each run the same cleanup sequence.
- A panic does not run the cleanup sequence, matching Moxie's rule; `panic`
  itself is a terminal call, not an unwind.
- Deferred closures are already illegal (no captures); only calls and method
  calls remain.

### 11.3 Panic

`panic(msg)` becomes a call to the runtime's terminal panic function:

```moxie
__panic(msg, file, line)
```

which prints and aborts/exits. No unwinding through C. If the base later gains
error returns, panic remains the death path.

### 11.4 DoD

No `defer` or `panic` statement remains; cleanup calls are explicit at every
return; a panic terminates without running deferred calls; defer fixtures
(including multiple defers, loop defers, deferred method calls, named result
mutation) behave identically.

## 12. Stage A — arenas, codec and the C ABI

### 12.1 Feature

Removed from user code: `FnArenaPush`/`FnArenaPop`/`FnArenaPopFree`, the codec
return protocol, `//:reloc` annotations, per-function arena lifetimes, and the
hidden relocation of named results and receiver stores.

The runtime library linked after D may still contain the arena and codec
implementation; A removes the *source-level* dependence on them so the final
compiler and the ABI are C-shaped.

### 12.2 Target

- Functions use the C calling convention: parameters and results by value,
  pointers as pointers.
- A struct containing pointers is returned by value under the C ABI; the caller
  owns its storage. No hidden codec copy.
- Allocation is explicit. With maps/slices/interfaces gone, the remaining
  allocation sites are `__ptralloc`, `new`-like constructs, and runtime helpers
  used by links. They become:
  - `malloc`/`free` from libc, or
  - a small `moxie_alloc`/`moxie_free` pair in the runtime library, or
  - caller-provided storage when an out-parameter form is more appropriate.
  The choice is per allocation site and recorded in the stage manifest; there is
  no hidden arena fallback.
- Exported functions must not allocate behind the caller's back. A function
  that returns a pointer either returns caller-owned storage or documents the
  allocator/free responsibility in the ABI manifest.
- No codec for returns. Channels already use the runtime's copy functions;
  those are runtime internals, not a language-level return protocol.
- Function values are C function pointers, except method values represented by
  R's explicit pair if that option was chosen.

### 12.3 Why A comes after U and T

- U has lowered defer to explicit calls; no cleanup metadata is left for the
  arena to own.
- T has made every function single-result; C ABI is then uniform.
- D has already moved channels/spawn into a runtime library with its own copy
  code; A does not need to preserve language-level codec at call boundaries.

### 12.4 DoD

No arena push/pop, codec encode/decode, relocation annotation or hidden return
copy remains in user source; every function is C-callable; allocation is
explicit; a C caller can call an exported function without linking a Moxie
runtime for the return path (channels/spawn library excluded).

## 13. Stage P — packages to one translation unit

### 13.1 Feature

Removed: package clauses, imports, package-qualified names, per-package symbol
namespaces, and build tags as source selection.

### 13.2 Target

A dependency-ordered concatenation of the closure into one C translation unit,
with C-visible names:

- package path becomes a symbol prefix (`pkg_sub_Func`);
- unexported functions/types become `static` where possible;
- package globals become `_Thread_local` when they must remain thread-local
  (Moxie package variables are thread-local per domain); otherwise a normal
  global only when the language guarantees single-domain use;
- `init` functions become ordered constructor calls in the generated entry;
- imports disappear; use sites are rewritten to prefixed names;
- `//:linkdata`, `//:extern`, `//:linkname`, `//:embed` become C declarations,
  `extern` objects, symbol aliases or generated data;
- duplicate file names are disambiguated by package prefix;
- build tags have already selected the file set; P does not evaluate them.

The package rewriter is deliberately simple: it does not re-typecheck. It uses
the placement and symbol table from earlier stages and emits a manifest of
translation units. If a package is split into several C files, each gets a
generated header; a single-TU mode is the first target.

### 13.3 C headers and ABI

P emits, from the same declaration model:

- `moxie.h`: C prototypes, structs, enums and typedefs for exported
  declarations;
- `moxie_abi.txt`: symbol names, calling convention, ownership/free rules,
  thread-local globals, initialization entry points.

`.mxh` is for Moxie-to-Moxie linking and is not used by the C endpoint.

### 13.4 DoD

The closure becomes one C translation unit plus a header; `cc -std=c11` compiles
it; exported symbols match the header; package-qualified source no longer
exists; init order is preserved.

## 14. The final C subset

### 14.1 Allowed language

The final compiler (or `cc`) sees:

- one or more translation units, functions with zero or one result;
- structs, pointers, fixed-width integers, floats, bool, enums/constants;
- `typedef`/named types, aliases;
- `if`, `for`, integer `switch`, `goto`, labels, `break`/`continue`;
- function pointers (and R's explicit method-value pair if retained);
- `unsafe` operations mapped to C casts/pointer arithmetic;
- extern C calls, linkdata objects, generated data blobs;
- `_Thread_local` where package-variable semantics require it;
- `malloc`/`free` or the documented runtime allocator.

### 14.2 Excluded

No generics, interfaces, maps, slices, strings as a distinct type, methods,
receivers, multiple returns, arenas, codec, channels, select, spawn, defer,
panic, variadics, unions, bitfields, source arrays, or preprocessor macros.
The preprocessor does not count as part of the compiler; P resolves build tags
before C.

This is a **subset of C**, not all of C: no unions, bitfields, source arrays,
variadics or fallthrough switch semantics. Generated data blobs may use a C
array internally as the compiler's static storage form; the source subset has
no array type. A C compiler accepts it; the small front end can reject the
rest.

### 14.3 Two endpoint options

1. **Zero-compiler endpoint (simplest).** P emits C; the build runs `cc`.
   There is no final Moxie compiler. This is the "packages are a source list"
   endpoint.
2. **C-subset compiler.** A small front end parses the subset and emits LLVM or
   C. It is far smaller than cc because the grammar and types are reduced. LLVM
   may stay here; the user's "remove LLVM eventually" is a later project.

The plan treats (1) as the correctness oracle and (2) as the optional compiler
deliverable. Both consume the same P output.

### 14.4 Foreign linking

After A and P, the ABI is C:

- exported function: C prototype, no hidden arena/codec;
- exported struct: C layout, fixed-width fields, explicit padding;
- exported globals: `extern`/`_Thread_local` per the manifest;
- shared/static object: link normally with `cc`/`ld`;
- foreign objects: include `moxie.h` and call the exported subset; a Moxie
  function whose signature is not C-representable is not exported.

## 15. Milestones and effort

| milestone | content | effort |
| --- | --- | --- |
| M0 | staged cache + stage runner + G cross-package | 2–3k lines |
| M1 | G complete (types/methods/placement/recursion) | 3–5k |
| M2 | I (tags/dispatch/descriptors/runtime codec) | 5–8k |
| M3 | M (accessors/literals/range/named maps) | 2–4k |
| M4 | S (accessors/strings/runtime rewrite) | 5–8k |
| M5 | D (channels/select/spawn to runtime library) | 3–6k |
| M6 | R (methods, method values, promotion) | 3–5k |
| M7 | T (tuple returns to result structs) | 1–2k |
| M8 | U (defer/panic lowering) | 1–3k |
| M9 | A (arena/codec removal, C ABI, allocation) | 3–6k |
| M10 | P (package flatten, headers, init order) | 2–4k |
| M11 | C-subset front end (optional) | 5–10k |

Budget gate for every stage: peak RSS of the stage process on the largest
package in the closure ≤ 128 MB, excluding external LLVM tools. If a stage
cannot meet it, the plan phase is retaining too much (usually a whole-program
type graph), not the source edit itself.

Abandon points:

- if the staged compiler cannot regenerate metadata for a stage output without
  the feature machinery, that stage is not source-only; stop and redesign;
- if interface descriptors require inlined slice/map layout, reorder I after
  S/M;
- if method values cannot be made C-subset-clean, either accept the explicit
  pair as part of the subset or drop bound method values (a language decision);
- if package globals cannot be made thread-local in C, P must emit a TLS
  runtime wrapper rather than a plain global;
- if the C ABI cannot express an exported signature, do not export it; wrap it
  in an explicit C struct/out-parameter API.

## 16. Verification matrix

For every stage:

- **Syntax gate**: output parses; no feature keyword/type in a declaration or
  use position.
- **Build gate**: staged compiler builds the closure from the stage tree.
- **Behaviour gate**: fixture binaries and stdlib subset produce identical
  output/exit codes.
- **Runtime gate**: runtime source rewritten and the compiled runtime links;
  channels/spawn still work where in scope.
- **Cache gate**: cold run, warm hit, single-package change, dependency change,
  tool-version change.
- **Determinism gate**: two cold runs byte-identical source; names/tags sorted.
- **Memory gate**: stage peak RSS within its declared budget for a package
  closure.
- **C gate** (from A onward): the P output compiles with `cc -std=c11`; exported
  symbols match the header; a C fixture links and calls them.

## 17. Open decisions

1. **I ordering.** Keep I before M/S only with descriptor-mediated payloads;
   otherwise G → M → S → I.
2. **Method values.** Explicit `__mval{fn,recv}` pair, or restrict bound method
   values. This decides whether the base has C function pointers only.
3. **C subset boundary.** Which C constructs the small front end accepts:
   `goto` and `_Thread_local` are the two that most affect the grammar.
4. **Allocator.** libc `malloc`/`free` vs a small runtime allocator; exported
   functions must not hide allocation.
5. **TLS.** `_Thread_local` package globals vs an explicit TLS runtime table;
   Moxie package variables are thread-local.
6. **Channels runtime.** D lowers to a C-callable runtime library; decide
   whether that library is linked statically or shipped as a shared object.
7. **Panic.** Terminal abort/exit only; no unwinding. Confirm the final subset
   keeps `panic` as a runtime call, not a language builtin.
8. **Zero-compiler vs C-subset compiler.** If `cc` is acceptable, M11 is not
   needed; if a compiler is required, the C subset is the grammar.
9. **Arena remnants.** A removes user-source arena/codec, but the runtime
   library may retain them internally for channels; document the boundary.

## 18. Immediate next work

1. **G7 is done.** Per-package reuse is keyed on source hash, dependency hash
   and the placed-instance symbol list; the reused count is the measurement.
2. **Close the compiler-side G gaps.** Mirror `-gen-manifest` into the legacy
   compiler (wood law), and add the `-staged` metadata pass so `meta/` is the
   checker's answer for the emitted source rather than a copied cache entry.
   These are compiler features, not rewriter features, and are the reason G6 is
   still partial.
3. **Caller placement decision.** Keep the fail-loud refusal for a caller-local
   cross-package type argument. The refusal is correct today; caller/bridge
   placement is deferred until after I, because a caller-placed instance must
   rename or bridge the declaring package's unexported symbols and that is a
   whole-link visibility problem, not a local substitution.
4. **Start I**, with the descriptor rules in §5.4 as its first design gate.
5. Keep D/R/T/U/A/P as separate plans once I/M/S are green; do not start the C
   endpoint until A's allocation/ABI policy is settled.
