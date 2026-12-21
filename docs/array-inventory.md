# Array declaration inventory

Measured by scanning `src/` and `pkg/` for `[LEN]T` in type position, with
string literals stripped and these excluded: doc prose (`[Identifier]`),
printf format indices (`%[1]s`), and matches whose element-type word is a
prose connective. This is the list the expurgation works against;
regenerate it rather than trusting a count in prose.

45 declarations in 19 files.


## src/x/sys/cpu/cpu.mx

- line 22: `[cacheLineSize]byte` - `type CacheLinePad struct{ _ [cacheLineSize]byte }`

## src/x/text/unicode/bidi/core.mx

- line 277: `[maxDepth + 1]level` - `embeddingLevelStack [maxDepth + 1]level`
- line 278: `[maxDepth + 1]Class` - `overrideStatusStack [maxDepth + 1]Class`
- line 279: `[maxDepth + 1]bool` - `isolateStatusStack  [maxDepth + 1]bool`

## src/x/net/dns/dnsmessage/message.mx

- line 1251: `[headerLen]byte` - `var hb [headerLen]byte`

## src/syscall/file_hosted.mx

- line 11: `[pathMax]byte` - `var buf [pathMax]byte`

## src/syscall/exec_linux.mx

- line 823: `[is64bit]int32` - `_ [is64bit]int32`
- line 832: `[128 - (6+is64bit)*4]byte` - `_ [128 - (6+is64bit)*4]byte`

## src/syscall/js/js.mx

- line 32: `[0]func` - `_   [0]func()`

## src/crypto/tls/cipher_suites.mx

- line 493: `[aeadNonceLength]byte` - `nonce [aeadNonceLength]byte`
- line 514: `[aeadNonceLength]byte` - `nonceMask [aeadNonceLength]byte`

## src/crypto/internal/fips140/bigmod/nat.mx

- line 1009: `[(1 << 4) - 1]*Nat` - `table := [(1 << 4) - 1]*Nat{`

## src/crypto/internal/fips140/nistec/p256.mx

- line 558: `[32]p256AffinePoint` - `type p256AffineTable [32]p256AffinePoint`
- line 585: `[43 * 32 * 2 * 4]uint64` - `var newTable [43 * 32 * 2 * 4]uint64`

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

## src/crypto/secp256k1/point.mx

- line 200: `[8]Point` - `points [8]Point`

## src/net/lookup.mx

- line 84: `[maxProtoLength]byte` - `var lowerProtocol [maxProtoLength]byte`
- line 118: `[maxPortBufSize]byte` - `var lowerService [maxPortBufSize]byte`

## src/net/http/server.mx

- line 755: `[copyBufPoolSize]byte` - `buf := [copyBufPoolSize]byte{}`

## src/net/http/h2_bundle.mx

- line 1196: `[1 << 10]byte` - `return (&[1 << 10]byte{})[:]`
- line 1198: `[2 << 10]byte` - `return (&[2 << 10]byte{})[:]`
- line 1200: `[4 << 10]byte` - `return (&[4 << 10]byte{})[:]`
- line 1202: `[8 << 10]byte` - `return (&[8 << 10]byte{})[:]`
- line 1204: `[16 << 10]byte` - `return (&[16 << 10]byte{})[:]`

## src/iter/iter.mx

- line 31: `[maps.Keys]returns` - `For instance, [maps.Keys] returns an iterator that produces the sequence`
- line 164: `[slices]packages.` - `most notably the [maps] and [slices] packages.`
- line 165: `[maps.Keys]returns` - `For example, [maps.Keys] returns an iterator over the keys of a map,`
- line 166: `[slices.Sorted]collects` - `while [slices.Sorted] collects the values of an iterator into a slice,`

## src/runtime/relocate.mx

- line 191: `[64]unsafe.Pointer` - `ptrs  [64]unsafe.Pointer`

## src/archive/tar/format.mx

- line 168: `[blockSize]byte` - `type block [blockSize]byte`
- line 255: `[blockSize]byte` - `type headerV7 [blockSize]byte`
- line 267: `[blockSize]byte` - `type headerGNU [blockSize]byte`
- line 281: `[blockSize]byte` - `type headerSTAR [blockSize]byte`
- line 295: `[blockSize]byte` - `type headerUSTAR [blockSize]byte`
