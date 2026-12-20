# Open defects after the array sweep

## 0. The compiler corrupts strings, and it did before this session

**Read this first. It is the root cause of the test failures below, and it is not
a regression from the array sweep.**

**Evidence.** A worktree at `3831f833` - the commit the last passing feature
binary was built from - fails its own build with

    src/time/sys_unix.mx:28: linker could not find symbol <garbage bytes>

and the same commit built a working binary hours earlier. The same fault shows up
as `retPointeeDies(p=0x6e7d727470202c7b)`, where the "pointer" is the ASCII text
`n}rtp ,{` (R232), and as the `//:embed` false positive that started R196-R197.

**What this means for the other defects.** Anything that reports a symbol, a
member name or a pointer holding text is this fault, not a separate bug. Six
candidates were eliminated by build-and-test before this was understood (R229-R243),
and none of them was the cause: the variable is not the source, it is the run.

**Where to look.** The corruption is in the compiler's string handling - the
symbol table, the member tables and the return codec all read names that were
written correctly earlier in the same process. Rounds 166-197 tried five
instruments (member keys, string constants at push and at write, `strstale`,
`strHash`) and all came back negative; that negative result is itself the clue, and
it is recorded in `docs/decisions.md` under those rounds.

**Do not** treat the four defects below as independent until this is fixed: three
of them (the `arrays` segfault, the `x509`/`bip39` failures, the member-name
reports) are plausibly this one.

**It is deterministic.** The instrumented runs printed the same pointers on every
attempt (`0x721d87b76e70`, `0x721d7f940774`, `0x7fffde6f4058` recur exactly), and
the crash is at the same frame every time. A race would vary; this does not. So the
fault is a lifetime or aliasing error, not a scheduling one.

**That narrows the mechanism to one shape**, which is the one the language rules
warn about: a callee stores a pointer or slice into its own frame arena, the return
protocol does not relocate it (or relocates it wrongly), `FnArenaPopFree` releases
the frame, and the next allocation in that region is a string. The garbage is then
whatever was written there - which is why the "pointer" reads as ASCII and the
"symbol name" reads as bytes.

**The instrument that would confirm it** is a check in `FnArenaPopFree` or in the
return path that reports any surviving pointer whose address lies inside the frame
being freed. The runtime already has the frame's bounds at that moment; nothing
else in the compiler does.

**Three runtime reads, and the stability logic itself is correct.** `FnArenaPush`
stores the new arena at `fnStack[fnTop]` *after* incrementing, so
`codecIsStableArenaAddr`'s `fnStack[fnTop]` really is the current frame - no
off-by-one. `codecRetStable` sets `codecRetTransient = true` around the emission
and restores it, so the "top frame is transient" branch does run at a return. The
mechanism is therefore not a missing case in the stability decision.

**The emitter's fast path is correct by inspection, so the backtrace reading above
was over-confident.** `ir_deepcopy.mx:1155-1166` generates, for a single result
that needs a codec:

    %ffh = alloca <elt>
    store <elt> <val>, ptr %ffh
    %ffr = call i1 @runtime.codecRetStable(ptr %ffh, ptr <type descriptor>)

The first argument is a stack `alloca`, exactly as the runtime expects; the type
descriptor is the second. So `codecRetStable(ptr=0x216e68 <reflect/types.type:...>)`
in the gdb output cannot be this call site's first argument, and gdb's argument
rendering is not trustworthy here (the same frame shows `tp=<optimized out>`).

**The next step is a reliable capture, not another reading of gdb:** instrument
`codecRetStable` itself to print `ptr`, `typ` and the first word at `ptr` on every
call, then run the case and look for the call whose first word is text. That
answers "which call site passes what" without depending on debug info.

**Tried, and the filter was wrong.** The instrument printed when the first word
exceeded 2^40 and its low byte was printable; an aligned heap pointer such as
`0x000077465ec50850` has low byte `0x50` (`P`), so it matched **1,923,049 times**
and told us nothing. Reverted.

**The filter must test alignment, not one byte:** text is unaligned and has several
consecutive printable bytes, while every real pointer here is 8-aligned. The
condition to use is `uintptr(p)&7 != 0 && fourPrintableBytes(p)`. That is the next
instrument, and it is one build away.

**Captured, once.** With the alignment filter the instrument fired exactly one time
before the crash:

    codecRetStable: text word 0x6e7d727470202c7b at 0x0000709a03064710 typ 0x0000000000216f80

and the type descriptor resolves, in the compiler binary's symbol table, to

    0000000000216f80 r reflect/types.type:pointer:named:moxielang.dev/pkg/types.IfaceMethod

So the returning function is one that yields `*types.IfaceMethod` - `TCInterface.Method`
or `TCInterface.ExplicitMethod`, which have the same signature and both index a
slice - and its return slot, at an arena address, holds `n}rtp ,{` instead of a
pointer. The instrument prints nothing for the failing iteration because the crash
happens inside the same expression it was instrumenting: `println(...,
ifaceT.Method(i))` calls the method that dies.

**Next instrument, and it is the one that names the instance:** validate inside
`TCInterface.Method` itself before returning. **Done, and it changes the reading
again:**

    Method: text elem i= 0  n= 2  cap= 2  m= 0x000077dd56cd88b4

fired **236 times**. Three facts follow:

- the **header is sound**: `n=2`, `cap=2` - the slice is not corrupt, so the earlier
  "header corruption" hypothesis is dead;
- the element is an **unaligned heap address** (`...b4`, 4-aligned, in the `0x77dd`
  heap range), not text and not a pointer to an `IfaceMethod`;
- it happens constantly, not once, so `AllMethods[0]` is written wrongly for every
  interface whose methods are built this way.

**`AllMethods` is filled by `types.NewTCIfaceMethod`, which returns
`(&IfaceMethod{})`.** An `IfaceMethod` is a string and a pointer, 24 bytes, so a
correct allocation is 8-aligned; `...b4` is not. Either the arena returns an
under-aligned address for this size, or the pointer is into string data. Note that
`(&T{})` is exactly the pattern **legacy rejects outright** (R213), which is the
strongest hint in the whole hunt that the pattern is not merely unusual here.

**The next measurement is one line in the allocator, not another instrument:**
print the returned address and size in the allocation path for a 24-byte object,
and compare its alignment with the 8 the type requires.

**The allocator is not the source.** `align` on this target is
`(ptr + 15) &^ 15` - sixteen-byte alignment - and `arenaAllocRaw` bumps by the
aligned size, so every arena object starts 16-aligned and the cursor stays that
way. An address ending in `b4` **cannot be an arena allocation at all**.

**That leaves one arithmetic shape:** `0x...b4` is what you get from a correct base
plus an offset of 4 - either a four-byte stride where eight is required, or a
struct field offset applied to a pointer that is already the object. `AllMethods` is
`[]*IfaceMethod`, so the stride must be 8; a stride of 4 would put element `i` at
`base + 4i` and land inside the previous element's first field - which is a string
pointer, i.e. a heap address, i.e. exactly what was printed.

**And the offset is in the HEADER, not in the index.** The instrument printed
`i=0` with `m=0x...b4`; for `i=0` the element address is the slice's data pointer
with nothing added. So the slice's **data pointer itself** is four bytes into an
object, while `len` and `cap` are correct (2 and 2). A correct header with a
mis-aligned data pointer is what you get when the header is READ from the wrong
offset in a struct - i.e. when `t` (the `*TCInterface`) is itself at the wrong
address, or `AllMethods`' field offset is off by four.

**So the question is now about `t`, not about indexing:** who produced the
`*TCInterface` whose `AllMethods` reads four bytes early? The callers are
`collectIfaceMethodInfo` (from `emitIfaceAssertOK`) and the embedded recursion
through `types.AsTCInterface(types.SafeUnderlying(...))`. An `unsafe.Pointer`
conversion or a field offset applied twice would produce exactly this.

Two compiler defects remain. Both have a file, a line and a mechanism; neither
has a fix. This page is the handoff: it says what is known, what was ruled out,
and where the next session should start.

## 1. Generic instantiation breaks named-type identity

**Symptom.** `crypto/bip39`, `crypto/x509`, `crypto/ec/schnorr` and
`crypto/bip32` fail to compile:

    nist.mx:81 in (*nistCurve).fipsGenerateKey: cannot use value of type
    *crypto/internal/fips140/ecdh.PrivateKey as
    *crypto/internal/fips140/ecdh.PrivateKey in return statement

The same type name appears on both sides. Two distinct type objects exist for
one named type.

**Where.** `src/crypto/ecdh/nist.mx:81` returns `ecdh.GenerateKey(...)`. The
first error line names the enclosing instantiation:
`NewPrivateKey___crypto_internal_fips140_nistec.P256Point`, so the mismatch is
between the type as imported normally and the type as seen through the
instantiation's substitution.

**Ruled out.** A stale package cache: `-a` (fresh cache) reproduces it exactly.
A missing file: `src/crypto/ecdh/nist.mx` exists; the `nist.mx` in the error is
that file, not `crypto/internal/fips140/ecdh/`.

**Could not be narrowed further in this environment.** The discriminator - build
the package without `test` and see whether the failure is in its code or only in
its `_test.mx` files - was attempted both ways and neither reached the type
checker: in parallel the scope is killed at 1 GB, and with `-j 1` the build sat
on `mxutil` for fifty minutes with no progress line. The failure is therefore
known from `test` builds only.

**Not the cause.** `ssa_builder.mx:3251` (`instantiatedUnder`) returns `t`
unchanged for a named type with no type params of its own, and
`substTypeIn`'s named branch (`ssa_builder.mx:12150`) also returns `t` when
nothing is substituted. So the rebuild is upstream of both - look at the
typechecker's instantiation, where an instantiated signature may be built in a
fresh scope and re-create imported named types.

## 2. wasm backend: multi-return aggregate type mismatch

**Symptom.** `moxie build -target js/wasm` fails in the LLVM backend:

    runtime.ll:38035:3: error: instruction forward referenced with type
    '{ i1, i32, i8 }'

**Where.** Inside `runtime.printfloat32`, in the lowering of
`for _, c := range buf` over a `[]byte`:

    %t155 = insertvalue {i1, i32, i32} %rn53, i32 %rn49, 2
    %t156 = extractvalue {i1, i32, i8} %t155, 0

The write side builds `{i1, i32, i32}`, the read side expects `{i1, i32, i8}`.

**Ruled out.** A nil signature in `emitReturn`'s `rtSegs` construction
(`ir_emit.mx:3826`): an instrument showed `sig` is present, and
`resolveResultType` returns the declared type - which is `i32` at that slot. So
the callee's declared third result is int32 where the range consumer expects the
element type (byte, i8). The defect is in whatever declares that 3-result
signature, not in the aggregate rendering.

**Method notes for reproducing.**
- The compiler deletes its build directory on failure and has no
  keep-intermediates flag. A watcher that copies the LARGEST version of
  `runtime.ll` as it grows works; copying the first version captures a
  mid-write snapshot with no globals.
- Check the target triple before drawing any conclusion from a captured `.ll`.
  An x86 module compiled with `--target=wasm32` fails on
  `__builtin_return_address` for reasons that have nothing to do with the
  wasm build.

## 3. `//:embed` - fixed in legacy (R214)

**Was.** `legacy/moxie build ./src/crypto/ec/schnorr` failed at
`p256_table.mx:15:4: //go:embed only allowed in Go files that import "embed"`,
because `//:embed` was implemented in stage4 alone (R141/R142).

**Fix.** Legacy already had embed support (`extractEmbedLines` and
`createEmbedGlobal` in `legacy/loader`), gated on Go's rule that the file import
`embed`. Moxie has no such package, so the gate did not apply: the loader now
rewrites `//:embed ` to `//go:embed ` as it reads each source file, and the
`import "embed"` requirement is gone. No byte-literal expansion is needed on the
legacy side; one implementation of the read, two spellings of the directive.

**Verified.** Legacy now gets past `p256_table.mx` and reaches
`bigmod/nat.mx`, which is the next divergence rather than the same one.
## 4. Legacy loses untyped-constant-ness at package level

**The entry point, traced to one line.** `src/math/bits/bits.mx:17` declares
`uintSize = 32` with no keyword and no type; `UintSize = uintSize` (line 20) and
`_W = bits.UintSize` (`bigmod/nat.mx:14`) follow it. All three are untyped
constants in Go. The loader classifies every keywordless package-level `Name =
value` as a VARIABLE, so each takes Go's default type for an untyped constant -
`int` - and Moxie has no `int`. From there `_W` is used as `t += _W` (uint32) and
`int32(n % _W)` in the same file, so no single explicit type can satisfy both; the
declaration has to stay untyped, which means it has to be a constant.

`const` does not exist in Moxie source - no file under `src/` uses the keyword - so
the loader is the only place that can decide, and the rule it needs is: a
keywordless package-level declaration whose value is a CONSTANT EXPRESSION is a
constant, not a variable. R224 tried a syntactic version of this and broke the
bootstrap on `uint64(DirentNameOff)` (a conversion of a variable, not a constant)
and on `bytealg.mx:15 MaxLen (variable of type int32) is not constant`. The
classification must ask go/types whether the expression has a constant value, not
guess from its shape.

**Original report follows.l

**Symptom, four times over.** Legacy rejects stdlib files that stage4 accepts, and
every instance is a package-level declaration with no type:

| file | declaration | legacy error |
| --- | --- | --- |
| `sha1.mx:22` | `BlockSize = 64` | (accepted, but the same class) |
| `sha1.mx:110` | `d.len % chunk`, `chunk = 64` | `mismatched types uint64 and int` |
| `nistec/p224.mx:17` | `p224ElementLength = 28` | `invalid array length` |
| `bigmod/nat.mx:14` | `_W = bits.UintSize` | `t += _W (mismatched types uint32 and int)` |

**Minimal repro (five lines, legacy only so far).**

    package main

    _W = 32

    func main() {
    	var t uint32
    	t += _W
    	println("t:", int64(t))
    }

`legacy/moxie build` reports `main.mx:7:2: invalid operation: t += _W (mismatched
types uint32 and int)`. Stage4's behaviour on the same file was not captured: the
boxed build of it ended in the codec's large-block failure (R206) before reaching
the type checker, so the divergence is confirmed on the legacy side only.

**Cause.** In Go these are untyped constants: `_W = bits.UintSize` inherits
`bits.UintSize`'s untyped-constant nature, so `t += _W` and `n % _W` are legal
against a `uint32` operand. Legacy treats the declaration as a typed variable of
type `int`, which is why every one of these sites is a mismatch and why the same
`int` appears in each message.

**Where to fix.** The declaration is parsed and typed by the patched GOROOT that
`legacy/build.sh` assembles in `/tmp/moxie-goroot`: `build/patch-gotypes.go`
rewrites `go/types` (it is what enables string=[]byte unification), and that is
where a typeless package declaration becomes an `int`. The change is to keep it
an untyped constant when its initializer is a constant expression, which closes
all four sites at once. Note the chain in the source: `bits.mx:17` declares
`uintSize = 32` and `bits.mx:20` declares `UintSize = uintSize`, both typeless, so
the untyped-ness is lost at the first of them, not at the use site.

The GOROOT patch is cached and keyed on `build/patch-gotypes.go`'s hash, so
editing that file invalidates the cache and the next `build.sh` rebuilds it.

**The exact site.** `legacy/syntax/parser.go:770` (`func (p *Parser) varDecl`). It
builds a `VarDecl` for both spellings - `Name Type = expr` and `Name = expr` -
and the typeless one is the bug: Moxie has no type-less variable, so a package
declaration without a type is a constant. The change is to build a `ConstDecl`
in the `p.gotAssign()` branch that follows the name list, for top-level
declarations only (a `Group == nil` check), because Moxie forbids a const inside
a function.

**The fix is not a one-line branch change, and this is the measurement that says
so.** A sample of the 1254 typeless declarations contains initialisers that are
NOT constant expressions and must stay variables:

    _supportedVersionsListTable = []uint16{ ... }   // composite literal
    _cipherSuitesPreferenceOrderTable = []uint16{ ... }
    defaultCurvePreferencesTable = []CurveID{ ... }
    yes = choice(1)                                  // call

So the parser cannot decide by syntax alone in the general case, and the two
spellings that look alike are not alike: `uintSize = int32(32 << ...)` is a
CONVERSION and therefore constant, while `yes = choice(1)` is a CALL and is not -
both are `CallExpr` in the AST. Deciding needs the type information that
`go/types` has and the parser does not, which makes this a design choice:

- ~~a parser heuristic~~ - **tried and reverted (R224).** Making a top-level
  typeless declaration a `ConstDecl` when its initialiser is syntactically
  constant fixed the five-line repro (legacy then printed `t: 32`), and broke the
  bootstrap in two places: a conversion such as `uint64(DirentNameOff)` is not a
  constant expression, and `bytealg.mx:15` declares `MaxLen` as a typed variable
  that another declaration then referenced from a const position - `MaxLen
  (variable of type int32) is not constant`. The parser cannot tell a name that
  is a constant from a name that is a variable, so no syntactic rule is correct.
  The change is reverted and the tree rebuilt. - **note that
  `legacy/syntax` has its own AST and it does not use the `go/ast` node names**:
  `nodes.go` has no `UnaryExpr`, `BinaryExpr` or `StarExpr`, so a helper written
  against `go/ast` will not compile there. Read `nodes.go`'s expression types
  first; the one I wrote from memory did not build and was reverted; or
- parse as a var, and let the loader re-emit the declaration as a const once
  `go/types` has proved the initialiser constant - which is the correct place,
  and more work.

**The risk, measured.** `grep -rhE '^[A-Za-z_][A-Za-z0-9_]* = ' src/ --include=*.mx`
finds **1254** such declarations. Most are constant expressions
(`hwcap_ASIMDRDM = 1 << 12`, `uintSize = int32(32 << (^uint32(0) >> 63))`), but any
one of them that is a call, a slice literal or a channel would stop compiling as
a const. That is why the change needs a full `-a` bootstrap plus the package
tests to validate, not a spot check.

The AST rewrite pass that runs before type checking is `legacy/mxtext/rewrite.go`
(3912 lines). It handles `*ast.ValueSpec` at lines 941 and 1195 and has a
`token.CONST` path at 1223, so the decision point is in there: a typeless
package-level `Name = expr` should become a const when `expr` is constant, and
currently does not. Read those three sites before anything else - the file is too
large to audit whole.

**Do not** fix this by typing 45 sites in `nat.mx` or converting each arithmetic
expression: the divergence is upstream of the source, and stage4 already agrees
with Go.


## 5. Compiler segfault: text bytes in a pointer slot (`arrays/substitute_compare`)

**Minimal repro (fifteen lines, and it hangs or crashes the compiler).**

    package main

    import "unsafe"

    type T struct {
        A int32
        B []byte
    }

    func main() {
        select {
        case <-shutdown:
            return
        default:
        }
        println("sizeof", int64(unsafe.Sizeof(T{})))
    }

`mxc-feat-b build` on this hangs in SSA (`parseAtom`, 320 MB rss, ten minutes
without progress); the same program with `unsafe.Offsetof(v.B)` added instead
segfaults at 139. **A struct whose first field is four bytes and whose second is a
slice is enough** - no generics, no interfaces, no crypto.

**That is the shape of `TCInterface`:** `TypeTag typeapi.TypeTag` (an `int32`)
followed by `XMethods []*IfaceMethod`. If the compiler lays out the slice at offset
4 instead of 8, every field after it is four bytes early, which is exactly the
`base + 4` seen in the instrument below.

**It is a sovereign-arena defect, and `-no-sov` is why nobody sees it.** A compiler
built with `legacy/moxie build -a -no-sov ./_mxc_stage4` runs the repro correctly
(`a 7 len 2`); the same tree built with plain `-a` segfaults on it.
`scripts/feature_pair.sh` builds both pair binaries with `-a -no-sov`, so the
sovereign path is exercised by nothing in either suite, and R96's sovereign-on
build that worked on 2026-12-15 does not work now.

**Established by measurement on the sovereign path:**

- compaction does not run before the crash (`codecSovereignCompact` instrumented,
  zero calls), so the model's "never move a group under a live frame" guarantee is
  not what fails;
- the arena cursor could be left at four mod sixteen by the region-repack
  (`da.regions[].off = top[r] - base[r]`), which is now fixed with `align`; the
  crash survives that fix, so the misalignment was real but not the cause;
- the crash is the return path of `TCInterface.Method`, whose result slot holds
  text instead of a pointer, and the type is
  `reflect/types.type:pointer:named:moxielang.dev/pkg/types.IfaceMethod`.

**The leading hypothesis, and it is a gap in the model rather than a bug in the
codec.** A sovereign arena is keyed by the receiver's ADDRESS (`domainRoot.
sovereignRoot`). `sovRekeyRelocated` exists to move that key when the receiver is
relocated - and it has **exactly one caller**, in the sovereign compaction path
(`alloc.mx:3940`). The **return protocol never calls it**: when a self-mutating
value is deep-copied into the caller's arena at a return, the copy has a new
address, the group stays keyed by the old one, and any slice or pointer the copy
holds still points into the original's sovereign data. If the original then dies,
that data is reclaimable and the copy reads whatever is written there next - text,
in the case measured.

So the question the next session should answer first is a design one: **may a
self-mutating value cross a return by copy at all?** Either it must not (the
protocol should keep it by reference and rekey), or the group must travel with the
copy. Everything observed is downstream of that choice, and `-no-sov` hides it
because without a sovereign arena there is no group keyed by an address to lose.

**Refinement: the return protocol is not at fault, recycling is.** `codecSovDataLive`
(`codec.mx:361`) returns **false unconditionally** - its body is two guards and
`return false`, with a comment saying a returned pointer into a receiver group used
to become a stable alias and that "until holders are tracked, copy the value
instead". So sovereign data IS copied across a return, and the copy is faithful.
Which means the bytes in the sovereign arena were already overwritten **before** the
copy was taken.

Compaction does not run (measured), so the writer is **group recycling**: the data
arena is released when its receiver dies, and an `IfaceMethod` allocated in
`irEmitter`'s sovereign arena and stored in a `TCInterface` that outlives the
emitter is exactly the shape that then reads reused memory.

**That is an authoring violation of the model, not a runtime bug.** The model's own
rule is that a mutating method's direct allocations persist for the life of the
receiver, and that scratch or escaping state belongs in a free function with its own
frame. `ir_descriptors.mx` builds `IfaceMethod`s inside a method of `irEmitter` and
files them in long-lived interface type data. The restriction rule does not catch
that shape, which is why it survives to runtime.

**The fix cannot be a hoist, and this is the model's real gap.** Hoisting the
allocation into a free function does not help: the helper's return is relocated into
the CALLER's arena, which is the sovereign one, and a free function's own frame dies
at its return. **A mutating method has no way to allocate data that outlives the
call** - there is no `RootAlloc`/`PersistentAlloc` entry point in the runtime (grep
finds none), and the authoring rule "push the heavy work into a helper" only covers
scratch, not state the method must keep.

**Two ways out, and the choice is a design decision:**

1. **Add the escape hatch.** A runtime entry point that allocates in the root arena
   (`PersistentAlloc(size, td)` or equivalent) and is callable from Moxie code. A
   method that must build long-lived data uses it; everything else keeps the current
   rule. This is the smaller change and it matches the model's existing root-arena
   lifetime for package-level state.
2. **Make the restriction reject the shape.** Teach `restrict.go` that a value
   allocated in a mutating method and stored into a receiver field that outlives the
   call - or returned through a pointer that is filed in long-lived type data - is
   the same violation as a per-iteration literal. This is the larger change and it
   would flag a lot of the compiler's own code at once, which is why R96 left the
   analogous hole open.

Either way the compiler's `ir_descriptors.mx` has to change, because it currently
files `IfaceMethod`s built inside a method of `irEmitter` into interface type data
that outlives the emitter.

**Instrument discipline for the next attempt:** an instrument in the allocator must
not allocate. A `println` inside `arenaBump` re-enters `arenaBump` through
`printstring`; that cost a build and produced a backtrace that looked like a new
fault.

**Current state, read this before the narrative below.** The fault is an element
address computed as **base + 4** where it must be **base + 8i**: `t.AllMethods[i]`
hands back `0x...b4`, an address four bytes into an object, and the caller then
reads a string pointer where it expects an `IfaceMethod`. Eliminated by
measurement: the slice header (`n=2 cap=2` is sound), both writers of `AllMethods`,
the arena allocator (16-byte aligned, so `b4` is not an allocation), the stability
decision and its call site, the three-stdlib-edit hypothesis, the R167 guard, the
cache and the environment. What remains is the lowering of `t.AllMethods[i]` or an
`unsafe.Add` on that slice. The narrative below is the order the evidence arrived
in; where it contradicts the paragraph above, the paragraph above wins.

**Symptom.** The features suite regressed: `arrays/substitute_compare` and
`arrays/reject_decl` fail, the first with SIGSEGV (139) in compiler B.

**Backtrace, which is the whole value of this section.**

    #0 runtime.retPointeeDies (p=0x6e7d727470202c7b, tp=2190952)
    #2 runtime.codecRetStableInner
    #3 runtime.codecRetStable
    #4 (*types.TCInterface).Method
    #5 main.collectIfaceMethodInfo
    #6 (*main.irEmitter).emitIfaceAssertOK
    #7 (*main.irEmitter).emitTypeAssert

`0x6e7d727470202c7b` is ASCII: `n}rtp ,{`. A field that must hold a pointer holds
eight bytes of text, and the return protocol dereferences it.

**How to reproduce the backtrace** (one command, and it is faster than any
bisect):

    scripts/moxbox.sh gdb -batch -ex run -ex bt --args \
        /tmp/mxc-fixed build -o /tmp/sub ./tests/features/arrays/substitute_compare

**Eliminated by measurement.** The three stdlib edits of this session (`sha1`,
`nistec`, `bigmod/nat.mx`) reverted together; the R167 guard restored; a cold
cache (`-a`); the environment (a pre-change binary passes the case twice on the
same machine); `t.AllMethods = t.AllMethods | t.XMethods` replaced with `push`.
All still segfault.

**Where to look next.** The garbage is *used* at `TCInterface.Method` and is
already present in `t.AllMethods[i]`. The writers of that slice are:

- `pkg/types/tc_types.mx:671` - `t.AllMethods | t.XMethods` (eliminated above);
- `_mxc_stage4/ir_descriptors.mx:1095` - `ifc.AllMethods = methods`, where
  `methods` is grown by `growIfaceMethods(&methods, types.NewTCIfaceMethod(...))`
  in the loop above it.

The second is the untested one. Both are read now, and neither stores a string
into a pointer slot:

    func growIfaceMethods(out *[]*types.IfaceMethod, v *types.IfaceMethod) {
        s := *out; n := int32(len(s))
        if n < cap(s) { s = resize(s, n+1); s[n] = v; *out = s; return }
        ...

    func NewTCIfaceMethod(name string, sig *Signature) (i *IfaceMethod) {
        i = (&IfaceMethod{}); i.Name = name; i.Sig = sig; return i
    }

**The leading hypothesis is now the return protocol, not the writer.**
`NewTCIfaceMethod` builds its object with `(&IfaceMethod{})` and returns the
pointer. The return protocol is supposed to relocate that into the caller's arena;
`codecRetStable` is the fast path that instead returns a pointer AS-IS when it
believes the pointee is stable, and `retPointeeDies` is the check that is supposed
to catch the case where it is not. The backtrace is exactly that path -
`codecRetStable` -> `codecRetStableInner` -> `retPointeeDies` - and it crashed
inside `retPointeeDies` while reading `p`, which means the pointer in the return
slot was already garbage before the check could judge it.

So the question to answer next is not "who writes `AllMethods`" but "why does
`codecRetStable` treat a pointer to a callee-frame object as stable". Note also
that `(&T{})` is the pattern legacy rejects outright (R213): a pointer to a
composite literal is exactly the shape whose lifetime the protocol has to get
right.

**Refinement after reading `retPointeeDies`.** Its first act for a pointer type is
`q := *(*unsafe.Pointer)(p)`, so the crash means `p` itself was already text - and
the caller, `codecRetStableInner(ptr=0x7fffde00b710, tp=2191232)`, obtained it from
the return slot it was handed. In other words the value that `TCInterface.Method`
returned is text, not a pointer.

That shifts the suspect once more, from the pointee to the **slice header**:
`Method(i)` is `t.AllMethods[i]`, and if the header's data pointer points into
string data rather than at the element array, indexing yields eight bytes of text
without any element ever having been written wrongly. That is a header corruption,
not an element corruption, and it would explain why reading both writers found
nothing wrong with them.

**Measured.** `collectIfaceMethodInfo`'s first loop was instrumented to print
`i`, `len(ifaceT.AllMethods)` and `ifaceT.Method(i)` before using either. It fires
**53 times, and every printed element is a valid pointer** (`0x721d7f940774`,
`0x721d87b76e70`, `n` of 1 or 2). The instrumented path is not where the text comes
from.

**Second instrument, and it corrects the first reading.** Entry and `else`-branch
prints show every entry taking the FIRST loop (`nm=2 ne=2 nb=0`, depth 0) with
valid pointers, so the corrupt value is not from the else branch either.

**The real observation is that `Method(i)` is called more than once per iteration:**
the instrumented line evaluates it, and then `names.add(ifaceT.Method(i).Name)` and
`growSignatures(&sigList, ifaceT.Method(i).Sig)` evaluate it twice more. Each call
re-runs the return protocol, so the printed call can succeed while a later one on
the same iteration returns text.

**That fits the stack exactly.** The crash is in the return ENCODING of `Method`
(#3 `codecRetStable` -> #2 -> #0), not in a loop body: `Method` returns
`t.AllMethods[i]`, a pointer into the receiver's own data, which is stable and
should be passed through untouched. If `codecIsStableAddr` ever judges it unstable,
the protocol deep-copies it - and the copy of an `IfaceMethod` (a string `Name` and
a `*Signature`) is what would arrive as text.

**The three-calls hypothesis is eliminated.** Binding `m := ifaceT.Method(i)` once
per iteration and rebuilding still segfaults with 139 - and gets further first (94
instrument lines against 53), so the extra calls were not the trigger. The change
is reverted; it was a probe, not a fix.

So the question is now precise and unanswered: **why does the return protocol
decide that a receiver-owned pointer is unstable and copy it?** The next instrument
goes inside `retPointeeDies` and `codecIsStableAddr`, printing the address and the
verdict for every pointer return, and the case run under gdb. That is the only
place left that has not been measured.


## What is verified on the committed tree

**Builds, from cold, by both compilers:** `legacy/moxie build -a ./_mxc_stage4` and
`mxc-feat-b build -a ./_mxc_stage4` both return 0, the first through the modified
loader (R214/R218) and the second through the array conversions (R210/R212/R222).

**Tests, measured on the committed tree at R268/R269:** features **85 passed, 0
failed** (`tests/features/run.sh`, rc=0) and the restrictions pair **79 passed, 0
failed** (`scripts/restrictions_pair.sh`, rc=0). Plus secp256k1 4/4, math/big 4/4,
bytealg 1/1, blake2b 6/6, argon2 3/3 and chacha20poly1305 4/4 from the package
sweep; `x/crypto/siphash` has no test files.
`x/crypto/siphash` has no test files. The four packages that fail to build
(`bip39`, `x509`, `schnorr`, `bip32`) fail on defect 4.

**Sovereign arenas:** a `-no-sov` build compiles and runs; a sovereign-on build
starts and dies on any compilation (defect 5). The pair is built with `-no-sov`,
so neither suite exercises the sovereign path.

**Two defects found and fixed while hunting defect 5:** the R167 guard that skipped
every member whose name exceeded 64 bytes, silently dropping every generic
instantiation from emission (R228), and the unconditional `TBLADDR` diagnostic that
wrote fifteen lines of addresses to stderr on every run (R240).

## What is verified on the committed tree (earlier list)

- features 85/0, restrictions 79/0
- `crypto/secp256k1` 4/4, `math/big` 4/4, `internal/bytealg` 1/1,
  `x/crypto/blake2b` 6/6, `x/crypto/argon2` 3/3,
  `x/crypto/chacha20poly1305` 4/4
- `x/crypto/siphash` has no test files
- the four packages in defect 1 are the only unrun tests

## Corrections this record carries

Several conclusions were withdrawn after measurement; they are kept in
`docs/decisions.md` (R182, R196, R197, R198) rather than deleted, because the
reason each was wrong is more useful than the conclusion was.
