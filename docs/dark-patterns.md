# Dark patterns in region-based (arena) memory

Status: **record**. Each entry is a shape that compiles, passes its tests, and
loses the lifetime model anyway: the mechanism, the measurement that exposed it,
and the replacement. The mechanism below was removed in the change this entry
records; the model is [memory.md](memory.md), the counterpart [patterns.md](patterns.md).

The principle at the top is normative and applies to new code; everything after it
is evidence for it.

## The principle: a dark pattern is a boundary crossed without impedance

Every entry in this file is one shape in different clothes: **a path that crosses a boundary
without being re-shaped.** A global pointer, a flag that outlives the stack that set it, state
carried in a context instead of a parameter, a singleton, a thread-local, an interface that
smuggles a handle - all of them work for one reason: something can pass from one ownership domain
to another while staying exactly what it was. Nothing at the crossing looks at it, so nothing at
the crossing can refuse it.

The repair is not a ban, it is an **impedance mismatch**: make the crossing convert. Data that
crosses is copied or re-typed; authority that crosses is a capability you hold, not an ambient
right you assume; the arena a value lands in is not the arena that dies at the return. A conversion
is a check site, so a shape that cannot survive conversion cannot survive the crossing - and it
fails at the seam, in the language, instead of at the map insert, in production, three months
later.

Two rules keep this from becoming ceremony:

1. **Place the mismatch at authority boundaries, and nowhere else.** Inside a function or a loop
the impedance should be near zero: correct code must not pay a conversion tax for a corridor it
never uses. One conversion per crossing.
2. **The mismatch must be structural, not procedural.** "Do not use a global" is a rule someone
forgets. A global that cannot be reached from the other side of the boundary is a fact.

Why more review is not the answer, in the words of the thing that made it obvious: a shaped charge
does not care how thick the steel is - penetration scales with the length of the path, not with the
mass of the defence. Neither does this class of bug. You do not out-thicken it; you break the path
into segments and contain what arrives.

**A seam is where the defect collects unless the crossing converts.** Same geometry, in time: a
release is a grain boundary on the version axis, the diff is the property discontinuity, and an
automated exploit is a crack reading the seam for where to re-initiate. That is why a patch
announcement is a list of unpatched systems, and why the two mitigations are the ones already
committed to: make the seam auditable (reproducible builds) or make it uninformative (decouple
release from disclosure). An unconverted seam in the tree is the same failure in space rather than
time - it stops being a barrier and becomes the channel, which is what `nostr/pkg` importing a
client's `jsbridge` is.

**The limit, from the material that has no boundaries.** Metallic glass is cooled too fast to
crystallise, so it has no grain boundaries at all. It is stronger than steel and it fails
catastrophically, because a shear band has nothing to arrest it: it localises and runs. Absence of
seams is not safety, it is one continuous path with no check sites. The goal is not a boundary-free
material; it is boundaries that arrest, plus enough ductility to deform instead of shattering. Here
the ductility is graceful degradation - the compromised domain reports and is contained, the
process does not die - and it is why the claim is "contained to one thread", never "cannot fail".

**The forms it takes** (working list, one entry each as the evidence arrives): a process-global
pointer that decides where allocations land; a phase flag set outside the arena stack; state
carried in a context rather than in a parameter; a singleton or service locator standing in for a
capability; a closure that captures what should have been passed; an interface method that returns
a handle it did not receive.

**The test:** find the corridor. If the pattern needs a crossing that leaves the value's type and
ownership unchanged, it is a dark pattern. If it cannot cross without being copied, re-typed or
capability-checked, the pattern has nowhere to live - which is the whole method.

## Ambient phase arena (manual arena mode)

One process-global arena pointer decides where every nested call allocates,
bypassing the per-function frame and its release point.

### What it looked like

```moxie
runtime.ManualArenaEnter(a)      // push a slot, set the domain global manualArena
    ... a phase of work, every nested call inside it ...
runtime.ManualArenaExit(a)       // pop the slot, clear the global
```

`var manualArena *Arena` (`src/runtime/alloc.mx`) was the switch. While it was
set, `FnArenaPush` returned it instead of pushing a frame and `FnArenaPop`
returned nil, so `FnArenaPopFree` released nothing and no call in the phase had
a release point. The codec grew `codecInManualArena` and `codecInManualFrame`
(`src/runtime/codec.mx`): a pointer into a phase arena was stable, and stable
means "alias it, do not copy it". Both branches are gone from `FnArenaPush`
(`alloc.mx:483`) and `FnArenaPop` (`alloc.mx:499`); the codec keeps only
`codecIsStableArenaAddr` (`codec.mx:164`). Not only compiler phases:
`TypeCheckOnly` (`ir_typecheck.mx:1578`), `durableBegin` (`ssa_builder.mx:228`),
`emitAllFunctions` (`ir_emit.mx:950`), `chanHandleOne`
(`src/net/http/chanpath.mx:435`) and `chanWorkerLoop` (`chanpool.mx:262`) all
entered a phase around code that outlives its own calls.

### Why it is a dark pattern

1. **It is hidden state outside the arena stack.** The stack is the lifetime
   model: depth orders death, and the codec reads depth to answer "dies at this
   return". A phase arena is normally an ANCESTOR frame's arena pushed at a
   DEEPER slot (`serveChanConn` acquires the request arena, `chanHandleOne`
   enters it), so depth says "dies here" for memory that outlives it. The global
   is a second authority that can disagree with the stack, and did: during one
   package's SSA build, 137 of 137 encodes saw `manualArena != fnStack[fnTop]`
   ([compiler.md](compiler.md) §8.3b11), so every pointer was read as dying-frame
   data and deep-copied; the first emitted package cost 880 MB where the
   known-good compiler spent 147 MB. The fix was a per-slot `manualFrame`
   bitmask, which admits the global was never the authority.

2. **It silently aliases.** "No return inside the phase releases it" became a
   stability promise, so the codec kept identity across the phase boundary and
   the escape was not armed (`esc=0` on the sovereign groups for a run that
   should have escaped): a value stored past `ManualArenaExit` still pointed into
   the phase, against [memory.md](memory.md) §3, and nothing enforced it. Symptom
   class: a parsed certificate whose policy OIDs (and `Raw*`, SAN, `pkix.Name`
   bytes) are views into the DER buffer of the released phase and outlive it in
   a receiver-owned value; `policiesValid` keys its graph maps by those bytes and
   hashes them on every insert, so the fault lands in the map, not at the parse -
   `runtime.hashmapContentSet` <- `crypto/x509.policiesValid`, after about 200
   proxied image fetches, 12 SIGSEGVs an hour on the production relay
   (`src/crypto/x509/parser.mx:1202`); the audit found 204 released-arena map keys
   per run.

3. **It defeats the return protocol.** The protocol is encode in the callee,
   `FnArenaPopFree`, decode in the caller's arena (`codec.mx`;
   `emitRetWithCodec` at `_mxc_stage4/ir_deepcopy.mx:997`). A phase makes the
   callee's arena the caller's: nothing was pushed, so there is no boundary to
   cross. Both options left are wrong - copy into the arena that stays alive, and
   peak is every intermediate summed over the phase (`math`'s typecheck reached
   3.09 GB over 49 segments, [compiler.md](compiler.md) §8.3c); or skip the copy
   because the predicate said so (failure 2).

4. **It cannot be composed with anything else that changes the stack.** A
   sovereign borrow above a phase, a root-arena switch, a spawned domain - each
   needs a hand-written exception in the codec, and each exception asserts the
   lifetime story instead of deriving it. The exceptions accumulated: the
   `manualFrame` scan; a panic for popping a phase slot, whose survivor is the
   borrow-slot panic in `FnArenaPop` (`alloc.mx:499`); `durableBegin` returning a
   `uintptr` handle because an `*Arena` crossing the codec was relocated into a
   copy (`ssa_builder.mx:228`); the emit loop's leak diagnostic carrying
   `ManualFrameDepth` counters to say whether a phase was open; and
   `DSYNC scope closes on the wrong arena` (`ssa_builder.mx:290`), because a
   borrow replaces the slot rather than pushing a frame.

5. **It hides the design fault: recursion that builds a value across returning
   frames.** A recursive builder (parser, type checker, SSA graph builder)
   creates a child in a callee frame and stores a pointer to it in the parent, so
   without the phase the parent dangles when the child returns - what
   `ScanGenericDecls` (`ir_typecheck.mx:1209`) hit when a probe parse returned
   nodes into frames that died. The phase works around the recursion's shape.
   Fix: an ITERATIVE builder (one frame, one arena, children where the parent
   is), or explicit destination-arena threading.

### The correct patterns

- **Function frame arena.** `FnArenaPush` at entry (`alloc.mx:483`), encode,
  `FnArenaPopFree` at return (`alloc.mx:528`): the frame is the lifetime and the
  slot's depth is its death order.
- **Iteration over recursion when a builder spans returns.** One loop frame owns
  the parent and every child it creates, so nothing is built in a frame already
  returned.
- **Explicit arena threading.** `runtime.ArenaAlloc(a, n)` (`alloc.mx:5240`) with
  `a` from `runtime.ArenaOwning(uintptr(dest))` (`codec.mx:102`): the value is
  allocated in the arena that owns the destination, as in
  `asn1.UnmarshalWithParams` (`src/encoding/asn1/asn1.mx:1126`).
- **Sovereign arena when the data's owner is a receiver.** A mutating method
  borrows the receiver's arena, so the receiver's lifetime is the data's and
  nothing is claimed about the current call.
- **`SetCurrentArena` only to retarget the CURRENT frame** (`alloc.mx:638`, the
  hashmap owner-arena switch and the request/member scopes above), never to claim
  a lifetime: it replaces the slot without changing depth, so the frame that
  owns it must still restore and reset it.

### How to recognise it in review

- a global or side variable that changes what allocation means;
- `if <phase> != nil { return <arena> }` in the allocator, or an early return in
  `FnArenaPop`;
- codec predicates named after the mechanism, not after a lifetime;
- enter/exit pairs that push a slot but release nothing, with the release
  (`ArenaFree`, `ArenaReset`) somewhere else;
- a comment saying "no return inside the phase releases it".
