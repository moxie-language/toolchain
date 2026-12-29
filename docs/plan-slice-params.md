# Slice parameters live in the caller

Status: design agreed, not implemented. This is the plan, with the gates that decide
whether each stage is done.

## The rule

A slice parameter is a reference to the caller's header. Everything the callee does to
it - `push`, `pop`, `resize`, a plain assignment - is visible to the caller after the
call returns, without a `*[]T` at the call site and without wrapping the slice in a
struct.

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

Transparent wrap. Go's collector keeps the grown array alive, so the only work is the
parameter convention:

- a parameter of slice type is emitted as a pointer to the slice;
- every use in the body dereferences it: `len(s)` becomes `len(*s)`, `s[i]` becomes
  `(*s)[i]`, `push(s, v)` becomes `*s = Push(*s, v)`;
- every call site to an **emitted** function passes the address of the argument;
- native shims are excluded: `moxierun.Push` and friends keep their Go signatures, and
  a call into one dereferences at the call site;
- function value types map the same way, so a value stored in a variable of type
  `func(dst, src string) string` has the same ABI as the function it was assigned from.

## stage4

The caller's arena owns the slab. A `push` inside the callee allocates from the
**caller's** arena - the callee needs the arena handle, which is what passing the
header by pointer gives it - and the caller compacts it later as it compacts anything
else it owns. No relocation at return is required, because nothing was allocated in the
callee that outlives it.

This is the half that cannot be faked: if the backing came from the callee's frame,
the value would have to travel through the codec at return, which is a different
mechanism with a different cost.

## Found in the first two attempts

Both attempts were reverted; the tree builds and the fixtures pass as before.

**Addressability.** `f(lit)` has to become `f(&t)` with a temporary, because Go forbids taking
the address of a literal or a call result. That is solvable - the second attempt hoisted
temporaries per statement and the simple case compiled and ran - but it makes the pass a
statement-list rewrite, not a type rewrite.

**Type information on synthesised nodes.** This is the wall. The emitter is type-directed
everywhere: a map index converts its key to `string`, a comparison converts `len` to `int32`, a
`fmt` argument gets wrapped in a Stringer. Those decisions read `info.TypeOf(node)`, and a node the
pass synthesised - `(*m)`, `&x`, a temporary's ident - has no entry there, so the conversion is
skipped and the emitted Go is wrong:

	main.mx:7: cannot use moxierun.Lit("a") ([]byte) as string value in map index

The slice/map-parameter change therefore requires either (a) an annotation on every synthesised
node carrying the type it stands for, which every type-directed pass then consults, or (b) doing
the conversion passes before the reference rewrite and freezing their decisions into the tree.
(b) is smaller and is the recommended route: the conversion passes already run after the walk, so
the order becomes conversions first, reference rewrite last, and a final build to confirm nothing
downstream re-reads a type.

## Gates

1. `tests/features/push/storeback` is rewritten to assert the opposite of what it
   asserts today: a callee's `push` changes the caller's length and capacity.
2. A fixture with a slice parameter passed through a function value, to prove the ABI
   is in the type and not in the body.
3. A fixture where the callee grows past capacity, proving the new array survives the
   return.
4. `mxtogo build` of the whole tree, then the bootstrap: stage4 built by legacy, legacy
   built by stage4, same output.
5. The 110-file formatter sweep and the feature fixtures unchanged, because this is an
   emitter change and nothing in the source language moved.

## Not in scope

- Arrays: eliminated from the language.
- Map parameters: a map is already a pointer to shared structure; a reassignment is
  not visible and this rule does not change that.
- Struct parameters: still value copies. A struct holding a slice copies the header,
  which is a separate decision and is not needed to make `push` on a slice parameter
  work.
