package math

func isOddInt(x float64) (out bool) {
	if Abs(x) >= (1 << 53) {

		return false
	}
	xi, xf := Modf(x)
	_ = xi
	_ = xf
	return xf == 0 && int64(xi)&1 == 1
}

func Pow(x float64, y float64) (out float64) { return pow(x, y) }

func pow(x float64, y float64) (out float64) {
	switch {
	case y == 0 || x == 1:
		return 1
	case y == 1:
		return x
	case IsNaN(x) || IsNaN(y):
		return NaN()
	case x == 0:
		switch {
		case y < 0:
			if Signbit(x) && isOddInt(y) {
				return Inf(-1)
			}
			return Inf(1)
		case y > 0:
			if Signbit(x) && isOddInt(y) {
				return x
			}
			return 0
		}
	case IsInf(y, 0):
		switch {
		case x == -1:
			return 1
		case (Abs(x) < 1) == IsInf(y, 1):
			return 0
		default:
			return Inf(1)
		}
	case IsInf(x, 0):
		if IsInf(x, -1) {
			return Pow(1/x, -y)
		}
		switch {
		case y < 0:
			return 0
		case y > 0:
			return Inf(1)
		}
	case y == 0.5:
		return Sqrt(x)
	case y == -0.5:
		return 1 / Sqrt(x)
	}
	yi, yf := Modf(Abs(y))
	_ = yi
	_ = yf
	if yf != 0 && x < 0 {
		return NaN()
	}
	if yi >= 1<<63 {

		switch {
		case x == -1:
			return 1
		case (Abs(x) < 1) == (y > 0):
			return 0
		default:
			return Inf(1)
		}
	}

	a1x := 1.0
	_ = a1x
	var ae int32 = 0
	_ = ae

	if yf != 0 {
		if yf > 0.5 {
			yf--
			yi++
		}
		a1x = Exp(yf * Log(x))
	}

	x1, xe := Frexp(x)
	_ = x1
	_ = xe
	for i := int64(yi); i != 0; i >>= 1 {
		if xe < -1<<12 || 1<<12 < xe {

			ae += xe
			break
		}
		if i&1 == 1 {
			a1x *= x1
			ae += xe
		}
		x1 *= x1
		xe <<= 1
		if x1 < .5 {
			x1 += x1
			xe--
		}
	}

	if y < 0 {
		a1x = 1 / a1x
		ae = -ae
	}
	return Ldexp(a1x, ae)
}
