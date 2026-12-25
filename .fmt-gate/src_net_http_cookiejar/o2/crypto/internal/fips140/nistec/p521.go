package nistec

import (
	"moxieout/crypto/internal/fips140/nistec/fiat"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

var p521ElementLength int32 = 66

type P521Point struct {
	x *fiat.P521Element
	y *fiat.P521Element
	z *fiat.P521Element
}

func NewP521Point() (ret0 *P521Point) {
	return &P521Point{x: &fiat.P521Element{}, y: func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.One()
	}(), z: &fiat.P521Element{}}
}

func (p *P521Point) SetGenerator() (ret0 *P521Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).SetGenerator called on nil"))
	}
	p.x.SetBytes([]byte{0x0, 0xc6, 0x85, 0x8e, 0x6, 0xb7, 0x4, 0x4, 0xe9, 0xcd, 0x9e, 0x3e, 0xcb, 0x66, 0x23, 0x95, 0xb4, 0x42, 0x9c, 0x64, 0x81, 0x39, 0x5, 0x3f, 0xb5, 0x21, 0xf8, 0x28, 0xaf, 0x60, 0x6b, 0x4d, 0x3d, 0xba, 0xa1, 0x4b, 0x5e, 0x77, 0xef, 0xe7, 0x59, 0x28, 0xfe, 0x1d, 0xc1, 0x27, 0xa2, 0xff, 0xa8, 0xde, 0x33, 0x48, 0xb3, 0xc1, 0x85, 0x6a, 0x42, 0x9b, 0xf9, 0x7e, 0x7e, 0x31, 0xc2, 0xe5, 0xbd, 0x66})
	p.y.SetBytes([]byte{0x1, 0x18, 0x39, 0x29, 0x6a, 0x78, 0x9a, 0x3b, 0xc0, 0x4, 0x5c, 0x8a, 0x5f, 0xb4, 0x2c, 0x7d, 0x1b, 0xd9, 0x98, 0xf5, 0x44, 0x49, 0x57, 0x9b, 0x44, 0x68, 0x17, 0xaf, 0xbd, 0x17, 0x27, 0x3e, 0x66, 0x2c, 0x97, 0xee, 0x72, 0x99, 0x5e, 0xf4, 0x26, 0x40, 0xc5, 0x50, 0xb9, 0x1, 0x3f, 0xad, 0x7, 0x61, 0x35, 0x3c, 0x70, 0x86, 0xa2, 0x72, 0xc2, 0x40, 0x88, 0xbe, 0x94, 0x76, 0x9f, 0xd1, 0x66, 0x50})
	p.z.One()
	return p
}

func (p *P521Point) Set(q *P521Point) (ret0 *P521Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).Set called on nil"))
	}
	p.x.Set(q.x)
	p.y.Set(q.y)
	p.z.Set(q.z)
	return p
}

func (p *P521Point) SetBytes(b []byte) (ret0 *P521Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).SetBytes called on nil"))
	}
	switch {

	case int32(len(b)) == 1 && b[0] == 0:
		return p.Set(NewP521Point()), nil

	case int32(len(b)) == 1+2*p521ElementLength && b[0] == 4:
		x, err := func() (*fiat.P521Element, error) {
			__moxie_recv := (&fiat.P521Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(1+p521ElementLength)))
		}()
		if err != nil {
			return nil, err
		}
		y, err := func() (*fiat.P521Element, error) {
			__moxie_recv := (&fiat.P521Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1+p521ElementLength), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}
		if checkErr := p521CheckOnCurve(x, y); checkErr != nil {
			return nil, checkErr
		}
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil

	case int32(len(b)) == 1+p521ElementLength && (b[0] == 2 || b[0] == 3):
		x, err := func() (*fiat.P521Element, error) {
			__moxie_recv := (&fiat.P521Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}

		y := p521Polynomial(&fiat.P521Element{}, x)
		if !p521Sqrt(y, y) {
			return nil, errors.New(moxierun.Lit("invalid P521 compressed point encoding"))
		}

		otherRoot := &fiat.P521Element{}
		otherRoot.Sub(otherRoot, y)
		cond := y.Bytes()[p521ElementLength-1]&1 ^ b[0]&1
		y.Select(otherRoot, y, int32(cond))
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil
	default:
		return nil, errors.New(moxierun.Lit("invalid P521 point encoding"))
	}
	panic("moxie: unreachable")
}

var _p521B *fiat.P521Element

func initP521B() {
	_p521B, _ = func() (*fiat.P521Element, error) {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{0x0, 0x51, 0x95, 0x3e, 0xb9, 0x61, 0x8e, 0x1c, 0x9a, 0x1f, 0x92, 0x9a, 0x21, 0xa0, 0xb6, 0x85, 0x40, 0xee, 0xa2, 0xda, 0x72, 0x5b, 0x99, 0xb3, 0x15, 0xf3, 0xb8, 0xb4, 0x89, 0x91, 0x8e, 0xf1, 0x9, 0xe1, 0x56, 0x19, 0x39, 0x51, 0xec, 0x7e, 0x93, 0x7b, 0x16, 0x52, 0xc0, 0xbd, 0x3b, 0xb1, 0xbf, 0x7, 0x35, 0x73, 0xdf, 0x88, 0x3d, 0x2c, 0x34, 0xf1, 0xef, 0x45, 0x1f, 0xd4, 0x6b, 0x50, 0x3f, 0x0})
	}()
}

func p521B() (ret0 *fiat.P521Element) { return _p521B }

func p521Polynomial(y2 *fiat.P521Element, x *fiat.P521Element) (ret0 *fiat.P521Element) {
	y2.Square(x)
	y2.Mul(y2, x)
	threeX := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(x, x)
	}()
	_ = threeX
	threeX.Add(threeX, x)
	y2.Sub(y2, threeX)
	return y2.Add(y2, p521B())
}

func p521CheckOnCurve(x *fiat.P521Element, y *fiat.P521Element) (ret0 error) {

	rhs := p521Polynomial(&fiat.P521Element{}, x)
	_ = rhs
	lhs := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(y)
	}()
	_ = lhs
	if rhs.Equal(lhs) != 1 {
		return errors.New(moxierun.Lit("P521 point not on curve"))
	}
	return nil
}

func (p *P521Point) Bytes() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).Bytes called on nil"))
	}

	out := make([]byte, 1+2*p521ElementLength)
	_ = out
	return []byte(p.bytes(out))
}

func (p *P521Point) bytes(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).bytes called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.y, zinv)
	}()
	_ = y
	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 4)
	_ = buf
	buf = moxierun.Push(buf, x.Bytes()...)
	buf = moxierun.Push(buf, y.Bytes()...)
	return []byte(buf)
}

func (p *P521Point) BytesX() (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).BytesX called on nil"))
	}

	out := make([]byte, p521ElementLength)
	_ = out
	return p.bytesX(out)
}

func (p *P521Point) bytesX(out []byte) (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).bytesX called on nil"))
	}
	if p.z.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("P521 point is the point at infinity"))
	}
	zinv := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), x.Bytes()...)), nil
}

func (p *P521Point) BytesCompressed() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).BytesCompressed called on nil"))
	}

	out := make([]byte, 1+p521ElementLength)
	_ = out
	return []byte(p.bytesCompressed(out))
}

func (p *P521Point) bytesCompressed(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).bytesCompressed called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.y, zinv)
	}()
	_ = y

	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 2)
	_ = buf
	buf[0] |= y.Bytes()[p521ElementLength-1] & 1
	buf = moxierun.Push(buf, x.Bytes()...)
	return []byte(buf)
}

func (q *P521Point) Add(p1 *P521Point, p2 *P521Point) (ret0 *P521Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).Add called on nil"))
	}

	t0 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.x, p2.x)
	}()
	_ = t0
	t1 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.y, p2.y)
	}()
	_ = t1
	t2 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.z, p2.z)
	}()
	_ = t2
	t3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p1.x, p1.y)
	}()
	_ = t3
	t4 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.y)
	}()
	_ = t4
	t3.Mul(t3, t4)
	t4.Add(t0, t1)
	t3.Sub(t3, t4)
	t4.Add(p1.y, p1.z)
	x3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.y, p2.z)
	}()
	_ = x3
	t4.Mul(t4, x3)
	x3.Add(t1, t2)
	t4.Sub(t4, x3)
	x3.Add(p1.x, p1.z)
	y3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.z)
	}()
	_ = y3
	x3.Mul(x3, y3)
	y3.Add(t0, t2)
	y3.Sub(x3, y3)
	z3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p521B(), t2)
	}()
	_ = z3
	x3.Sub(y3, z3)
	z3.Add(x3, x3)
	x3.Add(x3, z3)
	z3.Sub(t1, x3)
	x3.Add(t1, x3)
	y3.Mul(p521B(), y3)
	t1.Add(t2, t2)
	t2.Add(t1, t2)
	y3.Sub(y3, t2)
	y3.Sub(y3, t0)
	t1.Add(y3, y3)
	y3.Add(t1, y3)
	t1.Add(t0, t0)
	t0.Add(t1, t0)
	t0.Sub(t0, t2)
	t1.Mul(t4, y3)
	t2.Mul(t0, y3)
	y3.Mul(x3, z3)
	y3.Add(y3, t2)
	x3.Mul(t3, x3)
	x3.Sub(x3, t1)
	z3.Mul(t4, z3)
	t1.Mul(t3, t0)
	z3.Add(z3, t1)
	q.x.Set(x3)
	q.y.Set(y3)
	q.z.Set(z3)
	return q
}

func (q *P521Point) Double(p *P521Point) (ret0 *P521Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).Double called on nil"))
	}

	t0 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.x)
	}()
	_ = t0
	t1 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.y)
	}()
	_ = t1
	t2 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.z)
	}()
	_ = t2
	t3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.y)
	}()
	_ = t3
	t3.Add(t3, t3)
	z3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.z)
	}()
	_ = z3
	z3.Add(z3, z3)
	y3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p521B(), t2)
	}()
	_ = y3
	y3.Sub(y3, z3)
	x3 := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(y3, y3)
	}()
	_ = x3
	y3.Add(x3, y3)
	x3.Sub(t1, y3)
	y3.Add(t1, y3)
	y3.Mul(x3, y3)
	x3.Mul(x3, t3)
	t3.Add(t2, t2)
	t2.Add(t2, t3)
	z3.Mul(p521B(), z3)
	z3.Sub(z3, t2)
	z3.Sub(z3, t0)
	t3.Add(z3, z3)
	z3.Add(z3, t3)
	t3.Add(t0, t0)
	t0.Add(t3, t0)
	t0.Sub(t0, t2)
	t0.Mul(t0, z3)
	y3.Add(y3, t0)
	t0.Mul(p.y, p.z)
	t0.Add(t0, t0)
	z3.Mul(t0, z3)
	x3.Sub(x3, z3)
	z3.Mul(t0, t1)
	z3.Add(z3, z3)
	z3.Add(z3, z3)
	q.x.Set(x3)
	q.y.Set(y3)
	q.z.Set(z3)
	return q
}

func (q *P521Point) Select(p1 *P521Point, p2 *P521Point, cond int32) (ret0 *P521Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).Select called on nil"))
	}
	q.x.Select(p1.x, p2.x, cond)
	q.y.Select(p1.y, p2.y, cond)
	q.z.Select(p1.z, p2.z, cond)
	return q
}

type p521Table struct {
	points []*P521Point
}

func newp521Table() (t p521Table) {
	t.points = make([]*P521Point, 15)
	for i := int32(0); i < 15; i++ {
		t.points[i] = NewP521Point()
	}
	return t
}

func (table *p521Table) Select(p *P521Point, n uint8) {
	if table == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p521Table).Select called on nil"))
	}
	if n >= 16 {
		moxierun.Fatal(moxierun.Lit("nistec: internal error: p521Table called with out-of-bounds value"))
	}
	p.Set(NewP521Point())
	for i := uint8(1); i < 16; i++ {
		cond := subtle.ConstantTimeByteEq(i, n)
		_ = cond
		p.Select(table.points[i-1], p, cond)
	}
}

func (p *P521Point) ScalarMult(q *P521Point, scalar []byte) (ret0 *P521Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).ScalarMult called on nil"))
	}

	table := newp521Table()
	_ = table
	table.points[0].Set(q)
	for i := int32(1); i < 15; i += 2 {
		table.points[i].Double(table.points[i/2])
		table.points[i+1].Add(table.points[i], q)
	}

	t := NewP521Point()
	_ = t
	p.Set(NewP521Point())
	for __moxie_i, bv := range scalar {
		_ = __moxie_i
		_ = bv
		var i int32 = int32(__moxie_i)
		_ = i

		if i != 0 {
			p.Double(p)
			p.Double(p)
			p.Double(p)
			p.Double(p)
		}
		windowValue := bv >> 4
		_ = windowValue
		table.Select(t, windowValue)
		p.Add(p, t)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		windowValue = bv & 0b1111
		table.Select(t, windowValue)
		p.Add(p, t)
	}
	return p, nil
}

var p521GeneratorTable []p521Table

func initP521GeneratorTable() {
	p521GeneratorTable = make([]p521Table, p521ElementLength*2)
	base := func() *P521Point {
		__moxie_recv := NewP521Point()
		_ = __moxie_recv
		return __moxie_recv.SetGenerator()
	}()
	_ = base
	for i := int32(0); i < p521ElementLength*2; i++ {
		t := newp521Table()
		_ = t
		t.points[0] = func() *P521Point {
			__moxie_recv := NewP521Point()
			_ = __moxie_recv
			return __moxie_recv.Set(base)
		}()
		for j := int32(1); j < 15; j++ {
			t.points[j] = func() *P521Point {
				__moxie_recv := NewP521Point()
				_ = __moxie_recv
				return __moxie_recv.Add(t.points[j-1], base)
			}()
		}
		p521GeneratorTable[i] = t
		base.Double(base)
		base.Double(base)
		base.Double(base)
		base.Double(base)
	}
}

func (p *P521Point) generatorTable() (ret0 []p521Table) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).generatorTable called on nil"))
	}
	return p521GeneratorTable
}

func (p *P521Point) ScalarBaseMult(scalar []byte) (ret0 *P521Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P521Point).ScalarBaseMult called on nil"))
	}
	if int32(len(scalar)) != p521ElementLength {
		return nil, errors.New(moxierun.Lit("invalid scalar length"))
	}
	tables := p.generatorTable()
	_ = tables

	t := NewP521Point()
	_ = t
	p.Set(NewP521Point())
	var tableIndex int32 = int32(len(tables)) - 1
	_ = tableIndex
	for _, bv := range scalar {
		_ = bv
		windowValue := bv >> 4
		_ = windowValue
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
		windowValue = bv & 0b1111
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
	}
	return p, nil
}

func p521Sqrt(e *fiat.P521Element, x *fiat.P521Element) (isSquare bool) {
	candidate := &fiat.P521Element{}
	_ = candidate
	p521SqrtCandidate(candidate, x)
	square := func() *fiat.P521Element {
		__moxie_recv := (&fiat.P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(candidate)
	}()
	_ = square
	if square.Equal(x) != 1 {
		return false
	}
	e.Set(candidate)
	return true
}

func p521SqrtCandidate(z *fiat.P521Element, x *fiat.P521Element) {

	z.Square(x)
	for s := int32(1); s < 519; s++ {
		z.Square(z)
	}
}

//mxtogo:generated stringer
func (v P521Point) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v p521Table) String() string {
	return string(moxierun.Render(v))
}
