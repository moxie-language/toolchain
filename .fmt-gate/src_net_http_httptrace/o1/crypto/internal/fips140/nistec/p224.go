package nistec

import (
	"moxieout/crypto/internal/fips140/nistec/fiat"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

var p224ElementLength int32 = 28

type P224Point struct {
	x *fiat.P224Element
	y *fiat.P224Element
	z *fiat.P224Element
}

func NewP224Point() (ret0 *P224Point) {
	return &P224Point{x: &fiat.P224Element{}, y: func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.One()
	}(), z: &fiat.P224Element{}}
}

func (p *P224Point) SetGenerator() (ret0 *P224Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).SetGenerator called on nil"))
	}
	p.x.SetBytes([]byte{0xb7, 0xe, 0xc, 0xbd, 0x6b, 0xb4, 0xbf, 0x7f, 0x32, 0x13, 0x90, 0xb9, 0x4a, 0x3, 0xc1, 0xd3, 0x56, 0xc2, 0x11, 0x22, 0x34, 0x32, 0x80, 0xd6, 0x11, 0x5c, 0x1d, 0x21})
	p.y.SetBytes([]byte{0xbd, 0x37, 0x63, 0x88, 0xb5, 0xf7, 0x23, 0xfb, 0x4c, 0x22, 0xdf, 0xe6, 0xcd, 0x43, 0x75, 0xa0, 0x5a, 0x7, 0x47, 0x64, 0x44, 0xd5, 0x81, 0x99, 0x85, 0x0, 0x7e, 0x34})
	p.z.One()
	return p
}

func (p *P224Point) Set(q *P224Point) (ret0 *P224Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).Set called on nil"))
	}
	p.x.Set(q.x)
	p.y.Set(q.y)
	p.z.Set(q.z)
	return p
}

func (p *P224Point) SetBytes(b []byte) (ret0 *P224Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).SetBytes called on nil"))
	}
	switch {

	case int32(len(b)) == 1 && b[0] == 0:
		return p.Set(NewP224Point()), nil

	case int32(len(b)) == 1+2*p224ElementLength && b[0] == 4:
		x, err := func() (*fiat.P224Element, error) {
			__moxie_recv := (&fiat.P224Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(1+p224ElementLength)))
		}()
		if err != nil {
			return nil, err
		}
		y, err := func() (*fiat.P224Element, error) {
			__moxie_recv := (&fiat.P224Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1+p224ElementLength), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}
		if cerr := p224CheckOnCurve(x, y); cerr != nil {
			return nil, cerr
		}
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil

	case int32(len(b)) == 1+p224ElementLength && (b[0] == 2 || b[0] == 3):
		x, err := func() (*fiat.P224Element, error) {
			__moxie_recv := (&fiat.P224Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}

		y := p224Polynomial(&fiat.P224Element{}, x)
		if !p224Sqrt(y, y) {
			return nil, errors.New(moxierun.Lit("invalid P224 compressed point encoding"))
		}

		otherRoot := &fiat.P224Element{}
		otherRoot.Sub(otherRoot, y)
		cond := y.Bytes()[p224ElementLength-1]&1 ^ b[0]&1
		y.Select(otherRoot, y, int32(cond))
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil
	default:
		return nil, errors.New(moxierun.Lit("invalid P224 point encoding"))
	}
	panic("moxie: unreachable")
}

var _p224B *fiat.P224Element

func initP224B() {
	_p224B, _ = func() (*fiat.P224Element, error) {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.SetBytes([]byte{0xb4, 0x5, 0xa, 0x85, 0xc, 0x4, 0xb3, 0xab, 0xf5, 0x41, 0x32, 0x56, 0x50, 0x44, 0xb0, 0xb7, 0xd7, 0xbf, 0xd8, 0xba, 0x27, 0xb, 0x39, 0x43, 0x23, 0x55, 0xff, 0xb4})
	}()
}

func p224B() (ret0 *fiat.P224Element) { return _p224B }

func p224Polynomial(y2 *fiat.P224Element, x *fiat.P224Element) (ret0 *fiat.P224Element) {
	y2.Square(x)
	y2.Mul(y2, x)
	threeX := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(x, x)
	}()
	_ = threeX
	threeX.Add(threeX, x)
	y2.Sub(y2, threeX)
	return y2.Add(y2, p224B())
}

func p224CheckOnCurve(x *fiat.P224Element, y *fiat.P224Element) (ret0 error) {

	rhs := p224Polynomial(&fiat.P224Element{}, x)
	_ = rhs
	lhs := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(y)
	}()
	_ = lhs
	if rhs.Equal(lhs) != 1 {
		return errors.New(moxierun.Lit("P224 point not on curve"))
	}
	return nil
}

func (p *P224Point) Bytes() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).Bytes called on nil"))
	}

	out := make([]byte, 1+2*p224ElementLength)
	_ = out
	return []byte(p.bytes(out))
}

func (p *P224Point) bytes(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).bytes called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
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

func (p *P224Point) BytesX() (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).BytesX called on nil"))
	}

	out := make([]byte, p224ElementLength)
	_ = out
	return p.bytesX(out)
}

func (p *P224Point) bytesX(out []byte) (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).bytesX called on nil"))
	}
	if p.z.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("P224 point is the point at infinity"))
	}
	zinv := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), x.Bytes()...)), nil
}

func (p *P224Point) BytesCompressed() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).BytesCompressed called on nil"))
	}

	out := make([]byte, 1+p224ElementLength)
	_ = out
	return []byte(p.bytesCompressed(out))
}

func (p *P224Point) bytesCompressed(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).bytesCompressed called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(p.z)
	}()
	_ = zinv
	x := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.y, zinv)
	}()
	_ = y

	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 2)
	_ = buf
	buf[0] |= y.Bytes()[p224ElementLength-1] & 1
	buf = moxierun.Push(buf, x.Bytes()...)
	return []byte(buf)
}

func (q *P224Point) Add(p1 *P224Point, p2 *P224Point) (ret0 *P224Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).Add called on nil"))
	}

	t0 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.x, p2.x)
	}()
	_ = t0
	t1 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.y, p2.y)
	}()
	_ = t1
	t2 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p1.z, p2.z)
	}()
	_ = t2
	t3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p1.x, p1.y)
	}()
	_ = t3
	t4 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.y)
	}()
	_ = t4
	t3.Mul(t3, t4)
	t4.Add(t0, t1)
	t3.Sub(t3, t4)
	t4.Add(p1.y, p1.z)
	x3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.y, p2.z)
	}()
	_ = x3
	t4.Mul(t4, x3)
	x3.Add(t1, t2)
	t4.Sub(t4, x3)
	x3.Add(p1.x, p1.z)
	y3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(p2.x, p2.z)
	}()
	_ = y3
	x3.Mul(x3, y3)
	y3.Add(t0, t2)
	y3.Sub(x3, y3)
	z3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p224B(), t2)
	}()
	_ = z3
	x3.Sub(y3, z3)
	z3.Add(x3, x3)
	x3.Add(x3, z3)
	z3.Sub(t1, x3)
	x3.Add(t1, x3)
	y3.Mul(p224B(), y3)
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

func (q *P224Point) Double(p *P224Point) (ret0 *P224Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).Double called on nil"))
	}

	t0 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.x)
	}()
	_ = t0
	t1 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.y)
	}()
	_ = t1
	t2 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(p.z)
	}()
	_ = t2
	t3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.y)
	}()
	_ = t3
	t3.Add(t3, t3)
	z3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p.x, p.z)
	}()
	_ = z3
	z3.Add(z3, z3)
	y3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p224B(), t2)
	}()
	_ = y3
	y3.Sub(y3, z3)
	x3 := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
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
	z3.Mul(p224B(), z3)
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

func (q *P224Point) Select(p1 *P224Point, p2 *P224Point, cond int32) (ret0 *P224Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).Select called on nil"))
	}
	q.x.Select(p1.x, p2.x, cond)
	q.y.Select(p1.y, p2.y, cond)
	q.z.Select(p1.z, p2.z, cond)
	return q
}

type p224Table struct {
	points []*P224Point
}

func newP224Table() (t p224Table) {
	t.points = make([]*P224Point, 15)
	for i := int32(0); i < 15; i++ {
		t.points[i] = NewP224Point()
	}
	return t
}

func (table *p224Table) Select(p *P224Point, n uint8) {
	if table == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p224Table).Select called on nil"))
	}
	if n >= 16 {
		moxierun.Fatal(moxierun.Lit("nistec: internal error: p224Table called with out-of-bounds value"))
	}
	p.Set(NewP224Point())
	for i := uint8(1); i < 16; i++ {
		cond := subtle.ConstantTimeByteEq(i, n)
		_ = cond
		p.Select(table.points[i-1], p, cond)
	}
}

func (p *P224Point) ScalarMult(q *P224Point, scalar []byte) (ret0 *P224Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).ScalarMult called on nil"))
	}

	table := newP224Table()
	_ = table
	table.points[0].Set(q)
	for i := int32(1); i < 15; i += 2 {
		table.points[i].Double(table.points[i/2])
		table.points[i+1].Add(table.points[i], q)
	}

	t := NewP224Point()
	_ = t
	p.Set(NewP224Point())
	for __moxie_i, sb := range scalar {
		_ = __moxie_i
		_ = sb
		var i int32 = int32(__moxie_i)
		_ = i

		if i != 0 {
			p.Double(p)
			p.Double(p)
			p.Double(p)
			p.Double(p)
		}
		windowValue := sb >> 4
		_ = windowValue
		table.Select(t, windowValue)
		p.Add(p, t)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		windowValue = sb & 0b1111
		table.Select(t, windowValue)
		p.Add(p, t)
	}
	return p, nil
}

var p224GeneratorTable []p224Table

func initP224GeneratorTable() {
	p224GeneratorTable = make([]p224Table, p224ElementLength*2)
	base := func() *P224Point {
		__moxie_recv := NewP224Point()
		_ = __moxie_recv
		return __moxie_recv.SetGenerator()
	}()
	_ = base
	for i := int32(0); i < p224ElementLength*2; i++ {
		t := newP224Table()
		_ = t
		t.points[0] = func() *P224Point {
			__moxie_recv := NewP224Point()
			_ = __moxie_recv
			return __moxie_recv.Set(base)
		}()
		for j := int32(1); j < 15; j++ {
			t.points[j] = func() *P224Point {
				__moxie_recv := NewP224Point()
				_ = __moxie_recv
				return __moxie_recv.Add(t.points[j-1], base)
			}()
		}
		p224GeneratorTable[i] = t
		base.Double(base)
		base.Double(base)
		base.Double(base)
		base.Double(base)
	}
}

func (p *P224Point) generatorTable() (ret0 []p224Table) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).generatorTable called on nil"))
	}
	return p224GeneratorTable
}

func (p *P224Point) ScalarBaseMult(scalar []byte) (ret0 *P224Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P224Point).ScalarBaseMult called on nil"))
	}
	if int32(len(scalar)) != p224ElementLength {
		return nil, errors.New(moxierun.Lit("invalid scalar length"))
	}
	tables := p.generatorTable()
	_ = tables

	t := NewP224Point()
	_ = t
	p.Set(NewP224Point())
	var tableIndex int32 = int32(len(tables)) - 1
	_ = tableIndex
	for _, sb := range scalar {
		_ = sb
		windowValue := sb >> 4
		_ = windowValue
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
		windowValue = sb & 0b1111
		tables[tableIndex].Select(t, windowValue)
		p.Add(p, t)
		tableIndex--
	}
	return p, nil
}

func p224Sqrt(e *fiat.P224Element, x *fiat.P224Element) (isSquare bool) {
	candidate := &fiat.P224Element{}
	_ = candidate
	p224SqrtCandidate(candidate, x)
	square := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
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

//mxtogo:generated stringer
func (v P224Point) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v p224Table) String() string {
	return string(moxierun.Render(v))
}
