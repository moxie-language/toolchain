# Array declaration inventory

Measured by scanning `src/` and `pkg/` for `[LEN]T` in type position, with
string literals stripped and these excluded: doc prose (`[Identifier]`),
printf format indices (`%[1]s`), and matches whose element-type word is a
prose connective.

18 declarations in 5 files. What is left is not convertible today:
mlkem's extents are required by its generic helpers, tar's are the wire
layout its offset accessors write through, and syscall/js's zero-size guard
keeps Value one word for the wasm ABI. Each has its reason in
`docs/decisions.md`.


## src/syscall/js/js.mx

- line 32: `[0]func` - `_   [0]func()`

## src/crypto/internal/fips140/mlkem/field.mx

- line 124: `[n]fieldElement` - `type ringElement [n]fieldElement`
- line 127: `[n]fieldElement` - `func polyAdd[T ~[n]fieldElement](a, b T) (s T) {`
- line 135: `[n]fieldElement` - `func polySub[T ~[n]fieldElement](a, b T) (s T) {`
- line 145: `[n]fieldElement` - `func polyByteEncode[T ~[n]fieldElement](b []byte, f T) (ret0 []byte) {`
- line 163: `[n]fieldElement` - `func polyByteDecode[T ~[n]fieldElement](b []byte, off int32) (ret0 T, ret1 error) {`
- line 438: `[n]fieldElement` - `type nttElement [n]fieldElement`

## src/crypto/internal/fips140/mlkem/mlkem768.mx

- line 175: `[k]nttElement` - `t [k]nttElement`
- line 176: `[k * k]nttElement` - `a [k * k]nttElement`
- line 181: `[k]nttElement` - `s [k]nttElement`

## src/crypto/internal/fips140/mlkem/mlkem1024.mx

- line 122: `[k1024]nttElement` - `t [k1024]nttElement`
- line 123: `[k1024 * k1024]nttElement` - `a [k1024 * k1024]nttElement`
- line 128: `[k1024]nttElement` - `s [k1024]nttElement`

## src/archive/tar/format.mx

- line 168: `[blockSize]byte` - `type block [blockSize]byte`
- line 255: `[blockSize]byte` - `type headerV7 [blockSize]byte`
- line 267: `[blockSize]byte` - `type headerGNU [blockSize]byte`
- line 281: `[blockSize]byte` - `type headerSTAR [blockSize]byte`
- line 295: `[blockSize]byte` - `type headerUSTAR [blockSize]byte`
