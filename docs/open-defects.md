# Open defects after the array sweep

Two compiler defects remain. Both have a file, a line and a mechanism; neither
has a fix. This page is the handoff: it says what is known, what was ruled out,
and where the next session should start.

## 1. Generic instantiation breaks named-type identity

**Symptom.** `crypto/bip39`, `crypto/x509`, `crypto/ec/schnorr` and
`crypto/bip32` fail to compile:

    nist.mx:81 in (*nistCurve).fipsGenerateKey: cannot use value of type
    *crypto/internal/fips140/ecdh.PrivateKey as
    *crypto/internal/fips140/ecdh.PrivateKey in return statement

The same type name appears on both sides. Two distinct type objects exist for
one named type.

**Where.** `src/crypto/ecdh/nist.mx:81` returns `ecdh.GenerateKey(...)`. The
first error line names the enclosing instantiation:
`NewPrivateKey___crypto_internal_fips140_nistec.P256Point`, so the mismatch is
between the type as imported normally and the type as seen through the
instantiation's substitution.

**Ruled out.** A stale package cache: `-a` (fresh cache) reproduces it exactly.
A missing file: `src/crypto/ecdh/nist.mx` exists; the `nist.mx` in the error is
that file, not `crypto/internal/fips140/ecdh/`.

**Could not be narrowed further in this environment.** The discriminator - build
the package without `test` and see whether the failure is in its code or only in
its `_test.mx` files - was attempted both ways and neither reached the type
checker: in parallel the scope is killed at 1 GB, and with `-j 1` the build sat
on `mxutil` for fifty minutes with no progress line. The failure is therefore
known from `test` builds only.

**Not the cause.** `ssa_builder.mx:3251` (`instantiatedUnder`) returns `t`
unchanged for a named type with no type params of its own, and
`substTypeIn`'s named branch (`ssa_builder.mx:12150`) also returns `t` when
nothing is substituted. So the rebuild is upstream of both - look at the
typechecker's instantiation, where an instantiated signature may be built in a
fresh scope and re-create imported named types.

## 2. wasm backend: multi-return aggregate type mismatch

**Symptom.** `moxie build -target js/wasm` fails in the LLVM backend:

    runtime.ll:38035:3: error: instruction forward referenced with type
    '{ i1, i32, i8 }'

**Where.** Inside `runtime.printfloat32`, in the lowering of
`for _, c := range buf` over a `[]byte`:

    %t155 = insertvalue {i1, i32, i32} %rn53, i32 %rn49, 2
    %t156 = extractvalue {i1, i32, i8} %t155, 0

The write side builds `{i1, i32, i32}`, the read side expects `{i1, i32, i8}`.

**Ruled out.** A nil signature in `emitReturn`'s `rtSegs` construction
(`ir_emit.mx:3826`): an instrument showed `sig` is present, and
`resolveResultType` returns the declared type - which is `i32` at that slot. So
the callee's declared third result is int32 where the range consumer expects the
element type (byte, i8). The defect is in whatever declares that 3-result
signature, not in the aggregate rendering.

**Method notes for reproducing.**
- The compiler deletes its build directory on failure and has no
  keep-intermediates flag. A watcher that copies the LARGEST version of
  `runtime.ll` as it grows works; copying the first version captures a
  mid-write snapshot with no globals.
- Check the target triple before drawing any conclusion from a captured `.ll`.
  An x86 module compiled with `--target=wasm32` fails on
  `__builtin_return_address` for reasons that have nothing to do with the
  wasm build.

## 3. `//:embed` exists in stage4 only

**Symptom.** `legacy/moxie build ./src/crypto/ec/schnorr` fails at

    p256_table.mx:15:4: //go:embed only allowed in Go files that import "embed"

**Cause.** `//:embed` was implemented in stage4 alone (R141/R142, `expandEmbeds`
in `_mxc_stage4/ir_typecheck.mx`). The legacy Go compiler has no equivalent, so
the two compilers disagree about a file in the stdlib - a Wood Law violation,
and one this session introduced rather than inherited.

**Fix.** Port `expandEmbeds` to `legacy/compiler/`: read the named file relative
to the package directory, hex-expand it into a byte-literal assignment, and
insert that into the package's existing `func init()` before type checking.
Stage4's version is the reference; it rewrites source spans rather than emitting
LLVM globals, so the port is a Go rewrite of the same source transform, not a
codegen change.

**Blocks.** Legacy cannot build anything whose closure reaches `p256_table.mx`,
which includes `crypto/ec/schnorr`, `crypto/bip32` and `crypto/bip39`.


## What is verified on the committed tree

- features 85/0, restrictions 79/0
- `crypto/secp256k1` 4/4, `math/big` 4/4, `internal/bytealg` 1/1,
  `x/crypto/blake2b` 6/6, `x/crypto/argon2` 3/3,
  `x/crypto/chacha20poly1305` 4/4
- `x/crypto/siphash` has no test files
- the four packages in defect 1 are the only unrun tests

## Corrections this record carries

Several conclusions were withdrawn after measurement; they are kept in
`docs/decisions.md` (R182, R196, R197, R198) rather than deleted, because the
reason each was wrong is more useful than the conclusion was.
