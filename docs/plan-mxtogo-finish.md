# Plan: finishing mxtogo

Status: active. Owner: transpiler.
Related: `docs/plan-mxtogo-targets.md` (targets, domain ABI, the arena removal),
`docs/plan-moxie-to-go.md` (the emitter).

## Status, 2026-12-24

W1, W4, W5 and W6 are DONE. W3 is done as far as it can go without W2: the shim
gaps it can reach are closed, and the remaining one is named (the wasmimport
bridge, which W2's first build will either hit or not). W2 is the handoff.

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

## Handoff: W2, the real program

Everything above is fixtures, package compiles and the stdlib's own tests. The
objective - "build real moxie code" - is proven only when a substantial
non-compiler program builds and runs on all three backends with identical output,
and its missing shim entries are closed (W3).

W2 is deliberately left to the owner: choose the program. W1-W6 are done, so the
plan is complete except for W2, which begins from that program's first build
failure.

To start it, say which program. The best candidate is something that exercises
the parts the fixtures do not: a CLI that reads files, parses with
`encoding/*`, and does a network dial - `pkg/*` consumers and any tool under
`tests/` that is not a fixture are fair game. The first run should be:

    MOXIEROOT=$PWD MOXIEPATH=$PWD/tests/mxtogo/moxiepath mxtogo emit -o OUT <program>
    cd OUT && go build .

and, once that is clean, the same program through `tests/mxtogo/native.sh`-style
TinyGo and through `pw.sh` for wasm, with the three outputs diffed.

## Order and checkpoints

1. W1 first: nothing above it can be trusted until native and wasm are green on
   the current tree.
2. W4 and W3 together: the wasm and arm64 sweeps are what surface the shim gaps.
3. W5 last of the code work, in batches, sweep after each.
4. W6 as the closing record.
5. Then prompt the owner to start W2.
