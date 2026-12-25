package math

func Expm1(x float64) (out float64) { return expm1(x) }

func expm1(x float64) (out float64) {
	var (
		Othreshold = 7.09782712893383973096e+02
		Ln2X56     = 3.88162421113569373274e+01
		Ln2HalfX3  = 1.03972077083991796413e+00
		Ln2Half    = 3.46573590279972654709e-01
		Ln2Hi      = 6.93147180369123816490e-01
		Ln2Lo      = 1.90821492927058770002e-10
		InvLn2     = 1.44269504088896338700e+00
		Tiny       = 1.0 / (1 << 54)

		Q1 = -3.33333333333331316428e-02
		Q2 = 1.58730158725481460165e-03
		Q3 = -7.93650757867487942473e-05
		Q4 = 4.00821782732936239552e-06
		Q5 = -2.01099218183624371326e-07
	)
	_ = Othreshold
	_ = Ln2X56
	_ = Ln2HalfX3
	_ = Ln2Half
	_ = Ln2Hi
	_ = Ln2Lo
	_ = InvLn2
	_ = Tiny
	_ = Q1
	_ = Q2
	_ = Q3
	_ = Q4
	_ = Q5

	switch {
	case IsInf(x, 1) || IsNaN(x):
		return x
	case IsInf(x, -1):
		return -1
	}
	absx := x
	_ = absx
	sign := false
	_ = sign
	if x < 0 {
		absx = -absx
		sign = true
	}

	if absx >= Ln2X56 {

		if sign {
			return -1
		}
		if absx >= Othreshold {

			return Inf(1)
		}
	}

	var c float64
	_ = c
	var k int32
	_ = k
	if absx > Ln2Half {

		var hi, lo float64
		_ = hi
		_ = lo
		if absx < Ln2HalfX3 {

			if !sign {
				hi = x - Ln2Hi
				lo = Ln2Lo
				k = 1
			} else {
				hi = x + Ln2Hi
				lo = -Ln2Lo
				k = -1
			}
		} else {
			if !sign {
				k = int32(InvLn2*x + 0.5)
			} else {
				k = int32(InvLn2*x - 0.5)
			}
			tk := float64(k)
			_ = tk
			hi = x - tk*Ln2Hi
			lo = tk * Ln2Lo
		}
		x = hi - lo
		c = (hi - x) - lo
	} else if absx < Tiny {

		return x
	} else {
		k = 0
	}

	hfx := 0.5 * x
	_ = hfx
	hxs := x * hfx
	_ = hxs
	r1 := 1 + hxs*(Q1+hxs*(Q2+hxs*(Q3+hxs*(Q4+hxs*Q5))))
	_ = r1
	t := 3 - r1*hfx
	_ = t
	e := hxs * ((r1 - t) / (6.0 - x*t))
	_ = e
	if k == 0 {
		return x - (x*e - hxs)
	}
	e = (x*(e-c) - c)
	e -= hxs
	switch {
	case k == -1:
		return 0.5*(x-e) - 0.5
	case k == 1:
		if x < -0.25 {
			return -2 * (e - (x + 0.5))
		}
		return 1 + 2*(x-e)
	case k <= -2 || k > 56:

		yb := 1 - (e - x)
		yb = Float64frombits(Float64bits(yb) + uint64(k)<<52)
		return yb - 1
	}
	if k < 20 {
		tc := Float64frombits(0x3ff0000000000000 - (0x20000000000000 >> uint32(k)))
		_ = tc
		yc := tc - (e - x)
		_ = yc
		yc = Float64frombits(Float64bits(yc) + uint64(k)<<52)
		return yc
	}
	t = Float64frombits(uint64(0x3ff-k) << 52)
	y := x - (e + t)
	_ = y
	y++
	y = Float64frombits(Float64bits(y) + uint64(k)<<52)
	return y
}
