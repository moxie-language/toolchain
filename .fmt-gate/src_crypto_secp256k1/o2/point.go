package secp256k1

import "moxieout/moxierun"

type Point struct {
	X Fe
	Y Fe
	Z Fe
}

type AffinePoint struct {
	X Fe
	Y Fe
}

func G() (p AffinePoint) {
	p = AffinePoint{X: Fe{0x59F2815B16F81798, 0x029BFCDB2DCE28D9, 0x55A06295CE870B07, 0x79BE667EF9DCBBAC}, Y: Fe{0x9C47D08FFB10D4B8, 0xFD17B448A6855419, 0x5DA4FBFC0E1108A8, 0x483ADA7726A3C465}}
	return
}

func curveN() (n Fe) {
	n = make(Fe, 4)
	n = Fe{0xBFD25E8CD0364141, 0xBAAEDCE6AF48A03B, 0xFFFFFFFFFFFFFFFE, 0xFFFFFFFFFFFFFFFF}
	return
}

func Infinity() (p Point) {
	p = Point{_feZero(), _feOne(), _feZero()}
	return
}

func pointFromAffine(p AffinePoint) (r Point) {
	r = Point{p.X, p.Y, _feOne()}
	return
}

func (p *Point) toAffine() (r AffinePoint) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*Point).toAffine called on nil"))
	}
	if feIsZero(p.Z) {
		return
	}
	zInv := feInv(p.Z)
	_ = zInv
	z2 := feSqr(zInv)
	_ = z2
	z3 := feMul(z2, zInv)
	_ = z3
	r = AffinePoint{X: feMul(p.X, z2), Y: feMul(p.Y, z3)}
	return
}

func (p *Point) isInfinity() (z bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*Point).isInfinity called on nil"))
	}
	z = feIsZero(p.Z)
	return
}

func pointDouble(p Point) (r Point) {
	if feIsZero(p.Z) {
		r = p
		return
	}
	a := feSqr(p.X)
	_ = a
	b := feSqr(p.Y)
	_ = b
	c := feSqr(b)
	_ = c
	xb := feAdd(p.X, b)
	_ = xb
	xb2 := feSqr(xb)
	_ = xb2
	d := feSub(feSub(xb2, a), c)
	_ = d
	d = feAdd(d, d)
	e := feAdd(feAdd(a, a), a)
	_ = e
	f := feSqr(e)
	_ = f
	r.X = feSub(f, feAdd(d, d))
	r.Y = feMul(e, feSub(d, r.X))
	c8 := feAdd(c, c)
	_ = c8
	c8 = feAdd(c8, c8)
	c8 = feAdd(c8, c8)
	r.Y = feSub(r.Y, c8)
	r.Z = feMul(p.Y, p.Z)
	r.Z = feAdd(r.Z, r.Z)
	return
}

func pointAdd(p Point, q Point) (r Point) {
	if feIsZero(p.Z) {
		r = q
		return
	}
	if feIsZero(q.Z) {
		r = p
		return
	}
	z1sq := feSqr(p.Z)
	_ = z1sq
	z2sq := feSqr(q.Z)
	_ = z2sq
	u1 := feMul(p.X, z2sq)
	_ = u1
	u2 := feMul(q.X, z1sq)
	_ = u2
	s1 := feMul(p.Y, feMul(z2sq, q.Z))
	_ = s1
	s2 := feMul(q.Y, feMul(z1sq, p.Z))
	_ = s2
	if moxierun.SliceEqual(u1, u2) {
		if moxierun.SliceEqual(s1, s2) {
			r = pointDouble(p)
			return
		}
		r = Infinity()
		return
	}
	h := feSub(u2, u1)
	_ = h
	rv := feSub(s2, s1)
	_ = rv
	h2 := feSqr(h)
	_ = h2
	h3 := feMul(h2, h)
	_ = h3
	r.X = feSub(feSub(feSqr(rv), h3), feAdd(feMul(u1, h2), feMul(u1, h2)))
	r.Y = feSub(feMul(rv, feSub(feMul(u1, h2), r.X)), feMul(s1, h3))
	r.Z = feMul(feMul(p.Z, q.Z), h)
	return
}

func varTimeScalarMult(p Point, k Fe) (r Point) {
	r = Infinity()
	current := p
	_ = current
	for i := int32(0); i < 4; i++ {
		w := k[i]
		_ = w
		for bit := int32(0); bit < 64; bit++ {
			if w&1 == 1 {
				r = pointAdd(r, current)
			}
			current = pointDouble(current)
			w >>= 1
		}
	}
	return
}

func constantTimeByteEq(a uint8, b uint8) (eq int32) {
	x := uint32(a ^ b)
	_ = x
	x |= x >> 4
	x |= x >> 2
	x |= x >> 1
	eq = int32(1 ^ (x & 1))
	return
}

func pointCondSelect(a Point, b Point, cond int32) (r Point) {
	r = Point{feCondSelect(a.X, b.X, cond), feCondSelect(a.Y, b.Y, cond), feCondSelect(a.Z, b.Z, cond)}
	return
}

func pointCondNeg(p Point, cond int32) (r Point) {
	r = Point{p.X, feCondNeg(p.Y, cond), p.Z}
	return
}

type projLookupTable struct {
	points []Point
}

func (t *projLookupTable) fromPoint(q Point) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*projLookupTable).fromPoint called on nil"))
	}
	t.points = make([]Point, 8)
	t.points[0] = q
	for i := int32(0); i < 7; i++ {
		t.points[i+1] = pointAdd(q, t.points[i])
	}
}

func (t *projLookupTable) selectInto(dest *Point, x int8) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*projLookupTable).selectInto called on nil"))
	}
	xmask := int32(x >> 7)
	_ = xmask
	xabs := uint8((x + int8(xmask)) ^ int8(xmask))
	_ = xabs
	*dest = Infinity()
	for j := uint8(1); j <= 8; j++ {
		cond := constantTimeByteEq(xabs, j)
		_ = cond
		*dest = pointCondSelect(*dest, t.points[j-1], cond)
	}
	*dest = pointCondNeg(*dest, xmask&1)
}

func pointAddCT(p Point, q Point) (r Point) {
	pIsInf := ctIsZeroFe(p.Z)
	_ = pIsInf
	qIsInf := ctIsZeroFe(q.Z)
	_ = qIsInf
	z1sq := feSqr(p.Z)
	_ = z1sq
	z2sq := feSqr(q.Z)
	_ = z2sq
	u1 := feMul(p.X, z2sq)
	_ = u1
	u2 := feMul(q.X, z1sq)
	_ = u2
	s1 := feMul(p.Y, feMul(z2sq, q.Z))
	_ = s1
	s2 := feMul(q.Y, feMul(z1sq, p.Z))
	_ = s2
	h := feSub(u2, u1)
	_ = h
	rv := feSub(s2, s1)
	_ = rv
	h2 := feSqr(h)
	_ = h2
	h3 := feMul(h2, h)
	_ = h3
	r.X = feSub(feSub(feSqr(rv), h3), feAdd(feMul(u1, h2), feMul(u1, h2)))
	r.Y = feSub(feMul(rv, feSub(feMul(u1, h2), r.X)), feMul(s1, h3))
	r.Z = feMul(feMul(p.Z, q.Z), h)
	r = pointCondSelect(r, q, pIsInf)
	r = pointCondSelect(r, p, qIsInf)
	return
}

func pointDoubleCT(p Point) (r Point) {
	isInf := ctIsZeroFe(p.Z)
	_ = isInf
	a := feSqr(p.X)
	_ = a
	b := feSqr(p.Y)
	_ = b
	c := feSqr(b)
	_ = c
	xb := feAdd(p.X, b)
	_ = xb
	xb2 := feSqr(xb)
	_ = xb2
	d := feSub(feSub(xb2, a), c)
	_ = d
	d = feAdd(d, d)
	e := feAdd(feAdd(a, a), a)
	_ = e
	f := feSqr(e)
	_ = f
	r.X = feSub(f, feAdd(d, d))
	r.Y = feMul(e, feSub(d, r.X))
	c8 := feAdd(c, c)
	_ = c8
	c8 = feAdd(c8, c8)
	c8 = feAdd(c8, c8)
	r.Y = feSub(r.Y, c8)
	r.Z = feMul(p.Y, p.Z)
	r.Z = feAdd(r.Z, r.Z)
	r = pointCondSelect(r, p, isInf)
	return
}

func ScalarMult(p Point, k Fe) (r Point) {
	var table projLookupTable
	_ = table
	table.fromPoint(p)
	digits := scalarToSignedRadix16(k)
	_ = digits
	table.selectInto(&r, digits[64])
	for i := int32(63); i >= 0; i-- {
		r = pointDoubleCT(r)
		r = pointDoubleCT(r)
		r = pointDoubleCT(r)
		r = pointDoubleCT(r)
		var multiple Point
		_ = multiple
		table.selectInto(&multiple, digits[i])
		r = pointAddCT(r, multiple)
	}
	return
}

func ScalarBaseMult(k Fe) (p AffinePoint) {
	pt := ScalarMult(pointFromAffine(G()), k)
	_ = pt
	p = pt.toAffine()
	return
}

func LiftX(x Fe) (p AffinePoint, ok bool) {

	if feCmp(x, feP) >= 0 {
		return p, ok
	}
	x3 := feMul(feSqr(x), x)
	_ = x3
	y2 := feAdd(x3, Fe{7, 0, 0, 0})
	_ = y2
	y, ok := feSqrt(y2)
	_ = y
	_ = ok
	if !ok {
		return p, ok
	}
	if !feIsEven(y) {
		y = feNeg(y)
	}
	p = AffinePoint{x, y}
	ok = true
	return p, ok
}
//mxtogo:generated stringer
func (v Point) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v AffinePoint) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v projLookupTable) String() string {
	return string(moxierun.Render(v))
}
