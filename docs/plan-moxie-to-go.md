# Moxie to Go: specification audit and transpiler plan

Status: **plan**. Nothing in the transpiler exists yet. This document is the
input contract, the audit of the written specification, and the build order.

The goal is a Go program that reads a Moxie module and emits a Go module that
builds and runs with the same observable behaviour. It is a source-to-source
compiler, not a Moxie compiler backend: the front end already rewrites Moxie
syntax into Go-shaped syntax and type-checks it, so the work is the mapping of
semantics and builtins, not lexing or parsing.

Two corrections to the premise, both load-bearing:

1. **The rewrites are 1:1 only after the type information is applied.** Text is
   `[]byte`, untyped integers are `int32`, `len`/`cap` are `int32`, `|` is
   concatenation or bitwise OR by operand type, and `push` has an implicit
   store-back. A token-level preprocessor cannot do these; a type-directed
   emitter can. `go/types` is the tool that makes the mapping mechanical.
2. **The actor library is not needed for the messaging part.** `spawn` maps to a
   goroutine and a breaker, and Moxie channels map to buffered Go channels. The
   actor library's `Lifecycle` is the same shape as `closed`, but depending on it
   adds a module and buys nothing the generated code does not already have. It
   is listed as an optional implementation of the breaker in section 4.4, not as
   the substrate.

---

## Implementation status (2026-12-21)

M0, M1 and most of M2 are in the tree. The tool is
`legacy/cmd/mxtogo`; the runtime is `legacy/mxtogo/runtime/runtime.go`; the
fixture harness is `tests/mxtogo/run.sh`.

| area | state |
|---|---|
| front end | reuses `loader.Load` and `prog.Parse()`; needs the patched GOROOT |
| core emitter | types, functions, methods, structs, control flow, text, aggregates, `len`/`cap`, `push`/`put`/`pop`/`resize`, concat, slice equality, panic, print |
| maps | Go maps with string keys for text; runtime Map only for keys Go cannot use; deterministic range, delete, clone on channel send |
| concurrency | `spawn` targets and breakers, channels, `Edge`/`Sender`/`Receiver`, ordered select probes, nil-receiver diagnostics |
| defaults and returns | inferred `int` becomes `int32`; multi-result returns clone each result; `String`/`Error` return Go strings |
| imports | input-module packages are emitted and prefixed; `fmt`, `errors`, `sort`, `time` shims; `unsafe`, `cmp`, `io`, `bytes`, `os`, `encoding/*`, `crypto/sha256`, `compress/*` map to Go |
| fixtures | 78/78: the feature suite plus the transpiler cases |

Build and run:

```
legacy/cmd/mxtogo/build.sh
tests/mxtogo/run.sh tests/features/push/*/
```

The harness transpiles against a **frozen stdlib snapshot** at
`$HOME/mxc-builds/moxie-snapshot-2026-12-21b` at revision `c2830bc` (`src/`
and `pkg/`, with the git revision in `REVISION`), so a change in the live tree
cannot move the input mid-run. `tests/mxtogo/snapshot.sh` creates a fresh one
and `MOXIE_SNAPSHOT` points the harness at it.

The build script exists because the loader is compiled against the patched
`go/types`: a stock toolchain reports `undefined: push` in `src/errors`.

### What the implementation changed about this plan

- **The front end does not rewrite `string` types.** `mxtext.RewriteStringTypes`
  exists but has no call site; string and `[]byte` are unified by the patched
  checker and the mismatch errors are filtered. The AST therefore carries Go
  `string` in far more places than the plan assumed. The emitter normalises
  type positions to `[]byte` and keeps three islands as Go strings: map keys,
  `Error`/`String` results, and `type X string`. Text crossing into a named
  string type still needs a conversion and is an open edge.
- **`push` is usable in expression position.** `tests/features/push/pointer_elems`
  writes `items = push(items, x)`, and the front end accepts it. The emitter
  maps push/put/resize to returning functions, and adds the store-back
  assignment only when the call is the whole statement.
- **A text literal needs one object per occurrence.** Go may share the backing
  of identical `[]byte("x")` conversions, which made two separately built
  `[]string` compare equal under header equality. `moxierun.Lit` allocates per
  occurrence, matching Moxie's rule.
- **Slice equality is a byte comparison of the live segment.** That is what
  makes `[]string` compare headers rather than text, and pointers compare by
  address; `moxierun.SliceEqual` uses `unsafe` for it.
- **Map keys are Go strings.** Every text key is converted with `string(k)` at
  the map boundary; a named string type is left alone because wrapping it
  would change the map's key type. Text is immutable as a key, so the
  conversion is safe.
- **Only keys Go cannot use get the runtime map.** A map whose key is a slice,
  a map, a func or a struct carrying one is lowered to `moxierun.Map[K, V]`,
  with content equality and Moxie key order. A generic map uses the runtime map
  only when some instantiation in this program has a key Go cannot compare;
  otherwise it stays a Go map so callers and callees keep the same type.
- **`comparable` is wider in Moxie than in Go.** Moxie makes slices and maps
  comparable (by content), and a struct containing one is therefore comparable.
  Go does not, so a generic instantiated with such a type cannot satisfy a Go
  `comparable` constraint. The emitter keeps Go strings inside any named type
  used as a comparable generic argument, which covers text fields; it cannot
  cover a slice field. `generics/codec_return` is that case: `Rec` carries
  `[]int32`. This is a type-system conflict, not a missing rewrite.
- **Generic instantiations carry text as Go string.** A string literal or a
  composite literal passed to a generic whose type argument is `string` keeps
  its Go spelling and its `[]string` type. This is what lets `Max("a", "b")`,
  `Count([]string{...})` and the cross-package `lib.Max` instantiate.
- **Range indexes are int32.** Slice, array, string and integer ranges get an
  `int32` key; an assignment form (`for i = range xs`) declares an `int` temp and
  converts. The `for i, j := 0, n` form becomes one `var (...)` declaration, so
  both names stay in the enclosing scope.
- **Text concatenation is `|` only.** `+` on text is a compile error in Moxie;
  the emitter converts only the loader's literal-folding form and every `|`
  chain. A chain is one length-summed buffer, not a pairwise accumulation.
- **Type-parameter equality is a runtime call.** `==` and `!=` on a type
  parameter become `moxierun.Equal`, which compares with `reflect.DeepEqual`
  (Moxie compares slices and maps by content). A `comparable` constraint is
  relaxed to `any` unless the parameter is used as a map key, where Go still
  requires it.
- **Spawn is a goroutine plus a breaker.** The target's `closed` result becomes
  a final parameter, `spawn` becomes `moxierun.Spawn(func(closed chan struct{})
  { target(args..., closed) })`, and value arguments are cloned at the call.
  `edge[In, Out]{d}` lowers to `moxierun.NewEdge`; `Edge`, `Sender` and
  `Receiver` in type positions become the runtime types.
- **Imports are split three ways.** Packages of the input module are emitted
  under `moxieout/<path>`. The Moxie stdlib is emitted from source:
  `cmp`, `errors`, `sort`, `slices`, `iter`, `math`, `math/bits`, `unicode`,
  `unicode/utf8`, `strconv`, `io`, `bytes`, `bufio`, `hash`, `hash/crc32`,
  `hash/adler32`, `compress/flate`, `compress/gzip`, `compress/zlib`,
  `moxielang.dev/pkg/mxutil`, `moxielang.dev/pkg/mxregexp` and the `internal`
  helpers. The host boundary is explicit: `unsafe` and `math/rand` are Go's
  packages; `fmt`, `os`, `time`, `internal/cpu` and `encoding/binary` are
  shims with the Moxie signatures; `//export` declarations get a generated
  `host.go`. A path in no set is a named error.
- **The emitted stdlib needs three Go-compatibility rewrites.** A local that
  Moxie allows to go unused gets `_ = name`; a type switch case whose type
  cannot implement the interface is dropped, and a switch left with only
  `default` gets its variable guarded; a text argument or result crossing an
  emitted function boundary is converted, because the callee's parameter is
  `[]byte` while the argument may be a Go string.
- **Embed is carried through.** The loader marks an `embed` import used when
  the file has a `//go:embed` directive, associates the directive with the
  declaration by position when the parser leaves it unattached, and globs the
  package directory when the list step reports no embed files. The emitter
  keeps the directive and copies the embedded files into the output package.
  The loader change is legacy-only; stage4 needs the same change by wood law.
- **Error identity is preserved.** A multi-result return does not clone an
  `error`; cloning would turn `io.EOF` into a different pointer and break
  `err == io.EOF`.

`generics/codec_return` now passes: a `comparable` constraint whose body never
compares the parameter and never uses it as a map key is emitted as `any`, so a
Moxie-comparable struct with a slice field can be instantiated. The residual
case is a generic body that itself compares a type parameter instantiated with
a slice; that one cannot be expressed in Go.

Other known limits: the blocking select fallback still randomises when several
arms become ready in the same instant after none was ready at the probe. A
bare `break` in a select arm is rewritten to a label on the enclosing loop,
because Moxie has no breakable select.
A struct with no user `String` method gets no synthesised builtin stringer, so
`p.String()` on such a value fails to compile. `//export` externs (as in
`pkg/mxutil`) have no generated host body, so that package cannot be emitted
yet; `os`, `strconv`, `fmt` and `time` remain at the Go boundary.
Cross-package references to lowercase identifiers will not compile in Go
(Moxie has no access control), and `//:linkdata` / inline assembly are still
refused.

---

# Part I - the input language, feature by feature

This is the language the compiler implements. It was read off the front end
(`legacy/loader`, `legacy/mxtext`, `legacy/compiler`) and off `src/`, not off
`docs/language.md`, because the reference and the compiler disagree (Part II).

The Go column names what the emitter produces. "Same" means the syntax survives
the rewrites and prints unchanged.

## I.1 Source, files and declarations

| # | Feature | What Moxie actually does | Go emission |
|---|---|---|---|
| 1 | Source file | `.mx`, UTF-8; `package` clause, imports bind per file | `.go`, same package clause; each file keeps its own imports |
| 2 | Build selection | `_linux.mx`, `_darwin.mx`, `_wasm.mx`, `_amd64.mx`, `_arm64.mx`, `_unix.mx`, `_test.mx`; `//go:build` constraints; tags `moxie`, `moxie.unicore`, `scheduler.none` | evaluate constraints in the transpiler, emit only selected files, map suffix to `.go`; drop Moxie-only tags |
| 3 | Package binding | `Name Type`, `Name = Expr`, `Name Type = Expr` at column 0; **no `var`, no `const`** | `var Name Type` / `var Name = Expr` |
| 4 | Enum block | `enum ( ... )`, must contain `iota`, no text values; becomes a positional constant block | `const ( ... )`, unchanged |
| 5 | Constants | `const` is rejected outright (`const is not a declaration`); an untyped binding defaults to `int32` and must spell a wider type when the value does not fit | nothing to emit; the input already failed if it used `const` |
| 6 | Type declaration | `type T U`, aliases `type A = B`; named slice and map types are legal and exist for the method set | same |
| 7 | Named slice/map receiver | A value receiver on a named slice or map is a **reference receiver** and is rewritten to a pointer receiver; a value receiver on a struct is an error | front end already rewrote it; print as-is |
| 8 | Struct | fields, embedded fields, tags including `cap:"..."` for the spawn frame budget | same; `cap` tags are inert in Go and can stay |
| 9 | Interface | non-empty only; `any`/`interface{}` are undefined; embedding allowed | same |
| 10 | Generics | type parameters on types and functions, `~T` terms, unions, `comparable`; used throughout `src/` (maps, iter, unique, internal) | same; Go 1.25 accepts the syntax |
| 11 | Function | named results are required; variadic `...T`; no closures and no captures | same, names preserved |
| 12 | Method | pointer receivers; no bound method values | same |
| 13 | Scope | no shadowing at any depth; a name declared in an outer scope cannot be redeclared | not emitted; true by construction |
| 14 | `init` | library packages only, at most one, no `spawn`, no `select`; main cannot declare one | Go `init` |
| 15 | `main` | must select on `shutdown` (a non-blocking arm is enough for a batch program) | same shape; `shutdown` becomes `moxierun.Shutdown()` |
| 16 | Spawn target | one result, named `closed`, typed `chan struct{}`; body must select on it and return it | signature rewritten: `closed` becomes a parameter, the result is dropped |
| 17 | Compiler directives | `//:embed`, `//moxie:embed_le`, `//:linkdata`, `//:linkname`, inline assembly | `//go:embed` for `//:embed`; the rest are rejected or stubbed (section 4.6) |

## I.2 Types

| # | Feature | What Moxie actually does | Go emission |
|---|---|---|---|
| 18 | `bool` | predeclared, has `String()` | `bool` |
| 19 | Integers | `int8/16/32/64`, `uint8/16/32/64`, `byte`=`uint8`, `rune`=`int32`, `uintptr`; `int` and `uint` do not exist | same; `int` in emitted code never appears in user types |
| 20 | Floats | `float32`, `float64` | same |
| 21 | Text | `string` and `[]byte` are one mutable 3-word type; no immutable string | every text type and literal emits as `[]byte`, with conversions at the three places the front end keeps Go `string` (map keys, `Error`/`String` returns, `type X string`; see G2) |
| 22 | Slices | `[]T`, size literals `[]T{:n}`, `[]T{:n:c}`; `len`/`cap` return `int32`; no arrays in user code (stdlib is exempt) | `make([]T, n, c)`; arrays rejected by the front end |
| 23 | Maps | `map[K]V`; keys cannot be slice, func or map; iteration is deterministic ascending encoded order | same type, except text keys stay Go `string`; iteration is rewritten (G5) |
| 24 | Channels | `chan T`, `chan<- T`, `<-chan T`; literal `chan T{}` is one slot, `chan T{:N}` is N, `chan T{N, bytes}` states depth and frame budget; no unbuffered channel | `make(chan T, N)`, N>=1; budget ignored |
| 25 | Edge | `parent, child := edge[In, Out]{depth}`; an affine complementary channel pair (`Edge[In,Out]` has `Recv In`, `Send Out`) | struct of two directional channels, built by `moxierun.NewEdge` |
| 26 | Pointers | `*T`, `&x`, `*p`; no pointer arithmetic outside `unsafe` | same |
| 27 | `unsafe` | `unsafe.Pointer`, `uintptr`, size/offset helpers; an opaque `unsafe.Pointer` cannot cross a domain boundary | same; the boundary rule is an input check, not an emission concern |
| 28 | Function values | function types and values exist; a closure carries a code pointer only, no environment | same; Go closures are used only inside generated code |
| 29 | `error` | predeclared non-empty interface with `Error() string`; the front end deliberately keeps that return type as Go `string` | Go's builtin `error`, unchanged (G3) |
| 30 | `moxie` package | `Codec` (`EncodeTo`/`DecodeFrom`) and the endian wrapper types | transpile `src/moxie` into the output tree |

## I.3 Expressions

| # | Feature | What Moxie actually does | Go emission |
|---|---|---|---|
| 31 | Arithmetic and logic | Go precedence; integer widths explicit; untyped constants default to `int32` | same operators; explicit `int32(...)` where Go would infer `int` |
| 32 | `\|` | bitwise OR on integers, concatenation on text and slices; `+` is not defined on text | `moxierun.Concat` / `ConcatN` when operands are text; unchanged when integers |
| 33 | `~` | bitwise complement, alias for `^` | `^` |
| 34 | Conversions | numeric conversions; `string`/`[]byte` conversions are no-ops | numeric as written; text conversions erased |
| 35 | Composite literals | struct, slice, map, `[]T{:n}`, `chan T{...}` | `T{...}`, `make` for the size and channel forms |
| 36 | Indexing | slice, map, string; a text map key is converted at the map boundary | same; `string(k)` inserted at map index sites (already done by the front end) |
| 37 | Slicing | `s[a:b]` and `s[a:b:c]`; **a subslice is a copy**; three-index slicing of text is refused | `moxierun.CloneRange(s, a, b)`; full slice with cap via a helper |
| 38 | Slice equality | `==`/`!=` compare length and elements for any comparable element type | `moxierun.SliceEqual(a, b)` |
| 39 | Type assertion | `x.(T)` and comma-ok | same |
| 40 | Type switch | `switch v := x.(type)` | same |
| 41 | `len`, `cap` | return `int32` on every target | `int32(len(x))`, `int32(cap(x))` |
| 42 | `min`, `max` | variadic builtins over ordered types | Go builtins `min`/`max` |
| 43 | Rune literal | `rune` is `int32`; appending a rune to text is a compile error; `rune.String()` is hex | `rune`/`int32`; no change |

## I.4 Statements

| # | Feature | What Moxie actually does | Go emission |
|---|---|---|---|
| 44 | Assignment | `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `\|=`, `^=`, `<<=`, `>>=`, `&^=`; parallel assignment; text `\|=` is concatenation | same; `\|=` on text becomes `x = moxierun.Concat(x, y)` |
| 45 | Send | `ch <- v` | same |
| 46 | `if` | optional init statement | same |
| 47 | `for` | condition, three-clause, infinite | same |
| 48 | `range` slice/string | index `int32`, element; string yields bytes | same; index explicitly `int32` |
| 49 | `range` map | deterministic ascending order of the encoded key | `moxierun.SortedKeys(m)` then index the map (G5) |
| 50 | `range` channel | values until close | Go `range` on the channel |
| 51 | `range` integer | key `int32` | counted loop with `int32` |
| 52 | `range` function | range-over-func, signature allowed by the checker | Go range-over-func |
| 53 | `switch` | expression and type switch; no `fallthrough`; comma cases | same |
| 54 | `select` | send, receive, comma-ok, `default`; **cases are tried in source order and the first ready case wins** | ordered non-blocking probes, then a blocking Go `select` (G6) |
| 55 | `defer` | LIFO at return; defers do **not** run when a panic kills the domain | Go `defer`; `panic` is emitted as `moxierun.Fatal`, which calls `os.Exit` and never unwinds, so this matches |
| 56 | `return` | bare or explicit; results are the named variables | same |
| 57 | Branch | `break`, `continue`, labelled forms, `goto` within a function | same |
| 58 | Self-tail call | `return f(...)` from `f` is compiled as a jump, not a call | optional loop rewrite; identical for recursion that fits Go's stack, otherwise it dies where Moxie would not (G13) |
| 59 | `panic` | `panic(error)`, fatal, no `recover`, no deferred calls | `moxierun.Fatal(err)` |
| 60 | `print`, `println` | write to stderr, no formatting | `moxierun.Print` / `Println` |
| 61 | `spawn` | `spawn(fn, args...)`; values are copied and **may not be used by the parent afterwards**; channels are shared | goroutine + breaker; args cloned; source already checked the move |

## I.5 Builtins and predeclared words

| # | Feature | Signature and semantics | Go emission |
|---|---|---|---|
| 62 | `push` | `push(s, elems...)`, **statement**, grows with lazy floor 4 then doubling, implicit store-back | `s = moxierun.Push(s, elems...)` |
| 63 | `put` | `put(s, elems...)`, statement, writes at `len`, never allocates, panics when capacity is short | `s = moxierun.Put(s, elems...)` |
| 64 | `pop` | `v := pop(s)` returns the element; statement form discards; `pop(s, xs...)` shortens and returns nothing | `v := moxierun.Pop(&s)`; statement form `_ = ...` |
| 65 | `resize` | `resize(s, n)`, statement, panics if `n > cap` | `s = moxierun.Resize(s, n)` |
| 66 | `copy` | `copy(dst, src) int32` | `int32(copy(dst, src))` |
| 67 | `clear` | clears a map or zeroes a slice in place | Go `clear` |
| 68 | `delete` | removes a map entry | Go `delete` |
| 69 | `close` | closes a channel; the whole close event is the signal | Go `close` |
| 70 | `len`, `cap` | `int32` | `int32(...)` |
| 71 | `max`, `min` | variadic ordered builtins | Go builtins |
| 72 | `spawn` | see 61 | see 61 |
| 73 | `shutdown` | predeclared `chan struct{}` owned by the domain, closed by the runtime on SIGINT/SIGTERM | `moxierun.Shutdown()` |
| 74 | `closed` | the spawn target's breaker parameter, closed when the parent stops it or the domain ends | parameter of the rewritten target |
| 75 | Absent | `append`, `make`, `new`, `recover`, `complex`, `real`, `imag`, `go`, `fallthrough`, `int`, `uint`, `any` | rejected by the input checks, not emitted |

## I.6 Runtime semantics that survive translation

| # | Feature | What Moxie does | Consequence for Go emission |
|---|---|---|---|
| 76 | Function arena | every function pushes an arena, allocations go there, frame released at return after results are relocated | Go GC replaces it; no explicit action |
| 77 | Return relocation | results and receiver store-backs are encoded and decoded into the caller's arena; a stable single result is returned as-is | no clone at return: stable results alias in both, and a frame-owned result has no other reference once the frame dies (G7) |
| 78 | Boundary codec | a spawn/channel value with no references moves as bytes; with a custom codec the codec runs; otherwise the structural codec | clone at the boundary; call `EncodeTo`/`DecodeFrom` when defined (G8) |
| 79 | Sovereign arena | a self-mutating receiver owns an arena that lives as long as the receiver; read-only methods see it as stable | invisible under GC; no action |
| 80 | Package globals | thread-local per domain, immutable outside `init` | Go package variables are process-wide; safe because they cannot be written after init, and init is deterministic (G9) |
| 81 | Domain | a thread with its own TLS and arena stack, one event loop, no preemption | goroutine; one event loop per goroutine |
| 82 | Determinism | map iteration ordered; select priority ordered | rewritten (G5, G6) |
| 83 | I/O | non-blocking through `epoll` and the domain's `select` loop | Go's blocking network calls inside goroutines; source-level behaviour is the same, timing is not |
| 84 | Fatal exit | `panic` prints and exits; no recover; no defers | `moxierun.Fatal` calls `os.Exit` |
| 85 | Targets | linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, js/wasm | `GOOS`/`GOARCH` of the Go build; wasm output is `js/wasm` and the JS bridge packages need separate handling |

---

# Part II - audit of the written specification

The normative set is `docs/`, with `language.md` as the reference. It was not
current. The table below is the record of what was wrong; the corrections
landed on 2026-12-21 in `language.md`, `type-rules.md` and the stale comments
named at the end of this part. Line numbers are the pre-correction ones. It
lists what was wrong, not every omission: a
document that omitted generics and `Edge` entirely was not corrected by fixing
a sentence.

| # | Location | Claim | Reality | Evidence |
|---|---|---|---|---|
| S1 | `language.md:449` vs `:90`, `:589` | "Moxie has no `const` keyword" while the keyword list includes `const` and a whole section documents `const ( ... )` | `const` is a hard error. The forms are `Name Type`, `Name = Expr` at package scope and `enum ( ... )` for iota blocks. Three mutually contradictory statements in one file | `mxtext/rewrite.go:431-607` (R2/R3 and the `CONST` rejection) |
| S2 | `language.md:568-585` | package scope allows `var X T` only, and forbids `var X = expr` | package scope has no `var` at all; the declaration is bare. `var` is a function-scope keyword | same rewrite, plus `loader.go:330-360` |
| S3 | `language.md` (absent) | the reference never mentions generics | type parameters on types, functions and interfaces, `~` terms, unions and `comparable` are implemented and used pervasively | `src/maps/maps.mx:14`, `src/unique/handle.mx:66`, `src/crypto/internal/fips140/ecdh/ecdh.mx:54` |
| S4 | `language.md` (absent) | the reference never mentions `Edge` | `edge[In, Out]{depth}` is a predeclared affine channel pair with `Send`/`Recv` fields and its own affinity rules | `legacy/loader/loader.go:344`, `legacy/loader/edgeaffine.go`, `tests/regressions/should_compile/edge_decl.mx` |
| S5 | `language.md:1472-1518` | return values are relocated by a three-pass mark-compact pass | the live protocol is codec encode, `FnArenaPopFree`, decode in the caller; the `Reloc*` functions have no caller | `memory.md:93-108`, `src/runtime/codec.mx`, `_mxc_stage4/ir_deepcopy.mx` (`emitRetWithCodec`) |
| S6 | `language.md:1784-1796` | runtime has cooperative stack switching, canary stack overflow, lock-free select with CAS, and unbuffered channels that transfer execution | there is no scheduler, a domain is an OS thread, channels have a declared depth and no unbuffered form, and the ring is a futex-parked SPSC queue | `concurrency.md:139-142`, `src/runtime/spawn.mx:95-100`, `src/runtime/chan.mx` |
| S7 | `language.md:1889-1902` | cross-binary `spawn` forks and execs a cached binary from `.mxh` | `spawn` starts a thread in the same process; the `.mxh`-as-binary story is the old model | `src/runtime/spawn.mx:95-100`, `concurrency.md:121` |
| S8 | `language.md:1657-1661` | "There is no move: the parent may keep using a value after `spawn`" | the compiler rejects any use of a value after it is passed to `spawn`: "ownership moved to child domain" | `legacy/compiler/restrict.go:959-1065` |
| S9 | `language.md:1957` vs `:630-655` | quick reference: named slice/map types are a compile error; body: they are legal and exist to carry methods | they are legal; only a struct value receiver is refused, and a value receiver on a named slice/map is rewritten to a reference receiver | `legacy/loader/loader.go:490-500`, `recvrewrite.go` |
| S10 | `language.md:411` vs `:453-463`, `:542`, `:626-630`, `:1305`, `:1310` | arrays are not a type | user code is refused, but the same file explains array extents, lists "array" as a map key, as a type a named type may be declared over, and as an argument to `cap`/`len`; the stdlib still contains arrays and is exempt | `legacy/loader/arrays.go`, `loader.go:474-484` |
| S11 | `language.md:145-166` | predeclared lists | types omit `uintptr` and `Edge`/`Sender`/`Receiver`; functions omit `put`; words `shutdown`/`closed` are absent; `put` is documented 40 lines below its own list | `legacy/build/patch-gotypes.go:695-790`, `legacy/compiler/compiler.go:2380-2560`, `tests/regressions/should_compile/edge_decl.mx` |
| S12 | `language.md:1243-1249` | defer runs at return, after locals are freed | defers are skipped when a panic kills the domain (the compiler emits no landing pad unless the function can recover, and `recover` is removed); the "after locals are freed" clause describes the arena, not an observable order | `legacy/compiler/defer.go:43-51`, `legacy/compiler/compiler.go:2635` |
| S13 | `language.md:1777` vs `:1800` | I/O readiness is `epoll` and there is no `kqueue`, while darwin/amd64 and darwin/arm64 are listed as supported targets | the runtime has one netpoller and it is `epoll`; a darwin target is configured in `compileopts` but has no readiness backend in `src/runtime` | `src/runtime/poll.mx:5`, `legacy/compileopts/target.go:91-113` |
| S14 | `type-rules.md:121` | "a struct field, a slice or array element" | arrays do not exist in user code; the phrase is leftover | `language.md:411` |
| S15 | `docs/README.md:18` | `language.md` is "the complete language reference" | it omits generics and `Edge`, documents a declaration syntax the compiler rejects, and carries two obsolete runtime models | S1, S3, S4, S5, S6, S7 |
| S16 | `language.md:65-75`, `:1859-1868` | a module is rooted at `moxie.mod`, whose only directive is `module`; dependencies are installed with `moxie fetch` and `moxie install <pkg>` from `moxie.mod` | modules were removed. Resolution uses MOXIEROOT/MOXIEPATH layout, the vendor directory and the install cache; `moxie.mod`/`go.mod` are ignored except that `moxie.mod` is still read for the API version. There is no `fetch`; `get` pins a repository in MANIFEST and `install` fetches, compiles and caches a package binary plus `.mxh` | `legacy/loader/mxlist.go:45-60`, `:485-530`; `legacy/main.go:463-476` |
| S17 | `language.md:855`, `:991`, `:720` | a main package cannot declare `init()` | `init()` in package main is legal (R68); the rule is at most one per package, no `select` and no `spawn` in the body | `legacy/compiler/restrict.go:1226-1238`, `tests/features/restrict/init_in_main` |
| S18 | `language.md:45-58` | build constraints use `//go:build` and "will be changed in a future release"; the tags are `moxie`, `moxie.unicore`, `scheduler.none` | the Moxie spelling `//:build` is current and is what 379 files in `src/` use; `//go:build` is tolerated but no longer the form. The tag set also includes `purego`, `osusergo`, `math_big_pure_go`, `moxie.wasm` on wasm, and `scheduler.<scheduler>` | `legacy/loader/mxbuild.go:190-235`, `legacy/compileopts/config.go:88-96`, `src/runtime/poll.mx:1` |
| S19 | `language.md:1528-1535` | "Data escapes only through return values, which are explicitly relocated" and "returned data is always a fresh copy" | the codec's stable path returns a result pointing into a receiver/sovereign or manual arena as-is, so a returned slice can alias receiver data; only frame-owned results are copied | `memory.md:110-118`, `src/runtime/codec.mx:568-690` |
| S20 | `language.md:1591` | `slice = nil` releases the backing array reference | there is no free and no reclamation per reference. Setting a slice to nil drops one pointer; the arena still owns every byte until the frame or domain is released, so the allocation accumulates exactly as every other dead allocation in the frame does | `docs/memory.md:47-51`, `src/runtime/alloc.mx:366-385` |
| S21 | `language.md:1857-1861`, `building.md:256` | `moxie build` is network-free and reads only `.mxh` headers for external packages | an absent, unpinned repository is cloned from `https://<repo>` into MOXIEPATH on demand; a pinned one is materialised under `.refs`. A failed clone stops the build | `_mxc_stage4/main.mx:1669-1715`, `:2086-2105` |

What is current and can be trusted: `memory.md` sections 1-5 (arena stack,
ownership, return protocol, sovereign arenas), `concurrency.md` sections on
depth, select arms, `shutdown`/`closed`, managers and workers, and
`type-rules.md` sections 1-6. `architecture.md` and `compiler.md` are compiler
documentation, not language specification. After the correction pass,
`language.md` describes the same language those documents do.

**Disposition.** The correction pass ran on 2026-12-21: `language.md` was
rewritten in the places above, generics and `Edge` were added, the declaration
forms were replaced, and `type-rules.md` lost the array phrase. The transpiler
still reads the front end for behaviour, not the reference, because the front
end is what decides whether a program compiles. The reference is now a
description of that front end, not a second opinion.

---

# Part III - the semantic gaps, and how each is discharged

These are the places where Moxie and Go disagree in a way the emitter must
handle. Each gets a fixture and a named helper. "Go" here means the generated
program, which may use reflection even though Moxie source may not.

**G1 - untyped constants and `int`.** The loader patches `go/types` so that the
`int` basic type has kind `Int32` (`legacy/loader/mxtypes.go:31`). The transpiler
must apply the same patch before type-checking, and must not trust `:=` to infer
the right Go type: `x := 42` is `int` in Go and `int32` in Moxie. Emit explicit
types on every `:=` whose inferred type is the patched `int`: `var x int32 = 42`.
The same applies to `for i := 0`, `len` results, and every constant in a
composite literal. The type is read from `types.Info`, never guessed.

**G2 - `string` is `[]byte`, but Go has two types.** Emit every Moxie text type
and literal as `[]byte`. The front end keeps Go `string` in exactly three
places, each for a reason that must not be undone:

- map keys, because `[]byte` is not comparable and go/types would refuse the
  map (`mxtext/rewrite.go:955`);
- `Error() string` and `String() string` methods, because they implement Go's
  `error` and `fmt.Stringer` (`mxtext/rewrite.go:1039`, `WrapInterfaceMandatedReturns`);
- `type X string` where the underlying is the bare identifier, so a constant of
  that type stays legal (`mxtext/rewrite.go:940`).

The emitter therefore inserts conversions at those boundaries and only there:
index with `string(k)`, literal key `string(k)`, a `range` key is bound as a Go
string and converted to `[]byte` for the body, a `String()`/`Error()` result is
wrapped in `[]byte(...)` when it enters a text context, and a value of a named
string type is converted when it crosses into a slice operation. Everything else
is bytes. The conversion pass must be driven by `types.Info`, because the
front end filters string/`[]byte` mismatch errors and leaves some of these
crossings unannotated.

**G3 - `error` and `Stringer` are Go's.** `error` is Go's builtin `error` and
`fmt.Stringer` is a Go interface, because the front end keeps those two return
types as Go `string`. `panic` takes `error`; `errors.New` and `fmt.Errorf` are
usable unchanged. The one thing Go's `fmt` cannot do is print a Moxie text value:
`[]byte("hi")` prints as `[104 105]`. The runtime provides
`moxierun.V(x)` implementing `String() string`, which formats text, builtins and
Moxie values, and fmt call sites wrap their arguments in it. That keeps Go's
fmt formatting while making text print as text.

**G4 - subslices are copies.** `s[a:b]` and `s[a:b:c]` allocate and copy. Emit
`moxierun.CloneRange(s, a, b)` (and `CloneRangeCap` for the three-index form).
This is not optional: Moxie code is written expecting the copy, and seven
observed stdlib bugs came from porting Go code that expected a view. The
compiler already refuses the two forms it can decide locally
(`copy(x[a:b], ...)`, `x[a:b][i] = v`).

**G5 - map iteration order.** Moxie visits keys in ascending encoded order; Go
randomises. Emit `for _, k := range moxierun.SortedKeys(m)` and index the map in
the body. `SortedKeys` supports integer, string, float, bool, pointer and struct
keys via a generated comparator; keys whose encoding is not total are refused at
transpile time rather than given an arbitrary order.

**G6 - select priority.** Moxie tries arms top to bottom and the first ready arm
wins; Go chooses uniformly among ready arms. Emit an ordered chain of
non-blocking probes (a `select` with `default` per arm), then a blocking `select`
over all arms for the wait. The blocking select's random choice is observable
only when two arms become ready in the same instant and none was ready at the
probe; that residual is recorded as a known divergence until the channel layer
is replaced. `default` suppresses the blocking select entirely.

**G7 - return relocation is not observable.** The codec has three cases. A
result pointing into a stable arena (receiver, sovereign group, manual phase) is
returned as-is, so it aliases exactly as Go would. A result pointing into the
callee's frame is copied, but the frame dies at return and the result is the
only reference to the source, so the copy cannot be distinguished from the
original. A result that is already caller-owned is stable. Therefore the
emitter clones nothing at return: the only copies that must be inserted are the
language-level subslice copy (G4) and the domain boundary (G8).

This is worth stating because the obvious guess - "the arena copies on return,
so Go must deep-copy every return" - is wrong, and it would impose quadratic
copying on a compiler-shaped workload for no semantic gain.

**G8 - boundary copies and codecs.** A value sent on a channel or passed to
`spawn` is copied. Emit `moxierun.Clone(v)`. A channel or function value is a
handle, not a payload, and is passed as the same handle (no clone). When the
type defines `EncodeTo`/`DecodeFrom`, call them through a `bytes.Buffer`
instead, because the user codec may validate or canonicalise and Moxie would
have run it. A reference-free struct can be copied by assignment.

**G9 - package globals are per domain.** Moxie gives every domain its own copy;
Go has one process-wide copy. Since Moxie forbids writes to package variables
after `init`, and `init` is deterministic, sharing is observationally
equivalent for conforming programs. `init` runs once per process instead of once
per domain; a program whose `init` has side effects outside the process would
observe the difference. Recorded as a limit, not fixed.

**G10 - `push`, `put`, `pop`, `resize` are statements with store-back.** These
are not functions returning a new header. Emit an assignment to the first
argument, which must be addressable (identifier, selector, index, dereference);
anything else is a transpile error naming the site. `pop` in value position
becomes `v := moxierun.Pop(&s)`; `pop` in statement position discards the
result. The front end already rewrites `pop` for its own type-check, so the
emitter works from the rewritten form where possible and from the original
`pop` otherwise.

**G11 - `len`/`cap`/`copy` are `int32`.** Wrap every call. Without this, a
program that compares `len(s)` to an `int32` variable fails to compile in Go.

**G12 - default types of integer literals in ranges.** `for i := range 10` is
`int32`; Go's range-over-int yields `int`. Emit a counted loop with an `int32`
index, not range-over-int.

**G13 - self-tail calls.** Moxie compiles `return f(...)` in `f` to a jump, so
a million-deep tail recursion runs in constant stack. Emitted Go would grow the
stack until it dies (Go's stack is large but finite). Either rewrite the shape
to a loop in the emitter, or accept that a tail-recursive Moxie program can
exhaust Go's stack. M1 accepts the difference and documents it; the loop rewrite
is a later item because it must reproduce the exact shape the Moxie compilers
recognise.

**G14 - `select` on a closed channel.** A receive from a closed channel fires
with the zero value; the comma-ok form reports false. Go has the same rule, so
the ordered probe must keep the two-value form and let the closed arm fire, not
treat `ok == false` as "not ready".

**G15 - fatal panic.** Go's `panic` unwinds and runs defers. Moxie's is death
with no defers and no recover. `moxierun.Fatal` prints the error and calls
`os.Exit(2)`; generated code never calls `panic` for a Moxie panic, so no defer
runs. `defer` itself can stay Go's `defer` for normal returns.

---

# Part IV - architecture

## 4.1 Pipeline

```
moxie.mod + .mx files
  -> package discovery (build tags, suffixes, test files)        [reuse mxlist logic]
  -> text rewrites: decl forms, enum, chan literals,
     slice literals, shutdown, edge decls                        [reuse mxtext]
  -> go/parser
  -> go/types with the patched int=int32 universe                [reuse loader config]
  -> Moxie checks the emitter needs (addressable push targets,
     unsupported directives, name collisions)                    [new, small]
  -> type-directed AST -> Go AST                                 [new]
  -> go/format
  -> output module: go.mod, runtime package, one .go per .mx
  -> optional: go build / go run
```

The transpiler is **not** a second Moxie compiler. It does not re-implement the
restriction checks that decide whether a program is legal; the input is assumed
to have passed `moxie build`. The only new checks are those needed because a Go
program cannot express the construct (inline assembly, `//:linkdata`,
`//:linkname`, a push target that is not addressable, a name that collides with
a Go predeclared identifier).

## 4.2 Front end reuse

`legacy/loader` already does the hard part: discovery, build tags, the text
rewrites, the patched type universe, string/`[]byte` unification, `pop`
rewriting, and the per-file import scope. The transpiler imports it as a
library (`module moxie`, from `legacy/`), calls `Load`, `Parse` and `Check`, and
walks `Package.Files` with `Package.info`. This guarantees the input language is
the one the compiler sees, including the parts the reference does not document.

The loader also loads the Moxie runtime for every package. That is harmless: the
transpiler emits only the packages it is asked to and substitutes the runtime
package with `moxierun`.

The config is built with `compileopts.LoadTarget` and a hand-filled
`compileopts.Config`, not with `builder.NewConfig`: the builder package imports
the LLVM bindings, and the transpiler has no reason to link a code generator it
will not call.

The `go/types` patch is process-global and uses `unsafe`. It must be applied
once, before the first check, exactly as `loader.Load` does. A separate process
(one invocation per program) avoids cross-run contamination.

## 4.3 Emitter

The emitter is a single AST walk that builds a new Go AST and consults
`types.Info` on the original nodes. The rules, in order of application:

1. **Type spellings.** `string` -> `[]byte` except at the three Go-string
   islands (G2); `error` stays Go's; the
   patched `int` -> `int32`. Every named type keeps its name.
2. **Constant defaults.** Rewrite `:=` to `var x T = ...` when `T` is the
   patched `int`, a text type, or a type whose Go inference would differ.
3. **Statement builtins.** `push`, `put`, `resize`, `pop` -> assignment to the
   first argument.
4. **Text operations.** `|` -> concat helper, `|=` as well, slice equality,
   subslice copies, `len`/`cap`/`copy` wraps.
5. **Map order and text keys.** Range rewrite and key conversions.
6. **Channels and select.** Literal depth, ordered probes, `close`, `range`,
   `len`/`cap`.
7. **Spawn.** Target signature rewrite, goroutine + breaker, argument clones.
8. **Edge.** `edge[...]{d}` -> `moxierun.NewEdge`.
9. **Directives.** `//:embed` -> `//go:embed`; the rest fail with a message.
10. **Intrinsics and stubs.** The rewriter injects a synthetic
    `<moxie:builtins>` file declaring `__moxie_concat`, `__moxie_concat_move`,
    `__moxie_concat_n`, `__moxie_eq`, `__moxie_lt` and `__moxie_secalloc` with
    panic bodies. Lower every call to the runtime helper and drop that file.
    The same applies to `__slicealloc`, `__ptralloc`, `__shutdown` and
    `__edgealloc`, which the text rewrites emit.
11. **Hygiene.** Drop unused imports, mark unused locals with `_ =`, rename
    user identifiers that collide with Go predeclared names (`int`, `uint`,
    `any`, `make`, `new`, `recover`, ...), and qualify references consistently.

Unused variables and imports are not errors in Moxie (the front end filters
both), but they are errors in Go, so hygiene is not cosmetic: it is required for
the output to build.

## 4.4 Runtime package

One generated package, `moxierun`, holds everything the mapping needs. It is
plain Go and may use `reflect` and `unsafe`; the Moxie source prohibition on
reflection applies to Moxie source, not to the runtime that implements it.

```
func Concat(a, b []byte) []byte
func ConcatN(segs [][]byte) []byte
func SliceEqual[T comparable](a, b []T) bool
func CloneRange[T any](s []T, lo, hi int32) []T
func Clone[T any](v T) T                    // boundary copy, codec-aware
func Push[T any](s []T, v ...T) []T
func Put[T any](s []T, v ...T) []T
func Pop[T any](s *[]T) T
func Resize[T any](s []T, n int32) []T
func SortedKeys[M ~map[K]V, K comparable, V any](m M) []K
func NewEdge[In, Out any](depth int32) (Edge[In, Out], Edge[Out, In])
func Shutdown() chan struct{}
func Fatal(err error)
func V(x any) fmt.Stringer                  // text-aware formatting for fmt
func Print(a ...any)
func Println(a ...any)
```

`fmt` in the output tree is a small hand-written shim over Go's `fmt`, not a
transpile of `src/fmt`: its variadic entry points wrap each argument in `V` and
forward. Transpiling `src/fmt` is the wrong move because its format engine is
built on `Stringer` and reflection-free dispatch that Go already has, and the
only real difference is how a `[]byte` is printed.

`Edge` is a struct with `Send chan<- Out` and `Recv <-chan In`; the complementary
edge is built from the same two bidirectional channels, so both directions share
storage with the right static direction.

The breaker does not need the actor library: `closed := make(chan struct{})`,
the wrapper closes it when the target returns, and `moxierun` is one file. If
the actor library is wanted later it can supply `Lifecycle` behind `Fatal` and
`Shutdown`, but it must not leak into the emitted call shape.

## 4.5 Output module and import rewriting

The generated tree is a Go module:

```
out/
  go.mod                 module moxieout; go 1.25
  moxierun/runtime.go
  <import path>/...      one .go per .mx
```

Every Moxie import path is rewritten to the output module path:
`"bytes"` -> `"moxieout/bytes"`, `"git.smesh.lol/nostr/pkg/event"` ->
`"moxieout/git.smesh.lol/nostr/pkg/event"`. Without this, `"bytes"` would
resolve to the Go standard library, which is not the same API (`int` vs `int32`,
`string` vs `[]byte`). The `moxie` package is transpiled like any other and
keeps its name (`moxieout/moxie`), while the runtime is `moxieout/moxierun` and
is imported only by generated code.

A package is emitted once per import path. The first target set is the input
module plus the Moxie stdlib packages it actually imports.

## 4.6 Where the code lives

The module is `moxie`, rooted at `legacy/`. The tool goes there so it can import
`loader`, `mxtext` and `compileopts` directly with no module replacement:

```
legacy/mxtogo/           front-end driver, emitter, conversion passes
legacy/mxtogo/runtime/   the moxierun and fmt sources, embedded in the binary
legacy/cmd/mxtogo/       main: flags, module discovery, output tree, optional go build
tests/mxtogo/            fixtures that are not already in tests/features
```

The runtime is kept as ordinary Go files under `legacy/mxtogo/runtime/` and
embedded with `go:embed`, so it can be tested on its own and copied verbatim
into the output module. It is not generated per program.

## 4.7 What cannot be source-to-source

- `//:linkdata` and `//:linkname` bind to symbols the Go linker does not have
  under those names. Reject with the file and line; a later phase can map a
  known list to Go symbols.
- Inline assembly has no Go source form. Reject. The affected stdlib packages
  (nistec, sha256 asm paths) are replaced by Go's crypto implementations when
  they are only reached through a boundary package.
- `//moxie:embed_le` is a typed embed; emit `//go:embed` plus a decode helper
  generated per element type.
- The WASM JS bridge (`jsruntime/`, `web/*`) is a host ABI, not portable source.
  It is out of scope until a wasm target is requested; a wasm transpile uses Go's
  `syscall/js` equivalent, which is a separate mapping, not a rewrite.

---

# Part V - build order and gates

Each milestone is a working program plus a test that exercises it, not a layer
of scaffolding. The gate is a command whose output is checked.

| Milestone | Scope | Gate |
|---|---|---|
| M0 | front-end spike: load a module, print the rewritten AST and type info for one file | `mxtogo ast hello.mx` prints the post-rewrite tree; `hello.mx` is the tutorial's first program |
| M1 | core emitter, no imports: types, functions, methods, structs, control flow, `int32`, text, composites, `len`/`cap`, print, panic | 10 import-free programs (`tests/features/push/storeback`, `f7/const_binding`, ...) transpile, `go run`, and match `expect` byte for byte |
| M2 | builtins and expressions: push/pop/put/resize, concat, slice equality, subslice copies, map order, range forms, constants | `tests/features/push/*`, `maps/*`, `f7/const_*` green |
| M3 | concurrency: channels, select ordering, spawn targets and breakers, `shutdown`, `Edge` | `tests/regressions/should_compile/edge_*` and a new select-priority fixture green; two domains exchange 10k messages with no loss and in order |
| M4 | interfaces, errors, generics, type switches | `iface/*`, `tests/features/generics/*`, `combo/cyclic` green |
| M5 | imports and stdlib: package graph emission, import rewriting, `fmt`/`bytes`/`os`/`time`/`sort`/`encoding` shims or transpiles | a program importing `fmt`, `bytes`, `errors` and `sort` builds in the output module and matches Moxie output |
| M6 | directives and boundaries: embed, linkdata rejection, unsafe | every rejection names the file and line; `embed` fixture round-trips |
| M7 | differential suite: all 85 feature fixtures plus the regression corpus | 85/85 stdout match against the `moxie` binary built from the same source, with a report of every divergence |
| M8 | a real codebase: the `nostr` module | `nostr`'s test packages transpile and their assertions run under `go test` |

M0-M2 are the feasibility proof. M3 is the part that decides whether the
semantics survive. M5 is the long pole, because the Moxie stdlib is a fork of
Go's with different signatures and the transpiler cannot hand its imports to the
Go standard library.

---

# Part VI - testing

1. **Golden corpus.** `tests/features/**` already pairs programs with expected
   output. The harness transpiles each, runs `go run` in the box, and diffs
   against `expect`. This is the primary suite and it is already written.
2. **Differential run.** For every fixture, build with the Moxie compiler and
   run both binaries; compare stdout, exit status and stderr shape. A
   divergence is a finding, not a flake.
3. **Semantic unit tests for the runtime.** `moxierun` gets Go tests for
   concat, slice equality, clone, push/put/pop/resize edge cases, sorted keys,
   Edge direction, and the ordered-select probe.
4. **Negative tests.** Unsupported directives, unaddressable push targets,
   name collisions, slice keys, unbuffered channel literals: each must fail with
   a message naming the construct and the position.
5. **No test writes to `/tmp`.** Builds and generated modules go under
   `$HOME/mxc-builds/mxtogo/`, per the build rules.

The compiler and generated programs run under `scripts/moxbox.sh` like every
other build in this tree.

---

# Part VII - limits and non-goals

- **The generated program is not a Moxie runtime.** It uses Go's GC, scheduler
  and goroutines. It does not reproduce arena accounting, RSS bounds, or the
  64 MB domain stack. It reproduces source-level semantics.
- **No cross-process spawn, no `.mxh` binary handoff.** A value crosses a
  channel in one process.
- **No byte-identical timing or scheduling.** Determinism guarantees cover
  orderings the language defines (map order, select priority), not concurrency
  interleaving.
- **WASM bridge packages are out of scope** until a wasm target is requested.
- **The transpiler does not replace the compiler.** The Moxie compiler remains
  the authority for whether a program is legal; the transpiler is a consumer of
  that front end.

---

# Appendix A - the shape of one translation

Input:

```moxie
package main

import "fmt"

type Counter struct {
	n int32
}

func (c *Counter) Add(d int32) {
	c.n += d
}

func worker(in chan int32, out chan int32) (closed chan struct{}) {
	total := int32(0)
	for {
		select {
		case <-closed:
			return closed
		case v := <-in:
			total += v
			out <- total
		}
	}
}

func main() {
	select {
	case <-shutdown:
		return
	default:
	}
	in := chan int32{}
	out := chan int32{}
	done := spawn(worker, in, out)
	in <- 2
	in <- 3
	fmt.Println(<-out)
	close(done)
}
```

Output (abridged, imports and helper bodies elided):

```go
package main

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type Counter struct {
	n int32
}

func (c *Counter) Add(d int32) {
	c.n += d
}

func worker(in chan int32, out chan int32, closed chan struct{}) {
	var total int32 = 0
	for {
		// ordered probes omitted; blocking fallback shown
		select {
		case <-closed:
			return
		case v := <-in:
			total += v
			out <- total
		}
	}
}

func main() {
	select {
	case <-moxierun.Shutdown():
		return
	default:
	}
	in := make(chan int32, 1)
	out := make(chan int32, 1)
	done := make(chan struct{})
	go func() {
		worker(in, out, done)
		close(done)
	}()
	in <- 2
	in <- 3
	fmt.Println(moxierun.V(<-out))
	close(done)
}
```

The differences are the whole transpiler: the target's `closed` moved from a
result to a parameter, the channel literals became one-slot buffered channels,
`shutdown` became the runtime channel, the `int32` on `total` is explicit where
Moxie inferred it, and the `fmt` argument is wrapped because a Moxie `int32`
has a `String()` method and a Go `int32` does not. `moxieout/fmt` is the shim;
`moxieout/moxierun` is the runtime.
