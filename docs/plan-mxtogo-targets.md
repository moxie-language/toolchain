# Plan: mxtogo targets - wasm with MessageChannel domains, native with stdio domains

Status: active. Owner: transpiler.
Progress: M1-M7 complete (see section 8). M9 (transpiling the compiler) is OUT OF
SCOPE by instruction: this work is about building real Moxie code whose runtime
behaviour matches the language, not about bootstrapping the compiler from its own
output. M8 is linux/arm64 build-only (no qemu on the box). The arena shim is on
its way out - see section 0.

## 0. Manual arenas are prohibited

There are no manual arenas in Moxie and there will not be. Memory is subliminal:
a caller does not name an arena, route allocations into it, reset it, or reason
about which arena a pointer came from. Anything in the tree that does is a
defect, not a design, and it is being removed - from the runtime, from the
stdlib, from `pkg/` and from anything that calls it.

The removal is a migration, in this order, so the tree builds at every step:

1. delete the enter/exit pairs and the `*runtime.Arena` parameters that exist
   only to carry them. DONE for `src/net/http/chanpath.mx` and
   `src/net/http/chanpool.mx`: the connection path no longer acquires, enters,
   resets or releases an arena, and the pool worker's per-iteration work moved
   into `chanWorkerStep` - a call of its own, so the request's memory dies when
   it returns, which is the subliminal form of the same property. The scope-id
   block and the request-arena size are gone with it. Verified by emitting a
   program that imports `net/http` through the transpiler and building the
   emitted module: 8.0 MB binary, whole dependency chain included. Still to do:
   `pkg/types/tc_scope.mx`, `pkg/types/tc_universe.mx` (compiler-side, and the
   enter/exit there is load-bearing for the universe graph living in the root).
   Also DONE: `src/context/context.mx` (five save/root/restore blocks around
   values the return protocol already relocates into the caller) and
   `src/net/hosts.mx` (the `readHosts` wrapper existed only to root the parse;
   the body is the body). Both packages emit and run: a program using
   `context.Background` and `net.ParseIP` builds and prints 127.0.0.1.
   Also DONE in `src/`: `time/zoneinfo.mx`, `time/zoneinfo_unix.mx` (the
   `initLocalInRoot` indirection went with its wrapper), `time/zoneinfo_js.mx`,
`net/netip/netip.mx` and `net/textproto/reader.mx` - all of them one-time
initialisers that rooted their package state by hand. A program using
`time.Now().UTC().Format`, `netip.ParseAddr` and `textproto.NewReader` builds
and runs, printing the formatted time and 127.0.0.1.
   Remaining in `src/`: `time/sleep.mx` (the root-boxed func value needs the
   Timer to own it instead), `time/zoneinfo*.mx`, `net/netip`,
   `encoding/asn1` (parses into an explicitly passed arena because the
   destination is reached through an unsafe pointer - needs the parse to return
   values instead), `net/http/h2_bundle.mx` and `net/http/server.mx` (the mux
   roots its pattern tree; the fix is for the mux to own it, which is sovereign
   arena semantics on a receiver).

Round 72 note: `src/time/sleep.mx` and `src/runtime/time_go123.mx` no longer name
an arena. `AfterFunc` and `AfterFuncOwner` box the callback as a plain local -
the value escapes to the timer's owner - and the runtime's `newTimer`/
`resetTimer` no longer switch arenas to root the timer and its queue node. Two
things to know about that work: `time`, `syscall`, `os`, `fmt`, `errors`, `sort`,
`binary`, `hex`, `rand`, `cpu` and `runtime` are SHIMMED packages in the
transpiler (`legacy/mxtogo/shims/`), so edits inside them do not flow through the
emitted program at all - they matter to the reference compiler and to the source
tree being free of manual arenas, not to this objective's build path. The host
corpus is 92 pass / 0 fail after the change.

## 0j. The scope-tagging API is gone, and so is its shim

`SetArenaScope`, `ArenaScope` (the getter) and `ArenaScopeOf` had no callers left
once the net/http and time sites were converted - they existed to label which
phase an arena's bytes belonged to for the attribution report. Deleted from
`src/runtime/arena_scope.mx` and `src/runtime/alloc.mx`.

The transpiler's runtime shim (`legacy/mxtogo/shims/runtime.go.txt`) no longer
carries `ManualArenaEnter`, `ManualArenaExit`, `ArenaScopeOf`, `SetArenaScope`
or the `manualArena`/`manualStack` state and its `scope` fields. The shim is what
an emitted program actually links against, so this is the part of the removal
that changes the artefact rather than the source tree.

Measured after the shim rebuild: host corpus 92 pass / 0 fail, host unit suite 11
of 11, wasm unit suite 11 of 11, sweep 130 pass / 0 fail.

## 0i. The last arena switches, and the one that cannot go

`alloc.mx` no longer switches the current arena to build anything:

- `sovRootAlloc` allocates FROM the root (`ArenaAlloc(trueRootArena(), sz)`)
  instead of making it current;
- the sovereign-group table's map header is built in a temporary and copied into
  root storage;
- the sovereign group record is taken from the pool and copied into root storage.

What is left of `SetCurrentArena` in the runtime is `InitArenaRestore`, which
exists for one caller: the compiler emits `call @runtime.InitArenaRestore` at the
end of every package initialiser, because init code runs with the root arena
installed. Removing it means changing the compiler's init-arena protocol, which
is out of scope here. That is a named dependency, not a leftover: the function
stays until the emitted protocol changes.

Measured after the conversions: sweep 130 pass / 0 fail, host corpus 92 pass /
0 fail, host unit suite 11 of 11.

Still in the tree outside the runtime: `pkg/types/tc_types.mx` (3 references, the
compiler's own type cache) and `src/encoding/asn1/asn1.mx` (1, a `CurrentArena`
read used as the fallback owner for a parse into a destination no arena holds).

## 0h. ManualArenaEnter/Exit are gone from the runtime

The API itself is deleted: `ManualArenaEnter`, `ManualArenaExit`, the
`manualArena` global, the `manualFrame` bit array, the `manualStack`/`manualTop`
nesting state, the carved slices that backed them in `DomainRoot`, the
`evEnter`/`evExit` event tags, and every consumer - `FnArenaPush` no longer
returns a phase arena, `FnArenaPop` no longer refuses a manual slot,
`SovereignMarkScratch` no longer tests for one, the arena-liveness check, the
address scan and the compaction rebase no longer carry a manual case, and the
depth accessor reports 0.

`pkg/types` (the compiler's own type packages) had the same idiom in
`tc_scope.mx` and `tc_universe.mx`; those call sites are gone too, along with the
comments that explained why they were needed.

Measured on the workspace tree: sweep 130 pass / 0 fail, host corpus 92 pass /
0 fail, host unit suite 11 of 11.

Still carrying the arena-switch idiom, and next: `SetCurrentArena`/`CurrentArena`
(19 references in `alloc.mx`, 3 in `pkg/types/tc_types.mx`, 1 in
`src/encoding/asn1`), and `ArenaScopeOf`/`SetArenaScope` in `arena_scope.mx`.

## 0g. The codec has no manual-frame logic, and the workspace tree builds for wasm

`src/runtime/codec.mx` decided pointer stability from manual-arena state:
`codecInManualArena`, `codecInManualFrame` (a forty-line walk of the fn stack
testing per-slot manual bits), five call sites that OR'd those into the
stability tests, and a `SetCurrentArena(root)` switch around the spawn-payload
decode. All deleted; the tests are the arena and stack checks alone. Zero
references to `manual` remain in the file, and sweep on the workspace tree is
130 pass / 0 fail.

Switching the harness to the workspace tree immediately found a wasm build break
the stale snapshot was hiding: `src/runtime/alloc.mx` calls `addrMapped` from the
`poisonFreeArmed` instrumentation, and that name only exists in
`runtime_unix.mx`. `runtime_wasm.mx` now defines it - a wasm linear memory has no
holes, so it returns 1 - and `unitwasm` is 11 of 11 again.

Host corpus 92/0 and host unit suite 11/11 on the workspace tree.

## 0f. The harness ran against a stale tree, and the map owns its storage

Two findings, one of which invalidates an assumption used for many rounds.

**The snapshot was stale.** `src/runtime/alloc.mx` in the workspace is 6257 lines;
in `$HOME/mxc-builds/moxie-snapshot-fixhttp2` it was 5839. The sweep compiles the
snapshot, so its "130 pass" was evidence about a tree that no longer matched the
source. Everything is now run with `MOXIE_SNAPSHOT=$PWD` - the workspace is the
only tree - and on that tree the numbers are: sweep 130 pass / 0 fail, host
corpus 92 pass / 0 fail, stdlib unit suite 11 of 11.

**The map owns its storage.** `src/runtime/hashmap.mx` carried an `owner *Arena`
field and allocated buckets and key copies with `ArenaAlloc(hashmapOwner(m), ...)`,
with an address-scan fallback that walked the function-arena stack and the stable
stack to guess which arena a map header belonged to. All of it is gone: the map
keeps a `bufs [][]byte` and `hashmapAlloc(m, size)` gives the map a block it holds
itself. `hashmapOwner` - forty lines of archaeology - is deleted, and so is the
`m.owner` rebase in the compaction path in `alloc.mx`.

## 0e. Runtime files that no longer name an arena

`src/runtime/chan.mx` (`ShutdownChan`), `src/runtime/domain.mx`
(`spawnBreakerMake`), `src/runtime/pipe_channel.mx` (four sites) and
`src/runtime/spawn.mx` (two) all switched the current arena to the root around a
single allocation and switched back. All of it is gone - the channel, the
breaker, the pipe rings and the spawn structures are held by the state that owns
them.

Note on verification: the sweep compiles `src/runtime` among its 130 packages
(with `-all`), so these edits are type-checked by the emitted Go build. What the
sweep cannot check is behaviour under the Moxie runtime, because our builds use
the shim; the reference compiler is the only behavioural verifier and it is out
of scope. That gap is why a runtime edit is only worth making when the code
becomes simpler, as it does here.

Sweep 130 pass / 0 fail with the changed files synced into the snapshot.

## 0d. net/http owns its routing tree

`routing_tree.mx newNode` allocated nodes out of the root arena by hand
(`runtime.ArenaAlloc(runtime.RootArena(), unsafe.Sizeof(...))`), and
`server.mx registerErr` swapped the current arena to the root around every
registration path - six restore sites because a deferred one was unreliable. Both
are gone:

- `newNode` is `return &routingNode{}`; the node belongs to the tree and the tree
  belongs to the mux, which is what keeps it alive;
- `registerErr` has no arena switch and no restores; the pattern objects are
  built in the method that registers them;
- `h2_bundle.mx` no longer roots the state map and the TLSNextProto entry - they
  are stored into the server, which reads them for the life of the program.

Verified: a program that creates a ServeMux, registers a handler with
`HandleFunc` and prints `http.StatusOK` builds through the transpiler and runs,
printing 200 - the registration path is exercised, which is exactly what the root
arena was protecting. `net/http` no longer contains a single
`CurrentArena`/`SetCurrentArena`. Sweep is 130 pass / 0 fail.

## 0c. The `time` shim now covers tickers and one-shot timers

`time` is a shimmed package, and its surface was thin enough that a Moxie program
using `time.NewTicker`, `Ticker`, `After` or `time.After` could not build for any
target. `After`, `Ticker`, `NewTicker`, `Ticker.Stop` and `Ticker.Reset` are in
`legacy/mxtogo/shims/time.go.txt` now, over Go's own timer machinery.

Verified with a program that takes three ticks, waits for
`context.WithTimeout` to expire and then receives from `time.After`:

    ticks 3
    after ok

Corpus 92/0 and the stdlib unit suite 11/11 after the change.

## 0b. Global immutability is enforced, and the stdlib violates it 815 times

The rule: a package sees its own symbols and what it imports, nothing else, and
every package variable is immutable outside `init()`. A write after init changes
one domain's copy while every other domain keeps the value it was born with, so
the same declaration would mean two different things depending on who reads it.

`checkGlobalWrites` in the emitter enforces it: for every function that is not
package initialisation (`init`, or a name starting with `init`), a write to a
package-scope variable - direct assignment, `++`/`--`, or a `push`/`put`/`pop`/
`resize` whose first argument is one - is reported with its position.

Measured on the stdlib: **815 writes across 73 packages**. It is a warning on
stderr today, not an error, because that many sites cannot be fixed in one step
and the sweep would stop dead. The count is the work item: fix the sources, then
flip the report to a hard error.

Two concurrent sweeps produced 12 "failures" (packages killed by the memory box);
a single clean run is 130 pass / 0 fail. Rule 1 is not a formality.
2. replace `SetCurrentArena`/`CurrentArena`/`ArenaScopeOf`/`SetArenaScope` call
   sites with nothing - an allocation belongs to the function that made it;
3. delete the definitions from `src/runtime/alloc.mx` and
   `src/runtime/arena_scope.mx`, and the manual-frame bookkeeping in the codec;
4. delete the shim's `ManualArena*`, `SetCurrentArena`/`CurrentArena`,
   `ArenaScope*` and region machinery from
   `legacy/mxtogo/shims/runtime.go.txt`.

Inventory at the start of the migration (files referencing each symbol):

| symbol | src | pkg | _mxc_stage4 |
|---|---|---|---|
| ManualArenaEnter/Exit | 4 | 2 | 7 |
| SetCurrentArena | 18 | 2 | 7 |
| CurrentArena | 19 | 2 | 10 |
| ArenaScopeOf / SetArenaScope | 1 / 4 | 0 | 2 / 3 |
| ArenaNew / ArenaAlloc / ArenaFree / ArenaRelease | 2 / 10 / 2 / 3 | 0 / 2 / 0 / 0 | 5 / 6 / 5 / 1 |

The compiler's use of these is the reason they were ever written, and it is not
in the transpiler's scope to fix the compiler; the transpiler's job here is to
keep the emitted program honest, so the shim stops modelling an arena protocol
that the language does not have.

## 0a. Semantics fidelity (the acceptance bar)

The program is emitted as Go, so the pieces Go provides are Go's: channels are
`moxierun.Chan` or Go channels, domains are threads or processes, and memory is
the Go GC's. What must NOT leak is Moxie's language semantics, and those are
emulated in the emitted code:

- **No aliasing.** `s[a:b]` becomes `moxierun.Reslice`, which copies; a write
  through a subslice cannot reach the parent, and a program that needs the write
  is a program that was wrong in Moxie too.
- **string and []byte are one mutable type.** Text is `[]byte` everywhere;
  `moxierun.Lit` allocates and copies so a literal is one object per occurrence,
  exactly as Moxie defines it.
- **Deterministic map iteration.** `for k, v := range m` becomes a range over
  `moxierun.SortedKeys(m)` - the slice-of-keys form - and `keyLess` orders text
  by bytes, integers signed, unsigned, floats, bools, structs field by field and
  arrays element by element. A map keyed by POINTERS is the one case that is not
  reproducible across runs, because the order is by address and Go's heap
  addresses vary; Moxie orders those by arena address, which is deterministic
  per run. Recorded as a limitation, not fixed.
- **No method call on a nil receiver.** Every emitted method starts with a nil
  check that dies loudly with the receiver's name.
- **int/uint do not exist.** `len` and indexing are int32; slice and channel
  depths are int32; the emitter converts at the width boundary, and `%d` on a
  numeric argument does not accept text.
- **panic is death.** There is no recover, `moxierun.Fatal` prints
  `panic: <text>` and exits 134, and deferred calls do not run on the way out.
- **push/put/pop/resize are the slice mutators.** `append` is not emitted, and
  `push` grows the way the language says it does.
- **Function scope is function scope.** A closure that captures an enclosing
  local is legal Moxie only if the compiler accepted it; the emitter does not add
  capture where the source had none.
Prereq: `docs/plan-moxie-to-go.md` (the emitter and its current coverage).

## 1. Goal

The transpiler emits one program per input package. That program must run on:

1. the current host target (Go, linux/amd64), unchanged;
2. any valid TinyGo native target, focused on linux/amd64, linux/arm64, linux/arm,
   darwin/arm64 and windows/amd64. One binary contains `main` and every spawn
   target, selected by a launch parameter. `spawn` re-executes the same binary
   and carries channels over the child's stdin/stdout, so a domain is a separate
   process with a separate address space;
3. TinyGo `-target wasm` (js/wasm) in a browser, with a JS shim that provides
   stdout, stderr, stdin, shutdown and channels. A domain is a Web Worker with
   its own wasm instance; channels are MessageChannel ports; no shared mutable
   state crosses a domain boundary.

The acceptance corpus is the Moxie `tests/` tree: every fixture that the native
host backend runs must also run under the native TinyGo backend and under the
Playwright wasm backend, with the same `expect` output. Tests that require a
host facility the target does not have are listed as target skips with a reason,
not silently dropped.

## 2. What exists now (verified, 2026-12-22)

M1 and M2 are done:

- `mxtogo emit -target <name>` records the output target; `host` keeps Go
  channels, every other target lowers to `moxierun.Chan`.
- `tests/mxtogo/moxie.js` is the standard JS shim (stdout, stderr, exit,
  shutdown); `pwrun.js` drives it under Chromium.
- Six fixtures pass under Playwright: int_default, select_priority, custommap,
  stringer, stdlib_io, maps/range_order.
- The domain layer exists: a value codec with back-references
  (`runtime/codec.go`, unit tested), frame writer/reader, `Chan[T]` with
  local and transported modes, three-state `Poll` for select, `Domain` with a
  pending queue for frames that arrive before a channel binds.
- Native: one binary, `--moxie-entry=<name>` dispatch, `SpawnDomain` re-execs
  the same binary, channels travel over the child's stdin/stdout, close frames
  propagate, select is ordered polling, and `process_spawn` plus
  `process_pingpong` pass under TinyGo 0.45 (`tests/mxtogo/native.sh`).
- Corpus (final, 2026-12-22): host 89 pass / 0 fail; native TinyGo 84 pass /
  0 fail; wasm Playwright 84 pass / 0 fail. Counts include the expect-panic
  fixtures and exclude the no-expect reject fixtures and the linkdata fixtures
  the wasm harness skips. `process_depth` passes on both TinyGo backends.
  The three process cases added for domains (spawn, value, pingpong) pass on
  both TinyGo backends; `process_spawn` and `process_pingpong` also exercise
  re-exec and Worker isolation. `put(dst, src...)` was the last gap: the patched
  checker allowed spread only for `push`; `legacy/build/patch-gotypes.go` now
  allows it for `put` too, and the runtime `Put` is already variadic.
- stdin is wired on all three backends: the os shim reads through
  `moxierun.StdinReader`; native reads the redirected stdin and wasm reads the
  page's `stdin` option through `__moxieRead`. `stdin_read` passes host, native
  and wasm.
- The os boundary returns an error for a missing file on all three backends
  (`os_open_error`).
- Channel depth is enforced on both backends: a send waits while `depth`
  messages are outstanding and the receiver returns a credit frame on consume.
  `process_depth` passes natively and under wasm. (The earlier wasm failure was
  a Send branch that put the transport write inside the credit-window guard,
  not the window itself.)
- A domain that fails is reported: a non-zero native child exit prints
  `moxie domain <name>: <status>` on stderr; a wasm worker error reaches the
  page's stderr and closes the domain. No abort frame is sent yet.
- Wasm: a spawn creates a Worker with a fresh instance, and channels are
  `MessageChannel` ports. The worker bootstrap receives the compiled wasm, the
  start frame and the entry name; the parent and worker exchange base64 frames.
  `process_pingpong` passes in Chromium (`tests/mxtogo/wasm.sh`).
- Wasm scheduling: TinyGo's Go scheduler returns to the browser event loop when
  a goroutine blocks on a Go channel, so a JS callback can wake it. A setTimeout
  scheduled from inside Go does not reliably fire while a goroutine waits, so
  `Yield` blocks on a Go channel and the worker's port handler calls
  `__moxieWake` after every delivered frame. Receives poll with Yield rather
  than blocking on the local channel, or a close delivered from a callback
  would not resume them. The parent's port handler calls `__moxieWake` too.
  The worker signals completion from Go (`defer moxierun.EntryDone()` in the
  generated main), not by awaiting the TinyGo `go.run` promise: that promise
  does not resolve while the worker lives. The shim does not await TinyGo's `go.run` promise
  without a 500 ms race: with a live Worker it does not resolve even after the
  program returns.
- The front end is target-aware for wasm: `-target wasm` sets GOOS=js,
  GOARCH=wasm in the environment before the loader runs, so mxlist selects the
  wasm build-constrained Moxie files (`hash/crc32/crc32_otherarch.mx` instead of
  the amd64 variant, `time/zoneinfo_js.mx` instead of the host parser). This
  fixed the gzip build, which previously emitted the amd64 crc32 file under a
  name that the wasm Go build excluded. It exposed a stdlib bug:
  `src/time/zoneinfo_js.mx` used `+=` on text; it now uses `|=`.
- Local channels deep-copy on send (`cloneOf`), so the no-aliasing rule holds
  when a channel never crosses a domain. Without it, maps/codec and
  combo/slice_of_ptr saw the sender's mutation under wasm.
- `tests/mxtogo/cases/modules` imported `tests/...` without the module prefix;
  the fixture now imports `moxielang.dev/tests/...`, which the overlay resolves.
- Native TinyGo builds require Go 1.26 (TinyGo 0.45). TinyGo 0.44 rejects
  `ProcAttr.Files`, so `os/exec` cannot give a child pipes; do not use it for
  the native backend.
- The transpiler itself stays on Go 1.25: the patched GOROOT
  (`/tmp/moxie-goroot`) is built from the 1.25 tree and `build/patch-gotypes.go`
  does not apply to 1.26 sources. The Moxie snapshot must therefore be one the
  1.25 loader accepts; `mxlist` must not run with Go 1.26 on PATH or it reports
  the package's Go version as 1.26 and the 1.25 checker refuses it. The native
  harness puts Go 1.26 on PATH only for the TinyGo invocation.
- TinyGo 0.44 and 0.45 do not ship a `linux-amd64` target JSON; `-target
  linux/amd64` looks for a file that is not in the release. A native build uses
  the default host target (no `-target`). Cross-targets need a custom target
  JSON or an upstream that ships one.

## 3. What existed before (2026-12-21)

- `mxtogo emit` writes a Go module (`moxieout`) with `moxierun`, the input
  packages and the emitted stdlib subset. 78 host fixtures pass.
- `mxtogo emit -goos js -goarch wasm` loads with js/wasm constraints but the
  emitter is target-independent today.
- A transpiled program builds with TinyGo 0.44 `-target wasm` and runs under
  Node with `__moxieWrite`; `tests/mxtogo/wasm.sh` builds and runs a fixture,
  and `tests/mxtogo/pw.sh` runs the same wasm in Chromium through Playwright.
  Six fixtures pass on both Node and Chromium.
- Spawn is still lowered to a goroutine plus a breaker channel. Channels are Go
  channels. There is no process or worker boundary, so the current wasm build
  cannot isolate a domain and the native build does not re-exec.
- `fmt`, `os`, `time`, `internal/cpu` and `encoding/binary` are boundary shims.
  The rest of the emitted stdlib is Moxie source.
- The wasm shim currently implements only combined output and shutdown. There is
  no channel transport, no stdin, no worker bootstrap and no exit code path
  that the Playwright page observes beyond a `__moxieExit` call.

## 4. Domain and channel ABI

This section is shared by both new backends. It is the contract the emitter,
the runtime and the JS shim all implement.

### 3.1 Entries

- Every function that can be a spawn target becomes an exported entry
  `__moxie_entry_<qualified name>`. A spawn target is a function whose one
  result is named `closed` and typed `chan struct{}`.
- The program manifest is a generated table:
  `{name, arg codec descriptor, result codec descriptor, channel params}`.
- `main` is entry `main`. A binary accepts:
  `--moxie-entry=<name>` and, for native, `--moxie-domain=<id>`.
- With no `--moxie-entry`, the binary runs `main`.

### 3.2 Values

- Arguments, results and channel elements cross a domain boundary as bytes.
- The encoder is one implementation for both backends: deterministic, text as
  bytes, pointers and slices followed by back-references so shared identity
  survives one message, maps sorted by key bytes.
- The reflection encoder in `moxierun` is the first implementation. The Moxie
  codec (`src/runtime/codec.mx`) is the long-term reference; the encoder must
  produce the same bytes for the same value graph before it is called compatible.
- A value that contains a channel or a function value is rejected at compile
  time for a spawn boundary. A channel is a handle, not a payload.

### 3.3 Channels

Moxie channels are bounded mailboxes: `chan T{}` is one slot, `chan T{:N}` is N
outstanding messages. A send returns when the frame is in the mailbox; it parks
when N messages are outstanding. The transpiled runtime must preserve that
meaning on each backend:

- native: a credit window of N frames per channel, enforced by the sender;
- wasm: the same window enforced in the JS shim, because the ports are the
  mailbox.

Frame header (native stdio and wasm ports share the payload layout):

```
u32 magic 0x4d584348 ("MXCH")
u16 version
u16 kind       1 data, 2 close, 3 credit, 4 abort
u32 chan       1-based channel id
u32 len
u8  payload[len]
```

Close is a frame with `kind=2` and no payload. A breaker is a channel whose
payload is empty; closing it is the whole event.

### 3.4 Select

A select over N channels must be ordered by source order. On native the
runtime polls the multiplexed stdin stream, queues frames per channel, then
walks the arms in order; a blocking wait uses `poll`/`select` on the pipe and a
credit/close wake. On wasm each arm registers a callback on its port; the
runtime queues readiness and walks arms in order. The current host backend uses
non-blocking probes followed by a random blocking select; both new backends must
replace the fallback with an ordered wait.

## 5. Native backend

### 4.1 Binary shape

- One binary per program, built with the user's `tinygo -target`. It contains
  `main` and every entry reachable from a `spawn` call. TinyGo dead-code
  elimination removes entries that no call site names.
- `main` dispatches on `--moxie-entry`. The entry name is the manifest index
  encoded in the launch parameter, so a name is stable across rebuilds.
- The manifest is emitted as Go data, not as a separate file.

### 4.2 Spawn

`spawn(fn, args...)` lowers to:

1. encode the arguments with the value codec;
2. create the channel handles for the parameters that are channels;
3. `os/exec` the same executable with `--moxie-entry=<fn> --moxie-domain=<n>`;
4. give the child a stdin pipe and a stdout pipe; the parent writes frames to
   the child's stdin and reads frames from the child's stdout;
5. send a start frame that lists the channel ids and their directions;
6. return the breaker channel.

The child's stderr is inherited, so diagnostics stay separate from the frame
stream. The parent keeps the child process handle; when the child exits, every
channel it owned is closed and the breaker closes. A child that dies without a
close is reported on stderr and closes the breaker with an abort frame.

### 4.3 Channel multiplexing

- The parent and the child each run a frame pump over the pipe.
- The pump writes data frames in order per channel, tracks the per-channel
  credit window, and blocks the sender when the window is full.
- Reading blocks on the pipe with a poll loop; delivered frames go to the
  channel's queue and wake the waiting goroutine.
- A close frame closes the channel once; a second close is an abort.
- The pump is the only writer to the pipe, so frames never interleave.

### 4.4 Targets

| target | build | channel transport | spawn |
|---|---|---|---|
| linux/amd64 | tinygo -target linux-amd64 | stdio pipes | re-exec |
| linux/arm64 | cross | stdio pipes | re-exec |
| linux/arm | cross | stdio pipes | re-exec |
| darwin/arm64 | native mac | stdio pipes | re-exec |
| windows/amd64 | native | stdio pipes | re-exec |

Only targets whose os package gives `os.Executable`, `os/exec` and pipes are in
scope. The acceptance run builds linux/amd64 and linux/arm64 at minimum; the
rest are compile checks.

## 6. WASM backend

### 5.1 Module shape and duplication

The problem: a domain needs an isolated linear memory, but the code is the same
program. Duplicating the whole module per domain duplicates the stdlib bytes.

Decision: **one wasm module, one compiled `WebAssembly.Module`, many instances.**

- The page fetches and compiles the module once.
- A spawn creates a Worker and transfers the compiled `WebAssembly.Module` (it
  is structured-cloneable) plus the entry name and the port for the new domain.
- The Worker instantiates a fresh instance. Linear memory and globals are
  per-instance, so domains are isolated exactly as separate processes are.
- Code bytes are shared by the browser's module object, so there is no per-domain
  duplication of the stdlib.

Per-entry blobs remain possible as an option, not the default:

- a build tag per entry and a linker pass that emits one module per entry with
  only the packages that entry reaches;
- the shared runtime core (codec, map, render, channel transport) is the floor;
- a size report compares the shared-module build with the per-entry builds.

The runtime is partitioned by role so both shapes are possible:

| partition | contents | needed by |
|---|---|---|
| core | codec, map, render, slice helpers, text | every instance |
| transport | frame pump, ports, credit, close | every instance |
| stdlib | fmt, io, bytes, strconv, time, os subset | what the entry reaches |
| entry | the target function and its package | one instance |

### 5.2 JS shim

`moxie.js` exports a small API and installs the globals the runtime calls:

```
Moxie.start({ wasm, entry, ports, stdout, stderr, stdin, args }) -> handle
handle.exitCode
handle.shutdown()
globalThis.__moxieWrite(text, isErr)
globalThis.__moxieExit(code)
globalThis.__moxieSpawn(entryName, argFrame, channelSpec) -> port
globalThis.__moxieSend(chanId, frame)
globalThis.__moxieClose(chanId)
globalThis.__moxieShutdown()
```

- stdout, stderr and stdin are streams the host supplies (console, DOM, or a
  Playwright-collected buffer). Writes are synchronous calls; the shim buffers
  and flushes on the microtask queue for ordering.
- Channels are `MessageChannel` pairs. The parent holds one port, the child the
  other. A send posts a frame; a close posts a close frame and closes the port.
- Domain creation posts the compiled module, the entry name and the child port.
- The shim enforces the channel credit window and reports a violation the same
  way the native runtime does.
- A worker that throws before it installs its port reports on stderr and closes
  the breaker with an abort frame.

### 5.3 Blocking and the scheduler

TinyGo js/wasm runs goroutines cooperatively. A goroutine that blocks on a Go
channel yields to the scheduler, but a JS port event arrives on the JS event
loop, not on a Go channel. The runtime therefore:

- receives on a port through a JS callback that sends into a Go channel;
- when every goroutine is blocked on a channel and a port wait is outstanding,
  yields to the JS event loop so the callback can run (a `setTimeout(0)` pump
  installed at start);
- treats a closed port as a closed channel.

This is the highest-risk part of the wasm backend. The first milestone proves
it with a two-domain ping-pong before any stdlib work is attempted.

### 5.4 The os, fmt and time surface in the browser

The emitted stdlib expects a host:

| package | wasm implementation | absent |
|---|---|---|
| os | Args, Env, Getenv, Setenv, Exit, Stdin/Stdout/Stderr, Getwd (virtual `/`) | files, directories, processes, signals |
| time | Now, Sleep, Since, Format/Parse, timers | time zones beyond UTC, monotonic guarantees |
| fmt | the existing shim, output through the JS streams | none |
| io/bytes/strconv | emitted Moxie source, unchanged | none |
| net, crypto/x509, debug/* | not in scope | everything |

A file operation returns a named error, not a silent zero value. The shim
records the call so a test can assert the refusal.

## 7. Compiler and test-suite harness

`tests/mxtogo/matrix.sh` is the acceptance gate:

1. enumerate every directory with an `expect` file (the same corpus as
   `run.sh`);
2. host build and run (existing);
3. native TinyGo build per target and run; spawn fixtures exercise re-exec and
   stdio channels;
4. wasm build and Playwright run; spawn fixtures exercise Workers and ports;
5. diff against `expect`, with `expect-panic` handled as a non-zero exit;
6. write a matrix report: test, host, each native target, wasm, skip reason.

The wasm runner is one page per test with a fresh module instance and a
collected stdout/stderr buffer. A test timeout is a failure, not a skip. The
runner reports browser console errors in the failure output.

The current `wasm.sh` failures are part of this milestone: gzip's TinyGo build,
the stringer output difference, the modules emit failure, and the shell syntax
error introduced while it was being edited. None may remain when the matrix is
declared green.

## 8. Milestones and gates

| id | deliverable | gate |
|---|---|---|
| M1 | target flags (`-target`, native and wasm), wasm shim skeleton, stdout/stderr/stdin, exit code | done: 6 fixtures under Playwright |
| M2 | native single binary, entry dispatch, stdio frame pump, re-exec spawn | done: process_spawn and process_pingpong pass under TinyGo 0.45 |
| M3 | wasm Worker spawn, MessageChannel channels, scheduler pump | done: process_pingpong passes in Chromium |
| M4 | ordered select, credit window, close and abort on both | select, close and credit done on both; failure reporting done; abort frame pending |
| M5 | wasm os/time subset and refusal errors; fmt through streams | stdlib fixtures on wasm |
| M6 | runtime partition and optional per-entry blobs; size report | shared wasm builds with `-opt=z -no-debug`: int_default 197 KB, pingpong 322 KB, gzip 456 KB; harness prints the largest per run; per-entry blobs not needed at this size |
| M7 | full matrix on the corpus, wasm and linux/amd64 | matrix.sh validated on the domain cases (4/4 on host, native, wasm); full three-backend runs are green separately |
| M9 | transpile the Moxie compiler (`_mxc_stage4`) itself | pending: the emitter does not emit the Moxie `runtime` package |
| M8 | linux/arm64 cross build, darwin compile check | linux/arm64 emits and builds with `tests/mxtogo/cross.sh`; darwin is blocked in the stdlib (`sysMap` and the darwin syscall layer are absent), not in the transpiler |

## 8a. Compiler transpilation

`_mxc_stage4` imports `runtime` and `syscall` directly. The current emitter
rejects the input with `import "runtime": no emitted package and no native
shim`.

The runtime surface the compiler uses is ~170 identifiers: the arena API
(`Arena`, `ArenaAlloc`, `CurrentArena`, `RootArena`, `ManualArenaEnter/Exit`,
`ArenaScopeOf`, `FnArenaPush/PopFree`, `LiveArena*`), the codec entry points,
the hashmap and channel ABI (including the dual and structural variants), the
sovereign-arena hooks, defer/longjmp frames, panic, and the print helpers. It is
the compiler's own runtime, not a boundary that can be stubbed with a handful
of functions. A Go shim would have to reproduce all of it.

Round 67 (2026-12-24): the M9 wall was a compiler bug, not a transpiler bug - and
it is fixed.

Decisive experiment: `legacy/moxie build -a -o mxc-stage4-fresh ./_mxc_stage4`
built the compiler from the current source, and that binary run on the same
input FAILS THE SAME WAY:

    mxc: return operand has no type in Match (pkg path, value kind 1001, name nil)
    (3 RETVAL-UNTYPED reports before it)

The transpiled compiler had died at `(*StrStrs).Get` in mxutil instead, because
it walks the graph in a different order; the defect is the same one.

Cause: `buildIdent` returns a constant with neither a type nor a value for the
identifier `nil`, and `buildReturn`'s list path only treated `ssaIsNil(v)` (a nil
pointer) as "no value here". So `return nil, false` with named results - where
`nil` is a real placeholder constant - reached the emitter with no type and died
naming the function instead of the reason.

Fix: `ssaIsUntypedNil(v)` in `_mxc_stage4/ssa_builder.mx` (a const with nil type
AND nil value), and the return list takes the zero-of-result-type path for it.
That is the correct reading: an untyped nil in a multi-value return IS the zero
of its result position.

With the fix the transpiled compiler gets past mxutil and fails later, at
`undefined: mxutil` while compiling `strconv` - a package-binding problem in the
compiler's own import resolution, which is the next thing to chase.

Round 66 (2026-12-24): the arena-scope incoherence is fixed, and the M9 failure
is now an explicitly-nil constant whose value is also nil.

The `DSYNC scope closes on the wrong arena` lines are gone. They were real: the
shim's `ManualArenaEnter` incremented a counter without switching the arena, so
a manual phase allocated in whatever arena happened to be current and the
compiler's own scope validation caught it on exit. `ManualArenaEnter` now pushes
the current arena and installs the phase's, and `ManualArenaExit` pops it. That
is what Moxie does, and the compiler checks it for exactly the reason it found
it.

The remaining failure now reports its own value:
`RETVAL-UNTYPED result=0 kind=1001 val=nil` - a constant with a nil type AND a
nil value, at result position 0 of `(*StrStrs).Get`. A constant with both fields
nil is built in only two places: `ssa_builder.mx:2792` (`typ: res.Typ, val:
nil`, i.e. a call result whose signature result has no type) and `:4744`
(`typ: types.ObjectType(obj), val: nil`). The next step is to print `res.Typ`'s
owner at 2792.

The diagnostic itself was extended to print the constant's value, which is what
separated "untyped constant" from "constant with nothing in it".

Round 65 (2026-12-24): the M9 failure narrowed to one struct field.

`ssaKind(res)` is 1001, which is `ValKindConst` (the enum starts at 1000 in
`_mxc_stage4/ssa_types.mx:118`), so the value being returned is a constant whose
`typ` field reads nil. The kind field reads correctly from the same struct, so
the struct is there and the field is what is nil - this is not a garbage pointer.

The emitted Go for `(*StrStrs).Get` is correct on inspection, so the const is
built somewhere else and reaches the return. Candidates are the struct literals
that attach `typ` from a computed value:
`ssa_builder.mx:3314` (`coerceSendValue`, `typ: elem`), `:3345` (`typ: target`),
`:4475` and `:1837` (`obj.Typ`). Each is non-nil in the Moxie build, so the next
step is to instrument the one that fires and print the type and the pointer the
value was built at, in both builds.

A second signal worth chasing at the same time: the compiler's own arena-scope
validation prints `slot=-3439MB save=-3439MB depth=0` and `DSYNC scope closes on
the wrong arena` under the transpiled build. Those numbers are unsigned
subtractions of unrelated addresses, and a scope shim that reports incoherent
values is exactly the kind of thing that makes a later phase read state that was
never written.

Round 64 (2026-12-24): M9 opens - the transpiled compiler builds and type-checks.

`emit -o mxc-go ./_mxc_stage4` succeeds and the emitted module builds with Go
(9.7 MB binary). It runs: discovers packages, applies constraints, loads the
whole runtime package, and gets as far as type checking. It then fails inside
its own emitter - `return operand has no type in (*StrStrs).Get (pkg
moxielang.dev/pkg/mxutil, value kind 1001, name nil)` - so the transpiled
compiler is executing, not crashing on the shim.

Two shim gaps were hit and closed on the way:

- the runtime switch surface (`SetCodecSeenIndex`, `SetCodecSeenVerify`,
  `SetPoisonFree`, `SetProtectFree`) is now present as no-ops;
- the arena shim was a single fixed buffer that panicked with `arena overflow`
  once the compiler exceeded it. An Arena is now a list of regions: the current
  region is consumed and a new one added when full, and `ArenaReset`/`ArenaFree`
  RETIRE the region in use rather than rewinding. That is the load-bearing
  detail - the Go arena keeps storage because the program may still hold a
  pointer into it, so handing the same bytes out again lets the next allocation
  overwrite a live value. Rewinding to region zero is what corrupted state
  before the change.

Host corpus is still 92/0 after the arena change.

Open: the type error above. Its kind-1001 value carries a nil SSAType in the
transpiled compiler only, so the next step is to find whether the builder site
that should set it takes a different branch under Go (interface dispatch, map
iteration order, or a nil the Moxie build does not produce).

Rounds 61-63 (2026-12-24): `//:embed` is carried into the emitted program, and
the last unit failure is gone.

`secp256k1` loads its precomputed generator table from `rawbytepoints.bin`
through `//:embed`. The Go build context only scans `.go` files, so the pattern
never reached `pkg.EmbedGlobals`, the loader could not match the directive, and
the emitted package declared `var bytepoints []byte` with no data behind it. The
table was therefore all zeros, `ScalarBaseMult` returned the point at infinity,
and `sk.PubKey()` gave a zero coordinate - which is exactly the failure the
schnorr test reported.

The emitter now writes the bytes as a generated `init` that fills the declared
variable (`rawbytepoints_embed_gen.go`), which needs no `//go:embed` support in
the loader and works on host, native and wasm alike. Measured on a standalone
program: `pk` and the value parsed back from its 32-byte serialization are the
same non-zero key.

With that, the stdlib unit suite is **11 of 11 on host and 11 of 11 in the
browser**, and the corpora are unchanged: sweep 130/0, host 92/0, native 87/0.

Round 60 (2026-12-24): the bytealg import cycle is gone, and the stdlib unit
suite is 10 of 11 on both targets.

The cycle was `bytealg(test) -> testing -> os -> io/fs -> path -> bytealg`, and
it came from two edges that had no business being there:

- `io/fs/readdir.mx` reached `internal/bytealg.CompareString` for a sort of
  directory names, and `path` reached `IndexByteFrom`/`LastIndexByteString`.
  `io/fs` now has a local `nameLess`; the bytealg edge out of the layer below
  `os` is what made every package that `testing` pulls in through `os` cycle.
- `testing` imported `os` only to call `os.Exit(1)` on a failed run. Panic is
  death in Moxie and is the same outcome, so it panics instead and the `os`
  dependency disappears - which is what lets a package that `os` itself depends
  on have tests at all.

`internal/bytealg`'s own test now passes. The only unit failure left is
`crypto/ec/schnorr`, the upstream `sk.PubKey()` defect.

Rounds 55-59 (2026-12-24): the bounded-target select is fixed properly.

A `select` that reached the post-order pass on a non-host target (one nested in
another select's clause body, which the pre-order channel lowering never visited)
was lowered by the host path, which copies each arm verbatim - so a raw
`case <-expired:` survived onto a `*moxierun.Chan[struct{}]`, and a struct is not
a channel. `selectStmt` now routes those through `chanSelect` (the Poll/TrySend
lowering) whenever the target is not host, and both paths share one sequence
counter so their generated labels cannot collide.

That exposed a second gap: `addFatalReturn` filled the missing tail return for
declarations only, not for function literals. A closure whose switch default
calls `Fatal` still needs a return in Go, because `Fatal` is an ordinary call.
Literals get the same tail now.

Result: `crypto/x509`'s unit test builds and passes for wasm, and the corpus is
unchanged on all three targets (92/0 host, 87/0 native, 87/0 wasm).

Round 54 (2026-12-24): the stdlib's tests run in a browser. `tests/mxtogo/unitwasm.sh`
emits each package with `-test -target wasm`, builds it with TinyGo and runs it
through the Playwright driver:

    unitwasm pass 8 fail 3      (same eight as the host suite)

e.g. `crypto/siphash` reports its seven reference-vector tests as PASS inside
the browser runtime. So the objective's "run the stdlib test suite inside a
playwright runtime" is met for every package whose tests the transpiler can
build, with the same three exceptions as the host:

- `crypto/ec/schnorr`: the upstream `sk.PubKey()` defect (round 53).
- `internal/bytealg`: import cycle through the os shim.
- `crypto/x509` (wasm only): `net/net_fake.go` keeps a raw `case <-expired:` on
  a `*moxierun.Chan[struct{}]`, and a struct is not a channel. On host the same
  file compiles, so the select lowering for the bounded target leaves one
  receive form unconverted. Not fixed yet.

Round 53b (2026-12-24): the wasm suite caught a regression the host suite
cannot see: `moxierun` imported `syscall` for the new `Syscall6`, and the Go
`syscall` package does not build for js/wasm ("unknown GOOS/GOARCH for syscall:
js/wasm"), so all 87 wasm cases failed at the tinygo step. `Syscall6` now lives
in two shims - `syscall_host.go` (real call) and `syscall_js.go` (returns
ENOSYS, because a browser has no kernel) - and both embed into the module.
wasm is 87/0 again.

Round 53 (2026-12-24): another subslice-write defect, this time in
`crypto/ec/secp256k1`. `SerializeCompressed`/`SerializeUncompressed` filled the
buffer by calling `PutBytesUnchecked(b[1:33])`, and a Moxie subslice is a copy:
the writes landed in a throwaway and the serialized key was zeros. Both
serializers write into a temporary and copy back now. The XChaCha20 test in
`x/crypto/chacha20poly1305` passes (4/4) and the unit suite is 9 of 11.

`schnorr`'s remaining failure is deeper: `sk.PubKey()` itself is wrong - the
coordinate is zero before serialization, and the reference compiler dies with a
fault on the same program. Field arithmetic that relies on aliasing is broken
upstream; the transpiler is not the cause.

Round 52 (2026-12-24): `hChaCha20` wrote its output through a nil named result
(`out` was never assigned `dst`), the same "nil is not checked" shapes as
`time` and `rsa`. Fixed to `out = dst`; the chacha test that panicked in
`encoding/binary.PutUint32` now passes.

Round 51 (2026-12-24): the runtime syscall entry is implemented, and the last
three unit failures are now named rather than mysterious.

- `internal/runtime/syscall.Syscall6` is an assembly file in Moxie (`.S`). It is
  a bodiless declaration in the emitted package, and the stub filler panicked on
  it. `moxierun.Syscall6` now calls the Go runtime's own `syscall.Syscall6`, and
  the filler generates a body for that one function. The runtime import is added
  through the same gate the rest of the emitter uses (a synthetic import spec is
  invisible to `pruneUnusedImports`, which drops it).
- `crypto/ec/schnorr` runs its tests now and fails on a real defect:
  `schnorr.SerializePubKey(sk.PubKey())` yields 32 zero bytes, so `ParsePubKey`
  rejects the point. The reference compiler is worse on the same program - it
  dies with a fault in the serializer before printing anything. The secp256k1
  key serialization is broken upstream, and the same program built from the
  Moxie source proves it without the transpiler in the loop.

Measured after the changes: unit 8/11, host corpus 92/0. The three unit failures
left are crypto/ec/schnorr (above), x/crypto/chacha20poly1305 (panic in
encoding/binary.PutUint32 on a zero-length destination) and internal/bytealg
(import cycle testing -> os -> io/fs -> bytealg through the os shim).

Round 50 (2026-12-24): the stdlib's own tests run. `tests/mxtogo/unit.sh` builds
a package with `emit -test`, which merges the package's `_test.mx` files and
replaces the loader's generated test main with a runner that imports the package
by path and calls `testing.Main`. Result on the host:

    8 of 11 stdlib test packages pass

    FAIL crypto/ec/schnorr          panic "linkname Syscall6 is not implemented"
    FAIL x/crypto/chacha20poly1305  panic in encoding/binary.PutUint32, zero-length slice
    FAIL internal/bytealg           import cycle: testing -> os -> io/fs -> bytealg

Getting there needed:

- `emit -test` (the loader's `TestConfig.CompileTestBinary`), a `TestDir` on the
  program, and a generated `test_main.go` that imports the package under test at
  its real import path. The loader's own main imports it as ".", which a module
  path cannot hold and which Go's internal-package rule then rejects.
- `mxlist` maps an absolute directory under the stdlib root to its import path,
  so a directory target stops looking like ".".
- Emitted files ending `_test.mx` are written as `_test_mx.go`: Go treats
  `_test.go` as test-only source and silently left them out of the build.
- A numeric argument the emitter itself wrapped in `int32(...)` has no type
  info, so the `...fmt.Stringer` conversion missed it and `t.Fatalf("%d", n)`
  failed to compile. `conversionKind` reads the cast back.
- `runtime.entersyscall`/`exitsyscall` are no-ops on the Go target (Go does its
  own syscall accounting).

Two Moxie defects fixed on the way, both the same shape - a nil-receiver check
that the language never lets the body reach:

- `crypto/rsa`: `(*PSSOptions).saltLength()` checked `opts == nil` inside the
  method. `saltLength` is a free function now; the PSS certificate test passes.
- `time`: recorded in round 46.

Round 49 (2026-12-24): test mode begins.

Round 48 (2026-12-24): a second architecture. The sweep takes
`SWEEP_GOOS`/`SWEEP_GOARCH` and builds the emitted module for that target, so
the whole stdlib can be checked per platform:

    SWEEP_GOARCH=amd64   130 pass / 0 fail
    SWEEP_GOARCH=arm64   130 pass / 0 fail

The emitted arm64 module is a real aarch64 ELF. Nothing here can run it (no
qemu on this box), so arm64 is a build check, and it earned its keep by finding
three defects on a path that had never been compiled:

- `internal/cpu/cpu_arm64_hwcap.mx`: the `hwcap_*` bits were untyped bindings
  (int) passed to a `uint32` parameter. Typed `uint32`.
- `syscall/zsyscall_linux_arm64.mx` had no `Dup2`, which `os/exec_linux.mx`
  calls. arm64 has no `SYS_DUP2`; `Dup2` is `Dup3(old, new, 0)`, the same
  definition Go's own arm64 port uses.
- `hash/crc32/crc32_arm64.mx` called `crcRawUpdate`, which lived only in the
  amd64 file. The function is portable Go (a reflected register update), so it
  moves to `crc32_generic.mx`, untagged; arm64 has no assembler kernels of its
  own and both architecture files need it.

Platform matrix, measured: Moxie's loader accepts only amd64, arm64 and wasm
(`GOARCH=wasm requires GOOS=js`; a wasip1 emit is refused), so those three are
the valid targets and all three build. TinyGo supplies linux/amd64 for native
and the js/wasm family for the browser runtime.

Round 47 (2026-12-24): spawn on native is real parallelism. TinyGo's default
scheduler is cooperative; `-scheduler=threads` backs each goroutine with an OS
thread. Measured on this machine, two CPUs in the box:

    3 domains, 3n work each (n = 30,000,000)   serial-ms 133   parallel-ms 57

so a spawned domain runs concurrently with its parent, which is what Moxie says
a domain is (a thread, not a coroutine). `tests/mxtogo/native.sh` now builds
with `-scheduler=threads` (override with `MXC_TINYGO_SCHEDULER`), and the whole
native suite is green under it: 87/0.

New case `tests/mxtogo/cases/process_multi_entry`: one binary with three spawn
targets (`doubler`, `tripler`, `negator`), launched by name. The launcher gained
an explicit `case "main":` so the program itself is a named entry too - a
supervisor starts N copies of the same binary with `--moxie-entry=main`, which
was verified by running two copies concurrently and getting identical output
from both. Passes on host, native and wasm.

The fork-per-domain model stays out: the user's call is threads, and
`CLAUDE.md` says the same (a domain is a thread in one process; the fork model
cost PIDs, pdeathsig, waitpid and stray processes).

Round 46 (2026-12-24): a second stdlib case, `tests/mxtogo/cases/stdlib_text`,
covers text, maths, compression, sorting and time: `bytes.Split`/`Join`,
`utf8.DecodeRune`, `math.Sqrt`/`Pow`/`Abs`, `gzip` compression, `slices.Sort`,
`time.Date` + `Format` + `UTC`, `strconv.Quote`, `fmt.Sprintf`. It passes
identical on host, TinyGo native and wasm (386574 bytes), against a reference
run of the same source built by `legacy/moxie`.

Two real defects came out of it, one in each side:

- **Moxie stdlib (fixed here):** `time.Time.UTC()` returned a Time whose
  `loc` was nil (nil means UTC, as in Go), and `Format` then called
  `loc.get()` on that nil receiver. Moxie refuses a method call on a nil
  receiver before the body runs, so the nil check *inside* `get()` could never
  be reached: `t.UTC().Format(...)` and `time.Date(..., time.UTC())` panicked
  with "nil receiver: (*time.Location).get called on nil". A free function
  `locGet` now holds the nil check and the five call sites go through it.
  Fixed in `src/time/` and synced to the patched snapshot.
- **Emitter:** `println` of a float printed Go's shortest form
  (`1.4142135623730951`); Moxie's builtin float Stringer is a signed mantissa
  with six decimals and a signed three-digit exponent
  (`+1.414214e+000`). `moxierun` formats floats that way in both the
  `println` path and the `AsStringerFloat*` adapters.

Round 45 (2026-12-24): the stdlib runs in the browser. A new case,
`tests/mxtogo/cases/stdlib_digest`, walks a slice of the stdlib that is pure
computation - sha1/sha256/sha512/md5, hmac-sha256, crc32, base64, hex,
`net/url`, `strconv` and `sort` - against known-answer values, and passes
identical on host, TinyGo native and wasm+Playwright (443887 bytes). The
answers are the published digests (sha256("abc") = ba7816bf..., hmac-sha256
f7bc83f4...), so the case is a real correctness check, not a self-consistency
one.

Two emitter gaps it exposed:

- `//go:wasmimport` must sit on a declaration with no body, but the stub filler
  gave every bodyless function an implementation. A wasmimport declaration now
  keeps its empty body. The Moxie tree's `crypto/internal/sysrand/rand_js.mx`
  is the first such function the transpiler has met.
- The transpiler had no `crypto/internal/sysrand`, so the wasm build pulled in
  the Moxie bridge that the runner does not export. A shim now takes entropy
  from the Go standard library, which works on every target including js/wasm,
  and `panic`s if the source fails rather than zero-filling.

Round 44 (2026-12-24): real Moxie programs build. `cmd/mxcore` (the compiler's
census tool, a 30-line report over the compiler source) now transpiles and runs,
and its output is byte-identical to the Moxie compiler's own build of the same
program - on three toolchains:

  moxie  (legacy/moxie)           30 lines
  go     (emit -target host)      30 lines, diff empty
  tinygo (emit -target native)    30 lines, diff empty

`cmd/mxcover` transpiles and builds too. That is the short path the transpiler
exists for: a current-language Moxie program builds today, without the Moxie
compiler in the loop.

What that needed:

- `os.Stdout`/`Stderr`/`Stdin` are `*File` in Moxie, not `io.Writer`; the shim
declared them as interfaces, so `os.Stderr.WriteString` did not exist. They are
`*File` now.

Two things recorded and deliberately NOT done:

- The transpiler briefly rejected programs for the compiler's user-code
restrictions (unnamed results, parenthesized call targets, main must select on
shutdown). That is the wrong axis: this is a code generator, not a second
checker, and the programs it consumes have already been accepted. Reverted. The
`tests/data` differential it was built on stays useful as an emitter test.
- `cmd/mxlex` and `cmd/gen-unicode-tables` are stale: they still call `append`,
and `cmd/mxlex/scanner.mx` is Go-era `int`/`byte` code. The `append` calls are
rewritten to `push`; the type drift is a port, not a fix, and is not done.

Measured on the final binary: sweep 130/0, host corpus 89/0.

Round 43 (2026-12-24): differential against the reference compiler. The unit
suite's own fixtures (`tests/data`) are now compared against `legacy/moxie`
output rather than against a hand-written `expect`: **11 pass / 0 fail**, with
every run's stdout and exit status identical. That found three defects the
corpus could not see.

- `go` is not a Moxie keyword and one fixture names a spawn target's channel
  `go`; Go rejects that. A keyword pass renames every Moxie identifier that Go
  reserves, keyed by `types.Object` so every use in every file moves together
  (`go` -> `mx_go`).
- `fmt.Printf` in the shim takes `...any`, but Moxie's takes `...Stringer`
  because it has no `any`. The argument conversion was turning numbers into
  their `String()` text, so `%d` printed `%!d(string=8192)`. The printf family
  is exempt from the stringer conversion now; `%d` sees the number.
- A Moxie subslice **does not alias** its parent and an out-of-range index
  clamps to an empty slice; Go panics instead. `s[a:b]` and `s[a:b:c]` now lower
  to `moxierun.Reslice`/`Reslice3` (clamp, then copy). The synthetic call records
  its type in `info.Types` so later passes still see the slice type.
- Moxie panic prints `panic: <text>` and exits 134; `Fatal` used to print the
  bare text and exit 2. Host and wasm now both prefix `panic:` and the host
  exits 134 (a SIGABRT death, without Go's own goroutine dump).

The reference compiler needed the workspace module fixed to be usable at all:
`/home/mleku/moxie/moxielang.dev/pkg` was 52 files behind the snapshot and its
`mxregexp` still used `const (` where the current language requires `enum (`.
Synced from the snapshot; `legacy/moxie` builds every fixture afterwards.

Measured after the changes: sweep 130/0, host corpus 89/0, native 84/0.

Round 42 (2026-12-24): the sweep is clean. **130 pass / 0 fail**; host 89/0,
native 84/0.

The last wall was `x/net/idna` and then `net/http` itself:

- `norm.NFC` is a `const` of a named basic type, so a pointer method cannot be
  called on it; a named **basic** type's methods are now value receivers (it has
  no fields to write), which also made `runeError` implement `error` as a value.
  The pointer-shaped scans are skipped for basic receivers because a copy of a
  number loses nothing.
- `slices.Sort` on text is `moxierun.SortText` (and `SortBytes` when the element
  is a byte); `cmp.Compare`/`cmp.Less` on text are `CompareText`/`LessText`.
  Go's `cmp.Ordered` does not include `[]byte`, and rewriting the argument was
  cheaper and more honest than widening a constraint Go cannot express.
- An element that implements an interface only through a pointer is stored as
  its address in a slice literal and in `push`/`put`, and the interface is named
  so `Push` infers its element type from the slice.
- `unsafe.Pointer(x)` on a float operand becomes `unsafe.Pointer(&x)`; the wrap
  is deliberately narrow (float32/float64 only) because a `uintptr` operand must
  not be addressed - widening it broke the whole tree once.
- `error` passed to a `fmt.Stringer` parameter (fixed and variadic) becomes
  `moxierun.AsErrorStringer`; the variadic loop now `continue`s instead of
  returning after the first tail argument.
- `math/rand` is a shim with the `int32` surface, `runtime` gained `Stack`,
  `SharedBuffer`, `ArenaAcquire`, and `time` gained `Compare`/`IsZero`/`IsDST`/
  `String` plus `Timer.C`.
- The sweep skips `*/internal` targets: Go forbids the generated root `main`
  from importing an internal package.

One regression came out of the corpus and is worth recording: `Lit` had been
simplified to `[]byte(s)`. A conversion of a **constant** string is emitted as a
shared read-only global, so two separately written literals had the same header
and `[]string` slice equality (which compares element headers) turned true. The
allocating `make`+`copy` body is restored and the comment now says why.

Round 41 (2026-12-24): the crypto stack lands. Patched sweep **128 pass / 3
fail** (from 124/7); host 89/0.

- `goImplements` applies Go's method-set rule directly (a method with a pointer
  receiver is not in the value's set; for `*T` it is). The patched `go/types`
  follows Moxie's wider rule, so `types.Implements` was answering yes where Go
  says no - that is why interface returns were never wrapped.
- `pointerInterfaceReturns` therefore wraps `crypto.PrivateKey`/`PublicKey`
  results, and `pointerTypeSwitchCases` rewrites a value case to its pointer form
  when only the pointer implements the switched interface, dereferencing the
  switch binding in a single-type clause (`switch pk := x.(type)`).
- Type switches with no binding (`switch x.(type)`) are handled too; the
  assertion lives in an `ExprStmt`, not an `AssignStmt`.
- An assignment into an interface variable stores the address when only `*T`
  implements, matching the return path.
- `compositeText` converts a Moxie text **map key** to a Go string.
- `identIs` unwraps parentheses, so `(n) = moxierun.Push((n), ...)` counts as a
  receiver write and keeps the pointer receiver.

`crypto/ec/schnorr`, `crypto/x509` and `crypto/tls` now build. The 3 left are
`net/http`, `net/http/cookiejar` and `net/http/internal`, all blocked by
`x/net/idna`: `norm.NFC.IsNormalString` (a package binding whose emitted form is
not addressable) and `runeError` assigned to an `error` variable.

Round 40 (2026-12-24): the last 7 are the same 7; **124/7** and host 89/0 are
unchanged, and two changes were reverted after the corpus caught them.

Kept (each verified by corpus plus sweep):

- `pointerInterfaceReturns` covers **multi-result** returns: a result whose
  interface is satisfied only through `*T` is returned as `&local` from a
  closure that names the interface. `exprTypeOf` resolves a node a pass created
  after type checking (a conversion names its type; a wrapper copies its
  argument's).
- `textArgs` converts a text argument for a `fmt.Stringer` parameter, including
  the variadic tail, and treats an already-wrapped `moxierun.Lit` as text.
- `toByteElem` converts a named byte-slice element (`cryptobyte.String`) when
  `push`/`put` targets a `[]byte` slice.
- `fixQualifier` rewrites a package qualifier to the file's import alias, so a
  synthetic type expression cannot collide with another package of the same name
  (`cryptobyte_asn1` against `asn1`). This was `undefined: asn1.Tag`.
- `customMapLit` gives an elided key/value literal its type: `Pair{K: {...}}`
  is not legal Go.
- `goComparable` treats a struct with a text field as non-comparable, because
  that field becomes `[]byte`; such maps go to `moxierun.Map`.
- `addAssignGuards` no longer emits `_ = _` for a blank in a var block.
- `os` shim: `IsNotExist`, `IsExist`, `IsPermission`, `IsTimeout`.

Reverted, with the measurement that did it:

- Giving a **value receiver** to a non-mutating method on a named slice or map
  made `ed25519.PublicKey` satisfy `crypto.PublicKey` as a value, which is what
  Moxie's interface rules assume. `tests/features/push/{pop,named_value_recv}`
  then produced wrong output: a Moxie value receiver on a named slice writes
  the caller's header, which a Go value receiver cannot. The pointer receiver
  stays and interfaces are satisfied through `pointerInterfaceReturns`.
- An assignment branch that converted any value assigned to a kept Go string
  (`Error`/`String` result or a string variable) broke `errors.joinError.Error`
  and `moxielang.dev/pkg/token.Pos.String`, where the kept-string destination is
  not detected as such at rewrite time; both emit correctly without it.

The 7 that remain, with their current first error:
`crypto/ec/schnorr` (named text type assignment in `Error()`), `crypto/x509`
(`errors.joinError.Error` again, a different site), `crypto/tls` and
`net/http{,cookiejar,httptrace,internal}` behind it.

Round 39 (2026-12-23/24): text representation settled, and the asn1 dependents
fall. Patched sweep **124 pass / 7 fail** (from 118/13); host 89/0, native 84/0,
wasm 84/0 (462028 bytes).

The struct-field keeping heuristic was wrong and is gone:

- A named `type X string` is emitted as `[]byte` unless it is used as a Go map
  key (`mapKeyStringTypes`), because `[]byte` is not comparable and map keys are
  already Go strings. `maps/keys` is the corpus case that holds that line.
- Struct text fields are always `[]byte`. `keptStringTypes` (the old
  generic-instantiation and comparison scan) is deleted: a struct used as a
  generic argument does not have to keep its fields comparable, and `==` on such
  a struct is already routed through `moxierun.BytesEqual`.
- `compositeText` converts by **target field type**: a plain Go-string field
  takes `string(value)`, and only when that field is actually emitted as a
  string.

Descriptor handling: `moxierun.TypeDesc`/`TypeFromDesc` box a `reflect.Type` as
the `unsafe.Pointer` a Moxie descriptor is declared as; the emitter boxes every
`reflect.TypeOf` result passed into an `unsafe.Pointer` parameter and every
`(*T)(unsafe.TypeOf(x))` cast. `runtime.RawType` now carries the reflect.Type
and implements `Kind()`, so `x/crypto/cryptobyte` compiles.

`archive/zip`, `crypto/ec`, `crypto/ecdh`, `crypto/ecdsa`, `crypto/rsa`,
`crypto/secp256k1` and `crypto/ec/ecdsa` now build. The 7 left:

- `crypto/x509`: returning `ed25519.PublicKey(der)` where `crypto.PublicKey` is
  wanted; `Equal` has a pointer receiver, so the value does not satisfy the
  interface - the return path needs the same treatment assertions got in
  round 32.
- `crypto/ec/schnorr`, `crypto/tls`: same interface-return class.
- `net/http` and its three subpackages: `x/crypto/chacha20` fails on
  `cannot use _ as value or type`.

Harness: `run.sh` now uses `timeout -k 5` and `native.sh` gained
`timeout -k 5 "$RUN_TO"` with `RUN_TO=${MXC_RUN_TIMEOUT:-20}`. The orphaned
`./prog` processes were the futex-park case, whose program ignores SIGTERM, and
they accumulated one per corpus run.

Round 38 (2026-12-23): the `encoding/asn1` wall is down at the compile level.
Patched sweep **118 pass / 13 fail**; host 89/0.

The descriptor problem was solved as a substitution, not a layout port:

- `shims/asn1_typeinfo.go.txt` replaces `typeinfo.mx` for the Go target: the
  same identifiers (`_rawType`, `aKind`, `ak*`, `_sf*`, `fieldData`,
  `fieldOffset`, `fieldTag`, `fieldExported`, `fieldName`, `typeName`,
  `makeSliceOf`, `sliceIndex`, `makeZero`, `arenaBytes`, `arenaInts`,
  `zeroBytes`, `memcpy`) implemented over `reflect.Type`. Descriptors are
  interned by `reflect.Type`, so the identity comparisons asn1 relies on keep
  working.
- The emitter drops `encoding/asn1/typeinfo.mx` and writes the shim into that
  package.
- A Moxie descriptor is typed `unsafe.Pointer`, and Go's is `reflect.Type`, so
  the boundary carries a box: `moxierun.TypeDesc(t reflect.Type) unsafe.Pointer`
  and `TypeFromDesc`, plus an emitter pass that boxes the argument whenever a
  `reflect.TypeOf` result is passed into an `unsafe.Pointer` parameter, and
  `rewriteRawTypeCasts` turning `(*_rawType)(x)` into `_rawTypeOf(x)`.
- `shims/runtime.go.txt`: `ArenaOwning` over an arena registry, and
  `Time.Zone()` returning `int32` (the `int32` return is the Moxie signature).

`encoding/asn1` now emits and builds. The 13 remaining are its dependents, each
with its own next wall:

- `crypto/x509`, `rsa`, `tls` (and through them `net/http`): the bundled
  `crypto/internal/fips140/rsa` fails with `name choice not exported by package
  bigmod`.
- `net/http` (via `x/crypto/cryptobyte`): `runtime.RawType` has no `Kind` and
  `runtime.Int32` is undefined; the Moxie reflection shim needs the surface
  cryptobyte uses.
- `archive/zip`: a Moxie text struct field emitted as Go `string` while its
  initialisers are `[]byte` (`fileListEntry.name`, and `moxierun.Lit("./")` at
  1050).

Round 37 (2026-12-23): the source cluster is closed down to one package.
Patched-snapshot sweep **117 pass / 14 fail**; host 89/0.

- `shims/time.go.txt`: `UTC()`/`Local()` (Moxie calls them as functions) and
  `In` returning the wrapper `Time`. Without `In` the emitted `archive/zip` code
  mixed `time.Time` with `moxieout/time.Time`.
- `src/hash/fnv`: the missing `prime64a` binding; `prime64` stays `sum64`.
- `src/crypto/ec/ecdsa`: recovery-code arithmetic kept in `int32` at the
  boundary (`int32(sigRecoveryCode)` masks, `byte(compactSigMagicOffset)`).
- `src/crypto/ec/ecdsa` now emits and fails only through `encoding/asn1`, so it
  is off the list as a own-source defect.
- Sweep target selection: `*_test.mx` files are excluded, which removed the
  `crypto/secp256k1` failure (`TestBIP340Vectors` is test-only).

Remaining 14: `encoding/asn1` and the twelve packages behind it, and
`archive/zip` (a Moxie text field emitted as Go `string` while its initialiser
is `[]byte`; the field-type rewrite misses that struct).

### The asn1 wall, design for round 38+

`typeinfo.mx` (340 lines) parses the Moxie runtime's type descriptors out of
memory. The Go target has no such memory but does have `reflect`, so the plan is
a substitution, not a port of the layout parser:

1. `shims/asn1_typeinfo.go.txt` implements the same package-level identifiers
   (`_rawType`, `aKind`, `ak*`, `_sf*`, `_rawTypeOf`, `zeroBytes`, `makeZero`,
   `arenaBytes`, `arenaInts`, `makeSliceOf`, `sliceIndex`, `memcpy`) over
   `reflect.Type` and real Go slices.
2. The emitter drops `encoding/asn1/typeinfo.mx` for the Go target and adds the
   shim file to that package.
3. `(*_rawType)(unsafe.TypeOf((*T)(nil)))` becomes
   `_rawTypeOf(unsafe.TypeOf((*T)(nil)))`.

The hard part is not the descriptor: it is that `asn1.mx` stores **pointers to
slice headers** and rebuilds slices by hand, and Moxie's header is
(data, len int32, cap int32) while Go's is (data, len int, cap int). Those sites
must become real Go slices, which is why this is a port of the asn1 parse/marshal
paths and not a shim of the four helpers alone.

Round 36 (2026-12-23): second source pass and the shim holes it exposed.
Patched-snapshot sweep **115 pass / 16 fail**; stock snapshot **107/24** (no
regression); host 89/0, native 84/0, wasm 84/0 (462420 bytes).

- `shims/time.go.txt`: `Location` (`= gotime.Location`), `Month` (`=
  gotime.Month`), `January`, `Date`, `LoadLocation`, `FixedZone`. `Location()`
  is an explicit method because the embedded Go method returns a pointer the
  emitted code names `*time.Location`.
- `shims/binary.go.txt`: `MaxVarintLen16/32/64` and `PutVarint/Varint/`
  `PutUvarint/Uvarint`.
- `src/hash/fnv`: the FNV-a loops need their own prime bindings (`prime32a`,
  `prime64a`); a named sum type cannot take the other variant's.
- `src/image/png`: `f = int32(ftNone)` where the writer's filter variable is
  `int32`, and `mul uint32`.
- `src/debug/buildinfo`: the alignment arithmetic runs in `int32`, converted
  from the `uint64` binding.
- `src/archive/zip`: extra-field IDs `uint16`, `msdos*` bits `uint32`.

A wrong receiver in the first `Location` method (`t.t` on an embedded struct)
broke every target that imports `time`; the sweep showed 76/55 until it was
fixed, which is why the full sweep is the gate for a shim edit and not the
package under test.

Remaining 16: the asn1 group (`encoding/asn1`, `crypto/{ec,ecdsa,rsa,tls,x509,
ec/schnorr,ec/secp256k1}`, `net/http{,,cookiejar,httptrace,internal}`),
`crypto/ec/ecdsa`, `crypto/secp256k1`, `archive/zip` and `hash/fnv`/`image/png`
next sites.

Round 35 (2026-12-23): the typed-binding source sweep. Measured against a
patched copy of the snapshot: **112 pass / 19 fail** (the stock snapshot still
reads 107/24, because these are edits to `src/`, not to the emitter).

Fixed in `src/` at the use site, which is where `docs/decisions.md` R17/R39 says
they belong (a binding is a variable with a fixed type; untyped constants are
not the design):

- `hash/fnv`: the sum types are named, so `sum32(offset32)` and the prime
  constants are typed at their declarations.
- `compress/bzip2`: `poly uint32`.
- `debug/buildinfo`: `buildInfoHeaderSize uint64` and `buildInfoAlign uint64`.
- `debug/gosym`: `oldQuantum uint64`.
- `image/png`: the filter constants are `byte`, and the writer's `mul` is
  `uint32`.
- `text/scanner`: the `Scan*`/`SkipComments`/`GoTokens` masks are `uint32`.
- `archive/zip`: the extra-field IDs are `uint16` and the `msdos*` attribute
  bits `uint32`.
- `log/syslog`: the priority masks are converted to `Priority`.
- `evloop`: epoll masks converted to `uint32`.
- `index/suffixarray`: the dual-stack offsets converted to `int32`.

Shim: `encoding/binary` gained `PutVarint`, `Varint`, `PutUvarint`, `Uvarint`.

Host corpus 89/0 after the shim addition. Native and wasm were not re-run (the
only shared change is additive), so they stand at round 34's 84/0 each.

The 19 that remain are the asn1 group plus the next follow-on site inside
`archive/zip`, `debug/buildinfo`, `hash/fnv`, `image/png` and
`index/suffixarray`.

Round 34 (2026-12-23): `iter` and `archive/tar` build. Sweep **107 pass /
24 fail**; host 89/0, native 84/0, wasm 84/0 (462420 bytes).

- A bare `return` inside a function literal was being filled with the
  **enclosing declaration's** named results, which produced `return next, stop`
  inside a closure. The emitter now pushes a nil function scope for a
  `*ast.FuncLit`, `e.returns` stops at it, and the other `fnStack` consumer
  (`keptResult`) treats nil as "no enclosing declaration". That panicked
  `archive/tar` before it could build.
- `relaxComparable` is now per parameter, and covers **type declarations** as
  well as functions: `maps.Clone[K comparable, V comparable]` could not take a
  `[]byte` value before, and `iter.Seq[V comparable]` kept a constraint that
  `Pull[V any]` (relaxed) could not satisfy. A parameter stays `comparable`
  only when it is used as a Go map key; `moxierun.Map[K, V any]` is a struct, so
  a rewritten map no longer forces the constraint.
- `runtime.Goexit` added to the runtime shim (the coroutine machinery calls it).
- `textArgs` converts text arguments for a **byte-slice** parameter as well, not
  only for a text parameter.
- `stringVars` is keyed by the **variable object**, not by name. A same-named
  local in another function was inheriting the "kept as Go string" marking,
  which is what made `archive/tar`'s `data` a Go string and then failed every
  `[]byte` use of it.

Remaining 24: the asn1 group (`encoding/asn1` and the ten packages behind it)
and the typed-binding/mixed-comparison source sites, plus `log/syslog` (fixed in
the repo, needs a new snapshot).

Round 33 (2026-12-23): the sweep harness was measuring the wrong thing.
Sweep **106 pass / 25 fail** of 131 targets.

- A generated target must reference a **function, var or const**; a type is not
  usable (a generic type or a constraint interface cannot be named without
  instantiation), so `cmp`, `maps`, `iter`, `slices`, `unique`,
  `container/heap`, `crypto/hkdf` and `crypto/pbkdf2` were failing for the
  harness's reasons, not the transpiler's. They are no longer targets.
- Moxie's package-scope declaration form is a bare binding (`sweepref = pkg.X`);
  `var` is a function-scope keyword. The old `var _ = pkg.X` was rejected by the
  loader for every generated target.
- `pkg/` packages resolve as `moxielang.dev/pkg/<name>`; the sweep used
  `moxielang.dev/<name>`, so all nine `moxielang.dev/*` targets failed to
  resolve. With the paths corrected they pass.
- `unsafe`, `builtin` and `syscall/js` are no longer targets.

The 25 that remain are the ones the plan already tracks: `encoding/asn1`'s
descriptor wall (which takes `crypto/ec`, `ecdsa`, `schnorr`, `secp256k1`,
`rsa`, `tls`, `x509`, `net/http`, `net/http/httptrace` and
`net/http/internal` with it), the typed-binding/mixed-comparison source sites
(`archive/zip`, `compress/bzip2`, `debug/buildinfo`, `debug/gosym`, `evloop`,
`hash/fnv`, `image/png`, `index/suffixarray`, `text/scanner`,
`crypto/ec/ecdsa`, `crypto/secp256k1`, `log/syslog`), and `iter`'s Go-side
method mismatch, which also blocks `archive/tar`.

Round 32 (2026-12-22/23): pointer-receiver type assertions finished, and the
build scratch moved off tmpfs. Sweep **101 pass / 44 fail** (from 99/46).

- `pointerAsserts` now decides from the **emitted receiver form**, not from
  `types.Implements`: Moxie's checker accepts a value whose interface method is
  declared on a pointer receiver, so the first version never fired.
  `crypto/ed25519` (`x.(PublicKey)`) and `image/gif`
  (`e.g.Config.ColorModel.(image.Palette)`) now build.
- The comma-ok form is rewritten in a **pre-order** pass, because the
  post-order visitor reached the child assertion first and produced
  `v, ok := moxierun.Assert[T](x)` (one value for two variables). The `:=`
  token is left alone.
- Backends on this revision: host 89/0, native 84/0, wasm 84/0 (462420 bytes).

Disk incident, cause and fix (rounds 30-31 were blocked by it):

- `/tmp` here is **tmpfs** (7.6 G). The fill was Go build scratch (`$WORK`
  under `/tmp`) plus a dozen debug transpiler binaries, not the Go build cache:
  the cache was 11 G on `/`, which had 147 G free. The failure surfaced as
  `compile: writing output: ... disk quota exceeded`, then as
  `cannot start "bash": UNKNOWN: unknown error, write` for every subprocess.
- Fixed by: removing this session's `/tmp` artifacts; `go clean -cache`
  (reclaimed 11 G); moving the patched GOROOT to
  `~/mxc-builds/moxie-goroot` (it is symlinks plus a patched `go/types`, 1.3 M);
  `scripts/moxbox.sh` now exports `TMPDIR=${MXC_TMPDIR:-$HOME/mxc-builds/tmp}`,
  so no build writes scratch to tmpfs; `tests/mxtogo/{diff,regress}.sh` no
  longer hardcode `/tmp/moxie-goroot`; `mxtogo` and `legacy/moxie` were
  rebuilt (`legacy/build.sh`, 14.6 MB).
- Rule for future rounds: nothing durable or large in `/tmp`; builds use
  `~/mxc-builds/tmp`.

Round 29 (2026-12-22): full backend re-verification after the round-28
`textArgs` change and shim additions.

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 462420 bytes |

All three green on one revision. Sweep remains at 99 pass / 46 fail from round
28. `net/http` is still blocked by `encoding/asn1`'s unsafe parser.

Round 28 (2026-12-22): sweep **99 pass / 46 fail** (from 96/49); host corpus
89 pass / 0 fail. `net` builds.

- `time.AfterFuncOwner(d, owner TimerSink, kind)` fires `owner.OnTimer(kind)`
  through a Go `AfterFunc`, so the owner needs no captured frame - the same
  property the source's root-arena box provides.
- `os.ErrDeadlineExceeded` is a FUNCTION in Moxie (`func ErrDeadlineExceeded()
  error`), not a var like Go's; the shim now matches. `io.ErrShortWrite` and
  `io.ErrUnexpectedEOF` come from the emitted io package, and `ErrNoDeadline`
  is constructed.
- `textArgs` now handles a function-typed callee: when the call target is a
  variable rather than a declared function, the signature comes from the
  expression's type and text arguments are converted. Builtins are excluded,
  because their lowering owns the parameter handling (the first attempt
  converted `resize(mode, ...)`'s argument and broke io/fs).
  `net/sock_posix.go` needed it for `laddr.String()` passed through `ctrlCtxFn`.

Native and wasm have not been re-run since the `textArgs` change; the next round
should verify both before restating the three-backend claim. `net/http` still
stops at `encoding/asn1`.

Round 27 (2026-12-22): full backend re-verification after round 26's `push`
interface conversion and shim additions.

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 462420 bytes |

All three are green on one revision, so the interface-element conversion did not
regress any target. The sweep has not been re-measured since the round-26 shim
additions (last number 96 pass / 49 fail); that is the next measurement, and
`net` remains blocked on `time.AfterFuncOwner`.

Round 26 (2026-12-22): shim gaps closed, `runtime` and `time` build, `net`
walked to its next gap, and `push` of interface elements fixed.

- Emitter: `push`/`put` convert a concrete argument to the slice's interface
  element type (`moxierun.Push(xs, Addr(v))`), take the address when the
  interface method has a pointer receiver and the argument is a value, and skip
  the conversion for a `...` spread and for arguments already pointers.
  `net/dial.go` was failing with `type *TCPAddr ... does not match inferred type
  Addr`, because Go infers `T` from the slice and a Moxie interface argument is
  assignable where Go's generic inference is not.
- Time shim: `ParseError` (fields plus `Error`/`String` matching the source's
  message format). Runtime shim: `Cleanup` (empty struct with a no-op `Stop`,
  as the source declares), `SeedRandFromEntropy` (crypto/rand, clock fallback),
  `KeepAlive`. os shim: `LookupEnv`, `Unsetenv`, `Environ`, `Hostname`,
  `Executable`, `File.Stat`, `File.Truncate`, `File.Chown`, `NewSyscallError`,
  and the `SyscallError` alias.
- `runtime` now builds as a sweep target. `net` advances through the shim gaps
  and stops at `time.AfterFuncOwner`. Host corpus 89 pass / 0 fail with the new
  `push` conversion. Native and wasm have not been re-run since that emitter
  change and must be before the three-backend claim is restated.

Round 25 (2026-12-22): asn1 feasibility settled; sweep harness hardened.
Sweep **96 pass / 49 fail** under the corrected target selection (not
comparable with round 24's 96/51: `builtin` and `syscall/js` are no longer
targets, and a generic declaration is no longer chosen as the imported symbol,
which had produced phantom failures for `iter`, `maps`, `slices`, `unique`,
`container/heap`, `cmp`, `crypto/hkdf`, `crypto/pbkdf2` and `crypto/secp256k1`).

- `encoding/asn1/typeinfo.mx` is not a descriptor layer alone. Besides the
  `_rawType` walker it carries the parser's arena helpers: `makeZero` allocates
  a destination through `runtime.ArenaAlloc` and writes fields at
  `unsafe.Add(ptr, fieldOffset(i))`, and `makeSliceOf` builds a
  Moxie-layout slice header (pointer, int32 len, int32 cap) that asn1 then
  treats as a slice. Emitted Go has 64-bit `len`/`cap`, so a reflect-backed
  `_rawType` is necessary but not sufficient: the unsafe parser needs a
  Go-layout port, which is a design task rather than a shim. Recorded, not
  attempted.
- `os.Args` confirmed as a package-level binding of text (immutable under
  Moxie's binding rule); the shim's `var Args [][]byte` is correct. The one
  source site that called it as a function is fixed:
  `src/log/syslog/syslog.mx:122` now reads `os.Args[0]`.
- The sweep now skips `builtin` and `syscall/js` (neither is a transpilable
  target) and skips generic declarations when choosing the name to import.

Round 24 (2026-12-22): net/http now type-checks and emits from the repo's
source. Seven upstream fixes in `src/net/http`:

- `h2_bundle.mx`: `uint32(http2defaultMaxStreams)`,
  `time.Duration(math.MaxInt64)`, `perFieldOverhead`/`typicalHeaders` int64.
- `header.mx`: `push((*h)[ck], value)`, `delete(*h, ...)`,
  `headerWrite(*h, ...)`, `headerWriteSubset(*h, ...)`.
- `socks_bundle.mx`: `socksAddrTypeIPv4`/`FQDN`/`IPv6` typed `byte`.

`net_http` emits with no errors from the patched scratch snapshot. The Go build
then stops in `encoding/asn1` - `net/http` reaches it through crypto/x509 - at
the descriptor casts this plan has carried since round 8:
`(*_rawType)(reflect.TypeOf(x))` is not a valid conversion.

`encoding/asn1/typeinfo.mx` is a Moxie-side runtime type-descriptor walker: it
declares its own `_rawType` struct (kind, size, elem, field descriptors,
offsets) and reads the compiler's type-descriptor layout through
`unsafe.TypeOf`. That layout does not exist in the emitted Go, so this is not a
missing method or a bad conversion - it needs a descriptor-compatibility layer
(a reflect-backed implementation of the same walker, selected for the Go
target), which is a design task of its own and the last wall in the sweep.

Round 23 (2026-12-22): http2 investigated to the root and part of it fixed
upstream. Host corpus 89/0; sweep unchanged at 96 pass / 51 fail.

- The http2 rejection is the language's binding rule, not a checker gap.
  `docs/decisions.md` R39/R17: a package-level binding is a variable whose type
  is fixed at its declaration (int32 by default); untyped constants are not
  part of the design. `http2setDefault[T ~int32|~uint32|~int64]` infers T from
  the pointer argument, so every binding passed in the value position has to be
  converted. Fixed in `src/net/http/h2_bundle.mx`:
  `uint32(http2defaultMaxStreams)`, `time.Duration(math.MaxInt64)`, and the two
  `perFieldOverhead`/`typicalHeaders` locals pinned to int64.
- The next net/http wall is a second source class: Moxie's builtins do not
  auto-dereference a pointer to a named map. `(*h)[ck]` works but a read
  `h[ck]`, `delete(h, k)`, and passing `h` where a `Header` value is wanted all
  fail the type check. Fixed the first two in `src/net/http/header.mx`
  (`push((*h)[ck], value)`, `delete(*h, ...)`), which moves the package to
  `header.mx:102 cannot use h (*Header) as Header value in argument to
  headerWrite`. The rest is a mechanical source sweep across net/http's
  `*Header` methods; it is upstream source work, not a transpiler gap.
- Verification of the source edits used a scratch copy of the snapshot
  (`~/mxc-builds/moxie-snapshot-fixhttp2`), because the exercise snapshot is
  fixed. The repo tree carries the fixes.

Remaining for the sweep: the net/http pointer-map source sweep, the `Header`
value/pointer conversions, and `encoding/asn1`'s descriptor casts.

Round 22 (2026-12-22): sweep **96 pass / 51 fail** (from 95/52); host corpus
89 pass / 0 fail. `debug/elf` builds.

- Moxie's `binary.Read(r, order, unsafe.TypeOf(x), unsafe.Pointer(&x))` takes a
  type descriptor. The emitter now rewrites that exact shape into
  `moxierun.BinaryReadAs(r, order, p)`, which calls Go's `binary.Read` with the
  pointer: the pointer already carries the type, so no descriptor is needed.
  The runtime adapter accepts the Moxie `io.Reader` shape (`Read([]byte)
  (int32, error)`) and widens counts for Go. The call may already have been
  rewritten to `reflect.TypeOf` by the unsafe mapping, so both spellings are
  accepted. `debug/elf` advanced from the missing `binary.Read` to a clean
  build.
- The http2 failure was identified as a source typing question rather than a
  checker gap: `http2defaultMaxStreams` is a package binding whose type is
  fixed at its declaration, while `http2setDefault` infers `T = uint32` from
  the pointer argument, so the call needs `uint32(http2defaultMaxStreams)` in
  the source. That is an upstream stdlib edit (the snapshot is fixed for this
  exercise), recorded rather than patched.

Remaining: `encoding/asn1` descriptor casts and the http2 constant typing.

Round 21 (2026-12-22): full suites re-run after the round-20 process split.

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 462420 bytes |

The http2 inference failure was located in the patched GOROOT: the mismatch is
reported by `go/types/infer.go` after phase 3 defaults the remaining untyped
constant arguments, and the patched universe has no `int`, so the constant's
default type resolves to `Typ[Int]` and then cannot match the `uint32` inferred
from the pointer argument. A fix belongs in `legacy/build/patch-gotypes.go`
(teach inference to convert an untyped constant to the already-inferred type
parameter's core type before defaulting), not in mxtogo. Not attempted this
round; the three backends were re-verified instead.

Round 20 (2026-12-22): sweep **95 pass / 52 fail** (from 94/53); host corpus
89 pass / 0 fail. `os/exec` now builds, and it is a working implementation on
the host rather than a stub.

- Process operations moved out of the shared os shim into two build-tagged
  files: `shims/os_proc_host.go.txt` (`!tinygo && !js`) implements
  `StartProcess`, `Pipe`, `Process.Kill/Pid/Wait` and `ProcessState` on top of
  Go's `os`, mapping `ProcAttr` fields to `os.ProcAttr`; `shims/os_proc_stub.go.txt`
  (`tinygo || js`) returns an error naming the operation, because a browser or
  bare-metal target has no child processes or pipes. Spot checks on host,
  native and wasm all compile the pair.
- http2's remaining failure was traced to the patched GOROOT's `go/types`:
  `http2setDefault[T ~int32 | ~uint32 | ~int64]` is called with a `uint32`
  pointer and an untyped constant, and the instantiation rejects the constant
  with "type int ... does not match inferred type uint32". That is an inference
  rule in the GOROOT patch (`legacy/build/patch-gotypes.go`), not an emitter
  fix.

Remaining: `encoding/asn1` descriptor casts, `debug/elf`'s `binary.Read`, and
the http2 untyped-constant inference in the GOROOT patch.

Round 19 (2026-12-22): full suites re-run on the round-18 emitter.

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 462420 bytes |

The byte increase over round 17 (460809) is the fmt.Stringer adapters in the
runtime, which every program links. No functional regressions.

The http2 generic integer inference is a loader/type-checker failure, not a Go
build failure: `http2setDefault(http2defaultMaxStreams)` is rejected because the
untyped constant does not match the inferred `~uint32` type parameter. That is
the patched GOROOT's `go/types` instantiation rule, so the fix is in the GOROOT
patch tree rather than in mxtogo, and it is the remaining item besides the asn1
descriptor casts, `os/exec`, and `debug/elf`'s `binary.Read`.

Round 18 (2026-12-22): sweep **94 pass / 53 fail** (from 92/55); host corpus
89 pass / 0 fail. `crypto/ec/chainhash` builds.

- `encoding/hex` is now a shim, not Go's package: `Encode`/`Decode` take and
  return text and int32 counts, so a Moxie caller never meets Go's `int`.
  `crypto/ec/chainhash` was failing on exactly that boundary.
- `fmt.Stringer` positions adapt Moxie values to Go interface values:
  `moxierun.AsStringer` for text and a `kept` Go string, and typed adapters for
  the basics (`AsStringerInt32/Int64/Uint32/Uint64/Float32/Float64/Bool`),
  generic over the same-width named types. Every Moxie basic type has a String
  method; Go basics do not. `debug/dwarf` and `debug/elf` advanced past the
  Stringer field errors.
- `debug/elf` now stops at `encoding/binary.Read`, whose Moxie form takes
  `(typ, data unsafe.Pointer)` - a Moxie type descriptor - so the call needs the
  descriptor machinery, not just a shim.

Remaining: `encoding/asn1` descriptor casts, `os/exec` process start, the http2
generic integer inference, and `debug/elf`'s `binary.Read`.

Round 17 (2026-12-22): the full suites were re-run on the round-16 emitter,
so the three-backend claim holds again on one revision:

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 460809 bytes |

Small fixes after the suites: the os shim gained `File.ReadAt`, `File.WriteAt`,
`File.Seek` and the `ErrNotExist`/`ErrExist`/`ErrPermission`/`ErrClosed`/
`ErrInvalid` variables; `mime/multipart` builds as a result. Arithmetic and
comparisons between a Go `int` and a Moxie `int32` (or `uint`/`uint32`) now
convert the wider side, which is what shim APIs written for Go need.
`moxierun.AsStringer` adapts Moxie text or a kept Go string to `fmt.Stringer`
for the interface positions that take one.

Not closed: `encoding/asn1` descriptor casts, `os/exec` process start, the http2
generic integer inference, `crypto/ec/chainhash` (native `encoding/hex` wants a
Go `int`), and `debug/elf` (text into a struct field typed `fmt.Stringer`).
The sweep number stands at 92/55 from round 16 and needs a re-measure.

Round 16 (2026-12-22): sweep **92 pass / 55 fail** (from 90/57); host corpus
89 pass / 0 fail. `path/filepath` and `io/ioutil` now build, which closes the
os/io/fs identity gap recorded in rounds 14 and 15.

- The loader does not load every import an emitted package names: `io/fs` was
  absent from the package set even when the os source imports it, and `path`
  was absent from io/fs's own file. `Emit` now completes the emitted dependency
  closure itself: for every package it is about to write it reads the AST import
  specifiers, and any import that is neither emitted nor native is loaded from
  `$MOXIEROOT/src/<path>` as an extra `Program` (recorded in `Program.Extra`)
  and emitted under that import path. Extra programs are keyed by `MainPath`
  rather than the loader's `"."`, and native imports are filtered from every
  set so a Moxie `internal/cpu` cannot overwrite the shim.
- With `io/fs` present, the os shim is back to aliasing it: `os.FileInfo` and
  `os.DirEntry` are aliases of the io/fs interfaces, the wrappers implement
  `Mode()`/`Sys()`, `Type()` and `ReadDir` return `fs.FileMode`/`fs.DirEntry`,
  and the mode parameters take `fs.FileMode` instead of a generic `~uint32`.

Verification: host corpus 89/0 on the new emitter; wasm spot check (os_open_error,
stringer, stdlib_io) 3/3 at 244184 bytes. The full native and wasm suites were
green at the end of round 15 but predate this round's loader changes, so they
have to be re-run before the three-backend claim is restated.

Round 15 (2026-12-22): full backend re-verification on the current emitter,
after the rounds 7-14 changes to interface addressing, structural equality,
crypto emission and the os shim:

| backend | result |
| --- | --- |
| host (Go) | 89 pass / 0 fail |
| native (TinyGo, host target) | 84 pass / 0 fail |
| wasm (TinyGo + Playwright) | 84 pass / 0 fail, largest app.wasm 460809 bytes |

The first wasm run of the round showed 81/3: `os.Lchown` does not exist on the
browser target, so the shared os shim failed to compile for every program that
imported `os`. The shim is now split: `shims/os_host.go.txt` (`//go:build !js`)
carries the real `Lchown`, `Chown`, `Link`, `Symlink`, `Readlink`, `Truncate`,
`CreateTemp`, `MkdirTemp`, `UserHomeDir` and the uid/gid accessors, and
`shims/os_js.go.txt` (`//go:build js`) returns an error naming the operation
for the ones the browser cannot perform. Both files are emitted; Go selects by
tag. Corpus numbers above are from after that split, so the three backends are
green on the same emitter revision.

Sweep remains 90 pass / 57 fail. The os/io/fs identity gap is unchanged; the
loader-injection fix is the recorded next step.

Round 14 (2026-12-22): sweep **90 pass / 57 fail** (from 89/58); host corpus
89 pass / 0 fail. `log` now builds (runtime `Caller`/`Callers`/`CallersFrames`,
fmt `Append*`, and the `Sprint*` spread widening), as does `runtime/debug`.

- os shim gained `Lstat`, `Readlink`, `Symlink`, `Link`, `Chmod`, `Chown`,
  `Lchown`, `Truncate`, `CreateTemp`, `MkdirTemp`, `IsPathSeparator`, and
  generic mode parameters (`[M ~uint32]`) so a Moxie `FileMode` argument is
  accepted without importing `io/fs`. Runtime gained `Caller`/`Callers`/
  `CallersFrames` with a text `Frame`; fmt gained `Appendf`/`Appendln`; time
  gained `Date`/`Clock`/`ISOWeek` returning `int32`.
- `io/ioutil` and `path/filepath` still fail on the os/io/fs identity gap:
  Moxie declares `os.FileInfo` and `os.DirEntry` as aliases of the `io/fs`
  types, but the os shim defines its own interfaces. Aligning them requires the
  os shim to import `moxieout/io/fs`, and the loader does not load `io/fs` when
  only the shim needs it, so every program using `os` would have to pull it in.
  The fix is loader-side dependency injection for shim imports (emit `io/fs`
  whenever `os` is used); the shim was reverted to standalone types until then.

Remaining: `encoding/asn1` descriptor casts (7), the os/io/fs identity gap
(`path/filepath`, `io/ioutil`), `os/exec` process start, the http2 generic
integer inference, and the sweep targets `iter`, `unsafe`, `slices`.

Round 13 (2026-12-22): sweep **89 pass / 58 fail** (from 87/60); host corpus
89 pass / 0 fail. `io/fs` and `runtime/debug` now build.

- A `String`/`Error` method whose body passes the receiver to another call keeps
  its pointer receiver. Converting it to a value changed what the callee saw,
  and the callee's interface parameter type was not available in the type map
  (so the interface-argument pass could not add the address). `io/fs`'s
  `dirInfo` was the case.
- os shim: `PathSeparator`, `PathListSeparator`, `Lstat`, and the
  `Readdir`/`Readdirnames`/`ReadDir` methods. Runtime shim: `Compiler` and
  `Version()` (a function in Moxie, not a variable). Time shim: int32 accessors
  (`Year`..`YearDay`, `Unix*`), because the promoted Go methods return `int`.
- Calls convert between a named numeric type and its underlying basic type when
  the two differ only by the name.
- Moxie struct and array equality lowers to `moxierun.Equal` when the type is
  not comparable after emission (text becomes `[]byte`). `comparableInGo` walks
  the Moxie type, treating string, slice, map and interface as non-comparable.

Remaining classes: `encoding/asn1` descriptor casts (7), `os.DirEntry` versus
`io/fs.DirEntry` in `path/filepath`, `io/ioutil` (`FileMode`, `Readdir`),
`log` (int vs int32 from promoted time methods), `os/exec` process start, the
http2 generic integer inference, and the sweep targets `iter`, `unsafe` and
`slices` (the last two are native/upstream gaps, not transpiler gaps).

Round 12 (2026-12-22): sweep **87 pass / 60 fail** (from 81/66); host corpus
89 pass / 0 fail. The crypto stack now runs from Moxie source and is verifiably
correct: a transpiled program using `crypto/sha256` prints
`ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad` for "abc",
identical to `sha256sum`, and `crypto/hmac` HMAC-SHA256 of key "key" / message
"message" prints `6e9ef29b75fffc5b7abae527d58fdadb2fe42e7219011976917343065f58ed4a`,
identical to the reference. That required emitting the whole dependency chain
from source instead of mapping it native: `crypto/*`, `internal/*` (except
`internal/cpu`), `math/rand/v2`, `syscall`, and `internal/goarch`. `crypto/sha256`
is no longer a native import; its `hash.Hash` is the Moxie one, so `hmac` and the
fips140 digest type agree.

Other fixes: a named text type in a composite literal or parameter is converted
through that named type (`curveID(string(x))`), not to `[]byte`; interface
address-taking now runs after `valueReceivers` (a receiver converted to a value
made pointer-method interface arguments fail) and looks up the callee signature
by object when the type map has no entry for the function identifier.

Remaining classes: `encoding/asn1` descriptor casts, `io/fs` `dirInfo` interface
argument, `os/exec` process start, http2 generic integer inference, and a few
small shim gaps (`unsafe.ArbitraryType`, `slices.All`).

Round 11 (2026-12-22): sweep **81 pass / 66 fail** (from 75/72); host corpus
89 pass / 0 fail. `image`, `io/fs`, `net/url`, `testing`, and `os/user` now
build.

- Interface values: the address is taken only when an interface method the
  value must satisfy is declared on a pointer receiver in the emitted code
  (`types.LookupFieldOrMethod` per interface method), never when the value is
  already a pointer, and never for `String`/`Error` (those are emitted as value
  receivers where safe, and taking an address changed a Stringer's dynamic
  type). That fixed `image` (`color.RGBA64`) and `io/fs` (`dirInfo`).
- `resize` on a kept Go-string expression (a `String`/`Error` result) converts
  to bytes and back; plain Moxie text variables stay byte slices.
- Slice-literal text conversion now keys off the emitted AST type (`[]byte`,
  `[][]byte`), which covers slices of map keys (`net/url`).
- `fmt.Print`/`Println`/`Printf` join the spread-widening path (`moxierun.AnySlice`)
  so `testing` builds with its `[]fmt.Stringer` spreads.
- os shim: `UserHomeDir`, `Getuid`/`Geteuid`/`Getgid`/`Getegid`, `File.Fd`,
  `Process`/`ProcessState`, `ProcAttr`. `os/exec` still needs `StartProcess` and
  `Pipe`, which are host process operations and are recorded as remaining.

Remaining classes: `encoding/asn1` descriptor casts (6), the hash interface
split (`crypto/hmac`), `os/exec` process start, `debug/dwarf` interface fields,
the http2 generic integer inference, and the ecdh named-string conversion
(`curveID`).

Round 10 (2026-12-22): sweep **75 pass / 72 fail** (from 72/75); host corpus
89 pass / 0 fail. Fixes:

- The `astutil` panic was a struct tag: `wrapStringLit` skipped `ImportSpec`
  literals but a `*ast.Field` tag is also a `*BasicLit`, so replacing it with a
  `moxierun.Lit` call panicked. The tag is now left alone.
- `unsafe.TypeOf` maps to `reflect.TypeOf` (with the import added) and `reflect`
  is a native import, so stdlib sources that name it compile. This does not
  cover the descriptor casts (`(*_rawType)(unsafe.TypeOf(x))`) that `encoding/asn1`
  uses; those need Moxie-layout type descriptors and remain the M9 wall inside
  the stdlib.
- The time shim gained `Until` and wrapper methods that return the shim's
  `Time` instead of the embedded Go type (`AddDate`, `UTC`, `Local`, `Round`,
  `Truncate`); `fmt` gained `Stringer`.
- A typed spread into a variadic `...any` (the shim's `fmt.Fprint*`) is widened
  with `moxierun.AnySlice`, since Go has no slice covariance. This made
  `net/textproto` build.

Remaining classes: `encoding/asn1` descriptor casts (6), `image` and `io/fs`
pointer-method interfaces (4+4), `io/fs` `Resize` on a Go-string `mode`, the
http2 generic integer inference, `debug/dwarf`, and the hash interface split
(native `crypto/sha256` returns Go's `hash.Hash` while `crypto/hmac` wants the
Moxie `hash.Hash`).

Round 9 (2026-12-22): the sweep moved from 50 pass / 97 fail to **72 pass /
75 fail** of 147 public packages, and the host corpus stayed at 89 pass / 0
fail. `crypto/aes` and `math/big` now build end-to-end through `-all`, which
means the whole crypto dependency chain (fips140, sysrand, cpu features,
syscall stubs) transpiles.

Emitter and shim changes behind it:
- The generated Stringer is suppressed package-wide by a source-declared
  `String`, but loader-generated files (`<moxie:`) are excluded from that scan;
  including them suppressed every stringer.
- `fmt` gained `State`, `Formatter`, `ScanState` and `Scanner`; `Fprint`,
  `Fprintln` and `Fprintf` take the Moxie `io.Writer` and adapt it to the
  stdlib writer, so a `fmt.State` satisfies the writer parameter.
- `time` gained the standard layout constants and `Timer`/`AfterFunc`/
  `NewTimer`; the cpu shim reports every feature field the stdlib reads
  (X86, ARM64, Loong64, S390X), all false; the runtime shim exposes `GOOS`,
  `GOARCH` and `GOROOT` as text variables (matching the Moxie declarations) plus
  `LockOSThread`/`UnlockOSThread`/`Gosched`/`NumCPU`.
- The emitter strips `//go:` runtime-only pragmas (`uintptrkeepalive`,
  `nosplit`, `linkname`, ...), gives bodyless non-export functions a body
  (`runtime_rand` is a xorshift, everything else panics by name), prunes unused
  imports by the imported package's real name (`math/rand/v2` is `rand`),
  converts text in composite literals only when the emitted field is actually
  `[]byte` (read from the rewritten declaration), takes the address of
  addressable values passed where only `*T` satisfies the interface, converts
  `resize` counts to `int32`, makes `Error`/`String` value receivers when the
  body is not pointer-shaped, and appends a terminal panic to result functions
  without a final return.

Remaining classes: `image` and `io/fs` pointer-method interfaces
(`color.RGBA64`, `dirInfo`), `Resize` on a Go-string `mode`,
an `astutil` panic where a rewrite puts a call where a literal is expected,
the http2 generic integer inference, `context`, and `debug/dwarf`.

Round 8 (2026-12-22): a stdlib sweep exists and runs. `tests/mxtogo/sweep.sh`
generates a main that references one exported name from every public package
under the snapshot's `src/` and `pkg/`, emits it with the new `-all` mode (emit
the whole loaded graph, not just the runtime whitelist), and builds the module.
Internal packages are skipped as targets because Go's internal rule forbids the
module-root main from importing them, and external module paths (`x/`, `web/`,
`golang.org/`) are skipped as absent from the snapshot.

Current result: 50 pass, 97 fail of 147 public packages. The largest remaining
classes, from the sweep logs: `crypto/internal/fips140deps/cpu` (12, missing
`cpu.ARM64` and friends), `internal/runtime/syscall` (6, missing `Syscall6`),
`crypto/internal/randutil` (5), an `astutil` panic where a rewrite puts a call
where a literal is expected (4), `math/big` declaring `Float.String` twice (4),
`image` where a pointer-receiver `RGBA` makes `color.RGBA64` not satisfy
`color.Color` (4), plus smaller ones in `context` (`time.Timer`), `net/netip`,
`io/fs`, `debug/dwarf`.

Emitter fixes found by the sweep: unused imports are pruned after rewrites
(`internal/abi` had an unused `unsafe`); `push(dst, x...)` converts a Go-string
spread to `[]byte(x)...`; the time shim gained the standard layout constants
(`DateTime`, `DateOnly`, `TimeOnly`, `Stamp*`, `RFC*`). Host corpus after these
changes: 89 pass, 0 fail.

Round 7 (2026-12-22): the M9 wall is narrower than the message suggested. The
failing value is an SSA constant (`ValKindNone` is 1000, so kind 1001 is
`ValKindConst`) with a nil type, produced while building the return of
`(*StrStrs).Get` (`return nil, false`). The builder is supposed to type a
return operand from the declared result slot; the transpiled compiler's checker
left this nil-const untyped, so `returnOperand` sees no type. That is a
type-checker/builder contract failure, separate from the `typeapi` descriptor
question, and it is where the next compiler-side investigation starts: print the
result-slot type and expression kind when a nil constant is built for a return.

The harness grew a per-program timeout (`MXC_RUN_TIMEOUT`, default 20s) so a
blocked unit cannot hold a whole run. `tests/data` is the compile-diagnostic
corpus - its units assert compile errors or need external modules such as
`golang.org/x/crypto` - so it is not a runtime target for this harness; the
runtime corpus is `tests/features` plus `tests/mxtogo/cases`.

Round 6 (2026-12-22): the transpiled compiler now runs the **whole front end**
on a real input: package discovery, build-constraint selection, source parsing,
type checking against the type database and the arena/codec prologue, and it
stops in its own type checker with
`mxc: return operand has no type in (*StrStrs).Get (pkg moxielang.dev/pkg/mxutil, value kind 1001, name nil)`.
That error is the compiler's type database failing to type a return operand;
the database is populated through `typeapi`/`unsafe.TypeOf` reads of
Moxie-layout type descriptors. Go has no such descriptors, so the remaining
work is to make that layer answer from Go's `reflect` metadata or to bypass it
for the compiler's own types. This is the M9 wall, not an emitter bug.

Three shim fixes were needed to get this far and are now in place:
`Clone` of a defined pointer type (`type Object *ONode`) sets the converted
copy through reflect instead of asserting `*ONode` to `Object`; pointer returns
are no longer deep-copied, because Moxie passes stable pointers through and the
compiler's `AsX` accessors are unsafe view casts (deep-copying them corrupted a
`types.Type` into a text pointer, seen as a fault at address 0 in `AsBasic`);
`ArenaFree` reclaims the cursor without dropping the backing array, and
`ArenaAlloc` refuses to grow, since either would move or free memory the
compiler still holds.

Round 5 (2026-12-22): the transpiled compiler is a **running Go program**. It
emits, `go build` succeeds, and the binary answers `version` and starts a real
compile (`mxc build`): it discovers the stdlib packages, selects build-constrained
files, type-checks, and stops in `prepareDispatchIndex` on
`interface conversion: interface {} is *types.ONode, not types.Object`. A
compile-time check (`var _ types.Object = (*types.ONode)(nil)`) passes, so the
value's itab is wrong at run time - the interface value is produced by a path
that our emitter's unsafe conversions or a second package instance may be
corrupting. This is the next debugging target.

Fixed on the way: user `String()` methods on named basic types are called
instead of being formatted numerically (this was breaking the scanner's perfect
keyword hash with "imperfect hash"); the host externs `cNproc`, `cFreeMem`,
`cSpawnWorker`; the os shim surface (`OpenFile` and flags, `ReadDir`, `Create`,
`Rename`, `RemoveAll`, `Args`, `WriteString`, `Sync`, and `DirEntry`/`FileInfo`
wrappers that keep `time.Time` in the shim's own type); range variables with
empty bodies are guarded; `else if` chains are walked by the guard pass; and
`:=` locals are guarded unconditionally, since drop passes can leave a
definition without its only use. Named text types keep their identity in
assignments (converting `InternalError(text)` to `[]byte` would drop its Error
method); only plain `string`/`[]byte` targets are converted. `String()` on a
named basic type calls the user method, while builtin basic types keep numeric
formatting.

Verified on this emitter revision, full corpus, all three backends: host 89
pass / 0 fail; native TinyGo 84 pass / 0 fail; wasm Playwright 84 pass / 0 fail,
largest app.wasm 460 KB. The transpiled compiler builds, answers `version`, and
runs the front end until the typeapi wall described above.

Progress (2026-12-22, round 4): the compiler now **emits completely**. A Go
runtime shim (`legacy/mxtogo/shims/runtime.go.txt`, emitted as `moxieout/runtime`)
supplies the 51 identifiers the compiler's packages reference, and unknown
`//export` symbols are emitted as fail-loud stubs. The emitted module reaches
`go build` and compiles through pkg/syntax and pkg/types until pkg/token, where
one pointer-method wrapper interacts with a text conversion: in
`pkg/token/pos.go` the rewritten `bp := pos.Base().Pos()` becomes a temporary
receiver wrapper whose body returns `string(__moxie_recv.Pos())` although the
declared result is `Pos`. The `string(...)` is in the RHS before the wrapper
runs, so the next step is to find which text pass inserted it around a struct
result; a minimal reproduction of the same shape does not reproduce it, so the
trigger is contextual.
Fixes landed on the way: scoped `:=` redefinition (Moxie allows redeclaring with
no new variable), unused `:=` guards across labeled loops and init statements,
temporary receivers for pointer methods called on non-addressable values,
`|` concatenation for non-text slices, `(*string)` conversions rewritten to
`(*[]byte)`, host imports selected per package, and synthesized panic stubs for
unimplemented externs.

Probe result (2026-12-22): adding `runtime` to the emitted set gets through
type checking and emission until the host boundary, where the first missing
extern is `returnAddress`; the extern list behind it has about 100 entries
(atomics, mmap/munmap/mprotect, futex, epoll, malloc, secalloc, spawn/fork,
signals, write/read, return-address and stack probes). The runtime also imports
`moxie` and `internal/task`, and its scheduler, stacks and asm stubs assume the
Moxie execution model. Emitting the real runtime into a Go program is
therefore the wrong route: it pulls in a scheduler that would run on top of
Go's.

The route that fits is a Go **runtime shim** package: implement the
arena/API surface on Go memory (arenas as byte regions with a bump cursor,
scopes as stacks, `FnArenaPush/PopFree` as no-ops, codec entry points as
allocating copies), and let Go provide scheduling and stacks. `moxie` and
`internal/task` get small shims or are folded into the runtime shim. The
shim's shape is fixed by the compiler's call sites; the 170 identifiers group
as arenas/scopes (about 30), codec (10), hashmap (12), channel/spawn (20),
print/format (15), sovereign arenas (15), defer/panic/longjmp (15), and the
remaining counters/reports/no-ops. `syscall` needs only `Errno` and `Getenv`
for the compiler itself.

## 9. Risks

1. **Scheduler and ports.** If TinyGo cannot yield to the JS event loop while a
   goroutine waits on a channel, the wasm domain model needs an explicit async
   scheduler instead of Go channels. M3 decides this with a ping-pong, before
   any stdlib work.
2. **Codec compatibility.** Two encoder implementations (reflection and the
   Moxie codec) that disagree make every boundary silently wrong. The gate is a
   byte-for-byte comparison on the codec corpus.
3. **Binary size.** One module with every entry is the default; if a program's
   wasm exceeds the budget, per-entry blobs are the fallback and the size report
   decides.
4. **Native stdio framing.** A child that writes a partial frame and dies must
   be detected as an abort, not as a short read. The frame pump owns this.
5. **Playwright environment.** The browser on this machine needs userspace
   libraries; the harness pins `LD_LIBRARY_PATH` and the Chromium path. A clean
   machine needs the same bootstrap, documented in the harness.
6. **Arrays and asm residue.** The stdlib still contains array types in asm and
   ABI positions (nistec field elements, syscall arg unions, trace tables).
   Packages that reach them are not in the wasm corpus until they are converted.

## 10. File map

```
legacy/mxtogo/
  front.go           target-aware load
  emit.go            entry manifest, spawn lowering per backend
  chan.go            channel type/operation lowering for non-host targets
  codec.go           emitter-side helpers (the runtime codec is embedded)
  runtime/domain.go  Chan, frame format, Domain, BindChan/BindValue
  runtime/spawn_std.go  native re-exec and the stdio pump
  runtime/spawn_wasm.go Worker spawn and MessageChannel transport
  runtime/codec.go   domain value codec (embedded)
  runtime/runtime.go core helpers
  runtime/io_host.go host stdio
  runtime/io_wasm.go wasm stdio and shutdown
  runtime/chan_host.go   Go channels (host backend)
  runtime/chan_stdio.go  native frame pump
  runtime/chan_wasm.go   wasm ports
  shims/os.go.txt    host os boundary
tests/mxtogo/
  run.sh             host matrix (existing)
  wasm.sh            wasm build and runner
  pw.sh, pwrun.js    Playwright runner
  moxie.js           browser shim (worker bootstrap, ports, streams)
  matrix.sh          full matrix report
  native.sh          native TinyGo runner
  pwrun.js           Playwright runner using moxie.js
```
