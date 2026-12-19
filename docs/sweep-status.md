# Array sweep - status and classification

Census: 43 files, 93 sites (scanner: `tmp/arrscan.py`, skips `//:build ignore`).
The count is a candidate list, not a work estimate: the sites fall into four
classes and only the last is work.

## Dead - no caller, kept on purpose
- `crypto/internal/fips140/nistec/p256.mx` (5). `_p256GeneratorTables` is
  unreachable because `ScalarBaseMult` was rerouted to `ScalarMult`; the table
  is the path back to a fast base multiplication (R144).

## Data views - the array IS the layout
- `crypto/internal/fips140/edwards25519/tables.mx` (4),
  `edwards25519/scalarmult.mx` (2), `nistec/p224_sqrt.mx` (2),
  `ec/secp256k1/modnscalar.mx` (2), `ec/secp256k1/precomps.mx` (2),
  `x/crypto/chacha20/chacha_arm64.mx` (2, build-constrained).
These are pointer-to-array casts over fixed-size field elements or over
`//:embed` data. Converting them means `unsafe.Slice`, and where the value
semantics matter (a copy must not alias) the slice form is wrong (R118).

## The coverage subtree is dead, and is not converted
- `internal/coverage/cfile/emit.mx` (8), `coverage/rtcov/rtcov.mx` (3),
  `coverage/encodemeta/encode.mx` (2), `coverage/encodecounter/encode.mx` (2).

Recorded at R146 as blocked on an ABI change that does not exist (R164). The
further finding is that nothing reaches this subtree at all: no file outside
`src/internal/coverage/` imports `cfile`, `encodemeta` or `encodecounter`, no
compiler mentions `rtcov`, `AddMeta` is called only by `initAddMeta` and back,
and there are no test files in the subtree.

Converting dead code to slices is polishing what does not run - the same reason
`p256.mx`'s generator table was left alone (R144). The 15 sites are classified
dead; deleting the subtree is a product decision, not a sweep step.

## The old note, superseded
- `internal/coverage/cfile/emit.mx` (8), `coverage/rtcov/rtcov.mx` (3),
  `coverage/encodemeta/encode.mx` (2), `coverage/encodecounter/encode.mx` (2).

This class was recorded as blocked because `rtcov.AddMeta` takes a `[16]byte`
hash in its parameter list, on the assumption that both compilers' emitters
construct that argument. **They do not.** `AddMeta` is called only by
`initAddMeta` and `initAddMeta` only by `AddMeta`: the pair is dead code, and no
compiler emits a call to either. Nothing in `_mxc_stage4/` mentions `rtcov` at
all.

So these 15 sites are ordinary conversions - a hash parameter is a byte sequence
and takes `[]byte` like any other - and they need no codegen change. They were
deferred on a constraint that does not exist.

## Layout - the array IS the struct
- `runtime/ringbuf.mx` (4): `padProducer [120]byte`, `padConsumer [120]byte`,
  `padShared [108]byte` are cache-line padding, and `spawnRingSet [16][2]uintptr`
  is fixed storage beside them. A slice is 24 bytes; the padding is 120 because
  that is the number of bytes the cache line needs. Converting these changes the
  struct layout, which is the entire purpose of the field.
- `runtime/hashmap.mx` (3): `tophash [8]uint8` and `_pad [8]uint8` place a bucket
  at 48 bytes. Same reason.

## Real rewrites
- `runtime/secalloc_chacha.mx` (6): buffers used as `state[4:]` WRITE targets; on
  a slice that subslice is a copy, so every call site needs the parent plus an
  offset (R119's rule).
- `runtime/spawn.mx` (5), `runtime/runtime_wasm.mx` (5):
  runtime tables; the accounting tables took the `initDomain` carve (R130) and
  the switch ring took the root arena (R132), so each needs the same question
  answered rather than the same mechanism applied. `print.mx` and `secalloc.mx`
  are done (R153, R154).

## Traps found by reading, not by counting
- `internal/trace/tracev1.mx`'s `extraArr [3]Event` is the backing for an
  `extra []Event` view. The array exists so the slice can point into it; a slice
  field makes the view a copy.
- `edwards25519/tables.mx`'s `points [8]projCached` and
  `[8]affineCached`/`[64]affineCached` must have a usable ZERO VALUE
  (`var table projLookupTable` in `scalarmult.mx:92`), which a nil slice field
  is not.
- `ringbuf.mx`'s `[120]byte`/`[108]byte` and `hashmap.mx`'s `[8]uint8` are
  cache-line and bucket padding; the size IS the purpose.

## Not array types at all
- `math/sin.mx` (4): `_sin[0]*zz` is an index times a variable; the scanner's
  `[N]` followed by `*name` pattern matches it. Excluded by inspection, not by
  the scanner.

## secalloc_chacha - the exact transformation

`state [64]byte` and `block [64]byte` are the only arrays, but they are used in
three ways that a slice changes:

1. `secPutUint32LE(state[8:], sigma[2])` - a WRITE through a subslice. On a slice
   that is a copy, so the helper needs an offset form (`secPutUint32LEAt(buf,
   off, v)`) and every call site passes the parent plus the offset.
2. `copy(state[16:48], key)` and `copy(state[56:64], nonce)` - `copy` into a
   subslice is refused by the compiler. Both become explicit element loops
   through the parent.
3. `secChachaBlock(&block, &state, rounds)` - takes pointers to arrays. It
   becomes `secChachaBlock(block, state []byte, rounds int32)`; the body's
   `state[N:]` reads are fine (read-only copies), and its writes to `dst[i]` go
   through the parameter slice, which is the caller's buffer.

The XOR walk already keeps offsets (`pos`), so it needs no change.

## spawn tables - the design, not yet applied

Three package-scope tables are `[16]*channel`: `spawnChanSet` (the parent's
handles), `spawnChanCopy` (the child's) and `handoffChans`. They are written by
index during one spawn call and read by the child, so they must outlive the
call, which is why they are package state rather than locals.

They take the same treatment as the accounting tables (R130): a pointer-slice
carve helper beside `rawSliceScope`/`rawSliceU32` in `alloc.mx`, called from
`initDomain` with the region pointer `p` it already threads through:

    func rawSliceChanPtr(p uintptr, n int32) (s []*channel) {
        s = unsafe.Slice((**channel)(unsafe.Pointer(p)), n)
        return
    }

plus three carves (`spawnChanSet = rawSliceChanPtr(p, 16)`, and the same for the
other two) and the field declarations changed to `[]*channel`. The region is
fresh mmap, so the pointers start nil, which is what the array initialiser gave.

The two REMAINING sites in `spawn.mx` - `rings [16][2]uintptr` and
`chans [16]*channel` inside the spawn argument block - are not the same change:
that struct is the spawn ABI, it crosses to the child as a value, and its slice
fields would alias the parent's root arena exactly as a channel handle does.
That is consistent with the model but it is a spawn-boundary decision, so it
waits for a round that can verify it against `tests/features/spawn`.
