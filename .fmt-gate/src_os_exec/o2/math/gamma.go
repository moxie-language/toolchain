package math

func stirling(x float64) (out1 float64, out2 float64) {
	if x > 200 {
		return Inf(1), 1
	}
	var (
		SqrtTwoPi   = 2.506628274631000502417
		MaxStirling = 143.01608
	)
	_ = SqrtTwoPi
	_ = MaxStirling

	_gamS := []float64{7.87311395793093628397e-04, -2.29549961613378126380e-04, -2.68132617805781232825e-03, 3.47222221605458667310e-03, 8.33333333333482257126e-02}
	_ = _gamS
	w := 1 / x
	_ = w
	w = 1 + w*((((_gamS[0]*w+_gamS[1])*w+_gamS[2])*w+_gamS[3])*w+_gamS[4])
	y1 := Exp(x)
	_ = y1
	y2 := 1.0
	_ = y2
	if x > MaxStirling {

		v := Pow(x, 0.5*x-0.25)
		_ = v
		y1, y2 = v, v/y1
	} else {
		y1 = Pow(x, x-0.5) / y1
	}
	return y1, SqrtTwoPi * w * y2
}

func Gamma(x float64) (out float64) {
	var Euler = 0.57721566490153286060651209008240243104215933593992
	_ = Euler
	_gamP := []float64{1.60119522476751861407e-04, 1.19135147006586384913e-03, 1.04213797561761569935e-02, 4.76367800457137231464e-02, 2.07448227648435975150e-01, 4.94214826801497100753e-01, 9.99999999999999996796e-01}
	_ = _gamP
	_gamQ := []float64{-2.31581873324120129819e-05, 5.39605580493303397842e-04, -4.45641913851797240494e-03, 1.18139785222060435552e-02, 3.58236398605498653373e-02, -2.34591795718243348568e-01, 7.14304917030273074085e-02, 1.00000000000000000320e+00}
	_ = _gamQ

	switch {
	case isNegInt(x) || IsInf(x, -1) || IsNaN(x):
		return NaN()
	case IsInf(x, 1):
		return Inf(1)
	case x == 0:
		if Signbit(x) {
			return Inf(-1)
		}
		return Inf(1)
	}
	q := Abs(x)
	_ = q
	p := Floor(q)
	_ = p
	if q > 33 {
		if x >= 0 {
			y1, y2 := stirling(x)
			_ = y1
			_ = y2
			return y1 * y2
		}
		var signgam int32 = 1
		_ = signgam
		if ip := int64(p); ip&1 == 0 {
			signgam = -1
		}
		zg := q - p
		_ = zg
		if zg > 0.5 {
			p = p + 1
			zg = q - p
		}
		zg = q * Sin(Pi*zg)
		if zg == 0 {
			return Inf(signgam)
		}
		sq1, sq2 := stirling(q)
		_ = sq1
		_ = sq2
		absz := Abs(zg)
		_ = absz
		d := absz * sq1 * sq2
		_ = d
		if IsInf(d, 0) {
			zg = Pi / absz / sq1 / sq2
		} else {
			zg = Pi / d
		}
		return float64(signgam) * zg
	}

	zx := 1.0
	_ = zx
	for x >= 3 {
		x = x - 1
		zx = zx * x
	}
	for x < 0 {
		if x > -1e-09 {
			goto small
		}
		zx = zx / x
		x = x + 1
	}
	for x < 2 {
		if x < 1e-09 {
			goto small
		}
		zx = zx / x
		x = x + 1
	}
	if x == 2 {
		return zx
	}
	x = x - 2
	p = (((((x*_gamP[0]+_gamP[1])*x+_gamP[2])*x+_gamP[3])*x+_gamP[4])*x+_gamP[5])*x + _gamP[6]
	q = ((((((x*_gamQ[0]+_gamQ[1])*x+_gamQ[2])*x+_gamQ[3])*x+_gamQ[4])*x+_gamQ[5])*x+_gamQ[6])*x + _gamQ[7]
	return zx * p / q
small:
	if x == 0 {
		return Inf(1)
	}
	return zx / ((1 + Euler*x) * x)
}

func isNegInt(x float64) (out bool) {
	if x < 0 {
		_, xf := Modf(x)
		_ = xf
		return xf == 0
	}
	return false
}
