# The trusted base

What the compiler and the runtime stand on, and how it is audited. This page is
the whole audit surface; if something is not on it, it is ordinary code built on
it.

## The four fundaments

1. **The compiler** - `_mxc_stage4`, written in nano-Moxie. It must be clean of
   the constructs the core removes, because it is also the thing that decides
   what "clean" means.
2. **The runtime** - `src/runtime`, Moxie source as well. A feature can only be
   pruned from the core when both the compiler *and* the runtime are clean of
   it; otherwise the compiler keeps the feature alive solely to compile the
   runtime, and the burn-down stalls at the last package that still needs it.
   The census therefore reports three rows - `compiler`, `runtime`, `closure` -
   so the runtime's cleanliness is visible on its own.
3. **`unsafe`** - a declarations-only package. There is no implementation of it
   in Moxie to write: the compiler supplies the semantics, as Go does. It is
   the static layout machine - size, alignment, offset, address arithmetic,
   cast. It is *specified and counted*, not refactored.
4. **The syscalls** - `src/syscall` and the host ABI behind it (`mmap`, `futex`,
   `read`, `write`, the clock). Irreducible: this is where the program meets the
   kernel.

`runtime` is the dynamic machine - arenas, scheduler, channels, codec. `unsafe`
is the static one. Those are the two layers below the language, and everything
else is built on them.

## `unsafe` is a role, not a location

`unsafe` and `runtime` are **not forbidden**, in the stdlib or in user code. The
audit is not a permission list; it is the set of units that *implement* an
erased abstraction:

- a safe `Map` API can sit on an unsafe hashmap;
- a safe interface can sit on a compiler-generated itab;
- a safe channel can sit on an unsafe scheduler;
- a safe slice can sit on an unsafe header.

The escape hatch belongs to the **implementation** of an erased abstraction,
never to its use. So a stdlib package that *is* a feature implementation (a map,
a codec, an interface registry) belongs on the list; a stdlib package that
merely *uses* those features is ordinary code and does not. Same language,
different role.

`scripts/unsafe-units.txt` is the list, one line per unit saying what the escape
hatch implements there. Measured 2026-11-23 at `9bec84c7`, closure 41 packages /
370 files: **12 units, 1,842 sites**, and **180 sites in ordinary code** across
9 packages - reported, never gated.

## The gate is the three mechanisms, not the count

`unsafe` and `runtime` are permissible anywhere. What is refused is a *use that
circumvents* isolation, declaration or closure - and that cannot be decided by
where the call is, only by what it does. The three mechanisms that implement the
axioms are the enforcement:

1. **Tag.** A cast is justified by the tag just checked. `unsafe.Pointer` is
   cast to `*T` only in an accessor that has verified the kind
   (`scripts/ssa_union_gate.sh` rule 5).
2. **Arena.** A pointer must name an arena whose lifetime outlives the use:
   returning it, storing it into a receiver, sending it. That is the
   frame-escape class, caught by the allocator and the return protocol.
3. **Boundary.** A type that carries an `unsafe.Pointer` - or any pointer the
   codec treats as opaque - is refused where it would cross a domain boundary:
   a channel element, a spawn value parameter, an export. The codec copies the
   address and never follows it, so the receiver would alias the sender's
   arena. Inside one domain that is exactly the behaviour the tagged-union IR
   needs; across domains it is the isolation axiom broken by the escape hatch
   itself. The acceptance test is the instruction case: returning
   `unsafe.Pointer` from an accessor is correct in the builder's domain, and
   sending that instruction over a channel must fail to compile.

The census count is the narrative, not the gate: `scripts/census.sh` lists the
audit surface as `sites / recorded`, marks a rise as a design event worth
reading, and reports ordinary code without judging it.

## The numbers

At tree `9bec84c7`, compiler `c1d85be2b2a1`:

| row | constructs | unsafe | runtime refs |
| --- | --- | ---: | ---: |
| compiler | 354 (0 tparam / 1 iface / 351 map / 2 array) | 223 | 376 |
| runtime | 69 (0 / 3 / 0 / 66) | 1,161 | 2 |
| closure | 576 (0 / 68 / 396 / 112) | 2,022 | 422 |

The runtime's own row is the point: it is **not** clean yet - 3 interfaces and
66 fixed arrays, which are the ABI layout that M5 retires - and its 1,161
`unsafe` sites are the largest single block of the audit surface. Rewriting the
runtime in nano-Moxie is therefore part of the burn-down, not a prerequisite
that is already finished.
