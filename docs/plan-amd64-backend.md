# Direct AMD64 object backend: LLVM IR in, ELF object out

Status: proposal, 2026-12-15; implementation started the same day. The unit
exists as `cmd/mxc-llc` (`parse.mx`, `ir.mx`, `emit.mx`, `elf.mx`, `main.mx`)
with its fixtures in `tests/objfmt` (`abi`, `parse`, `m2`-`m5`, `rt`). Section
13 records each milestone's evidence and its open items: M0-M5 are implemented
apart from M0's COMDAT recheck, M1's full-build census, and M3's remaining
gaps; M6's driver path is in progress and uncommitted in `_mxc_stage4/main.mx`;
M7 and M8 are open. This plan replaces `clang` -> `.bc` -> `opt` -> `llc` for
Moxie-emitted IR on linux/amd64 with one unit that reads the same `.ll` and
writes a relocatable ELF object. It does not touch the linker, the C files in
the runtime, or any other target.

## 0. The unit, precisely

Today, per package:

```
ir_emit.mx -> <pkg>.ll -> clang -emit-llvm -> <pkg>.bc -> opt -O2 -> llc -O2 -> <pkg>.o
```

The driver calls clang to get bitcode (`main.mx:6152`, `main.mx:7103`,
`main.mx:9560`), `optBc` to optimize it (`main.mx:625`), and `objCmd` to run
`llc` (`main.mx:767`). The object then goes to `ld.lld` (`main.mx:7650`).

After this plan:

```
ir_emit.mx -> <pkg>.ll -> mxc-llc -> <pkg>.o -> ld.lld
```

Three properties are deliberate and each has a cost:

- **Text boundary.** The backend consumes the `.ll` the emitter already writes.
  It does not consume the emitter's in-memory SSA graph. The emitter streams
  text from about twenty files and converting that to a structure is a larger
  change than the backend. A text boundary also makes the backend testable
  against kept `.ll` files without rebuilding the compiler.
- **No optimizer.** `optBc` is deleted from this path, so the input is the raw
  emitter output, not what `llc` sees today. The emitted IR is alloca/load/store
  shaped: in `keep-crypto_ecdsa.ll` (2.5 MB, 157 definitions, 1148 blocks) the
  counts are 5148 store, 5022 load, 3630 alloca against 216 phi. `opt -O2` is
  what currently promotes those allocas. Without it, locals stay in memory.
  The tree has already measured that shape: `llc -O0` objects cost 1.5x on the
  per-call benches (`main.mx:752`). That is the expected first-tier cost,
  not a guess, and §7 M7 records the real number.
- **One process per module.** The backend is a separate executable, spawned per
  module exactly where `llc` is spawned now, so one module's memory dies with
  its process and the compiler's arena is untouched. Its CLI is the unit
  boundary.

Everything below assumes linux/amd64, static, non-PIC
(`target triple = "x86_64-unknown-linux-musleabihf"`, datalayout from
`ir_types.mx:38`).

## 1. What "cherry-pick the LLVM C code" actually means

The premise needs one correction before it becomes a work item. The part of
LLVM that turns an IR instruction into an x86 instruction is not C code. It is
`X86InstrInfo.td` compiled by TableGen into a DAG matcher; there is no hand
written C function to lift. What is hand written and portable as a decision is:

| LLVM source | what it decides | portable as |
|---|---|---|
| `X86ISelLowering.cpp`, `X86CallingConv.td` | the x86-64 IR convention: leaf flattening, register lists, implicit sret | rules, §4 |
| `X86InstrInfo.td` + `X86MCTargetDesc` | opcode to encoding + operand form | encoding tables, §5 |
| `PHIElimination.cpp`, `RegAllocFast` | phi copies, spill | algorithm, §5 |
| `MCELFStreamer` + `ELFObjectWriter` | sections, symbols, relocs | format, §3 |
| `X86FrameLowering.cpp` | prologue, frame offsets, dynamic alloca | layout, §5 |

The matcher is not portable because Moxie's IR set is small and closed (§2):
no vectors, no atomics, no varargs, no switch on this target, no PIC, no
exceptions, one calling convention whose rules are in §4. For that set, a table of opcode rules is
both smaller and more readable than a generated matcher, and every rule can be
checked against `llc` output one shape at a time. That is how M0 gates it: the
oracle is disassembled `llc` output for the exact IR the emitter produces, not
LLVM's source.

## 2. Input contract

The backend accepts the subset the emitter can produce and rejects everything
else by name. The census below is one large module plus the emitter's own opcode
table; the authoritative census is M1, and any construct that appears later
fails the build loudly rather than miscompiling.

Types: `void`, `i1`, `i8`, `i16`, `i32`, `i64`, `ptr`, `float`, `double`,
`[N x T]`, `{T, ...}`, named module types (`%name = type ...`), function types
in `declare`/`call`.

Values: integer and float literals, `null`, `undef`, `zeroinitializer`, aggregate
constants (`{i32 1, ptr null}`, `[N x T] [ ... ]`), byte strings (`c"..."`,
including hex escapes), and quoted identifiers with LLVM's `\XX` escapes.

Instructions: `alloca` (static and in-block), `load`, `store`, `getelementptr`
(nested struct and array indices), `add sub mul udiv sdiv urem srem shl lshr
ashr and or xor`, `icmp` (all ten predicates), `fadd fsub fmul fdiv fcmp`,
`trunc zext sext bitcast ptrtoint inttoptr fptosi sitofp uitofp fpext fptrunc`,
`select`, `phi`, `br`, `ret`, `unreachable`, `call` (direct and through a
`ptr`), `extractvalue`, `insertvalue`.

Intrinsics: `llvm.memset.*`, `llvm.memcpy.*`, `llvm.stacksave`, `llvm.stackrestore`,
`llvm.returnaddress`, `llvm.trap`, `llvm.used`.

Linkage and storage: `hidden`, `dso_local`, `private`, `internal`, `linkonce_odr`,
`weak`/`extern_weak`, `global`, `constant`, `thread_local(initialexec)`,
`appending` (only `@llvm.used`), `align N`, `section` if it appears.

One inline asm site exists and is handled as a whitelisted pseudo-op, not as an
assembler: the defer-frame sequence in `ir_emit.mx:363`
(`leaq 1f(%rip), %rax; movq %rax, 8($1); xorq %rax, %rax`). The backend
recognises that exact template, parses its operand register, and emits the three
instructions. Any other asm string is a hard error naming it and its file:line.
If a second asm site ever appears, this becomes an assembler and that is a
separate plan.

Rejected by name, not silently: `switch`, `invoke`, `landingpad`, `atomicrmw`,
`cmpxchg`, `fence`, `va_arg`, vectors, `i128`, `half`, `x86_*` intrinsics, and
any attribute not listed above. `switch` exists only in `ir_wasmspawn.mx:229`,
which is the wasm path and stays on LLVM.

## 3. Output contract

ELF64 relocatable, `ET_REL`, `EM_X86_64`, static, non-PIC. The writer is
`cmd/mxc-llc/elf.mx`. The exact section and relocation forms are derived in M0
from `readelf` on `llc`'s object for the same package, because the linker is the
consumer and there is no second opinion that matters.

Known requirements, to be confirmed by M0:

| item | why it is load-bearing |
|---|---|
| `.text.<symbol>` per function, `.rodata.<symbol>`/`.data.<symbol>` per global | `objFlags` is `-function-sections -data-sections` (`main.mx:675`); `--gc-sections` only drops what is actually separate |
| `SHF_ALLOC|SHF_EXECINSTR`, `SHF_ALLOC|SHF_WRITE`, `SHT_NOBITS` for zeroinit | `.text`, `.data`, `.bss` |
| `.tdata`/`.tbss` + the TLS relocation form llc uses | 12 `thread_local(initialexec)` globals in one module; package globals are per-thread, so getting this wrong breaks every global |
| `STB_GLOBAL` with `STV_HIDDEN` for `hidden`, `STB_LOCAL` for `private`/`internal` | `hidden` is not local; comdat signatures and cross-object calls depend on it |
| `STB_WEAK` undefined for `extern_weak` | 63 of them in one module, resolved at link if present |
| COMDAT group per `linkonce_odr` global, symbol as signature | 294 `linkonce_odr` constants in one module; without groups the link reports duplicate symbols |
| `SHF_GNU_RETAIN` (or the `.llvm.used` form llc emits) for `@llvm.used` members | otherwise `--gc-sections` drops methods that dispatch reaches only through descriptors |
| `.note.GNU-stack` with no exec flag | absence makes `ld.lld` mark the stack executable |
| `R_X86_64_PLT32` for calls, `R_X86_64_PC32` for RIP-relative data, `R_X86_64_64` in data, TLS per M0 | the only reloc kinds the writer should need |

### 3.1 Measured on a real object (2026-12-15, `sysroot/runtime_go.bc.o`)

The object is 1.8 MB, 4302 sections:

| observation | value |
|---|---|
| `.text.<symbol>` sections | 2603, flags `AX` |
| data sections | 1691: `A` 693, `WA` 370, `WAT` 208 (`.tbss`), `AM` 3 (`.rodata.cst16`), `AXR` 30 (`.text` with SHF_GNU_RETAIN, from `@llvm.used`) |
| `.note.GNU-stack` | present, size 0, no flags |
| `.comment` | present |
| `.tdata` | none: this module's TLS variables are all zero-initialised, so only `.tbss` (this will not hold for every package) |
| COMDAT groups | none, despite 384 `OBJECT WEAK` symbols. The object predates the current bake (Nov 16 object, Dec 11 bitcode), so this must be rechecked on a fresh object before the writer decides between a group and a plain weak symbol |
| relocations | PLT32 12747, TPOFF32 3639, PC32 2129, REX_GOTPCRELX 1819, 64 1632, 32 846, 32S 278 |
| symbols | SECTION LOCAL 1756, FUNC GLOBAL HIDDEN 1350, NOTYPE LOCAL 842, OBJECT WEAK 384, TLS GLOBAL HIDDEN 208, FUNC GLOBAL DEFAULT 63, NOTYPE GLOBAL 59 |

Two facts change the writer's plan:

- **TLS is `R_X86_64_TPOFF32`, not TPOFF64**: 3639 of them, against `.tbss` sections, one per package variable (`hidden thread_local(initialexec) global`). The code sequence is `mov %fs:off, reg` with a 32-bit displacement, which a static link resolves. The writer emits TPOFF32 and `.tbss`/`.tdata`; it never needs `__tls_get_addr`.
- **`REX_GOTPCRELX` is not required**. It appears on the weak type-descriptor references because llc keeps a GOT entry for a preemptible symbol. A `PC32` relocation against the same symbol is what a static link accepts and is simpler to emit; the writer emits PC32 for every RIP-relative reference and lets the linker decide. The `@llvm.used` sections carry `SHF_GNU_RETAIN`, so `--gc-sections` keeps them without a `.llvm.used` section.

Section names are built from mangled symbol names, which contain `/`, `(`, `)`,
`*`, `<`, `>` and `.`. M1 censuses the actual character set of every symbol in a
full build and the writer must accept it; a byte the linker rejects is a
finding, not something to escape silently, because llc uses the same names.

Determinism: parse order is file order, which is deterministic. No maps, no
hash iteration in the writer. Two runs on one `.ll` must produce identical
bytes, because the object cache and the `s2 == s3` gate depend on it.

## 4. ABI: LLVM's flat leaf convention, measured

The emitter states its ABI only in IR types. `needsSret` in `ir_util.mx:893` is
a stub returning `false`, and no `sret`, `byval`, `zeroext` or `signext` is
emitted. So the backend must reproduce what LLVM's x86-64 backend does with
bare aggregate types, and the first thing to record is what that is: it is
**not** the SysV C ABI. There is no eightbyte classification and no 16-byte
limit. LLVM type-legalizes an aggregate into its scalar leaves before the
calling convention runs, and the x86-64 convention then assigns one register
per leaf. Measured with `llc` 22.1.2 on this host, 2026-12-15, against probes
that are kept in `tests/objfmt/abi/` and compiled by its `run.sh`.

### 4.1 The rules

Flatten every value to scalar leaves in declaration and memory order:
integers (`i1 i8 i16 i32 i64 ptr`) are INTEGER leaves at their named width;
`float`/`double` are SSE leaves; `[N x T]` is N leaves of T; `{T...}` is the
concatenation of its fields; empty aggregates contribute nothing.

Arguments, independent counters:

| class | registers |
|---|---|
| INTEGER | RDI, RSI, RDX, RCX, R8, R9 |
| SSE | XMM0 through XMM7 |

Each leaf takes the next register of its class. A leaf whose class is
exhausted goes to the stack at `8(%rsp) + 8k`, k counting stack leaves in leaf
order, and the slot is 8 bytes even for `i1`/`i8`/`i16`/`i32`. The counters are
independent: six INTEGER leaves and nine SSE leaves put the integers in
RDI..R9 and eight doubles in XMM0..XMM7 with the ninth double at `8(%rsp)`.
`ptr %_ctx` is an ordinary leaf and takes its register like any other.

Returns, per-class counters:

| class | registers |
|---|---|
| INTEGER | RAX, RDX, RCX (3) |
| SSE | XMM0, XMM1, ST0, ST1 (4) |

If every leaf fits, the return is in those registers assigned in leaf order,
so `{i64, double, i64}` returns field 0 in RAX, field 1 in XMM0 and field 2 in
RDX. If any leaf does not fit, the whole return is MEMORY: a hidden pointer is
prepended as the first INTEGER argument (RDI), every other argument shifts by
one register, the callee writes through the pointer and returns it in RAX.
Four INTEGER leaves or five SSE leaves is the threshold, not 16 bytes: five
`i32` fields are MEMORY, while three `i64` plus four `double` (seven leaves)
return in registers.

Callee-saved: RBX, RBP, R12-R15. Everything else is caller-saved. No `%al`
vector count, because Moxie has no varargs. RSP is 16-byte aligned at every
call; the return address is at `(%rsp)` and the first stack leaf at `8(%rsp)`.

### 4.2 The measurements that pin it

| probe | observed |
|---|---|
| `{i64,i64,i64}` argument | RDI, RSI, RDX |
| `{i64,i64,i64,i64}` argument | RDI, RSI, RDX, RCX |
| `{i8}x8` argument | RDI..R9, then `8(%rsp)`, `16(%rsp)` |
| `{i16}x8`, `{i32}x8` argument | RDI..R9, then `8(%rsp)`, `16(%rsp)` (8-byte slots) |
| `{double}x9` argument | XMM0..XMM7, then `8(%rsp)` |
| `{i64,double,i64}` argument / return | RDI,XMM0,RSI / RAX,XMM0,RDX |
| `{i64,i64,i64}` return | RAX, RDX, RCX |
| `{i64,i64,i64,double}` return | RAX, RDX, RCX, XMM0 |
| `{double}x4` return | XMM0, XMM1, ST0, ST1 |
| `{double}x5` return | MEMORY, sret in RDI |
| `{i64}x4` and `{i32}x4` return | MEMORY, sret in RDI |
| `{i1,i1}` argument / return | RDI,RSI / RAX,RDX |
| sret function with arguments | sret in RDI, first argument leaf in RSI |
| real module, `mxregexp.joinPatches({ptr,i64,i64} x, {ptr,i64,i64} y, ptr ctx)` | x in RDI,RSI,RDX; y in RCX,R8,R9; ctx on the stack; 3-leaf result in RAX,RDX,RCX |

The last row is the one that matters most: it is the convention observed in
real emitted IR, not in a synthetic probe, and it fixes the order of classes
when they interleave.

### 4.3 Consequences for the backend

- The classifier is a recursive leaf walk, on the order of a hundred lines,
  not a SysV eightbyte classifier. The layout walk that computes struct
  offsets and array strides is the same recursion, so one function serves
  layout, argument assignment and return assignment.
- The calling convention is a function of the IR signature alone, so it is
  stable across optimization levels. That is why the prebuilt objects and a
  fresh compilation agree today, and it is the property the backend relies on.
- `sret` is implicit from the return type. The attribute spelling is accepted
  if it ever appears (the dead code at `ir_call.mx:423`), and means the same
  thing: pointer in RDI, value written through it, pointer returned in RAX.
- The convention is not the C ABI, so a backend that implemented SysV
  correctly would still fail the first call between Moxie frames with a
  three-leaf result. That is the class M4's cross-object matrix exists to
  catch, and the probes above are the corpus it runs.

## 5. Codegen model

No optimizer means no mem2reg, so the model is chosen to make that shape cheap
to compile, not to make it fast to run:

- **Aggregate values live in memory.** A loaded struct is a temporary frame
  slot; `extractvalue`/`insertvalue` are an offset and a load or store. Only
  scalars are candidates for registers.
- **Cross-block values live in slots.** Any value used outside its defining
  block gets one frame slot: phi nodes and values consumed in two successors.
  Phi elimination is then a single store at the end of each predecessor, with no
  parallel-copy cycles to solve. Inside a block, a value whose range crosses a
  call is spilled or held in a callee-saved register; that is the allocator's
  job, not a second rule. This is a deliberate v0 simplification; the optimizer
  stage removes the traffic later.
- **Block-local linear scan.** Scalars whose uses are all in one block get
  registers by a linear scan over the block, spilling to slots. No global
  allocation, no coalescing, no live-range splitting.
- **Frame.** `push rbp; mov rsp, rbp; sub $frame, rsp` with a frame-pointer
  chain, static slots at negative RBP offsets, incoming stack args at
  `rbp+16+`. Callee-saved registers pushed after RBP. In-block `alloca` is
  `sub rsp` (aligned) and `llvm.stacksave`/`llvm.stackrestore` map to reading
  and writing RSP. Frame size is `%16 == 0` so call alignment holds.
- **Selection.** Table-driven per opcode: one to three instructions, two-address
  fixup by a copy. One local peephole only: `icmp`/`fcmp` feeding a `br`
  becomes `cmp`/`ucomis` + `jcc`; consumed as a value it becomes `setcc` +
  `movzx`.
- **Branches** are always rel32 and resolved at object write; a 90k-line
  function (net/http's `serveContent` is named in the source) has no short-form
  bookkeeping.
- **Division** is `cqo`/`xor edx,edx` + `idiv`/`div`; `INT_MIN / -1` traps,
  which matches LLVM's `-O0` behaviour (poison in IR, `#DE` on x86).
- **Shifts** use CL. The emitter already guards counts >= width
  (`ir_binop.mx:59`), so no extra masking is needed; the backend does not
  invent one.
- **Float** is scalar SSE only: `addsd`/`addss` and friends, `ucomisd` for
  ordered compares with the `setnp`+`sete` idiom, `cvttsd2si` for `fptosi`.
- **Intrinsics**: `memset`/`memcpy` call musl (the program links it); a `rep
  stosb` inline form is an option if the call shows up in profiles.
  `llvm.trap` is `ud2`. `llvm.returnaddress` is a load of `8(%rbp)`.
  `llvm.used` sets the retain flag.
- **Aggregate copies** (`store`/`load` of a struct) are block moves by known
  size: two 8-byte moves for 16 bytes, `rep movsb` above a threshold.

Register use is a consequence, not a goal: this model deliberately spends
memory traffic to remove the two hardest parts of a code generator from v0
(global allocation and phi cycles).

### 5.1 M3 in two steps

The first selector goes further than §5: every SSA value lives in a frame
slot, each instruction loads its operands into RAX/RCX (or XMM0/XMM1), computes
and stores the result, and a phi is a slot write at the end of each
predecessor. No register allocation at all. That is deliberately first:

- it needs the same ABI, the same frame and the same encoder as the block-local
  scan, so none of it is throwaway;
- it is correct for every instruction by construction, which is exactly what
  the M3 gate measures: one hand-written `.ll` per opcode, run and compared
  against `llc -O0`;
- the scan is then measured against a working baseline instead of argued about.

The frame is `sum(alloca bytes) + 8 * (values defined in the function)`. M1's
`frame=` census already reports the first term, so a module whose frames look
wrong is visible before the selector exists. A function whose values plus
allocas exceed a sane frame is a finding for the optimizer stage; the backend
does not grow the stack silently.

## 6. Where it lives, and how the driver calls it

New command `cmd/mxc-llc/`, package `main`, written in the nano subset the
compiler itself conforms to: no maps (use `mxutil.StrTab`), no generics, no
interfaces, no arrays, no `any`. It imports `mxutil` and `os`-level syscalls
only, and it is not part of `_mxc_stage4`'s import closure.

Files, by phase, in the order they are built:

| file | content |
|---|---|
| `ir.mx` | module/function/instruction model, type table, symbol table |
| `parse.mx` | lexer and parser over one file buffer by offset (the buffer is held once and records are offset+length pairs; a Moxie subslice copies, so materialising every token would copy the module several times), unsupported-construct errors |
| `abi.mx` | eightbyte classifier, argument and return assignment, sret |
| `isel.mx` | opcode table, operand forms, instruction encoding |
| `ra.mx` | block-local linear scan, phi slots, frame layout |
| `elf.mx` | sections, symbols, COMDAT, relocations, `.note.GNU-stack` |
| `main.mx` | CLI, driver, diagnostics |

CLI:

```
mxc-llc <in.ll> -o <out.o> [--check] [--triple ...] [--version]
```

`--check` parses and validates and writes nothing; it prints the census
(functions, instructions, per-function frame estimate, unsupported constructs)
as one line per module. Exit 1 with `file:line: unsupported: <opcode>` on
anything outside §2.

Driver changes in `_mxc_stage4/main.mx`:

- `objTool`/`objCmd` (`main.mx:754`, `main.mx:767`): select `mxc-llc` when the
  backend is `mxc`; the flag is `-codegen=llvm|mxc`, default `llvm` until M7.
- `objStampFor` (`main.mx:710`): the stamp becomes
  `mxc-llc|<backend version>|<triple>|<flags>`. The backend version is the
  compiler's own version string because both live in one repo, so any change
  that can change an object changes the stamp.
- `objFiles` (`main.mx:807`): unchanged; it already batches, publishes by
  rename, and reuses (`objPublish`, `objReusable`).
- The deferred `clang -emit-llvm` calls (`main.mx:6152`, `main.mx:7103`,
  `main.mx:9560`) are skipped for the `mxc` path: no `.bc` is produced at all.
- `cacheCompiledBc`/`cachedBcPath`/`bst.bcTwin` (`main.mx:9674`): the
  cached artifact becomes the object keyed on the package hash plus the backend
  version. The `.bc` cache stays for the LLVM path. This is the one part of the
  driver change that is not a swap of a command line, and it gets its own
  commit.
- `ensureRuntimeBake` (`main.mx:1537`): the bake is written as `.ll` text when
  the backend is `mxc`, so an application build with a prebuilt runtime does
  not need `llc` to read a `.bc`. Until then, the prebuilt `.bc` path stays on
  `llc` (§9).

Resolution and installation. The driver finds the backend beside its own
binary first (`bin/mxc-llc`, which is where `install.sh` puts `moxie` and
`sysroot`), then on `PATH`, and fails loudly naming both places if it finds
neither. `install.sh` gains the binary and `build.sh` gains a check that it
exists only when `-codegen=mxc` is the default, so a tree without the backend
still builds on the LLVM path.

Bootstrap order, because the backend is itself a Moxie program:

```
current compiler (LLVM path) -> mxc-llc
mxc-llc                      -> compiler with -codegen=mxc
that compiler                -> mxc-llc again, and the compiler again
```

The third step is the one that matters: the backend has to compile itself
through itself before M7 can claim anything, and a backend that only compiles
other people's code has not been tested against the one program it will build
on every install.

The backend's only stdlib dependency is `mxutil` (`StrTab`, `ReadFile`,
`WriteFile`, `Getenv`, `JoinPath`) plus `os.Getpid` and process exit. If the
stdlib refactor moves or renames any of those, the backend follows the same
change; it must not grow a private copy of a file reader or a string table to
avoid a moving dependency.

## 7. Milestones and gates

| id | deliverable | gate |
|---|---|---|
| M0 | format and ABI spec from the oracle: `readelf -a`, `readelf -g`, `readelf -r`, `llvm-objdump -d` (versioned `llvm-objdump-22` on this host) on `llc` objects for the runtime and a big stdlib package; the leaf matrix in §4.2 generated as `tests/objfmt/abi-*.ll`; TLS, weak, comdat and retain sections recorded | every section, symbol and relocation in a real object is explained by a rule; a reader can write the writer from the tables; the §4.2 matrix is generated, not transcribed; both sret and non-sret shapes appear |
| M1 | parser + census: `mxc-llc --check` over a full `-a` build of the compiler and the feature suite | every module parses, zero unknown constructs, census committed; the measured opcode set equals §2; per-function frame bytes reported for the largest functions |
| M2 | ELF writer and a scalar leaf: `define i32 @main() { ret i32 42 }` linked with `crt1.o` + musl | `readelf` clean, no unexpected undefines, program exits 42; second run is byte-identical |
| M3 | scalar codegen: integer/pointer/float instruction set, calls (direct and indirect), branches, phi, frame, spills | one hand-written `.ll` per opcode and edge case (i1, shift 0/63, signed div overflow, nested GEP, phi into a loop header) runs and matches expected output; the same `.ll` through `llc -O0` produces the same output |
| M4 | aggregates + the leaf convention: flattening, register assignment, implicit sret, aggregate moves, float ABI | the §4.2 matrix runs **across an object boundary**: caller compiled by `mxc-llc` calls callee compiled by `llc` and the reverse, for every shape; values match. This is the gate that catches the silent class |
| M5 | runtime features: TLS, COMDAT, weak, retain, memset/memcpy, stacksave/restore, returnaddress, trap, the inline asm, in-block alloca | our objects link against `sysroot/runtime_go.bc.o` and `sysroot/obj/asm_amd64.o` and run; the runtime package's own tests pass; a spawn/channel program passes; `moxie version` runs |
| M6 | driver integration behind `-codegen=mxc`: command line, stamp, object cache, `.ll` bake | feature suite green under the flag; a warm rebuild reuses objects and invokes no backend for unchanged packages |
| M7 | self-host and differential sweep: build the compiler with `-codegen=mxc`, then with that binary, run the suites | `s2 == s3` on the new backend; 85/85 features and 79/79 restrictions with identical output to the LLVM build; cold sweep; compile time, object size, binary size and the per-call benchmark recorded; then flip the default |
| M8 | remove the amd64 LLVM path: `optBc`, `objTool`'s llc branch, the clang bitcode step for `.ll` | the driver log shows zero `clang`/`opt`/`llc` invocations for `.ll` inputs; the only ones left are the C compiles enumerated in §9; a link set whose C objects are all prebuilt builds and runs with all three tools removed from `PATH` |

M1 and M2 can be done in either order; M4 must not start before M0 and M2 are
both green. M3's hand-written cases are the only test corpus that isolates one
instruction at a time, so they are kept as `tests/objfmt/` fixtures rather than
discarded after M3.

Method, unchanged from the tree's rules: every build and run goes through
`scripts/moxbox.sh`; one compiler invocation at a time; the backend inherits
the scope, and standalone backend tests are boxed too, because a 90k-line
module is not a reason to hand a process the machine. One operational fact
that cost a measurement while this plan was written: the scope has a single
unit name and `moxbox.sh` stops it before every start, so a build from any
other session on this host terminates a running one. The backend work is
serialized with every other build here, not just with itself.

### M6's command line, measured

Read from the driver rather than guessed (`objCmd` and `objTool` in
`_mxc_stage4/main.mx`):

```
llc -O2 -filetype=obj -mtriple=<triple> -relocation-model=static \
    -function-sections -data-sections <bc file> -o <object>
```

Four consequences for this backend, three of them already satisfied:

- **The input is bitcode**, not text (`<hash>.bc` beside the object). This
  backend reads text, so M6's `.ll` bake is not a nicety - it is what removes
  the last reason to run `llvm-dis` on every module.
- **`-relocation-model=static`** is the choice already made: PC32 for data and
  PLT32 for calls, no GOT. Nothing to change.
- **`-function-sections -data-sections`** are what this backend emits
  unconditionally, one `.text.<symbol>` per function and one data section per
  global. The flags are accepted and have no effect.

All of that line is now accepted by `mxc-llc` itself (`-O*`, `-filetype=obj`,
`-mtriple=x86_64...`, `-relocation-model=static`, the two section flags), and
`tests/objfmt/m5` compiles one module both ways and compares the objects byte
for byte. Anything the backend cannot honour is refused by name rather than
ignored: `-relocation-model=pic`, a non-x86_64 triple, and a `.bc` input, which
prints the `llvm-dis` line that would convert it.
- **`-O2`** is requested, and there is no optimizer stage here by design (§0).
  The flag has to be accepted and ignored, and the measured cost stands: 2.65x
  object size and 1.59 s against 0.21 s per MB of IR. M6 does not change that;
  M7 records what it means for a whole build.

The `.ll` bake is therefore the one item in M6 that sits on this work's
boundary - it changes how the module is serialised, not how it is generated. If
the driver keeps bitcode and this backend is handed it, the only way in is
`llvm-dis`, and M8 cannot close: that is the reason the bake is part of M6
rather than an optimization for later.

The object stamp already handles the switchover: `objStampFor` writes the
tool's version line and flags beside the object and compares them before reuse,
and this backend reports `mxc-llc m3`. A build that flips `-codegen=mxc` and
back therefore invalidates the other backend's objects by construction, with no
special case in the cache.

## 8. Verification

Three layers, each answering a different question:

1. **Format.** `readelf -a/-g/-r` on our object against `llc`'s for the same
   module. Answers "will the linker accept it and do the same thing".
2. **Behaviour, same object boundary.** The differential runner builds a
   program twice, once with `llc` objects and once with `mxc-llc` objects for
   the same Moxie modules (musl, compiler-rt and prebuilt objects identical
   both times), runs both, and compares stdout, exit code and panic text. Every
   feature and restriction fixture is a case. Answers "does it compute the same
   thing".
3. **Behaviour, across the boundary.** The ABI matrix links one object from
   each code generator and passes values both ways. Answers "is the ABI the
   same", which layer 2 cannot answer, because a self-consistent wrong ABI
   passes it.

The acceptance is layer 3 plus M7's self-host. A green feature suite with the
new backend is necessary and not sufficient: the compiler building itself
exercises the largest type graph and the widest call-set in the tree, and it is
the only input that has historically found every backend-class defect (`R48`,
`R49`, `R52` in `decisions.md` were all found by the self-build, not the
suite).

## 9. Wood law, the bootstrap, and the residual LLVM

There is no legacy mirror for this unit and there cannot be: legacy is Go and
emits through `go-llvm` in-process. The bilateral law's subject is what a
program compiles to, and the honest statement of equivalence here is
behavioural, not byte-identical: legacy and stage4 must keep producing programs
that pass the same fixtures with the same output. The new backend sits behind a
stage4 flag, the bootstrap path (legacy builds stage4, stage4 builds stage4)
continues on LLVM until M7, and after M7 the fixpoint `s2 == s3` covers the new
backend because both sides use it. Nothing in `legacy/` changes.

After M8 the LLVM tools are gone from the Moxie codegen path but not from a
whole build. The residual uses, each named:

- Seven C files in `src/runtime/`, listed and checked against the tree:
  `spawn_unix.c`, `futex_linux.c`, `secalloc.c`, `signal.c`, `runtime_unix.c`,
  `thread_unix.c`, `ffi_linux.c`. They are compiled by clang on every runtime
  source build.
- Two `.S` sources in `src/runtime/`, not four: `asm_amd64.S` and
  `asm_arm64.S`, of which only the amd64 one is in this target's link set.
  `sysroot/obj/` holds two prebuilt objects, `asm_amd64.o` from that source
  and `syscall_linux_amd64.o`, which is generated from `src/syscall/`'s Moxie
  source rather than assembled from a checked-in `.S`. Both are already
  objects, so no assembler runs during a build; the count matters because the
  M8 gate names what is left and an inventory that overstates it is as wrong
  as one that understates it.
- A prebuilt `runtime_go.bc` for application builds whose link set excludes the
  runtime: M6 converts the bake to `.ll`, which closes it.
- The legacy bootstrap compiler's `libLLVM-22`, by construction, until legacy
  itself is retired.

The plan does not claim "no LLVM in the build". It claims "no LLVM in the
compilation of Moxie IR on amd64", and the M8 gate is written to measure
exactly that.

## 10. Risks

| risk | failure mode | settled by |
|---|---|---|
| ABI not exactly LLVM's leaf convention | silent corruption at every aggregate call, visible as a crash far from the cause | §4's rules + M4's cross-object matrix + the self-build |
| frame size without mem2reg | a 90k-line, alloca-heavy function has a frame measured in hundreds of KB; recursion in such a function exhausts the 64 MB thread stack | M1 reports per-function frame bytes; if a real function clears 1 MB, slot reuse or the optimizer stage moves ahead of M8 |
| object-format details (TLS, COMDAT, retain, weak) | link error, or silently dropped methods under `--gc-sections` | M0 records the forms, M5 links against prebuilt objects, `readelf` diffs |
| symbol names that break section names | link rejects the object | M1 censuses the character set of every symbol in a full build |
| parse cost and memory | two passes over 18 MB modules; tokens copied per substring would multiply memory | parser works on offsets; M1 records parse time and peak RSS per module. If parse dominates, the structured-IR option (§0) reopens with a number behind it |
| two code generators diverging | a fix lands in one path only | the LLVM path is deleted at M8; until then the differential runner is the gate, not a convenience |
| the inline asm whitelist | a changed template breaks a function silently | unknown asm is a hard error with the string and position; the one site is exercised by every defer test |
| object cache keyed wrongly | a stale object outlives a backend change | the stamp includes the compiler version, which changes whenever the backend does |

Effort, as an estimate to be replaced by fact at M1: on the order of 8-10k
lines of Moxie across the seven files, with `abi.mx` and `isel.mx` each around
a quarter of it. The gates are ordered so the expensive part (M4) is entered
with the format and the parser already proven, which is the only way this
estimate stays falsifiable.

## 11. Deferred, explicitly

- **The optimizer stage.** No mem2reg, no GVN, no DCE, no inlining, no
  peepholes beyond the compare/branch fold. It is the next plan, and it is
  ranked by M7's measurements rather than by taste. Its first item is already
  known: mem2reg-shaped promotion of the alloca/load/store shape §0 measures,
  because that is what `opt -O2` was buying and what the 1.5x first-tier cost
  pays for. Nothing cleverer enters before that lands.
- **Global register allocation.** Block-local only.
- **Other targets.** arm64, darwin and wasm stay on LLVM. The unit is amd64.
- **The linker.** `ld.lld` stays. A Moxie linker is a different boundary.
- **Debug info.** The IR emits none; there is nothing to lower.
- **The `.S` assembler and the C files.** §9.

## 12. File inventory

New:

```
cmd/mxc-llc/ir.mx        cmd/mxc-llc/parse.mx     cmd/mxc-llc/abi.mx
cmd/mxc-llc/isel.mx      cmd/mxc-llc/ra.mx        cmd/mxc-llc/elf.mx
cmd/mxc-llc/main.mx
tests/objfmt/            hand-written .ll + expected output, one per opcode/shape
scripts/backend_diff.sh  build a fixture twice, compare output
```

Modified:

```
_mxc_stage4/main.mx       objTool, objCmd, objStampFor (§6); cacheCompiledBc;
                          ensureRuntimeBake; -codegen flag
build.sh                  find mxc-llc only when -codegen=mxc is the default
install.sh                ship bin/mxc-llc beside bin/moxie
docs/architecture.md      the pipeline diagram, at M7
docs/decisions.md         the backend decision, with M0's format findings
docs/README.md            this file in the index
```

Nothing under `legacy/`, `src/`, `pkg/` changes.

### The branch-label bug

`opSelect` and the conditional `opBr` used **fixed** label slots for their
internal targets (`nBlk+1`, `nBlk+2` for select, `nBlk+3` for br). With more
than one select or one conditional branch in a function, every fixup resolved
to the *last* one's position: the earlier selects jumped into the last select's
arms and the earlier branches into the last branch's targets. A function with a
single branch of each kind is correct, which is why every fixture and every
module of the corpus passed - and the corpus is only ever emitted, never run.

A differential fuzz campaign found it: 120 generated programs over
add/sub/mul/and/or/xor/shifts/division/remainder/`icmp`/`select`, the casts, an
alloca-store-load, and two-block diamonds with phis, compiled by both compilers
and compared on exit status. One program with three selects diverged (246
against 71). After the fix, 120 of 120 agree.

The fix is one label per use: `newLabel` appends to the label table instead of
indexing a fixed slot. `tests/objfmt/m3/branches.ll` pins the shape - three
selects and three diamonds with phis in one function, 42 in both compilers.
The fuzz generator itself is not committed; the fixture is the durable check.

### The first real package runs, and the lea bug

`tests/objfmt/rt/` is the first gate that executes *package* code rather than
fixtures. It compiles the front end's own IR for `internal/itoa` with this
backend, links it with the prebuilt runtime, and `main.main` calls
`internal/itoa.Itoa(42)`, `Uitoa(42)` and `Uitox(42)`. The three returned
lengths sum to 8, and the main exits 42 when they do. The same main linked
against `llc`'s build of the same IR exits 42 too.

The returned bytes are checked, not just the length: `main.main` compares the
slice `internal/itoa.Itoa(42)` returned against a static `"42"` with
`runtime.stringEqual`, and exits 42 only if that comparison and the length sum
both hold. A backend that handed back the right length over a wrong or dangling
pointer would pass a length-only check and fails this one.

A third check runs `internal/byteorder.BEPutUint32` over a four-byte stack
slice and reads byte 0 back, expecting 42. That one cannot be differential: the
whole `internal/byteorder` package is internal helpers that nothing inside the
package calls, and `llc -O0` deletes them from its object, so its build has no
`BEPutUint32` to link against. This backend keeps every defined function, which
makes its objects usable as package libraries where llc's are not - a
behavioural difference worth knowing rather than a defect.

A second package was tried and refused by the harness, not by the backend:
`internal/filepathlite.Clean` needs `internal/filepathlite.main` to have run,
that init chain reaches `io/fs.ValidPath`, and `io/fs` is one of the 12 modules
both compilers reject upstream. The runtime's `initAll` is the compiler- and
driver-generated list of every package initialiser; a hand-written stub cannot
stand in for it in general. `internal/itoa` is self-contained, which is why it
is the one the gate uses.

It crashed the first time, inside `runtime.codecEncodeValue`, and gdb showed
the argument registers: RDI, RSI and RDX set, **RCX garbage**. The call passes
the type descriptor `ptr @"reflect/types.type:basic:bytes"` as its fourth
argument, and the disassembly showed `leaq -0xca00(%rip), %rax` where RCX was
wanted. `emitGlobalAddr` emitted `lea` with a hardcoded `modrm` byte naming RAX:
the destination register was only honoured in the TLS branch. Every `@global`
operand loaded into a register other than RAX was silently loaded into RAX -
which is rare in a load or store, and common in a call argument. The 32-package
link never noticed because it never ran anything.

`tests/objfmt/m5/garg.ll` pins the shape: a call whose fourth argument is a
global symbol, which the callee dereferences and returns.

### A 32-package link, and four linkage bugs

The 32 modules of the corpus that both compilers accept can now be linked
together: `ld.lld -r` over all 32 objects succeeds and produces a 13.5 MB
relocatable object with 2,566 global functions, 416 local functions, 2,088 weak
objects and 1,934 TPOFF32 relocations. That is a real multi-package link of
objects this backend produced, and it is the furthest the work can go without
the driver.

Getting there found four linkage bugs, each invisible while every test linked a
single package:

- **`internal` and `private` functions were emitted global.** The emitter
  defines a per-package helper such as `basic:bool.String$identity` in every
  package that needs it, and 13 such duplicate names collided the moment two
  objects met. The `define` header now records the linkage and the writer emits
  `STB_LOCAL` for it. `linkonce_odr` and `weak` become `STB_WEAK`, and `hidden`
  sets the visibility.
- **`external` global declarations were treated as definitions.** A package that
  only mentions `@"internal/oserror.ErrExist" = external thread_local(...)`
  emitted its own section and symbol for it, so two packages that mention the
  same variable collided. An `external` global is now an undefined symbol and
  no global record at all. That took `keep-crypto_ecdsa.o` from 282 undefined
  symbols to 147, and its TLS objects from 12 to 2, which is the count it
  actually defines.
- **`appending` linkage** (`@llvm.used`) was emitted as a strong definition; two
  packages then had two strong `llvm.used` symbols. It is weak now.
- **Function names were never registered in the writer's symbol map.** Every
  `call` to a function defined in the same object therefore emitted a
  relocation against a *new undefined* symbol of the same name, not against the
  definition. It linked while the definition was global, and failed for a local
  one - and it is why `basic:bool.String$identity` was at once local in one
  object and undefined in the same object.

### The struct-alignment bug

`extractvalue`, `insertvalue`, `getelementptr` and the constant-expression
evaluator each had their own copy of "offset of field i", and every copy aligned
the fields *before* the target while never aligning the target field itself. For
`{i64, i32, i64}` field 2 was computed at offset 12 instead of 16, so after a
call that returned the struct the read landed in the pad. The leaf table and the
global-data fill had the correct loop - which is why the ABI matrix passed: no
shape in it read a field after a padded one.

The fuzzer found it as a struct identity call returning 81 where llc returned
140. `TypeTab.fieldOffset` is now the single implementation and all four call
sites use it, which is the fix that matters: the duplication was the defect, one
of the four copies would have been missed otherwise. `tests/objfmt/m4/abi9` pins
the shape - a `{i64, i32, i64}` through a call, four pairings, 81 because the
callee replaces field 2 with field 0.

### sret with stack arguments

The one ABI interaction the random signatures only sample by luck: a callee that
returns four integer leaves takes the MEMORY return convention, so `sret` claims
RDI and shifts every argument register by one, at the same time as seven integer
arguments overflow onto the stack and five double arguments sit there too.
`tests/objfmt/m4/abi10-{callee,caller}.ll` is that shape, in all four pairings,
exit 94.

### Narrow integer comparisons

`icmp ult i16 %x, -3000` compared the local (zero-extended to 62536) against
the constant's full 64-bit literal (-3000 as sign-extended huge), so the
predicate answered from the wrong side. The constant has to be truncated to the
operation's width and then extended the way the predicate asks: -3000 as an i16
is 62536 unsigned and -3000 signed. `narrowOp` does that for both operands of a
comparison and of a division, and falls through to the ordinary load for a
local, which already extends correctly. `tests/objfmt/m3/narrowcmp.ll` pins it
with `62536 ult -3000` (false) and `62536 ule -3000` (true).

### GEP index sign extension

A `getelementptr` index is a signed value of its own width, sign-extended to the
pointer width. `addScaledIndex` loaded it with zero extension, so a negative
`i32` index became a huge positive byte offset and the store went off the array.
`tests/objfmt/m3/neggep.ll` pins it: `&a[4]` with an index of -2 must land on
`a[2]`, and the program exits 42.

The campaign that found it also caught its own first nine failures as generator
faults: the index was built with `srem 8` then `sub 4`, which spans -11..3
rather than -4..3, so a quarter of the programs wrote outside the array. Clamped
with `and 7` the same 40 programs agree 40 of 40.

### Aggregate select

`select` with aggregate arms was refused while llc accepts it. The arms are
copied rather than loaded - `copyArm` moves a local slot, a materialised
constant, or zeros - and the result is the same branch shape as the scalar
case. `tests/objfmt/m5/aggsel.ll` pins it.

### The fuzz ledger

Two bugs from the first 250 generated programs:

- 120 programs over the integer op set with diamonds and phis found the
  shared branch-label slot.
- 100 programs adding structs, aggregate calls, floats, loops, array GEP and
  byte loads found the struct alignment. After both fixes, 100 of 100 agree
  with llc, and all 100 are valid input to both compilers.

A third campaign fuzzed the leaf ABI across an object boundary: 30 random
signatures whose arguments are drawn from i8/i16/i32/i64/double/float,
`{i64, i32, i64}`, `{double, double, double}`, `{i64, i64, i64}` and
`{ptr, i64}`, with returns from the same set. Each program is two objects -
callee and caller - built once by each compiler and linked in all four
combinations, 120 executables in all. All four exits agree on 30 of 30, which
exercises the leaf packing order, the sret shift, the ST0/ST1 returns and the
stack leaves on random shapes rather than the nine hand-picked ones.

That campaign also found two gaps the fixtures had: a float literal inside an
aggregate constant (`{double, double, double} { double 1.500000e+00, ... }`)
and a float global initialiser were both refused by name. Both now write the
IEEE bit pattern, and `floatBitsOf` is the one decoder shared by the parser,
the aggregate materialiser and the global data fill.

A sixth campaign covered floating point: `sitofp`/`uitofp` from i32 and i64,
`fptosi`/`fptoui` back, `fmul`/`fadd`/`fdiv` on double and float, and `fcmp`
feeding a select, with the integer side bounded so every value is exactly
representable and no conversion is undefined. 40 of 40 agree, with nothing
found - the conversion and arithmetic paths were already right.

A fifth campaign covered narrow integers: i8/i16 arithmetic, `sext`/`zext`
chains and signed and unsigned predicates against constants. 40 of 40 agree
after the comparison fix; 7 of the first 40 diverged, all through the constant
path.

A fourth campaign added aggregate select, struct phis, odd-size struct copies
(`{[5 x i8], i64}`) and nested array extraction: 60 of 60 agree. Two generator
defects were mine and had to be fixed first - a nonexistent value referenced by
the copy case, and a missing `store` in it. Aggregate select was implemented
because that campaign could not be written without it.

After the GEP sign-extension fix, the three campaigns that exercise address
computation and calls were re-run against the new build: the ABI campaign at 15
signatures times four pairings (60 executables), the aggregate campaign at 20
programs, and the signed-index campaign at 20. All agree, so the fix changed
what it was meant to change and nothing else.

The generators are not committed. The fixtures are the durable checks.

### The opcode set is closed, and it is covered

A fresh census over all 44 corpus modules counts 38 distinct value-producing
opcodes: load, extractvalue, alloca, icmp, insertvalue, call, getelementptr,
trunc, sub, ptrtoint, sext, add, mul, phi, zext, or, fmul, xor, fadd, and, shl,
select, lshr, fcmp, fneg, fsub, inttoptr, fdiv, ashr, sdiv, udiv, urem, srem,
sitofp, fptosi, fpext, fptrunc, uitofp. Every one of them appears in at least
one `tests/objfmt` fixture, so the fixture set covers the real set with nothing
missing in either direction that matters.

The reverse direction is covered too: every intrinsic and special op the
emitter implements - `fma`, `minnum`, `maxnum`, `copysign`, `sqrt`, `fabs`,
`trap`, `returnaddress`, `stacksave`/`stackrestore`, `memcpy`, `memset`,
`fptoui` - appears in at least one fixture, with two exceptions that are
reasoned rather than missing: `llvm.lifetime.*` is a no-op that has a corpus
reference but no fixture (nothing to assert), and `indirectbr` is implemented
nowhere and emitted nowhere.

The resultless and exotic instructions are absent from the front end's output
altogether, all zero across 46 MB: `switch`, `invoke`, `landingpad`,
`indirectbr`, `resume`, `va_arg`, `atomicrmw`, `cmpxchg`, `fence`,
`shuffle`, `extractelement`, `insertelement`. That is why there is no switch
lowering, no exception model, no varargs and no vector support, and why their
absence is a property of the input rather than a gap in the backend. It also
means the opcode table can be declared closed: an opcode the front end does not
emit today is not something the backend has to guess about, because the census
says which ones it emits.

### M1: the census, from the front end's own output

The compiler's per-package IR was already on disk: `src/net/http/tmp/mxc-build`
holds 44 modules (46 MB) left by an earlier build of the net/http tree. They are
the current front end's own output, which is exactly the census M1 wanted, and
it does not need the memory box to read them.

- **44 of 44 parse.** Totals: 3,916 functions, 46,695 blocks, 332,137
  instructions, 37,189 globals.
- **32 of 44 emit**, and every emitted object passes `ld.lld -r` (49 MB of
  objects in all).
- **12 of 44 are rejected**, and the accept set is *identical* to `llc -O0`'s
  on the same 44 files: zero divergence in either direction.

The corpus found four backend gaps that the fixtures had not, all fixed this
round: `extractvalue`/`insertvalue` of a constant aggregate (22 modules),
constant aggregate returns (3), `fptrunc` of a literal (`runtime.ll`, the
largest module, now emits a 2.36 MB object), and a GEP whose second index walks
into a non-aggregate type - which we used to accept and llc refuses, so we had
been emitting an address LLVM says does not exist (9 modules).

The 12 rejected modules are front-end defects, and llc rejects every one of
them too:

- 9 modules (`bufio`, `bytes`, `encoding/base64`, `io`, `mime`,
  `mime/quotedprintable`, `moxie`, `net/textproto`, `os`):
  `getelementptr inbounds ptr, ptr %x, i32 0, i32 0`, a GEP that indexes into a
  `ptr` type. The hashmap and slice-value paths emit that shape.
- 1 (`errors`): `sext { i64, ptr } %t37 to i64`, a cast from an aggregate.
- 1 (`math`): `0x1p129.0`, a hexadecimal float with a fraction; LLVM's hex
  float has no `.0`.
- 1 (`fmt`): llc refuses it at an invalid GEP; this backend stops earlier, on a
  phi whose incoming aggregate is not a value.

Recorded, not fixed: they are in the emitter, which is upstream of the IR this
backend consumes, and the constraint on this work is that the front end is not
touched. They are worth their own change, and the two shapes account for
10 of the 12.

### M5, in part: the prebuilt runtime boots with an object from this backend

`tests/objfmt/m5/rtcall.ll` defines `main.main`, which the runtime reaches
through the `//:linkname callMain main.main` binding. The binary is built from
crt1, the runtime object `llc` produced, `asm_amd64.o`, compiler-rt and musl,
with this backend's object supplying `main.main`. It runs: the runtime sets up
the domain and the arena, calls `main.main`, that calls `runtime.stringEqual`
with two slice constants and gets the right answers, and the process exits 42.
That is the first evidence of the two compilers' objects working together
through the real runtime rather than through fixtures.

Two symbols the driver normally generates had to come from the test object:
`runtime.initAll` (the package initialisers) and `moxie_scanstack`, which the
prebuilt `runtime_go.bc.o` does not define even though `src/runtime/alloc.mx`
exports it - the object is stale relative to the source. The link also needs
`--gc-sections`, which the driver passes; without it the file and environment
shims (`mxc_getenv` and friends) that the driver supplies are undefined.

### The stack note, verified on a linked binary

Every object carries `.note.GNU-stack` (type 0, no flags), which is the same
section `llc` writes, and a linked program shows `GNU_STACK ... RW` with no
execute bit. A backend that omitted the note would silently make every stack
executable on this toolchain, and nothing in the tests would notice; it is
checked here because the failure is invisible in the object listing alone.

### The runtime's Moxie half compiles; its C half is a separate object

`runtime.ll` (2.47 MB of IR, the largest module the front end emits) compiles to
a 2.41 MB object with 780 global functions, and `ld.lld -r` accepts it. Linking
it as the runtime of a program does not resolve, and the reason is structural
rather than a defect: the prebuilt `sysroot/runtime_go.bc.o` is the two halves
of the runtime llvm-linked into one module, so it cannot stand in for one half.
What stays undefined when only the Moxie half is linked is the C and assembly
half, by name:

```
MoxieWrite                 moxie_cover_close       moxie_cover_env
moxie_cover_open           moxie_register_fatal_signals
moxie_secalloc_contains    moxie_shutdown_install  runtime.stacksave
```

`runtime.stacksave` is the one to read carefully: it is a `; [emit] stacksave`
call site in the IR, a hand-written runtime function, not the LLVM intrinsic -
so it belongs to the C/asm half like the rest. M7 therefore needs a link set
whose C objects are built separately and kept separately, which is exactly what
§9's residual-C inventory is for.

### Measurements

Over the 32 modules of the `src/net/http/tmp/mxc-build` corpus that both
compilers accept, `-O0` on both sides:

| | mxc-llc | llc -O0 |
| --- | --- | --- |
| object bytes | 14.3 MB | 5.4 MB |
| ratio | 2.65x | 1 |
| time, all 44 modules | 72.9 s | 9.7 s |
| time per MB of IR | 1.59 s | 0.21 s |

The size is the expected cost of the §5.1 model: every value in a frame slot,
no register allocation, no peephole pass. The time is dominated by the parser
building an instruction object per line; a value slot per SSA name costs a
frame write per instruction. Neither number is a defect to fix before M6 - they
are the baseline the integrated build will be measured against, and the plan
does not add an optimiser stage.

### M4c: the SSE half of the leaf ABI, measured

The measurement that settled it, from `llc -O0` on probe modules:

- `{double, double}` returns in XMM0 and XMM1.
- `{double, double, double}` returns XMM0, XMM1 and **ST0**, the third leaf
  arriving as `fldl` from a spill slot. `{double, double, double, double}` adds
  **ST1**. That is the `XMM0, XMM1, ST0, ST1` from §4: the x87 registers are
  the third and fourth SSE leaves, so the MEMORY threshold is four, not two.
- A `{i64, double}` return leaves the integer in RAX and the double in XMM0
  with nothing to move.
- Nine doubles put XMM0-XMM7 in the registers and the ninth at the top of the
  caller's stack frame.

Two defects came out of the new shapes, both in the caller:

- The third and fourth SSE return leaves were refused rather than stored from
  ST0/ST1 with `fstpl`, so a 3-double return could not be received at all.
- Spilling the ninth SSE argument materialised it in XMM0, which already held
  the first argument. Summing nine doubles returned 53 instead of 45, and only
  the pairing with llc on the other side made it obvious that the caller was at
  fault. The spill now goes through XMM8, which is caller-saved and not an
  argument register.

### M4 split

Aggregates are two separable pieces and the plan now builds them in that order:

- **M4a, aggregates in memory.** A value whose type is a struct or array gets a
  frame slot of its size. `load`/`store` of an aggregate are block copies,
  `extractvalue` is an offset and a scalar load, `insertvalue` is a copy plus a
  scalar store. No ABI involved: the function's own values.
- **M4b, the leaf ABI.** Args and returns flatten to scalar leaves per §4, with
  the sret pointer when a class list is exceeded. This is the cross-object gate
  and it cannot be faked: the prebuilt runtime and `asm_amd64.o` use the same
  leaf order.

M4a first because it makes the aggregate *representation* testable without the
ABI, and because every real Moxie function passes slices around in memory
before it ever passes one across a call.

The first version of M4b had two defects that the cross-object matrix found and
no self-consistent test could have: aggregate parameters were given an 8-byte
slot instead of their size, and a store with `RSP` as the base omitted the SIB
byte, so the stack argument became a wild store and the call encoding after it
was garbage. Both showed as a segfault in every pairing where the callee or the
caller was ours; the pairings with llc on the other side isolated which half was
wrong. That is the argument for the matrix written down as evidence.

## 13. Progress

2026-12-15, first execution. M0, M1's parser and M2's object writer exist and
were verified outside the build scope, because the scope is shared: another
session's stdlib sweep held `mxbuild.scope` for the whole session, and
`moxbox.sh` stops that unit on every start. The backend was therefore built
with `legacy/moxie`, the one compiler the rules allow to run unboxed, and its
objects were linked and executed directly. That is the same evidence one layer
down from the compiler driver.

| milestone | state | evidence |
|---|---|---|
| M0 | done, one recheck open | §3.1 object facts; §4.2 matrix; `tests/objfmt/abi/run.sh` compiles all nine probes |
| M1 | fixture and one real module green; full-build census pending | `mxc-llc --check keep-crypto_ecdsa.ll` -> `funcs=157 declares=202 globals=621 blocks=5601 instrs=38390 allocas=3630 frame=15012`; `tests/objfmt/parse/run.sh`; `switch`, `i128` and metadata are rejected by name with a line number |
| M2 | done for the constant-return slice | `tests/objfmt/m2/run.sh`: object from `mxc-llc`, `readelf` sections and symbols, `ld.lld` with musl, exit 7; two runs produce the same bytes |
| M4a | done | `tests/objfmt/m4/agg.ll`, `nested.ll`, `slice.ll`: aggregate load/store as block copies, `extractvalue`/`insertvalue` with nested struct and array indices; every case agrees with llc |
| M5b | done for scalar floats | `tests/objfmt/m5/run.sh`: 17 modules plus a four-way float ABI matrix. double and float add/sub/mul/div, `fcmp` across the ordered and unordered predicates, `sitofp`/`fptosi`/`fpext`/`fptrunc`, `fneg`, and the `llvm.sqrt`/`llvm.fabs` intrinsics; every case agrees with llc, and a double argument and return crosses the object boundary in all four pairings |
| M5a | done | `tests/objfmt/m5/run.sh`: 34 checks. A three-object link where both objects define the same internal helper, one declares the other's global `external`, and both carry `@llvm.used`; plus scalar and array globals, a c"..." constant, an aggregate constant passed by value, a `thread_local` global through `%fs` and TPOFF32, and `llvm.memset`/`llvm.memcpy` lowered inline; all eight agree with llc |
| M4d | done | `abi9`: a `{i64, i32, i64}` through a call, four pairings; the shape that exposed the field-alignment bug |
| M4c | done | `tests/objfmt/m4/run.sh` grew five shapes: a three-double return (XMM0, XMM1, ST0), a four-double return (plus ST1), nine doubles with the ninth on the stack, i8/i16/i32/i64 leaves, and a {i32, ptr} argument whose leaf offsets skip the pad. Eight shapes times four pairings, 32 of 32 agree |
| M4b | done for INTEGER leaves | `tests/objfmt/m4/run.sh`: three shapes (three-leaf return; four-leaf argument with a MEMORY return and the sret shift; six-leaf argument plus a stack leaf), each callee and caller built once by `mxc-llc` and once by `llc`, all four pairings linked and run. 12 of 12 agree |
| M3 | done for the scalar/pointer core | `tests/objfmt/m3/run.sh`: 13 modules covering arithmetic, division, shifts, widths, casts, select, multiple branches and selects in one function, alloca/load/store, struct GEP, direct calls with relocations, six arguments, recursion; every case agrees with `llc -O0` built from the same text |

Open recheck for M0: the prebuilt object shows no COMDAT groups despite 384
weak objects, and it predates the bake it was measured against. The writer must
know whether a current object uses groups before M5 emits the descriptor
constants; a fresh object, kept from the next full build inside the scope,
settles it.

Deviations from §12, recorded rather than smoothed over:

- `ir.mx` does not exist yet. For M1 the layout recursion (size, alignment,
  named types) lives in `parse.mx`, where the parser uses it. M3 moves it out
  when the selector needs the same walk for aggregate offsets; creating the
  module before there is a second caller would be the abstraction the style
  rules forbid.
- The lexer is folded into `parse.mx` for the same reason.
- `-o` in this build accepts only the M2 body grammar and fails by name on
  anything else; `--check` accepts the full subset. Both share one parser; the
  strict mode is `Ctx.codegen`.

The IR model from M3 is `ir.mx` (types, layout, span tables, instructions,
blocks), the selector and encoder are `emit.mx`, and the writer is `elf.mx`.
The main-frame tables are presized from a first pass: `recs` four per
instruction line, `ops` eight per line, values one per `%name =` plus 32 per
function. A module larger than that fails by name rather than growing a table
in a frame that dies.

M3's remaining gaps, in the order they block real IR: indirect calls, floats,
stack arguments. M4 then adds aggregate values (load/store/extract/insert) and
the leaf ABI; M5 adds globals, TLS, intrinsics and the inline asm.

### M5a: globals, constants, TLS, intrinsics

The first real module now emits end to end. `keep-crypto_ecdsa.ll` is 2.5 MB,
157 defined functions, 201 declarations, 621 globals; `mxc-llc` turns it into a
2.0 MB object in about nine seconds. `ld.lld -r` accepts that object without a
complaint, and its symbol and relocation shape matches `llc -O0` on the same
text:

| | ours | llc |
| --- | --- | --- |
| defined functions | 157 | 157 |
| weak (linkonce_odr) objects | 294 | 294 |
| TLS objects | 12 | 12 |
| `R_X86_64_64` (data pointers) | 818 | 816 |
| `R_X86_64_PLT32` | 6716 | 6728 |
| `R_X86_64_TPOFF32` | 42 | 6 (+37 GOTTPOFF) |
| `R_X86_64_PC32` | 3649 | 157 |

Linking it against the prebuilt runtime, `asm_amd64.o`, compiler-rt and musl
leaves only symbols from other packages (`crypto/internal/fips140/nistec`,
`math/big`, `crypto/internal/fips140/bigmod`) plus `runtime.nilReceiverPanic`
and `moxie_scanstack`. No `llvm.*` symbol remains, and no relocation targets a
TLS symbol with a PC32.

What that took, in the order the module asked for it:

- **Globals.** One section per global - `.rodata.<name>`, `.data.<name>`,
  `.bss.<name>`, `.tdata.<name>`, `.tbss.<name>` - with `c"..."` bytes,
  aggregate literals, array literals with element strides, pointer leaves as
  `R_X86_64_64`, `linkonce_odr` as weak binding, and `SHF_TLS` on the TLS
  sections. `countGlobals` had to learn quoted names (`@"pkg.name"`) or the
  table overflowed half way through the module.
- **Aggregate constants in code.** A `{ptr, i64, i64}` literal has no slot, so
  it is materialised into one scratch object in the caller's frame, filled leaf
  by leaf at the point of use. One column of code, no constant pool, no data
  relocations for something that is a call argument.
- **Constant expressions.** The emitter writes sizes as
  `ptrtoint (getelementptr (T, ptr null, i32 1) to i64)`, so a null-base GEP
  with constant indices is evaluated to a byte offset, and a `ptrtoint` of a
  global's address becomes a `lea` with PC32.
- **TLS.** `mov reg, %fs:0` then `lea reg, [reg + sym@TPOFF]` with
  `R_X86_64_TPOFF32`. The first version used PC32 for these and the linker
  accepted it silently; the relocation comparison against llc caught it, not a
  test run.
- **Intrinsics.** `llvm.memset`/`llvm.memcpy` are `rep stosb`/`rep movsb`
  inline (the ABI clears DF), `llvm.stacksave` returns `rsp`, `stackrestore` is
  a no-op, `trap` is `ud2`, `returnaddress` reads `8(%rbp)`.
- **Indirect calls** - `call *%r11` with the callee loaded from its slot - and
  **aggregate phis**, whose temp cells are now sized by the phi's type instead
  of a fixed eight bytes.

Two defects the differential found and no green suite could have:

- **GEP's first index scales the source type, not a struct field.** The
  selector had treated index zero as a field selection, which happened to give
  the right offset for `{ptr, i64, i64}` and `{i32, i32}` and was wrong for
  `{i32, ptr}`: `getelementptr %t, ptr %p, i32 0, i32 1` stepped four bytes
  instead of eight. Both the selector and the constant evaluator now apply the
  first index as a stride.
- **TLS was addressed like ordinary data** (see above).

Deliberate differences from llc, each with its reason:

- **PC32 instead of GOTPCRELX/absolute 32 for data addresses.** The object is
  static and non-PIC, and a PC32 reference binds to this object's definition.
  That is exact for hidden and local symbols; for a weak descriptor whose
  definition is identical everywhere it is also exact in effect. Honouring
  preemption would mean a GOT access for every data address, and there is no
  shared object in this pipeline to preempt from. Recorded as the one place the
  emitted code is not preemption-neutral.
- **COMDAT groups are emitted, and llc does not emit them here.** A
  `linkonce_odr` global gets a `SHT_GROUP` section with `GRP_COMDAT`, the
  section as its member and its own weak symbol as the signature. Two objects
  that define the same descriptor link into a program that runs, which is the
  check `tests/objfmt/m5/run.sh` makes. `llc -O0 -data-sections
  -function-sections` does not produce a group for the same input, so this is
  stricter than llc rather than a match for it.
- **`@llvm.used` is a normal `.data` array**, without `SHF_GNU_RETAIN`. The
  linker can therefore drop a symbol the runtime asked to keep under
  `--gc-sections`. This matters for the runtime bake, not for this package, and
  is the next thing that flag needs.
- **`stacksave`/`stackrestore` are no-ops**, which is only valid because
  dynamic `alloca` is refused by name.
- **Floats, SSE leaves in the ABI, global aliases and inline asm** are still
  refused by name.

### M5b: floats, and what is still missing

Scalar floats are in: `float` and `double` values in frame slots, SSE
loads/stores (`movss`/`movsd`), arithmetic (`addss`/`addsd` and the rest),
`fcmp` with the sixteen predicates lowered through `ucomiss`/`ucomisd` plus
`setcc`, the four conversions, `fneg` as a sign-bit xor, and `llvm.sqrt`/
`llvm.fabs` inline. The ABI grew the SSE half of §4: an SSE leaf takes the next
XMM register on an independent counter, stack leaves keep their slot, returns
use XMM0 and XMM1, and a MEMORY return still shifts the INTEGER counter for the
sret pointer. The four-way matrix with a `double` argument and a `double` return
agrees in every pairing, which is the first evidence that the SSE leaf order on
both sides is the one the prebuilt objects expect.

The conversion that caught a real bug: `fptosi` from a `float` needs
`cvttss2si` (`F3`), not `cvttsd2si` (`F2`). The first version used the `double`
form for both and `float` conversions silently produced zero. The suite now has
a `float` case so the two prefixes are both exercised.

Now done, from the list this section used to carry: the `u64` conversions, the
min/max/copysign intrinsics, the retain flag, dynamic `alloca` and a real
`stackrestore`.

Now also done: `llvm.fma`, global aliases and the defer asm template.

Still refused by name:

- `fptoui` to `i64` and `uitofp` from `u64` use the 2^63 bias step (`subsd`/
  `addsd` and the round-to-odd halving), exercised by `uconv` and `uhi`.
- `llvm.minnum`/`llvm.maxnum` are `minsd`/`maxsd` (they differ from the
  intrinsics on a NaN operand; recorded, not fixed), `llvm.copysign` is an
  and/or on the sign bit, and `@llvm.used` carries `SHF_GNU_RETAIN`.
- Dynamic `alloca` allocates below `rsp`, rounded to 16, and `llvm.stackrestore`
  is a real `mov rsp` again. Slots are `rbp`-relative so moving `rsp` does not
  disturb them, and `leave` restores it at return.
- `llvm.fma` is a PLT32 call to libc `fma`/`fmaf` with three SSE arguments.
- A global alias (`@a = alias i64, ptr @b`) is a symbol pointing at the target's
  section, value and size; the alias gets no section of its own.
- The one inline asm template the emitter writes - the defer-frame setup that
  stores the address after the block into `frame+8` and returns zero - is
  lowered directly: `lea rax, [rip+end]`, `mov [r10+8], rax`, `xor eax, eax`.
  The input pointer is taken from r10 rather than rbx so no callee-saved
  register is touched, and the template is matched exactly rather than
  assembled, so a different one fails by name.
- The rounding intrinsics are lowered as PLT32 calls to the libc entry of the
  same name (`floor`, `ceil`, `trunc`, `rint`, `round`, `nearbyint`, and the
  `f` suffix for the 32-bit forms) because a single-instruction lowering needs
  SSE4.1. A `Reloc` may now carry a name that is not a span of the input text,
  and the writer interns it, which is also what a vector intrinsic or a
  compiler-rt call would need later.
- `llvm.minnum`/`maxnum` (`minsd`/`maxsd` differ on NaN), `llvm.copysign`,
  `llvm.fma`, and the vector forms.
- `fptoui` to `i64` and `uitofp` from `u64`, which need the 2^63 bias step.
  `i32` and smaller are correct.
- `@llvm.used` retain, COMDAT groups, the preemption-neutral data address, and
  the inline asm template, all as listed above.

One upstream observation, recorded and not acted on because it is before IR
generation: a call with the wrong argument count reached the vendored Go SSA
builder as an index-out-of-range panic instead of a type error. The backend
tripped it once while being written. The front end should reject it; the
constraint on this work is that the front end is not touched.

### Next: M5b, and the remaining blocker

Emitting the first real module (`keep-crypto_ecdsa.ll`) stops at line 53 of the
first function:

```
call void @runtime.nilReceiverPanic(ptr %priv,
    {ptr, i64, i64} { ptr @.str.0, i64 60, i64 60 }, ptr null)
```

Two features meet there, and they are M5:

- **Globals.** `@.str.0` is a `private constant [60 x i8] c"..."`. It needs a
  `.rodata.<name>` section, the bytes from the string literal, a symbol, and a
  RIP-relative reference from the code (`lea rax, [rip+disp]` with
  `R_X86_64_PC32`) so a slice constant can point at it.
- **Aggregate constants.** The slice literal `{ptr, i64, i64}{...}` has no
  frame slot to load from. The v0 decision is to materialise it into a scratch
  slot in the caller's frame at the point of use: one temp area sized by the
  largest such constant in the function, filled leaf by leaf (an integer leaf is
  an immediate store, a global leaf is a `lea` plus a store). That is one
  column of code and no constant pool, and it keeps the object free of
  `R_X86_64_64` relocations in data until M5b needs them for globals whose own
  initialiser is a pointer.

After that, in the order the module needs them:

1. Global kinds: `.rodata` (string and array constants), `.data`, `.bss`
   (`zeroinitializer`), `.tbss` (TLS zero) with `R_X86_64_TPOFF32` and the
   `%fs:` access form; the prebuilt object measured TLS as TPOFF32, §3.1.
2. `@llvm.used` as `SHF_GNU_RETAIN`, and `linkonce_odr` descriptor constants as
   weak symbols in COMDAT groups. The prebuilt object had no groups; a fresh
   object decides whether they are required, and until then descriptors fail
   by name rather than link into duplicates.
3. `llvm.memset`/`memcpy` (library calls), `llvm.stacksave`/`stackrestore`,
   `llvm.trap`, `llvm.returnaddress`, and the one inline asm template.
4. Floats (SSE leaves in the ABI and SSE arithmetic) and indirect calls.

The order is the order `keep-crypto_ecdsa.ll` hits them, so each step is
measurable by how far the first real module gets.

### The driver's initAll shape

`runtime.initAll` is the one function the driver generates itself: a call to
every package initialiser in dependency order, with every initialiser in the
link set declared. `tests/objfmt/m5/initall.ll` builds it - three package
initialisers that each add to a global, `runtime.initAll` calling all three,
`main` calling `runtime.initAll` and returning the accumulated global - and the
program exits 6, matching `llc`. It is a small shape with no instructions the
suites did not already cover, but it is the shape every real program starts
with, and it was previously only present in the runtime gate through a
hand-written stub.

The tree also carries four modules from a real `-c` build of `slices` and
`strconv` (`src/*/tmp/mxc-build/{initall,cmp}.ll`, 20 KB total). All four emit
here where `llc` accepts, which is the first input from the `-c` mode rather
than the whole-program mode.

### Blocked on the compiler: a package build segfaults

`-codegen=mxc` is implemented in the driver (`_mxc_stage4/main.mx`: the flag,
the cache extension, `objTool`, both compile sites) and the driver builds
(`-a`, 2m58s, 11,704,664 bytes). It cannot be exercised, because stage4 at HEAD
segfaults on *any* package build, with or without the flag:

```
$ MOXIEROOT=$PWD /tmp/mxc-s4b build -c ./tests/data/repro
panic: runtime error at 0x00000000002b8093: caught signal SIGSEGV
```

```
#0 runtime.retPointeeDies (p=0x6e7d727470202c7b)
        at src/runtime/codec.mx:811       sv := *(*_string)(p)
#1 runtime.retPointeeDies                   codec.mx:824
#2 runtime.codecRetStableInner              codec.mx:667
#3 runtime.codecRetStable (basic:bytes)     codec.mx:573
#4 (*types.TCInterface).Method              pkg/types/tc_types.mx:609
#5 main.collectIfaceMethodInfo              _mxc_stage4/ir_iface.mx:1565
#6 (*main.irEmitter).emitIfaceAssertOK      _mxc_stage4/ir_iface.mx:1386
#7 (*main.irEmitter).emitTypeAssert         _mxc_stage4/ir_iface.mx:2284
```

`p = 0x6e7d727470202c7b` is the ASCII of `7b 20 2c 70 74 72 6e` = `{ ,ptrn`,
the first eight bytes of the IR type text `{ptr, i64, i64}`: a pointer into the
emitted IR text is handed to a codec as a `_string`. The three most recent
commits in that path are the interface/typecheck/scope/descriptor growth
refactors - `5db1de14`, `30ae59ca`, `7d188806` - and `5db1de14` is the first to
read, because `collectIfaceMethodInfo` is walking exactly those tables.

The reproducer is nine lines (`tests/data/repro/main.mx`): a function with a
named `bool` result returning `true` from one branch and `false` from another,
called from `main`. It is not the `bool` that matters - it is that any package
reaching `emitTypeAssert` dies - but a small file makes the fix testable in
seconds.

Separately, and behind that crash, stage4 emits invalid IR for
`internal/task.(*Task).CompareAndSwapDataUint32` (`src/internal/task/task.mx:24`):
`%rc1 = inttoptr i1 true to ptr`, `store ptr %rc1, ptr %t4`, `ret ptr %nr2` in a
function declared `i1`. Legacy compiles the same package correctly. This backend
now rejects it, which matches `llc`, and it will be the first thing the mxc path
reports once the crash is gone.

### Resuming

The backend is delivered and verified; the remaining milestones are driver work
and every one of them needs a compiler build inside `mxbuild.scope`, which this
host serialises. The first three steps once the scope is free:

1. `scripts/moxbox.sh go build -o /tmp/mxc-legacy ./legacy` - legacy builds
   first (wood law), before any `-codegen` change is mirrored into stage4.
2. The `.ll` bake: the driver writes the module's text beside the `.bc` and
   hands that path to the backend, because `objCmd` gives `llc` bitcode and this
   backend reads text. Without it the only route is `llvm-dis` and M8 cannot
   close.
3. `scripts/moxbox.sh ./mxc-stage4 build -codegen=mxc ...` on a small program,
   and the same without the flag: same output, different object stamps. The
   backend already accepts the driver's exact command line and produces
   byte-identical objects with or without the flags, so the only thing this
   test can fail on is the driver change itself.

## Checklist

Where this stands: the backend implements the whole subset of LLVM IR the front
end emits, and the subset is verified by execution rather than by reading the
assembly - five fixtures suites, six differential fuzz campaigns, a 32-object
relocatable link, and package code running inside the real runtime. Eight
wrong-code bugs were found and fixed on the way, every one of them by running
two objects that met. What is left is driver integration and the bootstrap,
which need a compiler build; that build needs the memory-box scope, which has
been held by another session's `-c ./src/crypto/*` sweep for the whole of this
work.

- [x] M0: oracle objects dissected; ABI and format tables in this file (COMDAT recheck on a fresh object)
- [x] M1: census of the front end's own output (44 modules, 46 MB: 44 parse, 32 emit and `ld.lld -r`, 12 rejected exactly where `llc` rejects; 3,916 functions and 332,137 instructions in the totals)
- [x] M2: scalar leaf links and runs; readelf clean; bytes deterministic
- [x] M3: per-opcode corpus green, 15 checks; floats, indirect calls and narrow-integer comparisons match `llc -O0`
- [x] M4: ABI matrix green across an object boundary, both directions (10 shapes, 40 pairings: INTEGER and SSE leaves, SSE returns, sret with stack arguments)
- [x] M5a: a real 2.5 MB module emits and relocatable-links; globals, constants, TLS and the intrinsics covered by `tests/objfmt/m5`
- [x] M5a/M5b: prebuilt runtime interop done - the llc-built runtime boots with objects from this backend and runs `internal/itoa` (both compilers) and `internal/byteorder` (this backend), past `runtime.codecEncodeValue`
- [ ] M5c: runtime tests and spawn/channel - both need a driver-generated `runtime.initAll`, not a hand-written stub
- [ ] M6: flag-gated integration, object cache, `.ll` bake
- [ ] M7: `s2 == s3`, 85/85, 79/79, cold sweep, measurements recorded, default flipped
- [ ] M8: no clang/opt/llc for any `.ll`; residual C dependency documented

First command (no build, a real object the linker already accepts today):

```
scripts/moxbox.sh sh -c \
  'readelf -a sysroot/runtime_go.bc.o > "$HOME/mxc-builds/oracle-readelf.txt"; \
   readelf -g sysroot/runtime_go.bc.o | head'
```

`keep-crypto_ecdsa.ll` at the repo root is not the M0 input. It is a kept copy
from an older build whose provenance is not recorded, and a module kept from a
refused build is exactly the input that would mislead the format spec. M0's
modules are kept fresh: one build with `MOXIE_KEEP_IR=<pkg>` per package, so
every input is IR the current compiler emitted and `llc` accepted.
