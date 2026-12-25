package edwards25519

import (
	"moxieout/crypto/internal/fips140/edwards25519/field"
	"moxieout/errors"
	"moxieout/moxierun"
)

type projP1xP1 struct {
	X field.Element
	Y field.Element
	Z field.Element
	T field.Element
}

type projP2 struct {
	X field.Element
	Y field.Element
	Z field.Element
}

type Point struct {
	x field.Element
	y field.Element
	z field.Element
	t field.Element
}

func checkInitialized(points ...*Point) {
	for _, p := range points {
		_ = p
		if p.x == (field.Element{}) && p.y == (field.Element{}) {
			moxierun.Fatal(moxierun.Lit("edwards25519: use of uninitialized Point"))
		}
	}
}

type projCached struct {
	YplusX  field.Element
	YminusX field.Element
	Z       field.Element
	T2d     field.Element
}

type affineCached struct {
	YplusX  field.Element
	YminusX field.Element
	T2d     field.Element
}

func (v *projP2) Zero() (ret0 *projP2) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP2).Zero called on nil"))
	}
	v.X.Zero()
	v.Y.One()
	v.Z.One()
	return v
}

func _identity() (ret0 *Point) {
	p, _ := func() (*Point, error) {
		__moxie_recv := (&Point{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	}()
	_ = p
	return p
}

func NewIdentityPoint() (ret0 *Point) {
	return func() *Point {
		__moxie_recv := (&Point{})
		_ = __moxie_recv
		return __moxie_recv.Set(_identity())
	}()
}

func _generator() (ret0 *Point) {
	p, err := func() (*Point, error) {
		__moxie_recv := (&Point{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{0x58, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66})
	}()
	_ = p
	_ = err

	if err != nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("edwards25519: basepoint decode failed: "), []byte(err.Error())))
	}
	return p
}

func NewGeneratorPoint() (ret0 *Point) {
	return func() *Point {
		__moxie_recv := (&Point{})
		_ = __moxie_recv
		return __moxie_recv.Set(_generator())
	}()
}

func (v *projCached) Zero() (ret0 *projCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projCached).Zero called on nil"))
	}
	v.YplusX.One()
	v.YminusX.One()
	v.Z.One()
	v.T2d.Zero()
	return v
}

func (v *affineCached) Zero() (ret0 *affineCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineCached).Zero called on nil"))
	}
	v.YplusX.One()
	v.YminusX.One()
	v.T2d.Zero()
	return v
}

func (v *Point) Set(u *Point) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Set called on nil"))
	}
	*v = *u
	return v
}

func (v *Point) Bytes() (ret0 []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Bytes called on nil"))
	}

	buf := make([]byte, 32)
	_ = buf
	return []byte(v.bytes(buf))
}

func (v *Point) bytes(buf []byte) (ret0 []byte) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).bytes called on nil"))
	}
	checkInitialized(v)
	var zInv, x, y field.Element
	_ = zInv
	_ = x
	_ = y
	zInv.Invert(&v.z)
	x.Multiply(&v.x, &zInv)
	y.Multiply(&v.y, &zInv)
	out := copyFieldElement(buf, &y)
	_ = out
	out[31] |= byte(x.IsNegative() << 7)
	return []byte(out)
}

func _feOne() (ret0 *field.Element) {
	return func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.One()
	}()
}

func (v *Point) SetBytes(x []byte) (ret0 *Point, ret1 error) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).SetBytes called on nil"))
	}

	y, err := func() (*field.Element, error) {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes(x)
	}()
	_ = y
	_ = err
	if err != nil {
		return nil, errors.New(moxierun.Lit("edwards25519: invalid point encoding length"))
	}

	feOne := _feOne()
	_ = feOne

	y2 := func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(y)
	}()
	_ = y2
	u := func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Subtract(y2, feOne)
	}()
	_ = u

	vv := func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Multiply(y2, _d())
	}()
	_ = vv
	vv = vv.Add(vv, feOne)

	xx, wasSquare := func() (*field.Element, int32) {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.SqrtRatio(u, vv)
	}()
	_ = xx
	_ = wasSquare
	if wasSquare == 0 {
		return nil, errors.New(moxierun.Lit("edwards25519: invalid point encoding"))
	}

	xxNeg := func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Negate(xx)
	}()
	_ = xxNeg
	xx = xx.Select(xxNeg, xx, int32(x[31]>>7))
	v.x.Set(xx)
	v.y.Set(y)
	v.z.One()
	v.t.Multiply(xx, y)
	return v, nil
}

func copyFieldElement(buf []byte, v *field.Element) (ret0 []byte) {
	copy(buf, v.Bytes())
	return []byte(buf)
}

func (v *projP2) FromP1xP1(p *projP1xP1) (ret0 *projP2) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP2).FromP1xP1 called on nil"))
	}
	v.X.Multiply(&p.X, &p.T)
	v.Y.Multiply(&p.Y, &p.Z)
	v.Z.Multiply(&p.Z, &p.T)
	return v
}

func (v *projP2) FromP3(p *Point) (ret0 *projP2) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP2).FromP3 called on nil"))
	}
	v.X.Set(&p.x)
	v.Y.Set(&p.y)
	v.Z.Set(&p.z)
	return v
}

func (v *Point) fromP1xP1(p *projP1xP1) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).fromP1xP1 called on nil"))
	}
	v.x.Multiply(&p.X, &p.T)
	v.y.Multiply(&p.Y, &p.Z)
	v.z.Multiply(&p.Z, &p.T)
	v.t.Multiply(&p.X, &p.Y)
	return v
}

func (v *Point) fromP2(p *projP2) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).fromP2 called on nil"))
	}
	v.x.Multiply(&p.X, &p.Z)
	v.y.Multiply(&p.Y, &p.Z)
	v.z.Square(&p.Z)
	v.t.Multiply(&p.X, &p.Y)
	return v
}

func _d() (ret0 *field.Element) {
	e, _ := func() (*field.Element, error) {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{0xa3, 0x78, 0x59, 0x13, 0xca, 0x4d, 0xeb, 0x75, 0xab, 0xd8, 0x41, 0x41, 0x4d, 0x0a, 0x70, 0x00, 0x98, 0xe8, 0x79, 0x77, 0x79, 0x40, 0xc7, 0x8c, 0x73, 0xfe, 0x6f, 0x2b, 0xee, 0x6c, 0x03, 0x52})
	}()
	_ = e
	return e
}

func _d2() (ret0 *field.Element) {
	return func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(_d(), _d())
	}()
}

func (v *projCached) FromP3(p *Point) (ret0 *projCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projCached).FromP3 called on nil"))
	}
	v.YplusX.Add(&p.y, &p.x)
	v.YminusX.Subtract(&p.y, &p.x)
	v.Z.Set(&p.z)
	v.T2d.Multiply(&p.t, _d2())
	return v
}

func (v *affineCached) FromP3(p *Point) (ret0 *affineCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineCached).FromP3 called on nil"))
	}
	v.YplusX.Add(&p.y, &p.x)
	v.YminusX.Subtract(&p.y, &p.x)
	v.T2d.Multiply(&p.t, _d2())
	var invZ field.Element
	_ = invZ
	invZ.Invert(&p.z)
	v.YplusX.Multiply(&v.YplusX, &invZ)
	v.YminusX.Multiply(&v.YminusX, &invZ)
	v.T2d.Multiply(&v.T2d, &invZ)
	return v
}

func (v *Point) Add(p *Point, q *Point) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Add called on nil"))
	}
	checkInitialized(p, q)
	qCached := func() *projCached {
		__moxie_recv := (&projCached{})
		_ = __moxie_recv
		return __moxie_recv.FromP3(q)
	}()
	_ = qCached
	result := func() *projP1xP1 {
		__moxie_recv := (&projP1xP1{})
		_ = __moxie_recv
		return __moxie_recv.Add(p, qCached)
	}()
	_ = result
	return v.fromP1xP1(result)
}

func (v *Point) Subtract(p *Point, q *Point) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Subtract called on nil"))
	}
	checkInitialized(p, q)
	qCached := func() *projCached {
		__moxie_recv := (&projCached{})
		_ = __moxie_recv
		return __moxie_recv.FromP3(q)
	}()
	_ = qCached
	result := func() *projP1xP1 {
		__moxie_recv := (&projP1xP1{})
		_ = __moxie_recv
		return __moxie_recv.Sub(p, qCached)
	}()
	_ = result
	return v.fromP1xP1(result)
}

func (v *projP1xP1) Add(p *Point, q *projCached) (ret0 *projP1xP1) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP1xP1).Add called on nil"))
	}
	var YplusX, YminusX, PP, MM, TT2d, ZZ2 field.Element
	_ = YplusX
	_ = YminusX
	_ = PP
	_ = MM
	_ = TT2d
	_ = ZZ2
	YplusX.Add(&p.y, &p.x)
	YminusX.Subtract(&p.y, &p.x)
	PP.Multiply(&YplusX, &q.YplusX)
	MM.Multiply(&YminusX, &q.YminusX)
	TT2d.Multiply(&p.t, &q.T2d)
	ZZ2.Multiply(&p.z, &q.Z)
	ZZ2.Add(&ZZ2, &ZZ2)
	v.X.Subtract(&PP, &MM)
	v.Y.Add(&PP, &MM)
	v.Z.Add(&ZZ2, &TT2d)
	v.T.Subtract(&ZZ2, &TT2d)
	return v
}

func (v *projP1xP1) Sub(p *Point, q *projCached) (ret0 *projP1xP1) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP1xP1).Sub called on nil"))
	}
	var YplusX, YminusX, PP, MM, TT2d, ZZ2 field.Element
	_ = YplusX
	_ = YminusX
	_ = PP
	_ = MM
	_ = TT2d
	_ = ZZ2
	YplusX.Add(&p.y, &p.x)
	YminusX.Subtract(&p.y, &p.x)
	PP.Multiply(&YplusX, &q.YminusX)
	MM.Multiply(&YminusX, &q.YplusX)
	TT2d.Multiply(&p.t, &q.T2d)
	ZZ2.Multiply(&p.z, &q.Z)
	ZZ2.Add(&ZZ2, &ZZ2)
	v.X.Subtract(&PP, &MM)
	v.Y.Add(&PP, &MM)
	v.Z.Subtract(&ZZ2, &TT2d)
	v.T.Add(&ZZ2, &TT2d)
	return v
}

func (v *projP1xP1) AddAffine(p *Point, q *affineCached) (ret0 *projP1xP1) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP1xP1).AddAffine called on nil"))
	}
	var YplusX, YminusX, PP, MM, TT2d, Z2 field.Element
	_ = YplusX
	_ = YminusX
	_ = PP
	_ = MM
	_ = TT2d
	_ = Z2
	YplusX.Add(&p.y, &p.x)
	YminusX.Subtract(&p.y, &p.x)
	PP.Multiply(&YplusX, &q.YplusX)
	MM.Multiply(&YminusX, &q.YminusX)
	TT2d.Multiply(&p.t, &q.T2d)
	Z2.Add(&p.z, &p.z)
	v.X.Subtract(&PP, &MM)
	v.Y.Add(&PP, &MM)
	v.Z.Add(&Z2, &TT2d)
	v.T.Subtract(&Z2, &TT2d)
	return v
}

func (v *projP1xP1) SubAffine(p *Point, q *affineCached) (ret0 *projP1xP1) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP1xP1).SubAffine called on nil"))
	}
	var YplusX, YminusX, PP, MM, TT2d, Z2 field.Element
	_ = YplusX
	_ = YminusX
	_ = PP
	_ = MM
	_ = TT2d
	_ = Z2
	YplusX.Add(&p.y, &p.x)
	YminusX.Subtract(&p.y, &p.x)
	PP.Multiply(&YplusX, &q.YminusX)
	MM.Multiply(&YminusX, &q.YplusX)
	TT2d.Multiply(&p.t, &q.T2d)
	Z2.Add(&p.z, &p.z)
	v.X.Subtract(&PP, &MM)
	v.Y.Add(&PP, &MM)
	v.Z.Subtract(&Z2, &TT2d)
	v.T.Add(&Z2, &TT2d)
	return v
}

func (v *projP1xP1) Double(p *projP2) (ret0 *projP1xP1) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projP1xP1).Double called on nil"))
	}
	var XX, YY, ZZ2, XplusYsq field.Element
	_ = XX
	_ = YY
	_ = ZZ2
	_ = XplusYsq
	XX.Square(&p.X)
	YY.Square(&p.Y)
	ZZ2.Square(&p.Z)
	ZZ2.Add(&ZZ2, &ZZ2)
	XplusYsq.Add(&p.X, &p.Y)
	XplusYsq.Square(&XplusYsq)
	v.Y.Add(&YY, &XX)
	v.Z.Subtract(&YY, &XX)
	v.X.Subtract(&XplusYsq, &v.Y)
	v.T.Subtract(&ZZ2, &v.Z)
	return v
}

func (v *Point) Negate(p *Point) (ret0 *Point) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Negate called on nil"))
	}
	checkInitialized(p)
	v.x.Negate(&p.x)
	v.y.Set(&p.y)
	v.z.Set(&p.z)
	v.t.Negate(&p.t)
	return v
}

func (v *Point) Equal(u *Point) (ret0 int32) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*Point).Equal called on nil"))
	}
	checkInitialized(v, u)
	var t1, t2, t3, t4 field.Element
	_ = t1
	_ = t2
	_ = t3
	_ = t4
	t1.Multiply(&v.x, &u.z)
	t2.Multiply(&u.x, &v.z)
	t3.Multiply(&v.y, &u.z)
	t4.Multiply(&u.y, &v.z)
	return t1.Equal(&t2) & t3.Equal(&t4)
}

func (v *projCached) Select(a *projCached, b *projCached, cond int32) (ret0 *projCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projCached).Select called on nil"))
	}
	v.YplusX.Select(&a.YplusX, &b.YplusX, cond)
	v.YminusX.Select(&a.YminusX, &b.YminusX, cond)
	v.Z.Select(&a.Z, &b.Z, cond)
	v.T2d.Select(&a.T2d, &b.T2d, cond)
	return v
}

func (v *affineCached) Select(a *affineCached, b *affineCached, cond int32) (ret0 *affineCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineCached).Select called on nil"))
	}
	v.YplusX.Select(&a.YplusX, &b.YplusX, cond)
	v.YminusX.Select(&a.YminusX, &b.YminusX, cond)
	v.T2d.Select(&a.T2d, &b.T2d, cond)
	return v
}

func (v *projCached) CondNeg(cond int32) (ret0 *projCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*projCached).CondNeg called on nil"))
	}
	v.YplusX.Swap(&v.YminusX, cond)
	v.T2d.Select(func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Negate(&v.T2d)
	}(), &v.T2d, cond)
	return v
}

func (v *affineCached) CondNeg(cond int32) (ret0 *affineCached) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: edwards25519.(*affineCached).CondNeg called on nil"))
	}
	v.YplusX.Swap(&v.YminusX, cond)
	v.T2d.Select(func() *field.Element {
		__moxie_recv := (&field.Element{})
		_ = __moxie_recv
		return __moxie_recv.Negate(&v.T2d)
	}(), &v.T2d, cond)
	return v
}

//mxtogo:generated stringer
func (v projP1xP1) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v projP2) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Point) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v projCached) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v affineCached) String() string {
	return string(moxierun.Render(v))
}
