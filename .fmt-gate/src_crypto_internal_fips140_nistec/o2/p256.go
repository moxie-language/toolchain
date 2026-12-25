package nistec

import (
	"moxieout/crypto/internal/fips140/nistec/fiat"
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/errors"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type P256Point struct {
	x fiat.P256Element
	y fiat.P256Element
	z fiat.P256Element
}

func NewP256Point() (ret0 *P256Point) {
	p := &P256Point{}
	_ = p
	p.y.One()
	return p
}

func (p *P256Point) SetGenerator() (ret0 *P256Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).SetGenerator called on nil"))
	}
	p.x.SetBytes([]byte{0x6b, 0x17, 0xd1, 0xf2, 0xe1, 0x2c, 0x42, 0x47, 0xf8, 0xbc, 0xe6, 0xe5, 0x63, 0xa4, 0x40, 0xf2, 0x77, 0x3, 0x7d, 0x81, 0x2d, 0xeb, 0x33, 0xa0, 0xf4, 0xa1, 0x39, 0x45, 0xd8, 0x98, 0xc2, 0x96})
	p.y.SetBytes([]byte{0x4f, 0xe3, 0x42, 0xe2, 0xfe, 0x1a, 0x7f, 0x9b, 0x8e, 0xe7, 0xeb, 0x4a, 0x7c, 0xf, 0x9e, 0x16, 0x2b, 0xce, 0x33, 0x57, 0x6b, 0x31, 0x5e, 0xce, 0xcb, 0xb6, 0x40, 0x68, 0x37, 0xbf, 0x51, 0xf5})
	p.z.One()
	return p
}

func (p *P256Point) Set(q *P256Point) (ret0 *P256Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Set called on nil"))
	}
	p.x.Set(&q.x)
	p.y.Set(&q.y)
	p.z.Set(&q.z)
	return p
}

var p256ElementLength int32 = 32

var p256UncompressedLength int32 = 1 + 2*p256ElementLength

var p256CompressedLength int32 = 1 + p256ElementLength

func (p *P256Point) SetBytes(b []byte) (ret0 *P256Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).SetBytes called on nil"))
	}
	switch {

	case int32(len(b)) == 1 && b[0] == 0:
		return p.Set(NewP256Point()), nil

	case int32(len(b)) == p256UncompressedLength && b[0] == 4:
		x, err := func() (*fiat.P256Element, error) {
			__moxie_recv := (&fiat.P256Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(1+p256ElementLength)))
		}()
		if err != nil {
			return nil, err
		}
		y, err := func() (*fiat.P256Element, error) {
			__moxie_recv := (&fiat.P256Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1+p256ElementLength), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}
		if cerr := p256CheckOnCurve(x, y); cerr != nil {
			return nil, cerr
		}
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil

	case int32(len(b)) == p256CompressedLength && (b[0] == 2 || b[0] == 3):
		x, err := func() (*fiat.P256Element, error) {
			__moxie_recv := (&fiat.P256Element{})
			_ = __moxie_recv
			return __moxie_recv.SetBytes(moxierun.Reslice(b, int32(1), int32(len(b))))
		}()
		if err != nil {
			return nil, err
		}

		y := p256Polynomial(&fiat.P256Element{}, x)
		if !p256Sqrt(y, y) {
			return nil, errors.New(moxierun.Lit("invalid P256 compressed point encoding"))
		}

		otherRoot := &fiat.P256Element{}
		otherRoot.Sub(otherRoot, y)
		cond := y.Bytes()[p256ElementLength-1]&1 ^ b[0]&1
		y.Select(otherRoot, y, int32(cond))
		p.x.Set(x)
		p.y.Set(y)
		p.z.One()
		return p, nil
	default:
		return nil, errors.New(moxierun.Lit("invalid P256 point encoding"))
	}
	panic("moxie: unreachable")
}

var _p256B *fiat.P256Element

var _p256G *P256Point

func initP256B() { return }

func p256B() (ret0 *fiat.P256Element) {
	initP256B()
	return _p256B
}

func p256Polynomial(y2 *fiat.P256Element, x *fiat.P256Element) (ret0 *fiat.P256Element) {
	y2.Square(x)
	y2.Mul(y2, x)
	threeX := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(x, x)
	}()
	_ = threeX
	threeX.Add(threeX, x)
	y2.Sub(y2, threeX)
	return y2.Add(y2, p256B())
}

func p256CheckOnCurve(x *fiat.P256Element, y *fiat.P256Element) (ret0 error) {

	rhs := p256Polynomial(&fiat.P256Element{}, x)
	_ = rhs
	lhs := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(y)
	}()
	_ = lhs
	if rhs.Equal(lhs) != 1 {
		return errors.New(moxierun.Lit("P256 point not on curve"))
	}
	return nil
}

func (p *P256Point) Bytes() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Bytes called on nil"))
	}

	out := make([]byte, p256UncompressedLength)
	_ = out
	return []byte(p.bytes(out))
}

func (p *P256Point) bytes(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).bytes called on nil"))
	}

	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(&p.z)
	}()
	_ = zinv
	x := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.y, zinv)
	}()
	_ = y
	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 4)
	_ = buf
	buf = moxierun.Push(buf, x.Bytes()...)
	buf = moxierun.Push(buf, y.Bytes()...)
	return []byte(buf)
}

func (p *P256Point) BytesX() (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).BytesX called on nil"))
	}

	out := make([]byte, p256ElementLength)
	_ = out
	return p.bytesX(out)
}

func (p *P256Point) bytesX(out []byte) (ret0 []byte, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).bytesX called on nil"))
	}
	if p.z.IsZero() == 1 {
		return nil, errors.New(moxierun.Lit("P256 point is the point at infinity"))
	}
	zinv := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(&p.z)
	}()
	_ = zinv
	x := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.x, zinv)
	}()
	_ = x
	return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), x.Bytes()...)), nil
}

func (p *P256Point) BytesCompressed() (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).BytesCompressed called on nil"))
	}

	out := make([]byte, p256CompressedLength)
	_ = out
	return []byte(p.bytesCompressed(out))
}

func (p *P256Point) bytesCompressed(out []byte) (ret0 []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).bytesCompressed called on nil"))
	}
	if p.z.IsZero() == 1 {
		return []byte(moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 0))
	}
	zinv := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Invert(&p.z)
	}()
	_ = zinv
	x := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.x, zinv)
	}()
	_ = x
	y := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.y, zinv)
	}()
	_ = y

	buf := moxierun.Push(moxierun.Reslice(out, int32(0), int32(0)), 2)
	_ = buf
	buf[0] |= y.Bytes()[p256ElementLength-1] & 1
	buf = moxierun.Push(buf, x.Bytes()...)
	return []byte(buf)
}

func (q *P256Point) Add(p1 *P256Point, p2 *P256Point) (ret0 *P256Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Add called on nil"))
	}

	t0 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p1.x, &p2.x)
	}()
	_ = t0
	t1 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p1.y, &p2.y)
	}()
	_ = t1
	t2 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p1.z, &p2.z)
	}()
	_ = t2
	t3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p1.x, &p1.y)
	}()
	_ = t3
	t4 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p2.x, &p2.y)
	}()
	_ = t4
	t3.Mul(t3, t4)
	t4.Add(t0, t1)
	t3.Sub(t3, t4)
	t4.Add(&p1.y, &p1.z)
	x3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p2.y, &p2.z)
	}()
	_ = x3
	t4.Mul(t4, x3)
	x3.Add(t1, t2)
	t4.Sub(t4, x3)
	x3.Add(&p1.x, &p1.z)
	y3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p2.x, &p2.z)
	}()
	_ = y3
	x3.Mul(x3, y3)
	y3.Add(t0, t2)
	y3.Sub(x3, y3)
	z3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p256B(), t2)
	}()
	_ = z3
	x3.Sub(y3, z3)
	z3.Add(x3, x3)
	x3.Add(x3, z3)
	z3.Sub(t1, x3)
	x3.Add(t1, x3)
	y3.Mul(p256B(), y3)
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

func (q *P256Point) Double(p *P256Point) (ret0 *P256Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Double called on nil"))
	}

	t0 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(&p.x)
	}()
	_ = t0
	t1 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(&p.y)
	}()
	_ = t1
	t2 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(&p.z)
	}()
	_ = t2
	t3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.x, &p.y)
	}()
	_ = t3
	t3.Add(t3, t3)
	z3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p.x, &p.z)
	}()
	_ = z3
	z3.Add(z3, z3)
	y3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p256B(), t2)
	}()
	_ = y3
	y3.Sub(y3, z3)
	x3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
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
	z3.Mul(p256B(), z3)
	z3.Sub(z3, t2)
	z3.Sub(z3, t0)
	t3.Add(z3, z3)
	z3.Add(z3, t3)
	t3.Add(t0, t0)
	t0.Add(t3, t0)
	t0.Sub(t0, t2)
	t0.Mul(t0, z3)
	y3.Add(y3, t0)
	t0.Mul(&p.y, &p.z)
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

type p256AffinePoint struct {
	x fiat.P256Element
	y fiat.P256Element
}

func (p *p256AffinePoint) Projective() (ret0 *P256Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256AffinePoint).Projective called on nil"))
	}
	pp := &P256Point{x: p.x, y: p.y}
	_ = pp
	pp.z.One()
	return pp
}

func (q *P256Point) AddAffine(p1 *P256Point, p2 *p256AffinePoint, infinity int32) (ret0 *P256Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).AddAffine called on nil"))
	}

	t0 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p1.x, &p2.x)
	}()
	_ = t0
	t1 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p1.y, &p2.y)
	}()
	_ = t1
	t3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p2.x, &p2.y)
	}()
	_ = t3
	t4 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(&p1.x, &p1.y)
	}()
	_ = t4
	t3.Mul(t3, t4)
	t4.Add(t0, t1)
	t3.Sub(t3, t4)
	t4.Mul(&p2.y, &p1.z)
	t4.Add(t4, &p1.y)
	y3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(&p2.x, &p1.z)
	}()
	_ = y3
	y3.Add(y3, &p1.x)
	z3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Mul(p256B(), &p1.z)
	}()
	_ = z3
	x3 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Sub(y3, z3)
	}()
	_ = x3
	z3.Add(x3, x3)
	x3.Add(x3, z3)
	z3.Sub(t1, x3)
	x3.Add(t1, x3)
	y3.Mul(p256B(), y3)
	t1.Add(&p1.z, &p1.z)
	t2 := func() *fiat.P256Element {
		__moxie_recv := (&fiat.P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Add(t1, &p1.z)
	}()
	_ = t2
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
	q.x.Select(&p1.x, x3, infinity)
	q.y.Select(&p1.y, y3, infinity)
	q.z.Select(&p1.z, z3, infinity)
	return q
}

func (q *P256Point) Select(p1 *P256Point, p2 *P256Point, cond int32) (ret0 *P256Point) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Select called on nil"))
	}
	q.x.Select(&p1.x, &p2.x, cond)
	q.y.Select(&p1.y, &p2.y, cond)
	q.z.Select(&p1.z, &p2.z, cond)
	return q
}

type p256OrdElement []uint64

func (s *p256OrdElement) SetBytes(x []byte) (ret0 *p256OrdElement, ret1 error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256OrdElement).SetBytes called on nil"))
	}
	if int32(len(x)) != 32 {
		return nil, errors.New(moxierun.Lit("invalid scalar length"))
	}
	(*s)[0] = byteorder.BEUint64At(x, 24)
	(*s)[1] = byteorder.BEUint64At(x, 16)
	(*s)[2] = byteorder.BEUint64At(x, 8)
	(*s)[3] = byteorder.BEUint64At(x, 0)

	t0, b := bits.Sub64((*s)[0], 0xf3b9cac2fc632551, 0)
	_ = t0
	_ = b
	t1, b := bits.Sub64((*s)[1], 0xbce6faada7179e84, b)
	_ = t1
	_ = b
	t2, b := bits.Sub64((*s)[2], 0xffffffffffffffff, b)
	_ = t2
	_ = b
	t3, b := bits.Sub64((*s)[3], 0xffffffff00000000, b)
	_ = t3
	_ = b
	tMask := b - 1
	_ = tMask
	(*s)[0] ^= (t0 ^ (*s)[0]) & tMask
	(*s)[1] ^= (t1 ^ (*s)[1]) & tMask
	(*s)[2] ^= (t2 ^ (*s)[2]) & tMask
	(*s)[3] ^= (t3 ^ (*s)[3]) & tMask
	return s, nil
}

func (s *p256OrdElement) Bytes() (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256OrdElement).Bytes called on nil"))
	}
	out := make([]byte, 32)
	_ = out
	byteorder.BEPutUint64At(moxierun.Reslice(out, int32(0), int32(len(out))), 24, (*s)[0])
	byteorder.BEPutUint64At(moxierun.Reslice(out, int32(0), int32(len(out))), 16, (*s)[1])
	byteorder.BEPutUint64At(moxierun.Reslice(out, int32(0), int32(len(out))), 8, (*s)[2])
	byteorder.BEPutUint64At(moxierun.Reslice(out, int32(0), int32(len(out))), 0, (*s)[3])
	return []byte(moxierun.Reslice(out, int32(0), int32(len(out))))
}

func (s *p256OrdElement) Rsh(n int32) (ret0 uint64) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256OrdElement).Rsh called on nil"))
	}
	i := n / 64
	_ = i
	n = n % 64
	res := (*s)[i] >> n
	_ = res

	if j := i + 1; j < int32(len(*s)) {
		res |= (*s)[j] << (64 - n)
	}
	return res
}

type p256Table []P256Point

func (table *p256Table) Select(p *P256Point, n uint8) {
	if table == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256Table).Select called on nil"))
	}
	if n > 16 {
		moxierun.Fatal(moxierun.Lit("nistec: internal error: p256Table called with out-of-bounds value"))
	}
	p.Set(NewP256Point())
	for i := uint8(1); i <= 16; i++ {
		cond := subtle.ConstantTimeByteEq(i, n)
		_ = cond
		p.Select(&(*table)[i-1], p, cond)
	}
}

func (table *p256Table) Compute(q *P256Point) (ret0 p256Table) {
	if table == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256Table).Compute called on nil"))
	}
	(*table)[0].Set(q)
	for i := int32(1); i < 16; i += 2 {
		(*table)[i].Double(&(*table)[i/2])
		if i+1 < 16 {
			(*table)[i+1].Add(&(*table)[i], q)
		}
	}
	return (*table)
}

func boothW5(in uint64) (ret0 uint8, ret1 int32) {
	s := ^((in >> 5) - 1)
	_ = s
	d := (1 << 6) - in - 1
	_ = d
	d = (d & s) | (in & (^s))
	d = (d >> 1) + (d & 1)
	return uint8(d), int32(s & 1)
}

func (p *P256Point) ScalarMult(q *P256Point, scalar []byte) (ret0 *P256Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).ScalarMult called on nil"))
	}
	sord := make(p256OrdElement, 4)
	_ = sord
	s, err := sord.SetBytes(scalar)
	_ = s
	_ = err
	if err != nil {
		return nil, err
	}
	var index int32 = 254
	_ = index
	sel, sign := boothW5(s.Rsh(index))
	_ = sel
	_ = sign

	_ = sign

	table := make(p256Table, 16)
	_ = table
	table.Compute(q)
	table.Select(p, sel)
	t := NewP256Point()
	_ = t
	for index >= 4 {
		index -= 5
		p.Double(p)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		p.Double(p)
		if index >= 0 {
			sel, sign = boothW5(s.Rsh(index) & 0b111111)
		} else {

			wvalue := ((*s)[0] << 1) & 0b111111
			_ = wvalue
			sel, sign = boothW5(wvalue)
		}
		table.Select(t, sel)
		t.Negate(sign)
		p.Add(p, t)
	}
	return p, nil
}

func (p *P256Point) Negate(cond int32) (ret0 *P256Point) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).Negate called on nil"))
	}
	negY := &fiat.P256Element{}
	_ = negY
	negY.Sub(negY, &p.y)
	p.y.Select(negY, &p.y, cond)
	return p
}

func boothW6(in uint64) (ret0 uint8, ret1 int32) {
	s := ^((in >> 6) - 1)
	_ = s
	d := (1 << 7) - in - 1
	_ = d
	d = (d & s) | (in & (^s))
	d = (d >> 1) + (d & 1)
	return uint8(d), int32(s & 1)
}

func (p *P256Point) ScalarBaseMult(scalar []byte) (ret0 *P256Point, ret1 error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*P256Point).ScalarBaseMult called on nil"))
	}

	return p.ScalarMult(_p256G, scalar)
}

func (p *p256AffinePoint) Negate(cond int32) (ret0 *p256AffinePoint) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: nistec.(*p256AffinePoint).Negate called on nil"))
	}
	negY := &fiat.P256Element{}
	_ = negY
	negY.Sub(negY, &p.y)
	p.y.Select(negY, &p.y, cond)
	return p
}

func p256Sqrt(e *fiat.P256Element, x *fiat.P256Element) (isSquare bool) {
	t0, t1 := &fiat.P256Element{}, &fiat.P256Element{}
	_ = t0
	_ = t1

	p256Square(t0, x, 1)
	t0.Mul(x, t0)
	p256Square(t1, t0, 2)
	t0.Mul(t0, t1)
	p256Square(t1, t0, 4)
	t0.Mul(t0, t1)
	p256Square(t1, t0, 8)
	t0.Mul(t0, t1)
	p256Square(t1, t0, 16)
	t0.Mul(t0, t1)
	p256Square(t0, t0, 32)
	t0.Mul(x, t0)
	p256Square(t0, t0, 96)
	t0.Mul(x, t0)
	p256Square(t0, t0, 94)

	t1.Square(t0)
	if t1.Equal(x) != 1 {
		return false
	}
	e.Set(t0)
	return true
}

func p256Square(e *fiat.P256Element, x *fiat.P256Element, n int32) {
	e.Square(x)
	for i := int32(1); i < n; i++ {
		e.Square(e)
	}
}

//mxtogo:generated stringer
func (v P256Point) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v p256AffinePoint) String() string {
	return string(moxierun.Render(v))
}
