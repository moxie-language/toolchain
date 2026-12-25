package fiat

import "moxieout/moxierun"

func (e *P256Element) Invert(x *P256Element) (ret0 *P256Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P256Element).Invert called on nil"))
	}

	var z = func() *P256Element {
		__moxie_recv := (&P256Element{})
		_ = __moxie_recv
		return __moxie_recv.Set(e)
	}()
	_ = z
	var t0 = &P256Element{}
	_ = t0
	var t1 = &P256Element{}
	_ = t1
	z.Square(x)
	z.Mul(x, z)
	z.Square(z)
	z.Mul(x, z)
	t0.Square(z)
	for s := int32(1); s < 3; s++ {
		t0.Square(t0)
	}
	t0.Mul(z, t0)
	t1.Square(t0)
	for s := int32(1); s < 6; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 3; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	t0.Mul(x, t0)
	t1.Square(t0)
	for s := int32(1); s < 16; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 15; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	for s := int32(0); s < 17; s++ {
		t0.Square(t0)
	}
	t0.Mul(x, t0)
	for s := int32(0); s < 143; s++ {
		t0.Square(t0)
	}
	t0.Mul(z, t0)
	for s := int32(0); s < 47; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	for s := int32(0); s < 2; s++ {
		z.Square(z)
	}
	z.Mul(x, z)
	return e.Set(z)
}
