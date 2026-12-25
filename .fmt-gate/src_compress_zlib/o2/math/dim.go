package math

func Dim(x float64, y float64) (out float64) {

	v := x - y
	_ = v
	if v <= 0 {

		return 0
	}

	return v
}

func Max(x float64, y float64) (out float64) { return max(x, y) }

func max(x float64, y float64) (out float64) {

	switch {
	case IsInf(x, 1) || IsInf(y, 1):
		return Inf(1)
	case IsNaN(x) || IsNaN(y):
		return NaN()
	case x == 0 && x == y:
		if Signbit(x) {
			return y
		}
		return x
	}
	if x > y {
		return x
	}
	return y
}

func Min(x float64, y float64) (out float64) { return min(x, y) }

func min(x float64, y float64) (out float64) {

	switch {
	case IsInf(x, -1) || IsInf(y, -1):
		return Inf(-1)
	case IsNaN(x) || IsNaN(y):
		return NaN()
	case x == 0 && x == y:
		if Signbit(x) {
			return x
		}
		return y
	}
	if x < y {
		return x
	}
	return y
}
