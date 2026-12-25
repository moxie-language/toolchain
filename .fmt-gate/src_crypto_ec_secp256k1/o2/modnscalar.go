package secp256k1

import (
	"moxieout/math/big"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/encoding/hex"
)

var orderWordZero uint32 = 0xd0364141

var orderWordOne uint32 = 0xbfd25e8c

var orderWordTwo uint32 = 0xaf48a03b

var orderWordThree uint32 = 0xbaaedce6

var orderWordFour uint32 = 0xfffffffe

var orderWordFive uint32 = 0xffffffff

var orderWordSix uint32 = 0xffffffff

var orderWordSeven uint32 = 0xffffffff

var orderComplementWordZero = (^orderWordZero) + 1

var orderComplementWordOne = ^orderWordOne

var orderComplementWordTwo = ^orderWordTwo

var orderComplementWordThree = ^orderWordThree

var halfOrderWordZero uint32 = 0x681b20a0

var halfOrderWordOne uint32 = 0xdfe92f46

var halfOrderWordTwo uint32 = 0x57a4501d

var halfOrderWordThree uint32 = 0x5d576e73

var halfOrderWordFour uint32 = 0xffffffff

var halfOrderWordFive uint32 = 0xffffffff

var halfOrderWordSix uint32 = 0xffffffff

var halfOrderWordSeven uint32 = 0x7fffffff

var uint32Mask int64 = 0xffffffff

type ModNScalar struct {
	n0 uint32
	n1 uint32
	n2 uint32
	n3 uint32
	n4 uint32
	n5 uint32
	n6 uint32
	n7 uint32
}

func (s ModNScalar) String() (str string) {
	b := s.Bytes()
	_ = b
	return string(hex.EncodeToString(b))
}

func (s *ModNScalar) Set(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Set called on nil"))
	}
	*s = *val
	return s
}

func (s *ModNScalar) Zero() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Zero called on nil"))
	}
	s.n0 = 0
	s.n1 = 0
	s.n2 = 0
	s.n3 = 0
	s.n4 = 0
	s.n5 = 0
	s.n6 = 0
	s.n7 = 0
}

func (s *ModNScalar) IsZeroBit() (i uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).IsZeroBit called on nil"))
	}

	acc := s.n0 | s.n1 | s.n2 | s.n3 | s.n4 | s.n5 | s.n6 | s.n7
	_ = acc
	return constantTimeEq(acc, 0)
}

func (s *ModNScalar) IsZero() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).IsZero called on nil"))
	}

	acc := s.n0 | s.n1 | s.n2 | s.n3 | s.n4 | s.n5 | s.n6 | s.n7
	_ = acc
	return acc == 0
}

func (s *ModNScalar) SetInt(ui uint32) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).SetInt called on nil"))
	}
	s.Zero()
	s.n0 = ui
	return s
}

func constantTimeEq(a uint32, b uint32) (n uint32) {
	return uint32((uint64(a^b) - 1) >> 63)
}

func constantTimeNotEq(a uint32, b uint32) (n uint32) {
	return ^uint32((uint64(a^b)-1)>>63) & 1
}

func constantTimeLess(a uint32, b uint32) (n uint32) {
	return uint32((uint64(a) - uint64(b)) >> 63)
}

func constantTimeLessOrEq(a uint32, b uint32) (n uint32) {
	return uint32((uint64(a) - uint64(b) - 1) >> 63)
}

func constantTimeGreater(a uint32, b uint32) (n uint32) {
	return constantTimeLess(b, a)
}

func constantTimeGreaterOrEq(a uint32, b uint32) (n uint32) {
	return constantTimeLessOrEq(b, a)
}

func constantTimeMin(a uint32, b uint32) (n uint32) {
	return b ^ ((a ^ b) & -constantTimeLess(a, b))
}

func (s *ModNScalar) overflows() (i uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).overflows called on nil"))
	}

	highWordsEqual := constantTimeEq(s.n7, orderWordSeven)
	_ = highWordsEqual
	highWordsEqual &= constantTimeEq(s.n6, orderWordSix)
	highWordsEqual &= constantTimeEq(s.n5, orderWordFive)
	overflow := highWordsEqual & constantTimeGreater(s.n4, orderWordFour)
	_ = overflow
	highWordsEqual &= constantTimeEq(s.n4, orderWordFour)
	overflow |= highWordsEqual & constantTimeGreater(s.n3, orderWordThree)
	highWordsEqual &= constantTimeEq(s.n3, orderWordThree)
	overflow |= highWordsEqual & constantTimeGreater(s.n2, orderWordTwo)
	highWordsEqual &= constantTimeEq(s.n2, orderWordTwo)
	overflow |= highWordsEqual & constantTimeGreater(s.n1, orderWordOne)
	highWordsEqual &= constantTimeEq(s.n1, orderWordOne)
	overflow |= highWordsEqual & constantTimeGreaterOrEq(s.n0, orderWordZero)
	return overflow
}

func (s *ModNScalar) reduce256(overflows uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).reduce256 called on nil"))
	}

	overflows64 := uint64(overflows)
	_ = overflows64
	c := uint64(s.n0) + overflows64*uint64(orderComplementWordZero)
	_ = c
	s.n0 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n1) + overflows64*uint64(orderComplementWordOne)
	s.n1 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n2) + overflows64*uint64(orderComplementWordTwo)
	s.n2 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n3) + overflows64*uint64(orderComplementWordThree)
	s.n3 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n4) + overflows64
	s.n4 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n5)
	s.n5 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n6)
	s.n6 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(s.n7)
	s.n7 = uint32(c & uint64(uint32Mask))
}

func (s *ModNScalar) SetBytes(b []byte) (i uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).SetBytes called on nil"))
	}
	if int32(len(b)) < 32 {
		moxierun.Fatal(moxierun.Lit("secp256k1: ModNScalar.SetBytes needs 32 bytes"))
	}

	s.n0 = uint32(b[31]) | uint32(b[30])<<8 | uint32(b[29])<<16 | uint32(b[28])<<24
	s.n1 = uint32(b[27]) | uint32(b[26])<<8 | uint32(b[25])<<16 | uint32(b[24])<<24
	s.n2 = uint32(b[23]) | uint32(b[22])<<8 | uint32(b[21])<<16 | uint32(b[20])<<24
	s.n3 = uint32(b[19]) | uint32(b[18])<<8 | uint32(b[17])<<16 | uint32(b[16])<<24
	s.n4 = uint32(b[15]) | uint32(b[14])<<8 | uint32(b[13])<<16 | uint32(b[12])<<24
	s.n5 = uint32(b[11]) | uint32(b[10])<<8 | uint32(b[9])<<16 | uint32(b[8])<<24
	s.n6 = uint32(b[7]) | uint32(b[6])<<8 | uint32(b[5])<<16 | uint32(b[4])<<24
	s.n7 = uint32(b[3]) | uint32(b[2])<<8 | uint32(b[1])<<16 | uint32(b[0])<<24

	needsReduce := s.overflows()
	_ = needsReduce
	s.reduce256(needsReduce)
	return needsReduce
}

func zeroBytes(b []byte) {
	for i := int32(0); i < int32(len(b)); i++ {
		b[i] = 0
	}
}

func (s *ModNScalar) SetByteSlice(b []byte) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).SetByteSlice called on nil"))
	}
	b32 := make([]byte, 32)
	_ = b32
	b = moxierun.Resize(b, int32(constantTimeMin(uint32(int32(len(b))), 32)))

	mxutil.CopyAt(b32, 32-int32(len(b)), b)
	result := s.SetBytes(b32)
	_ = result
	zeroBytes(b32)
	return result != 0
}

func (s *ModNScalar) PutBytesUnchecked(b []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).PutBytesUnchecked called on nil"))
	}

	b[31] = byte(s.n0)
	b[30] = byte(s.n0 >> 8)
	b[29] = byte(s.n0 >> 16)
	b[28] = byte(s.n0 >> 24)
	b[27] = byte(s.n1)
	b[26] = byte(s.n1 >> 8)
	b[25] = byte(s.n1 >> 16)
	b[24] = byte(s.n1 >> 24)
	b[23] = byte(s.n2)
	b[22] = byte(s.n2 >> 8)
	b[21] = byte(s.n2 >> 16)
	b[20] = byte(s.n2 >> 24)
	b[19] = byte(s.n3)
	b[18] = byte(s.n3 >> 8)
	b[17] = byte(s.n3 >> 16)
	b[16] = byte(s.n3 >> 24)
	b[15] = byte(s.n4)
	b[14] = byte(s.n4 >> 8)
	b[13] = byte(s.n4 >> 16)
	b[12] = byte(s.n4 >> 24)
	b[11] = byte(s.n5)
	b[10] = byte(s.n5 >> 8)
	b[9] = byte(s.n5 >> 16)
	b[8] = byte(s.n5 >> 24)
	b[7] = byte(s.n6)
	b[6] = byte(s.n6 >> 8)
	b[5] = byte(s.n6 >> 16)
	b[4] = byte(s.n6 >> 24)
	b[3] = byte(s.n7)
	b[2] = byte(s.n7 >> 8)
	b[1] = byte(s.n7 >> 16)
	b[0] = byte(s.n7 >> 24)
}

func (s *ModNScalar) PutBytes(b []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).PutBytes called on nil"))
	}
	if int32(len(b)) < 32 {
		moxierun.Fatal(moxierun.Lit("secp256k1: ModNScalar.PutBytes needs 32 bytes"))
	}
	s.PutBytesUnchecked(b)
}

func (s *ModNScalar) Bytes() (out []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Bytes called on nil"))
	}
	b := make([]byte, 32)
	_ = b
	s.PutBytesUnchecked(b)
	return []byte(b)
}

func (s *ModNScalar) IsOdd() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).IsOdd called on nil"))
	}

	return s.n0&1 == 1
}

func (s *ModNScalar) Equals(val *ModNScalar) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Equals called on nil"))
	}

	acc := (s.n0 ^ val.n0) | (s.n1 ^ val.n1) | (s.n2 ^ val.n2) | (s.n3 ^ val.n3) | (s.n4 ^ val.n4) | (s.n5 ^ val.n5) | (s.n6 ^ val.n6) | (s.n7 ^ val.n7)
	_ = acc
	return acc == 0
}

func (s *ModNScalar) Add2(val1 *ModNScalar, val2 *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Add2 called on nil"))
	}
	c := uint64(val1.n0) + uint64(val2.n0)
	_ = c
	s.n0 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n1) + uint64(val2.n1)
	s.n1 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n2) + uint64(val2.n2)
	s.n2 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n3) + uint64(val2.n3)
	s.n3 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n4) + uint64(val2.n4)
	s.n4 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n5) + uint64(val2.n5)
	s.n5 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n6) + uint64(val2.n6)
	s.n6 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + uint64(val1.n7) + uint64(val2.n7)
	s.n7 = uint32(c & uint64(uint32Mask))

	s.reduce256(uint32(c>>32) + s.overflows())
	return s
}

func (s *ModNScalar) Add(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Add called on nil"))
	}
	return s.Add2(s, val)
}

type accumulator96 struct {
	n0 uint32
	n1 uint32
	n2 uint32
}

func (a *accumulator96) Add(v uint64) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*accumulator96).Add called on nil"))
	}
	low := uint32(v & uint64(uint32Mask))
	_ = low
	hi := uint32(v >> 32)
	_ = hi
	a.n0 += low
	hi += constantTimeLess(a.n0, low)
	a.n1 += hi
	a.n2 += constantTimeLess(a.n1, hi)
}

func (a *accumulator96) Rsh32() {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*accumulator96).Rsh32 called on nil"))
	}
	a.n0 = a.n1
	a.n1 = a.n2
	a.n2 = 0
}

func (s *ModNScalar) reduce385(t0 uint64, t1 uint64, t2 uint64, t3 uint64, t4 uint64, t5 uint64, t6 uint64, t7 uint64, t8 uint64, t9 uint64, t10 uint64, t11 uint64, t12 uint64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).reduce385 called on nil"))
	}

	var acc accumulator96
	_ = acc
	acc.n0 = uint32(t0)
	acc.Add(t8 * uint64(orderComplementWordZero))
	t0 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t1)
	acc.Add(t8 * uint64(orderComplementWordOne))
	acc.Add(t9 * uint64(orderComplementWordZero))
	t1 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t2)
	acc.Add(t8 * uint64(orderComplementWordTwo))
	acc.Add(t9 * uint64(orderComplementWordOne))
	acc.Add(t10 * uint64(orderComplementWordZero))
	t2 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t3)
	acc.Add(t8 * uint64(orderComplementWordThree))
	acc.Add(t9 * uint64(orderComplementWordTwo))
	acc.Add(t10 * uint64(orderComplementWordOne))
	acc.Add(t11 * uint64(orderComplementWordZero))
	t3 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t4)
	acc.Add(t8)
	acc.Add(t9 * uint64(orderComplementWordThree))
	acc.Add(t10 * uint64(orderComplementWordTwo))
	acc.Add(t11 * uint64(orderComplementWordOne))
	acc.Add(t12 * uint64(orderComplementWordZero))
	t4 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t5)

	acc.Add(t9)
	acc.Add(t10 * uint64(orderComplementWordThree))
	acc.Add(t11 * uint64(orderComplementWordTwo))
	acc.Add(t12 * uint64(orderComplementWordOne))
	t5 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t6)

	acc.Add(t10)
	acc.Add(t11 * uint64(orderComplementWordThree))
	acc.Add(t12 * uint64(orderComplementWordTwo))
	t6 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t7)

	acc.Add(t11)
	acc.Add(t12 * uint64(orderComplementWordThree))
	t7 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t12)
	t8 = uint64(acc.n0)

	c := t0 + t8*uint64(orderComplementWordZero)
	_ = c
	s.n0 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t1 + t8*uint64(orderComplementWordOne)
	s.n1 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t2 + t8*uint64(orderComplementWordTwo)
	s.n2 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t3 + t8*uint64(orderComplementWordThree)
	s.n3 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t4 + t8
	s.n4 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t5
	s.n5 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t6
	s.n6 = uint32(c & uint64(uint32Mask))
	c = (c >> 32) + t7
	s.n7 = uint32(c & uint64(uint32Mask))

	s.reduce256(uint32(c>>32) + s.overflows())
}

func (s *ModNScalar) reduce512(t0 uint64, t1 uint64, t2 uint64, t3 uint64, t4 uint64, t5 uint64, t6 uint64, t7 uint64, t8 uint64, t9 uint64, t10 uint64, t11 uint64, t12 uint64, t13 uint64, t14 uint64, t15 uint64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).reduce512 called on nil"))
	}

	var acc accumulator96
	_ = acc
	acc.n0 = uint32(t0)
	acc.Add(t8 * uint64(orderComplementWordZero))
	t0 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t1)
	acc.Add(t8 * uint64(orderComplementWordOne))
	acc.Add(t9 * uint64(orderComplementWordZero))
	t1 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t2)
	acc.Add(t8 * uint64(orderComplementWordTwo))
	acc.Add(t9 * uint64(orderComplementWordOne))
	acc.Add(t10 * uint64(orderComplementWordZero))
	t2 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t3)
	acc.Add(t8 * uint64(orderComplementWordThree))
	acc.Add(t9 * uint64(orderComplementWordTwo))
	acc.Add(t10 * uint64(orderComplementWordOne))
	acc.Add(t11 * uint64(orderComplementWordZero))
	t3 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t4)
	acc.Add(t8)
	acc.Add(t9 * uint64(orderComplementWordThree))
	acc.Add(t10 * uint64(orderComplementWordTwo))
	acc.Add(t11 * uint64(orderComplementWordOne))
	acc.Add(t12 * uint64(orderComplementWordZero))
	t4 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t5)

	acc.Add(t9)
	acc.Add(t10 * uint64(orderComplementWordThree))
	acc.Add(t11 * uint64(orderComplementWordTwo))
	acc.Add(t12 * uint64(orderComplementWordOne))
	acc.Add(t13 * uint64(orderComplementWordZero))
	t5 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t6)

	acc.Add(t10)
	acc.Add(t11 * uint64(orderComplementWordThree))
	acc.Add(t12 * uint64(orderComplementWordTwo))
	acc.Add(t13 * uint64(orderComplementWordOne))
	acc.Add(t14 * uint64(orderComplementWordZero))
	t6 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t7)

	acc.Add(t11)
	acc.Add(t12 * uint64(orderComplementWordThree))
	acc.Add(t13 * uint64(orderComplementWordTwo))
	acc.Add(t14 * uint64(orderComplementWordOne))
	acc.Add(t15 * uint64(orderComplementWordZero))
	t7 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t12)
	acc.Add(t13 * uint64(orderComplementWordThree))
	acc.Add(t14 * uint64(orderComplementWordTwo))
	acc.Add(t15 * uint64(orderComplementWordOne))
	t8 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t13)
	acc.Add(t14 * uint64(orderComplementWordThree))
	acc.Add(t15 * uint64(orderComplementWordTwo))
	t9 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t14)
	acc.Add(t15 * uint64(orderComplementWordThree))
	t10 = uint64(acc.n0)
	acc.Rsh32()

	acc.Add(t15)
	t11 = uint64(acc.n0)
	acc.Rsh32()

	t12 = uint64(acc.n0)

	s.reduce385(t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, t10, t11, t12)
}

func (s *ModNScalar) Mul2(val *ModNScalar, val2 *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Mul2 called on nil"))
	}

	var acc accumulator96
	_ = acc
	acc.Add(uint64(val.n0) * uint64(val2.n0))
	t0 := uint64(acc.n0)
	_ = t0
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n1))
	acc.Add(uint64(val.n1) * uint64(val2.n0))
	t1 := uint64(acc.n0)
	_ = t1
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n2))
	acc.Add(uint64(val.n1) * uint64(val2.n1))
	acc.Add(uint64(val.n2) * uint64(val2.n0))
	t2 := uint64(acc.n0)
	_ = t2
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n3))
	acc.Add(uint64(val.n1) * uint64(val2.n2))
	acc.Add(uint64(val.n2) * uint64(val2.n1))
	acc.Add(uint64(val.n3) * uint64(val2.n0))
	t3 := uint64(acc.n0)
	_ = t3
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n4))
	acc.Add(uint64(val.n1) * uint64(val2.n3))
	acc.Add(uint64(val.n2) * uint64(val2.n2))
	acc.Add(uint64(val.n3) * uint64(val2.n1))
	acc.Add(uint64(val.n4) * uint64(val2.n0))
	t4 := uint64(acc.n0)
	_ = t4
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n5))
	acc.Add(uint64(val.n1) * uint64(val2.n4))
	acc.Add(uint64(val.n2) * uint64(val2.n3))
	acc.Add(uint64(val.n3) * uint64(val2.n2))
	acc.Add(uint64(val.n4) * uint64(val2.n1))
	acc.Add(uint64(val.n5) * uint64(val2.n0))
	t5 := uint64(acc.n0)
	_ = t5
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n6))
	acc.Add(uint64(val.n1) * uint64(val2.n5))
	acc.Add(uint64(val.n2) * uint64(val2.n4))
	acc.Add(uint64(val.n3) * uint64(val2.n3))
	acc.Add(uint64(val.n4) * uint64(val2.n2))
	acc.Add(uint64(val.n5) * uint64(val2.n1))
	acc.Add(uint64(val.n6) * uint64(val2.n0))
	t6 := uint64(acc.n0)
	_ = t6
	acc.Rsh32()

	acc.Add(uint64(val.n0) * uint64(val2.n7))
	acc.Add(uint64(val.n1) * uint64(val2.n6))
	acc.Add(uint64(val.n2) * uint64(val2.n5))
	acc.Add(uint64(val.n3) * uint64(val2.n4))
	acc.Add(uint64(val.n4) * uint64(val2.n3))
	acc.Add(uint64(val.n5) * uint64(val2.n2))
	acc.Add(uint64(val.n6) * uint64(val2.n1))
	acc.Add(uint64(val.n7) * uint64(val2.n0))
	t7 := uint64(acc.n0)
	_ = t7
	acc.Rsh32()

	acc.Add(uint64(val.n1) * uint64(val2.n7))
	acc.Add(uint64(val.n2) * uint64(val2.n6))
	acc.Add(uint64(val.n3) * uint64(val2.n5))
	acc.Add(uint64(val.n4) * uint64(val2.n4))
	acc.Add(uint64(val.n5) * uint64(val2.n3))
	acc.Add(uint64(val.n6) * uint64(val2.n2))
	acc.Add(uint64(val.n7) * uint64(val2.n1))
	t8 := uint64(acc.n0)
	_ = t8
	acc.Rsh32()

	acc.Add(uint64(val.n2) * uint64(val2.n7))
	acc.Add(uint64(val.n3) * uint64(val2.n6))
	acc.Add(uint64(val.n4) * uint64(val2.n5))
	acc.Add(uint64(val.n5) * uint64(val2.n4))
	acc.Add(uint64(val.n6) * uint64(val2.n3))
	acc.Add(uint64(val.n7) * uint64(val2.n2))
	t9 := uint64(acc.n0)
	_ = t9
	acc.Rsh32()

	acc.Add(uint64(val.n3) * uint64(val2.n7))
	acc.Add(uint64(val.n4) * uint64(val2.n6))
	acc.Add(uint64(val.n5) * uint64(val2.n5))
	acc.Add(uint64(val.n6) * uint64(val2.n4))
	acc.Add(uint64(val.n7) * uint64(val2.n3))
	t10 := uint64(acc.n0)
	_ = t10
	acc.Rsh32()

	acc.Add(uint64(val.n4) * uint64(val2.n7))
	acc.Add(uint64(val.n5) * uint64(val2.n6))
	acc.Add(uint64(val.n6) * uint64(val2.n5))
	acc.Add(uint64(val.n7) * uint64(val2.n4))
	t11 := uint64(acc.n0)
	_ = t11
	acc.Rsh32()

	acc.Add(uint64(val.n5) * uint64(val2.n7))
	acc.Add(uint64(val.n6) * uint64(val2.n6))
	acc.Add(uint64(val.n7) * uint64(val2.n5))
	t12 := uint64(acc.n0)
	_ = t12
	acc.Rsh32()

	acc.Add(uint64(val.n6) * uint64(val2.n7))
	acc.Add(uint64(val.n7) * uint64(val2.n6))
	t13 := uint64(acc.n0)
	_ = t13
	acc.Rsh32()

	acc.Add(uint64(val.n7) * uint64(val2.n7))
	t14 := uint64(acc.n0)
	_ = t14
	acc.Rsh32()

	t15 := uint64(acc.n0)
	_ = t15

	s.reduce512(t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, t10, t11, t12, t13, t14, t15)
	return s
}

func (s *ModNScalar) Mul(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Mul called on nil"))
	}
	return s.Mul2(s, val)
}

func (s *ModNScalar) SquareVal(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).SquareVal called on nil"))
	}

	return s.Mul2(val, val)
}

func (s *ModNScalar) Square() (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Square called on nil"))
	}
	return s.SquareVal(s)
}

func (s *ModNScalar) NegateVal(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).NegateVal called on nil"))
	}

	acc := val.n0 | val.n1 | val.n2 | val.n3 | val.n4 | val.n5 | val.n6 | val.n7
	_ = acc
	mask := uint64(uint32(uint32Mask) * constantTimeNotEq(acc, 0))
	_ = mask
	c := uint64(orderWordZero) + (uint64(^val.n0) + 1)
	_ = c
	s.n0 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordOne) + uint64(^val.n1)
	s.n1 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordTwo) + uint64(^val.n2)
	s.n2 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordThree) + uint64(^val.n3)
	s.n3 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordFour) + uint64(^val.n4)
	s.n4 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordFive) + uint64(^val.n5)
	s.n5 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordSix) + uint64(^val.n6)
	s.n6 = uint32(c & mask)
	c = (c >> 32) + uint64(orderWordSeven) + uint64(^val.n7)
	s.n7 = uint32(c & mask)
	return s
}

func (s *ModNScalar) Negate() (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).Negate called on nil"))
	}
	return s.NegateVal(s)
}

func (s *ModNScalar) InverseValNonConst(val *ModNScalar) (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).InverseValNonConst called on nil"))
	}

	valBytes := val.Bytes()
	_ = valBytes
	bigVal := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(valBytes)
	}()
	_ = bigVal
	bigVal.ModInverse(bigVal, Params().N)
	s.SetByteSlice(bigVal.Bytes())
	return s
}

func (s *ModNScalar) InverseNonConst() (out *ModNScalar) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).InverseNonConst called on nil"))
	}
	return s.InverseValNonConst(s)
}

func (s *ModNScalar) IsOverHalfOrder() (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*ModNScalar).IsOverHalfOrder called on nil"))
	}

	result := constantTimeGreater(s.n7, halfOrderWordSeven)
	_ = result
	highWordsEqual := constantTimeEq(s.n7, halfOrderWordSeven)
	_ = highWordsEqual
	highWordsEqual &= constantTimeEq(s.n6, halfOrderWordSix)
	highWordsEqual &= constantTimeEq(s.n5, halfOrderWordFive)
	highWordsEqual &= constantTimeEq(s.n4, halfOrderWordFour)
	result |= highWordsEqual & constantTimeGreater(s.n3, halfOrderWordThree)
	highWordsEqual &= constantTimeEq(s.n3, halfOrderWordThree)
	result |= highWordsEqual & constantTimeGreater(s.n2, halfOrderWordTwo)
	highWordsEqual &= constantTimeEq(s.n2, halfOrderWordTwo)
	result |= highWordsEqual & constantTimeGreater(s.n1, halfOrderWordOne)
	highWordsEqual &= constantTimeEq(s.n1, halfOrderWordOne)
	result |= highWordsEqual & constantTimeGreater(s.n0, halfOrderWordZero)
	return result != 0
}

//mxtogo:generated stringer
func (v accumulator96) String() string {
	return string(moxierun.Render(v))
}
