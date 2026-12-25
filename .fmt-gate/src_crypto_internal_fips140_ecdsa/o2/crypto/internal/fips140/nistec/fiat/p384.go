package fiat

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

type P384Element struct {
	x p384MontgomeryDomainFieldElement
}

var p384ElementLen int32 = 48

func (e *P384Element) One() (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).One called on nil"))
	}
	p384SetOne(&e.x)
	return e
}

func (e P384Element) Equal(t *P384Element) (ret0 int32) {
	eBytes := e.Bytes()
	_ = eBytes
	tBytes := t.Bytes()
	_ = tBytes
	return subtle.ConstantTimeCompare(eBytes, tBytes)
}

func (e *P384Element) IsZero() (ret0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).IsZero called on nil"))
	}
	zero := make([]byte, p384ElementLen)
	_ = zero
	eBytes := e.Bytes()
	_ = eBytes
	return subtle.ConstantTimeCompare(eBytes, zero)
}

func (e *P384Element) Set(t *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Set called on nil"))
	}
	e.x = t.x
	return e
}

func (e *P384Element) Bytes() (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Bytes called on nil"))
	}

	out := make([]byte, p384ElementLen)
	_ = out
	return []byte(e.bytes(out))
}

func (e *P384Element) bytes(out []byte) (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).bytes called on nil"))
	}
	var tmp p384NonMontgomeryDomainFieldElement
	_ = tmp
	p384FromMontgomery(&tmp, &e.x)
	p384ToBytes(out, &tmp)
	p384InvertEndianness(out)
	return []byte(out)
}

func (e *P384Element) SetBytes(v []byte) (ret0 *P384Element, ret1 error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).SetBytes called on nil"))
	}
	if int32(len(v)) != p384ElementLen {
		return nil, errors.New(moxierun.Lit("invalid P384Element encoding"))
	}

	var minusOneEncoding = func() []byte {
		__moxie_recv := func() *P384Element {
			__moxie_recv := (&P384Element{})
			return __moxie_recv.Sub(&P384Element{}, func() *P384Element {
				__moxie_recv := (&P384Element{})
				return __moxie_recv.One()
			}())
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = minusOneEncoding
	if subtle.ConstantTimeLessOrEqBytes(v, minusOneEncoding) == 0 {
		return nil, errors.New(moxierun.Lit("invalid P384Element encoding"))
	}
	in := make([]byte, p384ElementLen)
	_ = in
	copy(in, v)
	p384InvertEndianness(in)
	var tmp p384NonMontgomeryDomainFieldElement
	_ = tmp
	p384FromBytes(&tmp, in)
	p384ToMontgomery(&e.x, &tmp)
	return e, nil
}

func (e *P384Element) Add(t1 *P384Element, t2 *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Add called on nil"))
	}
	p384Add(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P384Element) Sub(t1 *P384Element, t2 *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Sub called on nil"))
	}
	p384Sub(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P384Element) Mul(t1 *P384Element, t2 *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Mul called on nil"))
	}
	p384Mul(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P384Element) Square(t *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Square called on nil"))
	}
	p384Square(&e.x, &t.x)
	return e
}

func (v *P384Element) Select(a *P384Element, b *P384Element, cond int32) (ret0 *P384Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Select called on nil"))
	}
	p384Selectznz(&v.x, p384Uint1(cond), &b.x, &a.x)
	return v
}

func p384InvertEndianness(v []byte) {
	for i := int32(0); i < int32(len(v))/2; i++ {
		v[i], v[int32(len(v))-1-i] = v[int32(len(v))-1-i], v[i]
	}
}

//mxtogo:generated stringer
func (v P384Element) String() string {
	return string(moxierun.Render(v))
}
