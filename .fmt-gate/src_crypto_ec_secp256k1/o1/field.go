package secp256k1

import (
	"moxieout/encoding/hex"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var twoBitsMask uint32 = 0x3
var fourBitsMask uint32 = 0xf
var sixBitsMask uint32 = 0x3f
var eightBitsMask uint32 = 0xff

var fieldWords int32 = 10

var fieldBase uint32 = 26

var fieldBaseMask uint32 = (1 << fieldBase) - 1

var fieldMSBBits uint32 = 256 - (fieldBase * uint32(fieldWords-1))

var fieldMSBMask uint32 = (1 << fieldMSBBits) - 1

var fieldPrimeWordZero uint32 = 0x03fffc2f
var fieldPrimeWordOne uint32 = 0x03ffffbf
var fieldPrimeWordTwo uint32 = 0x03ffffff
var fieldPrimeWordThree uint32 = 0x03ffffff
var fieldPrimeWordFour uint32 = 0x03ffffff
var fieldPrimeWordFive uint32 = 0x03ffffff
var fieldPrimeWordSix uint32 = 0x03ffffff
var fieldPrimeWordSeven uint32 = 0x03ffffff
var fieldPrimeWordEight uint32 = 0x03ffffff
var fieldPrimeWordNine uint32 = 0x003fffff

type FieldVal struct {
	n0 uint32
	n1 uint32
	n2 uint32
	n3 uint32
	n4 uint32
	n5 uint32
	n6 uint32
	n7 uint32
	n8 uint32
	n9 uint32
}

func (f FieldVal) String() (s string) {

	var norm FieldVal
	_ = norm
	norm = f
	norm.Normalize()
	nb := norm.Bytes()
	_ = nb
	return string(hex.EncodeToString(nb))
}

func (f *FieldVal) Zero() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Zero called on nil"))
	}
	f.n0 = 0
	f.n1 = 0
	f.n2 = 0
	f.n3 = 0
	f.n4 = 0
	f.n5 = 0
	f.n6 = 0
	f.n7 = 0
	f.n8 = 0
	f.n9 = 0
}

func (f *FieldVal) Set(val *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Set called on nil"))
	}
	*f = *val
	return f
}

func (f *FieldVal) SetInt(ui uint16) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).SetInt called on nil"))
	}
	f.Zero()
	f.n0 = uint32(ui)
	return f
}

func (f *FieldVal) SetBytes(b []byte) (i uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).SetBytes called on nil"))
	}
	if int32(len(b)) < 32 {
		moxierun.Fatal(moxierun.Lit("secp256k1: FieldVal.SetBytes needs 32 bytes"))
	}

	f.n0 = uint32(b[31]) | uint32(b[30])<<8 | uint32(b[29])<<16 |
		(uint32(b[28])&twoBitsMask)<<24
	f.n1 = uint32(b[28])>>2 | uint32(b[27])<<6 | uint32(b[26])<<14 |
		(uint32(b[25])&fourBitsMask)<<22
	f.n2 = uint32(b[25])>>4 | uint32(b[24])<<4 | uint32(b[23])<<12 |
		(uint32(b[22])&sixBitsMask)<<20
	f.n3 = uint32(b[22])>>6 | uint32(b[21])<<2 | uint32(b[20])<<10 |
		uint32(b[19])<<18
	f.n4 = uint32(b[18]) | uint32(b[17])<<8 | uint32(b[16])<<16 |
		(uint32(b[15])&twoBitsMask)<<24
	f.n5 = uint32(b[15])>>2 | uint32(b[14])<<6 | uint32(b[13])<<14 |
		(uint32(b[12])&fourBitsMask)<<22
	f.n6 = uint32(b[12])>>4 | uint32(b[11])<<4 | uint32(b[10])<<12 |
		(uint32(b[9])&sixBitsMask)<<20
	f.n7 = uint32(b[9])>>6 | uint32(b[8])<<2 | uint32(b[7])<<10 |
		uint32(b[6])<<18
	f.n8 = uint32(b[5]) | uint32(b[4])<<8 | uint32(b[3])<<16 |
		(uint32(b[2])&twoBitsMask)<<24
	f.n9 = uint32(b[2])>>2 | uint32(b[1])<<6 | uint32(b[0])<<14

	highWordsEq := constantTimeEq(f.n9, fieldPrimeWordNine)
	_ = highWordsEq
	highWordsEq &= constantTimeEq(f.n8, fieldPrimeWordEight)
	highWordsEq &= constantTimeEq(f.n7, fieldPrimeWordSeven)
	highWordsEq &= constantTimeEq(f.n6, fieldPrimeWordSix)
	highWordsEq &= constantTimeEq(f.n5, fieldPrimeWordFive)
	highWordsEq &= constantTimeEq(f.n4, fieldPrimeWordFour)
	highWordsEq &= constantTimeEq(f.n3, fieldPrimeWordThree)
	highWordsEq &= constantTimeEq(f.n2, fieldPrimeWordTwo)
	overflow := highWordsEq & constantTimeGreater(f.n1, fieldPrimeWordOne)
	_ = overflow
	highWordsEq &= constantTimeEq(f.n1, fieldPrimeWordOne)
	overflow |= highWordsEq & constantTimeGreaterOrEq(f.n0,
		fieldPrimeWordZero)

	return overflow
}

func (f *FieldVal) SetByteSlice(b []byte) (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).SetByteSlice called on nil"))
	}
	b32 := make([]byte, 32)
	_ = b32
	b = moxierun.Resize(b, int32(constantTimeMin(uint32(int32(len(b))), 32)))

	mxutil.CopyAt(b32, 32-int32(len(b)), b)
	result := f.SetBytes(b32)
	_ = result
	zeroBytes(b32)
	return result != 0
}

func (f *FieldVal) Normalize() (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Normalize called on nil"))
	}

	t9 := f.n9
	_ = t9
	m := t9 >> fieldMSBBits
	_ = m
	t9 = t9 & fieldMSBMask
	t0 := f.n0 + m*977
	_ = t0
	t1 := (t0 >> fieldBase) + f.n1 + (m << 6)
	_ = t1
	t0 = t0 & fieldBaseMask
	t2 := (t1 >> fieldBase) + f.n2
	_ = t2
	t1 = t1 & fieldBaseMask
	t3 := (t2 >> fieldBase) + f.n3
	_ = t3
	t2 = t2 & fieldBaseMask
	t4 := (t3 >> fieldBase) + f.n4
	_ = t4
	t3 = t3 & fieldBaseMask
	t5 := (t4 >> fieldBase) + f.n5
	_ = t5
	t4 = t4 & fieldBaseMask
	t6 := (t5 >> fieldBase) + f.n6
	_ = t6
	t5 = t5 & fieldBaseMask
	t7 := (t6 >> fieldBase) + f.n7
	_ = t7
	t6 = t6 & fieldBaseMask
	t8 := (t7 >> fieldBase) + f.n8
	_ = t8
	t7 = t7 & fieldBaseMask
	t9 = (t8 >> fieldBase) + t9
	t8 = t8 & fieldBaseMask

	m = constantTimeEq(t9, fieldMSBMask)
	m &= constantTimeEq(t8&t7&t6&t5&t4&t3&t2, fieldBaseMask)
	m &= constantTimeGreater(t1+64+((t0+977)>>fieldBase), fieldBaseMask)
	m |= t9 >> fieldMSBBits
	t0 = t0 + m*977
	t1 = (t0 >> fieldBase) + t1 + (m << 6)
	t0 = t0 & fieldBaseMask
	t2 = (t1 >> fieldBase) + t2
	t1 = t1 & fieldBaseMask
	t3 = (t2 >> fieldBase) + t3
	t2 = t2 & fieldBaseMask
	t4 = (t3 >> fieldBase) + t4
	t3 = t3 & fieldBaseMask
	t5 = (t4 >> fieldBase) + t5
	t4 = t4 & fieldBaseMask
	t6 = (t5 >> fieldBase) + t6
	t5 = t5 & fieldBaseMask
	t7 = (t6 >> fieldBase) + t7
	t6 = t6 & fieldBaseMask
	t8 = (t7 >> fieldBase) + t8
	t7 = t7 & fieldBaseMask
	t9 = (t8 >> fieldBase) + t9
	t8 = t8 & fieldBaseMask
	t9 = t9 & fieldMSBMask

	f.n0 = t0
	f.n1 = t1
	f.n2 = t2
	f.n3 = t3
	f.n4 = t4
	f.n5 = t5
	f.n6 = t6
	f.n7 = t7
	f.n8 = t8
	f.n9 = t9
	return f
}

func (f *FieldVal) PutBytesUnchecked(b []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).PutBytesUnchecked called on nil"))
	}

	b[31] = byte(f.n0 & eightBitsMask)
	b[30] = byte((f.n0 >> 8) & eightBitsMask)
	b[29] = byte((f.n0 >> 16) & eightBitsMask)
	b[28] = byte((f.n0>>24)&twoBitsMask | (f.n1&sixBitsMask)<<2)
	b[27] = byte((f.n1 >> 6) & eightBitsMask)
	b[26] = byte((f.n1 >> 14) & eightBitsMask)
	b[25] = byte((f.n1>>22)&fourBitsMask | (f.n2&fourBitsMask)<<4)
	b[24] = byte((f.n2 >> 4) & eightBitsMask)
	b[23] = byte((f.n2 >> 12) & eightBitsMask)
	b[22] = byte((f.n2>>20)&sixBitsMask | (f.n3&twoBitsMask)<<6)
	b[21] = byte((f.n3 >> 2) & eightBitsMask)
	b[20] = byte((f.n3 >> 10) & eightBitsMask)
	b[19] = byte((f.n3 >> 18) & eightBitsMask)
	b[18] = byte(f.n4 & eightBitsMask)
	b[17] = byte((f.n4 >> 8) & eightBitsMask)
	b[16] = byte((f.n4 >> 16) & eightBitsMask)
	b[15] = byte((f.n4>>24)&twoBitsMask | (f.n5&sixBitsMask)<<2)
	b[14] = byte((f.n5 >> 6) & eightBitsMask)
	b[13] = byte((f.n5 >> 14) & eightBitsMask)
	b[12] = byte((f.n5>>22)&fourBitsMask | (f.n6&fourBitsMask)<<4)
	b[11] = byte((f.n6 >> 4) & eightBitsMask)
	b[10] = byte((f.n6 >> 12) & eightBitsMask)
	b[9] = byte((f.n6>>20)&sixBitsMask | (f.n7&twoBitsMask)<<6)
	b[8] = byte((f.n7 >> 2) & eightBitsMask)
	b[7] = byte((f.n7 >> 10) & eightBitsMask)
	b[6] = byte((f.n7 >> 18) & eightBitsMask)
	b[5] = byte(f.n8 & eightBitsMask)
	b[4] = byte((f.n8 >> 8) & eightBitsMask)
	b[3] = byte((f.n8 >> 16) & eightBitsMask)
	b[2] = byte((f.n8>>24)&twoBitsMask | (f.n9&sixBitsMask)<<2)
	b[1] = byte((f.n9 >> 6) & eightBitsMask)
	b[0] = byte((f.n9 >> 14) & eightBitsMask)
}

func (f *FieldVal) PutBytes(b []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).PutBytes called on nil"))
	}
	if int32(len(b)) < 32 {
		moxierun.Fatal(moxierun.Lit("secp256k1: FieldVal.PutBytes needs 32 bytes"))
	}
	f.PutBytesUnchecked(b)
}

func (f *FieldVal) Bytes() (out []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Bytes called on nil"))
	}
	b := make([]byte, 32)
	_ = b
	f.PutBytesUnchecked(b)
	return []byte(b)
}

func (f *FieldVal) IsZeroBit() (i uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsZeroBit called on nil"))
	}

	acc := f.n0 | f.n1 | f.n2 | f.n3 | f.n4 |
		f.n5 | f.n6 | f.n7 | f.n8 | f.n9
	_ = acc
	return constantTimeEq(acc, 0)
}

func (f *FieldVal) IsZero() (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsZero called on nil"))
	}

	acc := f.n0 | f.n1 | f.n2 | f.n3 | f.n4 |
		f.n5 | f.n6 | f.n7 | f.n8 | f.n9
	_ = acc
	return acc == 0
}

func (f *FieldVal) IsOneBit() (i uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsOneBit called on nil"))
	}

	acc := (f.n0 ^ 1) | f.n1 | f.n2 | f.n3 | f.n4 | f.n5 |
		f.n6 | f.n7 | f.n8 | f.n9
	_ = acc

	return constantTimeEq(acc, 0)
}

func (f *FieldVal) IsOne() (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsOne called on nil"))
	}

	acc := (f.n0 ^ 1) | f.n1 | f.n2 | f.n3 | f.n4 | f.n5 |
		f.n6 | f.n7 | f.n8 | f.n9
	_ = acc

	return acc == 0
}

func (f *FieldVal) IsOddBit() (i uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsOddBit called on nil"))
	}

	return f.n0 & 1
}

func (f *FieldVal) IsOdd() (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsOdd called on nil"))
	}

	return f.n0&1 == 1
}

func (f *FieldVal) Equals(val *FieldVal) (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Equals called on nil"))
	}

	acc := (f.n0 ^ val.n0) | (f.n1 ^ val.n1) | (f.n2 ^ val.n2) |
		(f.n3 ^ val.n3) | (f.n4 ^ val.n4) | (f.n5 ^ val.n5) |
		(f.n6 ^ val.n6) | (f.n7 ^ val.n7) | (f.n8 ^ val.n8) |
		(f.n9 ^ val.n9)
	_ = acc

	return acc == 0
}

func (f *FieldVal) NegateVal(val *FieldVal, magnitude uint32) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).NegateVal called on nil"))
	}

	f.n0 = (magnitude+1)*fieldPrimeWordZero - val.n0
	f.n1 = (magnitude+1)*fieldPrimeWordOne - val.n1
	f.n2 = (magnitude+1)*fieldBaseMask - val.n2
	f.n3 = (magnitude+1)*fieldBaseMask - val.n3
	f.n4 = (magnitude+1)*fieldBaseMask - val.n4
	f.n5 = (magnitude+1)*fieldBaseMask - val.n5
	f.n6 = (magnitude+1)*fieldBaseMask - val.n6
	f.n7 = (magnitude+1)*fieldBaseMask - val.n7
	f.n8 = (magnitude+1)*fieldBaseMask - val.n8
	f.n9 = (magnitude+1)*fieldMSBMask - val.n9
	return f
}

func (f *FieldVal) Negate(magnitude uint32) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Negate called on nil"))
	}
	return f.NegateVal(f, magnitude)
}

func (f *FieldVal) AddInt(ui uint16) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).AddInt called on nil"))
	}

	f.n0 += uint32(ui)
	return f
}

func (f *FieldVal) Add(val *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Add called on nil"))
	}

	f.n0 += val.n0
	f.n1 += val.n1
	f.n2 += val.n2
	f.n3 += val.n3
	f.n4 += val.n4
	f.n5 += val.n5
	f.n6 += val.n6
	f.n7 += val.n7
	f.n8 += val.n8
	f.n9 += val.n9
	return f
}

func (f *FieldVal) Add2(val *FieldVal, val2 *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Add2 called on nil"))
	}

	f.n0 = val.n0 + val2.n0
	f.n1 = val.n1 + val2.n1
	f.n2 = val.n2 + val2.n2
	f.n3 = val.n3 + val2.n3
	f.n4 = val.n4 + val2.n4
	f.n5 = val.n5 + val2.n5
	f.n6 = val.n6 + val2.n6
	f.n7 = val.n7 + val2.n7
	f.n8 = val.n8 + val2.n8
	f.n9 = val.n9 + val2.n9
	return f
}

func (f *FieldVal) MulInt(val uint8) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).MulInt called on nil"))
	}

	ui := uint32(val)
	_ = ui
	f.n0 *= ui
	f.n1 *= ui
	f.n2 *= ui
	f.n3 *= ui
	f.n4 *= ui
	f.n5 *= ui
	f.n6 *= ui
	f.n7 *= ui
	f.n8 *= ui
	f.n9 *= ui
	return f
}

func (f *FieldVal) Mul(val *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Mul called on nil"))
	}
	return f.Mul2(f, val)
}

func (f *FieldVal) Mul2(val *FieldVal, val2 *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Mul2 called on nil"))
	}

	m := uint64(val.n0) * uint64(val2.n0)
	_ = m
	t0 := m & uint64(fieldBaseMask)
	_ = t0

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n1) +
		uint64(val.n1)*uint64(val2.n0)
	t1 := m & uint64(fieldBaseMask)
	_ = t1

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n2) +
		uint64(val.n1)*uint64(val2.n1) +
		uint64(val.n2)*uint64(val2.n0)
	t2 := m & uint64(fieldBaseMask)
	_ = t2

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n3) +
		uint64(val.n1)*uint64(val2.n2) +
		uint64(val.n2)*uint64(val2.n1) +
		uint64(val.n3)*uint64(val2.n0)
	t3 := m & uint64(fieldBaseMask)
	_ = t3

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n4) +
		uint64(val.n1)*uint64(val2.n3) +
		uint64(val.n2)*uint64(val2.n2) +
		uint64(val.n3)*uint64(val2.n1) +
		uint64(val.n4)*uint64(val2.n0)
	t4 := m & uint64(fieldBaseMask)
	_ = t4

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n5) +
		uint64(val.n1)*uint64(val2.n4) +
		uint64(val.n2)*uint64(val2.n3) +
		uint64(val.n3)*uint64(val2.n2) +
		uint64(val.n4)*uint64(val2.n1) +
		uint64(val.n5)*uint64(val2.n0)
	t5 := m & uint64(fieldBaseMask)
	_ = t5

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n6) +
		uint64(val.n1)*uint64(val2.n5) +
		uint64(val.n2)*uint64(val2.n4) +
		uint64(val.n3)*uint64(val2.n3) +
		uint64(val.n4)*uint64(val2.n2) +
		uint64(val.n5)*uint64(val2.n1) +
		uint64(val.n6)*uint64(val2.n0)
	t6 := m & uint64(fieldBaseMask)
	_ = t6

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n7) +
		uint64(val.n1)*uint64(val2.n6) +
		uint64(val.n2)*uint64(val2.n5) +
		uint64(val.n3)*uint64(val2.n4) +
		uint64(val.n4)*uint64(val2.n3) +
		uint64(val.n5)*uint64(val2.n2) +
		uint64(val.n6)*uint64(val2.n1) +
		uint64(val.n7)*uint64(val2.n0)
	t7 := m & uint64(fieldBaseMask)
	_ = t7

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n8) +
		uint64(val.n1)*uint64(val2.n7) +
		uint64(val.n2)*uint64(val2.n6) +
		uint64(val.n3)*uint64(val2.n5) +
		uint64(val.n4)*uint64(val2.n4) +
		uint64(val.n5)*uint64(val2.n3) +
		uint64(val.n6)*uint64(val2.n2) +
		uint64(val.n7)*uint64(val2.n1) +
		uint64(val.n8)*uint64(val2.n0)
	t8 := m & uint64(fieldBaseMask)
	_ = t8

	m = (m >> fieldBase) +
		uint64(val.n0)*uint64(val2.n9) +
		uint64(val.n1)*uint64(val2.n8) +
		uint64(val.n2)*uint64(val2.n7) +
		uint64(val.n3)*uint64(val2.n6) +
		uint64(val.n4)*uint64(val2.n5) +
		uint64(val.n5)*uint64(val2.n4) +
		uint64(val.n6)*uint64(val2.n3) +
		uint64(val.n7)*uint64(val2.n2) +
		uint64(val.n8)*uint64(val2.n1) +
		uint64(val.n9)*uint64(val2.n0)
	t9 := m & uint64(fieldBaseMask)
	_ = t9

	m = (m >> fieldBase) +
		uint64(val.n1)*uint64(val2.n9) +
		uint64(val.n2)*uint64(val2.n8) +
		uint64(val.n3)*uint64(val2.n7) +
		uint64(val.n4)*uint64(val2.n6) +
		uint64(val.n5)*uint64(val2.n5) +
		uint64(val.n6)*uint64(val2.n4) +
		uint64(val.n7)*uint64(val2.n3) +
		uint64(val.n8)*uint64(val2.n2) +
		uint64(val.n9)*uint64(val2.n1)
	t10 := m & uint64(fieldBaseMask)
	_ = t10

	m = (m >> fieldBase) +
		uint64(val.n2)*uint64(val2.n9) +
		uint64(val.n3)*uint64(val2.n8) +
		uint64(val.n4)*uint64(val2.n7) +
		uint64(val.n5)*uint64(val2.n6) +
		uint64(val.n6)*uint64(val2.n5) +
		uint64(val.n7)*uint64(val2.n4) +
		uint64(val.n8)*uint64(val2.n3) +
		uint64(val.n9)*uint64(val2.n2)
	t11 := m & uint64(fieldBaseMask)
	_ = t11

	m = (m >> fieldBase) +
		uint64(val.n3)*uint64(val2.n9) +
		uint64(val.n4)*uint64(val2.n8) +
		uint64(val.n5)*uint64(val2.n7) +
		uint64(val.n6)*uint64(val2.n6) +
		uint64(val.n7)*uint64(val2.n5) +
		uint64(val.n8)*uint64(val2.n4) +
		uint64(val.n9)*uint64(val2.n3)
	t12 := m & uint64(fieldBaseMask)
	_ = t12

	m = (m >> fieldBase) +
		uint64(val.n4)*uint64(val2.n9) +
		uint64(val.n5)*uint64(val2.n8) +
		uint64(val.n6)*uint64(val2.n7) +
		uint64(val.n7)*uint64(val2.n6) +
		uint64(val.n8)*uint64(val2.n5) +
		uint64(val.n9)*uint64(val2.n4)
	t13 := m & uint64(fieldBaseMask)
	_ = t13

	m = (m >> fieldBase) +
		uint64(val.n5)*uint64(val2.n9) +
		uint64(val.n6)*uint64(val2.n8) +
		uint64(val.n7)*uint64(val2.n7) +
		uint64(val.n8)*uint64(val2.n6) +
		uint64(val.n9)*uint64(val2.n5)
	t14 := m & uint64(fieldBaseMask)
	_ = t14

	m = (m >> fieldBase) +
		uint64(val.n6)*uint64(val2.n9) +
		uint64(val.n7)*uint64(val2.n8) +
		uint64(val.n8)*uint64(val2.n7) +
		uint64(val.n9)*uint64(val2.n6)
	t15 := m & uint64(fieldBaseMask)
	_ = t15

	m = (m >> fieldBase) +
		uint64(val.n7)*uint64(val2.n9) +
		uint64(val.n8)*uint64(val2.n8) +
		uint64(val.n9)*uint64(val2.n7)
	t16 := m & uint64(fieldBaseMask)
	_ = t16

	m = (m >> fieldBase) +
		uint64(val.n8)*uint64(val2.n9) +
		uint64(val.n9)*uint64(val2.n8)
	t17 := m & uint64(fieldBaseMask)
	_ = t17

	m = (m >> fieldBase) + uint64(val.n9)*uint64(val2.n9)
	t18 := m & uint64(fieldBaseMask)
	_ = t18

	t19 := m >> fieldBase
	_ = t19

	m = t0 + t10*15632
	t0 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t1 + t10*1024 + t11*15632
	t1 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t2 + t11*1024 + t12*15632
	t2 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t3 + t12*1024 + t13*15632
	t3 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t4 + t13*1024 + t14*15632
	t4 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t5 + t14*1024 + t15*15632
	t5 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t6 + t15*1024 + t16*15632
	t6 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t7 + t16*1024 + t17*15632
	t7 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t8 + t17*1024 + t18*15632
	t8 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t9 + t18*1024 + t19*68719492368
	t9 = m & uint64(fieldMSBMask)
	m = m >> fieldMSBBits

	d := t0 + m*977
	_ = d
	f.n0 = uint32(d & uint64(fieldBaseMask))
	d = (d >> fieldBase) + t1 + m*64
	f.n1 = uint32(d & uint64(fieldBaseMask))
	f.n2 = uint32((d >> fieldBase) + t2)
	f.n3 = uint32(t3)
	f.n4 = uint32(t4)
	f.n5 = uint32(t5)
	f.n6 = uint32(t6)
	f.n7 = uint32(t7)
	f.n8 = uint32(t8)
	f.n9 = uint32(t9)
	return f
}

func (f *FieldVal) SquareRootVal(val *FieldVal) (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).SquareRootVal called on nil"))
	}

	var a, a2, a3, a6, a9, a11, a22, a44, a88, a176, a220, a223 FieldVal
	_ = a
	_ = a2
	_ = a3
	_ = a6
	_ = a9
	_ = a11
	_ = a22
	_ = a44
	_ = a88
	_ = a176
	_ = a220
	_ = a223
	a.Set(val)
	func() *FieldVal {
		__moxie_recv := a2.SquareVal(&a)
		_ = __moxie_recv
		return __moxie_recv.Mul(&a)
	}()
	func() *FieldVal {
		__moxie_recv := a3.SquareVal(&a2)
		_ = __moxie_recv
		return __moxie_recv.Mul(&a)
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := a6.SquareVal(&a3)
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a6.Mul(&a3)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := a9.SquareVal(&a6)
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a9.Mul(&a3)
	func() *FieldVal {
		__moxie_recv := a11.SquareVal(&a9)
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a11.Mul(&a2)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a22.SquareVal(&a11)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a22.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a22.Square()
	a22.Mul(&a11)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a44.SquareVal(&a22)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a44.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a44.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a44.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := a44.Square()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a44.Mul(&a22)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.SquareVal(&a44)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a88.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := a88.Square()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a88.Mul(&a44)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.SquareVal(&a88)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a176.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := a176.Square()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a176.Mul(&a88)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.SquareVal(&a176)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a220.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := a220.Square()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a220.Mul(&a44)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := a223.SquareVal(&a220)
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	a223.Mul(&a3)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.SquareVal(&a223)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := f.Square()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a22)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Square()
	f.Mul(&a2)
	func() *FieldVal {
		__moxie_recv := f.Square()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()

	var sqr FieldVal
	_ = sqr
	return func() bool {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := sqr.SquareVal(f)
			return __moxie_recv.Normalize()
		}()
		_ = __moxie_recv
		return __moxie_recv.Equals(val.Normalize())
	}()
}

func (f *FieldVal) Square() (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Square called on nil"))
	}
	return f.SquareVal(f)
}

func (f *FieldVal) SquareVal(val *FieldVal) (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).SquareVal called on nil"))
	}

	m := uint64(val.n0) * uint64(val.n0)
	_ = m
	t0 := m & uint64(fieldBaseMask)
	_ = t0

	m = (m >> fieldBase) + 2*uint64(val.n0)*uint64(val.n1)
	t1 := m & uint64(fieldBaseMask)
	_ = t1

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n2) +
		uint64(val.n1)*uint64(val.n1)
	t2 := m & uint64(fieldBaseMask)
	_ = t2

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n3) +
		2*uint64(val.n1)*uint64(val.n2)
	t3 := m & uint64(fieldBaseMask)
	_ = t3

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n4) +
		2*uint64(val.n1)*uint64(val.n3) +
		uint64(val.n2)*uint64(val.n2)
	t4 := m & uint64(fieldBaseMask)
	_ = t4

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n5) +
		2*uint64(val.n1)*uint64(val.n4) +
		2*uint64(val.n2)*uint64(val.n3)
	t5 := m & uint64(fieldBaseMask)
	_ = t5

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n6) +
		2*uint64(val.n1)*uint64(val.n5) +
		2*uint64(val.n2)*uint64(val.n4) +
		uint64(val.n3)*uint64(val.n3)
	t6 := m & uint64(fieldBaseMask)
	_ = t6

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n7) +
		2*uint64(val.n1)*uint64(val.n6) +
		2*uint64(val.n2)*uint64(val.n5) +
		2*uint64(val.n3)*uint64(val.n4)
	t7 := m & uint64(fieldBaseMask)
	_ = t7

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n8) +
		2*uint64(val.n1)*uint64(val.n7) +
		2*uint64(val.n2)*uint64(val.n6) +
		2*uint64(val.n3)*uint64(val.n5) +
		uint64(val.n4)*uint64(val.n4)
	t8 := m & uint64(fieldBaseMask)
	_ = t8

	m = (m >> fieldBase) +
		2*uint64(val.n0)*uint64(val.n9) +
		2*uint64(val.n1)*uint64(val.n8) +
		2*uint64(val.n2)*uint64(val.n7) +
		2*uint64(val.n3)*uint64(val.n6) +
		2*uint64(val.n4)*uint64(val.n5)
	t9 := m & uint64(fieldBaseMask)
	_ = t9

	m = (m >> fieldBase) +
		2*uint64(val.n1)*uint64(val.n9) +
		2*uint64(val.n2)*uint64(val.n8) +
		2*uint64(val.n3)*uint64(val.n7) +
		2*uint64(val.n4)*uint64(val.n6) +
		uint64(val.n5)*uint64(val.n5)
	t10 := m & uint64(fieldBaseMask)
	_ = t10

	m = (m >> fieldBase) +
		2*uint64(val.n2)*uint64(val.n9) +
		2*uint64(val.n3)*uint64(val.n8) +
		2*uint64(val.n4)*uint64(val.n7) +
		2*uint64(val.n5)*uint64(val.n6)
	t11 := m & uint64(fieldBaseMask)
	_ = t11

	m = (m >> fieldBase) +
		2*uint64(val.n3)*uint64(val.n9) +
		2*uint64(val.n4)*uint64(val.n8) +
		2*uint64(val.n5)*uint64(val.n7) +
		uint64(val.n6)*uint64(val.n6)
	t12 := m & uint64(fieldBaseMask)
	_ = t12

	m = (m >> fieldBase) +
		2*uint64(val.n4)*uint64(val.n9) +
		2*uint64(val.n5)*uint64(val.n8) +
		2*uint64(val.n6)*uint64(val.n7)
	t13 := m & uint64(fieldBaseMask)
	_ = t13

	m = (m >> fieldBase) +
		2*uint64(val.n5)*uint64(val.n9) +
		2*uint64(val.n6)*uint64(val.n8) +
		uint64(val.n7)*uint64(val.n7)
	t14 := m & uint64(fieldBaseMask)
	_ = t14

	m = (m >> fieldBase) +
		2*uint64(val.n6)*uint64(val.n9) +
		2*uint64(val.n7)*uint64(val.n8)
	t15 := m & uint64(fieldBaseMask)
	_ = t15

	m = (m >> fieldBase) +
		2*uint64(val.n7)*uint64(val.n9) +
		uint64(val.n8)*uint64(val.n8)
	t16 := m & uint64(fieldBaseMask)
	_ = t16

	m = (m >> fieldBase) + 2*uint64(val.n8)*uint64(val.n9)
	t17 := m & uint64(fieldBaseMask)
	_ = t17

	m = (m >> fieldBase) + uint64(val.n9)*uint64(val.n9)
	t18 := m & uint64(fieldBaseMask)
	_ = t18

	t19 := m >> fieldBase
	_ = t19

	m = t0 + t10*15632
	t0 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t1 + t10*1024 + t11*15632
	t1 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t2 + t11*1024 + t12*15632
	t2 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t3 + t12*1024 + t13*15632
	t3 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t4 + t13*1024 + t14*15632
	t4 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t5 + t14*1024 + t15*15632
	t5 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t6 + t15*1024 + t16*15632
	t6 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t7 + t16*1024 + t17*15632
	t7 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t8 + t17*1024 + t18*15632
	t8 = m & uint64(fieldBaseMask)
	m = (m >> fieldBase) + t9 + t18*1024 + t19*68719492368
	t9 = m & uint64(fieldMSBMask)
	m = m >> fieldMSBBits

	n := t0 + m*977
	_ = n
	f.n0 = uint32(n & uint64(fieldBaseMask))
	n = (n >> fieldBase) + t1 + m*64
	f.n1 = uint32(n & uint64(fieldBaseMask))
	f.n2 = uint32((n >> fieldBase) + t2)
	f.n3 = uint32(t3)
	f.n4 = uint32(t4)
	f.n5 = uint32(t5)
	f.n6 = uint32(t6)
	f.n7 = uint32(t7)
	f.n8 = uint32(t8)
	f.n9 = uint32(t9)
	return f
}

func (f *FieldVal) Inverse() (out *FieldVal) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).Inverse called on nil"))
	}

	var a2, a3, a4, a10, a11, a21, a42, a45, a63, a1019, a1023 FieldVal
	_ = a2
	_ = a3
	_ = a4
	_ = a10
	_ = a11
	_ = a21
	_ = a42
	_ = a45
	_ = a63
	_ = a1019
	_ = a1023
	a2.SquareVal(f)
	a3.Mul2(&a2, f)
	a4.SquareVal(&a2)
	func() *FieldVal {
		__moxie_recv := a10.SquareVal(&a4)
		_ = __moxie_recv
		return __moxie_recv.Mul(&a2)
	}()
	a11.Mul2(&a10, f)
	a21.Mul2(&a10, &a11)
	a42.SquareVal(&a21)
	a45.Mul2(&a42, &a3)
	a63.Mul2(&a42, &a21)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := a1019.SquareVal(&a63)
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Mul(&a11)
	}()
	a1023.Mul2(&a1019, &a4)
	f.Set(&a63)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1019)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	f.Mul(&a1023)
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	func() *FieldVal {
		__moxie_recv := func() *FieldVal {
			__moxie_recv := func() *FieldVal {
				__moxie_recv := func() *FieldVal {
					__moxie_recv := f.Square()
					return __moxie_recv.Square()
				}()
				return __moxie_recv.Square()
			}()
			return __moxie_recv.Square()
		}()
		_ = __moxie_recv
		return __moxie_recv.Square()
	}()
	return f.Mul(&a45)
}

func (f *FieldVal) IsGtOrEqPrimeMinusOrder() (ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*FieldVal).IsGtOrEqPrimeMinusOrder called on nil"))
	}

	var (
		pMinusNWordZero  uint32 = 0x03c9baee
		pMinusNWordOne   uint32 = 0x03685c8b
		pMinusNWordTwo   uint32 = 0x01fc4402
		pMinusNWordThree uint32 = 0x006542dd
		pMinusNWordFour  uint32 = 0x01455123
		pMinusNWordFive  uint32 = 0x00000000
		pMinusNWordSix   uint32 = 0x00000000
		pMinusNWordSeven uint32 = 0x00000000
		pMinusNWordEight uint32 = 0x00000000
		pMinusNWordNine  uint32 = 0x00000000
	)
	_ = pMinusNWordZero
	_ = pMinusNWordOne
	_ = pMinusNWordTwo
	_ = pMinusNWordThree
	_ = pMinusNWordFour
	_ = pMinusNWordFive
	_ = pMinusNWordSix
	_ = pMinusNWordSeven
	_ = pMinusNWordEight
	_ = pMinusNWordNine

	result := constantTimeGreater(f.n9, pMinusNWordNine)
	_ = result
	highWordsEqual := constantTimeEq(f.n9, pMinusNWordNine)
	_ = highWordsEqual
	result |= highWordsEqual & constantTimeGreater(f.n8, pMinusNWordEight)
	highWordsEqual &= constantTimeEq(f.n8, pMinusNWordEight)
	result |= highWordsEqual & constantTimeGreater(f.n7, pMinusNWordSeven)
	highWordsEqual &= constantTimeEq(f.n7, pMinusNWordSeven)
	result |= highWordsEqual & constantTimeGreater(f.n6, pMinusNWordSix)
	highWordsEqual &= constantTimeEq(f.n6, pMinusNWordSix)
	result |= highWordsEqual & constantTimeGreater(f.n5, pMinusNWordFive)
	highWordsEqual &= constantTimeEq(f.n5, pMinusNWordFive)
	result |= highWordsEqual & constantTimeGreater(f.n4, pMinusNWordFour)
	highWordsEqual &= constantTimeEq(f.n4, pMinusNWordFour)
	result |= highWordsEqual & constantTimeGreater(f.n3, pMinusNWordThree)
	highWordsEqual &= constantTimeEq(f.n3, pMinusNWordThree)
	result |= highWordsEqual & constantTimeGreater(f.n2, pMinusNWordTwo)
	highWordsEqual &= constantTimeEq(f.n2, pMinusNWordTwo)
	result |= highWordsEqual & constantTimeGreater(f.n1, pMinusNWordOne)
	highWordsEqual &= constantTimeEq(f.n1, pMinusNWordOne)
	result |= highWordsEqual & constantTimeGreaterOrEq(f.n0, pMinusNWordZero)
	return result != 0
}
