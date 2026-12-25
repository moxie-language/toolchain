package field

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type uint128 struct {
	lo uint64
	hi uint64
}

func mul(a uint64, b uint64) (ret0 uint128) {
	hi, lo := bits.Mul64(a, b)
	_ = hi
	_ = lo
	return uint128{lo, hi}
}

func addMul(v uint128, a uint64, b uint64) (ret0 uint128) {
	hi, lo := bits.Mul64(a, b)
	_ = hi
	_ = lo
	lo, c := bits.Add64(lo, v.lo, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, v.hi, c)
	return uint128{lo, hi}
}

func mul19(v uint64) (ret0 uint64) {

	return v + (v+v<<3)<<1
}

func addMul19(v uint128, a uint64, b uint64) (ret0 uint128) {
	hi, lo := bits.Mul64(mul19(a), b)
	_ = hi
	_ = lo
	lo, c := bits.Add64(lo, v.lo, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, v.hi, c)
	return uint128{lo, hi}
}

func addMul38(v uint128, a uint64, b uint64) (ret0 uint128) {
	hi, lo := bits.Mul64(mul19(a), b*2)
	_ = hi
	_ = lo
	lo, c := bits.Add64(lo, v.lo, 0)
	_ = lo
	_ = c
	hi, _ = bits.Add64(hi, v.hi, c)
	return uint128{lo, hi}
}

func shiftRightBy51(a uint128) (ret0 uint64) {
	return (a.hi << (64 - 51)) | (a.lo >> 51)
}

func feMulGeneric(v *Element, a *Element, b *Element) {
	a0 := a.l0
	_ = a0
	a1 := a.l1
	_ = a1
	a2 := a.l2
	_ = a2
	a3 := a.l3
	_ = a3
	a4 := a.l4
	_ = a4
	b0 := b.l0
	_ = b0
	b1 := b.l1
	_ = b1
	b2 := b.l2
	_ = b2
	b3 := b.l3
	_ = b3
	b4 := b.l4
	_ = b4

	r0 := mul(a0, b0)
	_ = r0
	r0 = addMul19(r0, a1, b4)
	r0 = addMul19(r0, a2, b3)
	r0 = addMul19(r0, a3, b2)
	r0 = addMul19(r0, a4, b1)

	r1 := mul(a0, b1)
	_ = r1
	r1 = addMul(r1, a1, b0)
	r1 = addMul19(r1, a2, b4)
	r1 = addMul19(r1, a3, b3)
	r1 = addMul19(r1, a4, b2)

	r2 := mul(a0, b2)
	_ = r2
	r2 = addMul(r2, a1, b1)
	r2 = addMul(r2, a2, b0)
	r2 = addMul19(r2, a3, b4)
	r2 = addMul19(r2, a4, b3)

	r3 := mul(a0, b3)
	_ = r3
	r3 = addMul(r3, a1, b2)
	r3 = addMul(r3, a2, b1)
	r3 = addMul(r3, a3, b0)
	r3 = addMul19(r3, a4, b4)

	r4 := mul(a0, b4)
	_ = r4
	r4 = addMul(r4, a1, b3)
	r4 = addMul(r4, a2, b2)
	r4 = addMul(r4, a3, b1)
	r4 = addMul(r4, a4, b0)

	c0 := shiftRightBy51(r0)
	_ = c0
	c1 := shiftRightBy51(r1)
	_ = c1
	c2 := shiftRightBy51(r2)
	_ = c2
	c3 := shiftRightBy51(r3)
	_ = c3
	c4 := shiftRightBy51(r4)
	_ = c4
	rr0 := r0.lo&maskLow51Bits + mul19(c4)
	_ = rr0
	rr1 := r1.lo&maskLow51Bits + c0
	_ = rr1
	rr2 := r2.lo&maskLow51Bits + c1
	_ = rr2
	rr3 := r3.lo&maskLow51Bits + c2
	_ = rr3
	rr4 := r4.lo&maskLow51Bits + c3
	_ = rr4

	v.l0 = rr0&maskLow51Bits + mul19(rr4>>51)
	v.l1 = rr1&maskLow51Bits + rr0>>51
	v.l2 = rr2&maskLow51Bits + rr1>>51
	v.l3 = rr3&maskLow51Bits + rr2>>51
	v.l4 = rr4&maskLow51Bits + rr3>>51
}

func feSquareGeneric(v *Element, a *Element) {
	l0 := a.l0
	_ = l0
	l1 := a.l1
	_ = l1
	l2 := a.l2
	_ = l2
	l3 := a.l3
	_ = l3
	l4 := a.l4
	_ = l4

	r0 := mul(l0, l0)
	_ = r0
	r0 = addMul38(r0, l1, l4)
	r0 = addMul38(r0, l2, l3)

	r1 := mul(l0*2, l1)
	_ = r1
	r1 = addMul38(r1, l2, l4)
	r1 = addMul19(r1, l3, l3)

	r2 := mul(l0*2, l2)
	_ = r2
	r2 = addMul(r2, l1, l1)
	r2 = addMul38(r2, l3, l4)

	r3 := mul(l0*2, l3)
	_ = r3
	r3 = addMul(r3, l1*2, l2)
	r3 = addMul19(r3, l4, l4)

	r4 := mul(l0*2, l4)
	_ = r4
	r4 = addMul(r4, l1*2, l3)
	r4 = addMul(r4, l2, l2)
	c0 := shiftRightBy51(r0)
	_ = c0
	c1 := shiftRightBy51(r1)
	_ = c1
	c2 := shiftRightBy51(r2)
	_ = c2
	c3 := shiftRightBy51(r3)
	_ = c3
	c4 := shiftRightBy51(r4)
	_ = c4
	rr0 := r0.lo&maskLow51Bits + mul19(c4)
	_ = rr0
	rr1 := r1.lo&maskLow51Bits + c0
	_ = rr1
	rr2 := r2.lo&maskLow51Bits + c1
	_ = rr2
	rr3 := r3.lo&maskLow51Bits + c2
	_ = rr3
	rr4 := r4.lo&maskLow51Bits + c3
	_ = rr4
	v.l0 = rr0&maskLow51Bits + mul19(rr4>>51)
	v.l1 = rr1&maskLow51Bits + rr0>>51
	v.l2 = rr2&maskLow51Bits + rr1>>51
	v.l3 = rr3&maskLow51Bits + rr2>>51
	v.l4 = rr4&maskLow51Bits + rr3>>51
}

func (v *Element) carryPropagate() (ret0 *Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: field.(*Element).carryPropagate called on nil"))
	}

	l0 := v.l0
	_ = l0
	v.l0 = v.l0&maskLow51Bits + mul19(v.l4>>51)
	v.l4 = v.l4&maskLow51Bits + v.l3>>51
	v.l3 = v.l3&maskLow51Bits + v.l2>>51
	v.l2 = v.l2&maskLow51Bits + v.l1>>51
	v.l1 = v.l1&maskLow51Bits + l0>>51
	return v
}

//mxtogo:generated stringer
func (v uint128) String() string {
	return string(moxierun.Render(v))
}
