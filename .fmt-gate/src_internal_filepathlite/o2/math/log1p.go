package math

func Log1p(x float64) (out float64) { return log1p(x) }

func log1p(x float64) (out float64) {
	var (
		Sqrt2M1             = 4.142135623730950488017e-01
		Sqrt2HalfM1         = -2.928932188134524755992e-01
		Small               = 1.0 / (1 << 29)
		Tiny                = 1.0 / (1 << 54)
		Two53       float64 = 1 << 53
		Ln2Hi               = 6.93147180369123816490e-01
		Ln2Lo               = 1.90821492927058770002e-10
		Lp1                 = 6.666666666666735130e-01
		Lp2                 = 3.999999999940941908e-01
		Lp3                 = 2.857142874366239149e-01
		Lp4                 = 2.222219843214978396e-01
		Lp5                 = 1.818357216161805012e-01
		Lp6                 = 1.531383769920937332e-01
		Lp7                 = 1.479819860511658591e-01
	)
	_ = Sqrt2M1
	_ = Sqrt2HalfM1
	_ = Small
	_ = Tiny
	_ = Two53
	_ = Ln2Hi
	_ = Ln2Lo
	_ = Lp1
	_ = Lp2
	_ = Lp3
	_ = Lp4
	_ = Lp5
	_ = Lp6
	_ = Lp7

	switch {
	case x < -1 || IsNaN(x):
		return NaN()
	case x == -1:
		return Inf(-1)
	case IsInf(x, 1):
		return Inf(1)
	}
	absx := Abs(x)
	_ = absx
	var f float64
	_ = f
	var iu uint64
	_ = iu
	var k int32 = 1
	_ = k
	if absx < Sqrt2M1 {

		if absx < Small {

			if absx < Tiny {

				return x
			}
			return x - x*x*0.5
		}
		if x > Sqrt2HalfM1 {

			k = 0
			f = x
			iu = 1
		}
	}
	var c float64
	_ = c
	if k != 0 {
		var u float64
		_ = u
		if absx < Two53 {

			u = 1.0 + x
			iu = Float64bits(u)
			k = int32((iu >> 52) - 1023)

			if k > 0 {
				c = 1.0 - (u - x)
			} else {
				c = x - (u - 1.0)
			}
			c /= u
		} else {
			u = x
			iu = Float64bits(u)
			k = int32((iu >> 52) - 1023)
			c = 0
		}
		iu &= 0x000fffffffffffff
		if iu < 0x0006a09e667f3bcd {

			u = Float64frombits(iu | 0x3ff0000000000000)
		} else {
			k++
			u = Float64frombits(iu | 0x3fe0000000000000)
			iu = (0x0010000000000000 - iu) >> 2
		}
		f = u - 1.0
	}
	hfsq := 0.5 * f * f
	_ = hfsq
	var s, R, z float64
	_ = s
	_ = R
	_ = z
	if iu == 0 {

		if f == 0 {
			if k == 0 {
				return 0
			}
			c += float64(k) * Ln2Lo
			return float64(k)*Ln2Hi + c
		}
		R = hfsq * (1.0 - 0.66666666666666666*f)
		if k == 0 {
			return f - R
		}
		return float64(k)*Ln2Hi - ((R - (float64(k)*Ln2Lo + c)) - f)
	}
	s = f / (2.0 + f)
	z = s * s
	R = z * (Lp1 + z*(Lp2+z*(Lp3+z*(Lp4+z*(Lp5+z*(Lp6+z*Lp7))))))
	if k == 0 {
		return f - (hfsq - s*(hfsq+R))
	}
	return float64(k)*Ln2Hi - ((hfsq - (s*(hfsq+R) + (float64(k)*Ln2Lo + c))) - f)
}
