package field

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type Element struct {
	l0 uint64
	l1 uint64
	l2 uint64
	l3 uint64
	l4 uint64
}

var maskLow51Bits uint64 = (1 << 51) - 1

func _feZero() (ret0 *Element) { return &Element{0, 0, 0, 0, 0} }

func (v *Element) Zero() (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Zero called on nil"))
	}
	*v = *_feZero()
	return v
}

func _feOne() (ret0 *Element) { return &Element{1, 0, 0, 0, 0} }

func (v *Element) One() (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).One called on nil"))
	}
	*v = *_feOne()
	return v
}

func (v *Element) reduce() (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).reduce called on nil"))
	}
	v.carryPropagate()

	c := (v.l0 + 19) >> 51
	_ = c
	c = (v.l1 + c) >> 51
	c = (v.l2 + c) >> 51
	c = (v.l3 + c) >> 51
	c = (v.l4 + c) >> 51

	v.l0 += 19 * c
	v.l1 += v.l0 >> 51
	v.l0 = v.l0 & maskLow51Bits
	v.l2 += v.l1 >> 51
	v.l1 = v.l1 & maskLow51Bits
	v.l3 += v.l2 >> 51
	v.l2 = v.l2 & maskLow51Bits
	v.l4 += v.l3 >> 51
	v.l3 = v.l3 & maskLow51Bits

	v.l4 = v.l4 & maskLow51Bits
	return v
}

func (v *Element) Add(a *Element, b *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Add called on nil"))
	}
	v.l0 = a.l0 + b.l0
	v.l1 = a.l1 + b.l1
	v.l2 = a.l2 + b.l2
	v.l3 = a.l3 + b.l3
	v.l4 = a.l4 + b.l4
	return v.carryPropagate()
}

func (v *Element) Subtract(a *Element, b *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Subtract called on nil"))
	}

	v.l0 = (a.l0 + 0xFFFFFFFFFFFDA) - b.l0
	v.l1 = (a.l1 + 0xFFFFFFFFFFFFE) - b.l1
	v.l2 = (a.l2 + 0xFFFFFFFFFFFFE) - b.l2
	v.l3 = (a.l3 + 0xFFFFFFFFFFFFE) - b.l3
	v.l4 = (a.l4 + 0xFFFFFFFFFFFFE) - b.l4
	return v.carryPropagate()
}

func (v *Element) Negate(a *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Negate called on nil"))
	}
	return v.Subtract(_feZero(), a)
}

func (v *Element) Invert(z *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Invert called on nil"))
	}

	var z2, z9, z11, z2_5_0, z2_10_0, z2_20_0, z2_50_0, z2_100_0, t Element
	_ = z2
	_ = z9
	_ = z11
	_ = z2_5_0
	_ = z2_10_0
	_ = z2_20_0
	_ = z2_50_0
	_ = z2_100_0
	_ = t
	z2.Square(z)
	t.Square(&z2)
	t.Square(&t)
	z9.Multiply(&t, z)
	z11.Multiply(&z9, &z2)
	t.Square(&z11)
	z2_5_0.Multiply(&t, &z9)
	t.Square(&z2_5_0)
	for i := int32(0); i < 4; i++ {
		t.Square(&t)
	}
	z2_10_0.Multiply(&t, &z2_5_0)
	t.Square(&z2_10_0)
	for i := int32(0); i < 9; i++ {
		t.Square(&t)
	}
	z2_20_0.Multiply(&t, &z2_10_0)
	t.Square(&z2_20_0)
	for i := int32(0); i < 19; i++ {
		t.Square(&t)
	}
	t.Multiply(&t, &z2_20_0)
	t.Square(&t)
	for i := int32(0); i < 9; i++ {
		t.Square(&t)
	}
	z2_50_0.Multiply(&t, &z2_10_0)
	t.Square(&z2_50_0)
	for i := int32(0); i < 49; i++ {
		t.Square(&t)
	}
	z2_100_0.Multiply(&t, &z2_50_0)
	t.Square(&z2_100_0)
	for i := int32(0); i < 99; i++ {
		t.Square(&t)
	}
	t.Multiply(&t, &z2_100_0)
	t.Square(&t)
	for i := int32(0); i < 49; i++ {
		t.Square(&t)
	}
	t.Multiply(&t, &z2_50_0)
	t.Square(&t)
	t.Square(&t)
	t.Square(&t)
	t.Square(&t)
	t.Square(&t)
	return v.Multiply(&t, &z11)
}

func (v *Element) Set(a *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Set called on nil"))
	}
	*v = *a
	return v
}

func (v *Element) SetBytes(x []byte) (ret0 *Element, ret1 error) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).SetBytes called on nil"))
	}
	if int32(len(x)) != 32 {
		return nil, errors.New(moxierun.Lit("edwards25519: invalid field element input size"))
	}

	v.l0 = byteorder.LEUint64(moxierun.Reslice(x, int32(0), int32(8)))
	v.l0 &= maskLow51Bits

	v.l1 = byteorder.LEUint64(moxierun.Reslice(x, int32(6), int32(14))) >> 3
	v.l1 &= maskLow51Bits

	v.l2 = byteorder.LEUint64(moxierun.Reslice(x, int32(12), int32(20))) >> 6
	v.l2 &= maskLow51Bits

	v.l3 = byteorder.LEUint64(moxierun.Reslice(x, int32(19), int32(27))) >> 1
	v.l3 &= maskLow51Bits

	v.l4 = byteorder.LEUint64(moxierun.Reslice(x, int32(24), int32(32))) >> 12
	v.l4 &= maskLow51Bits
	return v, nil
}

func (v *Element) Bytes() (ret0 []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Bytes called on nil"))
	}

	out := make([]byte, 32)
	_ = out
	return []byte(v.bytes(out))
}

func (v *Element) bytes(out []byte) (ret0 []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).bytes called on nil"))
	}
	t := *v
	_ = t
	t.reduce()

	u0 := t.l1<<51 | t.l0
	_ = u0
	u1 := t.l2<<(102-64) | t.l1>>(64-51)
	_ = u1
	u2 := t.l3<<(153-128) | t.l2>>(128-102)
	_ = u2
	u3 := t.l4<<(204-192) | t.l3>>(192-153)
	_ = u3
	byteorder.LEPutUint64At(out, 0*8, u0)
	byteorder.LEPutUint64At(out, 1*8, u1)
	byteorder.LEPutUint64At(out, 2*8, u2)
	byteorder.LEPutUint64At(out, 3*8, u3)
	return []byte(out)
}

func (v Element) Equal(u *Element) (ret0 int32) {
	sa, sv := u.Bytes(), v.Bytes()
	_ = sa
	_ = sv
	return subtle.ConstantTimeCompare(sa, sv)
}

func mask64Bits(cond int32) (ret0 uint64) { return ^(uint64(cond) - 1) }

func (v *Element) Select(a *Element, b *Element, cond int32) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Select called on nil"))
	}
	m := mask64Bits(cond)
	_ = m
	v.l0 = (m & a.l0) | (^m & b.l0)
	v.l1 = (m & a.l1) | (^m & b.l1)
	v.l2 = (m & a.l2) | (^m & b.l2)
	v.l3 = (m & a.l3) | (^m & b.l3)
	v.l4 = (m & a.l4) | (^m & b.l4)
	return v
}

func (v *Element) Swap(u *Element, cond int32) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Swap called on nil"))
	}
	m := mask64Bits(cond)
	_ = m
	t := m & (v.l0 ^ u.l0)
	_ = t
	v.l0 ^= t
	u.l0 ^= t
	t = m & (v.l1 ^ u.l1)
	v.l1 ^= t
	u.l1 ^= t
	t = m & (v.l2 ^ u.l2)
	v.l2 ^= t
	u.l2 ^= t
	t = m & (v.l3 ^ u.l3)
	v.l3 ^= t
	u.l3 ^= t
	t = m & (v.l4 ^ u.l4)
	v.l4 ^= t
	u.l4 ^= t
}

func (v *Element) IsNegative() (ret0 int32) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).IsNegative called on nil"))
	}
	return int32(v.Bytes()[0] & 1)
}

func (v *Element) Absolute(u *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Absolute called on nil"))
	}
	return v.Select(func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Negate(u)
	}(), u, u.IsNegative())
}

func (v *Element) Multiply(x *Element, y *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Multiply called on nil"))
	}
	feMul(v, x, y)
	return v
}

func (v *Element) Square(x *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Square called on nil"))
	}
	feSquare(v, x)
	return v
}

func (v *Element) Mult32(x *Element, y uint32) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Mult32 called on nil"))
	}
	x0lo, x0hi := mul51(x.l0, y)
	_ = x0lo
	_ = x0hi
	x1lo, x1hi := mul51(x.l1, y)
	_ = x1lo
	_ = x1hi
	x2lo, x2hi := mul51(x.l2, y)
	_ = x2lo
	_ = x2hi
	x3lo, x3hi := mul51(x.l3, y)
	_ = x3lo
	_ = x3hi
	x4lo, x4hi := mul51(x.l4, y)
	_ = x4lo
	_ = x4hi
	v.l0 = x0lo + 19*x4hi
	v.l1 = x1lo + x0hi
	v.l2 = x2lo + x1hi
	v.l3 = x3lo + x2hi
	v.l4 = x4lo + x3hi

	return v
}

func mul51(a uint64, b uint32) (lo uint64, hi uint64) {
	mh, ml := bits.Mul64(a, uint64(b))
	_ = mh
	_ = ml
	lo = ml & maskLow51Bits
	hi = (mh << 13) | (ml >> 51)
	return lo, hi
}

func (v *Element) Pow22523(x *Element) (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).Pow22523 called on nil"))
	}
	var t0, t1, t2 Element
	_ = t0
	_ = t1
	_ = t2
	t0.Square(x)
	t1.Square(&t0)
	t1.Square(&t1)
	t1.Multiply(x, &t1)
	t0.Multiply(&t0, &t1)
	t0.Square(&t0)
	t0.Multiply(&t1, &t0)
	t1.Square(&t0)
	for i := int32(1); i < 5; i++ {

		t1.Square(&t1)
	}
	t0.Multiply(&t1, &t0)
	t1.Square(&t0)
	for i := int32(1); i < 10; i++ {

		t1.Square(&t1)
	}
	t1.Multiply(&t1, &t0)
	t2.Square(&t1)
	for i := int32(1); i < 20; i++ {

		t2.Square(&t2)
	}
	t1.Multiply(&t2, &t1)
	t1.Square(&t1)
	for i := int32(1); i < 10; i++ {

		t1.Square(&t1)
	}
	t0.Multiply(&t1, &t0)
	t1.Square(&t0)
	for i := int32(1); i < 50; i++ {

		t1.Square(&t1)
	}
	t1.Multiply(&t1, &t0)
	t2.Square(&t1)
	for i := int32(1); i < 100; i++ {

		t2.Square(&t2)
	}
	t1.Multiply(&t2, &t1)
	t1.Square(&t1)
	for i := int32(1); i < 50; i++ {

		t1.Square(&t1)
	}
	t0.Multiply(&t1, &t0)
	t0.Square(&t0)
	t0.Square(&t0)
	return v.Multiply(&t0, x)
}

func _sqrtM1() (ret0 *Element) {
	return &Element{1718705420411056, 234908883556509, 2233514472574048, 2117202627021982, 765476049583133}
}

func (r *Element) SqrtRatio(u *Element, v *Element) (R *Element, wasSquare int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).SqrtRatio called on nil"))
	}
	t0 := &Element{}
	_ = t0

	v2 := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(v)
	}()
	_ = v2
	uv3 := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(u, t0.Multiply(v2, v))
	}()
	_ = uv3
	uv7 := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(uv3, t0.Square(v2))
	}()
	_ = uv7
	rr := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(uv3, t0.Pow22523(uv7))
	}()
	_ = rr
	check := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(v, t0.Square(rr))
	}()
	_ = check
	sqrtM1 := _sqrtM1()
	_ = sqrtM1
	uNeg := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Negate(u)
	}()
	_ = uNeg
	correctSignSqrt := check.Equal(u)
	_ = correctSignSqrt
	flippedSignSqrt := check.Equal(uNeg)
	_ = flippedSignSqrt
	flippedSignSqrtI := check.Equal(t0.Multiply(uNeg, sqrtM1))
	_ = flippedSignSqrtI
	rPrime := func() *Element {
		__moxie_recv := (&Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(rr, sqrtM1)
	}()
	_ = rPrime

	rr.Select(rPrime, rr, flippedSignSqrt|flippedSignSqrtI)
	r.Absolute(rr)
	return r, correctSignSqrt | flippedSignSqrt
}

//mxtogo:generated stringer
func (v Element) String() string {
	return string(moxierun.Render(v))
}
