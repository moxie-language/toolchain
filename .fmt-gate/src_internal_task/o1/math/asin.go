package math

func Asin(x float64) (out float64) { return asin(x) }

func asin(x float64) (out float64) {
	if x == 0 {
		return x
	}
	sign := false
	_ = sign
	if x < 0 {
		x = -x
		sign = true
	}
	if x > 1 {
		return NaN()
	}
	temp := Sqrt(1 - x*x)
	_ = temp
	if x > 0.7 {
		temp = Pi/2 - satan(temp/x)
	} else {
		temp = satan(x / temp)
	}
	if sign {
		temp = -temp
	}
	return temp
}

func Acos(x float64) (out float64) { return acos(x) }

func acos(x float64) (out float64) { return Pi/2 - Asin(x) }
