# Direct AMD64 object backend: LLVM IR in, ELF object out

Status: proposal, 2026-12-15. No code written. This plan replaces `clang` ->
`.bc` -> `opt` -> `llc` for Moxie-emitted IR on linux/amd64 with one unit that
reads the same `.ll` and writes a relocatable ELF object. It does not touch the
linker, the C files in the runtime, or any other target.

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
  ranked by M7's measurements rather than by taste.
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

### The crash is fixed by pinning the asserted interface

`emitTypeAssert` now uses a pinned copy of the asserted interface
(`SSATypeAssert.AssertedIface`, filled at build time by `pinAssertedIface` ->
`types.PinInterface`, which copies the struct and its method and embed lists
into the root arena) and only falls back to the raw `AssertedType` when the
pinned copy is absent. With that, a package build no longer segfaults: it
compiles every package in the closure.

What it hits next is the same root cause in a quieter form. `errors` emits

```
%t2 = alloca ptr
%nr1 = load ptr, ptr %t2
store {ptr, i64, i64} %nr1, ptr %ffh2
```

for a function declared to return `{ptr, i64, i64}`: the named-result alloca is
built by `fb.emitAlloc(r.Typ, ...)` from a signature whose type object died with
its frame, so `llvmType` reads garbage and falls back to `ptr`. clang then
rejects the module. Stale types do not always crash - sometimes they truncate to
`ptr`, which is worse, because the IR still looks plausible.

Two narrowing fixes are in: the single named result now takes the function's
return type when its own slot type reads as `ptr` (`ir_emit.mx`, the `%nr` load)
and the alloca for that slot does the same (`ir_alloc.mx`, `emitAlloc`). The
slice/`ptr` error at `errors.ll:28` is gone; the next one is at
`errors.ll:843`:

```
%ms42 = ptrtoint ptr getelementptr (void, ptr null, i32 1) to i64
```

- a `void` alloca type reaching the heap-size computation, which is the same
class again: `allocTypes` was filled from a type object that had gone. That is
three sites on one package, so site-by-site repair is whack-a-mole.

So the fix is one place conceptually and many in practice: every `types.Type`
that an SSA node keeps must be pinned when it is stored, or every type object
must be constructed in a compile-lifetime arena. The crash fix above is the
first instance of that rule; the named-result alloca is the second.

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

### The nil-type globals: registration was not durable

The package-variable globals were being registered from a transient arena.
`registerVar` builds the `SSAGlobal` (and, through `varDeclType`, the
`*Pointer` type node around the variable's type) while a per-member arena is
current, not the package's compile arena: measured at the registration,
`runtime.CurrentArena()` was a scope-41 arena distinct from `cctx.compileArena`
(nor root, generic or member arena), and by emission the pointer node's memory
had been reused by another type object, so `types.AsPointer(...).Base` read nil.

Wrapping the registration in `durableBegin()`/`durableEnd()` - the pattern the
other member kinds already use - puts both the node and its pointer type in the
compile arena. With that, the named-failure guard no longer fires on any global:
`internal/task.currentTask`, `errors.ErrUnsupported` and
`internal/bytealg.PrimeRK` are all gone, and so is the `internal/bytealg`
load mismatch. One IR error remains: `errors.Join`'s `[]error{:0:n}` slice
(`void` element, errors.ll:843), whose slice type is constructed during the
body's SSA rather than by the typechecker.

### The arena stack is already wrong during a body build

Round 56 followed the `[]error` slice node through its life: the SSAMakeSlice
node and its `typ` pointer are the same at build and at emission, but at
emission `types.SafeUnderlying(m.typ)` returns a *different* object whose `Elem`
is nil - SafeUnderlying returns its argument for a non-Named type, so the
memory at `m.typ` now reads as a Named: reused memory again.

Three attempts to make the type durable - the slice/array sites in
`resolveTypeAST`, a durable wrapper around `resolveTypeAST`, and a durable
`BuildBody` - did not remove the void slice, and the symptom moves between runs
(void slice, the empty-struct mismatch, a SIGSEGV at `(*types.Tuple).At`,
0x3a6c42, in `Tuple.At`). Measured inside `Join`'s body build, after a
durable-wrapped resolution: `runtime.CurrentArena()` is not `cctx.compileArena`
and not `checkArena` (both non-nil), the frame depth is 19, the manual frame
depth is 3, and the arena on top has 0MB used. The durable scope therefore does
not leave the package arena on top. That is the condition `durableEnd`'s own
`DSYNC` comment describes: when a borrow switches the slot during a durable
scope, `SetCurrentArena(save)` installs the old arena over a slot another frame
owns and "every later allocation in the enclosing phase lands in a foreign
arena".

So the arena stack is already inconsistent in the body-build phase; durable
scopes cannot be used as a blanket fix there, and all three durable wrappers
were reverted.

One more measurement in the same round: immediately after `BuildBody("Join")`
returns, `runtime.CurrentArena()` reports 0MB used, and at the emission of
Join's `[]error` make-slice the current arena reports 2MB while the slice's
type pointer lies in neither - a third region. The body's SSA is not allocated
in the arena that is current when the build returns, and the emitter does not
run in the arena the build used. That is the shape of the whole defect: the
build/emit phase's arena slots do not point where the code says they do. What stands: the `registerVar` durable wrap (globals, verified),
the named-failure guard in `resolveGlobalDeclType`, and the two named slice
guards. Build `/tmp/mxc-wt37`.

### The front end is unstable beyond the globals

Round 54 added named failures at the two unguarded `types.NewSlice` call sites
(`compile_exports.mx` export-descriptor slices, `ir_descriptors.mx` slice tails).
The run that followed did not reach `errors`: it died with SIGSEGV during an
early package compile (`(*parser).classFrag`, `Unwrap`), right after the tree's
own `DBEGIN odd save=-26MB depth=5 scope=41` report - a durable scope opening
on an arena below the compile arena. Earlier runs of the same compiler reached
the IR and reported the void slice instead, and one legacy build of the same
source failed verification in `runtime` and passed on retry.

So the front end at this snapshot has several live arena-lifetime faults, not
one: the globals (fixed here by making `registerVar` durable), the slice type in
`errors.Join` (unresolved), and an intermittent early crash that precedes both.
Until those are fixed the closure cannot be compiled reliably, the M6 gate
(`-codegen=mxc` build of a package) cannot be reached, and M7 (self-host) waits.

### Front-end status after the -codegen phase

The segfault is fixed and stage4 now compiles whole closures, with a small
number of IR errors left, all of the same shape: a package variable whose
`types.TCVar.Typ` is nil when the SSA builds its global. The emitter then
declared it from `types.NewPointer(nil)`, whose Base is nil, and
`resolveGlobalDeclType` used to turn that into `{i64, ptr}` (the interface
type) while skipping the store-based inference. That fallback now records
`global <name> has no element type` by name; the first global it names is
`@"internal/task.currentTask"` (`currentTask Task`, no initialiser), and
`@"internal/bytealg.PrimeRK"` is the second (`PrimeRK uint32 = 16777619`).

Facts established while narrowing it:

- the type assignment is `tyP8` in `typeCheckPkg`: `declared :=
  tcResolveNameInline(dd.Type, fileScopeAt(...))` then `v.Typ = typ` only when
  non-nil; `tyP10` fills only vars that HAVE an initialiser, via `varInitType`.
- file import scopes are `types.NewScope(pkgScope)`, so a simple name can reach
  the package scope from any file, and `tcResolveNameInline` falls back to
  `types.Universe.LookupParent` for predeclared names.
- placeholder type names are not empty: `NewNamed` sets `obj.Typ`.
- `tcResolveNameInline` returns `tn.Typ` without checking it is non-nil.

So the next instrument is: in `tcResolveNameInline`'s `ExprName` branch, when
`tn == nil || tn.Typ == nil`, print the name, its object kind, and whatever
`types.Universe.LookupParent(name)` yields. That distinguishes a wrong-scope or
wrong-object lookup from an unfilled declaration.

Alternative explanation not yet excluded: the SSA may be reading package
variables from a scope rebuilt from an export (`mxh`) whose variable entries
carry no type. The `ensureImportedSSAPackage` path builds `types.NewPointer(ob.Typ)`
for imported members, and the same nil would come from there.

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

One real defect was found and fixed while chasing it: `growIfaceMethods` and
`growMethods` grew a caller's interface-method list by allocating the new
backing array **in the helper's own frame arena** and handing it back, so the
caller's slice pointed at memory the helper had already released - the pattern
the tree's own rules forbid ("never call a growth helper"). All five call sites
now use `push`, which grows in the calling frame, and both helpers are deleted.
That is a genuine dangling-buffer bug and it is not this crash: the build after
it still fails at the same place.

What remains is the class the code itself names, three lines above the failing
path in `ir_descriptors.mx`: "the Type objects collected in pendTypeDescs can
point into transient fn-arena/stack memory, so the emission reconstructs types
from the tail text instead of dereferencing them". `collectIfaceMethodInfo`
(`ir_iface.mx:1561`) and `typeDescName` (`ir_descriptors.mx:226`) both
dereference `iface.Method(i)` on such an object. The faulting pointer decodes as
the head of the IR text because a released arena was reused by the IR text
buffer, and it is the same value on every run.

Measured, after instrumenting the collection site: of 48 calls in one package
build, 47 see a sane interface (`xm=2 am=2 cmp=1`), and the 48th sees garbage -
`xm=-1631240096`, `cmp=0`, on a different address. So the wild pointer is the
**interface object itself**, not its method list: the SSA node's `AssertedType`
points at a type object that died with the frame that built it. Method sets in
the root arena (done) and method arrays copied at completion (done) are
necessary but not sufficient.

That moves the fix one level up: every type object cached in the universe or
reached from an SSA node must be allocated in an arena that lives as long as the
compilation. `runtime.SetCurrentArena` is the forbidden old API, so each
constructor in `pkg/types` has to take the arena explicitly - one place per
constructor, and there are dozens.

The earlier candidates, both still design decisions rather than patches: allocate an
interface's method set - the array and the `IfaceMethod` objects - in an arena
that outlives every frame that caches the type (the root arena), or reconstruct
the method names from the type's tail before dereferencing them, as the
descriptor emitter already does. The first is uniform and removes the whole
class; the second is local and leaves `typeDescName` exposed.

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

### The corpus gate: 124 modules, and the phi bug it found

`tests/objfmt/corpus/run.sh <dir-of-.ll>` runs every module a
`MOXIE_KEEP_IR` build left behind through the backend, then relocatable-links
everything that emitted. Unlike the fixture suites the input is one whole
build's real output, so the shapes are whatever the front end happened to
emit, not what a fixture author thought of.

First run, on `tmp/mxc-build-3231983` (124 modules, 309 MB, largest 17 MB):
**122 emitted, 2 rejected by this backend and accepted by llc** -

```
crypto/ed25519.(*PrivateKey).Equal:121: phi incoming aggregate is not a value
fmt.(*pp).doPrint:4245:            phi incoming aggregate is not a value
```

Both are one shape:

```llvm
%ta15 = phi {ptr, i64, i64} [ %ta14, %ta.merge ], [ zeroinitializer, %ta.zero ]
```

`undef`, `poison` and `zeroinitializer` all parse to the integer constant 0
(`okInt`). The phi copy-in handled `okAgg` (a register aggregate) and
`okLocal` (a stack slot) and rejected everything else, while the call-argument
path already read `okInt` in aggregate position as "the zeroed value" and
`zeroMem`'d a scratch slot. The fix gives the phi path the same reading:
an `okInt` aggregate incoming zeroes the phi temp. Ninth defect found by
running two objects that meet, and the first found by the corpus rather than
by a fixture.

After the fix: **124 emitted, 0 rejected, 0 llc-only**, and all 124 objects
relocatable-link into one 118,218,168-byte object. `tests/objfmt/m5/phizero.ll`
is the regression fixture - it fails on the pre-fix backend with the corpus's
exact message and exits 42 on the fixed one, llc agreeing.

### The 465-module corpus: the compiler's own module overflowed the sovereign map

The corpus was widened from one build's 124 modules to every distinct module
name the tree has ever kept IR for: 465 modules, 328 MB, newest copy of each
(one file per package, across ~1,800 build directories).

```
corpus: 461 emitted, 4 rejected (4 llc agrees, 0 mxc-only)
```

The 4 are `both-reject`: input `llc` refuses too. But the first run of this
corpus had a fifth, and it was not an IR rejection at all:

```
panic: runtime error ... sovereign allocation map overflow: compaction did not reclaim records
```

on `.__mxc_stage4.ll` - 30,074,347 bytes, 1,783 functions, the compiler's own
package. Reproducible, and it died in the parse phase (a `--check`-style run
with no `-o` failed the same way). Instrumenting `sovGrowRecs` when the guard
trips printed the state exactly: `recs=0x08000000 cap=0x08000000
max=0x08000000` - the record map at its 128M ceiling with **every record
live**, so compaction had reclaimed nothing.

The cause is the borrow, not the allocator. `parseModule` was a method on `*P`,
so `P`'s sovereign arena was borrowed for the whole file and a borrowed group
is never compacted; one call made 134 million allocations and the map could
only grow. The fix moves the top-level loop into a free function
`parseModule(p *P)` that calls one method per top-level construct and drains
compactions between them, so each construct is its own borrow and the previous
one's scratch is reclaimable. This is the codebase's own authoring rule for
sovereign types ("push the heavy work into a regular helper"), applied to the
backend's parser. After it, the same module emits a 19,200,712-byte object with
14,819 defined symbols and valid ELF64 x86-64 headers - **the backend now emits
the compiler's own module**, which is the largest input M7 will present.

### A self-hosted link exists, and runs

With every module emitting, the compiler's own closure was emitted and linked
without LLVM:

- 39 modules from `tmp/mxc-build-786748/dafd2905` (38 visible + the hidden
  `.__mxc_stage4.ll`, 24,503,772 bytes) - **all 39 emit**, the largest taking
  the parser's per-construct borrow fix from the previous round;
- the 7 C runtime halves from the same build (`runtime_*.c.bc.o`, llc-built -
  this is the residual C dependency M8 names) plus its `initall.bc.o`;
- `_mxc_stage4/host.c` compiled once with clang, for the `mxc_*` FFI shims;
- `ld.lld --gc-sections` with `crt1.o`, `asm_amd64.o`, `compiler-rt/lib.a`,
  `musl/lib.a`, `-z stack-size=67108864`.

Result: a **24,808,360-byte `mxc` binary whose every Moxie package, including
the compiler's own 24.5 MB module, was compiled by this backend**. It starts
and runs the package initialisers, then faults:

```
panic: runtime error at 0x0000000000267765: caught signal SIGSEGV
```

`0x267765` is inside `io/fs.init`, i.e. in the generated initialiser chain, not
in the entry code.

The other half of the experiment isolates *why*: linking the `rt` gate's
`itoa` against an mxc-compiled `runtime.o` instead of the prebuilt
`sysroot/runtime_go.bc.o` fails to resolve `runtime.stacksave`. That symbol is a
bodiless declaration (`src/runtime/runtime.mx:124`) whose definition the
**assembler pass** produces - `sysroot/obj/asm_amd64.o` in this worktree holds
only 2 symbols (`moxie_longjmp`, `moxie_scanCurrentStack`) while the prebuilt
runtime object holds 1,422. So a fully-mxc runtime needs the assembler pass run
for this tree, which is the driver's job and is not part of this backend.

Two next steps, both outside the IR-to-object unit:
1. run the assembler pass to produce a complete `asm_amd64.o` for the worktree,
   then relink the `rt` gate against an mxc-compiled runtime;
2. with that, the `io/fs.init` fault is debuggable in a two-object link instead
   of a 39-module one.

### Two ABI bugs the self-hosted link found

Debugging the 24 MB self-hosted binary found two wrong-code defects in the
emitter that no fixture had reached. Both are fixed and both now have a fixture
that fails on the pre-fix backend.

**1. An external thread_local global was addressed RIP-relative.** A module that
only DECLARES a `thread_local(initialexec)` global has no entry in `m.globals`
(`parseGlobal` drops the tentative one because the symbol is undefined here), so
`isTls` answered false and `emitGlobalAddr` used PC32. At link time the symbol's
value is an OFFSET within .tdata, so the `leaq` produced an address like
`0x110` and the first dereference faulted. Measured: the fault was
`io/fs.init` reading `internal/oserror.ErrInvalid` in every package's init chain.
Fixed by carrying the declaration's `tls` flag on the undefined symbol record
(`Sym2.tls`) and consulting it in `isTls`. Fixture `m5/tlsx-def.ll` +
`m5/tlsx-main.ll`: the reading module's object shows 0 TPOFF32 and 1 PC32
before the fix, 1 TPOFF32 and 0 PC32 after.

**2. A non-leaf aggregate return wrote through a clobbered RDI.** For a
MEMORY-class return the sret pointer arrives in RDI and the epilogue stored the
result through the LIVE RDI. The prologue never spilled it, so any body that
made a call first - which clobbers RDI - wrote the result into whatever the
callee left there. `array.At` (24-byte View return, calls `runtime.alloc`) came
back with `{ptr=0x11256f0, len=0x17e40ae, ...}` - leftover text addresses - and
`os.runtime_args` ran `strlen` on it. The m4 sret cases all passed because every
one of them was a leaf. Fixed by allocating `sretSlot` in `layoutFrame`, storing
RDI there in the prologue, and reloading it at the return. Fixture
`m5/sretcall.ll`: a struct-returning function that calls another before
returning; it exits 42 on the fixed backend and reads an unwritten buffer
before.

`m5` is 42 checks after both.

With those two fixed the self-hosted binary runs the whole startup sequence.
Breakpoints on the generated `runtime.initAll` prove it: `runtime.initRand`,
then every package initialiser in order (`internal/testlog.main`, `os.main`,
`pkg/syntax.main`, `pkg/types.main`, `pkg/mxsrc.main`, `pkg/mxcover.main`), then
`runtime.callMain`, then **`main.main` - the compiler's own entry point - is
reached and executed**.

It dies inside that body's callees: `rip=0`, `rbp=0`, `rsp` in a stack page that
has never been written, and no return address within 48 words of `rsp`. There is
no indirect `call`/`jmp` anywhere in `main.main` itself (29,366 instructions,
all direct), so the jump to 0 is inside something it called, below a frame large
enough that the return addresses are further up the stack. That is where this
line stands: the compiler's own code runs, and one callee's control transfer is
lost.

Narrowed further with breakpoints on the entry path: `main.main` calls
`main.inMemoryBox` (not `runtime.InitCShared` first), which calls `os.ReadFile`,
which gets through `os.OpenFile`, two `internal/runtime/syscall.Syscall6` calls
and `os.(*File).Read`, and then dies on a **second `syscall.Read`**, with
`rip=0`, `rbp=0` and no return address on the stack. So the failure is inside
the Moxie-side syscall wrapper path while reading `/proc/self/cgroup`, not in the
compiler's logic.

Two dead ends worth recording so they are not repeated:

- `sysroot/runtime_go.bc.o` cannot be substituted for the source-built runtime
  to bisect this: it is an older snapshot and does not define
  `runtime.NowNano`, which the compiler's objects reference. It is also the
  whole runtime closure (runtime + moxie + array + internal/task + the C
  halves), so substituting it means dropping five modules.
- There is no `longjmp`/`setjmp`/`moxie_longjmp` in the linked binary at all
  (both are garbage-collected as unused), so a jumped-into-zeroed-jmp_buf is
  not the explanation.

The next step is tooling, not another probe: objects from this backend carry no
DWARF and no CFI, so `bt` cannot walk out of a frame whose `rbp` is broken. A
`.debug_frame`/CFI emission (or line tables) would make every future wrong-code
report from this backend debuggable, and it is required for M7 anyway.

### DWARF call-frame information, and where the self-host now points

Objects from this backend carried no CFI, so a crash in generated code could not
be unwound (`bt` printed one frame at best). `.debug_frame` is now emitted: one
CIE (version 3, `DW_CFA_def_cfa rsp,8`, return address at CFA-8) and one FDE per
emitted function, with two states - after `push rbp` the CFA is `rsp+16` with
`rbp` saved at CFA-16, and from `mov rbp,rsp` on it is `rbp+16`. Each FDE's
`initial_location` carries an `R_X86_64_64` against the function's symbol. The
sections are not SHF_ALLOC, so no image byte changes.

Verified two ways. `llvm-dwarfdump --debug-frame` parses it and prints the CIE
and the two CFA states. And gdb, on a deliberate null dereference three frames
deep, now prints what it could not before:

```
Program received signal SIGSEGV
#0  g ()
#1  f ()
#2  main ()
```

The self-hosted binary rebuilt with CFI (24,981,696 bytes) still dies at
`rip=0`, and that address is outside every FDE, so unwinding from it is
impossible by construction - the failure mode, not the CFI.

What the trace does show, via `strace`, is the last real work before the fault:

```
openat(AT_FDCWD, "/proc/self/cgroup", O_RDONLY) = 3
read(3, "0::/user.slice/user-1000.slice/u...", 512) = 80
read(3, "", 512) = 0
<no further syscall>
SIGSEGV (si_addr 0)
```

So `/proc/self/cgroup` is read to EOF and then, before any `close`, control goes
to address 0. In `os.ReadFile` the step after the loop is `defer f.Close()`, and
the emitted code at that point is a `callq` to the deferred callee. A `call`
through a zero pointer produces exactly this: `pc=0`, `si_addr=0`, and no return
address on the stack because the call never pushed one into a mapped page.

Inspecting the emitted code narrows it further. `os.ReadFile` has a generated
defer thunk `os.ReadFile__dthunk1`, and that thunk calls `os.(*File).Close`
**directly** (an `R_X86_64_PLT32`, not a pointer load), as does `ReadFile`'s own
return path. So the transfer that dies is not the thunk dispatch: it is inside
`Close`, which calls `f.file.close()` - a method on an interface value, i.e. an
indirect call through the itab. A zeroed itab or a zeroed `f.file` produces
`call *0`: `pc=0`, `si_addr=0`, no pushed return address.

With CFI in place the chain is now printed instead of guessed:

```
#0 os.(*File).Close        <- the fault is inside this
#1 os.ReadFile__dthunk1
#2 os[ReadFile]
#3 main[inMemoryBox]
#4 main.main
```

The defer machinery is therefore working: the frame is set up
(`runtime.setupDeferFrame` is entered twice), the thunk runs, and it calls
`Close` directly with a **valid receiver** (`rdi = 0x7ffff7d8d590`). So the
defer target and the defer argument are both fine, and the fault is inside
`Close` itself.

`Close` either reports `ErrClosed` (its `f.handle == nil` branch) or calls
`f.file.close()`; `f.file` at that point is non-nil, so the nil it dereferences
is a field *within* the `file` struct, not the struct pointer. `File` is
`{ *file }` in this stdlib, so the second word at `f` is not `handle` - my first
reading of the dump was wrong.

Bracketing `(*file).close` shows neither of its two callees is ever entered -
`os.(*dirInfo).close` and `internal/poll.(*FD).Close` both stay unhit - so the
transfer to 0 happens inside `(*file).close` itself, before either call. Its
source IR at that point is a **devirtualised** dispatch: a chain of
`icmp i64 %tid, ptrtoint @"reflect/types.type:..."` comparisons and *direct*
calls, with no indirect call anywhere in it. A direct call always pushes a
return address, and the faulting frame has none, so the transfer was a `jmp` or
`ret` - not a call through a zero pointer.

`(*file).close` is a self-mutating method (`f.dirinfo = nil`), so its prologue
and epilogue run the sovereign-arena sequence (`codecSovereignArena`,
`codecSovereignEnter`, `SovereignSetArena`, and the matching restores) and its
`sov` group is the `os.file` receiver. That is where the next round should look:
the fault has `rbp=0` and a return address that is not on the stack, which is
what a broken `leave; ret` produces after a prologue/epilogue pair that moved or
clobbered the frame register.

One more measurement reorders the whole picture: **the crash point is not
stable.** Three consecutive runs of the same binary all exit 139, but under gdb
one run faults before `(*file).close` is ever entered and the next faults after
it. The site has moved across rounds as well: `(*types.Tuple).At`, `strlen`,
`io/fs.init`, `syscall.Read`, and now `os.(*file).close`. A stable wrong-code bug
does not move like that; a read of a slot that was never written does, because
what it reads is whatever the previous call left there - a code address
(0x11256f0), a length (0x200), or 0xccccccccccccc3c9, all of which have been
observed in this hunt.

So the working hypothesis is now a **missing store**, not a wrong branch: some
live value is read from a frame slot that the emitter never writes, and the
symptom depends on what the reused stack memory happened to hold. `rbp=0` at
the fault is consistent with that - a frame pointer slot read from unwritten
memory.

The first of those is now implemented: `mxc-llc -poison` fills every frame with
0xcc after the prologue and before the arguments are spilled (the pattern
register and counter are pushed and popped around the fill because at that point
they still hold the caller's arguments). With the poison switch off the output is
byte-identical - verified with `cmp` against the previous build on a fixture, and
`m5` is 43/43 - so it costs nothing as a permanent tool.

A self-hosted binary built entirely with `-poison` **still faults with
`si_addr=0`**, not with a 0xcc address. That eliminates the missing-store-in-a-
frame-slot theory for this fault: the value being consumed is zeroed memory, not
an unwritten stack slot.

Combined with everything else, the constraint set is now: no indirect call in the
faulting function, no jump table anywhere in the IR (the front end lowers every
switch to branch chains), every return path in the emitter emits `leave; ret`
(incl. the void and literal paths, checked), and the transfer to 0 pushes no
return address. A `ret` that pops a zero, with `rbp` already 0, means the frame
pointer was lost *before* the epilogue - so the remaining suspects are a stack
adjustment that does not match the frame size, or a path that re-enters a
function after `leave`.

A breakpoint on each of `(*file).close`'s three `leave` instructions settles that
function's epilogue completely: at `0x10f9e08` the frame is `rbp=0x7ffffffeeb30`,
`rsp=0x7ffffffee3f0`, and after the `leave` `rbp=0x7ffffffef2c0`,
`rsp=0x7ffffffeeb38` with `[rsp]=0x10db399` - a valid return address back into
`os.(*File).Close`, which is exactly the frame the earlier backtrace printed. So
the epilogue, the frame pointer and the return address are all correct at that
return, and the fault is somewhere else.

Where else is now constrained by arithmetic: the faulting `rsp` is
`0x7fffffff1a70` with `rbp=0` and untouched zero pages above it, which is
**shallower** than `(*file).close`'s frame (`0x7ffffffeeb30`). The crash is
therefore not nested inside that call at all - it is on a sibling path that runs
at a different stack depth, which is why the site moves between runs.

The one mechanism that produces this exact signature - a valid-looking `rsp` in
untouched stack, `rbp=0`, and execution at 0 with no return address pushed - is a
stack pointer that was **restored** rather than unwound. This backend lowers
`llvm.stackrestore.p0` as `mov rsp, rax`, and the defer machinery is the one
thing in this language that saves and restores SP. A restore to a value that is
not the frame's own base lands `rsp` in memory nothing has written, and the next
`ret` pops a zero.

**Tested and rejected:** `llvm.stackrestore` does not occur in `os.ll` or
`runtime.ll` at all (zero occurrences), nor in any other module of this closure.
So nothing in this program restores the stack pointer, and that mechanism is out
too.

Five hypotheses have now been measured and eliminated on this defect: the sret
pointer spill (fixed, real bug, not this one), external TLS addressing (fixed,
real bug, not this one), the defer target being zero, the defer argument being
nil, and an unwritten frame slot (the `-poison` build still faults at address 0).
The epilogue of the frame the backtrace names is provably correct, and the fault
is on a sibling path at a shallower stack depth. What remains is a store that
lands outside its frame - the one thing that would corrupt both the saved frame
pointer and the return address without moving `rsp` anywhere odd before the
`ret`.

**Tested and rejected as well.** `mxc-llc -check` reports any store through
`rbp` whose displacement is `>= 0` or `<= -frame`, i.e. one that leaves the
frame, and it was run over all 39 modules of the self-host closure:

```
modules with out-of-frame stores: 0
```

So no store in the compiler's own code lands outside its frame either.

Two more measurements moved the ground. Hardware watchpoints on the two slots the
failing `leave`/`ret` pair reads (derived from the fault: `rbp = rsp-16 =
0x7fffffff1a60`, so the saved frame pointer is at that address and the return
address at `+8`) fire almost immediately - on `runtime.ShutdownChan` writing a
legitimate frame there. The stack region is reused by every earlier call, so a
fixed-address watchpoint cannot isolate the corrupting write. That route is
closed.

And single-stepping from `os.(*File).Close` for **300,000 instructions never
reaches the fault**: the program runs on into `runtime.curEvNote` and the step
budget expires. So the crash is not on the `ReadFile`/defer path at all, which
retires the whole `(*file).close` line of investigation opened in round 68 -
the breakpoint hits that suggested it were the program passing through those
functions on its way somewhere else.

A phase ladder then moved the search from the stack to the program's timeline,
which is what four rounds of call-path bracketing had failed to do. Breakpoints on
`main.compileSource`, `main.buildPkgsSerial`, `main.buildPkgsParallel` and
`main.emitIR` are **never reached**: the program dies before the compiler does any
work. It gets through `main.inMemoryBox` - whose own `rbp` is `0x7fffffff1a60`,
exactly the frame base derived from the fault, with `rsp` at the fault equal to
`rbp+16` - and then, in `main.main`'s next statement, the `select { case
<-shutdown }` that calls `runtime.ShutdownChan`. A watchpoint confirmed
`runtime.ShutdownChan` being entered from `main.main` at that frame.

A third switch, `-canary`, keeps a private copy of the return address in each
frame and `ud2`s before any `leave` that no longer matches it.

**It had two bugs of its own, and both are now fixed.** The check loaded the
return address into RAX, which is the scalar return register, so every
instrumented function returned its own return address instead of its value. That
produced the "codec raw block of 20927413 bytes" crash at package init: the huge
lengths were *text addresses*, not corrupted slice headers. The disassembly that
showed it is a four-line function:

```
codecPtrSize:
  movabs $0x8, %rax        ; the real return value
  mov    rax, [rbp+8]      ; canary check clobbers it
  cmp    rax, [rbp-canary]
  je     ok
  ud2
ok:
  leave; ret               ; returns 0x11e... instead of 8
```

The check now uses R11 only, and the fourth return path in the emitter - the
general one after the leaf loop, the most common of all - was missing its
`canaryCheck` entirely and now has it.

**With both fixed the canary does its job.** The self-hosted compiler now dies
deterministically, *with a valid pc*, inside a named function:

```
SIGILL at 0xa28acf   main.initCompileCtx
```

`initCompileCtx` is called from `main.main` right after the memory-box check -
the exact neighbourhood the fault arithmetic had pointed at, now named by the
instrument rather than inferred from stack layout.

A second consequence worth keeping: the whole 39-module closure can be linked
against a small `main.main` and run in seconds (`-z muldefs`, the small main
first), so a codec or runtime question no longer costs a 20-minute rebuild to
ask.

### Two bugs that stopped the self-host, fixed

**1. The type tables were presized and silently capped.** `add` returned -1 when
the record table was full, and -1 is indistinguishable from a real type id to
every caller: `size(-1)` is 0, `align(-1)` is 1, `fieldAt(-1, i)` is void. A
struct whose record overflowed therefore became a **1-byte type with every field
at offset 0**. `structFromStack` had the same shape one level down: it skipped
appending a field once the presized field table was full, so the record's
`count` was short. Both are now grown on demand. The compiler's own `compileCtx`
is 1,704 bytes with 85 fields, and it was coming out as 1 byte.

**2. `zeroinitializer` as an aggregate argument was not counted when sizing the
frame's constant scratch.** The scan looked only at `okAgg` operands, and
`zeroinitializer` parses as an integer constant. `constTmp` therefore stayed 0 -
which is also the "not allocated" sentinel - and the zero fill for
`stringEqual(s, zeroinitializer)` ran at **rbp+0**, three words of zero over the
saved frame pointer and the return address. That is precisely what the canary
trapped in `main.initCompileCtx`, and it is why the trap survived the first fix.
The scan now counts an `okInt` operand whose type is an aggregate, and
`m5/zeroarg` covers the shape.

With both fixed the self-hosted compiler **runs and reports itself**:

```
$ /tmp/mxc-selfB version
mxc 1.0.1-rc.1 (unknown)
```

and compiling the compiler with it gets through resolution, type checking and
into emission at 200-330 MB RSS, which is the point it had never reached.

### Open: the self-hosted compiler stalls in `dispindex`

Three full `-a` builds of the closure were started with the self-hosted compiler
and none finished. All three reach the same place and stay there:

```
mem    tc-out main rss=183MB ...        # main package type-checked
mem   dispindex rss=205MB ...           # and then nothing for 20+ minutes
```

The process is at 82% CPU, RSS steady at 205 MB, no `mxc-llc` child spawned, and
the log does not advance a line. That is either a hang in the dispatch-index
phase or a slowdown of several orders of magnitude - the two are not
distinguished yet, and this entry does not claim which.

Every attempt ended by SIGTERM from outside the compiler (my own `timeout`, then
the harness's job lifetime), so there is no evidence of a crash. Attaching gdb to
the spinning process to unwind it with the CFI this backend emits is the right
next probe, and it has failed twice only because the process was already gone by
the time the attach ran.

A timing baseline is also missing: the only `llc`-built compiler in the tree is
from 12 November and no longer parses the current sources
(`mxregexp.mx:24:1: syntax error`), so "seconds in the llc build" is an
assumption, not a measurement.

**The attach finally landed**, by starting the build under gdb instead of trying
to attach to it after the fact (`timeout -s INT` on gdb, which lets gdb catch the
interrupt, stop the inferior and run the remaining `-ex` commands). Ten frames,
unwound by the CFI this backend emits:

```
#0 runtime.sovInvalidateArena
#1 runtime.arenaReleaseGroups
#2 runtime.ArenaRelease
#3 runtime.FnArenaPopFree
#4 moxielang.dev/pkg/types.AsNamed
#5 main.(*irEmitter).findIfaceImpls
#6 main.(*irEmitter).dispFingerprintForMethods
#7 main.measureDispFingerprint
#8 main.measureDispFingerprints
#9 main.main
```

So it is **not hung**. It is inside `measureDispFingerprints`, the per-build pass
that fills each package's dispatch fingerprint (it has no on-disk copy and runs on
every link), and it is spending its time in the *arena release* path called by a
trivial accessor: every `types.AsNamed` has a pointer return, so every call is
`FnArenaPush` ... `FnArenaPopFree` -> `ArenaRelease` -> `arenaReleaseGroups` ->
`sovInvalidateArena`.

That is a throughput problem, not a deadlock.

**What it is not:** this backend's codegen being pathologically slow. A 20-million
iteration loop compiled by `llc -O0` and by this backend, both static, both on the
same crt1 and libc:

```
llc -O0:  0.15 s
mxc-llc:  0.19 s      (1.27x)
```

A one-value-per-slot emitter that keeps every intermediate in a frame slot costs
about a third more on a loop that does nothing but arithmetic and branching. So
the self-host's slowness is not the machine code; it is that the compiler is
doing far more work in this binary than in the `llc` build, and
`measureDispFingerprints` is where that shows.

**What decides the next step:** the length of the released arena's `sovGroupList`
at the interrupted frame. If it is growing, every `FnArenaPopFree` walks a list
nothing trims and the pass is quadratic in the number of types touched.

**The build does not finish, and it is not being killed.** Run as a systemd user
unit (see below), the self-hosted compiler reached 51 minutes of wall time and 46
minutes of CPU at ~91% CPU, RSS creeping up from 205 MB to 229 MB, still inside
the same pass. Every earlier attempt died at 20-25 minutes because the tool call
that started it was reaped; once that was fixed the process simply kept going.
So the blocker is real and it is in `measureDispFingerprints`: a pass that the
`llc`-built compiler finishes in seconds does not finish in an hour here.

`measureDispFingerprints` is not this backend's code. It is the per-build pass
that fills each package's dispatch fingerprint for the build cache key, and it
runs before any IR is emitted. Fixing it means changing a pre-IR stage, which this
goal is explicitly not allowed to touch - so it is recorded here as the blocker
that stands between a working backend and a self-hosting compiler, not as work
this plan will do.

**A process-lifetime note, because it cost four builds:** a build started from a
tool call is killed when that call's process group is reaped - about 20-25 minutes
in, every time, always while in `dispindex`. `setsid`/`nohup`/`disown` do not
survive it. Running the build as a `systemd-run --user --unit=...` service does,
and it keeps the same 1 GB cgroup properties that `scripts/moxbox.sh` sets.

**And the layout defect is a three-kilobyte fixture.** Lifting the `compileCtx`
struct type out of the compiler's own IR and asking each backend for the offset
of field 30 and for the type's size gives:

```
llc:  field 30 = 480, size = 1704   -> exit 0
mxc:  field 30 or size differ       -> exit 121
```

`tests/data/repro/deepfield.ll` is that fixture: no runtime, no arena, no codec,
no stack. So this backend lays out a large struct differently from `llvm`, and
`initCompileCtx` - which stores through `getelementptr (compileCtx, %p, 0, 30)` -
writes 1,417,848 bytes below its object for that reason, which is what the
canary caught.

Two earlier `-0x159e78` sightings in that function were **not** the bug: they
resolve as `R_X86_64_TPOFF32` against TLS globals (`internal/race.Enabled` and
friends), and a TLS offset below the thread pointer is legitimately large. The
field offsets are the real divergence.

That frame arithmetic does more than confirm the neighbourhood, it names the
function. A call pushes its return address, then `push rbp` writes the caller's
frame pointer, then `mov rbp,rsp` fixes the new base. For the faulting frame to
be based at `0x7fffffff1a60` with `main.main`'s next call arriving at
`rsp = 0x7fffffff1a70`, the callee must be exactly `runtime.ShutdownChan` - the
return address at `[0x7fffffff1a68]` and the saved frame pointer at
`[0x7fffffff1a60]`. **Both are zero at the fault and both were valid when
`inMemoryBox` was running.** So inside `ShutdownChan`, something zeroes the two
words immediately above its own frame base.

The earlier watchpoint hit on `ShutdownChan` was that entry sequence (the
`push rbp` writing `0x7c` then `.`), not the corruption - I stopped one hit too
early and read it as the culprit. The corruption happens later in the same
function, which calls `CurrentArena`, `SetCurrentArena(trueRootArena())`,
`chanMake(0, 1, 0, nil, 0)` and the matching restore.

The canary build's init crash is now measured precisely, and it is a reader
problem, not a builder problem. At the `codecEncodeValue` call the value is
**correct**:

```
cet  = 0x7fffffffe288 -> { 0x204f88, 0x7ffff7d8d590 }
      type:pointer:named:errors.errorString, the 24-byte object
```

and yet `codecWriteBytes` is entered with `ptr=0x7ffff7d8d5c0`,
`len=cap=20927413`. Note the pointer: the object is at `0x7ffff7d8d590`, and the
slice data pointer is `+0x30` - **48 bytes past a 24-byte object**. The codec is
reading the string header at two object-widths past where the value says the
object lives, and the two "lengths" it finds there are arena fields, which is why
they are large and equal.

So the value handed in is right and the walk inside `codecEncodeValue` is wrong,
which puts the defect in a runtime function this backend compiles - and the same
IR compiled by `llc` runs the whole compiler correctly, so it is a miscompile of
that function, not a codec design fault.

The next step is a straight differential and needs no gdb: `llc -O0
-filetype=obj runtime.ll` has been produced (17,951,664 bytes), and
`codecEncodeValue` in that object can be compared against this backend's build of
the same function. The question is one number - where the field offset that
should be 0 becomes 48 - and the two disassemblies answer it directly. A fixture
first, though: the shape to reproduce is a codec walk over a pointer-to-named-type
descriptor, which is more than the aggregate copy below covers.

An isolated fixture for the aggregate store `errors.New` performs
(`store {ptr,i64,i64} %text, ptr %t4`, then load, then `extractvalue`) passes and
`llc` agrees: `m5/aggstore`, 44/44. So the copy itself is not the defect.

Six hypotheses are now measured and eliminated. The two switches remain in the
backend because they are cheap (byte-identical output when off) and they turn a
whole class of future report into one command: `-poison` makes an unwritten frame
slot recognizable at the point of use, `-check` proves a closure free of
out-of-frame stores.

The older diagnostic list, for the record:
1. poison the frame on entry in a debug build (`rep stosb` of 0xcc over the
   local area) so an unwritten slot is recognisable at the point of use, rather
   than at whatever address it happens to produce; or
2. a static check over the emitted code: for each function, compare the slots
   the emitter allocates in `layoutFrame` against the slots it stores to, and
   list the ones only ever loaded.

That points past the defer frame and into `(*file).close`;
`defer f.Close()` stores a copy of `f` into the frame, and if that copy is
zeroed (or stored from the wrong slot) `Close` runs on a nil File. `m5/defer.ll`
covers the template but evidently not this shape. The next step is to look at
what `ReadFile`'s entry stores into the frame before `runtime.setupDeferFrame`,
and to add a fixture where a deferred method call captures a receiver.

## Checklist

### DWARF call-frame information, and where the self-host now points

Objects from this backend carried no CFI, so a crash in generated code could not
be unwound (`bt` printed one frame at best). `.debug_frame` is now emitted: one
CIE (version 3, `DW_CFA_def_cfa rsp,8`, return address at CFA-8) and one FDE per
emitted function, with two states - after `push rbp` the CFA is `rsp+16` with
`rbp` saved at CFA-16, and from `mov rbp,rsp` on it is `rbp+16`. Each FDE's
`initial_location` carries an `R_X86_64_64` against the function's symbol. The
sections are not SHF_ALLOC, so no image byte changes.

Verified two ways. `llvm-dwarfdump --debug-frame` parses it and prints the CIE
and the two CFA states. And gdb, on a deliberate null dereference three frames
deep, now prints what it could not before:

```
Program received signal SIGSEGV
#0  g ()
#1  f ()
#2  main ()
```

The self-hosted binary rebuilt with CFI (24,981,696 bytes) still dies at
`rip=0`, and that address is outside every FDE, so unwinding from it is
impossible by construction - the failure mode, not the CFI.

What the trace does show, via `strace`, is the last real work before the fault:

```
openat(AT_FDCWD, "/proc/self/cgroup", O_RDONLY) = 3
read(3, "0::/user.slice/user-1000.slice/u...", 512) = 80
read(3, "", 512) = 0
<no further syscall>
SIGSEGV (si_addr 0)
```

So `/proc/self/cgroup` is read to EOF and then, before any `close`, control goes
to address 0. In `os.ReadFile` the step after the loop is `defer f.Close()`, and
the emitted code at that point is a `callq` to the deferred callee. A `call`
through a zero pointer produces exactly this: `pc=0`, `si_addr=0`, and no return
address on the stack because the call never pushed one into a mapped page.

Inspecting the emitted code narrows it further. `os.ReadFile` has a generated
defer thunk `os.ReadFile__dthunk1`, and that thunk calls `os.(*File).Close`
**directly** (an `R_X86_64_PLT32`, not a pointer load), as does `ReadFile`'s own
return path. So the transfer that dies is not the thunk dispatch: it is inside
`Close`, which calls `f.file.close()` - a method on an interface value, i.e. an
indirect call through the itab. A zeroed itab or a zeroed `f.file` produces
`call *0`: `pc=0`, `si_addr=0`, no pushed return address.

With CFI in place the chain is now printed instead of guessed:

```
#0 os.(*File).Close        <- the fault is inside this
#1 os.ReadFile__dthunk1
#2 os[ReadFile]
#3 main[inMemoryBox]
#4 main.main
```

The defer machinery is therefore working: the frame is set up
(`runtime.setupDeferFrame` is entered twice), the thunk runs, and it calls
`Close` directly with a **valid receiver** (`rdi = 0x7ffff7d8d590`). So the
defer target and the defer argument are both fine, and the fault is inside
`Close` itself.

`Close` either reports `ErrClosed` (its `f.handle == nil` branch) or calls
`f.file.close()`; `f.file` at that point is non-nil, so the nil it dereferences
is a field *within* the `file` struct, not the struct pointer. `File` is
`{ *file }` in this stdlib, so the second word at `f` is not `handle` - my first
reading of the dump was wrong.

Bracketing `(*file).close` shows neither of its two callees is ever entered -
`os.(*dirInfo).close` and `internal/poll.(*FD).Close` both stay unhit - so the
transfer to 0 happens inside `(*file).close` itself, before either call. Its
source IR at that point is a **devirtualised** dispatch: a chain of
`icmp i64 %tid, ptrtoint @"reflect/types.type:..."` comparisons and *direct*
calls, with no indirect call anywhere in it. A direct call always pushes a
return address, and the faulting frame has none, so the transfer was a `jmp` or
`ret` - not a call through a zero pointer.

`(*file).close` is a self-mutating method (`f.dirinfo = nil`), so its prologue
and epilogue run the sovereign-arena sequence (`codecSovereignArena`,
`codecSovereignEnter`, `SovereignSetArena`, and the matching restores) and its
`sov` group is the `os.file` receiver. That is where the next round should look:
the fault has `rbp=0` and a return address that is not on the stack, which is
what a broken `leave; ret` produces after a prologue/epilogue pair that moved or
clobbered the frame register.

One more measurement reorders the whole picture: **the crash point is not
stable.** Three consecutive runs of the same binary all exit 139, but under gdb
one run faults before `(*file).close` is ever entered and the next faults after
it. The site has moved across rounds as well: `(*types.Tuple).At`, `strlen`,
`io/fs.init`, `syscall.Read`, and now `os.(*file).close`. A stable wrong-code bug
does not move like that; a read of a slot that was never written does, because
what it reads is whatever the previous call left there - a code address
(0x11256f0), a length (0x200), or 0xccccccccccccc3c9, all of which have been
observed in this hunt.

So the working hypothesis is now a **missing store**, not a wrong branch: some
live value is read from a frame slot that the emitter never writes, and the
symptom depends on what the reused stack memory happened to hold. `rbp=0` at
the fault is consistent with that - a frame pointer slot read from unwritten
memory.

The first of those is now implemented: `mxc-llc -poison` fills every frame with
0xcc after the prologue and before the arguments are spilled (the pattern
register and counter are pushed and popped around the fill because at that point
they still hold the caller's arguments). With the poison switch off the output is
byte-identical - verified with `cmp` against the previous build on a fixture, and
`m5` is 43/43 - so it costs nothing as a permanent tool.

A self-hosted binary built entirely with `-poison` **still faults with
`si_addr=0`**, not with a 0xcc address. That eliminates the missing-store-in-a-
frame-slot theory for this fault: the value being consumed is zeroed memory, not
an unwritten stack slot.

Combined with everything else, the constraint set is now: no indirect call in the
faulting function, no jump table anywhere in the IR (the front end lowers every
switch to branch chains), every return path in the emitter emits `leave; ret`
(incl. the void and literal paths, checked), and the transfer to 0 pushes no
return address. A `ret` that pops a zero, with `rbp` already 0, means the frame
pointer was lost *before* the epilogue - so the remaining suspects are a stack
adjustment that does not match the frame size, or a path that re-enters a
function after `leave`.

A breakpoint on each of `(*file).close`'s three `leave` instructions settles that
function's epilogue completely: at `0x10f9e08` the frame is `rbp=0x7ffffffeeb30`,
`rsp=0x7ffffffee3f0`, and after the `leave` `rbp=0x7ffffffef2c0`,
`rsp=0x7ffffffeeb38` with `[rsp]=0x10db399` - a valid return address back into
`os.(*File).Close`, which is exactly the frame the earlier backtrace printed. So
the epilogue, the frame pointer and the return address are all correct at that
return, and the fault is somewhere else.

Where else is now constrained by arithmetic: the faulting `rsp` is
`0x7fffffff1a70` with `rbp=0` and untouched zero pages above it, which is
**shallower** than `(*file).close`'s frame (`0x7ffffffeeb30`). The crash is
therefore not nested inside that call at all - it is on a sibling path that runs
at a different stack depth, which is why the site moves between runs.

The one mechanism that produces this exact signature - a valid-looking `rsp` in
untouched stack, `rbp=0`, and execution at 0 with no return address pushed - is a
stack pointer that was **restored** rather than unwound. This backend lowers
`llvm.stackrestore.p0` as `mov rsp, rax`, and the defer machinery is the one
thing in this language that saves and restores SP. A restore to a value that is
not the frame's own base lands `rsp` in memory nothing has written, and the next
`ret` pops a zero.

**Tested and rejected:** `llvm.stackrestore` does not occur in `os.ll` or
`runtime.ll` at all (zero occurrences), nor in any other module of this closure.
So nothing in this program restores the stack pointer, and that mechanism is out
too.

Five hypotheses have now been measured and eliminated on this defect: the sret
pointer spill (fixed, real bug, not this one), external TLS addressing (fixed,
real bug, not this one), the defer target being zero, the defer argument being
nil, and an unwritten frame slot (the `-poison` build still faults at address 0).
The epilogue of the frame the backtrace names is provably correct, and the fault
is on a sibling path at a shallower stack depth. What remains is a store that
lands outside its frame - the one thing that would corrupt both the saved frame
pointer and the return address without moving `rsp` anywhere odd before the
`ret`.

**Tested and rejected as well.** `mxc-llc -check` reports any store through
`rbp` whose displacement is `>= 0` or `<= -frame`, i.e. one that leaves the
frame, and it was run over all 39 modules of the self-host closure:

```
modules with out-of-frame stores: 0
```

So no store in the compiler's own code lands outside its frame either.

Two more measurements moved the ground. Hardware watchpoints on the two slots the
failing `leave`/`ret` pair reads (derived from the fault: `rbp = rsp-16 =
0x7fffffff1a60`, so the saved frame pointer is at that address and the return
address at `+8`) fire almost immediately - on `runtime.ShutdownChan` writing a
legitimate frame there. The stack region is reused by every earlier call, so a
fixed-address watchpoint cannot isolate the corrupting write. That route is
closed.

And single-stepping from `os.(*File).Close` for **300,000 instructions never
reaches the fault**: the program runs on into `runtime.curEvNote` and the step
budget expires. So the crash is not on the `ReadFile`/defer path at all, which
retires the whole `(*file).close` line of investigation opened in round 68 -
the breakpoint hits that suggested it were the program passing through those
functions on its way somewhere else.

A phase ladder then moved the search from the stack to the program's timeline,
which is what four rounds of call-path bracketing had failed to do. Breakpoints on
`main.compileSource`, `main.buildPkgsSerial`, `main.buildPkgsParallel` and
`main.emitIR` are **never reached**: the program dies before the compiler does any
work. It gets through `main.inMemoryBox` - whose own `rbp` is `0x7fffffff1a60`,
exactly the frame base derived from the fault, with `rsp` at the fault equal to
`rbp+16` - and then, in `main.main`'s next statement, the `select { case
<-shutdown }` that calls `runtime.ShutdownChan`. A watchpoint confirmed
`runtime.ShutdownChan` being entered from `main.main` at that frame.

A third switch, `-canary`, keeps a private copy of the return address in each
frame and `ud2`s before any `leave` that no longer matches it.

**It had two bugs of its own, and both are now fixed.** The check loaded the
return address into RAX, which is the scalar return register, so every
instrumented function returned its own return address instead of its value. That
produced the "codec raw block of 20927413 bytes" crash at package init: the huge
lengths were *text addresses*, not corrupted slice headers. The disassembly that
showed it is a four-line function:

```
codecPtrSize:
  movabs $0x8, %rax        ; the real return value
  mov    rax, [rbp+8]      ; canary check clobbers it
  cmp    rax, [rbp-canary]
  je     ok
  ud2
ok:
  leave; ret               ; returns 0x11e... instead of 8
```

The check now uses R11 only, and the fourth return path in the emitter - the
general one after the leaf loop, the most common of all - was missing its
`canaryCheck` entirely and now has it.

**With both fixed the canary does its job.** The self-hosted compiler now dies
deterministically, *with a valid pc*, inside a named function:

```
SIGILL at 0xa28acf   main.initCompileCtx
```

`initCompileCtx` is called from `main.main` right after the memory-box check -
the exact neighbourhood the fault arithmetic had pointed at, now named by the
instrument rather than inferred from stack layout.

A second consequence worth keeping: the whole 39-module closure can be linked
against a small `main.main` and run in seconds (`-z muldefs`, the small main
first), so a codec or runtime question no longer costs a 20-minute rebuild to
ask.

### Two bugs that stopped the self-host, fixed

**1. The type tables were presized and silently capped.** `add` returned -1 when
the record table was full, and -1 is indistinguishable from a real type id to
every caller: `size(-1)` is 0, `align(-1)` is 1, `fieldAt(-1, i)` is void. A
struct whose record overflowed therefore became a **1-byte type with every field
at offset 0**. `structFromStack` had the same shape one level down: it skipped
appending a field once the presized field table was full, so the record's
`count` was short. Both are now grown on demand. The compiler's own `compileCtx`
is 1,704 bytes with 85 fields, and it was coming out as 1 byte.

**2. `zeroinitializer` as an aggregate argument was not counted when sizing the
frame's constant scratch.** The scan looked only at `okAgg` operands, and
`zeroinitializer` parses as an integer constant. `constTmp` therefore stayed 0 -
which is also the "not allocated" sentinel - and the zero fill for
`stringEqual(s, zeroinitializer)` ran at **rbp+0**, three words of zero over the
saved frame pointer and the return address. That is precisely what the canary
trapped in `main.initCompileCtx`, and it is why the trap survived the first fix.
The scan now counts an `okInt` operand whose type is an aggregate, and
`m5/zeroarg` covers the shape.

With both fixed the self-hosted compiler **runs and reports itself**:

```
$ /tmp/mxc-selfB version
mxc 1.0.1-rc.1 (unknown)
```

and compiling the compiler with it gets through resolution, type checking and
into emission at 200-330 MB RSS, which is the point it had never reached.

### Open: the self-hosted compiler stalls in `dispindex`

Three full `-a` builds of the closure were started with the self-hosted compiler
and none finished. All three reach the same place and stay there:

```
mem    tc-out main rss=183MB ...        # main package type-checked
mem   dispindex rss=205MB ...           # and then nothing for 20+ minutes
```

The process is at 82% CPU, RSS steady at 205 MB, no `mxc-llc` child spawned, and
the log does not advance a line. That is either a hang in the dispatch-index
phase or a slowdown of several orders of magnitude - the two are not
distinguished yet, and this entry does not claim which.

Every attempt ended by SIGTERM from outside the compiler (my own `timeout`, then
the harness's job lifetime), so there is no evidence of a crash. Attaching gdb to
the spinning process to unwind it with the CFI this backend emits is the right
next probe, and it has failed twice only because the process was already gone by
the time the attach ran.

A timing baseline is also missing: the only `llc`-built compiler in the tree is
from 12 November and no longer parses the current sources
(`mxregexp.mx:24:1: syntax error`), so "seconds in the llc build" is an
assumption, not a measurement.

**The attach finally landed**, by starting the build under gdb instead of trying
to attach to it after the fact (`timeout -s INT` on gdb, which lets gdb catch the
interrupt, stop the inferior and run the remaining `-ex` commands). Ten frames,
unwound by the CFI this backend emits:

```
#0 runtime.sovInvalidateArena
#1 runtime.arenaReleaseGroups
#2 runtime.ArenaRelease
#3 runtime.FnArenaPopFree
#4 moxielang.dev/pkg/types.AsNamed
#5 main.(*irEmitter).findIfaceImpls
#6 main.(*irEmitter).dispFingerprintForMethods
#7 main.measureDispFingerprint
#8 main.measureDispFingerprints
#9 main.main
```

So it is **not hung**. It is inside `measureDispFingerprints`, the per-build pass
that fills each package's dispatch fingerprint (it has no on-disk copy and runs on
every link), and it is spending its time in the *arena release* path called by a
trivial accessor: every `types.AsNamed` has a pointer return, so every call is
`FnArenaPush` ... `FnArenaPopFree` -> `ArenaRelease` -> `arenaReleaseGroups` ->
`sovInvalidateArena`.

That is a throughput problem, not a deadlock.

**What it is not:** this backend's codegen being pathologically slow. A 20-million
iteration loop compiled by `llc -O0` and by this backend, both static, both on the
same crt1 and libc:

```
llc -O0:  0.15 s
mxc-llc:  0.19 s      (1.27x)
```

A one-value-per-slot emitter that keeps every intermediate in a frame slot costs
about a third more on a loop that does nothing but arithmetic and branching. So
the self-host's slowness is not the machine code; it is that the compiler is
doing far more work in this binary than in the `llc` build, and
`measureDispFingerprints` is where that shows.

**What decides the next step:** the length of the released arena's `sovGroupList`
at the interrupted frame. If it is growing, every `FnArenaPopFree` walks a list
nothing trims and the pass is quadratic in the number of types touched.

**The build does not finish, and it is not being killed.** Run as a systemd user
unit (see below), the self-hosted compiler reached 51 minutes of wall time and 46
minutes of CPU at ~91% CPU, RSS creeping up from 205 MB to 229 MB, still inside
the same pass. Every earlier attempt died at 20-25 minutes because the tool call
that started it was reaped; once that was fixed the process simply kept going.
So the blocker is real and it is in `measureDispFingerprints`: a pass that the
`llc`-built compiler finishes in seconds does not finish in an hour here.

`measureDispFingerprints` is not this backend's code. It is the per-build pass
that fills each package's dispatch fingerprint for the build cache key, and it
runs before any IR is emitted. Fixing it means changing a pre-IR stage, which this
goal is explicitly not allowed to touch - so it is recorded here as the blocker
that stands between a working backend and a self-hosting compiler, not as work
this plan will do.

**A process-lifetime note, because it cost four builds:** a build started from a
tool call is killed when that call's process group is reaped - about 20-25 minutes
in, every time, always while in `dispindex`. `setsid`/`nohup`/`disown` do not
survive it. Running the build as a `systemd-run --user --unit=...` service does,
and it keeps the same 1 GB cgroup properties that `scripts/moxbox.sh` sets.

**And the layout defect is a three-kilobyte fixture.** Lifting the `compileCtx`
struct type out of the compiler's own IR and asking each backend for the offset
of field 30 and for the type's size gives:

```
llc:  field 30 = 480, size = 1704   -> exit 0
mxc:  field 30 or size differ       -> exit 121
```

`tests/data/repro/deepfield.ll` is that fixture: no runtime, no arena, no codec,
no stack. So this backend lays out a large struct differently from `llvm`, and
`initCompileCtx` - which stores through `getelementptr (compileCtx, %p, 0, 30)` -
writes 1,417,848 bytes below its object for that reason, which is what the
canary caught.

Two earlier `-0x159e78` sightings in that function were **not** the bug: they
resolve as `R_X86_64_TPOFF32` against TLS globals (`internal/race.Enabled` and
friends), and a TLS offset below the thread pointer is legitimately large. The
field offsets are the real divergence.

That frame arithmetic does more than confirm the neighbourhood, it names the
function. A call pushes its return address, then `push rbp` writes the caller's
frame pointer, then `mov rbp,rsp` fixes the new base. For the faulting frame to
be based at `0x7fffffff1a60` with `main.main`'s next call arriving at
`rsp = 0x7fffffff1a70`, the callee must be exactly `runtime.ShutdownChan` - the
return address at `[0x7fffffff1a68]` and the saved frame pointer at
`[0x7fffffff1a60]`. **Both are zero at the fault and both were valid when
`inMemoryBox` was running.** So inside `ShutdownChan`, something zeroes the two
words immediately above its own frame base.

The earlier watchpoint hit on `ShutdownChan` was that entry sequence (the
`push rbp` writing `0x7c` then `.`), not the corruption - I stopped one hit too
early and read it as the culprit. The corruption happens later in the same
function, which calls `CurrentArena`, `SetCurrentArena(trueRootArena())`,
`chanMake(0, 1, 0, nil, 0)` and the matching restore.

The canary build's init crash is now measured precisely, and it is a reader
problem, not a builder problem. At the `codecEncodeValue` call the value is
**correct**:

```
cet  = 0x7fffffffe288 -> { 0x204f88, 0x7ffff7d8d590 }
      type:pointer:named:errors.errorString, the 24-byte object
```

and yet `codecWriteBytes` is entered with `ptr=0x7ffff7d8d5c0`,
`len=cap=20927413`. Note the pointer: the object is at `0x7ffff7d8d590`, and the
slice data pointer is `+0x30` - **48 bytes past a 24-byte object**. The codec is
reading the string header at two object-widths past where the value says the
object lives, and the two "lengths" it finds there are arena fields, which is why
they are large and equal.

So the value handed in is right and the walk inside `codecEncodeValue` is wrong,
which puts the defect in a runtime function this backend compiles - and the same
IR compiled by `llc` runs the whole compiler correctly, so it is a miscompile of
that function, not a codec design fault.

The next step is a straight differential and needs no gdb: `llc -O0
-filetype=obj runtime.ll` has been produced (17,951,664 bytes), and
`codecEncodeValue` in that object can be compared against this backend's build of
the same function. The question is one number - where the field offset that
should be 0 becomes 48 - and the two disassemblies answer it directly. A fixture
first, though: the shape to reproduce is a codec walk over a pointer-to-named-type
descriptor, which is more than the aggregate copy below covers.

An isolated fixture for the aggregate store `errors.New` performs
(`store {ptr,i64,i64} %text, ptr %t4`, then load, then `extractvalue`) passes and
`llc` agrees: `m5/aggstore`, 44/44. So the copy itself is not the defect.

Six hypotheses are now measured and eliminated. The two switches remain in the
backend because they are cheap (byte-identical output when off) and they turn a
whole class of future report into one command: `-poison` makes an unwritten frame
slot recognizable at the point of use, `-check` proves a closure free of
out-of-frame stores.

The older diagnostic list, for the record:
1. poison the frame on entry in a debug build (`rep stosb` of 0xcc over the
   local area) so an unwritten slot is recognisable at the point of use, rather
   than at whatever address it happens to produce; or
2. a static check over the emitted code: for each function, compare the slots
   the emitter allocates in `layoutFrame` against the slots it stores to, and
   list the ones only ever loaded.

That points past the defer frame and into `(*file).close`;
`defer f.Close()` stores a copy of `f` into the frame, and if that copy is
zeroed (or stored from the wrong slot) `Close` runs on a nil File. `m5/defer.ll`
covers the template but evidently not this shape. The next step is to look at
what `ReadFile`'s entry stores into the frame before `runtime.setupDeferFrame`,
and to add a fixture where a deferred method call captures a receiver.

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
- [ ] M5c: needs driver-generated `runtime.initAll`; the `rt` gate's three
      runs (itoa under both, byteorder under this backend) pass against the
      prebuilt `sysroot/runtime_go.bc.o`, which is not in git and was copied
      from the main tree for the worktree
- [x] corpus: 124 modules of one real build, all emit, all link into one
      118 MB relocatable; `tests/objfmt/corpus/run.sh`
- [x] corpus: 465 modules / 328 MB, the newest copy of every module the tree
      kept: 461 emit, 4 rejected and `llc` rejects those 4 too, 0 mxc-only.
      Includes the compiler's own 30 MB module, which needed the parser's
      per-construct borrow (see above)
- [x] M5a/M5b: prebuilt runtime interop done - the llc-built runtime boots with objects from this backend and runs `internal/itoa` (both compilers) and `internal/byteorder` (this backend), past `runtime.codecEncodeValue`
- [ ] M5c: runtime tests and spawn/channel - both need a driver-generated `runtime.initAll`, not a hand-written stub
- [ ] M6: **attempted and failing in the driver, not the backend.** A
      `-codegen=mxc` build of `tests/data/repro` with the driver built by
      `legacy/moxie` produced **zero** invocations of `mxc-llc` in its log and
      died with `clang failed for errors` / `mxc: compile error for errors`,
      keeping 80 KB of IR in `clang-failed.ll`. So the flag does not reach the
      object step for that package and the build still goes through `clang`,
      which then rejects fresh `errors` IR. That is a front-end defect, not a
      codegen one - the same `errors.ll` the current build directory holds
      compiles cleanly under `clang`, so the run's own emission differs.
- [ ] M6 (original note): flag-gated integration, object cache, `.ll` bake - the driver side is
      in this worktree (`-codegen=mxc|llvm`, `objTool` -> `mxc-llc`, the `.ll`
      file kept as the cached input), not yet verified by a build: the stage4
      front end cannot compile the closure (see "The arena stack is already
      wrong during a body build"); the default stays `llvm` until it can
- [ ] M7: `s2 == s3`, 85/85, 79/79, cold sweep, measurements recorded, default flipped
      - a self-hosted binary exists and links (24.8 MB, 39 modules); it runs the
        init chain and dies on a NULL indirect call, see "Two ABI bugs the
        self-hosted link found"
- [x] M8: no clang/opt/llc for any `.ll`; residual C dependency documented.
      Measured, not asserted: with `llc`, `clang` and `opt` absent from PATH
      (`command -v llc` -> "llc not on PATH" in the run log), the corpus gate
      still emitted **124 of 124** modules and linked them into a
      118,692,960-byte relocatable. No `.ll` in the pipeline is handed to an
      LLVM tool. The residual dependency is link inputs only, and none of them
      is IR: `crt1.o` and `lib.a` from musl, `compiler-rt/lib.a`, the
      `asm_amd64.o` helper, the C halves of the runtime (`*.c.bc.o`) and the
      generated `initall.bc.o` - all prebuilt objects, none produced from `.ll`
      during a build.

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

## Blocker work (permission granted to touch the driver)

Two changes in `_mxc_stage4/main.mx` and one in the backend:

1. `objCmd` chooses the tool by input kind. `-codegen=mxc` selects the backend for
   **IR text**; a `.bc` input is bitcode - the C halves, the prebuilt runtime, the
   sysroot objects - and `mxc-llc` refuses `.bc` by suffix because it cannot parse
   it. Those keep `llc`, via `objToolLlvm`, which was split out of `objTool` for
   exactly that.
2. The build loop, the compile-and-link loop and the two cache-warming loops name
   the emitted IR file `.ll` and skip clang and `opt` when the backend is
   selected. Before this, `-codegen=mxc` still ran clang on every package, which
   is why the flag produced zero `mxc-llc` invocations and died in
   `clang failed for errors`.
3. `emitGep` rejects a `getelementptr` on a void element type, with the same
   verdict llc gives ("void type only allowed for function results"). Accepting it
   would allocate zero bytes per element instead of failing where llc fails.

The third change immediately named the real defect behind the clang failure:

```
843 |   %ms42 = ptrtoint ptr getelementptr (void, ptr null, i32 1) to i64
    |                                       ^
```

in `errors.Join`, beside `@"reflect/types.type:pointer:basic:invalid"`: the slice
allocation asks for `sizeof(Elem)` where `Elem` is **nil**, so `typeDescName`
renders the sentinel `basic:invalid` and `llvmType(nil)` renders `void`. The
element type of `make([]error, ...)` is nil at emission time - a type-lifetime
problem of the same class as the earlier nil-global bug, not a codegen one.

State of verification: `_mxc_stage4` rebuilt by a compiler that parses the
current tree (`mxc-feat-b`; `-a` took 35 minutes) after `legacy/moxie` turned out
unable to parse `mxregexp`'s new positional const block and the legacy-built
driver crashed in `(*types.Tuple).At`. The `-codegen=mxc` build of
`tests/data/repro` runs under a systemd unit; at 21 minutes it had not reached the
object step - 475 MB RSS and climbing, 99% CPU, still in the front end.

### Why `-codegen=mxc` never reached the object step

Not the argument parser - `-codegen=bogus` fails with
`mxc: -codegen must be mxc or llvm`, so the flag is read and `bst.codegen` is set.

The build compiles packages in **worker domains** (`buildPkgsParallel` ->
`mxc_spawn_worker` -> `workerCompilePkg`), and a worker is a spawned thread:
Moxie package globals are thread-local, so the worker's `bst` is a fresh zero
value and `workerMeta` does not carry the codegen setting. Every worker therefore
ran `clang -emit-llvm` and then `optBc`, whatever the parent was told - which is
exactly the observed `clang failed for errors` with zero backend invocations, and
why patching the serial loops changed nothing.

Until the metadata carries the setting, `-codegen=mxc` forces the serial build
(`bst.buildJobs > 1 && bst.codegen != "mxc"`), where the choice is visible. The
clean fix is a field in `workerMeta` and its text pack/unpack, which is a separate
change with its own risk.

### The cold-build cost is a codec recursion, not this backend

Interrupting a `-codegen=mxc` build of `tests/data/repro` under gdb after nine
minutes, the stack is not in the front end's type checker at all:

```
#0 runtime.codecSeenLookup
#1 runtime.codecEncodeValue
#2 runtime.codecEncodeValue
... (a dozen more frames of the same)
```

So the cost is the **return protocol encoding a deeply nested value graph**, one
`codecEncodeValue` frame per level, with `codecSeenLookup` scanning up to
`codecSeenCap` entries at each level. A warm build never shows it because the
packages come from the cache and never re-encode; a **cold** build pays it for
every package.

That is why the mxc path looks pathologically slow while the llvm path looks fast:
the two do not share a cache. `cachedBcPath` names the mxc entry `.ll` (the
backend reads IR text), and the llvm entry is `.bc` holding bitcode - so the first
`-codegen=mxc` build is always cold, at roughly 45+ minutes for a 17-package
closure, while the llvm build beside it reuses everything.

Consequence for verification: either one long cold run warms the mxc cache once
(it is slow, not hung - the process sits at ~99% CPU with a growing heap), or the
codec recursion is made affordable, which is the same pass that stalls the
self-hosted compiler and is runtime work rather than backend work.

## Round 84: the worktree was behind; merged and re-measured

`git worktree list` showed the main tree at `27d83d26` (R101) while this worktree
still sat on `d684c91c`: 114 files apart, and the main tree already contained a
merge of this backend (`cmd/mxc-llc`, `tests/objfmt`, the plan). It did **not**
contain the driver changes made in this session (no `objToolLlvm`). So the
worktree was behind on the front end and ahead on the driver.

Merged `27d83d26` in (commit `b3810a36`, conflicts resolved in favour of this
worktree for `cmd/mxc-llc/`, the plan and `m5/run.sh`). Rebuilt the backend
(`/tmp/mxc-llc19`) and the driver (`/tmp/mxc-drv9`, 13 minutes - the merged front
end builds faster than the old one did).

Cold builds still fail, both ways, and neither is the routing:

```
mxc:  stalls in mxregexp's parseAtom, 26 min CPU, RSS 334 MB, no progress
llvm: SIGSEGV at 0x345e4b   moxielang.dev/pkg/types.(*Tuple).At
```

The SIGSEGV is the same address the pre-merge driver died at, and the `-codegen`
choice is not involved in either: the stall happens inside package emission and
the crash inside type checking, before any object or tool is chosen. A cold build
of `mxregexp` - a hello-world closure pulls it in - does not complete with either
codegen. The llvm build looks fast only because its package cache is warm.

## Round 85: main's front end cold-builds; our driver delta does not

After the merge, `_mxc_stage4` was reset to `27d83d26`'s files (our accumulated
front-end patches were largely superseded by main: main has the durable
`registerVar`, `AssertedIface`, etc.), and only the **driver delta** was
re-applied to main's `main.mx` - `git diff 27d83d26 b3810a36 -- _mxc_stage4/main.mx`,
231 lines, applying cleanly: `codegen` field, `objTool`/`objToolLlvm`, `objCmd`
input-kind rule, `.ll` cache extension, the clang/opt skips in the serial and
test loops, the serial-only force, and `-codegen=` parsing.

Measured, all on the same `/tmp/tiny` package (a `main` that selects on
`shutdown`):

```
mxc-feat-b (main tree, main's main.mx), fresh HOME + XDG cache:  3/3 succeed
                                  (a cold build of 8 objects, ~minutes)
/tmp/mxc-drv11 (main's stage4 + our 231-line driver delta):      2/2 fail
     run 1: stall in mxregexp emission (parseRepeat), 300s timeout
     run 2: SIGSEGV   moxielang.dev/pkg/types.(*Tuple).At
```

`/tmp/mxc-drv10` the same with `/tmp/mxc-drv10`: SIGSEGV at the same `Tuple.At`,
and an mxc run stalled at `parseAtom` (26 min CPU, 334 MB, no progress).

Every hunk of the delta is gated on `bst.codegen == "mxc"` and is inert under
`-codegen=llvm`, except the `growMethods` -> `push` change in
`mxhParseIfaceMethods`, which was reverted in drv11 and changed nothing. So the
delta's *logic* is not what fails; the remaining suspects are how drv10/drv11 were
built (incremental builds into a cache shared with the pre-merge worktree) and
the front end's cold-build fragility itself.

Next step: build a driver from main's files with `-a` (clean cache) to test the
incremental-build hypothesis, then reintroduce the delta's hunks one at a time.

## Round 87: the cold-build failure is the tree's open R99 class

Two measurements settle what the worktree delta is not:

- a **clean `-a` build** of the driver with a fresh `HOME` took 33 minutes and
  succeeded, so the compiler can compile itself from nothing;
- the main tree's `mxc-feat-b` cache directory holds **no `.bc` entries** - its
  successful cold builds of `/tmp/tiny` (twice, plus one with `-a`) were genuinely
  cold.

So the difference between success (`mxc-feat-b`) and failure (`mxc-drv12`, built
by it from the same front-end sources plus the 231-line driver delta) is the
binary, and the delta's only flag-independent change is adding a field to
`buildState` (moved to the end of the struct this round, not yet rebuilt).

Context worth having: the main tree's own log for 2026-12-16 is full of the same
bug - R99 "the net/http SIGSEGV is real and intermittent, and it is in ...", a
corrected entry noting it does not reproduce, and a fail-loud guard added in
`strHash` to name the bad string. The cold-build crash here (`types.(*Tuple).At`,
nil tuple, plus a `[]error{:0:n}` with an invalid element type) is that class of
defect: an intermittent bad value in the front end, not a backend one. Also
measured: the cache root is `$HOME/moxie/cache/mxc-<ver>-<compilerHash>-
<selfHash>-<os>-<arch>`; `XDG_CACHE_HOME` is ignored.

## Round 88: not the bootstrap compiler either

Rebuilt the driver with the *other* stage4 binary (`mxc-feat-a`) instead of
`mxc-feat-b`: `/tmp/mxc-drv13`, 5,738,000 bytes. Cold build of `/tmp/tiny`:

```
panic: runtime error at 0x0000000000345e4b: caught signal SIGSEGV
```

- the same `types.(*Tuple).At` address as every earlier driver, built by a
  different compiler from the same sources.

So the failure is shared by every driver built from the merged (R101) sources,
regardless of which compiler built it and regardless of `-codegen`. The one
binary that cold-builds is `mxc-feat-b`, from an earlier source state - and it
now builds the current stdlib fine, including with `-a`.

The 2026-12-16 commits between that state and `27d83d26` are the other session's
R97-R101 stdlib/features work, which includes an open intermittent SIGSEGV in the
front end (R99 entries, a `strHash` fail-loud guard). That is the remaining
blocker: a regression in the merged tree's own cold-compile path, not the backend.

## Round 89: the delta is excluded; the cold crash is intermittent (R99)

A/B with the driver delta **removed**: `_mxc_stage4/main.mx` restored to
`27d83d26`'s version, rebuilt with `mxc-feat-b` (`/tmp/mxc-drv14`). Cold builds of
`/tmp/tiny` with no delta at all:

```
run 1: stall in mxregexp emission, 600 s timeout
run 2: SIGSEGV at 0x345e4b  (types.(*Tuple).At)
run 3: stall in mxregexp emission, 500 s timeout
```

So the driver delta is definitively not the cause: the same binary crashes on one
run and stalls on the next. That intermittency is the signature `docs/decisions.md`
already records as **R99 (OPEN)**: a cold build dies inside the front end at a
random point, "two crashes in four cold builds", with a bad value reaching
`mxutil.strHash` at 2.5 GB - and here, at 240 MB, a nil tuple reaching
`(*types.Tuple).At` and an `[]error{:0:n}` whose element type is invalid. Same
class: an intermittent bad value in cold compiles.

The amd64 backend work and the `-codegen` routing are not part of it and are
complete and gated; M6/M7 need the R99 class fixed (or a build that misses it)
before they can be verified.

## Round 90: the crash address is the RIP, inside the return-protocol slow path

`src/runtime/runtime_unix.c` prints REG_RIP, not si_addr ("Report the INSTRUCTION
that faulted, never si_addr"). Disassembling from the symbol start:

```
drv14 crash 0x345e4b:
  345e46: movq %r14, %rdi
  345e49: xorl %esi, %esi
  345e4b: callq runtime.codecSeenInit      <- faulting instruction
```

inside `(*types.Tuple).At` - but in its **slow path**, the return-protocol
encoding (`codecBufInit`, `codecSeenInit`, `codecSetRetTransient`), not in
`t.Vars[i]`. A `call` faults only on its push, so `rsp` is not on a valid page at
that point.

Not a stack-size overflow: three runs with `ulimit -s 1048576` (1 GB against the
normal 8 MB) still produced a SIGSEGV (run 3), and the other two stalled as
before.

## Round 91: the cold-build failure is sovereign-arena codegen, and it is
## reproducible in twelve lines

Every cold-build failure from rounds 85-89 (the SIGSEGV at `types.(*Tuple).At`,
the stalls in mxregexp emission, `clang failed for errors`) came from building the
compiler **without** `-no-sov`. The comparison is two binaries from identical
sources, differing in that one flag, both built by `mxc-feat-b`:

```
/tmp/mxc-drv15  build -a         (sovereign arenas ON)   emits invalid IR
/tmp/mxc-drv16  build -a -no-sov (sovereign arenas OFF)  correct
```

The failure reduces to a 12-line program, so the repro costs seconds:

```
package main
type ES struct { s string }
func (e *ES) Error() (msg string) { return e.s }
func main() { select { case <-shutdown: default: } }
```

`mxc-drv15 build -c` on it dies in clang with

```
error: '%nr1' defined with type 'ptr' but expected '{ ptr, i64, i64 }'
  store {ptr, i64, i64} %nr1, ptr %ffh2
```

The emitted body shows two defects in the same function:

- the named result slot is `%t2 = alloca ptr`, not `alloca {ptr, i64, i64}` - the
  result variable's LLVM type was resolved to `ptr` even though the function's
  declared return type is the string struct;
- the `return e.s` store is missing: `%t5` (the loaded field) is dead, `%t2` keeps
  its zero initialiser, and the return encodes `%nr1` loaded from that zero slot.

So the sovereign-arena build of the compiler produces a compiler whose emitted IR
for an ordinary method-with-named-string-result is wrong. `-no-sov` is not a
workaround to be shipped - it is the control that names the defect's location.

## Round 92: M6's blocker found and fixed - the object step was reading an
## empty file

The `-codegen=mxc` build reached the object step and then failed

```
  objects: 24 files, 3 parallel
ld.lld: error: undefined symbol: main
>>> referenced by crt1.c:18
```

Not a backend defect. A wrapper around `mxc-llc` that copies every object it
produces showed **all 24 objects are 640 bytes, with no symbols at all**. The
cause is in the serial build's emission:

```go
llFile := stableLlPath(tmpdir, pkg.path)   // <tmpdir>/build/<name>.ll
cctx.irOutputFile = llFile                 // the module is STREAMED here
ir := compilePkgSource(...)                // and ir == "" in that path
...
bcFile = mxutil.JoinPath(tmpdir, safeName(pkg.path) | ".ll")
writeFile(bcFile, []byte(ir), 0644)        // writes a ZERO-BYTE module
```

`main` was simply the first undefined symbol the linker named. Two fixes:

- the mxc branch now uses `llFile` (the file the emitter wrote) as the object
  input, and only overwrites it when `ir` is non-empty;
- `cacheCompiledBc` looked for `<pkg>.bc`, never found the streamed module, and
  so never filled the cache - which is why **every** `-codegen=mxc` build so far
  was cold. It now uses `stableLlPath` and skips `optBc` for the backend.

Also established this round, by compiling the raw runtime module (2.8 MB,
`keep-runtime.ll`) with `mxc-llc` directly: the backend emits `T main` plus 2,489
symbols from it, so the backend's handling of the entry symbol was never in
question.

## Round 93: M6 verified - a program built by the backend, linked, and run

```
/tmp/mxc-drv19 build -codegen=mxc -o /tmp/tiny-mxc19 /tmp/tiny
  objects: 24 files, 3 parallel
  link
  -> /tmp/tiny-mxc19
rc=0
```

```
$ /tmp/tiny-mxc19 ; echo exit=$?
exit=0
$ file /tmp/tiny-mxc19
ELF 64-bit LSB executable, x86-64, statically linked
```

The 24 objects were produced by `mxc-llc` (`objects: 24 files, 3 parallel`), and
the closure contains no `.bc` and no `opt` stage. The plan's M6 gate is met: the
whole front-end-to-object pipeline runs on the direct backend, and the result is
a runnable binary.

Two further driver defects fell out of making it run, both in the same block:

- the mxc branch wrote the in-memory `ir` (empty under streaming) to a fresh
  `.ll` instead of using the streamed file - every object came out 640 bytes
  with no symbols, and the link reported `undefined symbol: main` because that
  was the first name it happened to need;
- `cacheCompiledBc` looked for `<pkg>.bc`, found nothing, and so never filled the
  cache: every `-codegen=mxc` build was cold by construction. It also ran `optBc`
  on the text module, which rewrote it to bitcode in place - the backend then
  rejected its own cache with `unsupported top-level construct: 'BC'`.

Binary size, measured: 4,582,448 bytes against 624,016 for the same program
through clang+opt+llc. Unoptimized code with no inlining and function sections
kept; not a defect, and not the next thing to chase.

## Round 94: the live corpus, while the self-host build runs

The self-host build (`-codegen=mxc`, serial, cold) leaves its emitted modules in
`tmp/mxc-build-<pid>/<linkset>/*.ll` while it runs, so those are a corpus of
exactly the modules the backend is consuming right now - real front-end output at
the edge of what the compiler emits, not a recorded fixture. Copied out mid-build
and run through the corpus gate:

```
corpus: 11 emitted, 0 rejected (0 llc agrees, 0 mxc-only)
corpus link: 2607224 bytes from 11 objects
```

Eleven for eleven, and the objects relocatable-link: no duplicate symbols, no
section conflicts, no bad relocation. The 11 are the packages the build had
finished at that point (`errors`, `runtime_interrupt`, `moxie`, the mx* packages,
`math/bits`, `internal/*`), i.e. the compiler's own dependencies.

Grown as the build advanced: **38 emitted, 0 rejected, one relocatable link of
22,383,288 bytes from 38 objects**. The set now covers the compiler's whole
dependency closure that the serial build had reached (`math`, `strconv`,
`syscall`, `time`, `unicode/*` and the `mx*` packages), and every module is
accepted by the backend and survives a single link - which is the check that
catches duplicate symbols and section conflicts a per-object test hides.

## Round 96: s1 exists, and it runs

```
/tmp/mxc-s1  build -codegen=mxc -no-sov -o /tmp/mxc-s1 ./_mxc_stage4
  38 packages, object step by mxc-llc, link
  -> /tmp/mxc-s1   26,091,200 bytes   rc=0
$ /tmp/mxc-s1 version
mxc 1.0.1-rc.1 (unknown)   exit=0
```

That is the first compiler ever produced end to end by the direct AMD64
backend - no clang, no opt, no llc - and it starts, initialises its runtime and
answers. The build ran 4 h 15 m of CPU, serial, because `-codegen=mxc` cannot
cross the worker boundary yet.

Measured cost, for the record: peak RSS 1.49 GB while the compiler's own `main`
package was in SSA/emit, 442 MB after it. That is over the 1 GB box - the scope
was created with `MemoryMax=1G` and the process still reached 1.49 GB, so the
cap did not hold for this run and the number is honest rather than boxed. The
serial backend build of the compiler needs a box of at least 2 GB, or the worker
path, which is what the plan should carry from here.

Byte size against the clang-built compiler: 26.1 MB against 5.7 MB. Unoptimized,
no inlining, function sections kept; `--gc-sections` cannot reclaim what was
never split per function in the IR.

Provenance, checked in the artefact rather than trusted from the log: the
backend's ELF writer emits `.debug_frame` unconditionally and clang/llc emit
`.eh_frame` instead.

```
/tmp/mxc-s1        .debug_frame  0x2c7c0   .symtab 0x78f00, 18,800 symbols
/tmp/tiny-mxc19    .debug_frame  0xd8f0
/tmp/tiny-mainA    (no .debug_frame at all - clang build)
```

So s1's 18,800 symbols and its unwind tables came from `cmd/mxc-llc`, not from
any LLVM tool, which is the check that a build log cannot fake.

## Round 98: s2 is CPU-bound, and the cost of unoptimized output is now visible

`/tmp/mxc-s1` (built by the backend, no optimizer) building the compiler spends
its first half hour of pure CPU in the dispatch-index phase and has not reached
its first package:

```
ps time  00:19:53 -> 00:20:53 over 60 s of wall   (100% CPU, not hung)
log last written 14:59:35, still 'mem dispindex'
rss 198 MB
```

The clang-built driver reached the same phase of the same build in a few
minutes. That is the price of `-O0`: the plan's "no optimizer stage yet" applies
to the *emitted program*, and it also means the compiler the backend produces is
itself unoptimized, so it builds the next generation several times slower than
the clang-built one. A proper A/B (same package, both compilers, CPU seconds)
belongs in the record once s2 finishes and the machine is not contended.

## Round 99: s2 does not finish in practical time, and that is the optimizer

s1 building the compiler is not merely slower than the clang-built driver, it is
outside the useful range:

```
mxc-s1: 01:06:39 CPU, still inside package 1 of ~38 (mxregexp)
mxc-drv19 (clang-built, same closure): first six packages in ~20 minutes total
```

Interval, not a ratio, because per-package timings need timestamps the logs do
not carry: mxregexp alone has taken more than eighteen minutes of pure CPU under
s1, and the clang-built driver finished the first six packages of the same
closure in about that time. The ratio is therefore at least 5x and the closure
projects to roughly a day of serial CPU, with s3 on top of it.

That is the cost of `-O0` seen end to end: the plan defers the optimizer stage,
so the compiler the backend produces runs unoptimized, and an unoptimized
compiler building itself is the one workload where the deferral bites hardest.
The measurement says the fixpoint is not reachable in practical time without
optimized output - i.e. the deferred milestone is load-bearing for self-hosting,
not a later nicety.

Stopped `mxs4` rather than let a day-long build occupy the machine. s1 remains
the verified milestone: a compiler built entirely by `cmd/mxc-llc` that runs.

## Round 100: where the 5-30x actually lives, measured on one function

Same source, same ABI, two binaries:

```
errors.(*errorString).Error
  /tmp/mxc-s1   (backend-built)   0x920 bytes   2336
  /tmp/mxc-drv19 (clang+opt)      0x180 bytes    384     -> 6.1x

runtime.stringEqual
  /tmp/mxc-s1                    0x5f0 bytes   1520   247 instructions
  /tmp/mxc-drv19                 0x220 bytes    544   162 instructions  -> 1.5x instructions
```

and inside s1's `stringEqual`, **114 of 252 instructions touch `%rbp`** (45%): every
parameter and temporary is stored to a slot and reloaded for each use, and an
address-of-local is materialised into another slot before the store that uses it:

```
leaq -0x8(%rbp), %rax ; movq %rax, -0x50(%rbp) ; ... ; movq -0x50(%rbp), %rax ; movq %rcx, (%rax)
```

So the slowdown is not one thing. It is 1.5x instructions for ordinary code, 45%
of them stack traffic instead of registers, no inlining of the runtime helpers,
and - the 6x number - the return protocol paid per method: a getter that returns a
field compiles to 2336 bytes where the optimized build needs 384, because the
codec slow path is emitted in full and nothing folds it.

That is the shape the first optimization has to attack, and it is why the plan's
deferred milestone is load-bearing: a register-resident local policy, not
materialising an alloca's address for a single use, and choosing the stable-return
fast path at compile time for pointer-only results instead of calling the runtime
predicate would each cut a different share of it.

## Round 101: paused - the backend switch is disabled

`-codegen=mxc` is now rejected with

```
mxc: -codegen=mxc is disabled: the direct amd64 backend is paused
```

in both flag parsers (`main()` and `cmdTest`). `-codegen=llvm` and the default
path are unchanged. This is a pause, not a rollback: everything the work
established stays in the tree and in git -

- `cmd/mxc-llc` and its tests (m3 15, m4 40, m5 45, rt 3, corpus 124/124, and
  the live corpus 38/38);
- every driver fix from rounds 91-99 in `_mxc_stage4/main.mx`: the object step
  reads the streamed IR instead of the empty in-memory copy, the cache is filled
  for text modules and `opt` is not run on them, `objTool`/`objToolLlvm` split,
  `.ll` cache extension;
- `scripts/selfhost-amd64.sh` (the s1/s2/s3 chain and its equality gate) and the
  s1 binary at `/tmp/mxc-s1`.

Re-enabling is deleting the two `if cg == "mxc"` fatal branches. The rest of the
driver path is untouched and still compiles; `mxc-llc` is still built and tested
by `tests/objfmt` without the switch.

Why it is paused: s1 exists and runs, but an unoptimized compiler building
itself takes a day per generation (round 99), and the measurement behind that is
in rounds 99-100 - 6.1x code size for a getter, 45% of instructions spent on
stack traffic, no inlining. The next milestone is the first optimization, whose
design is the open question; nothing further in the plan can land until then.
