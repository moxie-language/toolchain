package math

func Asinh(x float64) (out float64) { return asinh(x) }

func asinh(x float64) (out float64) {
	var (
		ln2              = 6.93147180559945286227e-01
		NearZero         = 1.0 / (1 << 28)
		Large    float64 = 1 << 28
	)
	_ = ln2
	_ = NearZero
	_ = Large

	if IsNaN(x) || IsInf(x, 0) {
		return x
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}
	var temp float64
	_ = temp
	switch {
	case x > Large:
		temp = Log(x) + ln2
	case x > 2:
		temp = Log(2*x + 1/(Sqrt(x*x+1)+x))
	case x < NearZero:
		temp = x
	default:
		temp = Log1p(x + x*x/(1+Sqrt(1+x*x)))
	}
	if sign {
		temp = -temp
	}
	return temp
}
