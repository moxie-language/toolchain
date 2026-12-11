# Type rules

Status: **implemented and enforced**. Every rule here is a compile error in both
compilers. The language reference is [language.md](language.md); conventions
rather than errors are in [style.md](style.md) and [memory.md](memory.md).

These are **not restrictions**. A restriction is a feature the compiler declines
to implement; every rule below is a consequence of the type system or of the
memory model, and each one states the invariant it protects. Where a Go construct
is absent, it is *undefined* rather than policed - `int` is not a keyword with a
warning, it is a name that resolves to nothing, so a program may declare its own
`int` type.

The plan that audited this file against that distinction is
[plan-non-nano-features.md](plan-non-nano-features.md) §9: of the 23 rows it
originally called "feature removals", 20 are rules stated here on purpose, 2 were
implemented (`pop`'s value form, `init()` in package main), and 1 needed no work.

---

## 1. One text type, explicit widths

**Invariant: text has one representation, so every function that takes text can
take either spelling, and no width is guessed from the target.**

| Go | Moxie | note |
|---|---|---|
| `string` | `string = []byte` | one type, one 3-word layout, mutable |
| `[]byte` | same type | the spelling chosen by intent |
| `int` | `int32` | `len()`/`cap()` return `int32` on every target |
| `uint` | `uint32` | |
| `complex64`, `complex128` | removed | |
| `any`, `interface{}` | removed | an interface must name at least one method |
| arrays `[N]T` | removed | not a type: write `name []T = []T{:len:cap}` - see language.md §Array Types |
| `uintptr` | kept | the pointer-sized integer for `unsafe.Pointer` arithmetic |

## 2. One way to mutate a slice, one way to start a thread

**Invariant: a slice grows through one call, and concurrency happens only where a
domain is created. A second spelling would be a second implementation to keep
correct.**

| removed | replacement |
|---|---|
| `append(s, v...)` | `push(s, v...)` |
| `make(T, ...)` | literal syntax: `[]T{:n}`, `[]T{:n:c}`, `chan T{}`, `chan T{:N}`, `map[K]V{}` |
| `new(T)` | `&T{}`, or `var x T; p := &x` |
| `complex`, `real`, `imag` | not available |
| `go f()` | a domain is a thread: `spawn` starts one, channels connect them |
| `fallthrough` | comma-separated case expressions, or a shared function |
| `recover` | not available - a panic is death and deferred calls do not run |
| `s + t` on text | `s \| t` - text is a slice, and `\|` concatenates slices |
| `import "strings"` | use `bytes` (string=[]byte) |
| `import "reflect"` | removed with the empty interface |
| `import "sync"` | removed; a domain is one thread |

`push`, `resize` and `put` are **statements**; `pop` is a **function** that
returns the element it removes and shortens the slice by one. `pop(s, elems...)`
removes `len(elems)` elements and returns nothing.

## 3. A subslice is a copy

**Invariant: there is no aliasing.** Two names never share storage, so a write
through one is never visible through the other. That is what lets the compiler
reason about a function's frame without escape analysis.

- `push(s, ...)` grows: lazy-init to `max(n,4)` on a nil slice, doubling past
  capacity. It does not panic on overflow. There is no capacity guard to write
  and no growth helper to call (`mxutil.Ensure`/`Reserve` are legacy and being
  deleted).
- Presize with `[]T{:n}` and write through a cursor when the size is known.
- `s[a:b]` **copies**, so `copy(x[a:b], y)` and `x[a:b][i] = v` are compile
  errors, and a callee that writes through a subslice argument writes to a copy.
- A **slice cannot be a map key**: the map would store the header while `==`
  compares content, so `m[k2]` and `k == k2` would disagree. `func` and `map`
  keys are refused for the same reason go/types refuses them (no `==` at all).
  All three report `invalid map key type <T>`.
- Slices with comparable elements compare with `==`/`!=`.
- A `//:linkdata` slice has foreign capacity: push/pop/resize panic rather than
  write past the external symbol.

## 4. Authority is a parameter, and a closure has no environment

**Invariant: nothing reaches the outside world except through a declared
boundary, and a function value carries a code pointer and nothing else.**

- No ambient clock, filesystem, network, environment, entropy and no global
  registry: authority is a parameter (A3, L31-L39). `//:linkdata` and the hosted
  runtime are the declared boundary.
- Package-scoped variables are immutable outside `init()`. Every domain gets its
  own copy, so a write after `init()` would make one declaration mean two
  different things depending on who reads it.
- A closure does not capture. A nested function must receive what it needs as
  parameters or as a sovereign receiver. A bound method value (`f := x.M`) is
  refused for the same reason: it would have to carry its receiver in an
  environment.

## 5. Values are copied, channels are shared

**Invariant: the only state two domains share is a channel handle.** A send
copies a value; nothing else crosses.

- `chan T{}` is **one slot**, not an unbuffered channel. There is no unbuffered
  channel: one thread could never rendezvous with itself. `chan T{:0}` is a
  compile error naming that reason.
- `chan T{:N}` is N outstanding messages; `chan T{:N:bytes}` states the frame
  budget, which overrides the `cap:"..."` walk.
- A spawn target's single result must be named `closed` and be of type
  `chan struct{}`. That name and type together are what make a function a
  target.
- Spawn arguments are **copied**, frozen at the call; channels are shared
  handles. There is no move semantics.
- The codec route is chosen from the element type: pointer-free elements travel
  as their own bytes, a type with a custom codec uses it, anything else uses the
  structural codec. A raw `int32` or `bool` element is legal - `moxie.Codec`
  wrappers are a convenience, not a requirement (see
  `src/net/http/chanpool.mx`, whose spawn targets take `chan int32`).
- **A type carrying `unsafe.Pointer` cannot cross a domain boundary.** A channel
  element, an edge endpoint and a spawn value parameter are refused when the
  type carries an `unsafe.Pointer` anywhere the codec will reach - a struct
  field, a slice or array element, a pointer's target:

  ```
  channel element type main.Msg carries raw.unsafe.Pointer: unsafe.Pointer cannot
  cross a domain boundary - the codec copies the address and never follows it, so
  the receiver would alias this sender's arena; send the data the message needs,
  not an address
  ```

  The rule is **opacity, not pointerhood**: a typed `*T` names what it points at,
  so the structural codec follows it and relocates the pointee, and a `*T` (or a
  `[]*T`, or a struct holding one) crosses as a copy. `unsafe.Pointer` is the one
  pointer whose extent the codec cannot know, so it is the one that cannot cross.

  The criterion is **opacity, not boundability**: eight bytes are perfectly
  boundable, which is why the frame budget accepted the element before this rule
  existed. But the codec copies the address and never follows it, so the
  receiver would hold a pointer into the sender's arena. Inside one domain the
  same pointer is fine - returning it from an accessor, casting it under a tag,
  holding it in a field - and that is not a rule against it. **The rule has no
  exemption list**: it is checked on every channel, edge and spawn in every
  package, the runtime included.

## 6. Where the rules stop

`runtime/*`, `internal/*` and `unsafe` are exempt from the rules above: they
implement the primitives. Everything else, user code and converted stdlib alike,
is subject to the full set. `reflect` is **not** an exemption - it is removed
from the language; `src/internal/reflectlite` is internal runtime support, not a
user-facing package.
