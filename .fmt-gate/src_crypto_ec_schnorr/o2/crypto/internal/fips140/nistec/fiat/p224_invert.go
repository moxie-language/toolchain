package fiat

import "moxieout/moxierun"

func (e *P224Element) Invert(x *P224Element) (ret0 *P224Element) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fiat.(*P224Element).Invert called on nil"))
	}

	var z = func() *P224Element {
		__moxie_recv := (&P224Element{})
		_ = __moxie_recv
		return __moxie_recv.Set(e)
	}()
	_ = z
	var t0 = &P224Element{}
	_ = t0
	var t1 = &P224Element{}
	_ = t1
	var t2 = &P224Element{}
	_ = t2
	z.Square(x)
	t0.Mul(x, z)
	z.Square(t0)
	z.Mul(x, z)
	t1.Square(z)
	for s := int32(1); s < 3; s++ {
		t1.Square(t1)
	}
	t1.Mul(z, t1)
	t2.Square(t1)
	for s := int32(1); s < 6; s++ {
		t2.Square(t2)
	}
	t1.Mul(t1, t2)
	for s := int32(0); s < 2; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	t1.Square(t0)
	for s := int32(1); s < 3; s++ {
		t1.Square(t1)
	}
	z.Mul(z, t1)
	t1.Square(z)
	for s := int32(1); s < 14; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	t1.Square(t0)
	for s := int32(1); s < 17; s++ {
		t1.Square(t1)
	}
	z.Mul(z, t1)
	t1.Square(z)
	for s := int32(1); s < 48; s++ {
		t1.Square(t1)
	}
	z.Mul(z, t1)
	t1.Square(z)
	for s := int32(1); s < 31; s++ {
		t1.Square(t1)
	}
	t0.Mul(t0, t1)
	for s := int32(0); s < 97; s++ {
		t0.Square(t0)
	}
	z.Mul(z, t0)
	return e.Set(z)
}
