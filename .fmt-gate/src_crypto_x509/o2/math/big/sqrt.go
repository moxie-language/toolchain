package big

import (
	"moxieout/math"
	"moxieout/moxierun"
)

func three() (rfloat *Float) { return NewFloat(3.0) }

func (z *Float) Sqrt(x *Float) (rfloat *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).Sqrt called on nil"))
	}
	if debugFloat {
		x.validate()
	}
	if z.prec == 0 {
		z.prec = x.prec
	}
	if x.Sign() == -1 {
		moxierun.Fatal(func() string {
			__moxie_recv := (&ErrNaN{moxierun.Lit("square root of negative operand")})
			_ = __moxie_recv
			return __moxie_recv.Error()
		}())
	}

	if x.form != finite {
		z.acc = Exact
		z.form = x.form
		z.neg = x.neg
		return z
	}

	prec := z.prec
	_ = prec
	b := x.MantExp(z)
	_ = b
	z.prec = prec

	switch b % 2 {
	case 0:

	case 1:
		z.exp++
	case -1:
		z.exp--
	}

	z.sqrtInverse(z)

	return z.SetMantExp(z, b/2)
}

func sqrtInverseStep(x *Float, u *Float, v *Float, threeF *Float, t *Float) (r *Float) {
	u.prec = t.prec
	v.prec = t.prec
	u.Mul(t, t)
	u.Mul(x, u)
	v.Sub(threeF, u)
	u.Mul(t, v)
	u.exp--
	return t.Set(u)
}

func (z *Float) sqrtInverse(x *Float) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Float).sqrtInverse called on nil"))
	}

	u := newFloat(z.prec)
	_ = u
	v := newFloat(z.prec)
	_ = v
	threeF := three()
	_ = threeF
	xf, _ := x.Float64()
	_ = xf
	sqi := newFloat(z.prec)
	_ = sqi
	sqi.SetFloat64(1 / math.Sqrt(xf))
	for prec := z.prec + 32; sqi.prec < prec; {
		sqi.prec *= 2
		sqi = sqrtInverseStep(x, u, v, threeF, sqi)
	}

	z.Mul(x, sqi)
}

func newFloat(prec2 uint32) (rfloat *Float) {
	z := &Float{}
	_ = z

	z.mant = natAlloc(z.mant, int32(prec2/uint32(_W))*2)
	return z
}
