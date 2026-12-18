# //:embed in stage4 - implementation plan

## Where it goes
The per-file typecheck in `_mxc_stage4/ir_typecheck.mx` (~line 918) already has the
file's rewritten source in `src` and parses it into `file`. It also already
SYNTHESISES a file and prepends its decls (`ir_typecheck.mx:4100`, the Stringer
generator): build a source string, `syntax.ParseBytesArena`, prepend
`synth.DeclList` to `file.DeclList`. That is the mechanism to reuse.

## What the directive means
`//:embed <pattern>` immediately above `name []byte` (or `string`) means: the
variable's value is the named file's bytes, resolved relative to the package
directory.

## Steps
1. Scan `src` for lines whose trimmed text starts `//:embed `.
2. For each, the next declaration line names the variable and its type.
3. Read the file from the package directory (the compiler already knows it:
   the same directory the source file came from).
4. Emit ONE synthetic init per package (a library may have only one init, so
   the decls must be collected across the package's files, not injected per
   file). Simplest correct form: collect into a package-level list during the
   file loop, then append a single `func init() { name = []byte{...} }` at the
   end of the package's first file.
5. `string` targets take a string literal instead of `[]byte{...}`.

## Why not the emitter
Legacy builds an LLVM global with the bytes and a `{ptr, len, len}` initializer.
Doing the same in stage4 means a new SSA global and a slice initializer in the
emitter. The AST route reuses everything and keeps the change inside the
typechecker, at the cost of materialising the bytes as a literal - which is
exactly what the source did before, so it is no worse, and it unblocks the
p256_table.bin refactor.

## Verification
- `src/x/embedtest` with a 4-byte file, read back and compared.
- `crypto/ec/secp256k1`: its `bytepoints` table is currently EMPTY under
  stage4 (R134); after the change the BIP-340 vectors must still pass and the
  table must be non-empty.
- Then `nistec/p256_table.bin`.
