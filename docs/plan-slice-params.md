# Slice parameters live in the caller

Status: the mxtogo half is implemented and measured, text included, and `docs/language.md`,
`CLAUDE.md`, `docs/memory.md` and R292 state the rule. The stage4 half is not on
`dev`, and the remaining work is stated below with the measurement that decides
it.

## The rule

A slice or map parameter is a reference to the caller's header. Everything the callee
does to it - `push`, `pop`, `resize`, a plain assignment - is visible to the caller
after the call returns, without a `*[]T` at the call site and without wrapping the
slice in a struct.

The map case is the same rule with a smaller effect: a map is shared structure already,
so a key written inside the callee was always visible; what the pointer adds is that
`m = other` in the callee now rebinds the caller's variable too.

The two halves of that:

1. **The header.** The callee must write through the caller's storage, so a slice
   parameter is passed by pointer.
2. **The backing array.** A `push` that grows the slice allocates a new array, and it
   must belong to the caller, or it dies with the callee's frame.

Both halves are needed. A pointer to the header alone would hand the caller a pointer
into a released arena; a caller-allocated backing alone leaves the caller's length and
capacity unchanged.

## Why it is a type-level rule

A function value of type `func(dst, src string) string` has one ABI. If "is `dst`
mutable" were inferred from a body, two functions satisfying the same type could
disagree about whether the parameter arrives as a pointer. So the rule must be visible
in the type, and the cheapest sound form is uniform: **every slice parameter is
passed by pointer**, no analysis and no new syntax.

The rejected alternative is a marker (`func f(mut s []byte)`), which costs a syntax
change and a migration of every signature that wants it, and buys back the store-back
for parameters the callee never mutates.

## mxtogo

Done, in `legacy/mxtogo/refparams.go`, and it runs after every type-directed pass
because it synthesises nodes the checker never saw. `mxtogo build` of the whole tree
(`_mxc_stage4`, `cmd/moxiefmt`, the stdlib) links with the convention below.

- A parameter whose type is a slice or a map is emitted as a pointer to it, everywhere
  the type appears: declarations, method signatures, interface methods, function types,
  function literals.
- Every use in the body dereferences it: `len(s)` becomes `len((*s))`, `s[i]` becomes
  `(*s)[i]`, and the statement rewrite has already turned `push(s, v)` into
  `s = push(s, v)`, which becomes `(*s) = push((*s), v)`.
- Every call to **emitted** Moxie code passes the address of the argument. A
  non-addressable argument (a literal, a call result, a map index, an untyped nil) gets
  a typed temporary, so the callee still has a header it can grow.
- A pointer argument that is already a pointer (`(*x)`, from this pass or from a
  source-level `*p`) passes the pointer, not its address.
- Native shims are excluded: `moxierun.Push` and friends keep Go's value signatures, so
  a call into one gets the dereferenced value. So is a declaration the host provides
  (no Moxie body, `//export`, `//go:wasmimport`).
- A named slice or map type and its underlying are one type in Moxie and two in Go, so
  the pointer is converted where they differ: `(*[][]byte)(&chunks)` for
  `type chunkList [][]byte`.

Three exclusions, each for a stated reason:

**Text.** `string` and `[]byte` stay value copies. They are one type here, and the Go
side declares `io.Writer.Write(p []byte)`, `io.Reader.Read(p []byte)` and `os.File`'s
methods with a value parameter. A Moxie `io.Writer` whose method took `*[]byte` would
no longer accept an `*os.File`, and Go's interfaces for text are the boundary we do not
own. Both spellings stay values so one function type cannot have two ABIs.

**Variadic.** `xs ...T` has no caller variable to write back to - the call materialises
the slice - so it stays a value.

**Generic functions.** A function with its own type parameters keeps value parameters.
`S ~[]E` is a legitimate parameter type, and Go cannot convert `*S` to `*[]E`: one ABI
at the declaration and another at an instantiated call site does not compile. Methods
of a generic type are not affected, because instantiation substitutes the receiver's
type parameters in both the declaration and the call.

### The sites that are not the emitter's own rewrite

Three places write Go by hand and call into Moxie code, so the emitter's argument
pass never sees them. All three had to be changed with the convention, and each
is now covered by a case:

- `writeTestRunner` generates the test main, which calls `testing.Main`, so the
  table is passed by address (`testing.Main(&tests)`).
- `writeEntryFile` generates one entry per spawn target. A target with a slice
  parameter takes a header of its own: the value is bound as its declared type
  and the address is passed, because a domain start frame has no caller variable
  (`tests/mxtogo/cases/spawn_slice_ref`). A source-level `*[]T` parameter is a
  pointer, not a reference parameter, and is bound as one.
- The select lowering replaces the statement wholesale; it needed no change
  because it never passes a slice to Moxie code.

That spawn case also caught a bug in the pass itself: a function literal's body
was rewritten while the enclosing expression's pending-temporary list was live,
so a temporary inside the literal was emitted twice - once in the literal and
once before the statement holding it, which is an unused variable. The list is
saved across the descent now.

### The rule this creates for authors

An assignment to a slice parameter is a store to the caller's header. A callee that
wants a local view must say so:

	mylist := resize(list, n + 1)   // a local header
	mylist[n] = maxNode()

`src/compress/flate/huffman_code.mx` did the first of those as `list = resize(...)` and
the caller's list then carried the sentinel node, which was a panic in `gzip`
(`tests/mxtogo/cases/stdlib_text`). That is the migration rule, not a bug in the
compiler.

## stage4

The caller's arena owns the slab. A `push` inside the callee allocates from the
**caller's** arena - the callee needs the arena handle, which is what passing the
header by pointer gives it - and the caller compacts it later as it compacts anything
else it owns. No relocation at return is required, because nothing was allocated in the
callee that outlives it.

This is the half that cannot be faked: if the backing came from the callee's frame,
the value would have to travel through the codec at return, which is a different
mechanism with a different cost.

## Gates

1. **Done, mxtogo only.** `tests/mxtogo/cases/refparam` asserts a callee's `push`
   changes the caller's length and capacity (`param 1 4`).
2. **Done.** Same case: a `Filler` function value and a named function agree, so the
   ABI is in the type and not in the body (`funcval 2 2`).
3. **Done.** Same case: nine pushes from a zero-capacity slice leave the caller with
   `grow 9 16 8` - the new backing survives the return.
4. **Half.** `mxtogo build` of `_mxc_stage4` and `cmd/moxiefmt` links, and the compiler
   that results runs (`version`). The bootstrap does not pass, for a reason that is not
   this change: a stage4 self-build crashes in `llvmTypeInner` while emitting `io/fs`
   (`fn=Lstat`), and it reproduces with `refParams` disabled entirely, so it is a stage4
   defect that predates the convention. It has to be fixed before gate 4 can be read at
   all, and stage4's memory model is also being rebuilt, so stage4 builds are not a
   measurement until that is done.
5. **Done.** 110 files formatted twice, byte-identical, no crash. The whole mxtogo suite
   passes: 99 cases across `cases/` and `features/` (slices, maps, interfaces,
   generics, push/pop/resize, spawn, select, stdlib text/io/digest). Real package tests
   run through the transpiler too: `src/internal/bytealg` 1/1, `src/crypto/siphash` 7/7,
   `src/x/crypto/blake2b` 6/6, `src/x/crypto/argon2` 3/3. The two boundaries of the rule
   have their own cases: an interface method's slice parameter
   (`tests/mxtogo/cases/refparam_iface`, `iface 1 5`) and a generic function's, which
   stays a value copy (`tests/features/push/generic_param`, `generic 0`). A method
   value, a method expression and a function-typed field agree too
   (`tests/mxtogo/cases/refparam_methods`). A method of a generic TYPE is a
   reference parameter even though a generic function's is not: its parameter is
   `[]E`, not a bare type parameter, and instantiation substitutes the receiver's
   type argument on both sides (`refparam_generic_method`, `genericmethod 1 1`).
6. **The two shared fixtures diverge on purpose.** `tests/features/push/storeback` and
   `push/closure` assert the old copy rule, because that is what stage4 still does. The
   transpiler reads `expect.mxtogo` beside them instead (documented in
   `tests/mxtogo/run.sh`), and both files and the mechanism are deleted when stage4
   lands and the shared expectation is flipped.

## stage4: what the mechanism needs

Not on dev. A prototype is committed on branch `stage4-refparams-wip` and it
settles the question this section used to leave open:

- The mechanism is the pointer, and the caller's arena comes from the function
  stack, not from an extra argument. A reference parameter arrives as a pointer
  and the builder binds the parameter variable's address to it, which is the
  shape a named-slice receiver already has. `push` on such a parameter allocates
  with `runtime.slicePushParent`, which uses `parentArena()` - the arena one
  frame down the function stack, which is the caller's frame - so the grown
  backing outlives the call and dies when the caller returns.
- Every other store into a reference parameter goes through
  `runtime.sliceRefStore`: the backing keeps its identity when it belongs to an
  older frame, and is copied into the caller's arena when this frame allocated
  it. Without this, `s = s | x` inside a callee would store a header pointing at
  a freed arena.
- A map this frame built cannot be stored into a map parameter: its buckets live
  in this frame's arena, and cloning a map into another arena needs the arena
  threaded through `hashmapAlloc` and the `bufs` slice. `runtime.mapRefStore`
  refuses it with a named panic rather than leaving a dangling map.
- `select` was the one hand-emitted runtime call with non-text slice parameters
  (`chanSelect(recvbuf, states, ops)`); it passes the addresses now.

Two paths the prototype has not been read against, both of them places where an
argument is captured rather than passed:

- **`defer`.** A deferred call evaluates its arguments at defer time, so for a
  reference parameter it has to capture the ADDRESS and not a copy of the header.
  mxtogo does, and the behaviour is pinned by `tests/mxtogo/cases/refparam_defer`
  (`before 1`, then `deferred 2 9`). Stage4's defer machinery stores argument
  values; whether it is reached through the same argument path as a direct call
  has not been checked.
- **The relocation is shallow.** `sliceRefStore` copies the backing array, so an
  element that is itself a pointer into the callee's frame still dangles
  afterwards. That is the same thing the language already forbids - never hand
  the caller a pointer into your own frame - so the helper is not a new hole, but
  it is not a deep relocation either, and the plan's "no relocation at return"
  claim is about the header and the slab, not about an element graph.

Measured on single-package programs: callee push visible (`param 1 4`), growth
past capacity (`grow 9 16 8`), function-value ABI (`funcval 2 2`), map write
(`map 7`), literal argument (`literal 3`), concatenation and reslice stored into
a parameter, and `tests/mxtogo/cases/refparam` producing the same output under
this compiler as under mxtogo.

What is missing is a gate, not a mechanism. The tree-wide feature suite and the
bootstrap are stage4 builds, and stage4's memory model is being rebuilt: the
operator's call is that stage4 builds are not a valid measurement until it
works. The prototype therefore stays on its branch and the shared fixtures stay
flipped there, while `dev` keeps the mxtogo half alone.

Two things to know before it lands: the `fnStack` parent is the caller's frame by
construction, so a chain `f -> g -> h` that grows a parameter of `f` peels one
arena per level (correct, just copied at each hop); and a reference parameter
also lets a callee write a package-level slice that was passed in, which the
"package variables are immutable outside init()" rule does not catch.

## Tree fixes this needed

The loader reports a short variable declaration that reassigns a name per name, and
stage4 was already carrying ten sites that the earlier filter had hidden: a dead
`return` in `main.mx`, duplicate declarations in `ir_emit.mx`, `ir_iter.mx`,
`ir_typecheck.mx`, `compile_exports.mx` and `ssa_builder.mx`. Two of the `ssa_builder.mx`
sites were load-bearing side effects, not duplicates (`rangeScope = fb.enterBlock()`,
`samePackage = ...`), and they are assignments now. `tests/mxtogo/cases/stdlib_text`'s
expected float lines were stale against both the old and the new binary and were updated.

## The package-variable check

A package variable is immutable outside `init()`, and a reference parameter lets a
callee rebind one. The check is whole-program, because the write is a call away:
`legacy/mxtogo/globalrefs.go` computes, for every emitted function, which of its
parameters it writes - an assignment, an inc/dec, a slice mutator on it, a method
called on it, or a call that carries it into a parameter that is written - and
then reports every call that hands a package variable to a written parameter.

Measured:

    package variable gs is written through a reference parameter of add, outside init
    package variable gs is written through a reference parameter of outer, outside init

The second is the transitive case (`outer(s) { inner(s) }`, `inner` pushes), and the
read-only case is silent: `to(UpperCase, r, _caseRangesTable)` in
`src/unicode/letter.mx` is not reported, which is what a type-level rule could not
do. It is a header analysis - an element store (`s[i] = v`) does not rebind the
caller's variable and stays legal, as the language already had it.

It also closes the doc comment that said the check could not be cheap: a
parameter-write set per function plus a walk over the call graph, exactly as the
subslice note in `CLAUDE.md` describes the shape. Stage4 needs the same pass; it
has the whole program at emit time too, so this is a check to mirror, not to
invent.

## Parameter writes in the tree

`refParams` reports none by default; the seven sites a diagnostic found are all
intentional store-backs (`names = push(names, ...)` in `src/syscall/dirent.mx`,
`list = p.appendGroup(list, ...)` in `pkg/syntax/parse_decl.mx`, three in
`_mxc_stage4/ssa_builder.mx`, one in `_mxc_stage4/main.mx`, plus the flate site fixed
above). That is the list to re-check when stage4 lands.

## Not in scope

- Arrays: eliminated from the language.
- Interface-typed parameters and pointers to slices: not reference parameters, so a
  `*[]T` parameter keeps its meaning and is left alone.
- Struct parameters: still value copies. A struct holding a slice copies the header,
  which is a separate decision and is not needed to make `push` on a slice parameter
  work.
