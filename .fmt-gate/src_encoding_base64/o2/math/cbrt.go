package math

func Cbrt(x float64) (out float64) { return cbrt(x) }

func cbrt(x float64) (out float64) {
	var (
		B1             uint64 = 715094163
		B2             uint64 = 696219795
		C                     = 5.42857142857142815906e-01
		D                     = -7.05306122448979611050e-01
		Ec                    = 1.41428571428571436819e+00
		F                     = 1.60714285714285720630e+00
		G                     = 3.57142857142857150787e-01
		SmallestNormal        = 2.22507385850720138309e-308
	)
	_ = B1
	_ = B2
	_ = C
	_ = D
	_ = Ec
	_ = F
	_ = G
	_ = SmallestNormal

	switch {
	case x == 0 || IsNaN(x) || IsInf(x, 0):
		return x
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}

	t := Float64frombits(Float64bits(x)/3 + B1<<32)
	_ = t
	if x < SmallestNormal {

		t = float64(1 << 54)
		t *= x
		t = Float64frombits(Float64bits(t)/3 + B2<<32)
	}

	r := t * t / x
	_ = r
	s := C + r*t
	_ = s
	t *= G + F/(s+Ec+D/s)

	t = Float64frombits(Float64bits(t)&(0xFFFFFFFFC<<28) + 1<<30)

	s = t * t
	r = x / s
	w := t + t
	_ = w
	r = (r - t) / (w + r)
	t = t + t*r

	if sign {
		t = -t
	}
	return t
}
