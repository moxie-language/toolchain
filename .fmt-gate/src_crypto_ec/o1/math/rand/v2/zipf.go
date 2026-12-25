package rand

import (
	"moxieout/math"
	"moxieout/moxierun"
)

type Zipf struct {
	r            *Rand
	imax         float64
	v            float64
	q            float64
	s            float64
	oneminusQ    float64
	oneminusQinv float64
	hxm          float64
	hx0minusHxm  float64
}

func (z *Zipf) h(x float64) (rfloat64 float64) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Zipf).h called on nil"))
	}
	return math.Exp(z.oneminusQ*math.Log(z.v+x)) * z.oneminusQinv
}

func (z *Zipf) hinv(x float64) (rfloat64 float64) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Zipf).hinv called on nil"))
	}
	return math.Exp(z.oneminusQinv*math.Log(z.oneminusQ*x)) - z.v
}

func NewZipf(r *Rand, s float64, v float64, imax uint64) (rzipf *Zipf) {
	z := &Zipf{}
	_ = z
	if s <= 1.0 || v < 1 {
		return nil
	}
	z.r = r
	z.imax = float64(imax)
	z.v = v
	z.q = s
	z.oneminusQ = 1.0 - z.q
	z.oneminusQinv = 1.0 / z.oneminusQ
	z.hxm = z.h(z.imax + 0.5)
	z.hx0minusHxm = z.h(0.5) - math.Exp(math.Log(z.v)*(-z.q)) - z.hxm
	z.s = 1 - z.hinv(z.h(1.5)-math.Exp(-z.q*math.Log(z.v+1.0)))
	return z
}

func (z *Zipf) Uint64() (rn uint64) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*Zipf).Uint64 called on nil"))
	}
	if z == nil {
		moxierun.Fatal(moxierun.Lit("rand: nil Zipf"))
	}
	k := 0.0
	_ = k
	for {
		r := z.r.Float64()
		_ = r
		ur := z.hxm + r*z.hx0minusHxm
		_ = ur
		x := z.hinv(ur)
		_ = x
		k = math.Floor(x + 0.5)
		if k-x <= z.s {
			break
		}
		if ur >= z.h(k+0.5)-math.Exp(-math.Log(k+z.v)*z.q) {
			break
		}
	}
	return uint64(k)
}

//mxtogo:generated stringer
func (v Zipf) String() string {
	return string(moxierun.Render(v))
}
