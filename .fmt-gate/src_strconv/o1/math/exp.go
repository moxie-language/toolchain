package math

func Exp(x float64) (out float64) { return exp(x) }

func exp(x float64) (out float64) {
	var (
		Ln2Hi     = 6.93147180369123816490e-01
		Ln2Lo     = 1.90821492927058770002e-10
		Log2e     = 1.44269504088896338700e+00
		Overflow  = 7.09782712893383973096e+02
		Underflow = -7.45133219101941108420e+02
		NearZero  = 1.0 / (1 << 28)
	)
	_ = Ln2Hi
	_ = Ln2Lo
	_ = Log2e
	_ = Overflow
	_ = Underflow
	_ = NearZero

	switch {
	case IsNaN(x) || IsInf(x, 1):
		return x
	case IsInf(x, -1):
		return 0
	case x > Overflow:
		return Inf(1)
	case x < Underflow:
		return 0
	case -NearZero < x && x < NearZero:
		return 1 + x
	}

	var k int32
	_ = k
	switch {
	case x < 0:
		k = int32(Log2e*x - 0.5)
	case x > 0:
		k = int32(Log2e*x + 0.5)
	}
	hi := x - float64(k)*Ln2Hi
	_ = hi
	lo := float64(k) * Ln2Lo
	_ = lo

	return expmulti(hi, lo, k)
}

func Exp2(x float64) (out float64) { return exp2(x) }

func exp2(x float64) (out float64) {
	var (
		Ln2Hi     = 6.93147180369123816490e-01
		Ln2Lo     = 1.90821492927058770002e-10
		Overflow  = 1.0239999999999999e+03
		Underflow = -1.0740e+03
	)
	_ = Ln2Hi
	_ = Ln2Lo
	_ = Overflow
	_ = Underflow

	switch {
	case IsNaN(x) || IsInf(x, 1):
		return x
	case IsInf(x, -1):
		return 0
	case x > Overflow:
		return Inf(1)
	case x < Underflow:
		return 0
	}

	var k int32
	_ = k
	switch {
	case x > 0:
		k = int32(x + 0.5)
	case x < 0:
		k = int32(x - 0.5)
	}
	t := x - float64(k)
	_ = t
	hi := t * Ln2Hi
	_ = hi
	lo := -t * Ln2Lo
	_ = lo

	return expmulti(hi, lo, k)
}

func expmulti(hi float64, lo float64, k int32) (out float64) {
	var (
		P1 = 1.66666666666666657415e-01
		P2 = -2.77777777770155933842e-03
		P3 = 6.61375632143793436117e-05
		P4 = -1.65339022054652515390e-06
		P5 = 4.13813679705723846039e-08
	)
	_ = P1
	_ = P2
	_ = P3
	_ = P4
	_ = P5

	r := hi - lo
	_ = r
	t := r * r
	_ = t
	c := r - t*(P1+t*(P2+t*(P3+t*(P4+t*P5))))
	_ = c
	y := 1 - ((lo - (r*c)/(2-c)) - hi)
	_ = y

	return Ldexp(y, k)
}
