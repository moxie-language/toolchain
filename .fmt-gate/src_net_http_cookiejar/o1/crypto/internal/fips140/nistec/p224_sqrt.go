package nistec

import (
	"moxieout/crypto/internal/fips140/nistec/fiat"
)

var p224GG []fiat.P224Element

func initP224GG() {
	if p224GG == nil {
		p224GG = make([]fiat.P224Element, 96)
		for __moxie_i := range p224GG {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			if i == 0 {
				p224GG[i].SetBytes([]byte{0x6a, 0x0f, 0xec, 0x67, 0x85, 0x98, 0xa7, 0x92, 0x0c, 0x55, 0xb2, 0xd4, 0x0b, 0x2d, 0x6f, 0xfb, 0xbe, 0xa3, 0xd8, 0xce, 0xf3, 0xfb, 0x36, 0x32, 0xdc, 0x69, 0x1b, 0x74})
			} else {
				p224GG[i].Square(&p224GG[i-1])
			}
		}
	}
}

func p224SqrtCandidate(r *fiat.P224Element, x *fiat.P224Element) {

	initP224GG()

	var t0 = &fiat.P224Element{}
	_ = t0
	var t1 = &fiat.P224Element{}
	_ = t1
	r.Square(x)
	r.Mul(x, r)
	r.Square(r)
	r.Mul(x, r)
	t0.Square(r)
	for s := int32(1); s < 3; s++ {
		t0.Square(t0)
	}
	t0.Mul(r, t0)
	t1.Square(t0)
	r.Mul(x, t1)
	for s := int32(0); s < 5; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	t1.Square(t0)
	for s := int32(1); s < 12; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	t1.Square(t0)
	for s := int32(1); s < 7; s++ {
		t1.Square(t1)
	}
	r.Mul(r, t1)
	for s := int32(0); s < 17; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	t1.Square(t0)
	for s := int32(1); s < 48; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 31; s++ {
		t0.Square(t0)
	}
	r.Mul(r, t0)

	v := func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Square(r)
	}()
	_ = v
	v.Mul(v, x)

	r.Mul(r, x)

	var p224MinusOne = func() *fiat.P224Element {
		__moxie_recv := (&fiat.P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Sub(&fiat.P224Element{}, func() *fiat.P224Element {
			__moxie_recv := (&fiat.P224Element{})
			return __moxie_recv.One()
		}())
	}()
	_ = p224MinusOne
	for i := int32(96 - 1); i >= 1; i-- {
		w := func() *fiat.P224Element {
			__moxie_recv := (&fiat.P224Element{})
			_ = __moxie_recv
			return __moxie_recv.Set(v)
		}()
		_ = w
		for j := int32(0); j < i-1; j++ {
			w.Square(w)
		}
		cond := w.Equal(p224MinusOne)
		_ = cond
		v.Select(t0.Mul(v, &p224GG[96-i]), v, cond)
		r.Select(t0.Mul(r, &p224GG[96-i-1]), r, cond)
	}
}
