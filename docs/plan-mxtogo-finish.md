# Plan: finishing mxtogo

Status: active. Owner: transpiler.
Related: `docs/plan-mxtogo-targets.md` (targets, domain ABI, the arena removal),
`docs/plan-moxie-to-go.md` (the emitter).

## Status, 2026-12-25

Every work item is done and measured on the current tree: W1 (native and wasm
corpora), W3 (every package in `src/`, `pkg/` and `cmd/` either emits or has a
named structural reason why it cannot), W4 (target matrix with a named blocker
per target), W5, W6, and W2 (`cmd/moxiefmt` builds and runs on host, native and
wasm with identical output).

What the plan does not cover, and the next plan starts from, is the compiler's
own self-build: the emitted compiler still faults on an `io/fs` type assertion,
and the native compiler still needs the arena threading of
`docs/plan-manual-arena-recursion.md` before it type-checks its first package.
Both are recorded at the end of this file.

### W1 result

    native corpus (TinyGo, threads)   87 pass / 0 fail
    wasm corpus (Playwright)          87 pass / 0 fail, largest app.wasm 459702 bytes

Both on the current tree, with `MOXIE_SNAPSHOT=$PWD`.

### W3 result

Shim gaps closed while doing W1/W4/W5: `time` gained `After`, `Ticker`,
`NewTicker`, `Ticker.Stop`, `Ticker.Reset`; the runtime shim lost the manual-arena
surface; the js-only stdlib files were made to obey the global-immutability rule.
What remains is one named gap: `//:wasmimport` functions (`syscall/js`,
`jsbridge/*`) have no Go equivalent, so `net/http`'s browser path cannot build for
wasm until a host bridge exists.

## Measured on the current tree

| check | result |
|---|---|
| sweep, host (linux/amd64) | 130 pass / 0 fail |
| sweep, linux/arm64 | 130 pass / 0 fail |
| sweep, js/wasm | 124 pass / 6 fail (blockers below) |
| host corpus | 92 pass / 0 fail |
| native corpus (TinyGo) | 87 pass / 0 fail |
| wasm corpus (Playwright) | 87 pass / 0 fail |
| stdlib unit suite, host | 11 of 11 |
| stdlib unit suite, wasm | 11 of 11 |
| writes to package variables outside init | 0, and the check is now a hard error |

## What is already proven (current tree, 2026-12-24)

The workspace is the only source tree now: every harness runs with
`MOXIE_SNAPSHOT=$PWD`. The snapshot under `~/mxc-builds/` is stale by hundreds of
lines and must not be used again.

| evidence | result |
|---|---|
| sweep (`tests/mxtogo/sweep.sh`): every stdlib and `pkg/` package emits and Go-builds | 130 pass / 0 fail |
| host corpus (`tests/mxtogo/run.sh`) | 92 pass / 0 fail |
| stdlib unit suite, host (`tests/mxtogo/unit.sh`) | 11 of 11 |
| stdlib unit suite, wasm + Playwright (`tests/mxtogo/unitwasm.sh`) | 11 of 11 |

Manual arenas: `ManualArenaEnter`/`ManualArenaExit` and the scope-tagging API are
gone from the runtime, the stdlib, `pkg/types` and the transpiler's runtime shim.
`SetCurrentArena` survives for one caller only - `InitArenaRestore`, which the
compiler emits at the end of every init function - and that is out of scope.

## The work, in order

### W1. Re-baseline native and wasm on the current tree

The last green native (87/0) and wasm (87/0) runs predate the arena removal and
the switch to the workspace tree.

    MOXIE_SNAPSHOT=$PWD tests/mxtogo/native.sh tests/features/*/*/ tests/mxtogo/cases/*/
    MOXIE_SNAPSHOT=$PWD tests/mxtogo/wasm.sh   tests/features/*/*/ tests/mxtogo/cases/*/

Acceptance: both green, or every regression fixed and the reason recorded.

### W3. Shim completeness

`time` was missing `Ticker`/`After` until round 73; a Moxie program using an
unimplemented shim entry simply fails to build, and the failure names the symbol.
The shimmed packages are `time`, `syscall`, `os`, `fmt`, `errors`, `sort`,
`encoding/binary`, `encoding/hex`, `math/rand`, `internal/cpu`,
`crypto/internal/sysrand`, and `runtime` itself.

Method: compile everything that can be compiled on all three backends and treat
each missing symbol as a shim gap. The sweep already does this for host; the wasm
and arm64 sweeps in W4 extend it to the other targets.

Acceptance: no missing-symbol failure on any backend for any package in the
stdlib or `pkg/`.

### W4. Target matrix

`tests/mxtogo/sweep.sh` honours `SWEEP_GOOS`/`SWEEP_GOARCH`.

| target | how | expectation |
|---|---|---|
| linux/amd64 (host) | default | green (W1) |
| js/wasm | `SWEEP_GOOS=js SWEEP_GOARCH=wasm` | green, or gaps fixed |
| linux/arm64 | `SWEEP_GOOS=linux SWEEP_GOARCH=arm64` | builds only; no qemu on the box |
| linux/arm, darwin/arm64, windows/amd64 | same | build or name the stdlib blocker |
| anything else | a custom TinyGo target JSON | listed, not silently skipped |

Moxie's loader accepts amd64, arm64 and wasm (`GOARCH=wasm` requires `GOOS=js`).
A target the loader refuses is a loader gap, recorded as such - not a transpiler
failure.

Acceptance: a matrix table with a result or a named blocker per target, and no
silent skips.

**Result.**

| target | sweep |
|---|---|
| linux/amd64 | 130 / 0 |
| linux/arm64 | 130 / 0 (build only: no qemu on this box) |
| js/wasm | 124 / 6 |

The six wasm failures, and what each actually is:

| package | cause |
|---|---|
| `syscall/js` (reached through `net/http`, `net/http/cookiejar`) | `//:wasmimport` functions (`stringVal`, `valueGet`, `valueSet`) have no Go equivalent: the transpiler emits Go, and TinyGo compiles it to wasm without wasm imports. A host bridge is needed, not a transpiler fix. |
| `jsbridge/app`, `jsbridge/text`, `jsbridge/webgl` | same: the JS FFI layer is built on `//:wasmimport`. |
| `log/syslog` | harness artefact: the generated main names `syslog.New`, which lives in a unix-only file, so the name does not exist for js. The package itself is fine; the sweep's symbol choice is not target-aware. |

Two source fixes fell out of running the sweep per target: `evloop` is an epoll
loop with no build constraint (it now carries `//:build linux`), and the js-only
files had the same lazy-init writes the host sweep could not see (`syscall/fs_js`,
`syscall/js`, `net/http/roundtrip_js`, `net/net_fake`).

darwin and windows are not swept: the loader refuses them (it accepts amd64,
arm64 and wasm only), and the darwin syscall layer and `sysMap` do not exist in
the stdlib. That is recorded as a loader/stdlib gap, not a transpiler failure.

### W5. Global immutability, then make it an error

`checkGlobalWrites` in the emitter reports a write to a package variable outside
`init()`. The first measurement was inflated - it counted a dependency's
violation once per consumer package - and the real count is **57 distinct sites
across 24 files**. The rule has since been narrowed to what it actually bans:
a write that changes the variable's OWN storage. `x = v` always does; `x.f = v`
and `x[i] = v` do only when `x` is a value, because a pointer, slice or map header
names storage the variable points at - mutating the pointee is how a package
holds state it must build after init.

The files, by site count:

    7  src/syscall/env_unix.mx          7  src/net/hosts.mx
    6  src/net/http/chanpool.mx         3  src/net/rawdns.mx
    3  src/net/net.mx                   3  src/net/ipsock.mx
    3  src/crypto/internal/fips140/nistec/p224.mx, p384.mx, p521.mx
    2  src/x/text/secure/bidirule       2  src/net/lookup.mx
    2  src/net/http/transport.mx        2  src/net/http/chanpath.mx
    1  each: x/text/unicode/norm, net/textproto/reader, net/port_unix,
       net/mptcpsock_linux, net/interface, net/conf, net/http/csrf,
       net/http/client, net/http/internal/httpcommon, log/log, pkg/types/tc_types

Acceptance: zero reports, then the report becomes a hard emit error (a fixture
proving it refuses).

**Done.** The count reached zero - and the 57 was itself an over-count of the
same class: most sites were "the package variable is a struct value, so writing a
field is writing the variable". Each became one of two shapes:

- a lazy-init flag now lives in a pointed-to state object (`confDone`,
  `_defaultClientDone`, `chanPkg`, `rawDNSAddr`, `filesDone`, the `syscall/js`
  bridge `br`, the `net/http/roundtrip_js` probes and the rest), so filling it is
  a field write and never a rebinding;
- initialisers that were only misnamed were renamed to the language's own
  exemption: `buildP224B`/`buildP224GeneratorTable` and their p384/p521 siblings
  became `initP224B`/`initP224GeneratorTable`, and `jsInit` became
  `initJSValues`.

`checkGlobalWrites` now returns an error from `emitFile`, so a program that
rebinds a package variable outside init does not emit. Proof:

    $ emit  ~/mxc-builds/gwreject          # counter int32; bump() does counter = counter + 1
    main.mx:6:2: write to package variable counter outside init
    exit 1

The rule also got precise: `x = v` always counts; `x.f = v` and `x[i] = v` count
only when `x` is a value, because a pointer, slice or map header names storage
the variable points at, and mutating the pointee is how a package holds state it
must build after init.

### W6. Record the semantic residues

- pointer-keyed map iteration is ordered by address and is therefore not
  reproducible across runs (all other key kinds are);
- `SetCurrentArena`/`CurrentArena` remain for `InitArenaRestore` and for
  `pkg/types/tc_types.mx`; both need a compiler change to remove.

**Done.** Both are recorded in `docs/plan-mxtogo-targets.md` section 0i and 0j:
pointer-keyed map iteration is ordered by address and is therefore not
reproducible across runs, and `SetCurrentArena`/`CurrentArena` remain solely for
`InitArenaRestore` (the compiler's init-arena protocol) and for
`pkg/types/tc_types.mx`.

## W2 step 1, 2026-12-24: the compiler is the program

The program chosen is the compiler itself, because "the transpiler is the legacy
implementation" is only true when `mxtogo emit ./_mxc_stage4` plus `go build`
produces a working compiler. The alternative bootstrap - `legacy/moxie` and its
hand-written Go port - stays as the second opinion until then.

**Done.**

- Every manual-arena call site in `_mxc_stage4` is gone. `ManualArenaEnter`,
  `ManualArenaExit`, `SetArenaScope`, `ArenaScopeOf` and `ManualFrameDepth` no
  longer appear in the tree outside `docs/`; the phase scopes became
  `SetCurrentArena` save/restore pairs, `typeDurable` compares arena identity
  (`cctx.memberArena`, `cctx.recvClassArena`) instead of scope tags, and the
  per-check arena is bracketed by `checkBegin`/`checkLeave`.
- Two runtime defects surfaced by that removal, both fixed at the root:
  `codecSovereignArena` created the receiver table's `hashmapMake` with whatever
  arena was current, so the buckets lived in a transient frame (measured:
  buckets pointing at source text, SIGSEGV in `hashmapGet`'s tophash read); the
  table and every write into it are now built with the root current
  (`sovTableSet`/`sovTableDelete`).
- `legacy/moxie build -a ./_mxc_stage4` exits 0.
- `mxtogo emit -o OUT ./_mxc_stage4` exits 0 and `go build OUT` exits 0: the
  transpiler produces the compiler, and the compiler runs (startup, dispatch
  pre-pass, typecheck of every package up to `io`).
- `tests/mxtogo/fmt.sh _mxc_stage4` passes: the formatted compiler emits the
  same Go as the unformatted one, so the formatter is now validated on the
  largest package in the tree.
- Host corpus 92 pass / 0 fail with `MOXIE_SNAPSHOT=$PWD` after the runtime
  changes.

**Round 3 (same day): the compiler builds a program.**

`mxtogo emit -o OUT ./_mxc_stage4 && (cd OUT && go build)` now produces a
compiler that runs the whole pipeline and links a real program:

    /tmp/mxc-s build -o /tmp/hb11 ./tests/features/push/storeback
      ... objects: 24 files, 1 parallel
      link
      -> /tmp/hb11                    (658248 bytes, exit 0)

Five defects had to be fixed to get there, four of them in the compiler and one
class in the shim:

| defect | evidence | fix |
| --- | --- | --- |
| `[]io.Reader` failed assignability against itself | `cannot use value of type []interface{Read(...)} as []io.Reader in struct literal` on `&multiReader{r}` | `durableTypeInner` copies a Named type's underlying interface and drops the wrapper; a Named is now an identity boundary and is never rebuilt (`ssa_builder.mx`) |
| a package could declare only one `init()` | `at most one init() per package` for `src/runtime`, which declares three native ones | multiple `init()` are legal: numbered `init`, `init$1`, `init$2` exactly as go/ssa numbers them, all called from `__varinit` in declaration order |
| the numbered `init$N` bodies were never built | `undefined symbol: runtime.init$2` at link, then `use of undefined value '@runtime.init$1'` from clang | `buildFunc` derived the member name from the declaration (`init`) instead of using the numbered member, so all three bodies landed in one member; the member name is now passed in |
| `MaxFloat32 = 0x1p127 * (...)` had no type | `panic: package member has no type: MaxFloat32` | `varInitExprType` treated the `*` token as a dereference for BINARY multiplication too, so the binding typed as the pointee of an untyped float; address/deref arms are now unary-only (`&` and `*` are also binary operators) |
| the host boundary lied about running commands | the link "succeeded" and produced no file | `cRun` returned 0 without exec; it now execs and returns the real exit code. `cRunAsync`/`cWaitAny` run the pool (runPool uses them even for one worker), `cFreeMem` reports MemAvailable, `cNproc` reports 1 (the Go host cannot fork, so a parallel build is not a capability it has), `cDetectTLS` reports 0 for the same reason |

**The linked program ran, and the entry ordering was the reason it first
did not.** `main` calls `runtime.ensureDomainVars()` before `initDomain`, so an
initialiser that allocates panics with `alloc: domainRoot not initialized`. Two
fixes, both at the source:

- `codecSeenIdxState = &codecSeenIdxFlag{}` was the one runtime binding whose
  initialiser allocated. The storage is now a package VALUE with a static
  pointer to it (`codecSeenIdxStatePtr = &codecSeenIdxState`), so the binding
  costs no allocation and `SetCodecSeenIndex` still writes through a pointer.
- the compiler injected the package's `init()` bodies into `domainVarsHook`
  together with the variable initialisers, and those bodies allocate the
  runtime's own pools. The hook now carries the variable initialisers only; the
  runtime package's `init()` bodies run from its package stub in `initAll`,
  which is after `initDomain`.

Evidence, repeated:

    mxc-u build -o /tmp/hb14 ./tests/features/push/storeback
    /tmp/hb14 | diff - tests/features/push/storeback/expect   -> identical

**Round 4: the bootstrap gate exists, and the self-build fault is narrowed.**

`tests/mxtogo/selfhost.sh` is the gate for this path: emit the compiler with
mxtogo, build the emitted Go, make that compiler build a fixture and diff the
fixture's output against `expect`. It passes. It then tries the next milestone
(the emitted compiler building itself) and reports it without failing, because a
gate that fails on the milestone it exists to measure stops being run.

The self-build fault is reproducible in 40 s by compiling any program that
imports `io/fs`:

    mxc-w build -o OUT /tmp/fsprog          # package main; import io/fs
    SIGSEGV in main.namedTParams <- llvmTypeInner <- llvmType
                                  <- emitIfaceAssertOK <- emitTypeAssert

With `-gcflags=all='-N -l'` and gdb, the corrupt value is a `types.Named` whose
own fields are type-descriptor text:

    *n = {TypeTag: 12, Obj: 0x3656d616e, Methods: {0x6f7272450000000c, ...},
          TParams: {0x5f5f002e00010000, ...}, TArgs: {0x6165522e00005f5f, ...}}

`0x6f727245` is "Erro", `0x6165522e` is ".Rea": the object occupies memory that
a descriptor STRING was written into, so the arena handed the same bytes to two
live objects. It is not GC reuse - it still happens with `GOGC=off` - and it is
not fixed by keeping retired regions reachable (that fix was still right on its
own terms and is in: `retireRegion` now records the retired buffer in
`Arena.dead`, because dropping it let Go's GC free memory the program could
still reach).

**Round 5: three of the four plausible mechanisms are eliminated.**

| hypothesis | test | verdict |
| --- | --- | --- |
| retired arena regions are collected by Go's GC and their bytes reused | `GOGC=off` still faults; keeping every retired region reachable from a package-level list in the shim (`retiredRegions`) changes nothing | eliminated |
| a `types.Named` object is overwritten in place | register every Named at construction and check `TypeTag`+`Obj` per emitted block and per member | eliminated: no registered Named ever fails the check, and the fault still happens |
| an `Arena` struct copied by value gives two allocators one region | no by-value `Arena` copy exists in the compiler | eliminated |
| a stored `types.Type` VALUE is wrong (points at a non-type buffer whose first word happens to read 12 = `TagNamed`) | gdb dump of the pointee: `TypeTag: 12` followed by descriptor text (`"Erro"`, `".Rea"`) | **current hypothesis** |

The faulting value arrives as an ELEMENT of a signature's result tuple, reached
from `emitIfaceAssertOK` comparing an interface method's result type against a
candidate implementation's: `e.llvmType(cand.Results.Type())`, where `cand` is
either an SSA function's signature or `impls[ii].extSig`, the latter parsed from
an `.mxh` export file. So the two producers to examine are the mxh signature
parser (`_mxc_stage4/compile_exports.mx`, `parseTypeDesc`) and whatever copies a
signature into the SSA graph.

The shim keeps both retirement fixes (they are correct on their own terms: a
retired region must stay readable for a program that outlives it).

**Narrowed again the same round.** Registering every `Type` value at the twelve
`Type()` methods and checking membership in `llvmType` shows that the faulting
value was NEVER built by `pkg/types` at all: 49 such values appear in the io/fs
build, the first one at the same place,

    llvmType(t) -> llvmTypeInner -> llvmType(elem of a tuple)
                -> emitIfaceAssertOK -> emitTypeAssert

so a `TCVar.Typ` inside a candidate implementation's result tuple holds a value
that is not a Type.

Two follow-ups on that instrument, before it is trusted:

- checking every `.Typ = typ` assignment (`NewTCVar`, `varObject`, three sites in
  `ssa_builder`) catches NOTHING, so the bad value does not enter through an
  assignment the checker could see;
- the membership set has false positives: `types.Typ[...]` and constructors used
  through paths that never call `.Type()` leave a legitimate Type outside the
  set, and the four elements it flagged carried plausible tags (`Slice`,
  `Interface`, `Basic`). A `varSet` test said the same thing about the `TCVar`
  wrappers, for the same reason: `NewTCField` and friends build TCVars too and
  were not registering. The next version must register in EVERY constructor
  (`NewTCVar`, `NewTCField`, `NewTCRecv`, ...) and tag every `Type()` call site
  before the membership answer means anything. The tuple comes from `cand.Results` where `cand` is
`impls[ii].fn.Signature` or `impls[ii].extSig`. That makes the next question
narrow and mechanical: which assignment put a non-Type into a `TCVar.Typ`, and
was it `varObject`'s `tv.Typ = typ` (ssa_builder) or a signature rebuild
(`bindSignature`, `durableForMember`) that copied a signature built for a
different type?

**Next defect, measured: the compiler cannot yet build itself.** Asking the
transpiler-built compiler for a native compiler gets through 29 members of
`io/fs` and then faults:

    unexpected fault address 0x0   SIGSEGV
    main.(*irEmitter).llvmTypeInner        ir_types.go:191
    main.(*irEmitter).llvmType             ir_types.go:164
    main.(*irEmitter).llvmTypeInner        ir_types.go:259
    main.(*irEmitter).emitIfaceAssertOK    ir_iface.go:1709
    main.(*irEmitter).emitTypeAssert       ir_iface.go:2782
    ... emitAllFunctions

A type assertion in `io/fs` (from `FormatFileInfo`/`Lstat`'s asserts) hands
`llvmType` a type whose tail is nil, and `llvmTypeInner` dereferences it. The
guard question is upstream: which constructor produced a type with a nil tail,
and why is it not the one the checker built.

**Open, in order.**

1. `io/multi.mx` fails type identity under the transpiled compiler:
   `cannot use value of type []interface{Read(...)} as []io.Reader in struct
   literal` at `multi.mx:70` (`&multiReader{r}`, field `readers []Reader`), and
   the same for `MultiWriter`. Both sides are the same declared type, so this is
   a type-object identity miss in the checker, not an assignability rule: one
   side prints named (`[]io.Reader`) and the other structural. It stops every
   build because `io` is in every program's closure. This is the first defect W2
   has to close.
2. The LLVM-built compiler (`legacy/moxie build`) now dies later than it did:
   `nil pointer dereference` at `typeCheckPkg` on the first package of the
   dispatch pre-pass, with the faulting guard reading the `cctx` TLS slot as nil.
   The mechanical `SetCurrentArena` conversion keeps the *shape* of each phase
   but not its allocation lifetime: a durable phase's state is created in the
   frames of the helpers it calls, which those frames release at return. Closing
   that is the explicit `ArenaAlloc` threading of
   `docs/plan-manual-arena-recursion.md` bucket 2/3, and it is what the
   self-host gate needs.

**Round 6: the manual-arena vocabulary is gated.**

`tests/restrictions/no-manual-arena.sh` fails if any of the nine identifiers
reappears in source, scripts or shim templates (docs excluded, where the mode is
described on purpose). Verified both ways: passes on the tree, fails with the
offending path and line when one call is pasted back in. That closes item 7 of
`docs/plan-manual-arena-recursion.md`.

**Round 7: the whole tree emits, and two stdlib defects it exposed.**

The formatter gate over every package with a top-level `.mx` (279 of them) now
reports 265 pass, 14 skip, 0 fail. Three packages only join that count after
source fixes, and each was a real defect rather than a gate artefact:

| package | symptom | fix |
| --- | --- | --- |
| `src/x/text/transform` | `fixed-size arrays are not a type` at `transform.mx:331` | `Chain` allocated `[][defaultBufSize]byte`; it now allocates one flat `[]byte` and gives each link a `defaultBufSize` window of it |
| `src/internal/runtime/cgroup` | `out redeclared in this block` in six functions, then `out (variable of type int32) for built-in len` | the buffer parameter was named `out` in functions whose named RESULT is also `out`; the parameter is `buf` now |
| same | `cannot use err ... as []byte value in argument to __moxie_eq` | the `stringError` sentinels were stringError VALUES while `Error()` is on `*stringError`, so a sentinel did not implement `error` and the comparison could never be true; they are built by `newStringError`, which returns a pointer |

The 14 remaining skips are packages the transpiler cannot stand up on its own
(`src/builtin`, `src/runtime`, `src/internal/{goroot,profile,testhash,xcoff}`,
`src/x/net/idna` and its two dependants, `src/x/sys/cpu`,
`src/internal/runtime/exithook`, `src/net/internal/socktest`,
`src/internal/cgrouptest`): shim and stub gaps, not formatter or arena questions.

`build.sh` now uses the transpiler when it finds no compiler binary: it builds
`legacy/mxtogo`, emits `_mxc_stage4` into `.bootstrap/gen`, builds that with Go
and installs it as `./moxie`. `BOOTSTRAP_TRANSPILER=1` forces the path. The
script's later steps (`update --all`, the unit run) are not exercised through
this route yet, because they need the self-build defect below.

## W2: `cmd/moxiefmt` on three backends

The program is `cmd/moxiefmt`: a real tool (1289 lines over three files) that
reads Moxie source, parses it with `pkg/syntax`, and prints the canonical form.
It is target-neutral - no exec, no network, no clock - so "identical output on
all three backends" tests the language rather than a host facility.

**Acceptance, measured.** Same input, three binaries, same bytes:

| input | host vs native | host vs wasm | output |
| --- | --- | --- | --- |
| a hand-written badly spaced sample | identical | identical | 375 bytes |
| `cmd/moxiefmt/main.mx` | identical | identical | 5 281 bytes |
| `pkg/syntax/nodes.mx` | identical | identical | 20 900 bytes |
| `src/x/sys/cpu/cpu.mx` | identical | identical | 13 819 bytes |

Re-measured after the W3 fixes below, with all three binaries rebuilt from that
tree.

    moxiefmt emit -o /tmp/final-h ./cmd/moxiefmt && (cd /tmp/final-h && go build)
    moxiefmt emit -target native -o /tmp/final-n ./cmd/moxiefmt && tinygo build
    moxiefmt emit -target wasm -o /tmp/final-w ./cmd/moxiefmt && tinygo build -target wasm
    /tmp/mf-host - < FILE > a; /tmp/mf-native - < FILE > b
    node tests/mxtogo/pwrun.js /tmp/mf.wasm wasm_exec.js FILE "moxiefmt,-" > c
    cmp a b; cmp a c

Five defects stood between the first build and that table. All five are the same
mistake in different places: **the parser and the printer kept memory that
belonged to a frame.** The Go host never reuses a released arena, so every one of
them read back correctly there; the native backend read zeroes or garbage.

1. `ParseBytesArena(..., nil)` left the tree in the parser's frame. Fixed by
   making the caller's arena current for the parse, and by making the nine grow
   helpers `*Parser` methods that allocate from `p.Arena`.
2. Decl and statement appends (`pushDecl`, `pushStmt`) were free functions
   returning slices; they are in-place parser methods now.
3. `nameList` built `[]*Name{First}`, and the expression list built
   `[]Expr{x, p.expr()}`: slice literals whose arrays sat in the callee's frame.
   They grow from the arena, and `newExprs`/`newFields` allocate fixed-size
   arrays there.
4. Identifier and literal text (`Name.Value`, `BasicLit.Value`) aliased the
   scanner's token buffer. `NewName` and the literal parser copy through
   `p.arenaBytes` now.
5. The printer's output buffer and the `bytes.Buffer` it writes through were
   built in `newPrinter`'s frame. `bytes.NewBufferArena` (new) and
   `newPrinterIn` allocate both from the formatter's arena.

Two host-boundary gaps closed on the way:

- `-` now means standard input, so the tool is testable on a target with no
  filesystem and usable from an editor. The rewrite modes refuse it by name.
- The browser target had no filesystem and no stdout path. `os.go.txt` was one
  untagged file calling Go's `os`, which under TinyGo's wasm answers ENOSYS for
  every file operation and writes to the console. It is split into common,
  `os_host.go.txt` (`!js`) and `os_js.go.txt` (`js`), the last going through
  `globalThis.__moxieFS` for files and through `moxierun.WriteOut`/`WriteErr` for
  stdio. `pwrun.js` gained an argv parameter (`globalThis.__moxieArgv`), because
  a page has no command line and `os.Args` on js has nowhere else to read.

The wasm file bridge is installed by the runner, not by the shim: a run with no
`__moxieFS` gets a named error from every file operation, which is the truth
about a browser with no runner.

### W3, closed

W3's acceptance is "no missing-symbol failure on any backend for any package in
the stdlib or `pkg/`". The formatter gate over every package in `src/`, `pkg/`
and `cmd/` (286 of them) now reports **282 pass, 4 skip, 0 fail**, and every skip
is named:

| package | why it cannot be emitted | kind |
| --- | --- | --- |
| `src/builtin` | `int32 redeclared`: the loader injects the predeclared names, so the package that declares them collides with them | loader-owned, structural |
| `src/runtime` | `method bool.String already declared`: the runtime defines the builtin stringers the compiler also synthesises | loader-owned, structural |
| `cmd/mxcgen` | `undefined: syntax.SimpleStmt`: the tool still targets a syntax API that no longer exists, so it has not compiled for some time | stale tool, outside W3's scope |
| `cmd/mxlex` | untyped constants (`runeSelf`, `sentinel`) mixing with `byte` and `rune` | stale tool, outside W3's scope |

The eleven packages that were skipped when this round started are fixed, and each
fix is a source defect rather than a shim entry:

- `src/internal/testhash`: `%T` needs reflection, which Moxie does not have; the
  failure message no longer passes the value.
- `src/internal/runtime/exithook`: `string(e)` on a `*exitError` became
  `string(*e)`.
- `src/net/internal/socktest`: calling a `*Filter` / `*AfterFilter` became
  `(*f)(st)`; a pointer to a func is not callable.
- `src/internal/profile`: `mapsizeRounding` is a `uint64`.
- `src/internal/xcoff`: more than a hundred untyped numeric constants were typed. They carried
  Go's `int`, which Moxie does not have, so every use against an `int64` offset,
  a `uint16` flag or an `int32` storage class was a type error.
- `src/x/sys/cpu`: the auxv tag widths were unified (two switches read the same
  tags as `uintptr` and as `uint32`), and the feature detection was made an
  `init()`: Moxie refuses a write to a package variable outside one, and the
  port had left the arch hooks behind an unused `cpuInited` gate, so nothing ran
  them and every feature flag stayed zero.
- `src/os/exec`: gained `LookPath`. It was missing, which is why
  `src/internal/goroot` could not compile; the whole chain
  `goroot` -> `idna` -> `httpguts`/`httpproxy` was blocked behind it.
- `src/x/net/idna`: the join-state machine is one flat slice with a stride
  instead of a slice of `[numJoinTypes]joinState` arrays. Moxie has no array
  type, and that one literal kept three packages from compiling.

## Handoff: what comes after W2

The objective - "build real moxie code" - is proven only when a substantial
non-compiler program builds and runs on all three backends with identical output.
`cmd/moxiefmt` now does (see the table above), and the five defects it exposed
were all one class: parser and printer state kept in a frame instead of the
arena that owns it.

What is left is that class applied to a larger program, and the two programs
that still exercise it hardest:

- **The compiler itself** (`_mxc_stage4`): it builds and runs on the host through
  mxtogo, and the self-build fixpoint still faults on an `io/fs` type assertion
  (`fatal error: fault`, reproducible in 40 s with any program that imports
  `io/fs`). Every fix above narrows it; the next instrument is the completed
  constructor registry described in round 5.
- **The native compiler**: `typeCheckPkg` dies on the first pre-pass package,
  which the arena threading in `docs/plan-manual-arena-recursion.md` (buckets 2
  and 3) is the planned fix for.

The next program for W2's own criterion should be one that reads files, parses
with `encoding/*` and dials: `cmd/mxcore` is the cheapest, and it now has a
working filesystem on all three backends to read through.

## Order and checkpoints

1. W1 first: nothing above it can be trusted until native and wasm are green on
   the current tree.
2. W4 and W3 together: the wasm and arm64 sweeps are what surface the shim gaps.
3. W5 last of the code work, in batches, sweep after each.
4. W6 as the closing record.
5. Then prompt the owner to start W2.
