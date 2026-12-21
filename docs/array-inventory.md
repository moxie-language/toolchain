# Array declaration inventory

Measured by scanning `src/` and `pkg/` for `[LEN]T` in type position, with string
literals stripped, generic parameter lists skipped, and prose references called
out separately. Regenerate rather than trusting a count in prose.

**Zero array type declarations.** The scan's only matches are documentation
prose:

- `src/mime/multipart/multipart.mx:18` `[Reader.NextRawPart] limit`
- `src/mime/multipart/multipart.mx:19` `[Reader.ReadForm] limits`
- `src/iter/iter.mx:120` `[Seq2] types`

A second lens (`grep -E '\[[0-9A-Za-z_ +*.-]+\](byte|uint|int|bool|string|float|rune|unsafe\.Pointer)'`)
finds only `map[K]V`, which is a map, not an array.

## How each class was removed

| class | what it became |
| --- | --- |
| fixed-size local buffers (`[64]byte`, `[pathMax]byte`) | `[]byte{:n}` |
| value vectors in crypto (`chainhash.Hash`, `schnorr.Signature`, pubkeys) | slices, verified against NIST/SEC vectors |
| foreign-memory wire layout (tar's 512-byte records) | slices with `unsafe.Slice` offset accessors |
| tableau tables (`[8]Point`, bigmod's window) | slices allocated where the table is built |
| parallel stacks (`bidi`'s three `[maxDepth+1]`) | slices allocated with the stack |
| false-sharing padding (`x/sys/cpu`) | deleted; per-domain copies make it meaningless |
| ABI padding (`siginfo_t`) | `[]byte{:128}` byte region handed to the syscall |
| mlkem polynomials (`ringElement`, `nttElement`, `[k]` tables) | slices with destination-passing helpers, gated by ACVP vectors |
| `syscall/js` comparability guard | `_ func()`, per the owner's decision |

The two dead files that still carried array types (`chacha_arm64.mx`,
`p256_ordinv.mx`) were deleted: each duplicated a symbol its `_noasm` file
already provides, and both were excluded from the build.
