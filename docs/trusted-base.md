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

## The gate

```
scripts/census.sh -trusted
```

- reports each listed unit as `sites / ceiling`;
- fails when a **listed** unit rises above its ceiling - the message says to
  raise the ceiling in that commit and say why, because a rise is a decision,
  not a refactor;
- a fall is always allowed, and the ceiling is lowered with it;
- reports ordinary code with its count and does not gate it;
- adding a line is how a new implementation unit is justified.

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
