package fiat

import "moxieout/moxierun"

func (e *P384Element) Invert(x *P384Element) (ret0 *P384Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P384Element).Invert called on nil"))
	}

	var z = func() *P384Element {
		__moxie_recv := (&P384Element{})
		_ = __moxie_recv
		return __moxie_recv.Set(e)
	}()
	_ = z
	var t0 = &P384Element{}
	_ = t0
	var t1 = &P384Element{}
	_ = t1
	var t2 = &P384Element{}
	_ = t2
	var t3 = &P384Element{}
	_ = t3
	z.Square(x)
	z.Mul(x, z)
	z.Square(z)
	t1.Mul(x, z)
	z.Square(t1)
	for s := int32(1); s < 3; s++ {
		z.Square(z)
	}
	z.Mul(t1, z)
	t0.Square(z)
	for s := int32(1); s < 6; s++ {
		t0.Square(t0)
	}
	t0.Mul(z, t0)
	t2.Square(t0)
	for s := int32(1); s < 12; s++ {
		t2.Square(t2)
	}
	t0.Mul(t0, t2)
	for s := int32(0); s < 6; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	t0.Square(z)
	t2.Mul(x, t0)
	t0.Square(t2)
	t0.Mul(x, t0)
	t3.Square(t0)
	for s := int32(1); s < 31; s++ {
		t3.Square(t3)
	}
	t2.Mul(t2, t3)
	t3.Square(t2)
	for s := int32(1); s < 63; s++ {
		t3.Square(t3)
	}
	t2.Mul(t2, t3)
	t3.Square(t2)
	for s := int32(1); s < 126; s++ {
		t3.Square(t3)
	}
	t2.Mul(t2, t3)
	for s := int32(0); s < 3; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	for s := int32(0); s < 33; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 94; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	for s := int32(0); s < 2; s++ {
		z.Square(z)
	}
	z.Mul(x, z)
	return e.Set(z)
}
