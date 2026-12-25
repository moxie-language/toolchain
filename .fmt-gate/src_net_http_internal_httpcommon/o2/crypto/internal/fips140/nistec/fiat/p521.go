package fiat

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

type P521Element struct {
	x p521MontgomeryDomainFieldElement
}

var p521ElementLen int32 = 66

func (e *P521Element) One() (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).One called on nil"))
	}
	p521SetOne(&e.x)
	return e
}

func (e P521Element) Equal(t *P521Element) (ret0 int32) {
	eBytes := e.Bytes()
	_ = eBytes
	tBytes := t.Bytes()
	_ = tBytes
	return subtle.ConstantTimeCompare(eBytes, tBytes)
}

func (e *P521Element) IsZero() (ret0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).IsZero called on nil"))
	}
	zero := make([]byte, p521ElementLen)
	_ = zero
	eBytes := e.Bytes()
	_ = eBytes
	return subtle.ConstantTimeCompare(eBytes, zero)
}

func (e *P521Element) Set(t *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Set called on nil"))
	}
	e.x = t.x
	return e
}

func (e *P521Element) Bytes() (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Bytes called on nil"))
	}

	out := make([]byte, p521ElementLen)
	_ = out
	return []byte(e.bytes(out))
}

func (e *P521Element) bytes(out []byte) (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).bytes called on nil"))
	}
	var tmp p521NonMontgomeryDomainFieldElement
	_ = tmp
	p521FromMontgomery(&tmp, &e.x)
	p521ToBytes(out, &tmp)
	p521InvertEndianness(out)
	return []byte(out)
}

func (e *P521Element) SetBytes(v []byte) (ret0 *P521Element, ret1 error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).SetBytes called on nil"))
	}
	if int32(len(v)) != p521ElementLen {
		return nil, errors.New(moxierun.Lit("invalid P521Element encoding"))
	}

	var minusOneEncoding = func() []byte {
		__moxie_recv := func() *P521Element {
			__moxie_recv := (&P521Element{})
			return __moxie_recv.Sub(&P521Element{}, func() *P521Element {
				__moxie_recv := (&P521Element{})
				return __moxie_recv.One()
			}())
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = minusOneEncoding
	if subtle.ConstantTimeLessOrEqBytes(v, minusOneEncoding) == 0 {
		return nil, errors.New(moxierun.Lit("invalid P521Element encoding"))
	}
	in := make([]byte, p521ElementLen)
	_ = in
	copy(in, v)
	p521InvertEndianness(in)
	var tmp p521NonMontgomeryDomainFieldElement
	_ = tmp
	p521FromBytes(&tmp, in)
	p521ToMontgomery(&e.x, &tmp)
	return e, nil
}

func (e *P521Element) Add(t1 *P521Element, t2 *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Add called on nil"))
	}
	p521Add(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P521Element) Sub(t1 *P521Element, t2 *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Sub called on nil"))
	}
	p521Sub(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P521Element) Mul(t1 *P521Element, t2 *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Mul called on nil"))
	}
	p521Mul(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P521Element) Square(t *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Square called on nil"))
	}
	p521Square(&e.x, &t.x)
	return e
}

func (v *P521Element) Select(a *P521Element, b *P521Element, cond int32) (ret0 *P521Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Select called on nil"))
	}
	p521Selectznz(&v.x, p521Uint1(cond), &b.x, &a.x)
	return v
}

func p521InvertEndianness(v []byte) {
	for i := int32(0); i < int32(len(v))/2; i++ {
		v[i], v[int32(len(v))-1-i] = v[int32(len(v))-1-i], v[i]
	}
}

//mxtogo:generated stringer
func (v P521Element) String() string {
	return string(moxierun.Render(v))
}
