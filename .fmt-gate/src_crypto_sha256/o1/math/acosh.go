package math

func Acosh(x float64) (out float64) { return acosh(x) }

func acosh(x float64) (out float64) {
	var Large float64 = 1 << 28
	_ = Large

	switch {
	case x < 1 || IsNaN(x):
		return NaN()
	case x == 1:
		return 0
	case x >= Large:
		return Log(x) + Ln2
	case x > 2:
		return Log(2*x - 1/(x+Sqrt(x*x-1)))
	}
	t := x - 1
	_ = t
	return Log1p(t + Sqrt(2*t+t*t))
}
