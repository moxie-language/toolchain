# Todos

Open work items, in no priority order. An item leaves this file when its
done-when condition is met and verified on a fresh build; the verifying command
stays with the item. A todo is not a plan: it records the defect, the current
state of the code, and the exit condition.

## Remove the gob encoder surface

Status: open. Added 2026-12-07.

`encoding/gob` does not exist in this tree (`src/encoding/` has no `gob/`), so
the GobEncoder/GobDecoder methods ported along with `time` and `math/big`
satisfy no interface and no caller can reach them. What is left is dead API
surface and dead comments naming a package that was never ported.

Removal leaves no encoding gap, because serialization is not optional in this
language: a spawn channel has to move every declared element type, so
serializability cannot be opt-in. Every type is covered by the
builtin structural codec, which walks the type descriptor the compiler emits,
and pointer-free values never reach it: the `typeNeedsReloc` (legacy) /
`elemNeedsReloc` (stage4) check runs first and the extent is the message, so
the common case is a memcpy. That is the speed requirement, and it is exactly
what a reflection-driven general encoder like gob cannot meet. `time.Time` and
the `big` types keep `MarshalBinary`/`AppendBinary`, and `encoding/binary`
covers the fixed-width integers. The structural codec is a relocation format,
not a versioned interchange format, so this is not a claim that it replaces
gob's persistence role - only that no type loses its only encoder when the Gob
methods go.

Remove:

- `src/time/time.mx`: `Time.GobEncode`, `Time.GobDecode`, the
  "TODO(rsc): Remove GobEncoder..." comment block, and the package doc lines
  naming them (around 62, 66, 105, 121).
- `src/math/big/intmarsh.mx`: `intGobVersion`, `Int.GobEncode`,
  `Int.GobDecode`.
- `src/math/big/floatmarsh.mx`: `Float.GobEncode`, `Float.GobDecode`.
- `src/math/big/ratmarsh.mx`: `Rat.GobEncode`, `Rat.GobDecode`.
- `src/encoding/encoding.mx`: drop `encoding/gob` from the package doc; the
  remaining interfaces stay.
- `src/encoding/binary/binary.mx`: drop the `[encoding/gob]` reference in the
  package doc; the protobuf reference stays.
- `src/crypto/x509/x509.mx`: drop the "In Go 1.22, encoding/gob cannot
  handle..." comment. The field stays.
- `src/math/big/nat.mx`: reword the `natBytesAt` comment that names "float gob
  encoding" and "Rat gob encoding" as the paths that exposed the offset bug.
  The bug history stays useful; the names go because the paths go.

Keep the shared encoding helpers. `natBytes` and `natBytesAt` also serve
`Int.MarshalBinary`/`AppendBinary` (`src/math/big/int.mx:539,549`), so the
removed Gob methods are callers to drop, not helpers to delete. Check each
method body before deleting it: `GobEncode` on `Time` delegates to
`MarshalBinary`, and the `big` versions share formatting code.

Do not touch: `gobwas/ws` in `src/net/http/server.mx` (a library name, not
gob), or the DWARF `AttrCallAllTailCalls` constants (a protocol value).

Done when:

- `grep -rn "GobEncode\|GobDecode\|intGobVersion" src/` is empty;
- `grep -rni "encoding/gob" src/` is empty;
- a boxed `stage4 build -a` of the tree is green and
  `tests/phase1b_stdlib_sweep.sh` passes.

## Phi-based tail call optimization

Status: open. Added 2026-12-07.

### Current state

- stage4 recognizes only a direct self call as the sole return expression
  (`isSelfTailCall` in `_mxc_stage4/ssa_builder.mx:5700`). `buildReturn`
  evaluates the arguments, stores them into the parameter allocas, and jumps
  to the body block (`tailBlock`, created at `ssa_builder.mx:2416`), so the
  call is removed but every iteration's parameter values pass through memory.
  LLVM has to promote those allocas before the loop exists in SSA form.
- the guard is `len(args) == len(fb.paramAllocas)`, so a function with any
  unnamed or `_` parameter is not optimized at all.
- legacy has no equivalent: `legacy/compiler` contains no self-tail-call
  handling. The bootstrap compiler and stage4 already disagree on what a tail
  call compiles to, and wood law puts legacy first.

### Do

1. Implement in legacy first, mirror in stage4 second, in the same commit or
   immediately adjacent commits.
2. Rewrite the direct self tail call at the SSA level: emit no call, add a
   backedge from the return block to the function header, and one `SSAPhi`
   per formal parameter at the header. The entry edge carries the original
   `SSAParameter` value; the backedge carries the evaluated argument.
   `SSAPhi` already exists and lowers (`ssa_types.mx:1421`,
   `ir_emit.mx:3128`); it is only used by short-circuit today.
3. Promote the parameter allocas so the phi is real: loads become the phi
   value and the only store allowed is the one the tail call replaces. If a
   body writes a parameter outside the tail call, keep the alloca path for
   that parameter until promotion can handle it. Do not place a phi over a
   still-live alloca and call that phi-based.
4. Evaluate every argument before any phi incoming value is used. The call's
   arguments are evaluated simultaneously; `f(x, newY(x))` must read the old
   `x` for the second argument.
5. Apply to methods as well; the receiver is a parameter.
6. Scope is direct self recursion only. Mutual tail calls need a trampoline
   or a shared dispatch loop, not a backedge; leave them out explicitly.

### Design constraint: recursion grows frames, the backedge grows one frame

The resource a recursive call consumes in Moxie is a frame arena, not native
stack: `FnArenaPush` pushes onto `domainRoot.fnStack`, capped at
`fnStackMax = 512` (`src/runtime/alloc.mx:39`), and `FnArenaPopFree` releases
it at return. A call-per-iteration recursion therefore costs one frame per
iteration and panics at the 512-frame limit; scratch allocated in a frame has
a release point, the return.

A backedge pushes and pops nothing. The loop runs in the frame it entered
with, and every per-iteration allocation stays in that frame until the
function returns. The transform does not remove growth, it moves it: recursion
costs one frame per call and panics at `fnStackMax = 512`, while the loop
costs whatever the body allocates per pass, in a single frame that is never
reset mid-run. A body that reuses its scratch is flat; a body that allocates
per pass grows that one frame until memory runs out, with no 512-frame panic
to stop it. That is a different failure, not a smaller one. The transform is
memory-safe only when the body reuses per-iteration scratch
(`plan-manual-arena-recursion.md` rule 4), and the acceptance test must measure
frame use, not native stack.

### Done when, on a fresh boxed build

- a tail-recursive fixture at depth ten million returns the same value as the
  loop version under both compilers, with frame use flat and one live frame
  for the whole run; a non-tail control at the same depth must panic at
  `fnStackMax = 512`, which is what proves the fixture did not recurse;
- the emitted IR for the fixture contains no self call and the function
  header carries phi nodes for the parameters;
- the bootstrap reaches a fixpoint (`legacy/moxie` builds stage4, and the
  stage4 rebuild matches by hash);
- the stdlib and selfhost sweeps stay green.
