package math

func Atanh(x float64) (out float64) { return atanh(x) }

func atanh(x float64) (out float64) {
	var NearZero = 1.0 / (1 << 28)
	_ = NearZero

	switch {
	case x < -1 || x > 1 || IsNaN(x):
		return NaN()
	case x == 1:
		return Inf(1)
	case x == -1:
		return Inf(-1)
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
	case x < NearZero:
		temp = x
	case x < 0.5:
		temp = x + x
		temp = 0.5 * Log1p(temp+temp*x/(1-x))
	default:
		temp = 0.5 * Log1p((x+x)/(1-x))
	}
	if sign {
		temp = -temp
	}
	return temp
}
