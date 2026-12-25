package nistec

import (
	"moxieout/crypto/internal/fips140/nistec/fiat"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

var p384ElementLength int32 = 48

type P384Point struct {
	x *fiat.P384Element
	y *fiat.P384Element
	z *fiat.P384Element
}

func NewP384Point() (ret0 *P384Point) {
	return &P384Point{x: &fiat.P384Element{}, y: func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.One()
	}(), z: &fiat.P384Element{}}
}

func (p *P384Point) SetGenerator() (ret0 *P384Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).SetGenerator called on nil"))
	}
	p.x.SetBytes([]byte{0xaa, 0x87, 0xca, 0x22, 0xbe, 0x8b, 0x5, 0x37, 0x8e, 0xb1, 0xc7, 0x1e, 0xf3, 0x20, 0xad, 0x74, 0x6e, 0x1d, 0x3b, 0x62, 0x8b, 0xa7, 0x9b, 0x98, 0x59, 0xf7, 0x41, 0xe0, 0x82, 0x54, 0x2a, 0x38, 0x55, 0x2, 0xf2, 0x5d, 0xbf, 0x55, 0x29, 0x6c, 0x3a, 0x54, 0x5e, 0x38, 0x72, 0x76, 0xa, 0xb7})
	p.y.SetBytes([]byte{0x36, 0x17, 0xde, 0x4a, 0x96, 0x26, 0x2c, 0x6f, 0x5d, 0x9e, 0x98, 0xbf, 0x92, 0x92, 0xdc, 0x29, 0xf8, 0xf4, 0x1d, 0xbd, 0x28, 0x9a, 0x14, 0x7c, 0xe9, 0xda, 0x31, 0x13, 0xb5, 0xf0, 0xb8, 0xc0, 0xa, 0x60, 0xb1, 0xce, 0x1d, 0x7e, 0x81, 0x9d, 0x7a, 0x43, 0x1d, 0x7c, 0x90, 0xea, 0xe, 0x5f})
	p.z.One()
	return p
}

func (p *P384Point) Set(q *P384Point) (ret0 *P384Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).Set called on nil"))
	}
	p.x.Set(q.x)
	p.y.Set(q.y)
	p.z.Set(q.z)
	return p
}

func (p *P384Point) SetBytes(b []byte) (ret0 *P384Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).SetBytes called on nil"))
	}
	switch {

	case int32(len(b)) == 1 && b[0] == 0:
		return p.Set(NewP384Point()), nil

	case int32(len(b)) == 1+2*p384ElementLength && b[0] == 4:
		x, err := func() (*fiat.P384Element, error) {
			__moxie_recv := (&fiat.P384Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(1+p384ElementLength)))
		}()
		if err != nil {
			return nil, err
		}
		y, err := func() (*fiat.P384Element, error) {
			__moxie_recv := (&fiat.P384Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1+p384ElementLength), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}
		if cerr := p384CheckOnCurve(x, y); cerr != nil {
			return nil, cerr
		}
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil

	case int32(len(b)) == 1+p384ElementLength && (b[0] == 2 || b[0] == 3):
		x, err := func() (*fiat.P384Element, error) {
			__moxie_recv := (&fiat.P384Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}

		y := p384Polynomial(&fiat.P384Element{}, x)
		if !p384Sqrt(y, y) {
			return nil, errors.New(moxierun.Lit("invalid P384 compressed point encoding"))
		}

		otherRoot := &fiat.P384Element{}
		otherRoot.Sub(otherRoot, y)
		cond := y.Bytes()[p384ElementLength-1]&1 ^ b[0]&1
		y.Select(otherRoot, y, int32(cond))
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil
	default:
		return nil, errors.New(moxierun.Lit("invalid P384 point encoding"))
	}
	panic("moxie: unreachable")
}

var _p384B *fiat.P384Element

func initP384B() {
	_p384B, _ = func() (*fiat.P384Element, error) {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{0xb3, 0x31, 0x2f, 0xa7, 0xe2, 0x3e, 0xe7, 0xe4, 0x98, 0x8e, 0x5, 0x6b, 0xe3, 0xf8, 0x2d, 0x19, 0x18, 0x1d, 0x9c, 0x6e, 0xfe, 0x81, 0x41, 0x12, 0x3, 0x14, 0x8, 0x8f, 0x50, 0x13, 0x87, 0x5a, 0xc6, 0x56, 0x39, 0x8d, 0x8a, 0x2e, 0xd1, 0x9d, 0x2a, 0x85, 0xc8, 0xed, 0xd3, 0xec, 0x2a, 0xef})
	}()
}

func p384B() (ret0 *fiat.P384Element) { return _p384B }

func p384Polynomial(y2 *fiat.P384Element, x *fiat.P384Element) (ret0 *fiat.P384Element) {
	y2.Square(x)
	y2.Mul(y2, x)
	threeX := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(x, x)
	}()
	_ = threeX
	threeX.Add(threeX, x)
	y2.Sub(y2, threeX)
	return y2.Add(y2, p384B())
}

func p384CheckOnCurve(x *fiat.P384Element, y *fiat.P384Element) (ret0 error) {

	rhs := p384Polynomial(&fiat.P384Element{}, x)
	_ = rhs
	lhs := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(y)
	}()
	_ = lhs
	if rhs.Equal(lhs) != 1 {
		return errors.New(moxierun.Lit("P384 point not on curve"))
	}
	return nil
}

func (p *P384Point) Bytes() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).Bytes called on nil"))
	}

	out := make([]byte, 1+2*p384ElementLength)
	_ = out
	return []byte(p.bytes(out))
}

func (p *P384Point) bytes(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).bytes called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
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

func (p *P384Point) BytesX() (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).BytesX called on nil"))
	}

	out := make([]byte, p384ElementLength)
	_ = out
	return p.bytesX(out)
}

func (p *P384Point) bytesX(out []byte) (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).bytesX called on nil"))
	}
	if p.z.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("P384 point is the point at infinity"))
	}
	zinv := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), x.Bytes()...)), nil
}

func (p *P384Point) BytesCompressed() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).BytesCompressed called on nil"))
	}

	out := make([]byte, 1+p384ElementLength)
	_ = out
	return []byte(p.bytesCompressed(out))
}

func (p *P384Point) bytesCompressed(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).bytesCompressed called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.y, zinv)
	}()
	_ = y

	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 2)
	_ = buf
	buf[0] |= y.Bytes()[p384ElementLength-1] & 1
	buf = moxierun.Push(buf, x.Bytes()...)
	return []byte(buf)
}

func (q *P384Point) Add(p1 *P384Point, p2 *P384Point) (ret0 *P384Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).Add called on nil"))
	}

	t0 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.x, p2.x)
	}()
	_ = t0
	t1 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.y, p2.y)
	}()
	_ = t1
	t2 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.z, p2.z)
	}()
	_ = t2
	t3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p1.x, p1.y)
	}()
	_ = t3
	t4 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.y)
	}()
	_ = t4
	t3.Mul(t3, t4)
	t4.Add(t0, t1)
	t3.Sub(t3, t4)
	t4.Add(p1.y, p1.z)
	x3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.y, p2.z)
	}()
	_ = x3
	t4.Mul(t4, x3)
	x3.Add(t1, t2)
	t4.Sub(t4, x3)
	x3.Add(p1.x, p1.z)
	y3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.z)
	}()
	_ = y3
	x3.Mul(x3, y3)
	y3.Add(t0, t2)
	y3.Sub(x3, y3)
	z3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p384B(), t2)
	}()
	_ = z3
	x3.Sub(y3, z3)
	z3.Add(x3, x3)
	x3.Add(x3, z3)
	z3.Sub(t1, x3)
	x3.Add(t1, x3)
	y3.Mul(p384B(), y3)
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

func (q *P384Point) Double(p *P384Point) (ret0 *P384Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).Double called on nil"))
	}

	t0 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.x)
	}()
	_ = t0
	t1 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.y)
	}()
	_ = t1
	t2 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.z)
	}()
	_ = t2
	t3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.y)
	}()
	_ = t3
	t3.Add(t3, t3)
	z3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.z)
	}()
	_ = z3
	z3.Add(z3, z3)
	y3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p384B(), t2)
	}()
	_ = y3
	y3.Sub(y3, z3)
	x3 := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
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
	z3.Mul(p384B(), z3)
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

func (q *P384Point) Select(p1 *P384Point, p2 *P384Point, cond int32) (ret0 *P384Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).Select called on nil"))
	}
	q.x.Select(p1.x, p2.x, cond)
	q.y.Select(p1.y, p2.y, cond)
	q.z.Select(p1.z, p2.z, cond)
	return q
}

type p384Table struct {
	points []*P384Point
}

func newp384Table() (t p384Table) {
	t.points = make([]*P384Point, 15)
	for i := int32(0); i < 15; i++ {
		t.points[i] = NewP384Point()
	}
	return t
}

func (table *p384Table) Select(p *P384Point, n uint8) {
	if table == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p384Table).Select called on nil"))
	}
	if n >= 16 {
		moxierun.Fatal(moxierun.Lit("nistec: internal error: p384Table called with out-of-bounds value"))
	}
	p.Set(NewP384Point())
	for i := uint8(1); i < 16; i++ {
		cond := subtle.ConstantTimeByteEq(i, n)
		_ = cond
		p.Select(table.points[i-1], p, cond)
	}
}

func (p *P384Point) ScalarMult(q *P384Point, scalar []byte) (ret0 *P384Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).ScalarMult called on nil"))
	}

	table := newp384Table()
	_ = table
	table.points[0].Set(q)
	for i := int32(1); i < 15; i += 2 {
		table.points[i].Double(table.points[i/2])
		table.points[i+1].Add(table.points[i], q)
	}

	t := NewP384Point()
	_ = t
	p.Set(NewP384Point())
	for __moxie_i, b := range scalar {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i

		if i != 0 {
			p.Double(p)
			p.Double(p)
			p.Double(p)
			p.Double(p)
		}
		windowValue := b >> 4
		_ = windowValue
		table.Select(t, windowValue)
		p.Add(p, t)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		windowValue = b & 0b1111
		table.Select(t, windowValue)
		p.Add(p, t)
	}
	return p, nil
}

var p384GeneratorTable []p384Table

func initP384GeneratorTable() {
	p384GeneratorTable = make([]p384Table, p384ElementLength*2)
	base := func() *P384Point {
		__moxie_recv := NewP384Point()
		_ = __moxie_recv
		return __moxie_recv.SetGenerator()
	}()
	_ = base
	for i := int32(0); i < p384ElementLength*2; i++ {
		t := newp384Table()
		_ = t
		t.points[0] = func() *P384Point {
			__moxie_recv := NewP384Point()
			_ = __moxie_recv
			return __moxie_recv.Set(base)
		}()
		for j := int32(1); j < 15; j++ {
			t.points[j] = func() *P384Point {
				__moxie_recv := NewP384Point()
				_ = __moxie_recv
				return __moxie_recv.Add(t.points[j-1], base)
			}()
		}
		p384GeneratorTable[i] = t
		base.Double(base)
		base.Double(base)
		base.Double(base)
		base.Double(base)
	}
}

func (p *P384Point) generatorTable() (ret0 []p384Table) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).generatorTable called on nil"))
	}
	return p384GeneratorTable
}

func (p *P384Point) ScalarBaseMult(scalar []byte) (ret0 *P384Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P384Point).ScalarBaseMult called on nil"))
	}
	if int32(len(scalar)) != p384ElementLength {
		return nil, errors.New(moxierun.Lit("invalid scalar length"))
	}
	tables := p.generatorTable()
	_ = tables

	t := NewP384Point()
	_ = t
	p.Set(NewP384Point())
	var tableIndex int32 = int32(len(tables)) - 1
	_ = tableIndex
	for _, b := range scalar {
		_ = b
		windowValue := b >> 4
		_ = windowValue
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
		windowValue = b & 0b1111
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
	}
	return p, nil
}

func p384Sqrt(e *fiat.P384Element, x *fiat.P384Element) (isSquare bool) {
	candidate := &fiat.P384Element{}
	_ = candidate
	p384SqrtCandidate(candidate, x)
	square := func() *fiat.P384Element {
		__moxie_recv := (&fiat.P384Element{})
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

func p384SqrtCandidate(z *fiat.P384Element, x *fiat.P384Element) {

	var t0 = &fiat.P384Element{}
	_ = t0
	var t1 = &fiat.P384Element{}
	_ = t1
	var t2 = &fiat.P384Element{}
	_ = t2
	z.Square(x)
	z.Mul(x, z)
	z.Square(z)
	t0.Mul(x, z)
	z.Square(t0)
	for s := int32(1); s < 3; s++ {
		z.Square(z)
	}
	t1.Mul(t0, z)
	t2.Square(t1)
	z.Mul(x, t2)
	for s := int32(0); s < 5; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	t2.Square(t1)
	for s := int32(1); s < 12; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	for s := int32(0); s < 7; s++ {
		t1.Square(t1)
	}
	t1.Mul(z, t1)
	z.Square(t1)
	z.Mul(x, z)
	t2.Square(z)
	for s := int32(1); s < 31; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	t2.Square(t1)
	for s := int32(1); s < 63; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	t2.Square(t1)
	for s := int32(1); s < 126; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	for s := int32(0); s < 3; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 33; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	for s := int32(0); s < 64; s++ {
		z.Square(z)
	}
	z.Mul(x, z)
	for s := int32(0); s < 30; s++ {
		z.Square(z)
	}
}

//mxtogo:generated stringer
func (v P384Point) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v p384Table) String() string {
	return string(moxierun.Render(v))
}
