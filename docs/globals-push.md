# globals, push, and the boundary: the plan

This is the handoff for the changes specified in the session that ended with
commit `80967429`. Part 0 is what already landed and what it does not claim.
Parts 1-4 are the work that remains, in the order it should be done. Part 5 is
the environment, because three of the traps in it cost time. Part 6 is the
measurements taken.

Read `claude.md` first. It is still the rule file; this document is the plan for
one change set.

---

## 0. Landed: one declaration form, one text operator, reserved words

Commit `80967429` — "one declaration form, one text operator, reserved words".

### The language

Package scope has one declaration form and it has no keyword:

```
Name Type          // zero value, type fixed now, init may assign
Name = Expr        // type from the initializer
Name Type = Expr
enum ( ... )       // positional constants: must contain iota
```

A line that begins with a name is a declaration. Function scope keeps `var` and
`:=` (there `x = 1` is an assignment and cannot declare), and `enum (` is legal
there too.

The three rules, all enforced in the parser of both compilers:

- **R1** `enum (` must contain iota; a block without it is "a list of bindings"
  and says so.
- **R2** `var` at package scope is an error; `const` is an error everywhere.
- **R3** text inside an `enum (` block is an error. A constant text value can
  only be built with `+`, so permitting it would reopen the operator exemption.

`enum` and `iota` are reserved words. `enum` was already a keyword token; `iota`
now is too, so no declaration can bind it and it means only the position inside
an enum block. Both keyword tables are perfect hashes and the coefficients were
retuned (`enum` collided with `select`, `iota` with `import`); the map is 128
slots in both compilers with the same formula. `iota` is also in the scanner's
nlsemi set, because a keyword ends a statement at a newline only if it is in
that set and every enum spec ends with `iota`.

`+` on text is a type error in both compilers, everywhere, with no module,
vendor or toolchain exemption. `plusIsBanned`, its two callers,
`CheckPlusOnText` and the SSA-level duplicate in `restrict.go` are deleted, and
`OpAdd` no longer reaches `emitConcatStmt` (neither the branch in
`ir_binop.mx` nor the chain flattening in `ssa_builder.mx`).

### The tree

Migrated mechanically with a one-off tool (`legacy/tmp/migrate`, gitignored):

| what | count |
| --- | --- |
| package `var` lines | 1043 |
| package `var (` blocks | 55 |
| single package `const` | 577 |
| non-iota `const (` blocks → bindings | 444 |
| iota `const (` blocks → `enum (` | 136 |
| mixed blocks split by hand | 7 |
| multi-name package declarations split | 7 |
| local `const` lines → `var` | 249 |
| local `const (` blocks | 61 (57 → `var (`, 4 → `enum (`) |
| text `+` → `|` | 1541 |
| text `+=` → `x = x | ...` | 80 |

The seven mixed blocks, each split into one `enum (` for the iota run and
bindings for the plain suffix: `src/internal/trace/internal/tracev1/order.mx`,
`src/io/fs/fs.mx`, `src/log/log.mx`, `src/time/format.mx`,
`src/unicode/graphic.mx`, `src/vendor/golang.org/x/net/dns/dnsmessage/message.mx`,
`src/vendor/golang.org/x/text/unicode/bidi/trieval.mx`. Three of them needed a
literal inlined at a use because a binding cannot appear in a constant context:
`time/format.mx` writes `iota + 1<<8` / `1<<9` / `1<<10` in the enum block and
keeps `stdArgShift`, `stdSeparatorShift`, `stdMask` as bindings.

The seven multi-name declarations were `src/runtime/chan.mx` (4) and
`src/image/color/color.mx` (3); each name got its own line and its type.

### Two rules died with the forms

- The "package-level var with an initializer is not allowed" restriction is
  deleted from both compilers, with the `isDemotedStringConst` /
  `demotedStringConst` machinery and the `fail_pkg_var_init.mx` fixture. With
  one declaration form it cannot tell an old-style `var` from the new
  `Name = Expr`, and the end state declares those forms legal at package scope.
  Writes to a package global outside `init()` are still refused by
  `checkGlobalStore`, which is the rule that mattered.
- `splitConstBlocks` and its dead helpers are deleted: no block holds text now.

### One thing was put back

Legacy's `RewriteConstPipes` / `constPipeToAdd` were deleted as the prompt said
and then restored, because their job was never only constant blocks: two
adjacent string literals joined by `|` reach stock `go/types` as OR over untyped
string constants, and `go/constant` panics on that before any post-typecheck
pass can lower the chain. Three `[]byte(...)` wrappers in
`_mxc_stage4/main.mx` were dropped as well, because they hid a concat chain
from the lowering.

### Untyped adaptation

A constant that used to adopt a type at each use is now a typed variable. The
work of giving the ones the checker rejected an explicit type (or converting at
the minority use, or inlining a literal at a constant-required position) is
done across `src/`, `pkg/` and `_mxc_stage4/`. The complete list is in the
session transcript, not in this document; the shape of it is:
`src/math/bits.mx`, `src/math/const.mx`, `src/unicode/utf8/utf8.mx`,
`src/strconv/*`, `src/runtime/{alloc,rootmap,ringbuf,secalloc,typekind,codec,chan,poll,float,arch_*}.mx`,
`src/internal/runtime/syscall/defs_linux*`, `src/syscall/zsysnum*`,
`zerrors*`, `ztypes*`, `syscall_linux.mx`, `src/time/*`, `src/os/*`,
`pkg/token/pos.mx`, `pkg/syntax/{source,scanner}.mx`.

**Two judgement calls are worth knowing before touching them again.** In
`src/math/bits.mx`, `mask` is `uint64` (majority of uses) with conversions at
the uint32/int32 sites, and `shift`/`bias` are `int32`; in `src/math/modf.mx`
the exponent `e` was deliberately left `uint32` because its arithmetic wraps on
purpose for subnormals. `src/time/time.mx` writes
`absoluteYears*146097/400` instead of `absoluteYears*365.2425`, which is the
same value and stays integer.

### What this commit does NOT claim

- **The 1G fixpoint has not been run on this tree.** It is the next gate.
- **15/15 has not been run on this tree.** Two attempts were cut short; there is
  no verdict.
- **The census has not been re-measured.** With 800 files changed the old
  numbers are not a baseline any more; take a new one and explain any rise.
- The subslice hazard in part 4 is not audited.

A measurement taken while trying to run the fixpoint: the stage4 self-build at
1G ran **30+ minutes at 100% CPU, pinned around 230MB RSS, and was still inside
the `main` package** when it was killed (log frozen after the `dispindex`
probe). The known emitter slowness, worse than the `188s` in the M0 record and
not yet explained. It must be understood before the fixpoint gate can be
trusted as a pass/fail rather than a timeout.

---

## 1. Gate the landed change first

Do these before starting anything else, because everything else builds on them.

```
cd /home/mleku/moxie/git.smesh.lol/moxie
export MOXIEROOT=$(pwd)

# the bootstrap (legacy runs unboxed, as claude.md says)
scripts/moxbox.sh bash -c 'cd legacy && ./build.sh'
./legacy/moxie build -a -no-main-arena -o mxc-s1 ./_mxc_stage4     # exit 0, measured 1m51s

# 15 units, boxed, and `bash` because the script is not executable
scripts/moxbox.sh bash -c 'MOXIE=$PWD/mxc-s1 MOXIEROOT=$PWD bash tests/unitrun.sh --phases 0a --fail-fast --force'

# the fixpoint: refuses a dirty tree, so commit first
scripts/m0-fixpoint.sh
```

Expect trouble in `tests/data/` fixtures that were migrated by hand:
`tests/data/globalinit/main.mx` (multi-name split), `tests/data/exactfloat/main.mx`
(`maxExpr` is now a binding, so it must still fold), and
`tests/regressions/should_compile/multi_value_var.mx` (the package-scope pair
was removed because that form no longer exists). `tests/data/badnamedresult/`
is a should-fail fixture and is deliberately not migrated.

The fixpoint script is `scripts/m0-fixpoint.sh`; it rebuilds `legacy -> s1 -> s2
-> s3` and asserts `sha256(s2) == sha256(s3)`. It refuses to run with
uncommitted tracked files.

---

## 2. The boundary carries values, not addresses

**Rule.** A type may cross a domain boundary — channel element, spawn parameter,
edge endpoint, exported value — only if it contains no pointer at any depth.

**Why.** A pointer's meaning depends on an object its type does not describe. The
codec has two options and both are wrong: preserve the address (the receiver
aliases the sender's arena, which is the isolated-domain axiom broken by the
escape hatch) or copy one pointee (the program's aliasing changes, and for
`*byte` the copy is one byte, so a run is silently truncated to its first
element). There is no third option, because the length was never declared. The
type is not refused for being unsafe; it is refused for not being a value.

**Change.** The predicate already exists and is called at every boundary; only
its test changes.

1. `_mxc_stage4/ir_chan.mx:826` `opaquePointerPath`: the `*types.Pointer` case
   must report the pointer itself, not recurse hoping for an unsafe.Pointer
   inside. `return "*" | u.Base.String()` keeps the path strings the prompt
   expects (`f.Id`, `[]*byte`, `*Msg`). Rewrite the function's doc comment: the
   test is "is it a value", not "is it opaque".
2. The message, `opaquePointerCrossing` (`ir_chan.mx:862`), keeps its shape and
   stops naming `unsafe.Pointer`: "... carries X: a pointer cannot cross a
   domain boundary - the codec can only preserve the address, and the receiver
   would then alias this sender's arena; send the data the message needs, not an
   address".
3. The four call sites do not move: channel element (`:756`), edge receive and
   send (`:1215`, `:1218`), spawn value parameter (`ir_call.mx:1384`,
   `spawnArgCopy`). There is no fifth site; "export" has no code of its own in
   either compiler, so say so rather than inventing one.
4. **Legacy mirrors it** in `legacy/compiler/channel.go:280-333`
   (`opaquePointerPathDepth`, `opaquePointerCrossing`), same change, same
   wording. Wood law: the rule is language behaviour.
5. Still legal: `[]byte`, `[N]byte`, and a struct whose every field is legal -
   the length in a slice header is the declaration. Interface, function and
   type-parameter elements are already refused.
6. `src/runtime/codec.mx`, in `codecEncodeValue`'s pointer-descend branch: add
   the note that a pointer reaching the codec at a boundary is a compiler bug,
   not a runtime tolerance. Leave the branch.

**Do not** add an exemption for pointers that "look safe", keep a fallback that
aliases the sender's memory, or special-case `*byte` — it fails for the same
reason `*Msg` fails, one level down.

**Fixtures.** Three are already written and untracked in `tests/restrictions/`,
because they fail until the change lands: `reject_chan_pointer.mx` (`chan *byte`,
the canonical case), `reject_chan_pointer_value.mx` (`chan *Msg`),
`reject_spawn_pointer_param.mx` (a spawn parameter `*Msg`). Commit them with the
change. Also update `reject_chan_opaque_pointer.mx`'s `// expected:` header,
which is already changed to `cannot cross a domain boundary`, and keep
`tests/regressions/should_compile/chan_value_elements.mx` (committed) as the
should-pass case: `chan []byte`, `chan [4]byte`, `chan struct{ b []byte }`.

**Migration: six sites use a pointer channel element.**

| file:line | shape |
| --- | --- |
| `src/net/http/filetransport.mx:66` | `() (rpopulateResponse *populateResponse, rresponse <-chan *Response)` |
| `:69` | `ch: chan *Response{}` |
| `:88` | field `ch chan *Response` |
| `src/net/http/roundtrip_js.mx:171` | `respCh = chan *Response{1}` |
| `src/net/net_fake.mx:646` | field `timer chan *time.Timer` |
| `:652` | `timer: chan *time.Timer{1}` |

Send the value, or a slice of the data the message needs; a timer crosses as the
id it carries, not as the object.

- `filetransport.mx`: the channel only signals that the response is ready —
  `rw.finish()` runs after `ServeHTTP` returns and `pr.res` is reachable through
  the writer. Replace `ch chan *Response` with a signal (or with nothing: the
  `sentResponse` flag already guards the send), and return `rw.res` directly.
  `Response` cannot cross by value: it holds an interface and a map.
- `net_fake.mx`: `timer chan *time.Timer` is a one-slot mutable cell used as a
  lock in Go. One domain is one thread, so it is a plain field
  `timer *time.Timer`, and `Reset` keeps the value in the field instead of
  putting it back on a deferred send. Watch the `d < 0` path: the deferred
  `<-dt.expired` becomes an explicit receive after the timer is armed, on both
  return paths.
- `roundtrip_js.mx`: read the file before deciding; the channel may be able to
  carry only what the caller needs.

**Gate.** build, 15/15, fixpoint, census unchanged or lower; the two should-fail
fixtures and the should-pass one; `grep -rn 'chan +\*' src/ _mxc_stage4/`
returns nothing.

---

## 3. Nano has no `push`

**Rule.** `push` is not in the nano grammar. Nano builds a slice by sizing it,
filling it by index, and shrinking to the used length with `resize`. `resize`
and `pop` remain, because neither has a growth decision and both have exactly
one definition. Full Moxie keeps `push` and it may grow; `src/` and
`src/runtime/` keep it. The compiler's own source must not.

**Why.** A subset removes constructs, it never redefines them. A nano `push`
that cannot grow would be a second definition of the same name, and the same
line would mean different things in the two dialects.

**Scope.** `_mxc_stage4/` 580 sites; `pkg/` 117 sites **if `pkg/` is nano —
decide once and record the decision in the commit that applies it.** `src/`,
`src/runtime/` and the language are untouched: `push` still compiles for users,
and the audit is a source check, not a language rule.

### The rewrite, in order of preference

1. **Bound path first.** When the count is visible, one allocation, no copying:

   ```
   // before
   out := []T{:0}
   for ... { push(out, x) }

   // after
   n := <bound>
   out := []T{:n}
   k := int32(0)
   for ... { out[k] = x ; k++ }
   out = resize(out, k)
   ```

   Measured shapes: hex and base encoders `2 * len(src)`
   (`compile_exports.mx:254`); split loops `len(s) + 1` parts
   (`compile_exports.mx:228`); field and parameter walks `NumFields()`,
   `Params.Len()`; the 9 spread sites fill in a loop, or use a slice literal
   when the contents are static.

2. **Explicit grow, when no bound is cheap.** Nano grows by allocating, copying
   and replacing the slice value — no `unsafe` needed for the slice itself:

   ```
   // grow s to at least want, geometrically
   n := 2 * cap(s)
   if n < want { n = want }
   nb := make([]T, n)
   copy(nb, s)
   s = resize(nb, len(s))
   ```

   and a former push becomes:

   ```
   s = resize(s, len(s)+1)
   s[len(s)-1] = x
   ```

   **The growth must be geometric (`2 * cap`), never `len+1`.** A `make` of
   exactly `len+1` per element is `push` spelled badly, and at 580 sites it is
   quadratic. `copy(nb, s)` is allowed under the parameter rule: `copy` is the
   builtin with a declared output, written from zero.

3. **A raw-arena variant exists and is the fallback where the element type is a
   struct the allocator must zero the same way the emitter does.** It is
   `_mxc_stage4/compile_exports.mx:5` that already imports `runtime`, and the
   bootstrap break was `pkg/mxutil` (a dependency of the loader), not the
   compiler itself, so the compiler package may do this:

   ```
   // grow s to newCap, keeping len(s) elements
   np := runtime.alloc(uintptr(newCap)*unsafe.Sizeof(T), nil, nil)
   copy(unsafe.Slice((*T)(np), len(s)), s)
   s = resize(unsafe.Slice((*T)(np), newCap), len(s))
   ```

   Mirror the nulls the emitter passes to `runtime.alloc` so the arena sees the
   same call the compiler's own lowering produces. `unsafe` here is exactly for
   the header.

4. **The counting pass is a special case**, not the default: use it when a bound
   is cheap to count but expensive to over-allocate. Two loops, never one
   growable.

**No generics in nano, so the helper is per element type** — `[]byte`,
`[]string`, `[]SSAValue`, and the handful of others the compiler actually
builds. The 580 sites *call* the helper; they do not inline it. That keeps the
`unsafe` surface at the helper count instead of the site count, which is the
whole reason a helper is worth writing.

### Staging

1. Add `scripts/nano_audit.sh`: grep for `push` in `_mxc_stage4/` and the agreed
   `pkg/` set. Not wired into the build yet. It prints the count.
2. Convert one file per commit. The count is the gate and it must fall. No
   commit mixes conversion with a behaviour change.
3. When the count is 0, wire the audit into the build and into the fixpoint job.

### Gate

- Every commit: builds, 15/15, census unchanged or lower.
- **The census gate changes for this work.** It cannot say "unchanged or lower",
  because growing in nano is growth by `unsafe`, on purpose. It becomes: push
  count 0, `unsafe` references up by the number of helpers, that number recorded
  in the commit body and explained. A rise of one per helper is a review
  surface; a rise of 580 would mean the helper was not used.
- Final: the 1G fixpoint holds with the audit wired in.
- `grep -rn '\bpush(' _mxc_stage4 pkg/` returns 0.
- User code using `push` still compiles.

**Do not** add a nano-specific `push`, growing or otherwise; change `push`'s
growth semantics in full Moxie; make `push` a compile error in the language; or
convert a builder by allocating per element.

---

## 4. Hazard the subslice rule creates, and how to close it

The subslice operator now copies, for every base type (landed in `80967429`:
`emitSliceOp` in `ir_emit.mx`, mirrored in `legacy/compiler/compiler.go`). A
slice expression passed to a function that writes its parameter now writes a
copy, silently, and no compile error can catch it until the language can declare
a writing parameter.

Work to do, in this order:

1. `grep -rn '([a-zA-Z0-9_.\[\]]*\[[^]]*:[^]]*\])' src/ _mxc_stage4/ pkg/` for
   call arguments matching `x[...:...]`, then read the callee. Repair by passing
   an owner, or by taking an explicit offset plus a length, or by having the
   callee return the value.
2. Confirm the claim about the 27 pointer-to-array conversions in `src/runtime`:
   they are index expressions, not slice expressions, so the copy path is not
   reached by them. Check the emitted IR, not the source.
3. New behaviour tests: `s := b[1:3]; b[1] = 9` leaves `s[1]` unchanged;
   `s[1] = 9` leaves `b[1]` unchanged; `p := &arr; s := p[1:3]; p[1] = 9` leaves
   `s[1]` unchanged.

The runtime code that manipulates frame headers keeps using unsafe pointer
arithmetic and indexing, which is a visibly different operation with a visibly
different cost. No view builtin: if a no-copy primitive is ever wanted it is a
named operation with its own review.

---

## 5. Environment, and the traps that cost time

- **Build commands.** From the repo root, `export MOXIEROOT=$(pwd)`.
  `./legacy/moxie build -a -no-main-arena -o <bin> ./_mxc_stage4` (legacy runs
  unboxed: it is the Go bootstrap and cannot check its own cgroup). Everything
  the compiler produces runs through `scripts/moxbox.sh` (1G, two CPUs); the
  compiler refuses to run outside it. `bash tests/unitrun.sh …` — the script is
  not executable. `scripts/snapshot.sh` prints head/dirty/compiler/escapes;
  run it at the start of a stint and before each commit.
- **Local `go` needs `GOROOT=/opt/go1.25.3`.** The environment exports
  `GOROOT=/home/mleku/go`, which has no `src`, and every `go` command fails with
  "package fmt is not in std".
- **The installed LLVM glue was stale.** `~/.local/share/moxie/llvm-glue/libmoxie-llvm-glue.so`
  was from June and lacked `MoxieConstRealGetBits`, so any build that reached a
  float constant died with `missing symbol`. It was replaced with the repo's
  `llvm-glue/libmoxie-llvm-glue.so` (backup kept as `.jun3` beside it). If a
  fresh machine shows that message, that is the file.
- **The migration tool.** `legacy/tmp/migrate` (gitignored, Go, in the legacy
  module) did the tree migration: it parses each file with `mxtext`'s pre-parse
  rewrites plus `legacy/syntax`, classifies declarations from the token stream
  and emits line edits, and rewrites text `+` to `|`. Its `-assign` mode
  (`+=` → `x = x | …`) used a *line* heuristic — "a string literal appears on
  the line" — and produced five false positives that computed garbage while
  compiling (`hdrLen` in `main.mx`, `n` in `net/url/url.mx`, `cookieCount`,
  `cur` in `mime/encodedword.mx`, `nDst` in the vendored `transform`). They were
  found and reverted; if the tool is ever used again, the text test must be on
  the RHS expression, never on the line.
- **Keyword tables.** Both compilers use a perfect hash over the keyword set
  (`pkg/syntax/scanner.mx`, `legacy/syntax/scanner.go`, 128 slots,
  `b[0] ^ (b[1] + len(b)*41)`). Adding a keyword means recomputing the
  coefficients and the `token_name`/`token_index` tables in *both* compilers
  (stage4 has two copies of `idx`: `pkg/token/tokens.mx` and
  `pkg/syntax/scanner.mx`; legacy's stringer in
  `legacy/syntax/token_string.go` also carries the `_ = x[...]` bounds block,
  which must be regenerated by hand). A collision panics at startup, which is
  the good failure.
- **A keyword must be in the scanner's nlsemi set** if it can end a statement
  (`1<<Break|1<<Continue|1<<Return` plus whatever is added). `iota` needed it.
- **Legacy is a different parser.** It never sees `enum`: `RewriteDeclForms`
  (`legacy/mxtext/rewrite.go`) rewrites `enum (` to `const (` and inserts the
  `var` the Go grammar wants at column 0 of a binding. That pass also holds R1,
  R2 and R3 for the bootstrap, and it reports `line:col` which `parseFile` wraps
  with the path.

---

## 6. Recorded numbers

From before this change set, for orientation only — they are not a baseline:

- census: compiler 354 (0/1/351/2), runtime 69 (0/3/0/66), closure 576
  (0/68/396/112).
- M0 fixpoint at 1G, before this change set: `s2 == s3 == 28983aad…`, `117s` and
  `188s` for the two stages timed, `rss=704MB / arena_net=615MB` and
  `660MB / 590MB`.
- This change set: `legacy` → stage4 with `-a` takes `1m51s`, RSS under 250MB,
  exit 0, three times.
- This change set: the stage4 self-build at 1G ran 30+ minutes at 100% CPU at
  ~230MB RSS and was still inside the `main` package when killed. Unexplained;
  see part 0.

---

## 7. Order of work

1. Part 1: gate the landed change (build, 15/15, fixpoint, census). Fix what
   falls out of it. Nothing else is worth doing while the base is unverified.
2. Part 2: the boundary rule. Small, self-contained, has its fixtures written.
3. Part 4: the subslice hazard audit. It is a reading task and it closes a
   silent-write class introduced by part 0.
4. Part 3: `push`, staged, one file per commit, starting with the audit script
   and the decision about `pkg/`.
