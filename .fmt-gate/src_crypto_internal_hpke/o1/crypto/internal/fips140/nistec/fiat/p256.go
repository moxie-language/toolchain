package fiat

import (
	"moxieout/crypto/internal/fips140/subtle"
	"moxieout/errors"
	"moxieout/moxierun"
)

type P256Element struct {
	x p256MontgomeryDomainFieldElement
}

var p256ElementLen int32 = 32

func (e *P256Element) One() (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).One called on nil"))
	}
	p256SetOne(&e.x)
	return e
}

func (e P256Element) Equal(t *P256Element) (ret0 int32) {
	eBytes := e.Bytes()
	_ = eBytes
	tBytes := t.Bytes()
	_ = tBytes
	return subtle.ConstantTimeCompare(eBytes, tBytes)
}

func (e *P256Element) IsZero() (ret0 int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).IsZero called on nil"))
	}
	zero := make([]byte, p256ElementLen)
	_ = zero
	eBytes := e.Bytes()
	_ = eBytes
	return subtle.ConstantTimeCompare(eBytes, zero)
}

func (e *P256Element) Set(t *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Set called on nil"))
	}
	e.x = t.x
	return e
}

func (e *P256Element) Bytes() (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Bytes called on nil"))
	}

	out := make([]byte, p256ElementLen)
	_ = out
	return []byte(e.bytes(out))
}

func (e *P256Element) bytes(out []byte) (ret0 []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).bytes called on nil"))
	}
	var tmp p256NonMontgomeryDomainFieldElement
	_ = tmp
	p256FromMontgomery(&tmp, &e.x)
	p256ToBytes(out, &tmp)
	p256InvertEndianness(out)
	return []byte(out)
}

func (e *P256Element) SetBytes(v []byte) (ret0 *P256Element, ret1 error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).SetBytes called on nil"))
	}
	if int32(len(v)) != p256ElementLen {
		return nil, errors.New(moxierun.Lit("invalid P256Element encoding"))
	}

	var minusOneEncoding = func() []byte {
		__moxie_recv := func() *P256Element {
			__moxie_recv := (&P256Element{})
			return __moxie_recv.Sub(&P256Element{}, func() *P256Element {
				__moxie_recv := (&P256Element{})
				return __moxie_recv.One()
			}())
		}()
		_ = __moxie_recv
		return __moxie_recv.Bytes()
	}()
	_ = minusOneEncoding
	if subtle.ConstantTimeLessOrEqBytes(v, minusOneEncoding) == 0 {
		return nil, errors.New(moxierun.Lit("invalid P256Element encoding"))
	}
	in := make([]byte, p256ElementLen)
	_ = in
	copy(in, v)
	p256InvertEndianness(in)
	var tmp p256NonMontgomeryDomainFieldElement
	_ = tmp
	p256FromBytes(&tmp, in)
	p256ToMontgomery(&e.x, &tmp)
	return e, nil
}

func (e *P256Element) Add(t1 *P256Element, t2 *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Add called on nil"))
	}
	p256Add(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P256Element) Sub(t1 *P256Element, t2 *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Sub called on nil"))
	}
	p256Sub(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P256Element) Mul(t1 *P256Element, t2 *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Mul called on nil"))
	}
	p256Mul(&e.x, &t1.x, &t2.x)
	return e
}

func (e *P256Element) Square(t *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Square called on nil"))
	}
	p256Square(&e.x, &t.x)
	return e
}

func (v *P256Element) Select(a *P256Element, b *P256Element, cond int32) (ret0 *P256Element) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Select called on nil"))
	}
	p256Selectznz(&v.x, p256Uint1(cond), &b.x, &a.x)
	return v
}

func p256InvertEndianness(v []byte) {
	for i := int32(0); i < int32(len(v))/2; i++ {
		v[i], v[int32(len(v))-1-i] = v[int32(len(v))-1-i], v[i]
	}
}

//mxtogo:generated stringer
func (v P256Element) String() string {
	return string(moxierun.Render(v))
}
