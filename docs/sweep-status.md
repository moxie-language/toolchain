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

## Blocked on an ABI change
- `internal/coverage/cfile/emit.mx` (8), `coverage/rtcov/rtcov.mx` (3),
  `coverage/encodemeta/encode.mx` (2), `coverage/encodecounter/encode.mx` (2).
`rtcov.AddMeta` takes a `[16]byte` hash in its parameter list, so both compilers'
emitters construct that argument. Changing the type is a codegen change in both
compilers, not a stdlib edit.

## Real rewrites
- `runtime/secalloc_chacha.mx` (6): buffers used as `state[4:]` WRITE targets; on
  a slice that subslice is a copy, so every call site needs the parent plus an
  offset (R119's rule).
- `runtime/spawn.mx` (5), `runtime/runtime_wasm.mx` (5), `runtime/ringbuf.mx` (4),
  `runtime/hashmap.mx` (3), `runtime/print.mx` (3), `runtime/secalloc.mx` (3):
  runtime tables and buffers; the accounting tables took the `initDomain` carve
  (R130) and the switch ring took the root arena (R132), so each needs the same
  question answered rather than the same mechanism applied.

## Not array types at all
- `math/sin.mx` (4): `_sin[0]*zz` is an index times a variable; the scanner's
  `[N]` followed by `*name` pattern matches it. Excluded by inspection, not by
  the scanner.
