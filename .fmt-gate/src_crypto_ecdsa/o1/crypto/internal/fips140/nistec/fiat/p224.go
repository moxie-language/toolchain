package fiat

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

type P224Element struct {
	x p224MontgomeryDomainFieldElement
}

var p224ElementLen int32 = 28

func (e *P224Element) One() (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).One called on nil"))
	}
	p224SetOne(&e.x)
	return e
}

func (e P224Element) Equal(t *P224Element) (ret0 int32) {
	eBytes := e.Bytes()
	_ = eBytes
	tBytes := t.Bytes()
	_ = tBytes
	return subtle.ConstantTimeCompare(eBytes, tBytes)
}

func (e *P224Element) IsZero() (ret0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).IsZero called on nil"))
	}
	zero := make([]byte, p224ElementLen)
	_ = zero
	eBytes := e.Bytes()
	_ = eBytes
	return subtle.ConstantTimeCompare(eBytes, zero)
}

func (e *P224Element) Set(t *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Set called on nil"))
	}
	e.x = t.x
	return e
}

func (e *P224Element) Bytes() (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Bytes called on nil"))
	}

	out := make([]byte, p224ElementLen)
	_ = out
	return []byte(e.bytes(out))
}

func (e *P224Element) bytes(out []byte) (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).bytes called on nil"))
	}
	var tmp p224NonMontgomeryDomainFieldElement
	_ = tmp
	p224FromMontgomery(&tmp, &e.x)
	p224ToBytes(out, &tmp)
	p224InvertEndianness(out)
	return []byte(out)
}

func (e *P224Element) SetBytes(v []byte) (ret0 *P224Element, ret1 error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).SetBytes called on nil"))
	}
	if int32(len(v)) != p224ElementLen {
		return nil, errors.New(moxierun.Lit("invalid P224Element encoding"))
	}

	var minusOneEncoding = func() []byte {
		__moxie_recv := func() *P224Element {
			__moxie_recv := (&P224Element{})
			return __moxie_recv.Sub(&P224Element{}, func() *P224Element {
				__moxie_recv := (&P224Element{})
				return __moxie_recv.One()
			}())
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = minusOneEncoding
	if subtle.ConstantTimeLessOrEqBytes(v, minusOneEncoding) == 0 {
		return nil, errors.New(moxierun.Lit("invalid P224Element encoding"))
	}
	in := make([]byte, p224ElementLen)
	_ = in
	copy(in, v)
	p224InvertEndianness(in)
	var tmp p224NonMontgomeryDomainFieldElement
	_ = tmp
	p224FromBytes(&tmp, in)
	p224ToMontgomery(&e.x, &tmp)
	return e, nil
}

func (e *P224Element) Add(t1 *P224Element, t2 *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Add called on nil"))
	}
	p224Add(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P224Element) Sub(t1 *P224Element, t2 *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Sub called on nil"))
	}
	p224Sub(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P224Element) Mul(t1 *P224Element, t2 *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Mul called on nil"))
	}
	p224Mul(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P224Element) Square(t *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Square called on nil"))
	}
	p224Square(&e.x, &t.x)
	return e
}

func (v *P224Element) Select(a *P224Element, b *P224Element, cond int32) (ret0 *P224Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Select called on nil"))
	}
	p224Selectznz(&v.x, p224Uint1(cond), &b.x, &a.x)
	return v
}

func p224InvertEndianness(v []byte) {
	for i := int32(0); i < int32(len(v))/2; i++ {
		v[i], v[int32(len(v))-1-i] = v[int32(len(v))-1-i], v[i]
	}
}

//mxtogo:generated stringer
func (v P224Element) String() string {
	return string(moxierun.Render(v))
}
