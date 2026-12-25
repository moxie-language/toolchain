package math

func Logb(x float64) (out float64) {

	switch {
	case x == 0:
		return Inf(-1)
	case IsInf(x, 0):
		return Inf(1)
	case IsNaN(x):
		return x
	}
	return float64(ilogb(x))
}

func Ilogb(x float64) (out int32) {

	switch {
	case x == 0:
		return MinInt32
	case IsNaN(x):
		return MaxInt32
	case IsInf(x, 0):
		return MaxInt32
	}
	return ilogb(x)
}

func ilogb(x float64) (out int32) {
	x, expn := normalize(x)
	_ = x
	_ = expn
	return int32((Float64bits(x)>>shift)&mask) - bias + expn
}
