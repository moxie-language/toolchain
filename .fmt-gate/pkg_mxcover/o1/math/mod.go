package math

func Mod(x float64, y float64) (out float64) { return mod(x, y) }

func mod(x float64, y float64) (out float64) {
	if y == 0 || IsInf(x, 0) || IsNaN(x) || IsNaN(y) {
		return NaN()
	}
	y = Abs(y)
	yfr, yexp := Frexp(y)
	_ = yfr
	_ = yexp
	r := x
	_ = r
	if x < 0 {
		r = -x
	}
	for r >= y {
		rfr, rexp := Frexp(r)
		_ = rfr
		_ = rexp
		if rfr < yfr {
			rexp = rexp - 1
		}
		r = r - Ldexp(y, rexp-yexp)
	}
	if x < 0 {
		r = -r
	}
	return r
}
