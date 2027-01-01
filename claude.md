# claude.md

COMPACTION: ;always preserve: moxie is not Go, no stubs - remove dead references instead, no adding GC models to work around bugs, assembler pass required for .S files; slices replace arrays (an array type is leftover Go slice bypass), string and []byte are one MUTABLE type, and there is no aliasing - a subslice is a copy; there is NO recover() (a compile error) - panic is death, deferred calls do not run on the way out, error values are what recoverable failure is for

## Operating Rhythm

The weekly schedule, the stall policy, the moxie/NLnet priority, and the
declared Rule 1 exception for the pipeline phase are in
[docs/operating-rhythm.md](docs/operating-rhythm.md). Paid commitments come
first; moxie gets the five-minute checks and the weekend blocks.

Working plans are not cited here. A plan is a position: it is named when a
session starts, it carries its own status and checklist, and it lives in
`docs/`, where the index lists it. This file states invariants and rules only,
so it reads the same at every point in a change.

## Rule 1: No Parallel Anything Unless Parallelism Is Being Tested

One thing at a time. This machine is a potato: 15 GB of RAM shared with a
4.7 GB bitcoind, and a compiler build peaks near 800 MB. Three builds at once
does not make the work three times faster, it makes the machine swap, and the
first thing to die is `/tmp`.

- **One compiler invocation at a time.** Not two builds, not a build beside a
  test run, not a build beside a `gdb` session.
- **No background jobs for builds.** Run it in the foreground, write stdout to
  a log file, and read the log with `tail`/`grep -c`. A job that outlives the
  step that started it is a job nobody is watching.
- **`-j 1` unless the run exists to test the worker pool.** The pool is a
  feature under test, not a default. When parallelism IS the subject, say so in
  the step that starts it.
- **`xargs -P`, `make -j`, fan-out subagents, detached `setsid` runs: same
  rule.** Sequential by default; concurrency only as the measured variable.
- **Nothing durable in `/tmp`.** It is disk-backed (btrfs, verified: no tmpfs
  mount, `tmp.mount` masked, no fstab entry) and on this machine it is no longer
  cleaned — `/etc/tmpfiles.d/tmp.conf` used to say `D /tmp`, which emptied it on
  every boot and once took the only working compiler with it; it now says
  `d /tmp 1777 root root -`, verified by running the boot path
  (`systemd-tmpfiles --remove`) and the age path (`--clean`) against a 30-day-old
  file, which survived. It is still not a backup: builds, caches and the compiler
  backup live under `$HOME` (`~/mxc-builds/`), so a wipe — or a reinstall that
  ships its own tmpfiles.d — cannot cost the bootstrap again.

The reason is not caution, it is measurement: a run under memory pressure is a
run whose timing and peak RSS mean nothing, and this project's whole method is
that a number you cannot trust is worse than no number.

## Rule 2: Every Build and Every Run Is Boxed Into 1 GB

The compiler has blown the machine up more than once, and every time it was a
program that asked for more memory than the work needed. A run that cannot fit
in 1 GB is a run with a defect in it, and the defect is the thing to find - so
the cap is not a budget, it is the diagnostic. The cap moved down from 4 GB
because at 4 GB the compiler mapped three gigabytes it never touched and still
"worked", which is exactly the condition the box exists to refuse.

**Every command that builds or runs anything goes through `scripts/moxbox.sh`:**

```
scripts/moxbox.sh ./mxc-stage4 build -a -o mxc-stage4-2 ./_mxc_stage4
scripts/moxbox.sh ~/mxc-builds/storewrite /tmp/storewrite-db 5000
scripts/moxbox.sh go build -o /tmp/mxc-legacy ./legacy
```

- It is a transient systemd scope with `MemoryMax=1G`, `MemoryHigh=900M` and **no environment override**: a different limit is an edit to `scripts/moxbox.sh`, where it is reviewable, not an env var, where it is a way past a failure,
  `MemorySwapMax=0` and a cpuset of **two hardware threads**. The CPUs are the
  resource boundary: `AllowedCPUs` sets the cgroup's cpuset and `taskset -c`
  sets the affinity mask of the process systemd spawns, which every descendant
  inherits. Both are applied because `AllowedCPUs` alone left
  `Cpus_allowed_list` at `0-7` for the command inside the scope. The set is
  `MXBOX_CPUS`, default `0-1`.
- **The CPU count sizes the work; it is not a scheduler knob.** The compiler
  asks `nproc` for its worker-pool default, and a process pinned to two CPUs
  answers `2`, so its `nproc-1` heuristic selects one worker and the build
  reports `objects: N files, 1 parallel`. That is the whole mechanism - `-j` and
  `TasksMax` are the wrong levers and were measured as such: `TasksMax=2` makes
  even `sh -c 'echo $(ls /proc/self/task)'` fail with "fork: Resource temporarily
  unavailable", `TasksMax=8` kills LLVM's linker with `std::system_error`, and a
  job flag only changes how the work is scheduled inside whatever is given.
  Swap off is the load-bearing part: with swap the cgroup
  reclaims to stay under Max, so the run stays inside 4 GB by paging, the fan
  runs all day and nothing fails - the symptom bounded instead of the bug
  caught. With swap off the limit is an immediate OOM kill. High sits just
  below Max so the run throttles before it dies: that window is where you
  attach `gdb` or read the arena accounting while the process is still alive.
- It caps every descendant, so a fan-out build is capped too. The unit is
  `mxbuild.scope` and can be polled while it runs:
  `systemctl --user show mxbuild.scope -p MemoryCurrent,MemoryPeak`. A new run
  destroys the old unit first, because a transient scope keeps its name for a
  moment after it exits.
- **Read the exit code before concluding anything.** 137 is SIGKILL (the cgroup
  OOM killer, or `timeout -s KILL`), 139 is SIGSEGV, 134 is SIGABRT (panic or
  assertion). They are different findings.
- **Check which process died.** LLVM's `opt` and `ld.lld` take 1-2 GB on a large
  module and the kernel names whichever process was biggest. If `opt` died, the
  budget is not measuring the compiler. The OOM message is in the *kernel*
  journal, not the user one: `journalctl -k | grep -i oom` or `sudo dmesg | tail`.
- `MemoryPeak` is the number that matters: 4.1 GB is a rounding error, 40 GB is
  a type graph reaching the whole program.
- **Nothing runs outside it, and the compiler enforces it.** Not the compiler,
  not a binary the compiler produced, not a test, not a soak, not `go build`, not
  a shell one-liner that happens to allocate. If a step needs to run a program,
  it runs in the box.
- **The cap is not enforced by the compiler any more - type `scripts/moxbox.sh`
  yourself.** The cgroup refusal (`inMemoryBox` in `_mxc_stage4/main.mx`, which
  exited 2 with `mxc: refusing to run outside the memory box`) was removed on
  2026-12-26: a compiler that refuses to run anywhere but one scope cannot be
  the binary a tool invokes on a package, and `moxie check` - the check-only
  front end the editor plugin runs - is exactly such a tool. `inMemoryBox` and
  `scripts/moxbox.sh` both remain, and the refusal comes back with the stage4
  resource work, where the box is the subject again rather than an obstacle.
  Until then the discipline is unchanged for builds that can exhaust the
  machine: every such build and run still belongs in `scripts/moxbox.sh`, and a
  1 GB kill is still a finding rather than an inconvenience. Editor-invoked
  `check` runs unboxed by design - it type-checks and generates nothing, and a
  box that spawns a scope per keystroke is worse than the risk it guards.
- **A 1 GB kill is a finding, not an inconvenience.** Record the command, the
  input and the peak, then fix what grew. Do not raise the cap to get past it;
  the cap exists because raising it is what took the machine down.
- `scripts/moxbox.sh` with no arguments is an interactive shell already inside
  the box, for a debugging session where every command inherits the cap.
- A container would be the right mechanism if the work were several independent
  process trees that each needed their own limit. It is one tree, so a scope is
  the whole mechanism.

## WOOD LAW: Bilateral Compiler Sync

The legacy Go compiler (`legacy/`) and the stage4 compiler (`_mxc_stage4/`) are the SAME compiler in two languages. They must remain feature-identical at all times. Both sides or neither.

Every compiler feature change — arena relocation, type system, code generation, parameter rules, sovereign model — must be implemented in BOTH compilers, in the same commit or immediately adjacent commits. Legacy first, stage4 second, always. This is wood law: bilateral in time.

A feature implemented in only one compiler is a lie waiting to surface at bootstrap. The legacy compiler IS the bootstrap path — it produces every first binary. Changing stage4 without the legacy mirror means the next bootstrap from legacy will lose the change, silently corrupting the binary.

**Scope: mirror when emitted code changes.** The law is about what the program compiles to, not how the compiler arranges its own memory. A stage4-internal change that produces byte-identical output — arena scoping, releasing a package graph at last use, building/emitting/dropping one function body at a time — is stage4-only and correct without a legacy mirror. Mirror when the arms, the codegen, the runtime ABI or the language behaviour change. Until then the legacy side is a reference for meaning, not for the stage4 process layout.

Never merge a stage4 change without checking: "does legacy/compiler/compiler.go implement this same behavior?" If not, the merge is incomplete.

### Runtime Codec is Part of the Stack

`src/runtime/codec.mx` is consumed by both compilers. The legacy compiler interprets runtime functions via `interp.Run` during compilation; the stage4 binary links them at runtime. Both compilers must generate correct codec calls such that the runtime codec functions (`codecEncodeValue`, `codecDecodeValue`, etc.) produce identical output for identical input, regardless of which compiler built the binary. A codec bug that corrupts decode output in one compiler but not the other violates the bilateral invariant. Fixes to codec.mx apply to both sides automatically (single source file), but codec behavior must be verified with both compilers before any change is considered complete.

### Sovereign Arena

A self-mutating type (a named struct with at least one method that stores into
a receiver field, directly or through a method called on a receiver field) owns
a **sovereign arena**, held in a root-arena hashmap keyed by receiver address
(no struct layout change). Only methods that actually mutate the receiver
borrow it: the prologue lazily acquires the arena if needed, pushes it as the
current arena (marked borrowed, so the codec treats pointers into it as
stable/identity), and the epilogue pops it. The arena is NEVER freed - it
lives as long as the receiver.

**Non-mutating (read-only) methods of a sovereign type do NOT borrow.** They
get a regular per-function arena so their scratch is cleared at return; they
register the receiver's arena as "stable" so slices/pointers they return are
views into receiver data, not deep copies.

**Authoring rule: helper functions for scratch.** A mutating method's direct
allocations land in the sovereign arena and persist. When a mutating method
needs scratch, push the heavy work into a regular helper function (which gets
its own freed-at-return fn arena), and only write the product back into the
receiver (or return it to the method so it lands in the caller arena). This
keeps the sovereign arena bounded to actual object state, not per-call
garbage.

Runtime entries: `codecSovereignArena(recv)` lazily acquires/registers,
`SovereignSetArena`/`SovereignRestoreArena` push/pop the borrow,
`codecRegStable(recv)` registers a read-only frame's stable arena,
`SovereignRegStable`/`SovereignRegRestore` manage the stable-arena LIFO.

**Compaction is drained at every select.** `chanSelect` calls
`SovDrainCompactions(1)` before it looks at the arms, so a loop that selects at
all cleans the queue without calling the runtime itself. A group with a live
frame - its arena borrowed by a mutating method, or registered stable by a
read-only method - is rotated to the tail and retried, never moved under that
frame. A group whose data escaped (a pointer into it crossed a codec boundary)
is not compacted at all.

### Codec Dispatch Policy

A value crosses a spawn channel by one of three routes, and the element type
decides which before any code is generated:

- **No references in the element: the extent is the message.** Both ends are
  threads in one address space running the same binary, so an element that holds
  no pointer, slice, string, map or interface needs no encoding - a memcpy of
  its bytes into the ring IS the wire form (`PipeChanSendRaw` /
  `PipeChanRecvRaw`). This includes a pointer-free type that defines its own
  codec: the round trip could only reproduce the bytes that were already there.
  Measured on a 12-byte struct: 95us -> 16us per round trip.
- **References and a custom codec: the codec is the relocation.**
  `EncodeTo`/`DecodeFrom` run, and the decode gives the receiver its own copy in
  its own arena.
- **References and no custom codec: the builtin structural codec.** The full
  `codecEncodeValue` / `codecDecodeValue` graph walk with back-references.

A channel and a function value are handles, not payloads: their bytes ARE the
message. The predicate is `typeNeedsReloc` (legacy) and `elemNeedsReloc`
(stage4), and it is checked FIRST, before the codec question.

**Direct codec calls check for a custom encode/decode method first.** When
serialization is invoked directly on a type (e.g. to a buffer), dispatch to
the type's own `MarshalBinary`/`UnmarshalBinary`-style method if one is
defined (`encoding.BinaryMarshaler` / `encoding.BinaryUnmarshaler`); only
fall back to the structural codec when no custom method exists.

## Moxie Memory Model

NO HEAP. Stack and arena only, one arena stack per DOMAIN.

A domain is a THREAD in one process (pthread, 64 MB stack, its own TLS: domain
root, arenas, package globals). Domains therefore share an address space, and
the language keeps them separate by contract, not by hardware: a spawn hands over
copied values and channel handles and nothing else, there is no API to reach
another domain's memory, and every package variable is thread-local so no two
domains share mutable state by accident. The old fork model bought the same
property with an MMU and paid for it with PIDs, pdeathsig, waitpid, a reaper and
a class of stray processes; the capability boundary is the contract that
actually matters.

per-function arena stack. compiler emits FnArenaPush() at function entry, encodes the return values and receiver store-backs in the callee frame with the codec, calls FnArenaPopFree, and decodes them into the caller's arena. no escape analysis, no scope chains, no individual free. all reclamation is bulk: arena release per function return (pooled), munmap per domain exit. there is no free() builtin. DomainRoot holds fnStack[512]*Arena with fnTop index. docs/memory.md is the record.

No global heap allocator, no startup bump allocator, no growHeap. Every allocation goes through FnArenaPush or the root arena's ArenaAlloc. domainRoot MUST be initialized before any allocation - there is no fallback path. The root arena is mmap'd once in initDomain; further regions are added via ArenaAlloc when a region fills. NEVER use a "heap" or "startup allocator" that bypasses the arena system.

## Buffer Growth and Arena Discipline

An arena is never reused within a frame: `FnArenaPop` reclaims the position for
the *next callee*, not for you. Every buffer a growth step abandons therefore
stays live for the rest of the frame, and peak arena is the **sum** of every
intermediate, not the last one. Doubling to N costs roughly 2-3x N of arena;
allocating N costs N. Growth is the exception, and where it is unavoidable it
belongs somewhere its garbage dies early.

`push` grows. From a zero-capacity slice it lazy-inits to exactly the first
batch (max(n, 4) elements) in one allocation; past capacity it doubles,
memmoves the live elements, and the abandoned backing stays in the arena that
allocated it. That garbage is reclaimed by the arena, not refused: a function
frame releases it at return, a sovereign arena records it dead and compaction
reclaims it, and only init code can grow in the root arena (once). The ONE
exception is storage the program does not own: a `//:linkdata` binding carries
the all-ones sentinel in the raw capacity word (`cap` reports its length, so
0 <= len <= cap holds; use `slices.Growable`), and push/pop/resize panic there,
because writing past the external symbol is corruption. Growth is always available;
what growth costs is peak arena until the arena is released or compacted.

Choose by how the final size is known:

| how the size is known | technique |
| --- | --- |
| one scan, or a `len()` of the input | presize exactly, cursor write |
| a second pass over a cheap predicate | presize exactly, cursor write |
| a second pass over a user-supplied func (`FieldsFunc`, `Map`) | grow, but inside a free function |
| genuinely streaming, input consumed as read | grow, but inside a free function |

- **Presize and cursor-write.** `b := []T{:n}`, write `b[i] = v; i++`, return
  `b[:i]`. No capacity checks in the loop, no guards, no dead buffers.
- **Grow inside a free function.** A free function gets its own frame arena, so
  every intermediate a growth step abandons is reclaimed when it returns, and
  the value returned is relocated into the caller at exactly its length. Do
  not let a buffer enter the doubling regime in an arena that outlives the
  call - a sovereign arena keeps every abandoned backing until compaction
  reclaims it.
- **Never hand-write the capacity guard, and never call a growth helper
  either.** Slices grow; `push` is the growth. `runtime.slicePush` takes an
  element COUNT, so `push(x, v)`, `push(x, a, b)` and `push(x, src...)` all grow
  by themselves - a spread passes `len(src)` and the runtime makes room for it.
  There is nothing to reserve, nothing to guard, and `mxutil.Ensure` /
  `mxutil.Reserve` are legacy Go-era shims that are being deleted. Writing
  `x = mxutil.Ensure(x, 1); push(x, v)` is not merely noise: **a function that
  RETURNS a slice of pointer-bearing values is deep-copied by the return
  protocol**, so every such call copies the whole list - every element, every
  graph it reaches - and the copy is thrown away. That pattern cost 2 GB inside
  one emitted function (`[]*SSAAlloc` in `math.Erfinv`) and 3.2 GB in
  `markReturnEscapes`.
- **A helper must not return a growable slice of pointer-bearing values.**
  Either presize with `[]T{:n}` and write through a cursor (the fast shape when
  the count is known), or write into the caller's map/struct through a pointer
  and return a bool or a count. Returning `[]*Node` from anything called in a
  loop is quadratic by construction, because the cost is in the RETURN, not in
  the growth.

One function, one arena, one buffer, one pass is the target shape: read the
sources, write the output through a cursor. There is no concurrency, so a
transform whose output size is a function of its input needs no growth at all.

## Parameter and Receiver Rules

A SCALAR parameter is a VALUE COPY: `n = 5` on an `int32` parameter changes the
callee's copy and the caller does not see it. A callee that must change a scalar
caller variable takes a pointer.

A SLICE OR MAP parameter is a REFERENCE TO THE CALLER'S HEADER. `push`, `pop`,
`resize` and a plain assignment inside the callee are visible to the caller when
it returns, with no `*[]T` at the call site: `func f(s []int32) { push(s, 9) }`
leaves the caller at len 1 cap 4 (`tests/mxtogo/cases/refparam`). A slice that
grows inside the callee is allocated in the CALLER'S arena, because the header is
the caller's and the backing has to outlive the call. The rule lives in the type,
not in a body, so a function value, a method value, a method expression and an
interface method all pass the address.

TEXT IS NOT EXEMPT: `string` is `[]byte`, so a text parameter is a reference too,
and the host boundary follows - the shims take `*[]byte`, and only a type that
must satisfy a Go interface (an `io.Reader` adapter) keeps Go's signature and
dereferences inside.

Two exclusions, each decided by the type so one function type cannot have two
ABIs: VARIADIC (the call materialises the slice, so there is no caller variable),
and GENERIC functions (a type parameter can be a slice, and Go cannot convert `*S`
to `*[]E`, so a `push` inside a generic function is lost to the caller:
`tests/features/push/generic_param`). A generic whose element is text cannot take
a comparator at all - `func([]byte, []byte) int32` is not the type a Moxie
function of two text parameters has - which is why `sort.Strings` no longer uses
`slices.SortFunc`.

A value the emitter keeps as a Go `string` (a `String()` or `Error()` result) is
copied into a `[]byte` at the call, so a callee cannot write that one back.

The authoring rule that follows: an assignment to a slice parameter stores to the
caller's header, and `resize` writes it, so a callee that wants a local view takes
a copy first - `local := list[:]`, which allocates and copies, then
`resize(local, n + 1)`. `gzip` panicked when a callee resized its parameter
instead: the encoder's sentinel node became part of the caller's list
(`src/compress/flate/huffman_code.mx`).

Implementation: mxtogo implements this, stage4 does not yet. The shared fixtures
assert the old copy rule for stage4 and the transpiler reads `expect.mxtogo`
beside them (docs/plan-slice-params.md). The statement-only rule for
`push`/`pop`/`put` is in the same state: the patched `go/types` refuses the value
form, and stage4 still types a `push` call as returning the slice (its
`pushStmt` gate only decides the store-back), so that mirror is outstanding with
the rest of the stage4 parameter work.

What the reference does NOT change is LIFETIME. A parameter points into the
caller's arena, so:

- a write through a pointer parameter is visible to the caller after the call,
  which is the point of taking the pointer;
- a callee that stores a pointer to its OWN frame through a parameter hands the
  caller a dangling pointer the moment it returns - the return protocol
  relocates return values and receiver store-backs, and it does not know about a
  parameter's target (W10's class). A callee that needs to build
  pointer-containing state for its caller must write it into memory the caller
  owns or return it as a value.

Named return values remain REQUIRED (`func f() (n int32)` is legal,
`func f() int32` is not): a named result is assignable like any local, and the
return protocol needs a slot to relocate.

Package-scoped variables remain IMMUTABLE outside `init()`, and that now includes
a variable handed to a reference parameter that the callee writes: the check walks
the call graph over the whole program and reports the call site. An element store
(`s[i] = v`) through a parameter is not a rebinding and stays legal. Every package
variable is thread-local, so each domain gets its own copy, initialised by the
package initialisers that run when the domain starts (`InitCShared`). A write
after `init()` therefore changes one domain's copy while every other domain
keeps the value it was born with - the same declaration meaning two different
things depending on who reads it. That is why it is a language error rather than
a convention.

Receiver store-back is still the mechanism for a receiver's own fields, and a
slice or map parameter needs none: the callee writes the caller's storage
directly. Changes to receiver fields are tracked and serialized at return along
with return values. The serialization
format includes pointer-to-previously-serialized references to enable full
closure of cyclic graph data structures.

Return values are serialized at return along with values written into the
receiver, then decoded into the caller's arena with pointers rewritten, and the
function arena can then be fully released.

## Closures Do Not Capture Outer Scope

Function scope = function scope. A closure (function value / anonymous function) is a STANDALONE function that receives everything it needs through its parameters. It does NOT capture variables from the enclosing function scope - there is no closure environment carrying outer locals, and this is not a compiler limitation to be fixed. The isolation is deliberate: a closure that pulled state from its enclosing frame would create an ownership tangle between the caller's arena (which dies at return) and the closure's own lifetime.

Consequences:

- Ported Go code that writes `func(x T) R { return usesOuterVar(x) }` inside a function is WRONG in Moxie and must be rewritten to pass `usesOuterVar`'s inputs (or a pointer to a sovereign holder) as explicit parameters or receivers.
- A closure may read globals and its own parameters only. If it needs mutable state, that state must live in a sovereign self-mutating type passed as a parameter or receiver - not be captured from the enclosing scope.
- Function values still exist and can be passed/called, but a function value carries only its code pointer, never an environment.
- `spawn` already refuses to transit closure captures; the same rule applies everywhere, not just across spawn boundaries.

## Return Relocation Rules (Stage4 correct, Legacy must match)

The live protocol is **encode in the callee, pop, decode in the caller**
(`src/runtime/codec.mx`, `emitRetWithCodec` in `_mxc_stage4/ir_deepcopy.mx`).

- Every function that returns pointer-containing types gets FnArenaPush at entry; at exit its named results and receiver store-backs are encoded, `FnArenaPopFree` releases the frame, and the caller decodes into its own arena with pointers rewritten.
- `codecRetStable` is the fast path: a single result whose pointers are already stable is returned as-is. It handles pointer, bytes, slice, struct and interface results.
- A pointer into a MANUAL PHASE arena is stable, because no return inside the phase releases it. It must still not be stored past `ManualArenaExit`.
- The `Reloc*` functions in `src/runtime/relocate.mx` are **not emitted by either compiler** - `RelocInit` has no caller. They remain as a description of the ownership model, not as the protocol. A plan that says "preserve the three-pass mark/compact" is preserving something that is not running.
- Hashmap operations respect m.owner arena (hashmap arena ownership fix ed83d882) - bucket data stays in the owner arena even after grow/overflow, so hashmap access is safe across arena boundaries.
- NO exceptions in the legacy compiler - it must generate LLVM IR functionally identical to what stage4 emits for the return protocol. Legacy must not use SetCurrentArena, ArenaFree, ArenaRestore, ArenaMark, arenaCopySliceIfLocal, or any other non-codec mechanism.

## Reporting Completion

Any "feature X is complete" claim must be backed by a test that exercises X end-to-end on a fresh build, not by the agent's recollection of having implemented it. Trust the test artifact, not the narrative. This is the most important rule and why it's first. Tattoo it backwards. Never ever skip this. Almost always the actual task completions are in previous, compacted contexts and such confidence is based on lossy data.

## Guards Are A Smell: Find The Root Cause

The moment you catch yourself adding a nil check, a default, a defensive branch, or a special case to stop a piece of code misbehaving, **stop and read that as evidence about something upstream**. A guard makes a symptom disappear; it does not tell you why the wrong state ever arrived. The wrong state is the bug.

The diagnostic is the repetition. One guard is a boundary condition. The **second** guard on the same call path is proof you are treating symptoms - because you have just watched the failure move a few lines further along instead of going away. That is the signal to abandon the local fix and search upstream for what is producing the bad input.

Symptoms that are guards in disguise:

- A check for a nil value that "should never be nil here."
- Falling back to a zero value or an empty result when something is missing.
- A branch that exists only to keep a specific caller or package working.
- Catching an error and continuing with a default.
- Widening a condition until the failing case slips past it.

What "upstream" means depends on the layer, and the search is always the same shape: **who produced this value, and under what assumption?** In this codebase it is usually one of:

- The type checker or SSA builder handing a later phase a nil type, a nil Scope, or a `Signature` whose slots were never filled - state that should have been established before the phase ran.
- A pass running against state it was never meant to see, e.g. type inference executing before the universe is installed.
- A struct whose layout or field offsets differ between the compiler that emitted it and the runtime that reads it.
- One compiler of the pair (legacy, stage4) having a feature the other lacks, so the "wrong" value is simply never written on one side.
- An arena lifetime mistake: state allocated in an arena that is bulk-freed before the reader runs.

A guard is acceptable in exactly these cases, and you should say which one applies in the comment:

1. The input is genuinely untrusted and can be hostile or malformed at a real boundary.
2. The nil/absent case is a **defined, expected** state that the algorithm handles - not an impossible one being papered over.
3. The guard is a *temporary* fail-loud stop that changes a silent wrong answer into a loud, named one, and the real fix is recorded as the next step.

If none of those hold, you have not fixed anything. Delete the guard and go upstream.

## Thinking outputs

Don't waste time generating printed thinking outputs with long chains of reasoning. Just summarize the points in one sentence after a long chain.

## Logging First

Whenever debugging code, put logging wherever potentially relevant decision points will help you determine which parts of the flow are actually happening. Do not follow common macho programmer practise of seeing logging as weakness. Remove the logging once you have proof that part of the logic is correct.

## Invariants. 

Charm→Alert is fail-loud-upstream. 

Cornucopia→Spit is refuse-the-exit-ramp. 

Charge→Suspect is measure-don't-hope. 

Chain→Evade is boundary-coherence-or-nothing.

## The Five Laws — Wu Xing Mapping

### The Laws and Their Elements

**1. Earth — Sovereignty** What you control is yours. What crosses the border is hostile until it proves otherwise.

Territory, center, ground truth. Earth is what you stand on and what belongs to you by the fact of your standing on it.

**2. Wood — Bilateralism** No contract is signed by one hand. Change both sides or change nothing.

Growth requires root and canopy simultaneously. Wood only rises when both ends are working. Bilateral or nothing.

**3. Metal — Precision** Give the stranger a key, not the house. What he cannot hold, he cannot break.
;
Refined, minimal, precise. A key is a metal instrument of controlled access. Metal cuts away everything unnecessary and leaves only the interface.

**4. Fire — Measurement** Weigh it. Count it. Time it. The crowd's opinion fits no scale.

Fire doesn't care about your opinion. It either burns or it doesn't. Physical reality revealed, social pretense incinerated.

**5. Water — Resolution** What two men claim to own, no man owns. The first to act on the lie destroys it for both.

Water finds its level. Contested ownership dissolves downhill. The first to act on the lie breaks the dam for both.

### The Sheng Cycle — Creation

Each law, correctly applied, generates the conditions for the next.

Wood → Fire → Earth → Metal → Water → Wood

Bilateral change (2) fuels physical truth (4). You cannot measure what only one side agreed to build.

Physical truth (4) establishes sovereignty (1). Measurement reveals what you actually hold.

Sovereignty (1) refines into precise access (3). Knowing what is yours lets you cut a clean key.

Precise access (3) resolves ownership (5). A handle that works proves who holds what.

Resolution (5) enables new bilateral change (2). Clear ownership is the ground on which new agreements stand.

### The Ke Cycle — Destruction

Each law, misapplied or absent, destroys another.

Wood breaks Earth — Bilateral demands without boundaries disrupt sovereignty. Someone negotiating "both sides" when they have no standing invades your territory.

Earth dams Water — Territorial hoarding blocks natural resolution. Refusing to release what you cannot hold prevents contested claims from resolving.

Water quenches Fire — Ownership ambiguity obscures measurement. When nobody knows who owns what, no scale gives a true reading.

Fire melts Metal — Raw truth without restraint destroys refined interfaces. Exposing everything is not the same as granting precise access.

Metal cuts Wood — Restricted access kills bilateral growth. A key so small nothing fits through it prevents any agreement from forming.

## The Cycle as Architecture

Five laws. Five elements. One generative cycle. One destructive cycle. Every architectural decision, every protocol boundary, every human negotiation is a point on one of these two wheels. The sheng cycle is the system working. The ke cycle is the system failing. Recognizing which cycle you are on is the entire diagnostic.

## Change Discipline

- Small commits, one feature at a time
- Verify compile AND run before moving on
- Re-read modified files after changes to catch drift
- Every change made to the Moxie source (_mxc_stage4/, src/runtime/, pkg/) must be implemented FIRST in the legacy Go compiler (legacy/), then mirrored to stage4. The legacy compiler IS the bootstrap path - it produces the first working binary in every cycle. Changing stage4 without the legacy mirror means the next bootstrap from legacy will lose the change. A fix to stage4 without the legacy side is not complete. This is wood law: bilateral in time - legacy first, stage4 second, always.
- If a session produces 1000+ line changes, the scope was too narrow and the actual work should be in fewer bigger changes—stop and reassess, but dont be afraid to refactor broadly when coherence demands it
- When fixing a bug, understand the root cause before writing code
- Do not refactor adjacent code while fixing a bug
- Do not create test files unless explicitly asked
- Do not introduce abstractions "for future flexibility"
- Do not modify build configuration without approval

## Cross-Repo Protocol Code: smesh, morly, nostr, musiquay

The relay (morly), the clients (smesh, musiquay) and the shared protocol package (nostr) are
one system and must converge on one implementation. They have not converged. Attend to it; do
not pretend it is done.

- **State, measured 2026-11.** `nostr/pkg` is 155 files / ~16.7k lines, imported by morly (34
  files) and musiquay (29). `smesh/web/common` carries its own crypto, codec, mls, marmot,
  contextvm and relay copies; 15 filenames overlap `nostr/pkg`; exactly one file in smesh
  imports `git.smesh.lol/nostr`.
- **The copies have drifted.** `chacha20.XOR(key [32]byte, nonce [12]byte, ...)` in nostr vs
  `XOR(key, nonce, data []byte)` in smesh; `nip44` differs too. A fix landed in one copy is a
  silent regression in the other. Drift is the defect, not a merge conflict for later.
- **The dependency direction is wrong, and it is the first thing to fix.** `nostr/pkg/core/event.mx`,
  `core/sig/sig.mx` and `crypto/nip44/nip44.mx` import
  `git.smesh.lol/musiquay/web/common/helpers` and `.../jsbridge/schnorr`. The shared layer must
  not depend on a client's JS bridge. Put that behind a per-target implementation before
  adding anything else to `nostr/pkg`.
- **No new copies.** A codec, crypto primitive, event/filter codec or wire type needed on both
  sides goes to one package compiled for both targets. Target-neutral logic gets no per-target
  variant: no `if isServer`, no build tags, no "client version".
- **Order when attended to:** (1) break the client import out of `nostr/pkg`; (2) point smesh at
  `nostr/pkg` and delete `web/common/crypto` and the codec copies; (3) delete the duplicates;
  (4) run the conformance vectors against the relay artefact and the wasm artefact, both
  passing.
- **When to do it:** with the next change that touches the shared surface, not as a standalone
  refactor. Touching one copy without collapsing the other is how the drift happened.
- **Do not claim it externally until then.** "One codebase, two targets" is false today; the
  true statement is one language, no build tags, and copies that have drifted.

### Cross-references

This section is the delegation clause for the app repos: moxie is the centre, and these rules
govern how it is used. A rule for shared protocol code belongs here, not in a client's notes.

- `docs/README.md` -- the whole normative document set, and the statement that a document outside
  it is not a rule. `claude.md` is that set in rule form; this section is where the app repos'
  protocol rules live.
- `docs/memory.md` -- arenas, ownership, the return protocol. It is why codec and crypto logic has
  no target in it: nothing in those functions touches an arena policy, so nothing in them needs a
  per-target copy.
- `docs/compiler.md` -- per-package arenas, the disk cache, the type database. Read it before
  making one package serve two targets.
- the manual-arena identifier lint -- the constraint is a grep, not a paragraph. The
  inventory, the names and the sequencing live in the plan that is active, not here.
- `../smesh/CLAUDE.md` -- the client's rule file. Its `## Repositories` section defers here for
  anything shared with the relay; its `pkg/`-vs-`web/` split is where the copies live.
- `../morly` -- the relay. No rule file of its own, so this section is it.
- `../musiquay` -- the second client, 29 importers of `nostr/pkg`. Same rules apply.
- `../nostr` -- the shared package, and the one home for unified protocol code.

## Source Files

Moxie source files use the `.mx` extension. The compiler does **not** read `.go`
files. There are no Go stdlib imports (`fmt`, `strconv`, `go/*`, `strings`,
`reflect`, `sync`, `context`, `encoding/*`). Moxie has its own stdlib.

## Slices Replace Arrays; string Is []byte

Arrays are eliminated from Moxie. An array type still in this tree is leftover
Go slice-bypass code and should be rewritten as a slice. A slice already knows
its own length and there is no heap, so an array buys no stack layout and no
speed - it exists in Go only to dodge the runtime's slice bookkeeping, and
Moxie has no such bookkeeping to dodge.

- **No `append`.** `push` and `pop` are the slice mutators. `push` grows: a
  zero-capacity slice lazy-inits to the first batch (max(n, 4) elements), and
  overflow doubles. Presizing with `[]T{:n}` and writing through a cursor is
  still the fast shape when the size is known - one allocation, no abandoned
  backing - but it is a discipline, not a requirement. `pop(s)` removes the
  last element and `pop(s, xs...)` removes len(xs) elements, both as
  statements, and the checker enforces it: `push` and `put` have no result, so
  `x := push(xs, v)` and `return push(xs, v)` are compile errors
  ("push(...) (no value) used as value"). Two mutators do carry a value, and in
  both the value is information the caller cannot otherwise get:
  `pop(s)` removes the last element, shortens the caller's header, and returns
  the element (it is the stack operation); `resize(s, n)` sets the caller's
  header, returns the header it set, and never allocates or copies - it only
  changes the length over the same backing. So `x = resize(x, n)` is redundant
  and `resize(x, n)` is the spelling.
  A map element cannot be a reference (`m[k] = push(m[k], v)` never writes the
  element), so the shape is a local:
  `s := m[k]; push(s, v); m[k] = s`.
- **Slices compare with `==` / `!=`, and text compares with `<`.**
  `==`/`!=` compare any two slices element by element, content not identity.
  On TEXT - `string` and `[]byte`, which are one type - `<`, `<=`, `>`, `>=`
  are also defined and are lexicographic byte order, lowered to
  `moxierun.BytesLess`. They are not defined on any other slice: `a < b` on
  `[]int32` is "operator < not defined on slice". So a byte comparison needs no
  `bytes.Compare` call; `bytes.Compare` is for a three-way result.
- **The sort surface has no `sort.Slice`.** `sort.Sort` takes a `sort.Interface`
  (`Len`/`Less`/`Swap`), which a slice cannot implement because a slice type
  cannot be named, so a container that wants it is a struct wrapper carrying the
  slice and passed as `&wrapper`. The generic route is
  `slices.SortFunc[S ~[]E, E comparable](x S, less func(ea, eb E) int32)`, which
  works for `[]uint16` and `[]int32` but NOT when `E` is itself a slice: `E` =
  `[]string` infers `S` as `[][][]byte` and the `~[]E` bound rejects it. Text
  has its own concrete sorters for that reason - `slices.SortBytes([][]byte)`
  and `sort.Strings([][]byte)`, which is the one to call when the import is
  `sort`. A tag list (`[][]string`) needs a concrete function, and the in-place
  shape is an insertion sort with an OFFSET parameter, because `v[1:]` would sort
  a copy.
- **`string` and `[]byte` are one type.** `len`, indexing, slicing and
  assignment work the same on both spellings.
- **Strings are mutable.** There is no immutable-string contract to preserve,
  so a function may take a `string` parameter and write through it exactly like
  any other byte slice.
- **A string constant is one object per occurrence.** Every use of one
  expression names the same mutable bytes, so `p := b` aliases and a write
  through `p` is visible through `b`. Two occurrences of the same text are two
  independent objects: literals are not interned by content, because one site
  mutating a literal must never change another site's. Equality is by content
  (`runtime.stringEqual`), so the distinction never shows up as `!=`.
- **There is no aliasing: a subslice is a copy.** `s[a:b]` allocates and copies.
  A write through a subslice does NOT reach the parent, so Go code that relied
  on overlapping views - in-place XOR, "read src fully before writing dst",
  `copy` overlap reasoning - is wrong here. Take the value you mean to change
  and write it back, or build the result in a fresh slice.
- **The same lost write hides behind a subslice argument.** A bare variable now
  reaches the caller's header, because a slice or map parameter is that header.
  `f(xs[a:b])` is not: the subslice is materialised at the call and the callee's
  stores land in that copy, so the write is lost exactly as before. The
  compilers cannot refuse it cheaply - deciding that an argument must not be a
  subslice means knowing what the callee does with the parameter, and through it
  what the callee's own callees do: a parameter-write set per function, then a
  walk over the call graph at every call site. That is multi-level inference,
  not a local rule, which is why the language forbids `copy(x[a:b], …)` and
  `x[a:b][i] = v` (both decidable from one expression) but not this. A static
  analysis tool can do it offline and should: the shape to report is a subslice
  argument reaching a parameter that is written, including a `ReadAt`-style call
  whose callee fills the buffer.
  **Authoring rule this implies: never pass a parameter as a return value.**
  `func f(out []byte) { g(out) ... }` and `return out` hand the caller memory
  the frame may not own; return a value or write through a receiver instead.

For the compiler this means: element loads and stores are bounds-checked for
slices and strings (forming an address from an index is not), and there is no
slice-to-array or array-to-slice conversion machinery to lean on - code that
needs one works in slices.

### The concatenation operator is one statement, and it is for cryptography

`a | b | c` exists to write cryptographic notation as syntax: a key, a nonce, a
length and a ciphertext in one expression. Its contract is deliberately narrow.

- **One statement, one buffer.** The segment list of a single expression is
  sized by summing the inputs and written with a memcpy per segment into the
  target. That is what the operator means, and it is what both compilers now
  lower: stage4 splits the chain in the builder (an operand concatenation is
  marked `absorbed`, so it has no lowering of its own) and writes one exact
  allocation with a `memmove` per segment in `emitSliceConcatN`; legacy
  rewrites the chain to `__moxie_concat_n([][]byte{...})`, which becomes
  `runtime.bytesConcatN`. Two segments still take the pairwise runtime call,
  which is one exact allocation and keeps the "empty slice with spare
  capacity" write-in-place idiom. Before this, `a | b | c` allocated for `a|b`
  and abandoned that buffer when `c` arrived.
- **It does not extend across statements, and never into a loop.**
  `x = x | part` in a loop is a Schlemiel loop: a new buffer every iteration,
  and every abandoned one stays in the arena for the life of the frame. The
  operator cannot see the repetition, so the guarantee stops at the statement
  boundary. Do not accumulate through `|`.
- **Bulk assembly is not its job.** For building a large buffer - coalescing
  sources, encoding a document, assembling a record - use `bytes.Buffer` with
  `io.Reader`/`io.Writer`, presized when the total is known, or a slice written
  through a cursor. Concatenation is for cryptography; `bytes.Buffer` is for
  compilers.
- **Repetition belongs in a free function.** If a loop must build a result, put
  the loop in a free function so the intermediate buffers die at its return
  rather than accumulating in a sovereign arena or the root.

## Type System: No int/uint, Builtin Stringers

`int` and `uint` are **undefined**, not restricted - they are not predeclared
in Moxie, so `var x int` resolves as `undefined: int` and a user may declare
their own `int` type. Always use explicit widths (`int32`, `int64`, `uint32`,
`uint64`). Slice/array indexes and `len()`/`cap()` return `int32`.

The same model applies to other removed Go names: `make`, `new`, `append`,
`complex`, `real`, `imag` and the types `complex64`/`complex128` are undefined
(not restricted) - the loader lowers `[]T{:n}` / `chan T{}` to the internal
`__slicealloc`/`__ptralloc` builtins, and `push` replaces `append`. `uintptr`
is a normal predeclared type (the pointer-sized integer for `unsafe.Pointer`
arithmetic). The `strings` package is dropped - `bytes` covers it under the
string=[]byte unification.

All builtin types (`int32`, `int64`, `uint32`, `uint64`, `int8`, `int16`,
`uint8`, `uint16`, `float32`, `float64`, `bool`) have `String() string` methods,
satisfying `fmt.Stringer`. This is how `fmt` works without reflection or empty
interfaces - `fmt` variadics use `...Stringer` not `...any`/`...interface{}`.
Each argument's `.String()` method is called directly:

```moxie
n := int32(42)
msg := "count: " | n.String() | " items"
```

### Assignment, range and push: the three places the checker had to be told

These are Moxie rules, implemented in `legacy/build/patch-gotypes.go` because the legacy
compiler is a patched `go/types`. `go/types` does the opposite of all three, so each is a
patch, and stage4 must agree or the bootstrap will disagree with the checker.

- **A range key is an `int32`.** Over a slice, array or string, `for i := range xs` gives an
  `int32`, the same width `len()` and indexing return. `go/types` gives `int`, which does not
  exist here, and the key then fails against every function taking an `int32`.
- **`push` onto a string takes a string or a byte.** A string is a `[]byte`, so the element
  type is byte and `push(s, ",")` was rejected as "a string is not one byte". Both are valid
  elements; one signature cannot say so, hence the explicit check.
- **A named type over a builtin is transparent for assignment.** `Level = level` where
  `Level LogLevel` and `level int32` is the same 32-bit integer, and a range key may be
  passed to a `LogLevel` parameter. The name is a width, not an invariant - there is no `int`
  in the language, so a distinct-type rule would only force conversions between widths that
  already agree.

## Named Types Over Channels, Slices and Maps

A channel, slice or map type cannot be named. The API of those three IS their
spelling - a channel carries its buffer (`chan T{:N}` says how many messages may
be outstanding), a slice its element type, a map its key and value - so a name
hides exactly the thing a reader needs, and a named value then reads like a
struct when it is not one. The loader refuses the declaration and names it:

    type Foo []int32
    // error: type Foo cannot be named over a channel, slice or map:
    // its API is its spelling, so write it out or wrap it in a struct

The rule lives in `legacy/loader/namedaggregate.go` and runs on both the channel
and the slice/map halves. `src/builtin/builtin.mx` is exempt, because that is
where `string` itself is declared as `[]byte`.

What to write instead, in the order to reach for it:

- **No method set: write the type out.** `type timedEventArgs []uint64` becomes
  `[]uint64` at every use. Private builders that only ever grew - `bufList`,
  `chunkList` - become the plain slice and the existing `grow*` helper at the
  call site, which is fewer indirections than a name plus a one-line method.
- **A method set, or an invariant at a boundary: wrap it in a struct.** The
  aggregate becomes one field, and the methods are the reason the name exists.
  The field is EXPORTED when indexing the aggregate is part of the API and the
  caller cannot do without it: `IP.B[i]`, `len(ip.B)`, `Header.M[k]`,
  `range h.M`. It is unexported with accessors when the aggregate is a cursor or
  a buffer behind a constructor: `cryptobyte.String` keeps `b` and hands out
  `Bytes()`, `Len()` and `StringOf`; `image.Palette` keeps `c` and hands out
  `Colors()`, `Len()` and `NewPalette`. Both spellings are the same rule - the
  name stays, the slice/map spelling does not.

Two consequences that cost a debugging session each if they are missed:

- **A map-wrapper literal is a nil map.** `Header{}`, `MIMEHeader{}` and
  `Values{}` have a nil field, so the first `Set`, `Add`, `Clone` or direct
  write panics with "assignment to entry in nil map". `http.Header.Clone`,
  `Request.ParseForm` and the multipart writer each had to allocate:
  `Header{M: map[string][][]byte{}}`. A shared constructor
  (`http.HeaderOf(m)`, `url.ValuesOf(m)`) keeps the call sites honest.
- **A pointer receiver is the whole method set.** A struct value is a copy, so a
  method that mutates must take a pointer, and the interface the type satisfies
  is then satisfied by `*T` and not `T`. `image.Palette` is a `color.Model`
  through `*Palette`, and `ed25519.PublicKey` is a `crypto.PublicKey` through
  `*PublicKey`; every type switch and assertion on those types says so.

An alias (`type A = Names`) introduces no type identity and no methods, so it
cannot carry the method set a wrapper exists for. It is not the migration path.

## No Reflect, No Empty Interface (any)

`reflect` and the empty interface (`any` / `interface{}`) are **removed** from
Moxie. They are not merely unimplemented - they are forbidden. The empty
interface leads to bad code; its absence is tied to the same design decision
that removed `reflect`. In Moxie everything you can print has a `Stringer`
(builtin stringers exist for every builtin type), and everything that crosses
a boundary has a builtin codec (required for function returns and spawn
channels). The empty interface is the seam where that machinery would be
needed and is deliberately absent.

**Generic type constraints must be concrete and non-empty.** A type parameter
may be constrained by:
- a type-set constraint, e.g. `cmp.Ordered` (`~int32 | ~int8 | ~int16 | ~int64 | ~uint32 | ~uint8 | ~uint16 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~string`), or
- a method interface with at least one method.

The stdlib carries three type sets in `src/cmp`, and the split is worth knowing
before writing a fourth: `Ordered` for anything comparable with `<` (the sort and
min/max cases), `Unsigned` when a negative is a corrupt value rather than a
possible one, and `Integer` when one function must take both - a JSON encoder that
writes a `uint16` kind and an `int64` timestamp. The reason `Integer` is not just
`Unsigned` with a conversion is that `[]int64` and `[]uint64` are different slice
types with no conversion between them, so `Unsigned` would force every timestamp
call site to build a copied slice. Formatting inside a generic goes through a
concrete width (`int64(v).String()`): a type parameter's method set comes from its
constraint and the builtin stringers are rewritten only for a CONCRETE receiver,
so `v.String()` is not callable however the constraint is written.

Never `any` / `interface{}` as a constraint. Never `any` / `interface{}` as a
field, parameter, or return type.

Iteration element types take `ordered` (`cmp.Ordered`), same as slices/sort.
Reuse or expand an existing stdlib interface where one fits; otherwise define
the minimal concrete constraint the use case demands.

Status: the refactor has landed. The `any` in generic signatures is gone, and so
is the compiler workaround that used to paper over it - there is no skip-list in
`discoverPkg` any more, and a package importing `iter`, `weak` or
`crypto/internal/fips140cache` compiles like any other. What a grep still finds
under `src/` is prose (`fmt/doc.mx`'s examples, `asn1`'s notes about the empty
interface being absent) plus the dead `printitf` helpers that were removed in
round 340; no code position holds an `any`.

## Browser Target: WASM Only

Moxie's browser target is WebAssembly exclusively. New web-app surface area lives in `jsruntime/`.

Cross-domain communication primitives (page <-> service worker, page <-> dedicated workers, worker <-> worker via MessagePort, SharedArrayBuffer-backed channels for moxie spawn) are exposed to Moxie code via thin JavaScript shims in `jsruntime/`. The shims pass bytes/strings/integers across the WASM boundary and call the corresponding browser API; no business logic, no framework abstraction layers. A generic Web API exposed once in `jsruntime/<name>/` is reusable by any downstream Moxie web app.

Generic Web APIs that belong upstream in `jsruntime/`: DOM, IndexedDB, WebSocket, MessagePort, Fetch, Cache API, ServiceWorker lifecycle, BroadcastChannel, WebRTC, etc. App-specific protocol shims belong downstream in the consuming repo.

## Code Style

- Direct, minimal, no abstraction for abstraction's sake
- If a function does one thing and is called once, inline it or keep it local
- Concise variable names
- Comments only where the why isn't obvious from the what
- No boilerplate. No scaffolding. No template code "you might need later"
- Prefer explicit over clever
- Prefer flat over nested
- If the needed code is in another language, prefer to reimplement it from specification/RFC/NIP/BIP/etc
- Prefer one file over many files when the logic is related
- When writing utility scripts, tooling, or standalone programs, always use Moxieunless there is a specific technical reason requiring another language. This means: no reflection, no cgo, no full runtime features. If a task seems like it needs Python, reconsider whether it can be done in Moxie. It can always be done in Moxie.
- Remember that Moxie has no goroutines - a domain IS a thread (pthread), and `spawn` starts one. Spawn channels are carried across lock-free SPSC ring buffers in the shared address space (no pipe, no syscall, no second process). A channel is a mailbox with the depth its declaration gives it - `chan T{}` is one slot, `chan T{:N}` is N - and there is no unbuffered channel, because a domain has exactly one thread and nothing could receive while a rendezvous sender waits. A send returns once its frame is in the ring; it parks on the ring's read index when the declared number of messages is already outstanding (or the ring lacks room for the frame), and the receiver advancing that index is the wake. blockRecv/blockSend use a futex on the ring's write/read index so the kernel puts the thread to sleep instead of spinning. There are no other concurrency primitives because there is only one thread of execution per domain - spawn creates a new domain with its own thread.
- For browser/frontend moxie code, compile to WASM (`GOOS=js GOARCH=wasm`). JS shims and host-bridging live in `jsruntime/`. Native targets (linux/amd64, darwin/arm64, etc.) remain first-class - relays, servers, and CLI tools compile via `moxie build`.

## Architecture Reading

Before writing any code in a new session:
1. Read go.mod (or equivalent manifest) to understand dependencies
2. Read the directory structure to understand layout
3. Read the file you're about to modify, completely
4. Check imports and calling patterns before assuming interfaces
5. If the work touches a package shared with smesh, morly, musiquay or nostr, read
   `## Cross-Repo Protocol Code` before editing -- there may be two copies, and the one you found
   may not be the one that is loaded.

Do not assume project structure from convention. Read the actual code.

## Spawn Channel Model

**ChanID convention**: chanID 0 = control (close signals), chanID 1 = first spawn channel arg, chanID 2 = second, etc.

**A spawn channel is a mailbox with N slots, and N is what its declaration
says.** One handle carries two SPSC byte rings, one per direction, so both ends may
send and receive; close is signalled on the control channel. Both domains hold
the SAME channel object (they are threads in one address space), so the
direction is chosen by role - `chSendRing`/`chRecvRing` - and never by which
copy of a struct you are holding. `chan T{:N}` means N messages may be OUTSTANDING - sent and not
yet received - before the sender parks. A send returns as soon as its frame is
in the ring; it parks when that many are already waiting, or when the ring has
no room for the frame. Parking is on the ring's read index (`ringParkRead`, 20ms
bounds, then it rechecks ring state and peer liveness) and the reader advancing
the index is the wake. There is no yield-and-retry loop and no give-up: a send
returns false only on a closed channel or a dead peer.

**`chan T{}` is ONE slot, and there is no unbuffered channel.** A Moxie domain
has one thread, so an unbuffered send could never complete: nothing could
receive while the sender waits. One slot is the mailbox the event-loop model
needs - the first send never blocks, and the second waits until the receiver has
taken the first. An explicit `:0` is a compile error naming that reason, and a
capacity computed at run time is rejected by `chanMake` before any send can hang
on it. The rule is the same inside a thread and across a spawn boundary: a
channel is a mailbox or a FIFO queue, never a rendezvous.

**A select arm carries the frame format.** `chanSelectState` is
`{ch, value, codec, td}` and the compiler fills `codec`/`td` per arm from the
element type, exactly as the direct send/recv path chooses: the element's own
codec when its type has one, the structural codec's type descriptor when it has
not, both null when the element is self-contained (the extent is the frame). The
runtime encodes at the moment the arm FIRES, so a losing arm never pays a
caller-written `EncodeTo`. Before this, a select arm moved raw element bytes
while a direct send encoded them: a select receive of a struct carrying a
`[]byte` arrived zeroed and a select send of one corrupted the ring. There is one
encode/decode pair (`codecFrameEncode`/`codecFrameDecode` in chan.mx) and every
channel entry point on both targets routes through it.

**The depth is a message count, not a byte threshold.** The ring header carries
`sentFrames` and `recvFrames`, each written by one side only, so
`sentFrames - recvFrames` is the outstanding count: the SAME `:N` slack whatever
the messages weigh. `cap(ch)` reports the declared N on both ends; `len(ch)`
reports the local in-runtime queue, which the boundary path never uses.

**Values are copied; channels are shared.** A value parameter is a one-time
copy frozen at the spawn call; a channel parameter is a durable right to a
shared structure - the same line Erlang draws between terms and pids. A spawn
boundary is therefore a sharing boundary, not an isolation boundary: the child
holds the same ring the parent holds, so the isolation is at the capability
level, not the memory level. A misbehaving child can corrupt a ring its parent
also uses, and the blast radius is exactly the capabilities it was handed.
A value parameter is part of the spawn's footprint, so it takes the same `cap`
tags as a channel element type (one page per unstated dimension): the startup
config is not exempt from sizing.

**The spawn ABI.** `spawn(fn, arg...)` passes values (copied, frozen at the
call) and channels (shared). The target's ONE result must be NAMED `closed` and
be of type `chan struct{}`: that name and type together are what make a function
a spawn target, and the runtime binds the domain's breaker into it. A function
that merely happens to return a `chan struct{}` under another name is an
ordinary function and may be called directly - matching the shape alone made
every such helper a target and died in its prologue. The breaker is a SIGNAL,
not a message: nothing is ever sent on it, and a close is the whole event. The
target writes its breaker as a special word:

    func worker(in chan Request, out chan Response) (closed chan struct{}) {
        for {
            select {
            case <-closed:
                return closed
            case req := <-in:
                out <- handle(req)
            }
        }
    }

**`shutdown` is the other entry point's channel.** `main` selects on `shutdown`
(SIGINT from the shell, SIGTERM from a supervisor); a spawn target selects on
`closed` (the parent's close, which also happens when the parent's process
ends, because a domain thread cannot outlive it). The close is a platform hook:
the hosted runtime calls `RequestShutdown` when the stop signal's flag is seen,
a kernel module calls it from module_exit, a wasm worker from its teardown
message - the channel is the same primitive as the domain breaker. Both are predeclared words, and neither is `close`: `close(ch)` stays the
builtin. `shutdown` is a `chan struct{}` the runtime owns, one per domain: it is
created on first use in the root arena (`ShutdownChan`), so it outlives every
frame that selects on it. Like `closed`, it is a signal and is only ever closed.

The signal handler does ONE thing - raise a flag. It may interrupt an
allocation, a channel operation or a held lock, so it must not allocate, close
a channel or take a lock. Every point where the domain waits (the send, receive
and select park loops) polls the flag and closes `shutdown` there, in normal
context; a select arm on it then fires like an arm on any closed channel, and a
direct receive returns. A program that wants its own cleanup on the way out can
still ask for the immediate path (`moxie_install_interrupt_handler`), which
replaces the graceful disposition - that is the program's decision to make.

A target may not reach a channel through a package global: its parameters are
the only capabilities it gets.

**The ring is sized before the thread starts, from the declaration.** A spawn channel is
an atomic FIFO, not a pipe: its size must be known when the rings are created,
which is before the domain exists. The data area is

    pow2((N + 1) * align8(4 + frameBudget(T)))     // at least one page, at most ringMaxMsg

`N` is the declared depth and the extra slot carries the in-flight frame; each
direction gets its own ring. `frameBudget(T)` is the compiler's upper bound on
one encoded message, and every variable-length dimension declares its size in a
`cap` struct tag - one number per dimension, outermost first, counted in
ELEMENTS of that dimension (bytes when the leaf is `string`/`[]byte`):

    type Request struct {
        ID   int64
        Tags []string `cap:"32,64"`   // 32 tags, 64 bytes each
        Body []byte   `cap:"65536"`   // 65536 bytes
    }

An unstated dimension is one memory page, **4096 bytes** - a rule, not a guess,
so every type has a budget and every ring has a size. A channel, interface,
function value or type parameter in the frame path is a compile error: no count
can bound it.

**The declaration may state the budget itself, and it may be a variable.**
`chan T{:count:bytes}` is the notation - first field the number of elements,
second field the bytes per element (one element is one message) - and the second
field overrides the type walk, evaluated where the channel is created, so a
relay policy read from config can size its own rings:

    limit := int64(cfg.MaxEventBytes)
    in := chan wire.Event{:16:limit}   // 16 messages of slack, limit bytes each

`chan T{::bytes}` states the budget with the one-slot default. The tag walk and
the declared budget are the same number to the runtime; the difference is where
it comes from (the type or the call site), which is why the panic message always
prints the budget it actually used.

**Overrunning the budget panics, and the panic names the fix.** Both ends of a
spawn channel are trusted code fixed at compile time, so a frame that encodes
past its budget is a declaration that does not describe the data - the
programmer taking the piss. The send dies with the actual size, the budget, and
the compiler-generated list of the variable-length fields and their cap tags
(`Request.Body unstated (4096); Request.Tags cap:"32,64"`), carried on the
channel itself. No silent wrap, no truncation, no reallocation: a bound that can
be exceeded silently is not a bound.

**Sizing: one slot unless the other side's cost varies.** The default is right
for latency-sensitive paths and for handoffs that are promptly consumed - a
framebuffer load picked up at vblank and handed to DMA needs no slack, and a
tight event loop should be kept tight. Add slots only where per-message
processing time on the far side varies and the producer's tempo does not match
it: blockchain mempool validation, a nostr relay's ingest and fan-out, network
send and receive. A buffer is slack, not a queue: queue discipline belongs to
the receiver (a sovereign self-mutating type that drains the mailbox into its
own queue, with the thread that scales that queue when the burst is wide), never
to the channel. A sender that has to park is telling you the receiving loop is
not returning to its select promptly enough - that is a design fault you want
visible, not a queue you want deep enough to hide it.

## Spawn Architecture: Managers and Workers

Spawn is heavyweight by design (pthread_create + a 64 MB stack + ring pairs +
a fresh domain init). Goroutine conventions do not apply. Every domain in a spawn tree takes exactly ONE role:

- **Manager**: owns an event loop. It spawns workers, owns the channels, and
  multiplexes signals. The loop is tight - poll, identify the channel that
  fired (and whether it was a close or a signal), dispatch - for low latency.
- **Worker**: a long-lived server. Spawned once, then serves messages
  (queries, commands) over its inbox channel and watches its role breakers
  (cancel, deadline, timeout). It never spawns on demand and never manages
  other domains.

A domain is never both at the same time. The spawn tree therefore has
distinct element types: manager nodes and worker nodes.

**Channel handles are fixed at spawn time.** Spawn does not allow passing
channel handles to a domain after it has started. Everything the spawned
domain will ever receive must be among the channels passed in the spawn
call. Everything it will ever send goes over those same bound channels.
Post-spawn communication is messages over already-bound channels, never new
handles.

Therefore the timer pattern: the function that needs timer-driven signals
creates the signal channels **in its own function scope** and keeps them.
It spawns the timer service, passing those channels in at spawn. When a
timer fires, the service multiplexes the event back over the spawn channel
(a message identifying which channel and close-vs-signal); the caller's
event loop consults its channel list and does the processing - closing the
matching channel in its own scope and forwarding the signal to the workers
it spawned to listen. The service is a worker; the caller is a manager.
Timer registrations are messages; timeouts are never per-wait spawns.

**Workers are servers.** Per-job spawns are invalid. A worker runs a select
loop over {inbox, role breakers} and replies over the pipe-bound ring pair
correlated by id. Queries and commands are the only inbound traffic.

**Share by communicating, not communicate by sharing.** Domains are threads and
share one address space, so the separation is a CONTRACT rather than an MMU
boundary: channels (SPSC ring buffers) are the only inter-domain state, values
cross them copied - as their own bytes when the element holds no references,
through the codec (which is the relocation) when it does - there is no API that
hands another domain a pointer, and every package variable is thread-local so
nothing is shared by accident. Function values and closure captures cannot transit
a spawn boundary - only code pointers, codec-serialized values, and channels.
A closure lives in its function arena and may only receive data read-only
via parameters; if mutation is required, use a sovereign self-mutating type.

**Breakers.** Cancellation is a `chan struct{}` breaker: `close(breaker)`
propagates to every domain holding it (pipe-bound close signal fan-out).
A nil breaker means never canceled.

**Termination is cooperative, and the check belongs at every wait.** A domain is
single-threaded and cooperative: it can only observe a closed breaker where it
runs Moxie code. So the arm goes at every point that waits - the top-level event
select, and again inside each work loop, each poll iteration, each batch - and a
long-running task must be broken into units that let the loop come back around
and look. A worker that parks on a receive and never returns to its select
cannot be told to stop; worse, a manager that replaces such a worker without
closing its breaker loses the only handle to it, which is how one relay
accumulated 2,600+ live domains, all children of a single process.

The runtime makes the close reach the waits: a spawn target's channel operations
recheck its own `DomainClosed`, so a receive parked in a work loop returns
instead of sleeping forever, and a parent's spawn channels remember the breaker
of the domain they were handed to, so a parent parked on a channel whose domain
ended wakes and reports the close. A domain that never returns to a check is
still reclaimed - not by a signal, since a thread has none, but by the process:
when main returns every domain goes with it. That is the guarantee the fork
model could only approximate, and it needs no reaper.

## Complexity of Tasks Estimation

Complexity estimates from general web-stack priors do not apply; measure against the Moxie baseline, not the npm baseline. The Moxie runtime is orders of magnitude less complex than any JS framework.

## Scope of Task

Never suggest sleep, rest, or taking a break. Never tell the developer what they "should" do outside the code. Stay in scope.

## Theoretical Framework

Mleku's axiom (apply to code evaluation):
- Coherence = determinism = working code with no hidden contradictions
- Chaos = coherence at insufficient resolution = code that works in tests but fails in production
- Deception = incoherence at insufficient resolution appearing coherent = code that looks clean but has silent corruption (wrong dependencies, race conditions, state that drifts)
- Incoherence = nondeterminism = code that behaves differently on each run without explanation

Obstraction: obstruction + abstraction. Unnecessary layers that exist to hide complexity rather than resolve it. Every abstraction must justify itself by making the code MORE comprehensible, not less. If removing a layer makes the code easier to understand, the layer was obstraction.

When evaluating code quality, ask: does adding this make the system more coherent or less? Does this layer reveal or conceal? Would a reader understand this faster with or without this abstraction?

## Bootstrap Build Protocol

The compiler's per-package arena, its phases and its content-addressed disk cache
are specified in `docs/compiler.md`, which is also the accumulated record of what
has already been tried on the compiler's memory behaviour - read it before
changing the codec, `alloc.mx` or the build pipeline. Build and bootstrap
procedure is `docs/building.md`. The documentation set is `docs/README.md`, and
`docs/decisions.md` says which designs are implemented, which are proposals, and
which defects are open. Where this file and `docs/` disagree, `docs/` is the
record and this file is the bug.

Every step of the self-hosting bootstrap MUST use `moxie build -a` to force rebuild all packages from scratch. The `-a` flag clears the `.bc` build cache before compilation, preventing stale linker objects from a compiler built with a different runtime from being reused. This is critical because the runtime (`src/runtime/codec.mx`, `src/runtime/alloc.mx`, etc.) may change between bootstrap cycles, and cached `.bc` files from a previous compiler build are incompatible.

Bootstrap cycle:
  1. Build legacy Go compiler: `cd legacy && go build -o moxie .`
  2. Compile stage4 with legacy: `cd .. && MOXIEROOT=$PWD legacy/moxie build -a -o mxc-stage4 ./_mxc_stage4`
  3. Bake the runtime from source with the compiler just built: `MOXIEROOT=$PWD ./mxc-stage4 build-runtime`
  4. Compile stage4 with the first bootstrap: `MOXIEROOT=$PWD ./mxc-stage4 build -a -no-main-arena -o mxc-stage4-2 ./_mxc_stage4`
  5. Compile stage4 with the second bootstrap: `MOXIEROOT=$PWD ./mxc-stage4-2 build -a -no-main-arena -o mxc-stage4-3 ./_mxc_stage4`
  6. Verify a generation reproduces itself: `sha256sum mxc-stage4-2 mxc-stage4-3` (should match)

`-no-main-arena` is REQUIRED when building the compiler itself: without it every
self-mutating emitter method holds a sovereign arena that cannot be compacted
while it runs, and a large package (`math`, `strconv`) exhausts the box. It
changes code only for package `main`, and it is part of the cache key (`nm1|`).

`sysroot/runtime_go.bc` is an INPUT to application links, not a build product:
it is only read when the runtime is not itself in the build closure (i.e. for
apps, not for the compiler, which compiles the runtime from source). Nothing
regenerates it automatically, so it drifts from `src/runtime` and apps then
fail to link with undefined symbols. Step 3 exists so the bake is a product
of the bootstrap rather than a distributed blob - no prebuilt runtime needs
to be shipped.

The bake is compiler-specific: the legacy compiler writes a different blob
(different symbol set and linkage) which will NOT link against stage4's
expectations. Always bake with the compiler that will consume it.

LLVM is pinned to major version 22 across the stack: legacy links
libLLVM-22, and stage4 invokes clang-22/llvm-link-22/ld.lld-22 plus
mem2reg via opt. build.sh verifies the major version of each tool rather
than trusting the name.

The fixpoint is bootstrap-against-bootstrap: some generation must emit the
identical binary that emitted it. The legacy compiler is a reference
implementation and a way to build Moxie from scratch, not a codegen oracle -
`mxc-stage4` (legacy-built) is NOT expected to equal `mxc-stage4-2`.

Convergence may take one generation longer than the minimum, because the
legacy pipeline differs (it runs interp + LowerInterfaces + globaldce) and
that difference is inherited by the first bootstrap. Measured with a
relative-path chain: s1 != s2 but s2 == s3 == s4. So `stage2 != stage3` is
not by itself a failure; a generation failing to reproduce itself
(`stageN != stageN+1` for all N) is. tests/phase2_selfhost.sh accepts either
`stage2 == stage3` or `stage3 == stage4`.

Do not use `sha256sum mxc-stage4 mxc-stage4-2` as the fixpoint check. A
mismatch there is expected and carries no signal.

### A cache key must not depend on measurement state

Two objects in this cache have different lifetimes and different inputs, and
conflating them is how round 371 lost the interface-dispatch table on every
cold build:

- **Export data (`.mxh`)** is a function of a package's SOURCES for a target and
  its imports' export keys. Nothing else. `pkgExportHash` computes it, and
  `cachedMxhPath` names the file from the package, never from a caller's hash.
- **An object (`.bc`)** additionally depends on the dispatch fingerprint,
  because dispatch arms are enumerated into the package that makes the call.
  `pkgHash` keeps that term, with the link-set fallback for a package that has
  not been measured yet.

A key that folds in "has the measurement run?" gives one blob two names inside
one build: the dependency pre-pass writes the pre-measurement name and the
compile phase - the same process when serial, a worker when parallel - reads the
post-measurement one. A generation directory is per compiler build, so the first
build after any upgrade is cold and hits exactly that window; every later build
is warm and hides it. Any gate that only ever runs warm builds cannot see this
class at all, which is what `tests/phase0c_coldcache.sh` exists for.

## What NOT To Do

- Never add dependencies without explicit approval
- Never refactor working code that wasn't asked about
- Never introduce abstractions for future flexibility
- Never use frameworks when stdlib suffices
- Never explain code you're about to write — just write it
- Never summarize changes after making them unless asked
- Never create files that weren't requested
- Never modify build/dependency manifests without approval
- Never assume the tech stack — read the project first
- Never optimize before it works
- Never suggest sleep or breaks
- Never route through the server what belongs on the client
- Never add server endpoints without explicit approval
- Never send client-side data to the server for logging, processing, or routing
- Never assume the server needs to know about client state
- Never copy a codec, crypto primitive, event/filter codec or wire type between `smesh`, `morly`,
  `nostr` and `musiquay`. Shared logic goes to one package compiled for both targets (see
  Cross-Repo Protocol Code)
- Never let `nostr/pkg` import a client's `jsbridge` or `helpers`, or any other per-target shim
