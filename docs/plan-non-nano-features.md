# non-nano features: the test plan

Revision 1, 2026-12-08. Working plan, the companion to
[plan-nano-burndown.md](plan-nano-burndown.md) §3.7, which mandated it.

## 0. Why this plan exists

The bootstrap is the only test that runs on every commit. After nano-ization it
compiles a compiler whose own source uses none of the five constructs the nano
core removed, so nothing in the bootstrap exercises them. A defect in map
growth, interface dispatch, array layout, generic substitution or `push` growth
cannot be found by building the compiler, and cannot be found by building the
compiler's compiler either - both are the same nano source. It surfaces the
first time a user program uses the feature, which is the worst time to find it.

The second reason is the pair. Two compilers emit these features independently:
legacy's Go codegen and stage4's own emitter. Nano-ization removed the features
from stage4's *source*, not from its feature set - stage4 must still compile
user code that uses them. A feature that works under one compiler and not the
other is invisible until a bootstrap generation changes which compiler compiles
what, and then it is a link error or a wrong value with no witness.

§3.7 said "fixtures first, then fixes". This plan is the fixture list, the
requirements each fixture pins, and the acceptance criteria that turn "the
fixture ran" into "the feature is proven".

## 1. The census (measured 2026-12-08)

Method: strip `//` comments, then count occurrences in `_mxc_stage4` plus the
nine `pkg/*` packages (the import closure), and in `src/` for comparison.

| construct | closure | `src/` | bootstrap exercises it |
|---|---:|---:|---|
| map types | 0 | 639 | no |
| interface types | 0 | 32 | no |
| fixed array types | 3 (found by the array rule, converted) | 252 | no |
| generic declarations | 0 | 194 | no |
| `push` calls | 0 | 1460 | no |
| `put` calls | 30 | - | yes |
| `defer` | 55 | 246 | yes |
| `select` | 3 | 74 | yes |
| `spawn` | 7 | 7 | yes |
| type switches | 3 | 103 | yes |
| function literals | present | 780 | yes |
| `//:linkdata` | 4 | 5 | yes |
| `unsafe.` | 1358 | 2305 | yes |

Two readings of this table matter:

- The four `map[` and one `interface{` hits that survive comment stripping are
  string literals in the type-name renderer (`"map["`, `"interface{}"`). The
  compiler must print those types; it does not use them.
- The array count was measured wrong. A text census that greps for `[N]T` is
  swamped by comments quoting Go's own arrays, and this one reported 0; the
  enforcement in R28 then found two in `pkg/types/tc_universe.mx` - the basic
  type table `Typ [UntypedNil + 1]*Basic` and the `infos := [...]struct{...}`
  literal beside it, and `pkg/syntax/scanner.mx` held a third, `keywordMap
  [1 << 7]token.Token`, which a pattern looking for a literal or a name misses.
  All three are slices now. A count that matters is the one the compiler
  produces, not the one a grep produces.
- `put` is nano. It is `push`'s write half with the allocator removed, added by
  the nano-ization itself (burndown round 149), and its 30 sites are the
  intended post-nano shape. It appears here because it now sits on the
  bootstrap's critical path with no normative documentation at all.

So the non-nano set is exactly **maps, interfaces, fixed arrays, generics,
push/pop/resize**. Everything else in the language the compiler still runs
itself, and the bootstrap is its witness.

A feature with no fixture is covered by nothing. Today's regression corpus
(`tests/regressions/`) runs under one compiler, and most of its fixtures assert
exit status 0 rather than output, so a wrong answer with a clean exit passes.

## 2. Spec state per feature

| feature | normative text | state |
|---|---|---|
| `push`/`pop`/`resize` | language.md §Built-in Functions, restrictions.md §2 | documented, except that `pop` is a FUNCTION: it returns the element it removes and decrements the length. Both compilers refuse the value form today, so the table row is right and the compilers are wrong (D5) |
| `put` | language.md §Built-in Functions | documented; it is `push` minus the grow, and the grow is the part that costs |
| fixed arrays | restrictions.md §1 | **removed**; language.md §Array Types documented them as supported and is corrected (D1) |
| maps | language.md §Map Types | thin: no growth, `clear`, key comparability, nil map, or nesting. A map has no size declaration, so it must grow without bound (D4) |
| interfaces | language.md §Interface Types, §Type Assertions, §Type Switches | thin: no dispatch rules, embedding, nil, or cross-package |
| generics | none | no normative section; 194 declarations in `src/` |

Decisions this plan needs before fixtures can be written:

- **D1: fixed-size arrays are removed, and this is final.** A slice covers every
  use case an array has, and it already has `==`/`!=`, so `[N]T` is a redundant
  second type with a second set of layout, copy and comparison rules. The
  substitute is mechanical: a declaration `name [n]type` becomes
  `name []type = []type{:len:cap}`, which allocates the same fixed extent with
  the length it needs, indexes the same way, compares the same way, and can be
  grown later if the size was wrong. The 252 array types still in `src/` are
  stdlib code (exempt from the restrictions) and are due for that substitution
  as a separate sweep, not as part of this plan. What this plan owes is the
  enforcement: a user-code array must be REJECTED, and the substitute form must
  be pinned as the supported spelling. Reversal of the earlier D1, which read
  language.md's documentation as the record; the record was wrong.
- **D2: `put` is part of the slice surface.** `put` and `push` differ in exactly
  one thing: `put` does not grow. Growing means allocating a new buffer,
  copying into it, replacing the slice's buffer, and marking the old buffer
  unused so the arena reaper can reclaim it - which is only sound when the
  caller has said it may happen. `put` is for a slice whose size was declared
  (`[]T{:n}`), where the caller has already done that work; it stores at `len`,
  advances `len`, and refuses when the declared capacity cannot hold the write.
- **D3: generics get a normative section** derived from the fixtures and the
  rewriter's documented refusal list, because there is nothing to test against
  otherwise.
- **D5: `pop` is a function.** `v := pop(s)` returns the last element and
  shortens the slice by one; the statement form shortens it and discards the
  value. `pop(s, xs...)` removes `len(xs)` elements and returns nothing (there is
  no single value to return). Both compilers reject the value form today with
  "pop is a statement", which is a restriction to remove, not a rule to keep.
- **D4: a map has no size declaration and must grow without bound.** There is no
  `map[K]V{:n}` spelling, so a map cannot be presized by the caller the way a
  slice is. That makes unbounded growth a property of the type rather than a
  policy: the map grows when its load factor demands it, and no operation may
  refuse a write for want of capacity. The fixture set has to show that at a
  scale where several growth steps have happened (`maps/grow`, 10k keys), and
  the key rule (R26) is the only thing a map refuses.

Each spec fix lands with the fixtures that pin it: the fixture is the executable
form of the sentence, and a sentence with no fixture is a claim.

## 3. What "proven" means

A feature is proven when all eight hold for every fixture of that feature.

| id | criterion | how |
|---|---|---|
| A0 | runtime input | the runtime a fixture links is `src/runtime` compiled from source (R21: the bake is linked only when the app closure excludes `runtime`), so the gate records `git rev-parse HEAD` plus `sha256sum src/runtime/*.mx` with the run. `build-runtime` is not run: it segfaults (R22) |
| A1 | compile | both compilers build it, exit 0, no diagnostics |
| A2 | run | exit 0 (or the declared code), combined stdout+stderr equals `expect` byte for byte; a `//:expect-panic` case instead requires a nonzero exit with the named text present |
| A3 | pair | compiler A's output equals compiler B's, byte for byte |
| A4 | determinism | two runs of the same binary are byte-identical |
| A5 | negative | every declared rejection is rejected by **both** compilers with the named diagnostic |
| A6 | box | build and run inside `scripts/moxbox.sh`; peak RSS recorded; no 1 GB kill |
| A7 | cold | the feature's fixtures pass with an empty package cache (`-a`) |
| A8 | fixpoint | the tree still reaches a byte-identical bootstrap fixpoint, and the pair used for A1-A7 was built from that tree |

Anything less than all eight is "it ran". A fixture that cannot state its
expected output is a defect in the fixture, not a tolerance in the runner.

## 4. The harness

### Layout

```
tests/features/<feature>/<case>/
    main.mx          the fixture; header pragmas carry its metadata
    lib/             optional subpackage for cross-package cases
    expect           exact combined stdout+stderr, one line per line
    reject           optional: this case must FAIL to compile, with this text
```

Pragmas in `main.mx`: `//:feature <name>` (must match the directory),
`//:slow` (excluded from the quick gate), `//:wasmtest browser-only` (existing
convention), `//:expect-panic <text>` (existing convention).

`expect` is a separate file rather than inline comments because the contract is
diffable, the runner's diff can name a line number, and `--record` can rewrite
it as a reviewable change. Output is exact: where an address or a duration would
appear, the fixture prints a stable summary (a length, a count, an order), so
the contract stays byte-exact.

### Runner

Both scripts exist: `scripts/feature_pair.sh` builds the pair, and
`tests/features/run.sh` re-execs itself under `scripts/moxbox.sh` because the
compiler refuses to run outside the box.

`tests/features/run.sh`:

```
--feature F          one feature, in tier order
--case F/C           one case
--record             rewrite expect files; requires --feature, prints the diff
--pair A:B           or env FEAT_A, FEAT_B
--cold               pass -a to every build
```

Per case it writes `tmp/features/<case>/{verdict,build-a.log,build-b.log,
run-a1,run-a2,run-b1,expect,diff}` and runs A2-A5 itself. It is registered as
phase `0d` in `tests/unitrun.sh`, one unit per case, so a red case is re-run on
its own.

Fixtures are **copied out of the checkout** before building, to
`$WORKROOT` (default `${XDG_CACHE_HOME:-$HOME/.cache}/moxie-features`).
An in-tree package is not user code, so the language restrictions do not fire
there; a fixture built from the tree measures nothing. This trap is already
recorded in `tests/run.sh` and is repeated here because a feature runner that
skips it produces false greens.

### The compiler pair

`scripts/feature_pair.sh` builds both from the current tree:

```
legacy/moxie build -no-sov -o mxc-feat-a ./_mxc_stage4
mxc-feat-a build -a -no-sov -o mxc-feat-b ./_mxc_stage4
```

It records `sha256` of both and refuses to run fixtures if either is missing.
A is the legacy codegen, B is stage4's own; a fixture that passes under one says
nothing about the other.

### Determinism

Every case runs its binary twice and diffs. One extra exec is the only cheap
test for map iteration order, uninitialised memory and arena garbage, and it is
the difference between "works" and "works today".

## 5. Order, and the plan per feature

Order is by machinery: each feature needs only what the earlier ones prove.
`push` first because it is a runtime call on a slice, with no new type machinery
at all.

| tier | feature | needs | rough cost |
|---|---|---|---|
| F0 | text and restriction parity between the compilers | nothing | 1 session |
| F1 | slice mutation: `push`/`pop`/`resize`, and `put` | nothing new | 1 session |
| F2 | fixed arrays | F1 for element writes | 1 session |
| F3 | maps | F1, F2 for key/value shapes | 2 sessions |
| F4 | interfaces | F1-F3 for the values that cross them | 2 sessions |
| F5 | generics | F1-F4 for substitution targets | 3 sessions |
| F6 | combinations and the codec | all of the above | 2 sessions |
| F7 | stdlib witness | all of the above | 2+ sessions |

A tier closes only when every fixture in it is green under A1-A8. A defect found
in F3 does not stop F4's fixtures from being written, but it does stop F3 from
closing, and the R-item stays open.

**Measured 2026-12-10** (A on both sides; the pair is unusable, see R49/R55), from the
suite's own log, per directory:

| directory | pass | fail |
|---|---|---|
| `push` | 20 | 0 |
| `maps` | 16 | 1 case (`maps/codec`, R53) |
| `generics` | 11 | 0 |
| `iface` | 9 | 0 |
| `f7` | 8 | 0 |
| `combo` | 6 | 0 |
| `arrays` | 4 | 0 |
| `put` | 2 | 0 |
| `restrict`, `sovereign`, `syntax` | 1 each | 0 |

Total **79 passed, 1 failed**. The tiers F0-F6 are green in that measure; F7 is green
apart from `maps/codec`, which is F7.10 and belongs to the map tier (F3) as well - a
map crossing a channel is an F3 shape and an F7 witness at once.

---

### F0. the two compilers agree on the source text and on the rule set

Two divergences were measured on 2026-12-08 with a five-line program, before any
feature fixture existed. They come first because every later tier's failure
message is text the rewriter can corrupt, and every later tier's negative case
is a rule one compiler might not apply.

| id | requirement | fixture |
|---|---|---|
| F0.1 | a string literal is never rewritten: `[]T{:n}`, `[]byte{:a:b}`, `chan T{:N}` and `edge[A, B]{N}` inside quotes print verbatim under both compilers | `syntax/text_rewrite` |
| F0.2 | both compilers apply the same rules, with the same diagnostic: a rule one side enforces and the other does not is a divergence even when each side's own run is green | `scripts/restrictions_pair.sh` over the whole `tests/restrictions` corpus, plus `restrict/shutdown_select` |

F0.1 is R19 (fixed in stage4's `pkg/mxsrc`, legacy was already right). F0.2 is
R20 (open) plus R26 and R28, which were found by running the corpus under both:
stage4 accepted a func map key legacy refused, and neither compiler enforced the
array removal. The corpus ran under one compiler only, which is why those could
go missing without a red unit.

The set itself is being counted down, not enforced: §9 classifies the corpus and
says which rules are features to implement and which are type checking. F0.2's
job is that whatever set remains is the SAME set on both sides while it lasts.

F0.1 carries a bootstrap hazard of its own. Until a compiler carrying the fix
exists, no source in the tree may hold a slice-size or channel literal inside a
string or a comment: the compiler that builds it still rewrites those, and a
form with no closing brace on its line swallows every line up to the next brace.
The first draft of the fix's own comment broke the build that way, which is the
defect proving itself.

Acceptance: A1-A8, plus the corpus running under both compilers.

### F1. slice mutation: `push`, `pop`, `resize` (and `put`)

Surface: `push(s, v...)` appends one or more elements and grows when capacity is
short (lazy init to `max(n,4)`, then doubling), with implicit store-back to `s`;
`pop(s)` and `pop(s, xs...)` remove from the end; `resize(s, n)` sets the length;
`put(s, v...)` is the write half of `push` with no allocator - it stores at
`len(s)` and advances the length, and refuses when the capacity cannot hold it.

| id | requirement | fixture |
|---|---|---|
| F1.1 | `push` from nil lazy-inits capacity to `max(n,4)`; `len` is `n`; `cap >= len` | `push/lazy_init` |
| F1.2 | past capacity it doubles; elements and order survive | `push/grow` |
| F1.3 | `push(s, a, b, c)` appends in argument order | `push/multi` |
| F1.4 | `push(s, xs...)` appends `len(xs)`; empty spread is a no-op | `push/spread`, `push/spread_empty` |
| F1.5 | store-back is implicit through a local, a parameter, a struct field, a receiver field, and a method on a named slice | `push/storeback` |
| F1.6 | `pop(s)` returns the last element and removes it; the statement form removes it and discards; `pop(s, xs...)` removes `len(xs)` and returns nothing (D5) | `push/pop`, `push/pop_value` |
| F1.7 | `pop` on empty panics with `slice out of range` | `push/pop_empty` |
| F1.8 | `resize` sets the length and never allocates; past cap and negative panic with `slice out of range`, because resize is a header write | `push/resize`, `push/resize_panic` |
| F1.9 | `put` stores at `len` and advances it without allocating; past cap panics naming presize | `put/ok`, `put/cap_panic` |
| F1.10 | `push`, `pop` and `put` on a `//:linkdata` slice refuse rather than write past the symbol; push and pop name the foreign capacity, put names its own no-growth rule | `push/linkdata_push_panic`, `push/linkdata_pop_panic`, `push/linkdata_put_panic` |
| F1.11 | pointer-bearing elements (`[]string`, `[]*T`, `[]struct{s []byte}`) survive growth and return | `push/pointer_elems` |
| F1.12 | `push` inside a function whose slice is returned, and inside a function literal | `push/returned`, `push/closure` |
| F1.13 | a value receiver on a named slice mutates the caller's header | `push/named_value_recv` |
| F1.14 | a 100k-element push loop stays inside the box; peak RSS is recorded | `push/soak` (`//:slow`) |
| F1.15 | `==` on slices compares the buffer by CONTENT: a string element by its bytes, a struct element field by field, a pointer element by its address (identity, not the pointee) | `push/equality` |

Acceptance: A1-A8. Arena criterion: the soak's peak RSS does not grow with
iterations, because growth garbage is reclaimed per frame.

Known defects: none known. `pop`'s row in language.md's builtin table is wrong
(D2 fixes it).

One defect was found by writing F1.4 and fixed before the tier ran: `slicePush`
checked the external-capacity sentinel and the lazy-init branch BEFORE it looked
at `n`, so `push(dst, empty...)` on a nil slice handed back capacity 4 for zero
elements. The empty spread is a no-op on the header now (`n == 0` returns the
header unchanged), which also makes an empty push on external storage a no-op
instead of a panic. `push/spread_empty` pins both.

---

### F2. fixed arrays are not a type

`[N]T` is removed (D1). A slice is the type that covers it: it indexes the same
way, compares with `==`, and grows if the extent was wrong. The substitution is
mechanical, and the fixtures pin both halves of it: the declaration is refused,
and the substitute does the job.

| id | requirement | fixture |
|---|---|---|
| F2.1 | a user-code array declaration is refused by both compilers (`[4]int32`, `[3]string{...}`, an array parameter, an array field, an array in a return list) | `arrays/reject_decl` |
| F2.2 | the substitute `name []type = []type{:len:cap}` allocates the declared extent, is indexable and writable, and reports `len` and `cap` | `arrays/substitute` |
| F2.3 | the substitute compares with `==` element by element, which is the property arrays were kept for | `arrays/substitute_compare` |
| F2.4 | the substitute grows: `push` past the declared capacity doubles it, so a wrong extent is not fatal | `arrays/substitute_grow` |

Acceptance: A1-A8, plus the stdlib sweep note: `src/` still holds 252 array
types and is exempt from the restrictions, so the enforcement is user-code only
until that sweep lands. The fixture set measures the language, not the stdlib.

---

### F3. maps

| id | requirement | fixture |
|---|---|---|
| F3.1 | empty literal and literal with entries; index write and read; `len` | `maps/basics` |
| F3.2 | comma-ok: present true, absent false with the zero value | `maps/comma_ok` |
| F3.3 | `delete` present and absent; `len` after each | `maps/delete` |
| F3.4 | `clear(m)` leaves `len == 0` | `maps/clear` |
| F3.5 | nil map: read, `len`, and the write rule, pinned as implemented | `maps/nil` |
| F3.6 | range visits keys in ascending encoded order, identical across runs and compilers; range with value; `break` and `continue` | `maps/range_order`, `maps/range_control` |
| F3.7 | 10k keys: every key present, `len` exact, rehash preserves entries | `maps/grow` (`//:slow`) |
| F3.8 | key types: `string`, `int32`, named `string`/`int`, comparable struct, pointer | `maps/keys` |
| F3.9 | value types: struct, slice, pointer, nested map, interface, array | `maps/values` |
| F3.10 | map as struct field, parameter, return value, and package variable set in `init` | `maps/shapes` |
| F3.11 | a map returned from a function is a deep copy: mutating it does not touch the original | `maps/return` |
| F3.12 | a map inside a sovereign receiver persists across calls | `maps/sovereign` |
| F3.13 | a map through the codec: a channel element arrives as the receiver's own map, not the sender's | `maps/codec` (RED: R27) |
| F3.14 | a key type that cannot be compared is rejected with `invalid map key type <T>`: a slice (both compilers), a func or a map (stage4 mirrors legacy) | `maps/key_reject`, `maps/key_func_reject` |

Acceptance: A1-A8. F3.6 is the one that cannot be satisfied by "it ran": the
order is the contract, and A4 is what proves it.

---

### F4. interfaces

| id | requirement | fixture |
|---|---|---|
| F4.1 | declaration; structural satisfaction; pointer receiver and value receiver | `iface/basics` |
| F4.2 | dispatch through a parameter, a return value, a struct field, a slice element and a map value | `iface/shapes` |
| F4.3 | assertion with comma-ok, success and failure; a failed bare assertion panics | `iface/assert` |
| F4.4 | type switch: one arm, several arms, default, nil | `iface/typeswitch` |
| F4.5 | embedding: an interface field in a struct (promotion), an interface in an interface, a declared method winning over a promoted one | `iface/embed` |
| F4.6 | an implementation in another package; an interface declared in another package | `iface/crosspkg` |
| F4.7 | nil interface: the call panics with the named text; `== nil` is true | `iface/nil` |
| F4.8 | `error`; `Stringer`; `fmt` of a custom type | `iface/error`, `iface/stringer` |
| F4.9 | an interface holding a map, an array or a generic instantiation; a method returning a pointer-bearing value | `iface/aggregate` |
| F4.10 | an interface value as a spawn channel element | `iface/spawn` |
| F4.11 | `var _ I = (*T)(nil)` accepted; a missing method rejected | `iface/satisfy_reject` |
| F4.12 | the interface-to-concrete rules: assertion with comma-ok allowed, the rejected form named | `iface/concrete_reject` |

Acceptance: A1-A8.

---

### F5. generics

The syntax the tree uses: `func Max[T cmp.Ordered](a, b T) (out T)`,
`type Box[T comparable] struct { V T }`, `func (b *Box[T]) Get() (out T)`. The
constraint is never an empty interface - it is a type set or a method interface,
because the body may only use what the constraint promises.

| id | requirement | fixture |
|---|---|---|
| F5.1 | a generic function, inferred and explicitly instantiated, at two different types | `generics/func` |
| F5.2 | two type parameters; `cmp.Ordered`, `comparable` and a method-interface constraint; a map ranged inside the body | `generics/constraints` (RED: R36.1) |
| F5.3 | a generic type and a method on it, one method set per instantiation | `generics/type` |
| F5.4 | an instantiation as a struct field, a slice element and a map value | `generics/aggregate` |
| F5.5 | a generic body that uses a map, calls through an interface and takes a function literal | `generics/combo` (RED: R36.2) |
| F5.6 | nested instantiation `Box[Box[int32]]`, by pointer and by value | `generics/nested` |
| F5.7 | a generic function and a generic type used across a package boundary | `generics/crosspkg` |
| F5.8 | a generic function returning a pointer-bearing `T` through the return protocol | `generics/codec_return` |
| F5.9 | a variadic generic function | `generics/variadic` |
| F5.10 | a method receiver naming an INSTANTIATION is refused, because the declared result type would otherwise be a lie for the other instantiations | `generics/reject_receiver` |
| F5.11 | a type argument that does not satisfy the constraint is refused, and the refusal names the position and the instantiated function | `generics/reject_constraint` |

Acceptance: A1-A8. Measured 2026-12-09 on pair A `f4aff9b2` / B `03a2132e`:
**11 of 11 green**. A dedicated constraint diagnostic at the instantiation is
still missing: a violation is caught by the general rule that `>` has no meaning
for a struct, which names the position and the instantiated function, and that is
what F5.11's fixture pins (R38's open half). Two plan corrections came out of the
tier: F5.8 was expected red and is green, and the variadic generic was expected
to be refused and works.

### F6. combinations and the codec

The pairwise matrix is the part nano-ization made dangerous: the compiler no
longer uses these types itself, while the codec still has to walk them at every
return and every channel. Arrays are not a type (D1), so where the old table said
"array" the fixture uses a fixed-extent slice.

| id | requirement | fixture |
|---|---|---|
| F6.1 | a map returned from a function is relocated, and mutating the copy does not touch the callee's map | `combo/map_return` |
| F6.2 | a struct returned by value holding a map, a slice of interfaces and a fixed-extent slice | `combo/struct_mixed` |
| F6.3 | an interface holding a map, a map of interfaces, a slice of interfaces | `combo/iface_containers` |
| F6.4 | a generic instantiation as a map value and as an interface value | `combo/generic_containers` |
| F6.5 | a cyclic graph through a map, returned from a function: the cycle survives, and cross-result identity does not (R37) | `combo/cyclic` |
| F6.6 | a sovereign receiver holding a map and a slice of interfaces, across calls and growth | `combo/sovereign` |
| F6.7 | a map as a spawn channel element, with a cap tag | not written: it is R27's case, and `maps/codec` already pins the defect on a local channel |

Acceptance: A1-A8. Measured 2026-12-09 on pair A `b9d9ecc0` / B `76e71fc1`:
**6 of 6 green**. F6.5's `same false` is the fixture doing its job: it pins that
two results are two copies, which is R37's open decision.

### F7. stdlib witness

The packages that use the five constructs. This tier turns the §3.7 backlog into
a red or green line, and it is the one tier whose failures are not the
compiler's own code but the stdlib it must still compile.

| id | requirement | fixture |
|---|---|---|
| F7.1 | `compress/flate` round trip: compress, decompress, compare | `f7/flate` (GREEN) |
| F7.2 | `compress/gzip` round trip | `f7/gzip` (GREEN: the header read was filling a subslice COPY) |
| F7.3 | `crypto/sha256` digests "abc" to the known hex | `f7/sha256` (GREEN: ba7816bf..., and the fixture had no `expect` at all) |
| F7.4 | `sort` orders ints and strings through the non-generic entry points | `f7/sort` (GREEN: `[]byte` is `string`, so it is ordered) |
| F7.5 | `encoding/asn1` marshal/unmarshal | not written: its API takes `unsafe.Pointer` type descriptors, so it belongs to the unit runner |
| F7.6 | `archive/tar` write and read a header | not written: same reason, and it is one unit away |
| F7.7 | `math/rand`, `encoding/asn1`, `sort.Slice` through the unit runner | `tests/unitrun.sh --units asn1_oid_der`, `--units compress_roundtrip` |
| F7.8 | a package-level binding of an untyped constant above 2^31 SPELLS its type, which is what the design requires | `f7/const_binding`, `f7/const_wide` (GREEN), and `f7/const_overflow` (GREEN as a rejection: the unspelled form is a declaration-site error) |
| F7.9 | `math/rand` builds and produces the deterministic sequence for a fixed seed | `f7/rand` (GREEN: the first stdlib witness outside the compiler's own closure) |
| F7.10 | a map crosses a channel as a COPY, so the receiver's mutation does not reach the sender | `maps/codec` (RED: R53 - a LOCAL channel memcpys the element, so a map crosses by handle) |

Acceptance: A1-A8. Measured 2026-12-10 with A on both sides (the pair is unusable: R49/R55):
**the feature suite is 79 passed, 1 failed**, `maps/codec` the only red. Of the four witnesses
that were blocked on R18, all four are GREEN - `flate`, `gzip`, `sha256` and `sort` - and
`const_binding`/`const_wide`/`const_overflow` are green too. The R18 wall was cleared by
typing the stdlib's constants rather than by changing the language: an unspelled package
binding defaults to `int32`, and a value above 2^31 must spell its type (R51).

1. R17's mixed comparisons still had 18 sites in `src/bytes` and `src/unicode`
   (`utf8.RuneSelf` is a uint8, `MaxLatin1` a rune), found by building a witness
   and following the diagnostics package by package. Cleared; the suite is
   unchanged at 70 green, so nothing regressed.
2. R39/R40's typing half is the next wall, and it is the last one between the
   stdlib and a build: a package-level binding of an untyped constant above
   `int32` takes `int32`, and an untyped shift such as `(1 << 63)` in a
   `float64` context does the same. The array-extent half is landed
   (`bindingConsts`), so `rngLen = 607` works as `[rngLen]int64`; what remains is
   the context typing.
3. R18's parallel build still dies on `io` with `codec: raw block of 1204002
   bytes`, an empty `from:` and `mxc: parallel build failed`. A worker's large
   frame is neither carried nor reported with the package named.
4. R41, a compiler SEGV in `math/rand`'s emission, was root-caused by
   symbolising the crash dump (`addr2line` names `(*mxutil.StrTab).Get`): the
   emitter's per-function tables were filled from helpers, so their buckets were
   allocated in a callee's frame and read after it returned. Reserving them in
   the emission frame removes the fault on that path (900s without one, not
   finished, so "not observed"). The package-wide tables have the same hazard
   and cannot take an owner arena, because `pkg/mxutil` may not import `runtime`;
   they are per-MEMBER by design, so the fix belongs at the top of
   `emitBuiltMember`.

---

## 6. Defect protocol

- Every red fixture is an R-item in [decisions.md](decisions.md): symptom, root
  cause, blast radius, fix, and the fixture that now pins it.
- Fix in `legacy/` first, mirror in `_mxc_stage4/`, same or adjacent commit.
  Wood law.
- No fixture is weakened to pass. If the expected output was wrong, the fixture
  is corrected in its own commit with the reason.
- A guard added to make a fixture pass is a finding: name the upstream producer
  of the bad state (the guard rule in `CLAUDE.md`).
- The status table is updated from a runner log, never from memory.

## 7. Runbook

| gate | command | cost |
|---|---|---|
| G0 pair | `scripts/feature_pair.sh` | 40-60 min |
| G1 feature | `tests/features/run.sh --feature F --pair A:B` | 5-15 min warm |
| G2 tier close | G1 with `--cold`, then the bootstrap fixpoint | hours |
| G3 whole | `tests/unitrun.sh --phases 0d,0a,0b` | hours |

## 8. Status

Measured 2026-12-10 on the PAIR - A `mxc-feat-a` (built by legacy) and B `mxc-feat-b`
(built by A, 5503808 bytes). Every figure below is from a run in this session, and
the R-item state is [decisions.md](decisions.md)'s, not this document's memory.

| feature | fixtures | A1-A8 | verdict |
|---|---:|---|---|
| F0 text and rule parity | 2 (`syntax`, `restrict`) | A1-A5, A8 | **green, 2/2** |
| F1 push/pop/resize/put | 22 (`push` 20, `put` 2) | A1-A5, A8 | **green, 22/22** |
| F2 fixed arrays are not a type | 4 | A1-A5, A8 | **green, 4/4** |
| F3 maps | 17 | A1-A5, A8 | **green, 17/17** - `maps/codec` passes since R53 (a local channel deep-copies a relocating element through a channel-owned arena) |
| F4 interfaces | 9 | A1-A5, A8 | **green, 9/9** |
| F5 generics | 11 | A1-A5, A8 | **green, 11/11** |
| F6 combinations and the codec | 6 | A1-A5, A8 | **green, 6/6** |
| F7 stdlib witness | 10 | A1-A5, A8 | **green, 10/10** - `flate`, `gzip`, `zlib`, `sha256`, `sort`, `rand`, `time_format`, and the const witnesses |
| (sovereign shape) | 1 | A1-A5, A8 | **green, 1/1** |

**Totals**: **82 fixtures, 82 passed, 0 failed** on the pair (R54/R65), and the
restriction corpus is **81 passed, 0 failed** on the pair (R65).

| criterion | evidence |
|---|---|
| A1 both compile | every fixture, both compilers |
| A2 output matches `expect` | every fixture, both compilers |
| A3 pair agreement | every fixture, both compilers, compared against each other |
| A4 determinism | the runner compares two runs per side |
| A5 negatives rejected | 81 restriction fixtures, both compilers |
| A6 peak RSS | 257 MB worst case against the 1 GB box (R66) |
| A7 cold `-a` | sampled one case per tier, all nine PASS cold (R67); the full 82 is a session of its own |
| A8 bootstrap fixpoint | A builds B, and B compiles and runs every fixture (R54) |

**Still open, and not claimed**: R34 (a nil receiver traps unnamed), R35 (the text
corpus under both compilers), R37 (a decision about codec defaults, not a defect),
R38's constraint half, R59 (an intermittent interface-chain arm count, three
occurrences, four mechanisms refuted). None of these blocks a feature fixture.

## 9. The restriction census (2026-12-08)

The restrictions exist for one reason: implementing those features was expensive,
and a smaller language is easier to prove correct. That was a trade, and the trade
is being reversed. A rule that refuses a feature because the compiler did not
implement it is debt, not a language rule, and it is paid off by implementing the
feature.

The corpus is 86 fixtures under `tests/restrictions`. Read against that reason,
they are three different things:

| group | count | what it is | disposition |
|---|---:|---|---|
| **feature removals** | 23 (of 24; `pop` is done) | a feature the compiler declined to implement | implement the feature, delete the fixture |
| **construct definitions** | 13 | a rule that defines a Moxie construct or follows from the memory model (no aliasing, no shared memory, one mailbox) | not a restriction: keep the rule, rename it, and say which invariant it protects |
| **ordinary type errors** | 48 | `undefined: X`, a type mismatch, an unexported field, a missing return, an unused import | nothing to remove: these are what a type checker is for, and every language has them |

The corpus is 83 fixtures after the three the array and `pop` changes retired
(`reject_pop_expression`, `reject_string_array`, `reject_slice_to_array_ptr`).
So "remove the restrictions" is 22 items, not 83. The other 61 are either what
makes the language coherent or what makes a wrong program fail.

### The 23 feature removals, cheapest first

| # | fixture | refuses | removing it means | cost |
|---|---|---|---|---|
| 1 | ~~`reject_pop_expression`~~ | `v := pop(s)` | **DONE** (R29): stage4 drops the statement-only error and always emits the shrink; legacy hoists the value form into a read plus a resize before the statement that used it | S |
| 2 | `reject_plus_text`, `reject_plus_text_const`, `reject_plusassign_text` | `+` and `+=` on text | delete the rejection; the `+` rewrite to a concat call already exists | S |
| 3 | `reject_append_builtin`, `reject_internal_append` | `append` | bind `append` to `push` in the universe | S |
| 4 | `reject_new_builtin` | `new(T)` | lower `new(T)` to `&T{}` | S |
| 5 | `reject_init_in_main` | `init()` in package main | delete the check; the initialiser already runs | S |
| 6 | `reject_edge_user_struct` | a user struct in the `edge` argument | delete the check | S |
| 7 | `reject_int_type`, `reject_uint_type` | predeclared `int`, `uint` | declare them as `int32`/`uint32` aliases | S-M |
| 8 | `reject_fallthrough` | `fallthrough` | lower it in both SSA builders | M |
| 9 | `reject_const_anywhere` | package-scope `const` | real constant declarations in both front ends | M |
| 10 | `reject_global_mutation_closure` | a package global written outside `init` | delete the check: each domain has its own copy, so a write is domain-local and safe | M |
| 11 | `reject_go_statement` | `go f()` | lower to `spawn` | M |
| 12 | `reject_method_value` | `x.M` as a value | a method value is a receiver-bound code pointer | M |
| 13 | `reject_variadic_generic` | a variadic generic function | instantiate the variadic signature | M |
| 14 | `reject_chan_pointer`, `reject_chan_pointer_value`, `reject_chan_opaque_pointer`, `reject_spawn_pointer_param` | a pointer across a spawn boundary | the structural codec already deep-copies a value graph; a pointer is the same walk | M-L |
| 15 | `reject_closure_capture` | a closure reading the enclosing frame | needs a closure environment, which the arena model deliberately lacks: the enclosing frame is released at return | L |
| 16 | `reject_complex64` | `complex64`, `complex128`, `complex`, `real`, `imag` | a new basic kind through arithmetic, printing, the codec and the descriptors | L |
| 17 | (no fixture) | a value receiver on a defined type: `func (u Unit) M()` is refused with "value receiver is not allowed: use pointer receiver" | delete the check; a value receiver is a copy, and losing a mutation is the author's business, not a language error. A named slice or map is already the exception | S |

Item 17 has no fixture, which is the census's own blind spot: a rule the compiler enforces and the corpus never exercises is invisible to a count taken from the corpus. It was found by writing F4.1 - the interface fixture's "value receiver satisfies the interface" case - and it is worth a fixture of its own for exactly that reason.

Order is by machinery, not by preference: 1-6 are deletions of a check plus one
lowering each; 7-13 need a real front-end change; 14-16 need runtime machinery.
The array removal (D1) is not in this list: `[N]T` is a type the language does not
have, so a program that writes one gets `undefined` like any other unknown type.

### What this changes in the plan

- F0.2 stops being "both compilers enforce the same restriction set" and becomes
  "both compilers agree on the set that still exists", with the 23 above counted
  down to zero. `scripts/restrictions_pair.sh` already runs the corpus under both
  and is the instrument for it.
- Every deletion lands in `legacy/` first and `_mxc_stage4/` second, with the
  fixture deleted in the same commit and a positive fixture added where the
  feature needs one (a supported feature with no fixture is the same claim as a
  restriction with no fixture).
- `docs/restrictions.md` is rewritten as `docs/type-rules.md`: the construct
  definitions and the type errors, with the word "restriction" retired.
