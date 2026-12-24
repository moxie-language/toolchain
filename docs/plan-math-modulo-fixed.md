# math/modulo and math/fixed: two integer families that carry their own rules

Status: proposal. Nothing in this document is implemented. Section 9 names the
gates; an API is not "done" until its gate is green under both compilers.

## 0. The unit, precisely

Two packages under `src/math`, no compiler change:

- `math/modulo`, package `modulo`, five widths of one generated type:
  `U64`, `U128`, `U256`, `U512`, `U1024`. Each is an unsigned integer of that
  width whose arithmetic is modulo 2^W. `U256` is the default and the crypto
  integer: hashes, keys, scalars, anything extracted from a 32-byte value. The
  other widths exist because a width is part of a value's identity, not a
  parameter of one type.
- `math/fixed`, package `fixed`, one generic type `Decimal[I, S]`: a signed
  fixed-point number over a signed backing integer `I` with a decimal scale
  `S`. `S = 0` is the integer form. This is the money type.

The problem being solved is placement, not the existence of `math/big`. `big`
stays, unchanged, and keeps its genuine non-crypto uses. What changes is that
code no longer reaches for it by default, because there is a named type that is
the default for the two jobs that were pulling it in: a 256-bit hash value and
a decimal amount.

A 256-bit signed fixed-point type gives up part of the range that a 256-bit
unsigned type has, so the two families are not two widths of one thing. They
differ in operation, not in a bit: modulus, overflow, shift and conversion
rules are all different, and no method on either accepts the other.

## 1. What is added, and what is untouched

Added:

| path | package | types |
|---|---|---|
| `src/math/modulo` | `modulo` | `U64`, `U128`, `U256`, `U512`, `U1024`, generated from one template |
| `src/math/fixed` | `fixed` | `Decimal[I, S]`, scale markers |

Not touched:

- `math/big` - no edit, no new dependency, no import of `modulo` or `fixed`.
- `crypto/ec/secp256k1` - the tree already ships full curve arithmetic
  (`FieldVal`, `ModNScalar`). It is not a model, not a dependency, and not
  changed here. `modulo` is deliberately not a field element: no prime, no
  reduction, no inverse.
- The compiler and runtime. Both packages are ordinary Moxie source. There is
  no wood-law mirror because neither side of the pair changes. If gate G0 fails
  (section 11), the fallback for `fixed` is a generator under `src/math/fixed`,
  still with no compiler change.

## 2. The two contracts, side by side

| decision | `modulo.U<W>` | `fixed.Decimal[I,S]` |
|---|---|---|
| value domain | 0 .. 2^W-1 | -2^(w-1) .. 2^(w-1)-1, interpreted as v / 10^s |
| width | compile-time, one of 64/128/256/512/1024 | compile-time, 32 or 64 |
| overflow | wraps; that is the definition | traps (panic), never wraps, never saturates |
| sign | none; no negative values exist | two's complement in the backing integer |
| right shift | logical only | not an operation |
| ordering | magnitude, one total order | signed order; comparison only within one type |
| division | floor quotient and remainder, exact | rounded to the scale, direction fixed by the type |
| scale | none | in the type, 0..18 decimal digits |
| conversion in | bytes, hex, decimal, uint64 | decimal text, whole integer, unscaled integer |
| conversion out | bytes, hex, decimal, uint64 | decimal text, unscaled integer |
| implicit conversion | none, including between widths | none |
| comparability | `==` and map keys | `==` and map keys |

Neither family has a flag. There is no signed variant of any `U<W>`, no
signedness parameter, and no runtime width. `Decimal` has no runtime scale
field: the scale is the type argument, so two values that can be combined
always have the same scale and the compiler knows it.

## 3. math/modulo

### 3.1 Widths, and why the limb count is generated rather than parameterised

The request is arbitrary limb counts, so that 64, 128, 512 and 1024 are
available at the caller's option. Four mechanisms were considered, and only one
survives.

1. **A value type parameter for the bit width.** This is the obvious shape and
   the grammar does not have it. A type parameter is a name list plus a
   constraint type: `TParamList []*Field` in `pkg/syntax/nodes.mx`, parsed by
   `paramList(..., true, ...)` in `pkg/syntax/parse_decl.mx`, and an
   instantiation argument is resolved as a type. `U[256]` therefore fails as
   "256 is not a type". There are no const generics, and adding them is a
   language change, not a library decision. Even with the grammar extended,
   the width would have nothing to bind to: N words need N fields, `[N]T` is
   not a type in Moxie (`docs/language.md`, "Array Types: there are none"), and
   a slice field gives up `==`, the zero value, fixed size and no allocation.
   A value parameter would name a width that cannot be laid out.

2. **A slice of limbs with a runtime length, reached through a variadic
   constructor with a 256 default (`New(size ...int32)`).** This is a `big.Int`
   with a smaller cap plus a friendlier call. `New(512)` cannot return a type
   whose width is 512 unless the width lives in the value, and once it does the
   value gives up everything the type exists for: `==` and map keys (a slice is
   not a value), the zero value as a usable zero, fixed size, no allocation per
   operation, and constant time in the operand. It also makes
   `New(512).Add(New())` a runtime error where the fixed types make it a
   compile error. The default only shortens the common call; it does not make
   the value's width part of its type. Rejected.

3. **A type parameter for the limb set, with the generic implementation
   calling word accessors on it.** A method on a struct must have a pointer
   receiver, so the accessors would be in the method set of `*W`, not `W`. The
   type argument would then be `*W`, the value would hold a pointer instead of
   limbs, and it would stop being comparable and self-contained. A value
   receiver on the limb struct is a compile error. Rejected.

4. **A generated table of widths.** Each width is a struct of N `uint64`
   fields with the full method set, produced by one template and one
   generator. The width is in the type name and the struct layout; there is no
   runtime width and no pointer. This is the mechanism.

The table is `64, 128, 256, 512, 1024` (N = 1, 2, 4, 8, 16 words). Moxie has no
arrays, so the limbs are N named fields, emitted by the generator:

```moxie
type U256 struct {
	w0 uint64 // least significant
	w1 uint64
	w2 uint64
	w3 uint64
}
```

The same template emits the constants `U256Bits = 256` and `U256Bytes = 32`,
and the unexported accessors:

```moxie
func (x *U256) word(i int32) (v uint64) {
	switch i {
	case 0:
		return x.w0
	case 1:
		return x.w1
	case 2:
		return x.w2
	case 3:
		return x.w3
	}
	panic("modulo: U256: word index")
}

func (x *U256) setWord(i int32, v uint64) { /* the same switch, writing */ }
```

Every algorithm in the template is written against `word(i)` and `setWord(i,
v)` with `N` as a constant, so the algorithm bodies are width-agnostic text and
only the type name, the field list, the switch and the two constants change per
output. The index is a loop counter, never a value, so the dispatch is not a
timing channel; it is a performance cost, recorded in R6. The shift and divide
loops bound their indices before the accessor, so the accessor's panic is
unreachable by construction.

The generator lives at `src/math/modulo/internal/gen`, reads
`template.mx.txt`, and writes `u64.mx` through `u1024.mx` plus one test file per
width. The generated files carry a `DO NOT EDIT` header and the command that
produced them. Regeneration is the only way to change them, and the gate is
`git diff --exit-code src/math/modulo` after a regeneration: if the committed
output does not match the template, the build is red.

Adding a width later is one row in the generator's table and one regeneration.
Removing one is the same. The set is closed in the sense that it is not
extended by an API at a call site, and open in the sense that the maintainer
adds a width with a one-line change and a full conformance run.

**The width is identity, not taste.** A 512-bit digest cannot be a 256-bit
value, and a 1024-bit field element cannot be an 8-word one. This is the
difference between a width and the signedness flag the brief rejects: with a
flag, both answers are plausible for the same value; with a width, the value
has one width and the type says it.

**No cross-width methods.** A `U256` product does not become a `U512` through a
constructor, because that would be an N x N matrix of conversion rules. The
byte form is the bridge, and it composes:

```moxie
hi, lo := a.MulWide(b)
var p modulo.U512
err := p.SetBytesBE(hi.BytesBE() | lo.BytesBE())
```

`SetBytesBE` on the target width accepts up to that width's bytes, and `|` is
one statement, one buffer. Down-conversion is `Low64` or `Uint64`, both
explicit.

### 3.2 Representation

For width W, N = W/64, and the type is N `uint64` fields, least significant
first. Per type:

```moxie
// U256Bits and U256Bytes are the width in bits and in bytes.
U256Bits = 256
U256Bytes = 32
```

Invariants, per width:

- every value is the unique N-word little-endian encoding of one integer in
  0 .. 2^W-1; no redundant encodings, no normalisation step;
- the zero value is 0 and is usable without construction;
- the type holds no slice, pointer, interface or type parameter, so a value
  crossing a spawn channel is copied by extent and needs no `cap` tag;
- `==` compares the N words, which is value equality, and the type is a valid
  map key;
- the word width is 64, not the 26-bit layout of `secp256k1.FieldVal`. That
  layout allows lazy carry and cheap reduction mod p; `U<W>` has no p, so it
  needs neither. Carries use `bits.Add64`, products `bits.Mul64`, and
  truncation to W bits is dropping the words above N-1.

`MulWide` computes the product column by column with a three-word accumulator,
so it needs no scratch buffer and does not allocate. `DivMod` restores one bit
per iteration into a remainder held in local values of the same type. Neither
needs a slice.

### 3.3 The API

The method set is identical on every width; the signatures below are shown for
`U256` and the name changes with the type. The generated test for each width
asserts the same behaviour, so an accidental divergence between widths is a
test failure, not a review question.

Construction is by receiver, not by package function. Five widths cannot share
a `FromBytesBE` that returns "the" type, and a free function named per width
would multiply the constructor surface by five. The receiver is the anchor, as
it is in `big.Int`. On error the receiver is unchanged. All decoders return an
error rather than truncating or guessing.

```moxie
// SetBytesBE decodes a big-endian unsigned integer of 0 to 32 bytes. An empty
// slice decodes to zero, which is what a numeric byte decoder must do and what
// makes *big.Int.Bytes() round-trip through this method.
func (x *U256) SetBytesBE(b []byte) (err error)

// SetBytesLE is the same for little-endian protocols.
func (x *U256) SetBytesLE(b []byte) (err error)

// SetDecimal accepts 1 or more ASCII digits, optional leading zeros, no sign,
// no whitespace, no underscores, no prefix. The value must be < 2^256.
func (x *U256) SetDecimal(s string) (err error)

// SetHex accepts 1 to 64 hex digits, either case, no 0x prefix, no whitespace,
// no underscores.
func (x *U256) SetHex(s string) (err error)

// SetUint64 sets the low word and zeroes the rest.
func (x *U256) SetUint64(v uint64)

// SetMax sets 2^256 - 1. The zero value is already 0.
func (x *U256) SetMax()
```

There is no `Zero` or `One`: the zero value is 0, and `SetUint64(1)` is one.
Construction is the one place where a method writes its receiver, because the
receiver is the type anchor; arithmetic never does, because there the operand
and the receiver can alias and value-in, value-out is the rule.

Arithmetic. Every method takes the receiver by pointer because Moxie requires
pointer receivers on structs; no method writes through a pointer argument, so
`x.Add(x)` is legal and doubles.

```moxie
// Add returns x + y mod 2^256.
func (x *U256) Add(y U256) (z U256)

// Sub returns x - y mod 2^256.
func (x *U256) Sub(y U256) (z U256)

// Mul returns the low 256 bits of x * y.
func (x *U256) Mul(y U256) (z U256)

// MulWide returns the full 512-bit product.
func (x *U256) MulWide(y U256) (hi U256, lo U256)

// DivMod returns floor(x / y) and x - q*y. It panics if y is zero.
func (x *U256) DivMod(y U256) (q U256, r U256)

// Neg returns 2^256 - x, and zero for zero.
func (x *U256) Neg() (z U256)

func (x *U256) And(y U256) (z U256)
func (x *U256) Or(y U256) (z U256)
func (x *U256) Xor(y U256) (z U256)
func (x *U256) Not() (z U256)

// Shl returns x * 2^n mod 2^256. n >= 256 gives zero.
func (x *U256) Shl(n uint32) (z U256)

// Shr is a logical right shift: floor(x / 2^n). n >= 256 gives zero.
// There is no arithmetic right shift on this type, and no operation that
// introduces high bits from a sign that does not exist.
func (x *U256) Shr(n uint32) (z U256)
```

Comparison and inspection.

```moxie
// Cmp returns -1, 0 or +1, ordering by magnitude.
func (x *U256) Cmp(y U256) (c int32)

func (x *U256) IsZero() (b bool)

// Bit returns 0 or 1 for bit i, least significant bit numbered 0.
// i >= 256 returns 0.
func (x *U256) Bit(i uint32) (b uint32)

// BitLen returns the number of significant bits; zero for zero.
func (x *U256) BitLen() (n int32)
```

Conversion and text.

```moxie
// Low64 returns the low 64 bits. Truncation, named.
func (x *U256) Low64() (v uint64)

// Uint64 returns the value and whether it fits in 64 bits.
func (x *U256) Uint64() (v uint64, ok bool)

// BytesBE returns exactly 32 bytes, big-endian. This is the canonical form.
func (x *U256) BytesBE() (b []byte)

// BytesLE returns exactly 32 bytes, little-endian, for protocols that require
// that order. It is not the canonical form.
func (x *U256) BytesLE() (b []byte)

// Hex returns exactly 64 lowercase hex digits, no prefix.
func (x *U256) Hex() (s string)

// String returns the decimal form, 1 to 78 digits. U256 satisfies
// fmt.Stringer.
func (x *U256) String() (s string)
```

Codec.

```moxie
// MarshalBinary returns the 32-byte big-endian form. It is BytesBE with the
// error slot the interface requires; the error is always nil.
func (x *U256) MarshalBinary() (b []byte, err error)

// UnmarshalBinary accepts exactly 32 bytes, big-endian. It is the strict
// decoder; SetBytesBE is the integer decoder that also accepts shorter
// values. On error the receiver is unchanged.
func (x *U256) UnmarshalBinary(b []byte) (err error)
```

That is 30 members per width, plus the two constants. Usage, in the shape the
type exists for:

```moxie
var h modulo.U256
if err := h.SetBytesBE(digest); err != nil { return err }   // 32-byte hash
top := h.Shr(248)
bucket := int32(top.Low64())              // top 8 bits, no sign extension
```

### 3.4 Semantics that are easy to get wrong

- **Wrap is silent and total.** `Add`, `Sub`, `Mul`, `Neg`, `Shl`, `And`, `Or`,
  `Xor`, `Not` have no error case and no panic. This is the type's definition,
  not a policy.
- **No panic on shift counts.** `Shl(300)` on a `U256` is multiplication by
  2^300 mod 2^256, which is zero. A shift count is data, and a data value must
  not kill the process.
- **`DivMod` panics on a zero divisor**, with the text
  `modulo: U256: DivMod by zero`. This matches `math/big.Int.Quo`, which also
  panics on a zero divisor. There is no error return: a zero divisor in a
  wrapping ring is an invalid operation, not an arithmetic result, and every
  caller handling an impossible error would be noise.
- **`DivMod` is the only division.** There is no `Div` and no `Mod`. One call
  produces both, which removes the duplicate-division decision and the
  `Div`-then-`Mod` aliasing question.
- **`Neg` maps zero to zero.** 2^256 - 0 is 2^256, which is 0 mod 2^256.
- **`Low64` truncates, `Uint64` checks.** Both names state which they do.
  There is no conversion that silently drops bits under a neutral name, and
  there is no method that moves between widths.
- **Bytes are decoded, not coerced.** Anything longer than the width's byte
  count is an error, never a silent low-half read.
- **Setters overwrite.** `SetBytesBE`, `SetBytesLE`, `SetDecimal`, `SetHex`,
  `SetUint64` and `SetMax` replace the receiver entirely and leave it unchanged
  on error. They are not arithmetic and have no aliasing case.

### 3.5 Constant time

The claim is precise: every value operation is branch-free in its operands.

- Constant time in both operands: `Add`, `Sub`, `Mul`, `MulWide`, `DivMod`,
  `Neg`, `And`, `Or`, `Xor`, `Not`, `Cmp`, `IsZero`, `Bit`, `BitLen`.
- Constant time in the value, not in the count: `Shl`, `Shr`. A shift count
  that is itself secret leaks through the code path that selects words. The
  documentation says shift counts are public.
- Not constant time, and must not see secrets: `BytesBE`, `BytesLE`, `Hex`,
  `String`, `SetDecimal`, `SetHex`, `SetBytesBE`, `SetBytesLE`,
  `MarshalBinary`, `UnmarshalBinary`.
- `DivMod`'s zero check branches on whether the divisor is zero. That leaks one
  bit and then aborts the process, so it is not a usable channel.

`DivMod` is bitwise restoring division: `Bits()` iterations, each a word-wise
subtract and a mask-select, no data-dependent branch. It is slower than Knuth D
and it costs the same for every input. Speed is not the claim; a constant-time
crypto integer is. Knuth D can replace it behind the same signature if a caller
measures the difference.

`BitLen` is a fixed loop over the words with a mask, not a branch on the first
non-zero word.

### 3.6 Errors

Errors are values, created with `errors.New`, and each names the type, the
function, the input, and the rule. No error is a bare "invalid input".

```
modulo: U256: SetHex: 65 digits, want 1..64
modulo: U256: SetHex: invalid digit 'g' at 12
modulo: U256: SetDecimal: invalid character 'x' at 3
modulo: U256: SetDecimal: overflow: value above 2^256-1
modulo: U256: SetBytesBE: 33 bytes, want 0..32
```

## 4. math/fixed

### 4.1 Parameterisation, and the language constraint behind it

The type is parameterised by width and scale: `Decimal[I, S]` where `I` is the
backing integer type and `S` is the scale. Scale 0 is the integer form, so an
integer is not a separate concept.

Moxie has type parameters but no value parameters, and a method on a scalar or
struct type must have a pointer receiver (`docs/language.md`, the receiver rule
in the methods section). A scale therefore cannot be a constant type argument,
and it cannot be a value receiver on a scalar marker. It is carried the only way
the type system allows: a phantom type argument whose method returns the
constant.

```moxie
package fixed

// Int is the set of backing widths.
type Int interface {
	~int32 | ~int64
}

// Scale is the decimal scale of a Decimal. Digits is the number of decimal
// digits in the fraction, 0 to 18.
type Scale interface {
	Digits() (n int32)
}

// Scale markers. The type argument is the pointer to the marker because a
// method on a struct requires a pointer receiver; the pointer is never
// allocated, never dereferenced, and carries no state.
type Scale0 struct{}
type Scale2 struct{}
type Scale3 struct{}
type Scale4 struct{}
type Scale6 struct{}
type Scale8 struct{}
type Scale18 struct{}

func (s *Scale0) Digits() (n int32) { return 0 }
func (s *Scale2) Digits() (n int32) { return 2 }
func (s *Scale3) Digits() (n int32) { return 3 }
func (s *Scale4) Digits() (n int32) { return 4 }
func (s *Scale6) Digits() (n int32) { return 6 }
func (s *Scale8) Digits() (n int32) { return 8 }
func (s *Scale18) Digits() (n int32) { return 18 }

// MaxScale is the largest supported scale, in decimal digits. It is 18 because
// the half-divisor test in the rounding step compares twice the remainder with
// the divisor, and 2*(10^18-1) is the largest such value that fits in uint64.
// 10^19 fits, but twice it does not, and a scale that breaks the comparison is
// not worth the extra digit.
MaxScale = 18
```

A caller names its own money type at its own scale, in its own package:

```moxie
type Money = fixed.Decimal[int64, *fixed.Scale2]
```

Aliases are shorthand, not structure: a struct field can also be declared
`fixed.Decimal[int64, *fixed.Scale2]` directly.

The scale set is open without the library growing. A caller that needs 4
decimal places declares a marker in its own package:

```moxie
type Scale4 struct{}
func (s *Scale4) Digits() (n int32) { return 4 }
```

That is the whole extension procedure. There is no registration, no table, and
no runtime lookup.

Gate G0 exists because this construction stacks five language features:
pointer type arguments (used by `ecdh.Curve[*nistec.P224Point]`), a method-only
constraint, a call to that method through a type-parameter value (used by
`ecdh.GenerateKey`), a nil receiver for that call, and an alias to an
instantiated generic type. The first three are documented or used in the tree.
The nil receiver and the alias are not exercised anywhere, and a struct `==`
used as a map key is assumed rather than demonstrated. M0 decides all three.

### 4.2 Representation

```moxie
// Decimal is a signed fixed-point number. Its value is v / 10^Digits(), and v
// is the backing integer. The zero value is 0.
//
// Decimal is comparable: two values of the same type have the same scale, so
// == is value equality and a Decimal is a valid map key.
type Decimal[I Int, S Scale] struct {
	v I
}
```

- Width is `I`: 32 or 64 bits. There is no 128-bit backing integer type in the
  tree, so a 128-bit fixed type needs its own limb multiply and narrowing
  logic. That is a second addition with its own contract, not a parameter
  value, and it is listed as deliberately absent in section 7. With a 32-bit
  backing, scales above 9 leave no whole numbers, so the useful combinations
  are (32, 0..9) and (64, 0..18).
- Scale is `S`, 0 to 18. Above 18 is a defect in the marker and traps with
  `fixed: scale above 18`.
- The value is not normalised and needs no normalisation: every `v` is in
  range by construction, because every operation that could leave the range
  traps.
- `Decimal` holds no references. A value crossing a spawn channel copies by
  extent and needs no `cap` tag.
- Not constant time in any operation, and not for secrets. It is a money type.

### 4.3 The API

Construction and text.

```moxie
// SetInt sets d to the whole number i, exactly. It traps if i * 10^s does not
// fit the backing width.
func (d *Decimal[I, S]) SetInt(i I)

// SetUnscaled stores v as the raw backing integer. This is the storage form,
// not a value: SetUnscaled(1234) at scale 2 is 12.34.
func (d *Decimal[I, S]) SetUnscaled(v I)

// Unscaled returns the raw backing integer. This is the only serialisation
// interface the type has; see 4.5.
func (d *Decimal[I, S]) Unscaled() (v I)

// SetString parses a decimal numeral into d. On error d is unchanged.
// Grammar: '-'? digit+ ('.' digit{1..s})? with no other characters. Fewer
// fractional digits than s are zero-extended; more are an error, not a
// rounding. The integer part must not overflow the type at scale s.
func (d *Decimal[I, S]) SetString(text string) (err error)

// String returns the canonical decimal form: '-'? digit+ ('.' digit{s})? with
// exactly s fractional digits when s > 0. Zero is "0" at scale 0 and "0.00"
// at scale 2. SetString(String()) is the identity.
func (d *Decimal[I, S]) String() (out string)
```

Arithmetic. Binary operations only exist between two values of the same type;
a different scale is a different type and does not compile.

```moxie
func (d *Decimal[I, S]) Add(y Decimal[I, S]) (z Decimal[I, S])
func (d *Decimal[I, S]) Sub(y Decimal[I, S]) (z Decimal[I, S])

// Mul returns d*y, exact to the scale: the full product has scale 2s, and the
// result keeps scale s by dividing by 10^s with the type's rounding rule.
func (d *Decimal[I, S]) Mul(y Decimal[I, S]) (z Decimal[I, S])

// Div returns d/y scaled: d*10^s / y, rounded by the type's rule. It traps if
// y is zero.
func (d *Decimal[I, S]) Div(y Decimal[I, S]) (z Decimal[I, S])

func (d *Decimal[I, S]) Neg() (z Decimal[I, S])
func (d *Decimal[I, S]) Abs() (z Decimal[I, S])
```

Comparison.

```moxie
func (d *Decimal[I, S]) Cmp(y Decimal[I, S]) (c int32)  // -1, 0, +1
func (d *Decimal[I, S]) Sign() (s int32)                // -1, 0, +1
func (d *Decimal[I, S]) IsZero() (b bool)
```

Scale change is a type change, and the only function that performs it.

```moxie
// Rescale converts x to another scale. Raising the scale multiplies by
// 10^(P-S) and traps on overflow. Lowering it divides by 10^(S-P) with the
// type's rounding rule. It is a free function because a method cannot take its
// own type parameters; call it with explicit type arguments:
//
//     y := fixed.Rescale[int64, *fixed.Scale2, *fixed.Scale8](x)
func Rescale[I Int, S Scale, P Scale](x Decimal[I, S]) (out Decimal[I, P])
```

That is the whole package: 2 construction methods, 1 accessor, 2 text methods,
6 arithmetic methods, 3 comparison methods, 1 free function, 7 scale markers.
There is no `Set`: assignment copies a struct, and a method that only copies is
surface without a decision.

Usage:

```moxie
type Money = fixed.Decimal[int64, *fixed.Scale2]
type Quote = fixed.Decimal[int64, *fixed.Scale4]

var price Money
if err := price.SetString("19.99"); err != nil { return err }
var qty Money
qty.SetInt(3)
total := price.Mul(qty)          // 59.97, exact

var eurusd Quote
if err := eurusd.SetString("1.0854"); err != nil { return err }
```

### 4.4 Rounding, overflow, and traps

One rounding rule, one overflow policy, both fixed by the type. No call site
chooses either.

**Rounding: nearest, ties away from zero.** It applies in exactly three places:
`Mul`, `Div`, and `Rescale` when lowering the scale. The magnitude is computed
exactly, the remainder is compared with half the divisor, and the magnitude is
incremented when it is at least half. Symmetric for negative values, so
-0.005 rounds to -0.01.

**Scale 0 is rounded division, not truncated division.** `Decimal[int64,
*Scale0].Div` returns 7/2 as 4. This is the honest consequence of one rule for
the type: `Div` is "divide and keep scale s", and at s = 0 that is a rounded
integer quotient. A caller that needs truncation is asking for a different
operation on a different type, and the way to say that is to leave the type:
`d.Unscaled() / y.Unscaled()` is the explicit truncating division, with the
loss visible at the call site. The library does not ship a second division
whose name the reader has to notice.

**Overflow traps.** `Add`, `Sub`, `Mul`, `Div`, `Neg`, `Abs`, `Rescale` and
`SetInt` panic rather than wrap or saturate. The two alternatives were
considered and rejected: wrapping is what the type exists to prevent, and
saturation silently reports a wrong amount as a correct one. A money program
that overflows has a value-model defect, and the tree's rule is fail loud.

The check is width-correct without knowing the width at compile time. `Add` and
`Sub` are performed in `int64` and their overflow is detected by the sign rule.
`Mul`, `Div` and `Rescale` compute their magnitude exactly in 128 bits. In
every case the result is then narrowed to `I` and widened back, and a mismatch
is an overflow of the narrower width. The same code therefore enforces the
int32 and the int64 range.

Panic texts, all fixed strings:

```
fixed: Add overflow
fixed: Sub overflow
fixed: Mul overflow
fixed: Div by zero
fixed: Div overflow
fixed: Neg overflow
fixed: Abs overflow
fixed: SetInt overflow
fixed: Rescale overflow
fixed: scale above 18
```

`Neg` and `Abs` trap only at the minimum value of the width, which has no
positive counterpart.

### 4.5 Text and wire form

`String` and `SetString` are the text form, and they round-trip. There is no
JSON and no `MarshalBinary`.

The reason is that a serialized fixed-point number without its scale is
ambiguous, and the scale is part of the type, not part of the value: a wire
format cannot transmit it implicitly. Serialisation is therefore the protocol's
business, and the library exposes the raw integer (`Unscaled`, `SetUnscaled`)
so a protocol can encode `(unscaled, scale)` or `(unscaled, currency)` with the
scale stated in its own specification. A `MarshalBinary` that emitted only the
backing integer would create exactly the "which scale was this" decision the
type exists to remove.

Inside one binary, a `Decimal` crossing a spawn channel is handled by the
structural codec: the type is a concrete instantiation with one integer field,
the receiving end knows the type, and the scale is not lost.

There is no negative zero: "-0" parses to 0, and `String` never emits "-0".
Fractional digits beyond the scale are an error rather than a rounding, so
`SetString` cannot silently lose precision.

Invalid text is an error, and the error names the reason:

```
fixed: SetString: empty input
fixed: SetString: invalid character '+' at 0
fixed: SetString: 3 fractional digits, want at most 2
fixed: SetString: overflow at scale 2
```

### 4.6 The scale markers

The seven markers are notation, not policy. They spell the scales that occur
often enough to name: 0 for integers, 2 for currencies with minor units (and
for yen-quoted FX, which is quoted to two), 3 for the currencies that have
three, 4 for FX quotes, where the fourth decimal is a pip, 6 and 8 for crypto
amounts that are still money, 18 for wei-scale tokens, where an int64 holds
about nine units. None of them carries a rounding or overflow difference; those
are properties of `Decimal`.

4 is in the set because it has a named job, not because it is a round number.
Any scale from 0 to 18 is expressible without a marker, so a caller outside FX
that needs 5 declares its own; the marker exists where the convention has a
name and a community that will otherwise redefine it.

The library deliberately does not ship a `Money` type. A standard `Money` at
scale 2 would bake one currency convention into the standard library and answer
the "which scale" question by default, which is the decision the type was
supposed to force into the declaration.

## 5. No conversion between the families, and no bridge to big

- No method on any modulo width accepts or returns a `Decimal`, and nothing on
  `Decimal` accepts or returns a modulo type.
- No method on one modulo width accepts or returns another modulo width. The
  byte form is the only bridge, and it composes through `|`; a matrix of
  cross-width constructors would be one conversion rule per pair.
- No shared alias, no `unsafe` conversion, no reflection (there is none).
- The only bridge from either family to arbitrary precision is the explicit
  byte form: `BytesBE()` into `big.Int.SetBytes`, and `big.Int.Bytes()` into
  `SetBytesBE` after a `Sign() >= 0` check, because `Bytes` returns a
  magnitude and would drop a minus sign. There is no import of `math/big` from
  either package, so importing `modulo` does not link `big`, and `big` cannot
  reach these types by default. The bridge is two public calls at the call
  site, with the sign and length checks visible at that site.
- `fixed` has no bridge at all. An amount that needs arbitrary precision is a
  defect in the amount model, and the way to say so is to convert the decimal
  text explicitly, not to widen the type quietly.
- Isolation is not a build tag and not a submodule. `math/big` stays where it
  is; what changes is that no default path leads through it. The import graph
  runs one way only: nothing in `math` imports `modulo` or `fixed`, and neither
  imports `big`.

## 6. The addition test, applied

The rule: an addition is justified when it deletes more decisions than it
introduces, and a disambiguation must remove a case rather than add an operator.

Each modulo width removes:

- which integer type represents a hash or key value of that width;
- whether `>>` on that value sign-extends;
- whether an operand may alias the receiver;
- whether the value is comparable or needs a byte comparison;
- whether a byte decoder accepts a prefix, an underscore, or an odd length;
- whether the value has the width the protocol says it has, because the width
  is in the type.

The width table introduces one choice, "which width", and it is answered by the
value's identity rather than by preference. It adds no conversion rule between
widths: the byte form is the only bridge.

It introduces no conversion rule from bytes or text either: `BytesBE` and
`SetDecimal` are a decoder and an encoder with one stated contract each, and
nothing is implicit.

`fixed.Decimal` removes:

- which integer type represents money;
- where the decimal point is, per value and per call site;
- which way rounding goes;
- what happens at the edge of the range;
- whether two amounts with different scales can be added by accident.

It introduces no conversion rule between scales: `Rescale` is a type change
that must be written, and the scale is in the type.

Every member that survives is either one of the decisions above or a primitive
that cannot be composed from the others (`DivMod` produces the pair in one pass,
`MulWide` produces the high half, `Unscaled` is the storage form). Members that
are neither are in section 7.

## 7. Deliberately absent

`modulo`, each rejected with its reason:

| absent | reason |
|---|---|
| a slice-backed arbitrary-width type | Gives up `==`, map keys, the zero value, fixed size, no allocation, and constant time, and brings back a runtime width. This is `big.Int` with a smaller cap. |
| a runtime width field | A width that can disagree with the type is a flag by another name. |
| a variadic `New(size ...int32)` | The size would live in the value; see 3.1 mechanism 2. `U256` is the default by being the type you name. |
| widths outside the table | Added by one generator row and a regeneration, not by an API. The set stays closed until a caller has the job. |
| cross-width constructors | The byte form composes through `|`; an N x N matrix of conversion rules does not. |
| `Exp`, `Inverse`, `Sqrt`, `Gcd` | Not operations on Z/2^W; they are operations on a field or a group, and each drags in a modulus the type does not have. |
| `Float64`, `Float32` | A 256-bit integer does not fit a float, and a silent conversion is the decision this type removes. |
| `SetString(s, base)` | One function, one grammar. `SetDecimal` and `SetHex` are the two grammars, both total and both named. |
| free constructors (`FromBytesBE`, `ParseHex`) | With five widths a package function has no type to return, and a per-width family multiplies the names by five. The receiver is the anchor. |
| signed wrapper, `Abs`, `Sign` | There is no sign. A method returning 0 or 1 for a sign would be a fiction. |
| arithmetic right shift | The decisive omission. It cannot exist without a sign, and its absence is the reason the type is unsigned. |
| in-place mutators (`AddInto`, `Set`, `Zero`) | Two forms of one operation reintroduce the aliasing question `big.Int` documents per method. Value in, value out. |
| `Div`, `Mod` | `DivMod` produces both, once. |
| JSON, text codec | The binary form is canonical; JSON is a protocol decision, not a stdlib one. |
| `math/big` methods | `big` is isolated and reached by explicit byte conversion, not by an import edge. |

`fixed`, each rejected with its reason:

| absent | reason |
|---|---|
| `Set` | Assignment already copies a struct. A method that only copies is surface without a decision. |
| runtime scale field | Moves the scale decision from the type to construction, and makes `==` compare representations. |
| saturating variant | A second overflow policy is a second type, and saturated money is a wrong amount reported as right. |
| truncating-division variant | One rounding rule for the type. Truncation is reachable explicitly via `Unscaled()`. |
| `MulInt`, `DivInt` | `Mul` by a scale-0 value is exact and already expressible; a second multiplication adds a name to check. |
| float conversions | Binary floating point cannot represent the values exactly; that is the problem. |
| `MarshalBinary` | A fixed-point number without its scale is ambiguous; see 4.5. |
| `Money` alias | One currency convention chosen by the library, on the caller's behalf. |
| 128-bit backing | Needs a limb multiply and a 128-bit intermediate; a later addition with its own contract, not a parameter value. |
| currency code field | The type is the scale, not the currency. A currency code is protocol state. |
| percentages, allocation, splitting | Domain algorithms. Splitting an amount requires a remainder-allocation policy, which is a call-site decision and does not belong in the number. |

## 8. Test plan

Every claim in sections 3 and 4 is exercised by one of these. `math/big` appears
in the test files as an oracle; that is the one justified use of arbitrary
precision in this change, and it does not appear in either package's source.

### 8.1 The generated per-width suite

One template, five test files, one suite each. The suite is identical except
for the type name and the width, so the suite is written once and generated,
not copied by hand.

- **Vectors.** 0, 1, 2, 2^63, 2^64-1, 2^64, 2^(W/2)-1, 2^(W/2), 2^(W-1),
  2^(W-1)-1, 2^W-1, plus 64 values from a splitmix64 sequence with a fixed
  seed. No entropy dependency.
- **Round trip.** `SetHex` / `Hex`, `SetDecimal` / `String`,
  `SetBytesBE` / `BytesBE`, `SetBytesLE` / `BytesLE`, `MarshalBinary` /
  `UnmarshalBinary`.
- **Arithmetic against the oracle.** For every pair in the vector set, compare
  `Add`, `Sub`, `Mul`, `MulWide`, `DivMod`, `Shl`, `Shr`, `And`, `Or`, `Xor`,
  `Not`, `Neg`, `Cmp`, `Bit`, `BitLen` with a `big.Int` computation reduced
  mod 2^W (and mod 2^(2W) for `MulWide`).
- **Word boundaries.** Shifts at 0, 1, 63, 64, 65, W-1, W, W+1, and one word
  past the top; `DivMod` with dividend below, equal to, and at max relative to
  the divisor.
- **Comparability.** Each width as a map key, and `==` between two decodings of
  the same bytes. The same test for `Decimal`. If the compiler has no struct
  equality, this is the finding that M0 exists to produce.
- **Rejections.** Byte input one over the width, hex input one digit over,
  "0x" prefix, underscore, empty decimal, decimal overflow.

### 8.2 `src/math/fixed/fixed_test.mx`

- **Text round trip at every shipped scale**, including negative values,
  zero, the minimum and maximum of both widths, and values with fewer
  fractional digits than the scale.
- **Rounding table at scale 2**: 0.005, 0.015, 0.025, -0.005, -0.015, 1.00/3,
  2.00/3, 1.00/2, 3.00/2, and the same at scale 0 (7/2 = 4, -7/2 = -4).
- **Property test against the oracle.** For random int64 pairs and scale 2,
  `Mul`, `Div` and `Rescale` equal an exact rational computation rounded half
  away from zero, done in `big.Rat` or `big.Int`.
- **Overflow.** Each trapping operation at the boundary and one past it:
  max + 1, min - 1, min negated, max * 2, and `SetInt` at the edge of the
  width for each scale.
- **Comparison and use.** `Cmp`, `Sign`, `IsZero`, `==` on equal values, map
  key.
- **Rejections.** Mixed scales in `Add` and `Cmp` (compile-time), a `SetString`
  with an exponent, a sign, a trailing point, too many fractional digits, and
  one that overflows.

### 8.3 Feature fixtures

The feature harness is the merge gate: each case is compiled by both compilers,
run twice, and compared with the other compiler.

```
tests/features/modulo/roundtrip/main.mx        + expect (U256)
tests/features/modulo/widths/main.mx           + expect (U64 and U1024 in one program)
tests/features/modulo/divzero/main.mx          //:expect-panic modulo: U512: DivMod by zero
tests/features/fixed/rounding/main.mx          + expect
tests/features/fixed/overflow/main.mx          //:expect-panic fixed: Add overflow
tests/features/fixed/mixed_scale/main.mx       + reject (the type error text)
tests/features/fixed/frame/main.mx             + expect (a Decimal over a channel)
```

The `widths` case is the one that proves a program can hold two widths at once
and that neither drifts from the template. The `frame` case proves the
structural codec handles an instantiated generic struct with no `cap` tag and
no custom codec.

## 9. Milestones and gates

Order is fixed. A later milestone does not start until its predecessor's gate
is green.

| # | work | gate |
|---|---|---|
| M0 | compile probe: pointer type argument, method-only constraint, nil-receiver call through a type parameter, alias to an instantiation, struct `==` and map key | feature case `fixed/probe` compiles and runs under A and B |
| M1 | generator: template, width table, constants, word accessors, emitted tests | regeneration produces no diff; `U64` and `U1024` compile |
| M2 | core: add, sub, mul, mulwide, neg, bit ops, shifts, cmp, bitlen | `modulo/widths` + the oracle suite for those methods, all five widths |
| M3 | divmod (branchless restoring) | `modulo/divzero` + the oracle suite with division, all five widths |
| M4 | decoders, text, bytes, codec, errors | `modulo/roundtrip` + per-width rejection cases |
| M5 | `fixed`: type, markers, SetInt, SetUnscaled, Unscaled, add, sub, neg, abs, cmp | `fixed/rounding` first half |
| M6 | `fixed`: mul, div, rescale, rounding, traps | `fixed/rounding`, `fixed/overflow` |
| M7 | `fixed`: SetString, String, errors | round-trip test at all scales |
| M8 | package docs, `decisions.md` rows, `docs/README.md` index row | review |

Gate commands, in order:

```
tests/features/run.sh --case fixed/probe
git -C . diff --exit-code src/math/modulo        # after the M1 regeneration
tests/features/run.sh --feature modulo
tests/features/run.sh --feature fixed
moxie test ./src/math/modulo
moxie test ./src/math/fixed
```

The first four are the merge gate. The last two are the regression gate and are
currently blocked for a reason unrelated to these packages: `moxie test`
compiles the test harness through `pkg/mxregexp`, which aborts under the 1 GB
box (measured 2026-12-24, exit 134, arena live 3.2 GB, compiling
`(*parser).classFrag`). That is a compiler-package problem, not a reason to
weaken this plan; it is recorded in section 11 and does not block the feature
harness.

## 10. Files

```
docs/plan-math-modulo-fixed.md          this document; add its row to docs/README.md
src/math/modulo/doc.mx                  package doc
src/math/modulo/internal/gen/gen.mx     reads the template, writes the five widths
src/math/modulo/internal/gen/template.mx.txt
src/math/modulo/u64.mx                  generated
src/math/modulo/u128.mx                 generated
src/math/modulo/u256.mx                 generated
src/math/modulo/u512.mx                 generated
src/math/modulo/u1024.mx                generated
src/math/modulo/u64_test.mx             generated
src/math/modulo/u128_test.mx            generated
src/math/modulo/u256_test.mx            generated
src/math/modulo/u512_test.mx            generated
src/math/modulo/u1024_test.mx           generated
src/math/fixed/doc.mx                   package doc
src/math/fixed/fixed.mx                 type, markers, arithmetic, text
src/math/fixed/fixed_test.mx            unit tests, big.Int/big.Rat as oracle
tests/features/modulo/{roundtrip,widths,divzero}/
tests/features/fixed/{probe,rounding,overflow,mixed_scale,frame}/
```

No build-file change, no dependency, no `MANIFEST` entry. Both packages import
only `math/bits`, `errors`, `strconv`.

## 11. Risks and the fallback

**R1. The `fixed` marker construction is unverified.** Five features stack:
a pointer type argument, a method-only interface as a constraint, a call to that
method through a type parameter, a nil receiver for that call, and an alias to
an instantiated generic. The first three are used or documented in this tree;
the nil-receiver call, the alias, and struct equality as a map key are not
exercised. Gate M0 is exactly this probe, and it is the first thing built. If
it fails, the fallback is a generated matrix: one template, 12 concrete types
for (int32, int64) x (0, 2, 3, 6, 8, 18), each with the scale as a literal and
no type parameters. The matrix duplicates the arithmetic twelve times in
generated code and closes the scale set; that is a worse library and a smaller
risk. The decision is recorded in `docs/decisions.md` either way.

**R2. The scale method costs a call per operation.** `var s S; s.Digits()`
returns a constant through a nil receiver. If the backend does not inline it,
every arithmetic method pays one call. Correctness is unaffected, and the
alternative (a runtime scale field) is rejected in section 7. A future
optimisation is a compiler constant-fold, not an API change.

**R3. `moxie test` is currently blocked** by the harness build described in
section 9. The feature harness is independent of it and is the merge gate. Do
not "fix" R3 by raising the memory box; that is a compiler-package defect that
gets fixed where it lives.

**R4. Division cost at 1024 bits.** Restoring division is W iterations, so a
`U1024` division is 1024 passes of 16-word subtract and select. Constant time
is the claim; speed is not. If a caller measures it, Knuth D replaces the body
behind the same signature.

**R5. Five widths is five times the generated surface.** The template is the
review unit and the regeneration diff is the drift gate; a change made directly
to a generated file is a bug, and the `DO NOT EDIT` header plus the diff gate
are the two mechanisms that catch it. The alternative, one hand-written 256 and
no other width, is smaller and answers less of the request. The set does not
grow without a named job.

**R6. The word accessor costs a dispatch per limb.** Every algorithm goes
through `word(i)`/`setWord(i, v)`, which is a switch. The index is a loop
counter, so the branch is not a timing channel, but it is work. If a
measurement shows it matters, the generator can emit straight-line code per
width behind the same API; the decision is deferred until there is a number,
not made speculatively.

## 12. What a reviewer should attack

- Five widths against the brief's "smaller standard library" rule. The answer
  is that the widths are one API and one test suite, generated, and that the
  width is identity rather than preference. If that is not enough, drop `U64`
  and `U128` from the generator table; the code cost is a row.
- The generator itself. It is the only way to get a compile-time width without
  a slice, but it is a machine that writes code, and the template is the thing
  to review. If a width is ever added by copying a `.mx` file, the plan has
  failed.
- The word accessor. It is the price of one algorithm body; R6 is where it is
  measured.
- The rounding rule at scale 0. Rounded division is defensible as one rule for
  one type, and surprising to anyone who reads `Div` as `/`.
- The `Scale` phantom. If it reads as a hack rather than a parameter, take the
  matrix.
- Seven scale markers instead of none. Each is notation; none is policy, and
  each is there because a named convention would otherwise be redeclared
  per caller.
- `MulWide` and `Bit` as surface that could be composed. `MulWide` cannot be
  composed without reimplementing the type, which is why it stays; `Bit` can,
  and is the first candidate to cut if the surface is judged too wide.
- `DivMod` panicking instead of returning an error. The precedent is
  `math/big.Int.Quo`, and the alternative puts an impossible branch at every
  call site.
