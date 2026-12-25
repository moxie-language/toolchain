package elliptic

import (
	"moxieout/math/big"
	"moxieout/moxierun"
)

type CurveParams struct {
	P       *big.Int
	N       *big.Int
	B       *big.Int
	Gx      *big.Int
	Gy      *big.Int
	BitSize int32
	Name    []byte
}

func (curve *CurveParams) Params() (out *CurveParams) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).Params called on nil"))
	}
	return curve
}

func (curve *CurveParams) polynomial(x *big.Int) (out *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).polynomial called on nil"))
	}
	x3 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(x, x)
	}()
	_ = x3
	x3.Mul(x3, x)
	threeX := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Lsh(x, 1)
	}()
	_ = threeX
	threeX.Add(threeX, x)
	x3.Sub(x3, threeX)
	x3.Add(x3, curve.B)
	x3.Mod(x3, curve.P)
	return x3
}

func (curve *CurveParams) IsOnCurve(x *big.Int, y *big.Int) (okay bool) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).IsOnCurve called on nil"))
	}

	if specific, ok := matchesSpecificCurve(curve); ok {
		return specific.IsOnCurve(x, y)
	}
	if x.Sign() < 0 || x.Cmp(curve.P) >= 0 || y.Sign() < 0 || y.Cmp(curve.P) >= 0 {
		return false
	}

	y2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(y, y)
	}()
	_ = y2
	y2.Mod(y2, curve.P)
	return func() int32 {
		__moxie_recv := curve.polynomial(x)
		_ = __moxie_recv
		return __moxie_recv.Cmp(y2)
	}() == 0
}

func zForAffine(x *big.Int, y *big.Int) (out *big.Int) {
	z := &big.Int{}
	_ = z
	if x.Sign() != 0 || y.Sign() != 0 {
		z.SetInt64(1)
	}
	return z
}

func (curve *CurveParams) affineFromJacobian(x *big.Int, y *big.Int, z *big.Int) (xOut *big.Int, yOut *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).affineFromJacobian called on nil"))
	}
	if z.Sign() == 0 {
		return &big.Int{}, &big.Int{}
	}
	zinv := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.ModInverse(z, curve.P)
	}()
	_ = zinv
	zinvsq := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(zinv, zinv)
	}()
	_ = zinvsq
	xOut = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(x, zinvsq)
	}()
	xOut.Mod(xOut, curve.P)
	zinvsq.Mul(zinvsq, zinv)
	yOut = func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(y, zinvsq)
	}()
	yOut.Mod(yOut, curve.P)
	return xOut, yOut
}

func (curve *CurveParams) Add(x1 *big.Int, y1 *big.Int, x2 *big.Int, y2 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).Add called on nil"))
	}

	if specific, ok := matchesSpecificCurve(curve); ok {
		return specific.Add(x1, y1, x2, y2)
	}
	panicIfNotOnCurve(curve, x1, y1)
	panicIfNotOnCurve(curve, x2, y2)
	z1 := zForAffine(x1, y1)
	_ = z1
	z2 := zForAffine(x2, y2)
	_ = z2
	return curve.affineFromJacobian(curve.addJacobian(x1, y1, z1, x2, y2, z2))
}

func (curve *CurveParams) addJacobian(x1 *big.Int, y1 *big.Int, z1 *big.Int, x2 *big.Int, y2 *big.Int, z2 *big.Int) (out *big.Int, res *big.Int, ret *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).addJacobian called on nil"))
	}

	x3, y3, z3 := &big.Int{}, &big.Int{}, &big.Int{}
	_ = x3
	_ = y3
	_ = z3
	if z1.Sign() == 0 {
		x3.Set(x2)
		y3.Set(y2)
		z3.Set(z2)
		return x3, y3, z3
	}
	if z2.Sign() == 0 {
		x3.Set(x1)
		y3.Set(y1)
		z3.Set(z1)
		return x3, y3, z3
	}
	z1z1 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(z1, z1)
	}()
	_ = z1z1
	z1z1.Mod(z1z1, curve.P)
	z2z2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(z2, z2)
	}()
	_ = z2z2
	z2z2.Mod(z2z2, curve.P)
	u1 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(x1, z2z2)
	}()
	_ = u1
	u1.Mod(u1, curve.P)
	u2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(x2, z1z1)
	}()
	_ = u2
	u2.Mod(u2, curve.P)
	h := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(u2, u1)
	}()
	_ = h
	xEqual := h.Sign() == 0
	_ = xEqual
	if h.Sign() == -1 {
		h.Add(h, curve.P)
	}
	i := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Lsh(h, 1)
	}()
	_ = i
	i.Mul(i, i)
	j := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(h, i)
	}()
	_ = j
	s1 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(y1, z2)
	}()
	_ = s1
	s1.Mul(s1, z2z2)
	s1.Mod(s1, curve.P)
	s2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(y2, z1)
	}()
	_ = s2
	s2.Mul(s2, z1z1)
	s2.Mod(s2, curve.P)
	r := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(s2, s1)
	}()
	_ = r
	if r.Sign() == -1 {
		r.Add(r, curve.P)
	}
	yEqual := r.Sign() == 0
	_ = yEqual
	if xEqual && yEqual {
		return curve.doubleJacobian(x1, y1, z1)
	}
	r.Lsh(r, 1)
	v := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(u1, i)
	}()
	_ = v
	x3.Set(r)
	x3.Mul(x3, x3)
	x3.Sub(x3, j)
	x3.Sub(x3, v)
	x3.Sub(x3, v)
	x3.Mod(x3, curve.P)
	y3.Set(r)
	v.Sub(v, x3)
	y3.Mul(y3, v)
	s1.Mul(s1, j)
	s1.Lsh(s1, 1)
	y3.Sub(y3, s1)
	y3.Mod(y3, curve.P)
	z3.Add(z1, z2)
	z3.Mul(z3, z3)
	z3.Sub(z3, z1z1)
	z3.Sub(z3, z2z2)
	z3.Mul(z3, h)
	z3.Mod(z3, curve.P)
	return x3, y3, z3
}

func (curve *CurveParams) Double(x1 *big.Int, y1 *big.Int) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).Double called on nil"))
	}

	if specific, ok := matchesSpecificCurve(curve); ok {
		return specific.Double(x1, y1)
	}
	panicIfNotOnCurve(curve, x1, y1)
	z1 := zForAffine(x1, y1)
	_ = z1
	return curve.affineFromJacobian(curve.doubleJacobian(x1, y1, z1))
}

func (curve *CurveParams) doubleJacobian(x *big.Int, y *big.Int, z *big.Int) (out *big.Int, res *big.Int, ret *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).doubleJacobian called on nil"))
	}

	delta := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(z, z)
	}()
	_ = delta
	delta.Mod(delta, curve.P)
	gamma := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(y, y)
	}()
	_ = gamma
	gamma.Mod(gamma, curve.P)
	alpha := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Sub(x, delta)
	}()
	_ = alpha
	if alpha.Sign() == -1 {
		alpha.Add(alpha, curve.P)
	}
	alpha2 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Add(x, delta)
	}()
	_ = alpha2
	alpha.Mul(alpha, alpha2)
	alpha2.Set(alpha)
	alpha.Lsh(alpha, 1)
	alpha.Add(alpha, alpha2)
	beta := alpha2.Mul(x, gamma)
	_ = beta
	x3 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Mul(alpha, alpha)
	}()
	_ = x3
	beta8 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Lsh(beta, 3)
	}()
	_ = beta8
	beta8.Mod(beta8, curve.P)
	x3.Sub(x3, beta8)
	if x3.Sign() == -1 {
		x3.Add(x3, curve.P)
	}
	x3.Mod(x3, curve.P)
	z3 := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.Add(y, z)
	}()
	_ = z3
	z3.Mul(z3, z3)
	z3.Sub(z3, gamma)
	if z3.Sign() == -1 {
		z3.Add(z3, curve.P)
	}
	z3.Sub(z3, delta)
	if z3.Sign() == -1 {
		z3.Add(z3, curve.P)
	}
	z3.Mod(z3, curve.P)
	beta.Lsh(beta, 2)
	beta.Sub(beta, x3)
	if beta.Sign() == -1 {
		beta.Add(beta, curve.P)
	}
	y3 := alpha.Mul(alpha, beta)
	_ = y3
	gamma.Mul(gamma, gamma)
	gamma.Lsh(gamma, 3)
	gamma.Mod(gamma, curve.P)
	y3.Sub(y3, gamma)
	if y3.Sign() == -1 {
		y3.Add(y3, curve.P)
	}
	y3.Mod(y3, curve.P)
	return x3, y3, z3
}

func (curve *CurveParams) ScalarMult(Bx *big.Int, By *big.Int, k []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).ScalarMult called on nil"))
	}

	if specific, ok := matchesSpecificCurve(curve); ok {
		return specific.ScalarMult(Bx, By, k)
	}
	panicIfNotOnCurve(curve, Bx, By)
	Bz := func() *big.Int {
		__moxie_recv := (&big.Int{})
		_ = __moxie_recv
		return __moxie_recv.SetInt64(1)
	}()
	_ = Bz
	x, y, z := &big.Int{}, &big.Int{}, &big.Int{}
	_ = x
	_ = y
	_ = z
	for _, bv := range k {
		_ = bv
		for bitNum := int32(0); bitNum < 8; bitNum++ {
			x, y, z = curve.doubleJacobian(x, y, z)
			if bv&0x80 == 0x80 {
				x, y, z = curve.addJacobian(Bx, By, Bz, x, y, z)
			}
			bv <<= 1
		}
	}
	return curve.affineFromJacobian(x, y, z)
}

func (curve *CurveParams) ScalarBaseMult(k []byte) (out *big.Int, res *big.Int) {
	if curve == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: elliptic.(*CurveParams).ScalarBaseMult called on nil"))
	}

	if specific, ok := matchesSpecificCurve(curve); ok {
		return specific.ScalarBaseMult(k)
	}
	return curve.ScalarMult(curve.Gx, curve.Gy, k)
}

func matchesSpecificCurve(params *CurveParams) (out Curve, ok bool) {
	cs := _allCurves()
	_ = cs
	for _, c := range []Curve{cs.p224, cs.p256, cs.p384, cs.p521} {
		_ = c
		if params == c.Params() {
			return moxierun.Clone(c), true
		}
	}
	return nil, false
}

//mxtogo:generated stringer
func (v CurveParams) String() string {
	return string(moxierun.Render(v))
}
