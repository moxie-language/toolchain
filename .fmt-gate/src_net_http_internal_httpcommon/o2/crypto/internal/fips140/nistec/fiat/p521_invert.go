package fiat

import "moxieout/moxierun"

func (e *P521Element) Invert(x *P521Element) (ret0 *P521Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P521Element).Invert called on nil"))
	}

	var z = func() *P521Element {
		__moxie_recv := (&P521Element{})
		_ = __moxie_recv
		return __moxie_recv.Set(e)
	}()
	_ = z
	var t0 = &P521Element{}
	_ = t0
	z.Square(x)
	z.Mul(x, z)
	t0.Square(z)
	for s := int32(1); s < 2; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	for s := int32(1); s < 4; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	for s := int32(1); s < 8; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	for s := int32(1); s < 16; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	for s := int32(1); s < 32; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	t0.Mul(x, t0)
	for s := int32(0); s < 64; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	t0.Mul(x, t0)
	for s := int32(0); s < 129; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	t0.Mul(x, t0)
	for s := int32(0); s < 259; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	for s := int32(0); s < 2; s++ {
		z.Square(z)
	}
	z.Mul(x, z)
	return e.Set(z)
}
